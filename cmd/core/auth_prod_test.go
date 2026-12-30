//go:build !devauth

package main

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/AI27-Tech/pf-pkg-platform-go/config"
	"github.com/golang-jwt/jwt/v5"
)

func TestConstruirAutenticadorExigeJWKSAudienciaYEmisor(t *testing.T) {
	t.Setenv(envJWTAudience, "")
	t.Setenv(envJWTIssuer, "")
	_, _, err := construirAutenticador(&config.Config{})
	if err == nil {
		t.Fatal("se esperaba error sin JWKS_URL, JWT_AUDIENCE ni JWT_ISSUER")
	}
	for _, v := range []string{config.EnvJWKSURL, envJWTAudience, envJWTIssuer} {
		if !strings.Contains(err.Error(), v) {
			t.Errorf("el error %q no nombra %s", err, v)
		}
	}
}

func TestConstruirAutenticadorCompleto(t *testing.T) {
	t.Setenv(envJWTAudience, "ai27-internal")
	t.Setenv(envJWTIssuer, "http://kc/realms/ai27")
	a, tokens, err := construirAutenticador(&config.Config{JWKSURL: "http://kc/realms/ai27/protocol/openid-connect/certs"})
	if err != nil || a == nil || tokens == nil {
		t.Fatalf("construirAutenticador = %v, %v, %v", a, tokens, err)
	}
}

// TestAutenticadorPorIdP verifica, con tokens firmados contra un JWKS de
// prueba, que el verificador de producción exige el emisor y, con Cognito,
// solo acepta el access token (DEC-188 #2), sin romper los tokens de Keycloak.
func TestAutenticadorPorIdP(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{
			"kid": "k1", "kty": "RSA", "alg": "RS256",
			"n": base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
			"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
		}}})
	}))
	t.Cleanup(jwks.Close)
	firmar := func(c jwt.MapClaims) string {
		c["exp"] = time.Now().Add(time.Hour).Unix()
		c["sub"], c["rol"] = "u1", "monitorista"
		tok := jwt.NewWithClaims(jwt.SigningMethodRS256, c)
		tok.Header["kid"] = "k1"
		s, err := tok.SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	const (
		issKC  = "http://kc/realms/ai27"
		issCog = "https://cognito-idp.us-east-1.amazonaws.com/us-east-1_pool"
	)
	casos := []struct {
		nombre, idp, aud, iss string
		claims                jwt.MapClaims
		acepta                bool
	}{
		{"keycloak sin token_use", "keycloak", "ai27-internal", issKC, jwt.MapClaims{"aud": "ai27-internal", "iss": issKC}, true},
		{"keycloak de otro realm", "keycloak", "ai27-internal", issKC, jwt.MapClaims{"aud": "ai27-internal", "iss": "http://kc/realms/master"}, false},
		{"cognito access token", "cognito", "cliente-bff", issCog, jwt.MapClaims{"aud": "cliente-bff", "iss": issCog, "token_use": "access"}, true},
		{"cognito ID token", "cognito", "cliente-bff", issCog, jwt.MapClaims{"aud": "cliente-bff", "iss": issCog, "token_use": "id"}, false},
		{"cognito sin token_use", "cognito", "cliente-bff", issCog, jwt.MapClaims{"aud": "cliente-bff", "iss": issCog}, false},
		{"cognito de otro pool", "cognito", "cliente-bff", issCog, jwt.MapClaims{"aud": "cliente-bff", "iss": issCog + "x", "token_use": "access"}, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			t.Setenv(envIDP, c.idp)
			t.Setenv(envJWTAudience, c.aud)
			t.Setenv(envJWTIssuer, c.iss)
			a, _, err := construirAutenticador(&config.Config{JWKSURL: jwks.URL})
			if err != nil {
				t.Fatal(err)
			}
			_, err = a.VerifyToken(context.Background(), firmar(c.claims))
			if c.acepta && err != nil {
				t.Fatalf("debió aceptar: %v", err)
			}
			if !c.acepta && err == nil {
				t.Fatal("debió rechazar")
			}
		})
	}
}
