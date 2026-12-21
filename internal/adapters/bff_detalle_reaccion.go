package adapters

import (
	"context"

	catclient "github.com/AI27-Tech/pf-pkg-contracts/packages/api-client-go/catalogos"
	opclient "github.com/AI27-Tech/pf-pkg-contracts/packages/api-client-go/operacion"
	bff "github.com/AI27-Tech/pf-svc-bff"
)

// --- Lecturas del detalle de Reacción (E8-T18) -----------------------------

func (a *BFFOperacionEnProceso) ObtenerAsignacion(ctx context.Context, id opclient.Id) (*opclient.EscoltaVigente, error) {
	ctx, cancel := context.WithTimeout(ctx, bff.PresupuestoOperacion)
	defer cancel()
	out, err := a.consultas.ObtenerAsignacion(ctx, id)
	if err != nil {
		return nil, traducirErrorOperacion(ctx, "ObtenerAsignacion", err)
	}
	return out, nil
}

func (a *BFFCatalogosEnProceso) ObtenerCliente(ctx context.Context, _ string, id catclient.Id) (*catclient.Cliente, error) {
	ctx, cancel := context.WithTimeout(ctx, bff.PresupuestoCatalogos)
	defer cancel()
	out, err := a.consultas.ObtenerCliente(ctx, id)
	if err != nil {
		return nil, traducirErrorBFFCatalogos(ctx, "ObtenerCliente", err)
	}
	return out, nil
}

// ObtenerVehiculo y ObtenerCustodio leen la versión vigente (a_fecha nil), igual
// que el adaptador HTTP del bff.
func (a *BFFCatalogosEnProceso) ObtenerVehiculo(ctx context.Context, _ string, id catclient.Id) (*catclient.Vehiculo, error) {
	ctx, cancel := context.WithTimeout(ctx, bff.PresupuestoCatalogos)
	defer cancel()
	out, err := a.consultas.ObtenerVehiculo(ctx, id, nil)
	if err != nil {
		return nil, traducirErrorBFFCatalogos(ctx, "ObtenerVehiculo", err)
	}
	return out, nil
}

func (a *BFFCatalogosEnProceso) ObtenerCustodio(ctx context.Context, _ string, id catclient.Id) (*catclient.Custodio, error) {
	ctx, cancel := context.WithTimeout(ctx, bff.PresupuestoCatalogos)
	defer cancel()
	out, err := a.consultas.ObtenerCustodio(ctx, id, nil)
	if err != nil {
		return nil, traducirErrorBFFCatalogos(ctx, "ObtenerCustodio", err)
	}
	return out, nil
}
