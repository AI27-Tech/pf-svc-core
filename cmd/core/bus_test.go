//go:build nats

// Verifica el cableado del bus en la raíz: abrirBus conecta a un NATS real y
// falla duro si el broker no responde. Build tag "nats" para no correr en CI
// sin broker.
//
//	docker run --rm -p 4222:4222 -p 8222:8222 nats:2-alpine -js -m 8222
//	go test -tags nats ./cmd/core/
package main

import (
	"context"
	"os"
	"testing"
)

func urlNATS() string {
	if u := os.Getenv("NATS_URL"); u != "" {
		return u
	}
	return "nats://127.0.0.1:4222"
}

func envNATS(url string) func(string) string {
	return func(k string) string {
		if k == "NATS_URL" {
			return url
		}
		return ""
	}
}

// TestAbrirBusConectaYCierra: con NATS vivo y sin BUS_DRIVER (el default), abrirBus
// devuelve los puertos del bus usables (Publisher y Subscriber durables y
// Broadcaster) y un cierre que no entra en pánico.
func TestAbrirBusConectaYCierra(t *testing.T) {
	bc, cerrar, err := abrirBus(context.Background(), envNATS(urlNATS()))
	if err != nil {
		t.Fatalf("abrirBus con NATS vivo devolvió error: %v", err)
	}
	if bc.Publisher == nil || bc.Subscriber == nil || bc.Broadcaster == nil {
		t.Errorf("abrirBus devolvió puertos incompletos: %+v", bc)
	}
	cerrar()
}

// TestAbrirBusFallaDuroSinBroker: con una URL que no responde, abrirBus devuelve
// error (core falla al arrancar, no degrada).
func TestAbrirBusFallaDuroSinBroker(t *testing.T) {
	_, _, err := abrirBus(context.Background(), envNATS("nats://127.0.0.1:4299")) // puerto sin broker
	if err == nil {
		t.Fatal("abrirBus sin broker debió fallar, devolvió nil")
	}
	t.Logf("falló duro como se esperaba: %v", err)
}
