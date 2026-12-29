//go:build !devauth

package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/AI27-Tech/pf-pkg-platform-go/auth"
	"github.com/AI27-Tech/pf-pkg-platform-go/config"
	"github.com/AI27-Tech/pf-svc-core/internal/adapters"
	identidad "github.com/AI27-Tech/pf-svc-identidad"
)

// Claves de entorno del verificador JWT de producción, junto a JWKS_URL de
// platform-go. Con Keycloak: aud = la audiencia que emite el mapper del realm
// (ai27-internal) e iss = la URL del realm. Con Cognito: aud = el ID del cliente
// del bff (DEC-188 #2) e iss = https://cognito-idp.<región>.amazonaws.com/<pool>.
const (
	envJWTAudience = "JWT_AUDIENCE"
	envJWTIssuer   = "JWT_ISSUER"
	envIDP         = "IDENTIDAD_IDP"
)

// construirAutenticador devuelve el verificador JWT real de la plataforma
// (fallo cerrado: firma contra el JWKS, expiración, `aud` e `iss`) y, sobre él,
// el TokenParser que activa el login de identidad. Es el camino de producción:
// el binario sin el tag `devauth` NO contiene el stub de desarrollo. Falla al
// arrancar, nombrando todas las faltantes, si falta JWKS_URL, JWT_AUDIENCE o
// JWT_ISSUER.
func construirAutenticador(cfg *config.Config) (auth.Authenticator, identidad.TokenParser, error) {
	aud, iss := os.Getenv(envJWTAudience), os.Getenv(envJWTIssuer)
	var faltan []string
	for _, v := range []struct{ nombre, valor string }{
		{config.EnvJWKSURL, cfg.JWKSURL}, {envJWTAudience, aud}, {envJWTIssuer, iss},
	} {
		if v.valor == "" {
			faltan = append(faltan, v.nombre)
		}
	}
	if len(faltan) > 0 {
		return nil, nil, fmt.Errorf("core: faltan %s (obligatorias en producción, sin -tags devauth)", strings.Join(faltan, ", "))
	}
	opts := []auth.Opcion{auth.ConEmisor(iss)}
	if os.Getenv(envIDP) == "cognito" {
		// Cognito firma con la misma clave el ID token y el access token, y los
		// dos traen el cliente: solo el access token autoriza (DEC-188 #2).
		opts = append(opts, auth.ConTokenUseAccess())
	}
	v := auth.NewVerifier(cfg.JWKSURL, aud, 0, opts...)
	return v, adapters.NewTokensIdentidad(v), nil
}
