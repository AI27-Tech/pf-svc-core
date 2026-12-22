package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/AI27-Tech/pf-pkg-platform-go/auth"
	"github.com/AI27-Tech/pf-pkg-platform-go/bus"
	busmem "github.com/AI27-Tech/pf-pkg-platform-go/bus/memory"
	"github.com/AI27-Tech/pf-pkg-platform-go/worker"
	"github.com/AI27-Tech/pf-svc-core/internal/busregistry"
	identidad "github.com/AI27-Tech/pf-svc-identidad"
)

// autenticadorNulo satisface auth.Authenticator sin verificar nada. Basta para
// construir los módulos en un test de cableado: no se ejercita ninguna ruta.
type autenticadorNulo struct{}

func (autenticadorNulo) VerifyToken(context.Context, string) (*auth.Claims, error) {
	return &auth.Claims{}, nil
}

// nombresDeWorkers recolecta los Name() de los workers de todos los módulos,
// igual que run() antes de pasarlos a RunGroup. En RunGroup cada uno se registra
// en readiness como "worker:"+Name().
//
// El memory.Bus hace de Publisher, Subscriber y Broadcaster a la vez, así que el
// mismo objeto se pasa por los tres puertos. Pools vacíos: ningún New toca su
// pool al construir (se verifica en los repos de cada módulo). Con conSubscriber
// en false se pasa un Subscriber nil, que representa el arranque sin consumo de
// bus en reportes.
func nombresDeWorkers(t *testing.T, b *busmem.Bus, conSubscriber bool) []string {
	t.Helper()
	var nombres []string
	for _, w := range workersDe(t, b, conSubscriber) {
		nombres = append(nombres, w.Name())
	}
	return nombres
}

// workersDe construye los módulos como run() y devuelve los workers que run()
// pasa a RunGroup (sin los del bus de la raíz).
func workersDe(t *testing.T, b *busmem.Bus, conSubscriber bool) []worker.Worker {
	t.Helper()
	t.Setenv(envMensajeriaBaseURL, "http://mensajeria:8080")
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	var sub bus.Subscriber
	if conSubscriber {
		sub = b
	}
	modules, idn, err := construirModulos(pools{}, b, sub, b, autenticadorNulo{}, idpDePrueba(t), nil, logger)
	if err != nil {
		t.Fatalf("construirModulos: %v", err)
	}
	var ws []worker.Worker
	for _, m := range modules {
		ws = append(ws, m.Workers()...)
	}
	return append(ws, idn.Workers()...)
}

// TestAlcanceWorkersConReconstruccion (DEC-149 #20): con Subscriber, operacion,
// y reportes aportan su worker de alcance.cambiado y entran al grupo
// que arranca run(). Que cada uno salga con el nombre de la reconstrucción
// ("<modulo>-alcance", no "bus-durable:...") y not-ready antes de converger
// prueba que recibió Deps.Alcances: sin él, el worker sería la suscripción
// desnuda. RunGroup registra ese Ready como "worker:<nombre>" en la readiness
// del proceso, así que la réplica no recibe tráfico hasta cargar el snapshot.
func TestAlcanceWorkersConReconstruccion(t *testing.T) {
	con := map[string]worker.Worker{}
	var nombres []string
	for _, w := range workersDe(t, busmem.Nuevo(busregistry.Nuevo(), busmem.Opciones{}), true) {
		con[w.Name()] = w
		nombres = append(nombres, w.Name())
	}
	for _, nombre := range []string{"operacion-alcance", "reportes-alcance"} {
		w, ok := con[nombre]
		if !ok {
			t.Errorf("falta el worker %q entre %v", nombre, nombres)
			continue
		}
		err := w.Ready(context.Background())
		if err == nil || !strings.Contains(err.Error(), "reconstrucción de alcance") {
			t.Errorf("%s: Ready = %v; se esperaba not-ready de la reconstrucción", nombre, err)
		}
	}

	sin := nombresDeWorkers(t, busmem.Nuevo(busregistry.Nuevo(), busmem.Opciones{}), false)
	if contieneSubcadena(sin, "-alcance") {
		t.Fatalf("sin Subscriber no debía haber consumidores de alcance; sin=%v", sin)
	}

	// Los nombres no chocan: RunGroup rechaza un nombre duplicado al arrancar.
	if todos := workersDe(t, busmem.Nuevo(busregistry.Nuevo(), busmem.Opciones{}), true); len(con) != len(todos) {
		t.Fatalf("hay nombres de worker duplicados: %d nombres para %d workers", len(con), len(todos))
	}
}

// TestReportesConsumeConSubscriber verifica el cableado del Paso 3 (E6-T1): con
// un Subscriber inyectado, core construye reportes de modo que su consumidor
// durable de proyecciones entra en la recolección de Workers; sin Subscriber,
// reportes no aporta ese worker. El nombre se comprueba por substring para no
// acoplarse al prefijo del transporte.
//
// NOTA: con la llegada de E5-T5, operacion también abre un consumidor durable
// cuando hay Subscriber, así que el delta TOTAL de workers con/sin Subscriber ya
// no es 1. Por eso la aserción es por consumidor (presencia/ausencia del de
// reportes), no sobre el conteo total; el de operacion se cubre en
// TestOperacionConsumeCatalogosConSubscriber.
func TestReportesConsumeConSubscriber(t *testing.T) {
	busCon := busmem.Nuevo(busregistry.Nuevo(), busmem.Opciones{})
	busSin := busmem.Nuevo(busregistry.Nuevo(), busmem.Opciones{})

	con := nombresDeWorkers(t, busCon, true)
	sin := nombresDeWorkers(t, busSin, false)

	// El worker del consumidor durable de reportes se suscribe con durableName
	// "reportes" (Paso 2). Se busca por substring para no acoplarse al prefijo que
	// cada transporte da al nombre (NATS y el bus en memoria usan
	// "bus-durable:reportes"; una variante vieja usaba solo "reportes").
	if !contieneSubcadena(con, "reportes") {
		t.Fatalf("no se encontró el consumidor de reportes entre %v", con)
	}
	if contieneSubcadena(sin, "reportes") {
		t.Fatalf("sin Subscriber, reportes no debía aportar un worker; sin=%v", sin)
	}
}

// TestOperacionConsumeCatalogosConSubscriber verifica el cableado de E5-T5: con
// un Subscriber inyectado, core construye operacion de modo que su consumidor
// durable de catalogo.actualizado (que invalida la caché de aptitud) entra en la
// recolección de Workers; sin Subscriber, operacion no aporta ese worker. Se
// busca por substring ("operacion-catalogos") para no acoplarse al prefijo del
// transporte ("bus-durable:operacion-catalogos").
func TestOperacionConsumeCatalogosConSubscriber(t *testing.T) {
	busCon := busmem.Nuevo(busregistry.Nuevo(), busmem.Opciones{})
	busSin := busmem.Nuevo(busregistry.Nuevo(), busmem.Opciones{})

	con := nombresDeWorkers(t, busCon, true)
	sin := nombresDeWorkers(t, busSin, false)

	if !contieneSubcadena(con, "operacion-catalogos") {
		t.Fatalf("no se encontró el consumidor de catálogos de operacion entre %v", con)
	}
	if contieneSubcadena(sin, "operacion-catalogos") {
		t.Fatalf("sin Subscriber, operacion no debía aportar el consumidor de catálogos; sin=%v", sin)
	}
}

// TestCatalogosAportaRelay (DT-22): core le pasa el bus a catalogos, así que su
// relay de outbox entra en la recolección de Workers y catalogo.actualizado
// llega al consumidor de operacion.
func TestCatalogosAportaRelay(t *testing.T) {
	nombres := nombresDeWorkers(t, busmem.Nuevo(busregistry.Nuevo(), busmem.Opciones{}), true)
	if !contieneSubcadena(nombres, "outbox-relay:catalogos") {
		t.Fatalf("no se encontró el relay de outbox de catalogos entre %v", nombres)
	}
	// E2-T12: el republicador de enlaces de Motive siembra enlace_motive.cambiado.
	if !contieneSubcadena(nombres, "republicar-enlaces:catalogos") {
		t.Fatalf("no se encontró el republicador de enlaces de catalogos entre %v", nombres)
	}
}

// TestCoreNoAbreWorkersDeMensajeria (E0-T14, ADR 17): mensajeria corre como su
// propio desplegable, con su relay de outbox y sus consumidores. Si core abriera
// alguno, habría dos relays sobre el mismo esquema y los durables se disputarían.
func TestCoreNoAbreWorkersDeMensajeria(t *testing.T) {
	for _, conSub := range []bool{true, false} {
		nombres := nombresDeWorkers(t, busmem.Nuevo(busregistry.Nuevo(), busmem.Opciones{}), conSub)
		if contieneSubcadena(nombres, "mensajeria") {
			t.Errorf("conSubscriber=%v: core no debe abrir workers de mensajeria; nombres=%v", conSub, nombres)
		}
	}
}

// TestMensajeriaDesdeEnv: MENSAJERIA_BASE_URL es obligatoria. Sin ella, o inválida,
// falla al arrancar con un error fijo que nombra la variable y no filtra el valor.
func TestMensajeriaDesdeEnv(t *testing.T) {
	p, err := mensajeriaDesdeEnv("http://mensajeria:8080")
	if err != nil || p == nil {
		t.Fatalf("con URL: se esperaba adaptador, llegó (%v, %v)", p, err)
	}
	for _, u := range []string{"", "http://usr-x:s3cr3t@host:abc/x", "http://usr-x:s3cr3t@mensajeria:8080", "http://usr-x@mensajeria:8080", "http://us er:s3cr3t@h", "mensajeria:8080", "ftp://mensajeria", "http://", "/solo/ruta"} {
		p, err := mensajeriaDesdeEnv(u)
		if err == nil || p != nil {
			t.Fatalf("%q: se esperaba error, llegó (%v, %v)", u, p, err)
		}
		if !strings.Contains(err.Error(), envMensajeriaBaseURL) {
			t.Errorf("%q: el error no nombra la variable: %v", u, err)
		}
		// Ningún error repite el usuario ni la contraseña del valor.
		for _, secreto := range []string{"usr-x", "s3cr3t"} {
			if strings.Contains(u, secreto) && strings.Contains(err.Error(), secreto) {
				t.Errorf("%q: el error filtra %q: %v", u, secreto, err)
			}
		}
	}
}

// TestMensajeriaHTTPPropagaBearer conserva en CI la costura core → mensajeria que
// el humo ya no cubre (E0-T14): el adaptador que arma core llama a un servidor
// que simula mensajeria, con el Bearer del usuario y la ruta del contrato. No
// prueba a mensajeria real (otro desplegable): eso queda en el arnés manual.
func TestMensajeriaHTTPPropagaBearer(t *testing.T) {
	var ruta, authz string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ruta, authz = r.URL.Path, r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	p, err := mensajeriaDesdeEnv(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	id := uuid.New()
	if _, err := p.ObtenerConversacion(context.Background(), "Bearer tok-usuario", id); err != nil {
		t.Fatalf("ObtenerConversacion: %v", err)
	}
	if want := "/api/v1/conversaciones/" + id.String(); ruta != want {
		t.Errorf("ruta = %q, se esperaba %q", ruta, want)
	}
	if authz != "Bearer tok-usuario" {
		t.Errorf("Authorization = %q, se esperaba el Bearer del usuario", authz)
	}
}

func contieneSubcadena(xs []string, sub string) bool {
	for _, x := range xs {
		if strings.Contains(x, sub) {
			return true
		}
	}
	return false
}

// TestMontarRutasSoloBFF: con los módulos reales, montar las rutas no hace panic
// y el mux público sirve solo los patrones de bff (única puerta pública). bff y
// los módulos publican patrones repetidos (GET /api/v1/clientes, POST
// .../transiciones, la bandeja); como solo bff monta, no chocan.
func TestMontarRutasSoloBFF(t *testing.T) {
	publico := muxPublico(t)

	casos := []struct{ metodo, ruta, patron string }{
		{"GET", "/api/v1/clientes", "GET /api/v1/clientes"},
		{"POST", "/api/v1/viajes/x/transiciones", "POST /api/v1/viajes/{id}/transiciones"},
		{"GET", "/api/v1/catalogos/tipos-servicio", "GET /api/v1/catalogos/tipos-servicio"},
		{"GET", "/api/v1/bandeja/trabajo", "GET /api/v1/bandeja/trabajo"},
		{"POST", "/api/v1/conversaciones/x/atendida", "POST /api/v1/conversaciones/{id}/atendida"},
		{"POST", "/api/v1/viajes/x/asignacion", "POST /api/v1/viajes/{id}/asignacion"},
		{"GET", "/api/v1/viajes/x/detalle", "GET /api/v1/viajes/{id}/detalle"},
		// Flujo interno, grupo 2: ya lo sirve bff.
		{"GET", "/api/v1/unidades", "GET /api/v1/unidades"},
		{"PATCH", "/api/v1/viajes/x/fecha-hora", "PATCH /api/v1/viajes/{id}/fecha-hora"},
		{"GET", "/api/v1/viajes/x/incidencias", "GET /api/v1/viajes/{id}/incidencias"},
		{"GET", "/api/v1/viajes/x/ficha", "GET /api/v1/viajes/{id}/ficha"},
		{"PATCH", "/api/v1/viajes/x/ficha", "PATCH /api/v1/viajes/{id}/ficha"},
		{"GET", "/api/v1/gps", "GET /api/v1/gps"},
		// Roster y flota (E8-T21, tracer.39): ya los sirve bff.
		{"POST", "/api/v1/unidades", "POST /api/v1/unidades"},
		{"GET", "/api/v1/unidades/x", "GET /api/v1/unidades/{id}"},
		{"PATCH", "/api/v1/unidades/x", "PATCH /api/v1/unidades/{id}"},
		{"POST", "/api/v1/vehiculos", "POST /api/v1/vehiculos"},
		{"PATCH", "/api/v1/vehiculos/x", "PATCH /api/v1/vehiculos/{id}"},
		{"GET", "/api/v1/custodios", "GET /api/v1/custodios"},
		{"POST", "/api/v1/custodios", "POST /api/v1/custodios"},
		// Sesión: la sirve el bff sobre la fachada en proceso de identidad (DEC-137).
		{"POST", "/api/v1/sesion", "POST /api/v1/sesion"},
		{"POST", "/api/v1/sesion/refresh", "POST /api/v1/sesion/refresh"},
		{"DELETE", "/api/v1/sesion", "DELETE /api/v1/sesion"},
	}
	for _, c := range casos {
		_, patron := publico.Handler(httptest.NewRequest(c.metodo, c.ruta, nil))
		if patron != c.patron {
			t.Errorf("%s %s: patrón = %q; se esperaba %q", c.metodo, c.ruta, patron, c.patron)
		}
	}
}

// TestRutaNativaSinBFFEs404: una ruta nativa de un módulo que bff no sirve ya no
// es pública. Antes caía al mux interno y llegaba al módulo; ahora el mux público
// responde 404 sin tocarlo.
func TestRutaNativaSinBFFEs404(t *testing.T) {
	publico := muxPublico(t)

	nativas := []struct{ metodo, ruta string }{
		{"POST", "/api/v1/viajes/00000000-0000-0000-0000-000000000000/descargas"}, // operacion: registrarDescargaViaje
		{"GET", "/api/v1/vehiculos/00000000-0000-0000-0000-000000000000/aptitud"}, // catalogos: aptitud de vehículo
		{"POST", "/api/v1/contratos"},                    // catalogos: alta de contrato
		{"GET", "/api/v1/catalogos-tipo/tipos_servicio"}, // catalogos: valores por tipo
		// identidad tampoco es pública (DEC-137).
		{"POST", "/api/v1/sesiones"},
		{"POST", "/api/v1/sesiones/refresh"},
		{"DELETE", "/api/v1/sesiones/00000000-0000-0000-0000-000000000000"},
		{"GET", "/api/v1/sesiones/revocadas"},
		{"GET", "/api/v1/sesiones/00000000-0000-0000-0000-000000000000"},
		// listarAlcances es solo para servicio interno (DEC-149 #20): las
		// proyecciones de core lo leen en proceso, nunca por el mux público.
		{"GET", "/api/v1/alcances"},
	}
	for _, n := range nativas {
		rec := httptest.NewRecorder()
		publico.ServeHTTP(rec, httptest.NewRequest(n.metodo, n.ruta, nil))
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s %s = %d; se esperaba 404 (no es ruta de bff)", n.metodo, n.ruta, rec.Code)
		}
	}
}

// muxPublico construye los módulos reales y monta sus rutas como run().
func muxPublico(t *testing.T) *http.ServeMux {
	t.Helper()
	publico, _ := muxPublicoEIdentidad(t)
	return publico
}

// muxPublicoEIdentidad es muxPublico y además devuelve el módulo identidad.
func muxPublicoEIdentidad(t *testing.T) (*http.ServeMux, *identidad.Module) {
	t.Helper()
	t.Setenv(envMensajeriaBaseURL, "http://mensajeria:8080")
	b := busmem.Nuevo(busregistry.Nuevo(), busmem.Opciones{})
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	modules, idn, err := construirModulos(pools{}, b, b, b, autenticadorNulo{}, idpDePrueba(t), nil, logger)
	if err != nil {
		t.Fatalf("construirModulos: %v", err)
	}
	publico := http.NewServeMux()
	montarRutas(publico, modules)
	return publico, idn
}

// TestAdministracionConIDPAdmin (tracer.40, E8-T19): core le pasa a identidad la
// administración del adaptador de Keycloak, y el bff sirve la administración de
// usuarios y organizaciones sobre la fachada en proceso.
//
// Que identidad recibió IDPAdmin se observa en su Routes, que solo monta el
// gobierno con IDPAdmin; ese mux es de la prueba, en core no se monta (DEC-137).
// Las rutas del bff deben responder algo distinto de 404 (no montada) y de 501
// (sin cablear); con el autenticador nulo no hay sesión, así que no llegan a
// tocar la base.
func TestAdministracionConIDPAdmin(t *testing.T) {
	publico, idn := muxPublicoEIdentidad(t)

	nativo := http.NewServeMux()
	idn.Routes(nativo, autenticadorNulo{}, nil)
	if _, patron := nativo.Handler(httptest.NewRequest("POST", "/api/v1/sujetos", nil)); patron != "POST /api/v1/sujetos" {
		t.Fatalf("identidad no montó el gobierno (patrón %q): IDPAdmin no llegó a identidad.Deps", patron)
	}
	// identidad sí sirve listarAlcances en su modo standalone; en core no se
	// monta (TestRutaNativaSinBFFEs404), así que no queda expuesto.
	if _, patron := nativo.Handler(httptest.NewRequest("GET", "/api/v1/alcances", nil)); patron != "GET /api/v1/alcances" {
		t.Fatalf("identidad no expone listarAlcances en su mux nativo (patrón %q)", patron)
	}

	const id = "00000000-0000-0000-0000-000000000001"
	rutas := []struct{ metodo, ruta string }{
		{"GET", "/api/v1/sujetos"},
		{"POST", "/api/v1/sujetos"},
		{"GET", "/api/v1/sujetos/" + id},
		{"PATCH", "/api/v1/sujetos/" + id},
		{"DELETE", "/api/v1/sujetos/" + id},
		{"POST", "/api/v1/sujetos/" + id + "/reactivacion"},
		{"PUT", "/api/v1/sujetos/" + id + "/rol"},
		{"POST", "/api/v1/sujetos/" + id + "/revocaciones"},
		{"GET", "/api/v1/sujetos/" + id + "/alcance"},
		{"PUT", "/api/v1/sujetos/" + id + "/alcance/unidades"},
		{"PUT", "/api/v1/sujetos/" + id + "/alcance/clientes"}, // "mis clientes", DEC-149 #18
		{"PUT", "/api/v1/sujetos/" + id + "/alcance/subordinados"},
		{"GET", "/api/v1/organizaciones"},
		{"POST", "/api/v1/organizaciones"},
		{"PATCH", "/api/v1/organizaciones/" + id},
		{"DELETE", "/api/v1/organizaciones/" + id},
	}
	for _, r := range rutas {
		rec := httptest.NewRecorder()
		publico.ServeHTTP(rec, httptest.NewRequest(r.metodo, r.ruta, strings.NewReader("{}")))
		if rec.Code == http.StatusNotFound || rec.Code == http.StatusNotImplemented {
			t.Errorf("%s %s = %d; se esperaba una ruta montada y cableada", r.metodo, r.ruta, rec.Code)
		}
	}
}

// TestProcesamientoDesdeEnv cubre el cableado opcional de tracking (DEC-159): sin
// URL no hay adaptador (nil real, no puntero tipado); con URL sí.
func TestProcesamientoDesdeEnv(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	p, err := procesamientoDesdeEnv("", logger)
	if err != nil || p != nil {
		t.Fatalf("sin URL: se esperaba (nil, nil), llegó (%v, %v)", p, err)
	}
	p, err = procesamientoDesdeEnv("http://tracking:8080", logger)
	if err != nil || p == nil {
		t.Fatalf("con URL: se esperaba adaptador, llegó (%v, %v)", p, err)
	}
}

// TestProcesamientoDesdeEnvURLInvalida: el error es fijo y no filtra la URL ni sus
// credenciales (url.Parse las repite en su mensaje); sin esquema http/https o sin
// host falla al arrancar, no en la primera petición.
func TestProcesamientoDesdeEnvURLInvalida(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	for _, u := range []string{"http://user:pass@host:abc/x", "http://us er:pass@h", "tracking:8080", "ftp://tracking", "http://", "/solo/ruta"} {
		p, err := procesamientoDesdeEnv(u, logger)
		if err == nil || p != nil {
			t.Fatalf("%q: se esperaba error, llegó (%v, %v)", u, p, err)
		}
		for _, filtrado := range []string{"user", "pass", u} {
			if strings.Contains(err.Error(), filtrado) {
				t.Errorf("%q: el error filtra %q: %v", u, filtrado, err)
			}
		}
		if errors.Unwrap(err) != nil {
			t.Errorf("%q: el error no debe envolver otro", u)
		}
	}
}

// TestConstruirModulosConYSinProcesamiento verifica que construirModulos arranca
// con y sin PROCESAMIENTO_BASE_URL.
func TestConstruirModulosConYSinProcesamiento(t *testing.T) {
	for _, url := range []string{"", "http://tracking:8080"} {
		t.Setenv(envProcesamientoBaseURL, url)
		if ws := workersDe(t, busmem.Nuevo(busregistry.Nuevo(), busmem.Opciones{}), true); ws == nil {
			t.Fatalf("url %q: sin workers", url)
		}
	}
}
