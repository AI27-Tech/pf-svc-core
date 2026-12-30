# pf-svc-core

Raíz de composición del deployable **`core`** de Argos (AI27) (ADR 17, ADR 29, DEC-050 §2).

`core` compone en un solo proceso los módulos de backend que viven juntos
—`bff`, `identidad`, `operacion`, `catalogos` y `reportes`—
cableándolos con un pool por rol, los adaptadores en proceso de sus aristas
co-ubicadas, un solo servidor HTTP y los workers que cada módulo declara. Es el
**único** repo autorizado a importar otros `pf-svc-*` (00-indice regla 1).
`mensajeria` ya no corre dentro de `core`: es su propio desplegable
(`pf-svc-mensajeria`), igual que `realtime` y `tracking`, y `bff` la llama por
HTTP (E0-T14, DEC-182: los desplegables son `core`, `mensajeria`, `realtime` y
`tracking`).

No contiene lógica de negocio: solo configuración, pools, adaptadores, arranque
de servidor y de workers. Si aparece lógica de dominio aquí, pertenece a
`pf-svc-<x>/internal/`.

## Módulos cableados hoy

Las versiones exactas son las de `go.mod`; cada subida de pin deja entrada en
`CHANGELOG.md`.

| Módulo | Pools | Nota |
|---|---|---|
| identidad | `svc_identidad` | hoja del grafo; destino de las aristas de revocación y de sesión; relay de outbox (publica `sesion.revocada` y `alcance.cambiado`); **sus rutas no se montan** (DEC-137) |
| catalogos | `svc_catalogos` | hoja del grafo; arista restringida `catalogos → identidad` (revocación) en proceso; relay de outbox (`catalogo.actualizado`) |
| operacion | `op_viajes`, `op_asignacion`, `op_bitacora`, `op_auditoria`, `op_roster`, `op_solicitudes` (ADR 33, 38 y 39) | aristas `operacion → catalogos` y la restringida `operacion → identidad` en proceso; consumidores durables de `catalogo.actualizado` y `alcance.cambiado` |
| reportes | `svc_reportes` (ADR 18) | aristas `reportes → catalogos` y la restringida `reportes → identidad` en proceso; consumidor de proyecciones `viaje.*` |
| bff | ninguno (no es dueño de datos) | **única puerta pública**: solo sus rutas se montan en el servidor (DEC-137); aristas en proceso a `operacion`, `identidad`, `catalogos` y `reportes`; HTTP obligatorio a `mensajeria` y opcional a `tracking` |

`core` cablea `[bff, identidad, operacion, catalogos, reportes]`. La regla
`requires_exactly` de arch-test para `pf-svc-core` (plataforma, `reglas.yaml`) aún
lista también `mensajeria`. `go.mod` conserva `pf-svc-mensajeria` porque
`cmd/migrate` aplica sus migraciones.
Las aristas síncronas co-ubicadas se resuelven con adaptadores **en proceso** de
`internal/adapters/`, cada uno respetando el presupuesto de tiempo que su
consumidor exporta, la misma taxonomía de error y la cancelación que su
adaptador HTTP (I3). Los adaptadores HTTP de esos puertos **no** se cablean aquí
porque los destinos están co-ubicados.

Adaptadores en proceso cableados (`internal/adapters/`):

| Arista | Adaptador | Puerto del consumidor |
|---|---|---|
| `operacion → catalogos` | `AptitudRecursosEnProceso` | `operacion.AptitudRecursos` y `operacion.Atomos` |
| `reportes → catalogos` | `ReportesCatalogosEnProceso` | `reportes.CatalogosPort` |
| `operacion/catalogos/reportes → identidad` (restringida, DEC-051) | `RevocacionEnProceso` | `operacion.Revocacion`, `catalogos.RevocacionPort`, `reportes.RevocacionPort` |
| `bff → operacion` | `BFFOperacionEnProceso` | `bff.OperacionPort` |
| `bff → identidad` | `BFFIdentidadEnProceso` | `bff.IdentidadPort` |
| `bff → catalogos` | `BFFCatalogosEnProceso` | `bff.CatalogosPort` |
| `bff → reportes` | `BFFReportesEnProceso` | `bff.ReportesPort` |
| `login de identidad` | `TokensIdentidad` | `identidad.TokenParser` (solo build de producción) |
| `operacion/reportes → identidad` (`listarAlcances`, DEC-149 #20) | sin adaptador: `identidad.Consultas().Alcances()` (el presupuesto lo aplica la reconstrucción del consumidor) | `operacion.Alcances`, `reportes.AlcancesPort` |

**Bus y revocación.** `core` abre el bus por `BUS_DRIVER` (ver abajo) y reparte
sus puertos: el `Publisher` y el `Subscriber` durables a los módulos que publican y
consumen, y el `Broadcaster` a `bff`, que construye su proyección de tombstones,
su consumidor de `sesion.revocada`, la frescura y el fallback a `identidad`. En la
raíz corren además el reemisor (`sesion.revocada` durable a difusión) y el latido.
`internal/busregistry` traduce el registro contractual de tipos de evento al
`bus.Registry` de la plataforma.

**Límite de las pruebas:** las que corren con `devauth` **no son evidencia de G2**
(DEC-049): ni revocación ≤30 s ni aislamiento real de tenant.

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

Las bases se crean y migran antes, con `cmd/migrate` (ver «Bootstrap de base de
datos»). `core` no aplica migraciones al arrancar.

El proveedor de identidad es **Keycloak** en los dos builds (DEC-095): desde
`identidad` v0.1.3 el módulo no arranca sin IdP, y su doble en memoria no se
puede construir desde `core`. Las variables son las del cmd de `identidad`
(`idpconfig`); `core` falla al arrancar nombrando todas las que falten, sin
imprimir valores. Cada secreto acepta también la forma `_FILE` (archivo montado):

| Variable | Valor |
|---|---|
| `IDENTIDAD_IDP` | `keycloak` (desarrollo local) o `cognito` (AWS, DEC-188) |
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

Con `IDENTIDAD_IDP=cognito` (AWS) las variables son las de `idpconfig`:
`IDENTIDAD_COGNITO_USER_POOL_ID`, `IDENTIDAD_COGNITO_CLIENT_ID` (el cliente del
`bff`, el mismo de `JWT_AUDIENCE`, DEC-188 #2), `IDENTIDAD_COGNITO_REGION`
(opcional) e `IDENTIDAD_COGNITO_TIMEOUT`. Las credenciales salen del rol de la
tarea, con los permisos de E4-T13 (`cognito-idp:Admin*` del adaptador y
`ListUsers`). La administración de usuarios también la devuelve
`identidad.IDPAdminDe`.
En producción (sin tag), `core` usa el verificador JWT real, que valida firma
contra el JWKS, expiración, `aud` e `iss`, y exige las tres variables:

| Variable | Con Keycloak | Con Cognito |
|---|---|---|
| `JWKS_URL` | `<realm>/protocol/openid-connect/certs` | `https://cognito-idp.<región>.amazonaws.com/<pool>/.well-known/jwks.json` |
| `JWT_AUDIENCE` | `ai27-internal` (mapper de audiencia del realm) | ID del cliente del `bff` |
| `JWT_ISSUER` | `<realm>`, p. ej. `https://auth.<dominio>/realms/ai27` | `https://cognito-idp.<región>.amazonaws.com/<pool>` |

El emisor lo valida `auth.ConEmisor`. Con `IDENTIDAD_IDP=cognito`, el verificador
además exige `token_use = access` (`auth.ConTokenUseAccess`): el ID token de
Cognito trae el mismo cliente y no autoriza.

Bus de eventos (ADR 29 y 37). `BUS_DRIVER` elige el transporte; `core` falla al
arrancar si el transporte no responde:

| `BUS_DRIVER` | Variables que exige |
|---|---|
| `nats` (por omisión) | `NATS_URL` |
| `aws` | `BUS_AWS_TEMA_AMPLIA`, `BUS_AWS_TEMA_RESTRINGIDA`, `BUS_AWS_COLAS`, `REDIS_URL` (difusión); credenciales y región por la cadena estándar de AWS |
| `memory` | ninguna (solo desarrollo y pruebas: no cruza procesos) |

Detalle de cada variable en el README de `pf-pkg-platform-go` («Elegir el bus al
arrancar»).

Variable obligatoria de mensajeria (E0-T14, DEC-182):

| Variable | Valor |
|---|---|
| `MENSAJERIA_BASE_URL` | **Obligatoria.** URL base del desplegable `mensajeria` (p. ej. `http://mensajeria:8080`). `core` no compone `mensajeria`: `bff` la llama por HTTP con `bffhttp.NewMensajeriaHTTP`, propaga el Bearer del usuario y aplica `bff.PresupuestoMensajeria` (2 s). Sin ella, o con un valor que no sea URL http/https con host y sin credenciales (`user:pass@`), `core` termina al arrancar con un error que nombra la variable |

**Orden de despliegue:** `core` primero y `mensajeria` después. Los mensajes esperan en SQS y en `mensajeria.outbox` mientras `mensajeria` no está arriba (el `bff` responde 503 `degradado` en conversación); nada se pierde. Con `mensajeria` primero hay dos relays del outbox y las colas `mensajeria-*` se leen por competencia, también durante el rolling update de `core` mientras queden tareas viejas. `mensajeria` valida el JWT por sí misma: `JWT_AUDIENCE` y `JWT_ISSUER` deben ser compatibles en ambos procesos. Con `-tags devauth` los tokens stub no sirven contra una `mensajeria` real.

**HTTPS (DEC-186).** `core` arma su servidor con `server.New` de `pf-pkg-platform-go` (desde v0.1.19), que con `HTTPS_ENABLED=true` sirve HTTPS con un certificado autofirmado en memoria (TLS 1.2 mínimo); vacío o `false` sirve HTTP, y cualquier otro valor hace fallar el arranque. Está pensado para ir detrás de un ALB que termina TLS. En AWS, las llamadas entre servicios (`MENSAJERIA_BASE_URL`, `PROCESAMIENTO_BASE_URL`) van por el listener interno `:9443` del ALB, con `*_BASE_URL` en `https://` (DEC-186 #3). Con HTTPS activo, el health check usa HTTPS sin validar el certificado (`curl -fsk https://localhost:8080/ready`).

Variable opcional de tracking (DEC-159 corte C):

| Variable | Valor |
|---|---|
| `PROCESAMIENTO_BASE_URL` | URL base del desplegable `tracking` (p. ej. `http://tracking:8080`). Con ella, `bff` sirve las posiciones del viaje por un adaptador HTTP con el presupuesto `bff.PresupuestoProcesamiento` (2 s), y llena `canal` (`normal`/`caido` con `desde`) en el detalle interno del viaje y en las posiciones del panel con `GET /api/v1/viajes/{id}/canal` de `tracking` (E2-T15, DEC-170 #17); el cliente nunca lo recibe. Sin ella `core` arranca igual, avisa en el log, `canal` no aparece y esa ruta responde 503 `degradado` |

```bash
SERVICE_NAME=core HTTP_ADDR=:8080 \
  JWKS_URL=... JWT_AUDIENCE=ai27-internal JWT_ISSUER=... \
  BUS_DRIVER=nats NATS_URL=nats://localhost:4222 \
  IDENTIDAD_IDP=keycloak IDENTIDAD_KEYCLOAK_...=... \
  DB_SVC_CATALOGOS_URL=... DB_OP_VIAJES_URL=... DB_OP_ASIGNACION_URL=... \
  DB_OP_BITACORA_URL=... DB_OP_AUDITORIA_URL=... DB_OP_ROSTER_URL=... DB_OP_SOLICITUDES_URL=... \
  DB_SVC_REPORTES_URL=... DB_SVC_IDENTIDAD_URL=... \
  MENSAJERIA_BASE_URL=http://localhost:8081 \
  go run ./cmd/core
```

Un entorno local completo (Postgres, NATS y Keycloak 26.7.4 con un usuario demo
por rol) lo levanta `scripts/gate-g2/entorno.sh` del repo umbral; `entorno.sh env`
imprime las variables de bases y bus (`DB_SVC_MENSAJERIA_URL` incluida, que `core` ya no lee); `MENSAJERIA_BASE_URL` se agrega aparte.

En desarrollo, con el stub de autenticación (`devauth`, DEC-049), no se necesitan
`JWKS_URL`, `JWT_AUDIENCE` ni `JWT_ISSUER`, pero sí las de Keycloak. El login y el
refresco de `identidad` responden 501: el stub no lee tokens del IdP y se trabaja
con sus tokens de desarrollo:

```bash
SERVICE_NAME=core HTTP_ADDR=:8080 NATS_URL=nats://localhost:4222 \
  IDENTIDAD_IDP=keycloak IDENTIDAD_KEYCLOAK_...=... \
  DB_SVC_CATALOGOS_URL=... DB_OP_VIAJES_URL=... DB_OP_ASIGNACION_URL=... \
  DB_OP_BITACORA_URL=... DB_OP_AUDITORIA_URL=... DB_OP_ROSTER_URL=... DB_OP_SOLICITUDES_URL=... \
  DB_SVC_REPORTES_URL=... DB_SVC_IDENTIDAD_URL=... \
  MENSAJERIA_BASE_URL=http://localhost:8081 \
  go run -tags devauth ./cmd/core

curl localhost:8080/health   # {"status":"ok"}
curl localhost:8080/ready    # {"status":"ok"} | 503
```

## Bootstrap de base de datos (`cmd/migrate`)

`cmd/migrate` corre **una vez por despliegue**, antes de `cmd/core`, con una
credencial administrativa (`DB_ADMIN_URL`, con permiso de `CREATE SCHEMA` y
`CREATE ROLE`; DEC-096). Aplica las migraciones embebidas de `catalogos`,
`identidad`, `mensajeria`, `operacion` y `reportes` con el aplicador `migrate` de
`pf-pkg-platform-go` (una transacción por módulo y dos fases entre esquemas, ADR 33)
y fija el `search_path` de los roles que usan outbox o inbox sin calificar el
esquema. Esa credencial nunca entra al proceso de `core`.

```bash
DB_ADMIN_URL=postgres://... go run ./cmd/migrate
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
(operacion rechaza un tenant o sujeto que no sea UUID).

Una petición sin una identidad de desarrollo válida se rechaza igual que sin JWT
(fallo cerrado). El stub **no emite alcance** (unidad/cliente): el alcance se
resuelve en servidor (DEC-053).

> **Las pruebas que corren con `devauth` no son evidencia de `G2`** (DEC-049): ni
> revocación ≤30 s ni aislamiento real de tenant. Eso requiere `identidad`
> integrada de verdad.

## Ramas

`pf-core-m` (main) / `pf-core-d` (desarrollo) / `pf-core-q` (QA), según
`docs/arquitectura/repo-convention.md`. Se trabaja en `pf-core-d`.

## CI

`.github/workflows/ci.yml` (ramas `pf-core-m/-d/-q`) corre tres jobs:

- **build-test:** Postgres 17 y NATS JetStream; `go build` y `go vet` de producción,
  `go test -p 1`, build y tests con `-tags devauth` (falla si alguna prueba se
  salta o si faltan las pruebas obligatorias), tests con `-tags nats`, y la
  compuerta anti-stub (el binario de producción no contiene `internal/devauth`).
- **arch-test:** `go run .../pf-pkg-platform-go/tools/arch-test@v0.1.12 .`
  (versión fijada en el workflow, puede diferir de la de `go.mod`).
- **docker:** construye la imagen con la plantilla de `pf-pkg-platform-go` y
  `CMD_PATH=./cmd/core`, nunca con `-tags devauth`.

Los PR de promoción `-d → -q → -m` los gobierna el flujo de promoción del repo
(`promotion-pr-dq.yml`, `promotion-pr-qm.yml`).

## Pendientes

- **Manifiestos de despliegue:** fuera del alcance de este repo (el despliegue en
  AWS lo define ADR 37). No hay task definitions ni manifiestos aquí.
- **Brechas en `docs/DEUDA-TECNICA.md`** del workspace de producto.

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
