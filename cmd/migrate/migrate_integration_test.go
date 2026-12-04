package main

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/AI27-Tech/pf-svc-core/internal/pgtest"
)

// TestMigrateDosVecesYLlegaLoNuevo: el bootstrap corre DOS veces sobre una base
// vacía y sale sin error (se reaplica en cada despliegue; DT-25), y deja las
// migraciones de la ola de solicitudes, el rol op_solicitudes con su search_path
// y los grants de la excepción de ADR 39.
func TestMigrateDosVecesYLlegaLoNuevo(t *testing.T) {
	base := pgtest.Nueva(t, os.Getenv)
	t.Setenv(envDBAdmin, base.URL(""))
	for i := 1; i <= 2; i++ {
		if err := run(); err != nil {
			t.Fatalf("corrida %d de migrate: %v", i, err)
		}
	}

	ctx := context.Background()
	c := base.Conn(t)
	// existe evalúa una expresión booleana (EXISTS(...) o has_*_privilege(...)).
	existe := func(expr string, args ...any) bool {
		t.Helper()
		var ok bool
		if err := c.QueryRow(ctx, "SELECT "+expr, args...).Scan(&ok); err != nil {
			t.Fatalf("%s: %v", expr, err)
		}
		return ok
	}

	// Lo nuevo de la ola: las tablas de solicitudes, viajes y mensajeria que usan
	// el humo y el módulo; la columna mensajeria.rol_sujeto.idp_subject (0013) se
	// comprueba más abajo.
	for _, tabla := range []string{
		"solicitudes.solicitud", "solicitudes.transicion_solicitud", "solicitudes.outbox",
		"solicitudes.cotizacion", "solicitudes.pago_solicitud", "solicitudes.reprogramacion_solicitud", "viajes.viaje", "viajes.destino", "viajes.outbox",
		"mensajeria.conversacion",
	} {
		if !existe("EXISTS (SELECT 1 FROM pg_tables WHERE schemaname||'.'||tablename = $1)", tabla) {
			t.Errorf("falta la tabla %s tras migrate", tabla)
		}
	}

	// Los grants de la excepción (ADR 39, viajes/0008) y de auditoria/0003.
	for _, g := range []struct{ tabla, priv string }{
		{"viajes.viaje", "INSERT"}, {"viajes.destino", "INSERT"}, {"viajes.outbox", "INSERT"},
		{"auditoria.registro_auditoria", "INSERT"},
	} {
		if !existe("has_table_privilege('op_solicitudes', $1, $2)", g.tabla, g.priv) {
			t.Errorf("op_solicitudes sin %s sobre %s", g.priv, g.tabla)
		}
	}
	if existe("has_table_privilege('op_solicitudes', 'viajes.viaje', 'UPDATE')") {
		t.Error("op_solicitudes tiene UPDATE sobre viajes.viaje: la excepción de ADR 39 es solo INSERT")
	}
	if !existe("has_schema_privilege('op_solicitudes', 'auditoria', 'USAGE')") {
		t.Error("op_solicitudes sin USAGE sobre auditoria (auditoria/0003)")
	}

	// mensajeria/0013: el sujeto de un rol se identifica por el del IdP.
	if !existe("EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'mensajeria' AND table_name = 'rol_sujeto' AND column_name = 'idp_subject')") {
		t.Error("falta mensajeria.rol_sujeto.idp_subject (mensajeria/0013)")
	}

	// search_path de cada rol de searchPathPorRol: lo fija el bootstrap, no la
	// sesión. Cubre op_solicitudes y op_roster (outbox propia, unidad.cambiada).
	for _, sp := range searchPathPorRol {
		var cfg []string
		if err := c.QueryRow(ctx, `SELECT coalesce(rolconfig, '{}') FROM pg_roles WHERE rolname = $1`, sp.rol).Scan(&cfg); err != nil {
			t.Fatalf("leer rolconfig de %s: %v", sp.rol, err)
		}
		if len(cfg) != 1 || cfg[0] != "search_path="+sp.esquema {
			t.Errorf("rolconfig de %s = %v; se esperaba [search_path=%s]", sp.rol, cfg, sp.esquema)
		}
	}

	// Y se comprueba con el rol de verdad: al conectar como op_solicitudes, la
	// tabla `outbox` SIN calificar (la que usan el relay y el publicador de la
	// plataforma) resuelve a solicitudes.outbox. Sin el search_path del rol falla
	// con `relation "outbox" does not exist`.
	rc, err := pgx.Connect(ctx, base.URL("op_solicitudes"))
	if err != nil {
		t.Fatalf("conectar como op_solicitudes: %v", err)
	}
	defer func() { _ = rc.Close(ctx) }()
	var schema string
	if err := rc.QueryRow(ctx, `SELECT n.nspname FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace WHERE c.oid = to_regclass('outbox')`).Scan(&schema); err != nil || schema != "solicitudes" {
		t.Errorf("`outbox` sin calificar resuelve a %q (%v); se esperaba solicitudes", schema, err)
	}

	// op_roster: `outbox` resuelve a roster.outbox solo si esa tabla existe; con
	// el pin actual de operacion aún no (llega con roster/0005), así que se
	// comprueba el search_path efectivo y no la tabla.
	rr, err := pgx.Connect(ctx, base.URL("op_roster"))
	if err != nil {
		t.Fatalf("conectar como op_roster: %v", err)
	}
	defer func() { _ = rr.Close(ctx) }()
	var sp string
	if err := rr.QueryRow(ctx, `SHOW search_path`).Scan(&sp); err != nil || sp != "roster" {
		t.Errorf("search_path de op_roster = %q (%v); se esperaba roster", sp, err)
	}
}
