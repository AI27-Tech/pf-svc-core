package adapters

import (
	"context"
	"errors"

	catclient "github.com/AI27-Tech/pf-pkg-contracts/packages/api-client-go/catalogos"
	platformerrors "github.com/AI27-Tech/pf-pkg-platform-go/errors"
	bff "github.com/AI27-Tech/pf-svc-bff"
	catalogos "github.com/AI27-Tech/pf-svc-catalogos"
)

// BFFCatalogosEnProceso es el adaptador EN PROCESO de la arista bff → catalogos
// (puerto bff.CatalogosPort). Vive en pf-svc-core porque es el único repo que ve
// a bff y a catalogos a la vez (00 regla 2); el adaptador HTTP del mismo puerto
// vive en pf-svc-bff/adapters/http y no se cablea cuando catalogos está
// co-ubicado.
//
// Paridad con el adaptador HTTP de bff (I3, ADR 17):
//
//  1. Mismo presupuesto de tiempo: bff.PresupuestoCatalogos, el valor que
//     exporta el consumidor. No se duplica el número.
//  2. Misma taxonomía de error: catalogos.Consultas() devuelve errores de la
//     plataforma ya categorizados, que se propagan; un vencimiento o cancelación
//     del contexto se traduce a Degradado, igual que el DeTransporte del
//     adaptador HTTP de bff.
//  3. Tipos de pf-pkg-contracts (catclient), nunca tipos de internal/ de catalogos.
//
// El parámetro bearer del puerto es para el adaptador HTTP (propaga el header);
// en proceso los claims ya viajan en el ctx, así que se ignora, igual que en
// BFFOperacionEnProceso.
//
// Las escrituras de vehículos y custodios (E8-T21) van por catalogos.Comandos(),
// la superficie de escritura administrativa, separada de la de lectura.
type BFFCatalogosEnProceso struct {
	consultas catalogos.ConsultasAPI
	comandos  catalogos.ComandosAPI
}

var _ bff.CatalogosPort = (*BFFCatalogosEnProceso)(nil)

// NewBFFCatalogos construye el adaptador en proceso sobre las superficies
// Consultas() y Comandos() de catalogos. La raíz lo inyecta en
// bff.Deps.Catalogos.
func NewBFFCatalogos(c catalogos.ConsultasAPI, cmd catalogos.ComandosAPI) *BFFCatalogosEnProceso {
	return &BFFCatalogosEnProceso{consultas: c, comandos: cmd}
}

// ListarClientes reenvía el listado de clientes activos (selector de creación de
// viaje, E8-T11) o, con ids, la lectura por lote de expedientes (organizaciones
// de la administración, tracer.40). Replica el despacho del handler HTTP de
// catalogos: ids y cursor juntos, 400. bearer se ignora en proceso (los claims
// ya van en el ctx).
func (a *BFFCatalogosEnProceso) ListarClientes(ctx context.Context, _ string, params catclient.ListarClientesParams) (*catclient.PaginaClientes, error) {
	ctx, cancel := context.WithTimeout(ctx, bff.PresupuestoCatalogos)
	defer cancel()

	var (
		out *catclient.PaginaClientes
		err error
	)
	switch {
	case params.Ids != nil && params.Cursor != nil:
		err = platformerrors.NewValidacion("ids y cursor son mutuamente excluyentes")
	case params.Ids != nil:
		out, err = a.consultas.ListarClientesPorLote(ctx, *params.Ids)
	default:
		out, err = a.consultas.ListarClientes(ctx, params.Cursor)
	}
	if err != nil {
		return nil, traducirErrorBFFCatalogos(ctx, "ListarClientes", err)
	}
	return out, nil
}

// ListarTiposServicio reenvía el listado del catálogo tipos_servicio (selector
// del wizard de solicitud del cliente, E9-T4) sobre ListarValoresCatalogo con el
// tipo fijo, como el adaptador HTTP de bff. El filtro a activos lo hace el bff al
// recortar. bearer se ignora en proceso (los claims ya van en el ctx).
func (a *BFFCatalogosEnProceso) ListarTiposServicio(ctx context.Context, _ string, params catclient.ListarValoresCatalogoParams) (*catclient.PaginaValoresCatalogo, error) {
	ctx, cancel := context.WithTimeout(ctx, bff.PresupuestoCatalogos)
	defer cancel()

	out, err := a.consultas.ListarValoresCatalogo(ctx, catclient.TiposServicio, params.Cursor)
	if err != nil {
		return nil, traducirErrorBFFCatalogos(ctx, "ListarTiposServicio", err)
	}
	return out, nil
}

// ListarGps reenvía el listado de dispositivos GPS activos (selector de la ficha
// técnica, E8-T12). Como ListarClientes, catalogos toma solo el cursor.
func (a *BFFCatalogosEnProceso) ListarGps(ctx context.Context, _ string, params catclient.ListarGpsParams) (*catclient.PaginaGps, error) {
	ctx, cancel := context.WithTimeout(ctx, bff.PresupuestoCatalogos)
	defer cancel()

	out, err := a.consultas.ListarGps(ctx, params.Cursor)
	if err != nil {
		return nil, traducirErrorBFFCatalogos(ctx, "ListarGps", err)
	}
	return out, nil
}

// --- Vehículos y custodios de /catalogos (adelanto de E8-T16, DEC-142 #6) ---
// La guarda de rol la aplica el handler del bff antes de llamar. Los listados
// replican el despacho del handler HTTP de catalogos: con ids, lectura por lote;
// ids y cursor juntos, 400.

// ListarVehiculos reenvía el listado (o el lote por ids) de vehículos vigentes.
func (a *BFFCatalogosEnProceso) ListarVehiculos(ctx context.Context, _ string, params catclient.ListarVehiculosParams) (*catclient.PaginaVehiculos, error) {
	ctx, cancel := context.WithTimeout(ctx, bff.PresupuestoCatalogos)
	defer cancel()

	var (
		out *catclient.PaginaVehiculos
		err error
	)
	switch {
	case params.Ids != nil && params.Cursor != nil:
		err = platformerrors.NewValidacion("ids y cursor son mutuamente excluyentes")
	case params.Ids != nil:
		out, err = a.consultas.ListarVehiculosPorLote(ctx, *params.Ids)
	default:
		out, err = a.consultas.ListarVehiculos(ctx, params.Cursor)
	}
	if err != nil {
		return nil, traducirErrorBFFCatalogos(ctx, "ListarVehiculos", err)
	}
	return out, nil
}

// CrearVehiculo reenvía el alta de un vehículo de la flota (sin cliente, DEC-143).
func (a *BFFCatalogosEnProceso) CrearVehiculo(ctx context.Context, _ string, body catclient.VehiculoEntrada) (*catclient.Vehiculo, error) {
	ctx, cancel := context.WithTimeout(ctx, bff.PresupuestoCatalogos)
	defer cancel()

	out, err := a.comandos.CrearVehiculo(ctx, body)
	if err != nil {
		return nil, traducirErrorBFFCatalogos(ctx, "CrearVehiculo", err)
	}
	return out, nil
}

// ActualizarVehiculo reenvía la edición de un vehículo (nueva versión vigente).
func (a *BFFCatalogosEnProceso) ActualizarVehiculo(ctx context.Context, _ string, id catclient.Id, body catclient.VehiculoCambios) (*catclient.Vehiculo, error) {
	ctx, cancel := context.WithTimeout(ctx, bff.PresupuestoCatalogos)
	defer cancel()

	out, err := a.comandos.ActualizarVehiculo(ctx, id, body)
	if err != nil {
		return nil, traducirErrorBFFCatalogos(ctx, "ActualizarVehiculo", err)
	}
	return out, nil
}

// ListarCustodios reenvía el listado (o el lote por ids) de custodios vigentes.
func (a *BFFCatalogosEnProceso) ListarCustodios(ctx context.Context, _ string, params catclient.ListarCustodiosParams) (*catclient.PaginaCustodios, error) {
	ctx, cancel := context.WithTimeout(ctx, bff.PresupuestoCatalogos)
	defer cancel()

	var (
		out *catclient.PaginaCustodios
		err error
	)
	switch {
	case params.Ids != nil && params.Cursor != nil:
		err = platformerrors.NewValidacion("ids y cursor son mutuamente excluyentes")
	case params.Ids != nil:
		out, err = a.consultas.ListarCustodiosPorLote(ctx, *params.Ids)
	default:
		out, err = a.consultas.ListarCustodios(ctx, params.Cursor)
	}
	if err != nil {
		return nil, traducirErrorBFFCatalogos(ctx, "ListarCustodios", err)
	}
	return out, nil
}

// CrearCustodio reenvía el alta de un custodio.
func (a *BFFCatalogosEnProceso) CrearCustodio(ctx context.Context, _ string, body catclient.CustodioEntrada) (*catclient.Custodio, error) {
	ctx, cancel := context.WithTimeout(ctx, bff.PresupuestoCatalogos)
	defer cancel()

	out, err := a.comandos.CrearCustodio(ctx, body)
	if err != nil {
		return nil, traducirErrorBFFCatalogos(ctx, "CrearCustodio", err)
	}
	return out, nil
}

// ActualizarCustodio reenvía la edición de un custodio (nueva versión vigente).
func (a *BFFCatalogosEnProceso) ActualizarCustodio(ctx context.Context, _ string, id catclient.Id, body catclient.CustodioCambios) (*catclient.Custodio, error) {
	ctx, cancel := context.WithTimeout(ctx, bff.PresupuestoCatalogos)
	defer cancel()

	out, err := a.comandos.ActualizarCustodio(ctx, id, body)
	if err != nil {
		return nil, traducirErrorBFFCatalogos(ctx, "ActualizarCustodio", err)
	}
	return out, nil
}

// --- Expediente de la organización cliente (tracer.40, E8-T19) ---
// La guarda de rol y la de organización desactivada las aplica el bff.

// CrearCliente reenvía el alta idempotente por id: creado es false si ya existía.
func (a *BFFCatalogosEnProceso) CrearCliente(ctx context.Context, _ string, id catclient.Id, body catclient.ClienteEntrada) (*catclient.Cliente, bool, error) {
	ctx, cancel := context.WithTimeout(ctx, bff.PresupuestoCatalogos)
	defer cancel()

	out, creado, err := a.comandos.CrearCliente(ctx, id, body)
	if err != nil {
		return nil, false, traducirErrorBFFCatalogos(ctx, "CrearCliente", err)
	}
	return out, creado, nil
}

// ActualizarCliente reenvía la edición del expediente (nueva versión vigente).
func (a *BFFCatalogosEnProceso) ActualizarCliente(ctx context.Context, _ string, id catclient.Id, body catclient.ClienteCambios) (*catclient.Cliente, error) {
	ctx, cancel := context.WithTimeout(ctx, bff.PresupuestoCatalogos)
	defer cancel()

	out, err := a.comandos.ActualizarCliente(ctx, id, body)
	if err != nil {
		return nil, traducirErrorBFFCatalogos(ctx, "ActualizarCliente", err)
	}
	return out, nil
}

// --- Umbral de frescura de la posición GPS (DEC-159 #16.12, tracer.52) ---
// catalogos no revisa rol: la guarda de escritura es del bff.

// ObtenerUmbralFrescura reenvía la lectura del umbral (300 s si nadie lo fijó).
func (a *BFFCatalogosEnProceso) ObtenerUmbralFrescura(ctx context.Context, _ string) (*catclient.UmbralFrescura, error) {
	ctx, cancel := context.WithTimeout(ctx, bff.PresupuestoCatalogos)
	defer cancel()

	out, err := a.consultas.ObtenerUmbralFrescura(ctx)
	if err != nil {
		return nil, traducirErrorBFFCatalogos(ctx, "ObtenerUmbralFrescura", err)
	}
	return out, nil
}

// FijarUmbralFrescura reenvía el reemplazo del umbral; un valor fuera de rango es
// Validacion en catalogos y llega al bff como 400.
func (a *BFFCatalogosEnProceso) FijarUmbralFrescura(ctx context.Context, _ string, body catclient.UmbralFrescuraEntrada) (*catclient.UmbralFrescura, error) {
	ctx, cancel := context.WithTimeout(ctx, bff.PresupuestoCatalogos)
	defer cancel()

	out, err := a.comandos.FijarUmbralFrescura(ctx, body)
	if err != nil {
		return nil, traducirErrorBFFCatalogos(ctx, "FijarUmbralFrescura", err)
	}
	return out, nil
}

// --- Umbral de la alerta de pérdida de señal (DEC-166 #5, tracer.55) ---
// Parámetro propio, separado de la frescura. catalogos no revisa rol: la guarda
// (administrador y coordinador) es del bff.

// ObtenerUmbralAlertaSinSenal reenvía la lectura del umbral (90 s si nadie lo fijó, DEC-170 #16, migración 0019 de catalogos).
func (a *BFFCatalogosEnProceso) ObtenerUmbralAlertaSinSenal(ctx context.Context, _ string) (*catclient.UmbralAlertaSinSenal, error) {
	ctx, cancel := context.WithTimeout(ctx, bff.PresupuestoCatalogos)
	defer cancel()

	out, err := a.consultas.ObtenerUmbralAlertaSinSenal(ctx)
	if err != nil {
		return nil, traducirErrorBFFCatalogos(ctx, "ObtenerUmbralAlertaSinSenal", err)
	}
	return out, nil
}

// FijarUmbralAlertaSinSenal reenvía el reemplazo del umbral; un valor fuera de
// rango es Validacion en catalogos y llega al bff como 400.
func (a *BFFCatalogosEnProceso) FijarUmbralAlertaSinSenal(ctx context.Context, _ string, body catclient.UmbralAlertaSinSenalEntrada) (*catclient.UmbralAlertaSinSenal, error) {
	ctx, cancel := context.WithTimeout(ctx, bff.PresupuestoCatalogos)
	defer cancel()

	out, err := a.comandos.FijarUmbralAlertaSinSenal(ctx, body)
	if err != nil {
		return nil, traducirErrorBFFCatalogos(ctx, "FijarUmbralAlertaSinSenal", err)
	}
	return out, nil
}

// --- Enlace de vehículos de Motive (E2-T12, DEC-163, tracer.53) ---
// catalogos no revisa rol: la guarda (administrador, coordinador y
// jefe_operativo) es del bff. Los 400, 404 y 409 con su código llegan como
// errores de la plataforma, igual que por HTTP.

// ObtenerEnlaceMotiveVehiculo reenvía la lectura del enlace vigente del vehículo.
func (a *BFFCatalogosEnProceso) ObtenerEnlaceMotiveVehiculo(ctx context.Context, _ string, vehiculoID catclient.Id) (*catclient.EnlaceMotiveVehiculo, error) {
	ctx, cancel := context.WithTimeout(ctx, bff.PresupuestoCatalogos)
	defer cancel()

	out, err := a.consultas.ObtenerEnlaceMotiveVehiculo(ctx, vehiculoID)
	if err != nil {
		return nil, traducirErrorBFFCatalogos(ctx, "ObtenerEnlaceMotiveVehiculo", err)
	}
	return out, nil
}

// CrearEnlaceMotive reenvía el alta del enlace (201 por HTTP).
func (a *BFFCatalogosEnProceso) CrearEnlaceMotive(ctx context.Context, _ string, vehiculoID catclient.Id, body catclient.EnlaceMotiveEntrada) (*catclient.EnlaceMotive, error) {
	ctx, cancel := context.WithTimeout(ctx, bff.PresupuestoCatalogos)
	defer cancel()

	out, err := a.comandos.CrearEnlaceMotive(ctx, vehiculoID, body)
	if err != nil {
		return nil, traducirErrorBFFCatalogos(ctx, "CrearEnlaceMotive", err)
	}
	return out, nil
}

// CambiarEnlaceMotive reenvía el cambio: cierra la vigencia y abre otra.
func (a *BFFCatalogosEnProceso) CambiarEnlaceMotive(ctx context.Context, _ string, vehiculoID catclient.Id, body catclient.EnlaceMotiveEntrada) (*catclient.EnlaceMotive, error) {
	ctx, cancel := context.WithTimeout(ctx, bff.PresupuestoCatalogos)
	defer cancel()

	out, err := a.comandos.CambiarEnlaceMotive(ctx, vehiculoID, body)
	if err != nil {
		return nil, traducirErrorBFFCatalogos(ctx, "CambiarEnlaceMotive", err)
	}
	return out, nil
}

// QuitarEnlaceMotive reenvía el cierre de la vigencia sin borrarla.
func (a *BFFCatalogosEnProceso) QuitarEnlaceMotive(ctx context.Context, _ string, vehiculoID catclient.Id) error {
	ctx, cancel := context.WithTimeout(ctx, bff.PresupuestoCatalogos)
	defer cancel()

	if err := a.comandos.QuitarEnlaceMotive(ctx, vehiculoID); err != nil {
		return traducirErrorBFFCatalogos(ctx, "QuitarEnlaceMotive", err)
	}
	return nil
}

// ListarEnlacesMotive reenvía el listado paginado por enlace_id. Replica el
// default del handler HTTP de catalogos: solo_vigentes ausente es true.
func (a *BFFCatalogosEnProceso) ListarEnlacesMotive(ctx context.Context, _ string, params catclient.ListarEnlacesMotiveParams) (*catclient.PaginaEnlacesMotive, error) {
	ctx, cancel := context.WithTimeout(ctx, bff.PresupuestoCatalogos)
	defer cancel()

	soloVigentes := params.SoloVigentes == nil || *params.SoloVigentes
	out, err := a.consultas.ListarEnlacesMotive(ctx, params.Cursor, soloVigentes)
	if err != nil {
		return nil, traducirErrorBFFCatalogos(ctx, "ListarEnlacesMotive", err)
	}
	return out, nil
}

// traducirErrorBFFCatalogos mantiene la taxonomía del adaptador HTTP de bff: un
// vencimiento del presupuesto o cancelación del contexto se traduce a Degradado;
// cualquier otro error de catalogos.Consultas() ya es un PlatformError
// categorizado y se propaga.
func traducirErrorBFFCatalogos(ctx context.Context, op string, err error) error {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) || ctx.Err() != nil {
		return platformerrors.NewDegradadoErr(err, "bff: %s contra catalogos (en proceso) falló", op)
	}
	return err
}
