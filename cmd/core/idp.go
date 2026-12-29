package main

import (
	"fmt"

	identidad "github.com/AI27-Tech/pf-svc-identidad"
	"github.com/AI27-Tech/pf-svc-identidad/idpconfig"
)

// construirIDP arma el proveedor de identidad que identidad.Deps.IDP exige,
// desde IDENTIDAD_IDP / IDENTIDAD_KEYCLOAK_* / IDENTIDAD_COGNITO_*, con la misma
// lógica que el cmd standalone de identidad (idpconfig.Cargar: junta todas las
// faltantes en un error, resuelve los secretos _FILE y nunca imprime valores).
// No hace red.
//
// Acepta Keycloak (desarrollo local, DEC-095) y Cognito (AWS, DEC-147 #18,
// DEC-188). El doble en memoria vive en internal/ de identidad, inalcanzable
// desde core, así que IDENTIDAD_IDP es obligatoria.
func construirIDP(lookup func(string) (string, bool), readFile func(string) ([]byte, error)) (identidad.IdentityProvider, error) {
	cfg, err := idpconfig.Cargar(lookup, readFile)
	if err != nil {
		return nil, fmt.Errorf("core: %w", err)
	}
	switch cfg.Seleccion {
	case idpconfig.Keycloak:
		return identidad.NewIDPKeycloak(cfg.Keycloak)
	case idpconfig.Cognito:
		return identidad.NewIDPCognito(cfg.Cognito)
	default:
		return nil, fmt.Errorf("core: IDENTIDAD_IDP=%s o %s es obligatorio (el doble en memoria de identidad no se puede construir desde core)", idpconfig.Keycloak, idpconfig.Cognito)
	}
}
