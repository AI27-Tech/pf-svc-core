// Command core es la raíz de composición del deployable `core` (ADR 17, ADR 29,
// DEC-050 §2). Su único trabajo es cableado: leer configuración, abrir un pool
// por rol, construir cada módulo de `core` que exista con su New(Pools, Deps),
// resolver sus puertos con el adaptador en proceso (aristas co-ubicadas) o HTTP
// (otros deployables), montar sus Routes en un solo servidor y arrancar sus
// Workers, drenándolos al apagar.
//
// NO contiene lógica de negocio, no comparte pool entre roles, no cablea una
// arista no declarada en arch-test/reglas.yaml, y no importa internal/ de otro
// módulo (I1–I5).
//
// Estado incremental (DEC-049): hoy cablea los cinco módulos de core —identidad,
// catalogos, operacion, reportes y bff— con sus pools y adaptadores en proceso.
// El composition root está completo (arch-test exige exactamente esos cinco).
//
// La autenticación la provee construirAutenticador, definida en dos variantes
// por build tag: el verificador JWT real (producción) o el stub devauth
// (desarrollo, DEC-049). El binario de producción no contiene el stub.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/AI27-Tech/pf-pkg-platform-go/auth"
	"github.com/AI27-Tech/pf-pkg-platform-go/bus"
	busnats "github.com/AI27-Tech/pf-pkg-platform-go/bus/nats"
	"github.com/AI27-Tech/pf-pkg-platform-go/config"
	"github.com/AI27-Tech/pf-pkg-platform-go/observability"
	"github.com/AI27-Tech/pf-pkg-platform-go/pgxpool"
	"github.com/AI27-Tech/pf-pkg-platform-go/server"
	"github.com/AI27-Tech/pf-pkg-platform-go/worker"

	bff "github.com/AI27-Tech/pf-svc-bff"
	bffhttp "github.com/AI27-Tech/pf-svc-bff/adapters/http"
	catalogos "github.com/AI27-Tech/pf-svc-catalogos"
	"github.com/AI27-Tech/pf-svc-core/internal/adapters"
	"github.com/AI27-Tech/pf-svc-core/internal/busregistry"
	identidad "github.com/AI27-Tech/pf-svc-identidad"
	mensajeria "github.com/AI27-Tech/pf-svc-mensajeria"
	operacion "github.com/AI27-Tech/pf-svc-operacion"
	reportes "github.com/AI27-Tech/pf-svc-reportes"
)

// Claves de entorno de las cadenas de conexión por rol. Cada rol tiene su
// propia cadena con sus credenciales (I1): core nunca comparte un pool entre
// roles, aunque los módulos compartan proceso. Los nombres de rol coinciden con
// los que cada módulo usa en su cmd/api standalone.
const (
	envDBCatalogos    = "DB_SVC_CATALOGOS_URL"
	envDBOpViajes     = "DB_OP_VIAJES_URL"
	envDBOpAsignacion = "DB_OP_ASIGNACION_URL"
	envDBOpBitacora   = "DB_OP_BITACORA_URL"
	envDBOpAuditoria  = "DB_OP_AUDITORIA_URL"
	envDBOpRoster     = "DB_OP_ROSTER_URL"
	// envDBOpSolicitudes es el pool del módulo `solicitudes` de operacion (ADR 38
	// y 39). Es obligatoria como las demás de rolesDeBD: sin
	// ella core termina al arrancar listando las variables que faltan.
	envDBOpSolicitudes = "DB_OP_SOLICITUDES_URL"
	envDBReportes      = "DB_SVC_REPORTES_URL"
	envDBIdentidad     = "DB_SVC_IDENTIDAD_URL"
	envDBMensajeria    = "DB_SVC_MENSAJERIA_URL"
	// envNATSURL es la URL del broker de eventos (ADR 29/32). El bus es parte
	// del camino de datos: core falla al arrancar si no responde, igual que con
	// los pools (ver abrirBus).
	envNATSURL = "NATS_URL"
	// envMensajeriaDisponibleMinutos es N de DEC-128 en minutos, la misma clave
	// que lee el cmd de mensajeria; vacío o inválido, 30.
	envMensajeriaDisponibleMinutos = "MENSAJERIA_DISPONIBLE_MINUTOS"
	// envProcesamientoBaseURL es la URL del desplegable tracking (DEC-159 corte C).
	// Es opcional: sin ella la ruta de posiciones del bff responde 503 `degradado`.
	envProcesamientoBaseURL = "PROCESAMIENTO_BASE_URL"
)

// rolesDeBD asocia cada clave de entorno a su rol de BD. Es la fuente única de
// las variables requeridas y del rol con que se abre cada pool.
var rolesDeBD = []struct {
	env, rol string
}{
	{envDBCatalogos, "svc_catalogos"},
	{envDBOpViajes, "op_viajes"},
	{envDBOpAsignacion, "op_asignacion"},
	{envDBOpBitacora, "op_bitacora"},
	{envDBOpAuditoria, "op_auditoria"},
	{envDBOpRoster, "op_roster"},
	{envDBOpSolicitudes, "op_solicitudes"},
	{envDBReportes, "svc_reportes"},
	{envDBIdentidad, "svc_identidad"},
	{envDBMensajeria, "svc_mensajeria"},
}

// module es la superficie pública que cada pf-svc-* expone a la raíz (00-indice
// "Forma de un módulo"). core solo depende de estos tres métodos; nunca de
// internal/ del módulo. Consultas() lo usan los adaptadores en proceso, no la
// raíz directamente, así que no entra en esta interfaz mínima.
type module interface {
	Routes(mux *http.ServeMux)
	Workers() []worker.Worker
}

func main() {
	if err := run(); err != nil {
		slog.Error("core terminó con error", slog.Any("error", err))
		os.Exit(1)
	}
}

func run() error {
	ctx := context.Background()

	// 1. Configuración (falla con todas las variables faltantes, no solo la
	//    primera). Se exigen las cadenas de conexión por rol de los módulos
	//    cableados (catalogos y operacion).
	requeridas := make([]string, 0, len(rolesDeBD)+1)
	for _, r := range rolesDeBD {
		requeridas = append(requeridas, r.env)
	}
	requeridas = append(requeridas, envNATSURL)
	cfg, err := config.Load(requeridas...)
	if err != nil {
		return err
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	logger.Info("arrancando core", slog.String("service", cfg.ServiceName))

	// 2. Observabilidad: trazas + métricas con shutdown combinado.
	shutdownOtel, err := observability.Init(ctx, observability.Config{
		ServiceName: cfg.ServiceName,
		ExporterURL: cfg.OtelExporterURL,
	})
	if err != nil {
		logger.Warn("observabilidad no inicializada", slog.Any("error", err))
	} else {
		defer func() { _ = shutdownOtel(context.Background()) }()
	}

	// 3. Autenticador: real o stub, según el build tag (auth_prod.go /
	//    auth_devauth.go), y con él el TokenParser del login de identidad (nil
	//    con devauth). Se construye antes de abrir pools o bus para fallar
	//    temprano si falta configuración.
	autenticador, tokens, err := construirAutenticador(cfg)
	if err != nil {
		return err
	}

	// 3b. Proveedor de identidad (Keycloak, ADR 32): identidad lo exige desde
	//     v0.1.3. Solo lee configuración; no hace red al arrancar.
	proveedor, err := construirIDP(os.LookupEnv, os.ReadFile)
	if err != nil {
		return err
	}
	logger.Info("proveedor de identidad: keycloak", slog.Bool("login", tokens != nil))

	// 4. Servidor HTTP con /health y /ready ya montados.
	srv := server.New(cfg.HTTPAddr, server.WithLogger(logger))

	// 5. Un pool por rol (I1): nunca compartido, aunque los módulos compartan
	//    proceso. Se cierran al apagar y se registran en readiness.
	pls, cerrarPools, err := abrirPools(ctx, srv)
	if err != nil {
		return err
	}
	defer cerrarPools()

	// 5b. Bus de eventos (ADR 29/32): abre la conexión al broker y construye los
	//     puertos que la raíz reparte (Publisher durable para el outbox de
	//     identidad, Broadcaster para la difusión de revocación). Falla al
	//     arrancar si NATS no responde: el bus es parte del camino de datos.
	bc, cerrarBus, err := abrirBus(os.Getenv(envNATSURL))
	if err != nil {
		return err
	}
	defer cerrarBus()

	// 6. Cablear los módulos de core con sus pools y adaptadores en proceso.
	//    identidad se devuelve por separado porque su Routes tiene otra firma
	//    (no entra en la interfaz module); solo aporta Workers y su fachada en
	//    proceso, que usa el bff para la sesión. El autenticador (real o stub
	//    devauth) se inyecta en bff.Deps.Verificador. bff recibe el Broadcaster y
	//    construye internamente su proyección de tombstones y su consumidor de
	//    sesion.revocada (bff v0.1.3).
	modules, idn, err := construirModulos(pls, bc.durable, bc.durable, bc.conexion, autenticador, proveedor, tokens, logger)
	if err != nil {
		return err
	}
	// Solo el bff es público (DEC-137): identidad tampoco monta sus rutas. La
	// sesión se inicia, refresca y cierra por /api/v1/sesion del bff.
	montarRutas(srv.Mux(), modules)

	// 7. Arrancar los workers que cada módulo declare, más los del bus de la
	//    raíz, y drenarlos al apagar. identidad aporta su relay de outbox (que
	//    publica sesion.revocada y alcance.cambiado); bff aporta su consumidor de
	//    sesion.revocada, y operacion, reportes y mensajeria su consumidor de
	//    alcance.cambiado, todos con reconstrucción por snapshot. RunGroup
	//    registra el Ready de cada worker en la readiness del proceso.
	var workers []worker.Worker
	for _, m := range modules {
		workers = append(workers, m.Workers()...)
	}
	workers = append(workers, idn.Workers()...)

	// Workers del bus en la raíz (ADR 29 §3): el reemisor convierte el evento
	// durable sesion.revocada en difusión a todas las réplicas; el heartbeat
	// mantiene viva la señal de frescura del canal. Nota de despliegue: con N
	// réplicas de core corren N reemisores y N heartbeats. Es deliberado y seguro
	// para V1: el consumidor deduplica por sesion_id (reemisión repetida es
	// inocua) y varios latidos solo refrescan la misma señal. La elección de
	// líder queda para cuando haya evidencia de que hace falta.
	reemisor, err := busnats.NuevoReemisor(bc.durable, bc.conexion, "reemisor-broadcast", bus.SensibilidadAmplia, []string{"sesion.revocada"})
	if err != nil {
		return fmt.Errorf("construir reemisor de revocación: %w", err)
	}
	workers = append(workers, reemisor)
	workers = append(workers, busnats.NuevoEmisorHeartbeat(bc.conexion, 0)) // 0 = intervalo por defecto (5s)

	workerCtx, cancelWorkers := context.WithCancel(ctx)
	defer cancelWorkers()
	workersListos := make(chan error, 1)
	go func() { workersListos <- worker.RunGroup(workerCtx, srv.Registry(), workers...) }()

	srv.MarkReady()
	errServidor := srv.Start(ctx)

	// Al salir el servidor, cancelar y esperar el drenado de los workers.
	cancelWorkers()
	if errWorkers := <-workersListos; errWorkers != nil {
		logger.Error("un worker terminó con error", slog.Any("error", errWorkers))
	}
	return errServidor
}

// pools agrupa los pools por rol abiertos por la raíz. Un pool por rol, nunca
// compartido (I1). bff no tiene pool.
type pools struct {
	catalogos     *pgxpool.Pool
	opViajes      *pgxpool.Pool
	opAsignacion  *pgxpool.Pool
	opBitacora    *pgxpool.Pool
	opAuditoria   *pgxpool.Pool
	opRoster      *pgxpool.Pool
	opSolicitudes *pgxpool.Pool
	reportes      *pgxpool.Pool
	identidad     *pgxpool.Pool
	mensajeria    *pgxpool.Pool
}

// abrirPools abre un pool por cada rol declarado en rolesDeBD, lo registra en la
// readiness del servidor y devuelve un cierre que los libera en orden inverso.
// Si alguno falla, cierra los ya abiertos antes de devolver el error.
func abrirPools(ctx context.Context, srv *server.Server) (pools, func(), error) {
	abiertos := make(map[string]*pgxpool.Pool, len(rolesDeBD))
	cerrar := func() {
		for i := len(rolesDeBD) - 1; i >= 0; i-- {
			if p := abiertos[rolesDeBD[i].rol]; p != nil {
				p.Close()
			}
		}
	}
	for _, r := range rolesDeBD {
		p, err := pgxpool.New(ctx, r.rol, os.Getenv(r.env))
		if err != nil {
			cerrar()
			return pools{}, func() {}, fmt.Errorf("abrir pool %s: %w", r.rol, err)
		}
		abiertos[r.rol] = p
		srv.Registry().RegisterCheck("db_"+r.rol, p.CheckFunc())
	}
	return pools{
		catalogos:     abiertos["svc_catalogos"],
		opViajes:      abiertos["op_viajes"],
		opAsignacion:  abiertos["op_asignacion"],
		opBitacora:    abiertos["op_bitacora"],
		opAuditoria:   abiertos["op_auditoria"],
		opRoster:      abiertos["op_roster"],
		opSolicitudes: abiertos["op_solicitudes"],
		reportes:      abiertos["svc_reportes"],
		identidad:     abiertos["svc_identidad"],
		mensajeria:    abiertos["svc_mensajeria"],
	}, cerrar, nil
}

// bus agrupa los puertos del bus que la raíz cablea desde una sola conexión
// NATS. Guarda los tipos concretos porque el reemisor necesita el *Durable (se
// suscribe al stream) y el heartbeat necesita el Broadcaster (la *Conexion lo
// es). El Publisher durable lo usa el relay de outbox de identidad.
type busCableado struct {
	conexion *busnats.Conexion // Broadcaster: difusión de sesion.revocada (ADR 26 §3)
	durable  *busnats.Durable  // Publisher durable (outbox) + base del reemisor
}

// abrirBus conecta al broker de eventos y construye los puertos del bus que la
// raíz reparte. El Registry sale del registro contractual de tipos
// (busregistry.Nuevo, DEC-050): el bus valida tipo/versión y deriva la clave de
// orden sin conocer nombres de evento. Falla al arrancar si NATS no responde (el
// bus es parte del camino de datos). Devuelve un cierre que drena y cierra la
// conexión al apagar.
func abrirBus(natsURL string) (busCableado, func(), error) {
	conexion, err := busnats.Conectar(natsURL)
	if err != nil {
		return busCableado{}, func() {}, fmt.Errorf("conectar al bus: %w", err)
	}
	durable, err := busnats.Nuevo(conexion, busregistry.Nuevo(), busnats.OpcionesDurable{})
	if err != nil {
		_ = conexion.Cerrar()
		return busCableado{}, func() {}, fmt.Errorf("construir bus durable: %w", err)
	}
	cerrar := func() { _ = conexion.Cerrar() }
	return busCableado{conexion: conexion, durable: durable}, cerrar, nil
}

// montarRutas monta en el mux público SOLO las rutas de bff: bff es la única
// puerta pública (decisión del Lead, 2026-11-04). Las Routes de los demás módulos
// no se llaman: su superficie HTTP es la de su modo standalone (cmd/api) y en
// core se consume en proceso por Consultas(). Antes iban a un mux interno al que
// el público caía por "/", y así una ruta nativa sin guarda de bff (p. ej. POST
// /api/v1/vehiculos de catalogos) quedaba expuesta. Routes no tiene efectos
// laterales en esos módulos (solo arma handlers); sus Workers se recolectan
// aparte en run(). identidad tampoco monta (DEC-137): no está en esta lista.
func montarRutas(publico *http.ServeMux, modules []module) {
	for _, m := range modules {
		if _, esBFF := m.(*bff.Module); esBFF {
			m.Routes(publico)
		}
	}
}

// construirModulos construye y devuelve los módulos de `core` que existan hoy.
// Es el único punto que cambia en cada incremento (DEC-049): al publicar un
// módulo, se agrega su New(...) aquí con sus pools y adaptadores en proceso.
//
// Hoy cablea catalogos (hoja), operacion y reportes, resolviendo las aristas
// co-ubicadas operacion → catalogos y reportes → catalogos con los adaptadores
// EN PROCESO de internal/adapters/ (I3). Los adaptadores HTTP de esos puertos
// viven en los repos consumidores y NO se cablean aquí porque catalogos está
// co-ubicado. No se cablea un consumidor cuyo destino síncrono no exista (00
// regla 6); no hay fakes de dominio en main. Faltan identidad y bff (DEC-049).
//
// Las migraciones NO se aplican aquí (DEC-096): el bootstrap de esquemas, roles
// y grants corre como un paso de despliegue aparte, con credencial
// administrativa, en `cmd/migrate`. `core` arranca con sus pools de app de
// privilegio mínimo y asume que la base ya está migrada (I1: el proceso del
// servicio nunca porta CREATE SCHEMA/CREATE ROLE). Los pools hacen ping en
// abrirPools; una base sin migrar falla ahí de forma observable.
func construirModulos(p pools, busPublisher bus.Publisher, subscriber bus.Subscriber, broadcaster bus.Broadcaster, autenticador auth.Authenticator, proveedor identidad.IdentityProvider, tokens identidad.TokenParser, logger *slog.Logger) (modules []module, idn *identidad.Module, err error) {
	// identidad: hoja del grafo, un pool/rol (svc_identidad). Es destino de las
	// aristas de revocación (operacion/catalogos/reportes) y de la de sesión
	// (bff), así que se construye primero. Su relay de outbox drena
	// `sesion.revocada` al bus real (ADR 29/32) por BusPublisher. IDP es el
	// adaptador de Keycloak (emite, refresca y corta la sesión en el IdP) y
	// TokenParser activa el login (sin él, emitir y refrescar responden 501).
	// IDPAdmin (gobierno, E4-T6/E8-T19) es la administración del mismo adaptador
	// de Keycloak, con su cuenta de servicio IDENTIDAD_KEYCLOAK_ADMIN_* (DEC-073).
	// Lo consume la fachada en proceso Gobierno() que usa el bff; las rutas HTTP
	// nativas de gobierno siguen sin montarse (DEC-137). Si el proveedor no
	// administra, queda nil y lo que toca el IdP responde 503.
	idn, err = identidad.New(identidad.Pools{Identidad: p.identidad}, identidad.Deps{
		IDP:          proveedor,
		IDPAdmin:     identidad.IDPAdminDe(proveedor),
		BusPublisher: busPublisher,
		TokenParser:  tokens,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("construir identidad: %w", err)
	}

	// catalogos: hoja del grafo, un pool/rol. Su única arista saliente es la
	// restringida a identidad para revocación (DEC-051), resuelta en proceso.
	// Recibe el bus para el relay de su outbox: publica catalogo.actualizado,
	// que invalida las cachés de operacion y mensajeria (DT-22).
	cat, err := catalogos.New(catalogos.Pools{Catalogos: p.catalogos}, catalogos.Deps{
		Revocacion:   adapters.NewRevocacionCatalogos(idn.Consultas()),
		BusPublisher: busPublisher,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("construir catalogos: %w", err)
	}

	// operacion: seis pools, uno por rol/esquema (ADR 33; solicitudes, ADR 38 y 39). La arista a
	// catalogos se resuelve con el adaptador en proceso sobre cat.Consultas();
	// la restringida a identidad para revocación, con el adaptador de revocación.
	// Recibe además el Subscriber durable del bus: con él, operacion envuelve su
	// puerto Aptitud con la caché en proceso y abre el consumidor durable de
	// catalogo.actualizado que la invalida (E5-T5). Sin Subscriber el módulo no
	// cachea ni abre el consumidor (arranque standalone sin bus). El mismo
	// adaptador cubre Atomos (lectura por id para armar el roster, E8-T21, y el
	// cliente de la unidad, tracer.41): sin él, crear o cambiar unidades
	// responde 503.
	//
	// Alcance del monitoreo por cliente (DEC-149 #20, #22): con Subscriber,
	// operacion, reportes y mensajeria abren cada uno su durable de
	// alcance.cambiado (operacion-alcance, reportes-alcance, mensajeria-alcance),
	// y con Alcances lo envuelven con la reconstrucción por snapshot + cursor, que
	// deja la réplica not-ready hasta converger. Alcances es la sub-fachada en
	// proceso de identidad, sin adaptador: los tres puertos están tipados con el
	// contrato y el presupuesto de cada llamada lo aplica la reconstrucción, así
	// que lo comparten con su adaptador HTTP (I3) sin duplicarlo aquí.
	alcances := idn.Consultas().Alcances()
	recursos := adapters.NewAptitudRecursos(cat.Consultas())
	op, err := operacion.New(operacion.Pools{
		Viajes:      p.opViajes,
		Asignacion:  p.opAsignacion,
		Bitacora:    p.opBitacora,
		Auditoria:   p.opAuditoria,
		Roster:      p.opRoster,
		Solicitudes: p.opSolicitudes,
	}, operacion.Deps{
		Aptitud:      recursos,
		Atomos:       recursos,
		Revocacion:   adapters.NewRevocacionOperacion(idn.Consultas()),
		Alcances:     alcances,
		Verificador:  autenticador,
		BusPublisher: busPublisher,
		Broadcaster:  broadcaster,
		Subscriber:   subscriber,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("construir operacion: %w", err)
	}

	// reportes: un pool/rol (svc_reportes, ADR 18). Arista a catalogos
	// (dimensiones) y la restringida a identidad para revocación, ambas en proceso.
	// Recibe además el Subscriber durable del bus (bc.durable): con él, reportes
	// construye el consumidor de proyecciones que consume viaje.* y puebla
	// hecho_viaje/hecho_transicion (E6-T1). Sin Subscriber el módulo no abre el
	// consumidor (arranque standalone sin bus).
	rep, err := reportes.New(reportes.Pools{Reportes: p.reportes}, reportes.Deps{
		Catalogos:  adapters.NewReportesCatalogos(cat.Consultas()),
		Revocacion: adapters.NewRevocacionReportes(idn.Consultas()),
		Alcances:   alcances,
		Subscriber: subscriber,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("construir reportes: %w", err)
	}

	// mensajeria: dos pools del rol svc_mensajeria (Chat y Despacho). En V1 no hay
	// worker de despacho (DEC-023), así que ambos se cablean con el MISMO pool:
	// Chat y Despacho son el mismo rol, no se viola I1 (la separación es de
	// presupuesto, no de rol), y no se abre una conexión que V1 no ejercita.
	// Upgrade: abrir un segundo pool svc_mensajeria para Despacho cuando el worker
	// de despacho exista. Sus aristas a catalogos y a identidad (revocación) son
	// HTTP por diseño (mensajeria.md (f)); en el compuesto quedan nil en V1, igual
	// que otras deps opcionales del scaffold. La excepción es Alcances
	// (listarAlcances, DEC-149 #20), en proceso como en operacion y reportes: sin
	// ella, su proyección de alcance.cambiado solo se llenaría con eventos nuevos.
	// Recibe el bus para su relay de outbox y sus consumidores.
	msg, err := mensajeria.New(mensajeria.Pools{
		Chat:     p.mensajeria,
		Despacho: p.mensajeria,
	}, mensajeria.Deps{
		Publisher:         busPublisher,
		Subscriber:        subscriber,
		Alcances:          alcances,
		VentanaDisponible: time.Duration(config.GetEnvInt(envMensajeriaDisponibleMinutos, 30)) * time.Minute,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("construir mensajeria: %w", err)
	}

	// bff: sin pool (no es dueño de datos). Aristas en proceso a operacion,
	// identidad, catalogos (E8-T11) y mensajeria (E7). El verificador JWT es el
	// autenticador real o el stub devauth. Recibe el Broadcaster: bff construye
	// internamente su proyección de tombstones, el consumidor de sesion.revocada
	// que la alimenta, la frescura, el fallback a identidad y la reconstrucción
	// por snapshot. Con esto la revocación es efectiva end-to-end.
	proc, err := procesamientoDesdeEnv(os.Getenv(envProcesamientoBaseURL), logger)
	if err != nil {
		return nil, nil, err
	}
	front, err := bff.New(bff.Pools{}, bff.Deps{
		Procesamiento: proc,
		Operacion:     adapters.NewBFFOperacion(op.Consultas()),
		Identidad:     adapters.NewBFFIdentidad(idn.Consultas()),
		Catalogos:     adapters.NewBFFCatalogos(cat.Consultas(), cat.Comandos()),
		Mensajeria:    adapters.NewBFFMensajeria(msg.Emergencias(), msg.Conversaciones()),
		Reportes:      adapters.NewBFFReportes(rep.Consultas()),
		Verificador:   autenticador,
		Broadcaster:   broadcaster,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("construir bff: %w", err)
	}

	logger.Info("módulos cableados: identidad + catalogos + operacion + reportes + mensajeria + bff (aristas co-ubicadas en proceso)")
	// identidad va por separado: su Routes tiene otra firma y no se monta
	// (DEC-137). Entra igual en la recolección de Workers.
	return []module{cat, op, rep, msg, front}, idn, nil
}

// errProcesamientoURL es fijo a propósito: solo nombra la variable, nunca el valor.
var errProcesamientoURL = errors.New("PROCESAMIENTO_BASE_URL inválida: se espera una URL http/https con host")

// procesamientoDesdeEnv construye el adaptador HTTP hacia tracking (el desplegable
// que aloja procesamiento, DEC-159) con el presupuesto bff.PresupuestoProcesamiento
// (I3). Sin URL devuelve nil: tracking es opcional y V1 arranca sin él.
func procesamientoDesdeEnv(baseURL string, logger *slog.Logger) (bff.ProcesamientoPort, error) {
	if baseURL == "" {
		logger.Warn("PROCESAMIENTO_BASE_URL sin definir: las posiciones del viaje responderán 503 degradado")
		return nil, nil // nil explícito: un puntero nil tipado rompería el chequeo de bff
	}
	// El error de url.Parse trae la URL cruda (con user:pass@ si los hay), así que
	// ningún error de aquí la repite ni se envuelve con %w.
	u, err := url.Parse(baseURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, errProcesamientoURL
	}
	a, err := bffhttp.NewProcesamientoHTTP(baseURL, &http.Client{Timeout: bff.PresupuestoProcesamiento})
	if err != nil {
		return nil, errProcesamientoURL
	}
	return a, nil
}
