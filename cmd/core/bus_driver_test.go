package main

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/AI27-Tech/pf-pkg-platform-go/bus"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

// NATS_URL solo se exige con el driver por defecto: con aws o memory, core no debe
// pedirla (fallaría antes de llegar a abrir el bus).
func TestVariablesDelBus(t *testing.T) {
	casos := map[string]struct {
		driver string
		want   []string
	}{
		"sin driver (default)": {"", []string{"NATS_URL"}},
		"nats":                 {"nats", []string{"NATS_URL"}},
		"aws":                  {"aws", nil},
		"memory":               {"memory", nil},
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			got := variablesDelBus(env(map[string]string{"BUS_DRIVER": c.driver}))
			if strings.Join(got, ",") != strings.Join(c.want, ",") {
				t.Errorf("variablesDelBus = %v, se esperaba %v", got, c.want)
			}
		})
	}
}

// abrirBus con memory entrega los tres puertos del registro contractual real y lo
// publicado llega al consumidor durable.
func TestAbrirBusMemoryEntrega(t *testing.T) {
	bc, cerrar, err := abrirBus(context.Background(), env(map[string]string{"BUS_DRIVER": "memory"}))
	if err != nil {
		t.Fatalf("abrirBus: %v", err)
	}
	defer cerrar()
	if bc.Publisher == nil || bc.Subscriber == nil || bc.Broadcaster == nil {
		t.Fatalf("puertos incompletos: %+v", bc)
	}

	llegada := make(chan string, 1)
	w, err := bc.Subscriber.Subscribe("core-prueba", bus.SensibilidadAmplia, nil, func(_ context.Context, s bus.Sobre) error {
		llegada <- s.EventoID
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _ = w.Run(ctx) }()

	// viaje.creado v1 está en el registro contractual de pf-pkg-contracts.
	s := bus.Sobre{EventoID: "e1", Tipo: "viaje.creado", Version: 1, AgregadoID: "V1", OcurridoEn: time.Now().UTC(), Payload: []byte(`{}`)}
	if err := bc.Publisher.Publish(ctx, s); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-llegada:
		if got != "e1" {
			t.Errorf("llegó %q", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("el sobre no llegó al consumidor durable")
	}
}

// Con aws y sin configuración, core falla al arrancar y el error lista lo que falta.
func TestAbrirBusAWSSinConfiguracionFalla(t *testing.T) {
	_, _, err := abrirBus(context.Background(), env(map[string]string{"BUS_DRIVER": "aws"}))
	if err == nil {
		t.Fatal("debió fallar sin configuración de AWS")
	}
	for _, v := range []string{"BUS_AWS_TEMA_AMPLIA", "BUS_AWS_TEMA_RESTRINGIDA", "BUS_AWS_COLAS", "REDIS_URL"} {
		if !strings.Contains(err.Error(), v) {
			t.Errorf("el error no menciona %s: %v", v, err)
		}
	}
}

func TestAbrirBusDriverDesconocidoFalla(t *testing.T) {
	if _, _, err := abrirBus(context.Background(), env(map[string]string{"BUS_DRIVER": "kafka"})); err == nil {
		t.Fatal("un BUS_DRIVER desconocido debió fallar")
	}
}

// Los workers del bus en la raíz son el reemisor de sesion.revocada y el latido, y
// hacen su trabajo: lo publicado al canal durable sale por la difusión, y el latido
// llega a la difusión. Sin esta prueba nada cubre el cableado de run().
func TestWorkersDelBusReemitenYLatenPorLaDifusion(t *testing.T) {
	bc, cerrar, err := abrirBus(context.Background(), env(map[string]string{"BUS_DRIVER": "memory"}))
	if err != nil {
		t.Fatal(err)
	}
	defer cerrar()

	workers, err := workersDelBus(bc)
	if err != nil {
		t.Fatalf("workersDelBus: %v", err)
	}
	nombres := map[string]bool{}
	for _, w := range workers {
		nombres[w.Name()] = true
	}
	if len(workers) != 2 || !nombres["bus-durable:reemisor-broadcast"] || !nombres["bus-heartbeat"] {
		t.Fatalf("workers = %v, se esperaban el reemisor y el latido", nombres)
	}

	vistos := make(chan bus.Sobre, 8)
	wd, err := bc.Broadcaster.SubscribeBroadcast(func(_ context.Context, s bus.Sobre) error { vistos <- s; return nil })
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _ = wd.Run(ctx) }()
	for _, w := range workers {
		go func() { _ = w.Run(ctx) }()
	}

	rev := bus.Sobre{EventoID: "rev-1", Tipo: "sesion.revocada", Version: 1, AgregadoID: "sesion-1", Sensibilidad: bus.SensibilidadAmplia, OcurridoEn: time.Now().UTC(), Payload: []byte(`{}`)}
	otro := bus.Sobre{EventoID: "otro-1", Tipo: "viaje.creado", Version: 1, AgregadoID: "V1", Sensibilidad: bus.SensibilidadAmplia, OcurridoEn: time.Now().UTC(), Payload: []byte(`{}`)}
	if err := bc.Publisher.Publish(ctx, otro); err != nil {
		t.Fatal(err)
	}
	if err := bc.Publisher.Publish(ctx, rev); err != nil {
		t.Fatal(err)
	}

	var reemitida bool
	limite := time.After(6 * time.Second)
	for !reemitida {
		select {
		case s := <-vistos:
			if s.EventoID == "otro-1" {
				t.Fatal("el reemisor difundió un tipo fuera de sesion.revocada")
			}
			if s.EventoID == "rev-1" {
				reemitida = true
			}
		case <-limite:
			t.Fatal("la revocación publicada nunca salió por la difusión: el reemisor no está cableado")
		}
	}
}

func TestVariablesDelBusIgnoraEspaciosEnElDriver(t *testing.T) {
	if got := variablesDelBus(env(map[string]string{"BUS_DRIVER": " aws "})); got != nil {
		t.Errorf("con \" aws \" no debe exigir NATS_URL: %v", got)
	}
	if got := variablesDelBus(env(map[string]string{"BUS_DRIVER": " nats "})); len(got) != 1 {
		t.Errorf("con \" nats \" sí debe exigir NATS_URL: %v", got)
	}
}
