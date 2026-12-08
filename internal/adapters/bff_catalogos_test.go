package adapters

import (
	"context"
	"testing"
	"time"

	catclient "github.com/AI27-Tech/pf-pkg-contracts/packages/api-client-go/catalogos"
	platformerrors "github.com/AI27-Tech/pf-pkg-platform-go/errors"
	bff "github.com/AI27-Tech/pf-svc-bff"
	catalogos "github.com/AI27-Tech/pf-svc-catalogos"
)

// valoresCatalogoFake implementa solo ListarValoresCatalogo; el resto de
// catalogos.ConsultasAPI queda en la interfaz embebida (nil) y no debe invocarse.
type valoresCatalogoFake struct {
	catalogos.ConsultasAPI
	err         error
	tipoVisto   catclient.TipoCatalogo
	cursorVisto *catclient.Cursor
}

func (f *valoresCatalogoFake) ListarValoresCatalogo(_ context.Context, tipo catclient.TipoCatalogo, cursor *catclient.Cursor) (*catclient.PaginaValoresCatalogo, error) {
	f.tipoVisto, f.cursorVisto = tipo, cursor
	if f.err != nil {
		return nil, f.err
	}
	return &catclient.PaginaValoresCatalogo{}, nil
}

// TestBFFCatalogosListarTiposServicio: el adaptador fija el tipo tipos_servicio,
// reenvía el cursor del bff y propaga la categoría del error de catalogos.
func TestBFFCatalogosListarTiposServicio(t *testing.T) {
	fake := &valoresCatalogoFake{}
	cursor := catclient.Cursor("pagina-2")
	if _, err := NewBFFCatalogos(fake, nil).ListarTiposServicio(context.Background(), "", catclient.ListarValoresCatalogoParams{Cursor: &cursor}); err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if fake.tipoVisto != catclient.TiposServicio {
		t.Fatalf("tipo = %q; se esperaba %q", fake.tipoVisto, catclient.TiposServicio)
	}
	if fake.cursorVisto == nil || *fake.cursorVisto != "pagina-2" {
		t.Fatalf("cursor = %v; se esperaba pagina-2", fake.cursorVisto)
	}

	fake = &valoresCatalogoFake{err: platformerrors.NewProhibido("catalogos: sin facultad")}
	_, err := NewBFFCatalogos(fake, nil).ListarTiposServicio(context.Background(), "", catclient.ListarValoresCatalogoParams{})
	if got := platformerrors.AsCategory(err); got != platformerrors.CategoryProhibido {
		t.Fatalf("categoría = %v; se esperaba Prohibido", got)
	}
}

// gpsFake implementa solo ListarGps; el resto de catalogos.ConsultasAPI queda en
// la interfaz embebida (nil) y no debe invocarse.
type gpsFake struct {
	catalogos.ConsultasAPI
	err         error
	cursorVisto *catclient.Cursor
}

func (f *gpsFake) ListarGps(_ context.Context, cursor *catclient.Cursor) (*catclient.PaginaGps, error) {
	f.cursorVisto = cursor
	if f.err != nil {
		return nil, f.err
	}
	return &catclient.PaginaGps{Items: []catclient.DispositivoGps{}}, nil
}

// TestBFFCatalogosListarGps: el adaptador reenvía el cursor del bff y propaga la
// categoría del error de catalogos (un cursor no UUID es Validacion → 400).
func TestBFFCatalogosListarGps(t *testing.T) {
	fake := &gpsFake{}
	cursor := catclient.Cursor("pagina-3")
	if _, err := NewBFFCatalogos(fake, nil).ListarGps(context.Background(), "", catclient.ListarGpsParams{Cursor: &cursor}); err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if fake.cursorVisto == nil || *fake.cursorVisto != "pagina-3" {
		t.Fatalf("cursor = %v; se esperaba pagina-3", fake.cursorVisto)
	}

	fake = &gpsFake{err: platformerrors.NewValidacion("catalogos: cursor inválido")}
	_, err := NewBFFCatalogos(fake, nil).ListarGps(context.Background(), "", catclient.ListarGpsParams{})
	if got := platformerrors.AsCategory(err); got != platformerrors.CategoryValidacion {
		t.Fatalf("categoría = %v; se esperaba Validacion", got)
	}
}

// flotaFake implementa las lecturas y escrituras de vehículos y custodios
// (E8-T21); el resto de las dos superficies queda en las interfaces embebidas
// (nil) y no debe invocarse. Registra qué método se llamó y el contexto.
type flotaFake struct {
	catalogos.ConsultasAPI
	catalogos.ComandosAPI
	err      error
	llamado  string
	ctxVisto context.Context
	// Argumentos del listado de enlaces de Motive.
	cursorVisto  *catclient.Cursor
	soloVigentes bool
}

func (f *flotaFake) ver(ctx context.Context, metodo string) error {
	f.llamado, f.ctxVisto = metodo, ctx
	return f.err
}

func (f *flotaFake) ListarVehiculos(ctx context.Context, _ *catclient.Cursor) (*catclient.PaginaVehiculos, error) {
	return &catclient.PaginaVehiculos{}, f.ver(ctx, "ListarVehiculos")
}

func (f *flotaFake) ListarVehiculosPorLote(ctx context.Context, _ []catclient.Id) (*catclient.PaginaVehiculos, error) {
	return &catclient.PaginaVehiculos{}, f.ver(ctx, "ListarVehiculosPorLote")
}

func (f *flotaFake) CrearVehiculo(ctx context.Context, _ catclient.VehiculoEntrada) (*catclient.Vehiculo, error) {
	return &catclient.Vehiculo{}, f.ver(ctx, "CrearVehiculo")
}

func (f *flotaFake) ActualizarVehiculo(ctx context.Context, _ catclient.Id, _ catclient.VehiculoCambios) (*catclient.Vehiculo, error) {
	return &catclient.Vehiculo{}, f.ver(ctx, "ActualizarVehiculo")
}

func (f *flotaFake) ListarCustodios(ctx context.Context, _ *catclient.Cursor) (*catclient.PaginaCustodios, error) {
	return &catclient.PaginaCustodios{}, f.ver(ctx, "ListarCustodios")
}

func (f *flotaFake) ListarCustodiosPorLote(ctx context.Context, _ []catclient.Id) (*catclient.PaginaCustodios, error) {
	return &catclient.PaginaCustodios{}, f.ver(ctx, "ListarCustodiosPorLote")
}

func (f *flotaFake) CrearCustodio(ctx context.Context, _ catclient.CustodioEntrada) (*catclient.Custodio, error) {
	return &catclient.Custodio{}, f.ver(ctx, "CrearCustodio")
}

func (f *flotaFake) ActualizarCustodio(ctx context.Context, _ catclient.Id, _ catclient.CustodioCambios) (*catclient.Custodio, error) {
	return &catclient.Custodio{}, f.ver(ctx, "ActualizarCustodio")
}

func (f *flotaFake) ListarClientes(ctx context.Context, _ *catclient.Cursor) (*catclient.PaginaClientes, error) {
	return &catclient.PaginaClientes{}, f.ver(ctx, "ListarClientes")
}

func (f *flotaFake) ListarClientesPorLote(ctx context.Context, _ []catclient.Id) (*catclient.PaginaClientes, error) {
	return &catclient.PaginaClientes{}, f.ver(ctx, "ListarClientesPorLote")
}

func (f *flotaFake) CrearCliente(ctx context.Context, _ catclient.Id, _ catclient.ClienteEntrada) (*catclient.Cliente, bool, error) {
	return &catclient.Cliente{}, true, f.ver(ctx, "CrearCliente")
}

func (f *flotaFake) ObtenerUmbralFrescura(ctx context.Context) (*catclient.UmbralFrescura, error) {
	return &catclient.UmbralFrescura{}, f.ver(ctx, "ObtenerUmbralFrescura")
}

func (f *flotaFake) ObtenerUmbralAlertaSinSenal(ctx context.Context) (*catclient.UmbralAlertaSinSenal, error) {
	return &catclient.UmbralAlertaSinSenal{}, f.ver(ctx, "ObtenerUmbralAlertaSinSenal")
}

func (f *flotaFake) FijarUmbralAlertaSinSenal(ctx context.Context, _ catclient.UmbralAlertaSinSenalEntrada) (*catclient.UmbralAlertaSinSenal, error) {
	return &catclient.UmbralAlertaSinSenal{}, f.ver(ctx, "FijarUmbralAlertaSinSenal")
}

func (f *flotaFake) FijarUmbralFrescura(ctx context.Context, _ catclient.UmbralFrescuraEntrada) (*catclient.UmbralFrescura, error) {
	return &catclient.UmbralFrescura{}, f.ver(ctx, "FijarUmbralFrescura")
}

func (f *flotaFake) ObtenerEnlaceMotiveVehiculo(ctx context.Context, _ catclient.Id) (*catclient.EnlaceMotiveVehiculo, error) {
	return &catclient.EnlaceMotiveVehiculo{}, f.ver(ctx, "ObtenerEnlaceMotiveVehiculo")
}

func (f *flotaFake) CrearEnlaceMotive(ctx context.Context, _ catclient.Id, _ catclient.EnlaceMotiveEntrada) (*catclient.EnlaceMotive, error) {
	return &catclient.EnlaceMotive{}, f.ver(ctx, "CrearEnlaceMotive")
}

func (f *flotaFake) CambiarEnlaceMotive(ctx context.Context, _ catclient.Id, _ catclient.EnlaceMotiveEntrada) (*catclient.EnlaceMotive, error) {
	return &catclient.EnlaceMotive{}, f.ver(ctx, "CambiarEnlaceMotive")
}

func (f *flotaFake) QuitarEnlaceMotive(ctx context.Context, _ catclient.Id) error {
	return f.ver(ctx, "QuitarEnlaceMotive")
}

func (f *flotaFake) ListarEnlacesMotive(ctx context.Context, cursor *catclient.Cursor, soloVigentes bool) (*catclient.PaginaEnlacesMotive, error) {
	f.cursorVisto, f.soloVigentes = cursor, soloVigentes
	return &catclient.PaginaEnlacesMotive{}, f.ver(ctx, "ListarEnlacesMotive")
}

func (f *flotaFake) ActualizarCliente(ctx context.Context, _ catclient.Id, _ catclient.ClienteCambios) (*catclient.Cliente, error) {
	return &catclient.Cliente{}, f.ver(ctx, "ActualizarCliente")
}

// TestBFFCatalogosFlota: cada método de vehículos, custodios y clientes llega al
// método esperado de catalogos con el presupuesto del bff y propaga la categoría
// del error; los listados despachan por lote con ids y rechazan ids con cursor,
// como el handler HTTP de catalogos (I3).
func TestBFFCatalogosFlota(t *testing.T) {
	id := catclient.Id{}
	ids := []catclient.Id{id}
	cursor := catclient.Cursor("c")
	casos := []struct {
		nombre, esperado string
		llamar           func(*BFFCatalogosEnProceso) error
	}{
		{"ListarVehiculos", "ListarVehiculos", func(a *BFFCatalogosEnProceso) error {
			_, err := a.ListarVehiculos(context.Background(), "", catclient.ListarVehiculosParams{Cursor: &cursor})
			return err
		}},
		{"ListarVehiculos con ids", "ListarVehiculosPorLote", func(a *BFFCatalogosEnProceso) error {
			_, err := a.ListarVehiculos(context.Background(), "", catclient.ListarVehiculosParams{Ids: &ids})
			return err
		}},
		{"CrearVehiculo", "CrearVehiculo", func(a *BFFCatalogosEnProceso) error {
			_, err := a.CrearVehiculo(context.Background(), "", catclient.VehiculoEntrada{})
			return err
		}},
		{"ActualizarVehiculo", "ActualizarVehiculo", func(a *BFFCatalogosEnProceso) error {
			_, err := a.ActualizarVehiculo(context.Background(), "", id, catclient.VehiculoCambios{})
			return err
		}},
		{"ListarCustodios", "ListarCustodios", func(a *BFFCatalogosEnProceso) error {
			_, err := a.ListarCustodios(context.Background(), "", catclient.ListarCustodiosParams{})
			return err
		}},
		{"ListarCustodios con ids", "ListarCustodiosPorLote", func(a *BFFCatalogosEnProceso) error {
			_, err := a.ListarCustodios(context.Background(), "", catclient.ListarCustodiosParams{Ids: &ids})
			return err
		}},
		{"CrearCustodio", "CrearCustodio", func(a *BFFCatalogosEnProceso) error {
			_, err := a.CrearCustodio(context.Background(), "", catclient.CustodioEntrada{})
			return err
		}},
		{"ActualizarCustodio", "ActualizarCustodio", func(a *BFFCatalogosEnProceso) error {
			_, err := a.ActualizarCustodio(context.Background(), "", id, catclient.CustodioCambios{})
			return err
		}},
		// Organización cliente (tracer.40): la lectura con ids va por lote.
		{"ListarClientes", "ListarClientes", func(a *BFFCatalogosEnProceso) error {
			_, err := a.ListarClientes(context.Background(), "", catclient.ListarClientesParams{Cursor: &cursor})
			return err
		}},
		{"ListarClientes con ids", "ListarClientesPorLote", func(a *BFFCatalogosEnProceso) error {
			_, err := a.ListarClientes(context.Background(), "", catclient.ListarClientesParams{Ids: &ids})
			return err
		}},
		{"CrearCliente", "CrearCliente", func(a *BFFCatalogosEnProceso) error {
			_, creado, err := a.CrearCliente(context.Background(), "", id, catclient.ClienteEntrada{})
			if err == nil && !creado {
				t.Error("CrearCliente debe propagar creado=true de catalogos")
			}
			return err
		}},
		{"ActualizarCliente", "ActualizarCliente", func(a *BFFCatalogosEnProceso) error {
			_, err := a.ActualizarCliente(context.Background(), "", id, catclient.ClienteCambios{})
			return err
		}},
		// Umbral de frescura (DEC-159 #16.12).
		{"ObtenerUmbralFrescura", "ObtenerUmbralFrescura", func(a *BFFCatalogosEnProceso) error {
			_, err := a.ObtenerUmbralFrescura(context.Background(), "")
			return err
		}},
		{"FijarUmbralFrescura", "FijarUmbralFrescura", func(a *BFFCatalogosEnProceso) error {
			_, err := a.FijarUmbralFrescura(context.Background(), "", catclient.UmbralFrescuraEntrada{})
			return err
		}},
		// Umbral de la alerta de pérdida de señal (DEC-166 #5).
		{"ObtenerUmbralAlertaSinSenal", "ObtenerUmbralAlertaSinSenal", func(a *BFFCatalogosEnProceso) error {
			_, err := a.ObtenerUmbralAlertaSinSenal(context.Background(), "")
			return err
		}},
		{"FijarUmbralAlertaSinSenal", "FijarUmbralAlertaSinSenal", func(a *BFFCatalogosEnProceso) error {
			_, err := a.FijarUmbralAlertaSinSenal(context.Background(), "", catclient.UmbralAlertaSinSenalEntrada{})
			return err
		}},
		// Enlace de vehículos de Motive (E2-T12, DEC-163).
		{"ObtenerEnlaceMotiveVehiculo", "ObtenerEnlaceMotiveVehiculo", func(a *BFFCatalogosEnProceso) error {
			_, err := a.ObtenerEnlaceMotiveVehiculo(context.Background(), "", id)
			return err
		}},
		{"CrearEnlaceMotive", "CrearEnlaceMotive", func(a *BFFCatalogosEnProceso) error {
			_, err := a.CrearEnlaceMotive(context.Background(), "", id, catclient.EnlaceMotiveEntrada{})
			return err
		}},
		{"CambiarEnlaceMotive", "CambiarEnlaceMotive", func(a *BFFCatalogosEnProceso) error {
			_, err := a.CambiarEnlaceMotive(context.Background(), "", id, catclient.EnlaceMotiveEntrada{})
			return err
		}},
		{"QuitarEnlaceMotive", "QuitarEnlaceMotive", func(a *BFFCatalogosEnProceso) error {
			return a.QuitarEnlaceMotive(context.Background(), "", id)
		}},
		{"ListarEnlacesMotive", "ListarEnlacesMotive", func(a *BFFCatalogosEnProceso) error {
			_, err := a.ListarEnlacesMotive(context.Background(), "", catclient.ListarEnlacesMotiveParams{})
			return err
		}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			fake := &flotaFake{}
			if err := c.llamar(NewBFFCatalogos(fake, fake)); err != nil {
				t.Fatalf("no se esperaba error: %v", err)
			}
			if fake.llamado != c.esperado {
				t.Fatalf("llamado = %q; se esperaba %q", fake.llamado, c.esperado)
			}
			if dl, ok := fake.ctxVisto.Deadline(); !ok || time.Until(dl) > bff.PresupuestoCatalogos {
				t.Fatalf("deadline ausente o fuera del presupuesto (ok=%v)", ok)
			}

			fake = &flotaFake{err: platformerrors.NewValidacion("catalogos: entrada inválida")}
			if got := platformerrors.AsCategory(c.llamar(NewBFFCatalogos(fake, fake))); got != platformerrors.CategoryValidacion {
				t.Fatalf("categoría = %v; se esperaba Validacion", got)
			}
		})
	}

	fake := &flotaFake{}
	a := NewBFFCatalogos(fake, fake)
	_, errV := a.ListarVehiculos(context.Background(), "", catclient.ListarVehiculosParams{Ids: &ids, Cursor: &cursor})
	_, errC := a.ListarCustodios(context.Background(), "", catclient.ListarCustodiosParams{Ids: &ids, Cursor: &cursor})
	_, errCl := a.ListarClientes(context.Background(), "", catclient.ListarClientesParams{Ids: &ids, Cursor: &cursor})
	for _, err := range []error{errV, errC, errCl} {
		if got := platformerrors.AsCategory(err); got != platformerrors.CategoryValidacion {
			t.Fatalf("ids y cursor: categoría = %v; se esperaba Validacion", got)
		}
	}
	if fake.llamado != "" {
		t.Fatalf("ids y cursor no debe llegar a catalogos; llegó a %q", fake.llamado)
	}
}

// TestBFFCatalogosEnlacesMotive: ListarEnlacesMotive replica el handler HTTP de
// catalogos (I3): solo_vigentes ausente es true, un false explícito se respeta y
// el cursor pasa tal cual; el 409 conserva su código al cruzar el adaptador.
func TestBFFCatalogosEnlacesMotive(t *testing.T) {
	falso, verdadero := false, true
	cursor := catclient.Cursor("enlace-7")
	casos := []struct {
		nombre string
		params catclient.ListarEnlacesMotiveParams
		want   bool
	}{
		{"por defecto solo vigentes", catclient.ListarEnlacesMotiveParams{}, true},
		{"true explícito", catclient.ListarEnlacesMotiveParams{SoloVigentes: &verdadero}, true},
		{"false explícito", catclient.ListarEnlacesMotiveParams{SoloVigentes: &falso}, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			fake := &flotaFake{}
			c.params.Cursor = &cursor
			if _, err := NewBFFCatalogos(fake, fake).ListarEnlacesMotive(context.Background(), "", c.params); err != nil {
				t.Fatalf("no se esperaba error: %v", err)
			}
			if fake.soloVigentes != c.want {
				t.Fatalf("soloVigentes = %v; se esperaba %v", fake.soloVigentes, c.want)
			}
			if fake.cursorVisto == nil || *fake.cursorVisto != cursor {
				t.Fatalf("cursor = %v; se esperaba %q", fake.cursorVisto, cursor)
			}
		})
	}

	fake := &flotaFake{err: platformerrors.NewConflictoCodigo("vehicle_id_ya_enlazado", "ya enlazado")}
	_, err := NewBFFCatalogos(fake, fake).CrearEnlaceMotive(context.Background(), "", catclient.Id{}, catclient.EnlaceMotiveEntrada{})
	if got := platformerrors.AsCategory(err); got != platformerrors.CategoryConflicto {
		t.Fatalf("categoría = %v; se esperaba Conflicto", got)
	}
	if got := platformerrors.CodigoDe(err); got != "vehicle_id_ya_enlazado" {
		t.Fatalf("código = %q; se esperaba vehicle_id_ya_enlazado", got)
	}
}
