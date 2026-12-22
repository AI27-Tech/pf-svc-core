# pf-svc-core

Raíz de composición del deployable **`core`** de AI27 (ADR 17, ADR 29, DEC-050 §2).

`core` compone en un solo proceso los módulos de backend que viven juntos en V1
—`bff`, `identidad`, `operacion`, `catalogos`, `reportes`— cableándolos con un
pool por rol, los adaptadores en proceso de sus aristas co-ubicadas, un solo
servidor HTTP y los workers que cada módulo declara. Es el **único** repo
autorizado a importar otros `pf-svc-*` (00-indice regla 1).

No contiene lógica de negocio: solo configuración, pools, adaptadores, arranque
de servidor y de workers. Si aparece lógica de dominio aquí, pertenece a
`pf-svc-<x>/internal/`.

## Módulos cableados hoy

| Módulo | Estado | Nota |
|---|---|---|
| identidad | ✅ cableado (`v0.1.1`) | hoja del grafo; un pool `svc_identidad`; destino de las aristas de revocación y de sesión; relay de outbox en `Workers()` |
| catalogos | ✅ cableado (`v0.1.1`) | hoja del grafo; un pool `svc_catalogos`; arista restringida `catalogos → identidad` (revocación) en proceso |
| operacion | ✅ cableado (`v0.1.3`) | cinco pools (`op_viajes/asignacion/bitacora/auditoria/roster`, ADR 33); aristas `operacion → catalogos` y la restringida `operacion → identidad` en proceso |
| reportes | ✅ cableado (`v0.1.1`) | un pool `svc_reportes` (ADR 18); aristas `reportes → catalogos` y la restringida `reportes → identidad` en proceso |
| bff | ✅ cableado (`v0.1.0`) | sin pool (no es dueño de datos); aristas `bff → operacion` y `bff → identidad` en proceso (fase a) |

`core` compone los **cinco** módulos de V1: el composition root está completo
(arch-test exige exactamente `[bff, identidad, operacion, catalogos, reportes]`).
Las aristas síncronas co-ubicadas se resuelven con adaptadores **en proceso** de
`internal/adapters/`, cada uno respetando el presupuesto de tiempo que su
consumidor exporta (`operacion.PresupuestoAptitud`, `reportes.PresupuestoCatalogos`,
`operacion/catalogos/reportes.PresupuestoRevocacion`, `bff.PresupuestoOperacion`,
`bff.PresupuestoIdentidad`), la misma taxonomía de error y la cancelación que su
adaptador HTTP (I3). Los adaptadores HTTP de esos puertos **no** se cablean aquí
porque los destinos están co-ubicados.

Adaptadores en proceso cableados:

| Arista | Adaptador | Puerto del consumidor |
|---|---|---|
| `operacion → catalogos` | `AptitudRecursosEnProceso` | `operacion.AptitudRecursos` |
| `reportes → catalogos` | `ReportesCatalogosEnProceso` | `reportes.CatalogosPort` |
| `operacion/catalogos/reportes → identidad` (restringida, DEC-051) | `RevocacionEnProceso` | `operacion.Revocacion`, `catalogos.RevocacionPort`, `reportes.RevocacionPort` |
| `bff → operacion` | `BFFOperacionEnProceso` | `bff.OperacionPort` |
| `bff → identidad` | `BFFIdentidadEnProceso` | `bff.IdentidadPort` |
| `operacion/reportes → identidad` (`listarAlcances`, DEC-149 #20) | sin adaptador: `identidad.Consultas().Alcances()` (el presupuesto lo aplica la reconstrucción del consumidor) | `operacion.Alcances`, `reportes.AlcancesPort` |

**Scaffold / brechas conocidas:** los servicios de dominio de los módulos son
scaffold, así que las llamadas síncronas devuelven "no implementado" en runtime;
el cableado es correcto en forma y paridad (I3), pero esto **no es evidencia de
G2** (DEC-049). La proyección de tombstones de `bff` (`bff.Deps.Revocacion`) va
`nil`: su worker de `sesion.revocada` necesita el bus, en espera de ADR 32; el
middleware verifica firma pero aún no consulta tombstones, así que la revocación
no es efectiva end-to-end. `bff` solo cablea sus aristas de fase (a) (operacion,
identidad); catalogos y reportes son fase (b) y no están en su `Deps` todavía.

Este repo se completa de forma **incremental**: cada vez que un módulo cambia su
superficie se actualiza `go.mod`, el cableado en `construirModulos`, su adaptador
en proceso con pruebas, y esta tabla.

## Correr local

`core` abre **un pool por rol** (I1), cada uno con su propia cadena de conexión.
Las variables son obligatorias (la configuración falla listando todas las que
falten, no solo la primera):

| Variable | Rol |
|---|---|
| `DB_SVC_CATALOGOS_URL` | `svc_catalogos` |
| `DB_OP_VIAJES_URL` | `op_viajes` |
| `DB_OP_ASIGNACION_URL` | `op_asignacion` |
| `DB_OP_BITACORA_URL` | `op_bitacora` |
| `DB_OP_AUDITORIA_URL` | `op_auditoria` |
| `DB_OP_ROSTER_URL` | `op_roster` |
| `DB_OP_SOLICITUDES_URL` | `op_solicitudes` (módulo `solicitudes` de operacion; como las demás es obligatoria: sin ella `core` termina al arrancar, nombrando las variables que faltan) |
| `DB_SVC_REPORTES_URL` | `svc_reportes` |
| `DB_SVC_IDENTIDAD_URL` | `svc_identidad` |

El proveedor de identidad es **Keycloak** en los dos builds (DEC-095): desde
`identidad` v0.1.3 el módulo no arranca sin IdP, y su doble en memoria no se
puede construir desde `core`. Las variables son las del cmd de `identidad`
(`idpconfig`); `core` falla al arrancar nombrando todas las que falten, sin
imprimir valores. Cada secreto acepta también la forma `_FILE` (archivo montado):

| Variable | Valor |
|---|---|
| `IDENTIDAD_IDP` | `keycloak` |
| `IDENTIDAD_KEYCLOAK_TOKEN_URL` | `<realm>/protocol/openid-connect/token` (`_REFRESH_URL` opcional, por omisión la misma) |
| `IDENTIDAD_KEYCLOAK_ADMIN_SESSIONS_URL`, `_ADMIN_USERS_URL`, `_ADMIN_GROUPS_URL` | `<base>/admin/realms/ai27/{sessions,users,groups}` |
| `IDENTIDAD_KEYCLOAK_CLIENT_ID` / `_CLIENT_SECRET` | cliente del grant directo (`ai27-login`) |
| `IDENTIDAD_KEYCLOAK_SERVICE_CLIENT_ID` / `_SERVICE_CLIENT_SECRET` | cuenta que corta sesiones (`ai27-identidad-svc`) |
| `IDENTIDAD_KEYCLOAK_ADMIN_CLIENT_ID` / `_ADMIN_CLIENT_SECRET` | cuenta de administración (gobierno de usuarios, tracer.40): necesita `manage-users` de `realm-management` |
| `IDENTIDAD_KEYCLOAK_TIMEOUT` | p. ej. `10s` |

La administración de usuarios del bff (tracer.40) usa la cuenta `ADMIN_CLIENT_*`:
`core` pasa a `identidad.Deps.IDPAdmin` la administración del mismo adaptador de
Keycloak (`identidad.IDPAdminDe`). No hay variables nuevas. Si esa cuenta no tiene
`manage-users`, el alta, la edición, la (re)activación y el cambio de rol fallan
contra Keycloak; las lecturas, el alcance y las organizaciones no dependen de ella.
En producción (sin tag), `core` usa el verificador JWT real, que valida firma
contra el JWKS, expiración, `aud` e `iss`, y exige las tres variables:

| Variable | Con Keycloak |
|---|---|
| `JWKS_URL` | `<realm>/protocol/openid-connect/certs` |
| `JWT_AUDIENCE` | `ai27-internal` (mapper de audiencia del realm) |
| `JWT_ISSUER` | `<realm>`, p. ej. `https://auth.<dominio>/realms/ai27` |

Variable obligatoria de mensajeria (E0-T14):

| Variable | Valor |
|---|---|
| `MENSAJERIA_BASE_URL` | **Obligatoria.** URL base del desplegable `mensajeria` (p. ej. `http://mensajeria:8080`). `core` ya no compone `mensajeria` (E0-T14, ADR 17): `bff` la llama por HTTP con `bffhttp.NewMensajeriaHTTP`, propaga el Bearer del usuario y aplica `bff.PresupuestoMensajeria` (2 s). Sin ella, o con un valor que no sea URL http/https con host y sin credenciales (`user:pass@`), `core` termina al arrancar con un error que nombra la variable |

**Orden de despliegue:** `core` primero y `mensajeria` después. Los mensajes esperan en SQS y en `mensajeria.outbox` mientras `mensajeria` no está arriba (el `bff` responde 503 `degradado` en conversación); nada se pierde. Con `mensajeria` primero hay dos relays del outbox y las cinco colas `mensajeria-*` se leen por competencia, también durante el rolling update de `core` mientras queden tareas viejas. `mensajeria` valida el JWT por sí misma: `JWT_AUDIENCE` y `JWT_ISSUER` deben ser compatibles en ambos procesos. Con `-tags devauth` los tokens stub no sirven contra una `mensajeria` real.

Variable opcional de tracking (DEC-159 corte C):

| Variable | Valor |
|---|---|
| `PROCESAMIENTO_BASE_URL` | URL base del desplegable `tracking` (p. ej. `http://tracking:8080`). Con ella, `bff` sirve las posiciones del viaje por un adaptador HTTP con el presupuesto `bff.PresupuestoProcesamiento` (2 s), y llena `canal` (`normal`/`caido` con `desde`) en el detalle interno del viaje y en las posiciones del panel con `GET /api/v1/viajes/{id}/canal` de `tracking` (E2-T15, DEC-170 #17); el cliente nunca lo recibe. Sin ella `core` arranca igual, avisa en el log, `canal` no aparece y esa ruta responde 503 `degradado` |

```bash
SERVICE_NAME=core HTTP_ADDR=:8080 \
  JWKS_URL=... JWT_AUDIENCE=ai27-internal JWT_ISSUER=... \
  IDENTIDAD_IDP=keycloak IDENTIDAD_KEYCLOAK_...=... \
  DB_SVC_CATALOGOS_URL=... DB_OP_VIAJES_URL=... DB_OP_ASIGNACION_URL=... \
  DB_OP_BITACORA_URL=... DB_OP_AUDITORIA_URL=... DB_OP_ROSTER_URL=... DB_OP_SOLICITUDES_URL=... \
  DB_SVC_REPORTES_URL=... DB_SVC_IDENTIDAD_URL=... \
  go run ./cmd/core
```

Un entorno local completo (Postgres, NATS y Keycloak 26.7.4 con un usuario demo
por rol) lo levanta `scripts/gate-g2/entorno.sh` del repo umbral; `entorno.sh env`
imprime todas estas variables.

En desarrollo, con el stub de autenticación (`devauth`, DEC-049), no se necesitan
`JWKS_URL`, `JWT_AUDIENCE` ni `JWT_ISSUER`, pero sí las de Keycloak. El login y el
refresco de `identidad` responden 501: el stub no lee tokens del IdP y se trabaja
con sus tokens de desarrollo:

```bash
SERVICE_NAME=core HTTP_ADDR=:8080 IDENTIDAD_IDP=keycloak IDENTIDAD_KEYCLOAK_...=... \
  DB_SVC_CATALOGOS_URL=... DB_OP_VIAJES_URL=... DB_OP_ASIGNACION_URL=... \
  DB_OP_BITACORA_URL=... DB_OP_AUDITORIA_URL=... DB_OP_ROSTER_URL=... DB_OP_SOLICITUDES_URL=... \
  DB_SVC_REPORTES_URL=... DB_SVC_IDENTIDAD_URL=... \
  go run -tags devauth ./cmd/core

curl localhost:8080/health   # {"status":"ok"}
curl localhost:8080/ready    # {"status":"ok"} | 503
```

Trabajo local multi-repo: un `go.work` **no versionado** en `repos/` une los
módulos (00 regla 7). Este repo no lo crea ni lo referencia.

## Stub de autenticación de desarrollo (`devauth`)

`internal/devauth/` es el stub de DEC-049. Solo se compila con el build tag
`devauth`; **el binario de producción no lo contiene** (lo verifica la compuerta
anti-stub del CI). Como defensa adicional, el stub se niega a arrancar si el
entorno declarado es producción (`CORE_PRODUCCION=true`).

Modela los **ocho roles** de DEC-045 (identificadores de DEC-053, tomados del
enum de `pf-pkg-contracts`, no escritos a mano) en **dos tenants** fake. El token
de desarrollo es el Subject `"<rol>@<tenant>"`, p. ej.:

```bash
curl -H "Authorization: Bearer jefe_operativo@tenant-dev-alfa" localhost:8080/...
```

El token es legible, pero los claims llevan UUID: el tenant es fijo por alias
(`tenant-dev-alfa` = `00000000-0000-4000-8000-0000000000a1`, `tenant-dev-beta` =
`...0b1`) y el sujeto se deriva del token, así que son estables entre arranques
(operacion y mensajeria rechazan un tenant o sujeto que no sea UUID).

Una petición sin una identidad de desarrollo válida se rechaza igual que sin JWT
(fallo cerrado). El stub **no emite alcance** (unidad/cliente): el alcance se
resuelve en servidor (DEC-053).

> **Las pruebas que corren con `devauth` no son evidencia de `G2`** (DEC-049): ni
> revocación ≤30 s ni aislamiento real de tenant. Eso requiere `identidad`
> integrada de verdad.

## Ramas

`pf-core-m` (main) / `pf-core-d` (desarrollo) / `pf-core-q` (QA), según
`docs/arquitectura/repo-convention.md`. Se trabaja en `pf-core-d`.

## Pendientes y lo que espera a ADR 32

- **Composición real:** catalogos (`v0.1.0`), operacion (`v0.1.1`) y reportes
  (`v0.1.0`) ya están cableados con sus pools y las aristas en proceso a
  catalogos. Sus `Routes` y `Workers` siguen en scaffold (sin rutas de negocio ni
  workers), así que todavía no hay outbox que relevar ni consumidores que
  arrancar; se cablean cuando los módulos los implementen. Faltan por llegar
  `identidad` y `bff` (DEC-049).
- **Adaptador real del broker V1** (para la outbox y los consumidores de
  `sesion.revocada`) e **IdP on-premise**: en espera de que ADR 32 elija
  componente (DEC-062). En desarrollo, `core` usará `bus/memory` de
  `pf-pkg-platform-go`; no se elige producto aquí.
- **Manifiestos de despliegue** para el orquestador on-premise (ADR 32): fuera
  de alcance de este repo hasta ADR 32. No hay task definitions ni manifiestos
  de AWS.
- **`sesion.revocada`:** cada módulo protegido tendrá su propia suscripción
  durable, proyección y readiness (DEC-057/058); se cablea cuando los módulos
  existan y el evento esté en la versión fijada de `pf-pkg-contracts`.

## Pruebas de integración contra Postgres

`cmd/migrate` (dos corridas sobre una base vacía, grants y `search_path` de
`op_solicitudes`) y el humo de `cmd/core` (solicitud → cotización → pago →
aprobación → viaje; solo con `-tags devauth`; la conversación ya no nace en este proceso) corren contra un
Postgres real. Sin `CORE_TEST_PG_ADMIN_URL` se saltan; el CI del repo las corre
con un servicio Postgres y falla si no responde.

`internal/pgtest` resetea la configuración (`ALTER ROLE ... RESET ALL`) de **todo**
rol `op_*` y `svc_*` **del cluster**, no de la base. Por eso se niega a correr
(`t.Fatalf`, no salta) si:

1. `CORE_TEST_PG_DESECHABLE` no es `1`: el autor declara que el cluster es solo de pruebas.
2. El cluster tiene alguna base fuera de `postgres`, `template0`, `template1` y las
   `core_it_*` que crea el propio pgtest (señal de un Postgres de desarrollo).

Nunca lo apuntes al Postgres del stack local. Levanta uno efímero con auth `trust`
(los roles de app se crean sin contraseña y se conectan con la misma URL cambiando
el usuario) y corre las pruebas con `-p 1` (dos paquetes en paralelo se pisarían
la configuración de roles):

```bash
initdb -D /tmp/pgcore.dir -U postgres --auth=trust
mkdir -p /tmp/pgcore.sock
pg_ctl -D /tmp/pgcore.dir -o "-p 54329 -k /tmp/pgcore.sock -c listen_addresses=''" -l /tmp/pgcore.log start

CORE_TEST_PG_ADMIN_URL='postgres://postgres@/postgres?host=/tmp/pgcore.sock&port=54329' \
CORE_TEST_PG_DESECHABLE=1 \
  go test -count=1 -p 1 -tags devauth ./...
```
