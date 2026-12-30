# CHANGELOG

## 2026-12-30 12:30 — Sube `pf-svc-bff` a `v0.1.41` y contratos a `v0.1.0-tracer.61`: el seguimiento del cliente deja de traer la clave `posicion` (DEC-172 #5)

**Para quién:** quien despliega `core` y el portal del cliente.

**Resumen:** `pf-svc-bff` `v0.1.41` (PR #161) adopta el contrato `tracer.61`, que retira `ViajeSeguimiento.posicion` y `posiciones` y los esquemas `PosicionCliente` y `PosicionEscoltaCliente`. El `bff` ya no los llenaba desde `v0.1.38`, pero con `tracer.60` la respuesta de `seguirViaje` todavía llevaba la clave `posicion` en `null`. Con este cambio la clave deja de salir. Quien no leyera esos campos no cambia nada. El gate G2 lo detectaba (C2b).

**Cambios:**
- `go.mod`, `go.sum`: `pf-svc-bff` de `v0.1.40` a `v0.1.41` y `api-client-go` de `v0.1.0-tracer.60` a `v0.1.0-tracer.61`. Sin cascada de otros módulos AI27. Sin cambios de código.

**Verificación:** `go build`, `go vet` (también `-tags devauth` y `-tags nats`) y `go test ./...` sin DB.

## 2026-12-29 — `core` acepta Cognito como IdP (E4-T10, E4-T12, DEC-188)

**Para quién:** el despliegue de `argos-dev`, donde la tarea de `core` tiene `IDENTIDAD_IDP=cognito` y hoy no arranca (`valor no aceptado`).

**Cambios:**
- `cmd/core/idp.go`: `construirIDP` acepta `IDENTIDAD_IDP=cognito` y arma el adaptador con `identidad.NewIDPCognito`; Keycloak sigue para desarrollo local. `IDPAdminDe` devuelve la administración de Cognito (E4-T11).
- `cmd/core/auth_prod.go`: el emisor lo valida `auth.ConEmisor` de `platform-go` y se borra el envoltorio `verificadorConEmisor` (era un atajo hasta que `platform-go` lo ofreciera). Con Cognito, el verificador exige `token_use = access` (`auth.ConTokenUseAccess`, DEC-188 #2).
- Pruebas: `TestAutenticadorPorIdP` firma tokens contra un JWKS de prueba (Keycloak sin `token_use` pasa; con Cognito el ID token y el de otro pool se rechazan) y `TestConstruirIDPConCognito`.
- `go.mod`: `pf-svc-identidad` y `pf-pkg-platform-go` a sus versiones con Cognito.
- `README.md`: variables de Cognito.

## 2026-12-23 14:30 [docs] — README al día con el estado de `-d`

**Resumen:** El README seguía describiendo a `core` con `mensajeria` adentro (`DB_SVC_MENSAJERIA_URL`, `MENSAJERIA_DISPONIBLE_MINUTOS`, adaptador `bff → mensajeria`) y sin `BUS_DRIVER`, `cmd/migrate` ni HTTPS.

**Cambios:**
- `core` pasa a cinco módulos cableados (`mensajeria` es otro desplegable, E0-T14, DEC-182). Quita `DB_SVC_MENSAJERIA_URL` de las variables que lee `core`, el pool y el adaptador en proceso de `mensajeria`, y documenta `MENSAJERIA_BASE_URL` (obligatoria) y su orden de despliegue.
- Documenta `BUS_DRIVER` y sus variables, `cmd/migrate` (`DB_ADMIN_URL`) y `HTTPS_ENABLED` con las llamadas entre servicios por el listener interno `:9443` del ALB (DEC-186).
- Corrige el CI (tres jobs), quita las versiones de módulos que envejecen, las esperas de ADR 32 y las brechas ya resueltas.

**Archivos modificados:**
- `README.md`
- `CHANGELOG.md`

## 2026-12-23 13:50 — Sube `pf-svc-bff` a `v0.1.40`, `pf-svc-operacion` a `v0.1.27` y contratos a `v0.1.0-tracer.60`: destino, fecha y tracto en el listado del cliente

**Para quién:** quien despliega `core` y el portal del cliente.

**Resumen:** `pf-svc-operacion` `v0.1.27` (PR #132) devuelve el tracto vigente del viaje (`Viaje.tracto`) en `listarViajes` y `obtenerViaje`: el que capturó el cliente o, si la editó, el de la ficha técnica (DEC-167 #6, DEC-187 #3), y `crearViaje` ya guarda el tracto que manda Operación. `pf-svc-bff` `v0.1.40` (PR #157) lo pasa al listado (`ViajeResumen`, ambas audiencias) junto con los `destinos` (como `DestinoCliente`, sin `arribo`) y la `fecha_hora_servicio`, y agrega el `tracto` al seguimiento del cliente (contrato `tracer.60`, DEC-167 #9). Sigue sin enviarse la posición de la escolta al cliente (DEC-172 #5).

**Cambios:**
- `go.mod`, `go.sum`: `pf-svc-bff` de `v0.1.39` a `v0.1.40`, `pf-svc-operacion` de `v0.1.26` a `v0.1.27` y `api-client-go` de `v0.1.0-tracer.59` a `v0.1.0-tracer.60`. Sin cascada de otros módulos AI27. Sin cambios de código. `operacion` `v0.1.27` trae además la plataforma `v0.1.18` (#128), por debajo de la `v0.1.19` que ya fija `core`.

**Verificación:** `go build`, `go vet` (también `-tags devauth` y `-tags nats`) y `go test ./...` sin DB.

## 2026-12-22 17:50 — Sube `pf-svc-bff` a `v0.1.39` y contratos a `v0.1.0-tracer.59`: datos del viaje en el seguimiento del cliente

**Para quién:** quien despliega `core` y el portal del cliente.

**Resumen:** `pf-svc-bff` `v0.1.39` (PR #150) llena en `seguirViaje` y `transicionarViajeCliente` el `origen`, los `destinos` (como `DestinoCliente`: `nombre`, `numero_envio`, `fecha_cita`, sin `arribo`) y la `fecha_hora_servicio` del viaje (contrato `tracer.59`, DEC-167 #9, DEC-187). Con esto el detalle del portal puede dejar de leer todo el listado (DT-42). Sigue sin enviarse la posición de la escolta al cliente (DEC-172 #5, desde `v0.1.38`).

**Cambios:**
- `go.mod`, `go.sum`: `pf-svc-bff` de `v0.1.38` a `v0.1.39` y `api-client-go` de `v0.1.0-tracer.58` a `v0.1.0-tracer.59`. Sin cascada de otros módulos AI27. Sin cambios de código.

**Verificación:** `go build`, `go vet` (también `-tags devauth` y `-tags nats`) y `go test ./...` sin DB.

## 2026-12-22 17:30 — Sube `pf-svc-bff` a `v0.1.38`: el cliente deja de recibir la posición de la escolta (DEC-172 #5)

**Para quién:** quien despliega `core`. **Urgente.**

**Resumen:** `pf-svc-bff` `v0.1.38` (PR #151 del bff) deja de llamar a `procesamiento` para la audiencia Cliente y de llenar `posiciones` en `seguirViaje` y `transicionarViajeCliente`. Antes, `core` en `-m` (con `bff v0.1.37`) mandaba al portal del cliente la posición de la escolta (`lat`, `lon`, rumbo, velocidad, frescura, movimiento), lo que DEC-172 prohíbe.

**Cambios:**
- `go.mod`, `go.sum`: `pf-svc-bff` de `v0.1.37` a `v0.1.38`. Sin cascada: ningún otro módulo AI27 cambia. Sin cambios de código.

**Verificación:** `go build`, `go vet` (también `-tags devauth` y `-tags nats`) y `go test ./...` sin DB.

## 2026-12-22 16:00 — Sube `pf-pkg-platform-go` a `v0.1.19`: HTTPS opcional con `HTTPS_ENABLED=true` (DEC-186)

**Resumen:** plataforma `v0.1.19` (tag sobre `38a1626` de `pf-platform-m`) hace que `server` sirva HTTPS cuando `HTTPS_ENABLED=true`, con certificado autofirmado en memoria y TLS 1.2 como mínimo. Sin la variable todo sigue en HTTP, así que este bump no cambia nada hasta que infraestructura la active. Sin cambios de código.

**Cambios:**
- `go.mod`, `go.sum`: plataforma `v0.1.18` a `v0.1.19`. `go mod tidy` no movió ningún otro módulo.
- Sin renombres de constantes de enum: `go build ./...` limpio justo tras `go get`.

**Para infraestructura (DEC-186):**
- Con `HTTPS_ENABLED=true` el servicio sirve HTTPS autofirmado; el ALB termina TLS con su certificado y vuelve a cifrar hacia la tarea.
- Las llamadas entre servicios van por el listener interno `:9443` del ALB, no por Service Connect. Por eso las variables `*_BASE_URL` deben ser `https://` al nombre del listener (las configura infraestructura).
- El health check debe ir por HTTPS sin validar el certificado: `curl -fsk https://…/ready`.

**Archivos modificados:**
- `go.mod`
- `go.sum`
- `CHANGELOG.md`

## 2026-12-22 14:05 — Sube `pf-svc-bff` a `v0.1.37` y el cliente de contratos a `tracer.58`: ruta de flota en vivo

**Resumen:** `core` consume `pf-svc-bff v0.1.37` (tag sobre `04800aa` de `pf-bff-m`) y `api-client-go v0.1.0-tracer.58` (freeze). Las dos subidas van juntas porque el bff nuevo se compila contra el cliente nuevo.

**Cambia el comportamiento:**
- Ruta nueva `GET /api/v1/flota/estado-vivo` (bff PR #146), servida por el bff de `core`. El rol sin facultad recibe 403.
- `DeTransporte` del bff cambia globalmente: sus errores ya no conservan la causa de `net/http`, así que los logs del bff dejan de traer la causa de transporte (por ejemplo, conexión rechazada).
- El tracking de destino puede no traer aún la ruta de flota de `procesamiento`. En ese caso la flota responde `degradado` (503). `procesamiento` solo se promueve con la confirmación de Daniel (DT-45).

**Cambios:**
- `go.mod`, `go.sum`: `pf-svc-bff` `v0.1.36` a `v0.1.37`; `api-client-go` `tracer.56` a `tracer.58`. `go mod tidy` no movió ningún otro módulo de AI27 y `go build ./...` quedó limpio justo después (sin renombres de constantes de enum, `git-workflow.md` §8).
- `ProcesamientoPort` del bff ganó `ListarEstadoVivoFlota`. En `cmd/core/main.go`, `procesamientoDesdeEnv` usa `bffhttp.NewProcesamientoHTTP`, que ya lo implementa; no hay otro implementador ni doble en las pruebas de `core`. Sin cambios de código.

**Archivos modificados:**
- `go.mod`
- `go.sum`
- `CHANGELOG.md`
## 2026-12-21 18:05 — `core` sin `mensajeria`: `bff → mensajeria` por HTTP (E0-T14 paso 2)

**Resumen:** `core` deja de componer `mensajeria` en proceso (ADR 17, DEC-182). `mensajeria` corre solo como su desplegable (`cmd/mensajeria`) y el `bff` de `core` la llama con `bffhttp.NewMensajeriaHTTP`, que propaga el Bearer del usuario. Queda un solo relay de outbox de `mensajeria` y `core` ya no abre sus consumidores. Sube `pf-svc-bff` de `v0.1.35` a `v0.1.36`: el adaptador HTTP resuelve viaje → conversación para el portal cliente y manda 502/503/504 de `mensajeria` a `degradado` (bff PR #141).

**Cambios:**
- `cmd/core/main.go`: se quita `mensajeria.New`, el pool `svc_mensajeria` (`DB_SVC_MENSAJERIA_URL`), `MENSAJERIA_DISPONIBLE_MINUTOS` y el módulo de la lista de módulos. `mensajeriaDesdeEnv` lee `MENSAJERIA_BASE_URL` (obligatoria; error fijo que nombra la variable y no filtra el valor) y construye el adaptador HTTP del `bff` (presupuesto `bff.PresupuestoMensajeria`).
- `internal/adapters`: se borran `bff_mensajeria.go` y su prueba (adaptador en proceso, sin uso). `bff_emergencias_por_id.go` pasa a `bff_detalle_reaccion.go` y conserva solo las lecturas de operacion y catalogos.
- `cmd/core/wiring_test.go`: `mensajeria-alcance` sale de los workers esperados; la prueba de consumidores de `mensajeria` se cambia por `TestCoreNoAbreWorkersDeMensajeria`; nueva `TestMensajeriaDesdeEnv` (incluye URLs con credenciales y comprueba que el error no las repite).
- `cmd/core/humo_integration_test.go`: el humo ya no verifica la conversación (pasos 6 a 8); esa cobertura pasa al arnés manual de dos procesos. En CI queda `TestMensajeriaHTTPPropagaBearer`: el adaptador de `core` llama a un `httptest` que simula `mensajeria`, con la ruta del contrato y el Bearer del usuario.
- `go.mod`, `go.sum`: `pf-svc-bff` `v0.1.35` a `v0.1.36`. `go mod tidy` no movió otro módulo de AI27 y `go build ./...` quedó limpio justo después (sin renombres de constantes de enum).
- `README.md`: `MENSAJERIA_BASE_URL` y arista `mensajeria → identidad` fuera de la tabla en proceso.
- `cmd/migrate` no cambia: sigue aplicando las migraciones de `mensajeria` (bootstrap de base). `go.mod` sigue requiriendo `pf-svc-mensajeria` solo por `migrations`.

**Despliegue:** orden seguro, `core` primero y `mensajeria` después. Con `core` nuevo y `mensajeria` aún sin desplegar, el `bff` responde 503 `degradado` en conversación y emergencias, y los mensajes esperan en SQS y en `mensajeria.outbox` sin perderse. Con `mensajeria` primero y `core` viejo vivo hay dos relays del outbox y las cinco colas se leen por competencia; lo mismo pasa durante el rolling update de `core` mientras queden tareas viejas, así que debe terminar (sin tareas viejas) antes de levantar `mensajeria`. `core` nuevo exige `MENSAJERIA_BASE_URL` (sin ella no arranca y ECS conserva las tareas viejas) y deja de leer las colas `mensajeria-conversacion-habilitada`, `mensajeria-conversacion-cerrada`, `mensajeria-conversacion-solicitud`, `mensajeria-roles` y `mensajeria-alcance`, que pasan a `cmd/mensajeria`.

**Cambia el comportamiento:** con `mensajeria` caída, el `bff` de `core` responde 503 `degradado` en conversación, bandeja y emergencias, y `core` sigue vivo. `MENSAJERIA_BASE_URL` es obligatoria; `DB_SVC_MENSAJERIA_URL` y `MENSAJERIA_DISPONIBLE_MINUTOS` ya no se leen. `mensajeriaDesdeEnv` rechaza URLs con credenciales (`user:pass@`). `mensajeria` valida el JWT por sí misma: necesita `JWT_AUDIENCE` y `JWT_ISSUER` compatibles con los tokens que acepta `core`. Con `-tags devauth` los tokens stub no sirven contra una `mensajeria` real.

**Prueba real (bff v0.1.36 + `cmd/mensajeria` de `pf-msg-m`):** con la conversación sembrada por `viaje.mensajeria_habilitada`, un Cliente dueño obtiene 200 en `GET /viajes/{id}/conversacion` (el bff resuelve y llama a `/conversaciones/{conversacion_id}` con su Bearer); otro Cliente y un viaje inexistente reciben el mismo 404; con `mensajeria` apagada el Cliente y el interno reciben 503 `degradado` (con un proxy que contesta 502 y con conexión rechazada); un JWT interno obtiene 200 en `GET /conversaciones/{conversacion_id}`. Con el pin `v0.1.35` el mismo paso da 404.

**Archivos modificados:**
- `go.mod`
- `go.sum`
- `cmd/core/main.go`
- `cmd/core/wiring_test.go`
- `cmd/core/humo_integration_test.go`
- `internal/adapters/bff_mensajeria.go` (eliminado)
- `internal/adapters/bff_mensajeria_test.go` (eliminado)
- `internal/adapters/bff_detalle_reaccion.go` (antes `bff_emergencias_por_id.go`)
- `README.md`
- `CHANGELOG.md`

## 2026-12-21 16:55 — Sube `pf-pkg-platform-go` a `v0.1.18`: un corte de Redis ya no tumba `/ready`

**Resumen:** el `Ready` de la difusión Redis ya no hace `Ping` (PR #73 de plataforma), así que un corte de Redis con la réplica ya arrancada deja de devolver 503 en `/ready`. Como core compone bff, operacion y mensajeria, el efecto solo llega a producción con este bump. Sin cambios de código.

**Cambios:**
- `go.mod`, `go.sum`: plataforma `v0.1.15` a `v0.1.18`. `go mod tidy` no arrastró otros módulos.
- Sin renombres de constantes de enum al compilar (`go build ./...` limpio justo tras `go get`).

**Comportamiento:** con Redis pausado ~20 s, `/ready` sigue en 200 y el log trae `WARN difusión Redis: se perdió la conexión` y luego `INFO difusión Redis: conexión restablecida`. Con Redis caído antes de arrancar, core sigue fallando al arrancar (`abrir el bus: conectar a Redis para la difusión`).

**Archivos modificados:**
- `go.mod`
- `go.sum`
- `CHANGELOG.md`

## 2026-12-17 17:55 — Bus por `BUS_DRIVER`: core corre sobre SNS/SQS y Redis, además de NATS (E0-T13)

**Resumen:** core elige el transporte del bus al arrancar con `BUS_DRIVER` (`nats`, el default y el comportamiento de antes; `aws`; `memory`). Con `aws`, los eventos de dominio van por SNS FIFO y SQS FIFO y la difusión de `sesion.revocada` a las réplicas, por Redis (ADR 37 §5). Sube `pf-pkg-platform-go` de `v0.1.13` a `v0.1.15`.

**Compatibilidad:** sin `BUS_DRIVER` todo igual: NATS y `NATS_URL` obligatoria. Con `aws` o `memory`, `NATS_URL` ya no se exige. El texto del error de conexión a NATS ya no incluye la URL.

**Cambios:**
- `cmd/core/main.go`: `abrirBus(ctx, getenv)` llama a `busdriver.Abrir` con el registro contractual y devuelve `busdriver.Puertos` (`Publisher`, `Subscriber`, `Broadcaster`); desaparece `busCableado`, que guardaba los tipos concretos de NATS. `variablesDelBus` exige `NATS_URL` solo con el driver por defecto. El reemisor de revocación y el latido pasan de `busnats.*` a `bus.NuevoReemisor` y `bus.NuevoEmisorHeartbeat` (incompatibles en plataforma `v0.1.14`; mismos argumentos).
- `cmd/core/bus_driver_test.go` (sin etiqueta): variables exigidas por driver, `memory` entrega por el registro contractual real, `aws` sin configuración falla listando lo que falta, driver desconocido falla.
- `cmd/core/bus_test.go` (etiqueta `nats`): adaptado a la firma nueva.
- `go.mod`, `go.sum`: plataforma `v0.1.15` (trae el SDK de AWS y `go-redis`; el binario de core pasa de 38.2 a 56.3 MB, unos 18 MB).
- `cmd/core/main.go`: `workersDelBus` agrupa el reemisor y el latido para poder probarlos; `variablesDelBus` ignora espacios alrededor de `BUS_DRIVER`, igual que `Abrir`.
- `cmd/core/bus_driver_test.go`: `workersDelBus` reemite lo publicado como `sesion.revocada` por la difusión y no difunde otros tipos, y trae el reemisor y el latido.

**Variables con `BUS_DRIVER=aws`:** `BUS_AWS_TEMA_AMPLIA`, `BUS_AWS_TEMA_RESTRINGIDA`, `BUS_AWS_COLAS` (JSON `{"<consumidor>": {"url": "...", "dlq_url": "..."}}`) y `REDIS_URL`. Credenciales y región, por la cadena estándar de AWS.

**Consumidores que core necesita en `BUS_AWS_COLAS` (12)**, con la superficie del tema al que cuelga cada cola y los tipos que su política de filtro de SNS debe dejar pasar (una política más estrecha que el código descarta eventos sin avisar):

| Cola | Superficie | Tipos |
|---|---|---|
| `reemisor-broadcast` | amplia | `sesion.revocada` |
| `operacion-catalogos` | amplia | `catalogo.actualizado` |
| `operacion-alcance` | amplia | `alcance.cambiado` |
| `operacion-emergencia` | **restringida** | `emergencia.nota_agregada` |
| `operacion-sin-senal` | amplia | `sin_senal.detectado`, `sin_senal.recuperado` |
| `reportes` | amplia | `viaje.creado`, `viaje.estado_cambiado`, `viaje.asignado`, `viaje.reasignado` |
| `reportes-alcance` | amplia | `alcance.cambiado` |
| `mensajeria-conversacion-habilitada` | amplia | `viaje.mensajeria_habilitada` |
| `mensajeria-conversacion-cerrada` | amplia | `viaje.cerrado` |
| `mensajeria-conversacion-solicitud` | amplia | `solicitud.creada`, `solicitud.estado_cambiado` |
| `mensajeria-roles` | amplia | `rol.asignado`, `rol.revocado`, `sujeto.desactivado`, `sujeto.reactivado` |
| `mensajeria-alcance` | amplia | `alcance.cambiado` |

Cada cola lleva su DLQ y entrega cruda de SNS. `mensajeria-catalogos` **no** se crea en core a propósito: `mensajeria` la crea solo con `Deps.Catalogos` y core lo pasa en `nil`; si algún día se cablea, core fallará al arrancar con su nombre. Un consumidor que falte hace que core falle al arrancar con su nombre, de uno en uno. Los tipos salen de las ramas `-d` de `operacion`, `reportes` y `mensajeria` en las versiones que core fija.

**Límites conocidos con `aws`:**
- La difusión es efímera: una revocación se pierde si ninguna réplica está suscrita a Redis en ese instante. Si Redis cae unos 2.5 min, el reemisor agota los 5 intentos (30 s cada uno) y la revocación va a la DLQ de `reemisor-broadcast`; solo converge por el snapshot y el latido (ADR 26). Hay que decidir si esa DLQ se vigila o se reprocesa.
- Los logs de `bus/aws` salen por `slog.Default()`, en texto, no por el logger JSON de core (core no llama `slog.SetDefault`), igual que otros logs que ya salían así.

**Cómo se probó:**
- `go build`, `go vet`, `gofmt` y `go test ./...` en verde; las pruebas con etiqueta `nats`, contra NATS real.
- Arranque real: core compilado para linux/arm64 con `BUS_DRIVER=aws` contra Postgres, moto (SNS y SQS), Redis y el emisor de JWKS. `/ready` responde 200 con los 25 workers en `ok` (incluidos los 12 consumidores `bus-durable:*`, el latido y el reemisor), y los latidos llegan por Redis cada 5 s.
- Revisión semántica (`.scratch/semantic-review/core-132.md`): con dos réplicas, sobre NATS y sobre SQS en moto con Redis, cada revocación se reemitió una sola vez y las dos réplicas recibieron las 10.
- No probado: entrega de un evento de dominio de punta a punta desde core (no se disparó una acción que escriba en la outbox), ni contra SNS, SQS y ElastiCache reales (espera a E0-T11 y E0-T12).

**Archivos modificados:** `cmd/core/main.go`, `cmd/core/bus_test.go`, `cmd/core/bus_driver_test.go`, `go.mod`, `go.sum`, `CHANGELOG.md`.

## 2026-12-15 10:20 — Comentario del umbral de alerta sin señal: 90 s (DEC-170 #16)

**Resumen:** el comentario de `ObtenerUmbralAlertaSinSenal` decía 60 s como valor sembrado; la migración 0019 de `catalogos` lo sube a 90 s. Solo comentario, sin cambio de comportamiento.

**Cambios:**
- Comentario corregido a 90 s. Las demás menciones de 60 s del repo son entradas históricas del CHANGELOG y no se tocan.

**Archivos modificados:**
- `internal/adapters/bff_catalogos.go`
- `CHANGELOG.md`

## 2026-12-14 — Aviso de canal de señal caído (E2-T15, DEC-170 #12 a #18): pines contratos `tracer.56`, `bff` v0.1.35, `catalogos` v0.1.12 y `mensajeria` v0.1.13

**Para quién:** quien despliega `core`. El detalle interno del viaje y `GET /api/v1/viajes/{id}/posiciones` traen `canal` (`normal`, o `caido` con `desde`) para los roles internos con acceso al viaje, solo en un viaje en curso con al menos una unidad con GPS enlazado. El cliente nunca lo recibe. Con el canal caído `tracking` no abre `SIN_SENAL` nuevas; la ya abierta no se reevalúa. El plazo de `SIN_SENAL` por omisión es 90 s (`catalogos` v0.1.12, DEC-170 #16).

**Aviso de despliegue:** `catalogos` v0.1.12 corre la migración 0019 al migrar `core`: el umbral de alerta pasa de 60 s a 90 s si nadie lo fijó (un valor fijado por PUT no se toca). Orden: primero `procesamiento`, luego migrar y reiniciar `catalogos` para que salga `parametro.cambiado`. La E2E de este aviso vive en el repo raíz (PR chico del arnés, `ai27-platform-context` #4).

**Cambios:**
- `go.mod`: contratos `tracer.55` a `tracer.56`, `bff` `v0.1.33` a `v0.1.35`, `catalogos` `v0.1.11` a `v0.1.12` y `mensajeria` `v0.1.12` a `v0.1.13`. Un `go get` por módulo y `go mod tidy`; sin `replace`. `operacion` (`v0.1.26`), `identidad` (`v0.1.10`), `reportes` (`v0.1.7`) y `platform-go` no tienen tag nuevo (`operacion`, `reportes` y `mensajeria` tienen commits posteriores a su último tag; ningún pin se mueve por eso). Todos los tags están en su rama `-m`.
- `go build ./...` justo tras el bump (§8), con y sin `-tags devauth`: compila sin tocar código; ningún renombre de constantes de enum ni método nuevo en los puertos.
- Sin código nuevo: `PROCESAMIENTO_BASE_URL` ya cableaba `bffhttp.NewProcesamientoHTTP` en `bff.Deps.Procesamiento` (`cmd/core/main.go`, `procesamientoDesdeEnv`); `bff` v0.1.35 usa ese puerto para `ObtenerCanalViaje`. Sin la variable, `canal` no aparece.
- `README.md`: la fila de `PROCESAMIENTO_BASE_URL` documenta el uso para `canal`.
- E2E (fuera del CI de los repos, `scripts/e2e-tracking-motive/escenario-canal-senal.sh` del repo `ai27-platform-context`, PR aparte `chore/e2e-canal-senal`): `core` de esta rama, `tracking` en `pf-proc-m` `68cba14`, NATS real y Motive falso con 503. 61 de 61 aserciones por la API de `core`. Canal sano: `normal` sin `desde` en detalle y posiciones (monitorista, administrador y jefe operativo). Con Motive en 503, el canal pasa a `caido` con `desde` en 1 a 2 s y el mismo `desde` en detalle y posiciones durante los 35 s siguientes; la unidad en marcha que deja de reportar no abre `SIN_SENAL` (plazo de 20 s); la condición abierta antes de la caída sigue abierta, sin eventos nuevos. Al volver Motive: `normal` sin `desde`, la condición previa sigue abierta con la unidad sin reportar, otra unidad sin reportar sí abre la suya (rige la regla de siempre) y ambas se cierran al reportar. Cliente: `seguirViaje`, `seguirViaje` de otro viaje y la lista no traen `canal`, y el detalle y las posiciones del panel dan 403. `reaccion`, `ejecutivo` y `cotizacion`: 403 en detalle y posiciones. Viaje con unidad sin GPS y viaje asignado sin iniciar: sin `canal`. El `coordinador` sin supervisores a cargo no accede al viaje. Regresión: `escenario-sin-senal.sh` con sus refs (`core` `3aee675`, `tracking` `1ec4640`) sigue en 45 de 45.
- Observación para `procesamiento` (no bloquea): `tracking` registra una línea `ERROR` "lectura de posiciones falló ... context canceled" al inicio de la lectura, cuando `bff` cancela la consulta del canal. No es falla de `core`.

**Archivos modificados:** `go.mod`, `go.sum`, `README.md`, `CHANGELOG.md`.

## 2026-12-07 — Alerta de pérdida de señal (E2-T14, DEC-166): pines `bff` v0.1.33, `catalogos` v0.1.11, `operacion` v0.1.26 y contratos `tracer.55`

**Para quién:** quien despliega `core`. La condición `SIN_SENAL` aparece en el detalle interno del viaje (monitorista del cliente, supervisor, coordinador, jefe operativo y administrador) cuando una unidad en marcha pasa más del plazo sin reportar, y se cierra sola al volver a reportar. El cliente no la ve. El plazo (60 s al inicio) se lee y se fija en `GET`/`PUT /api/v1/parametros/alerta-sin-senal` (escriben `administrador` y `coordinador`).

**Cambios:**
- `go.mod`: contratos `tracer.54` a `tracer.55`, `bff` `v0.1.32` a `v0.1.33`, `catalogos` `v0.1.10` a `v0.1.11` y `operacion` `v0.1.25` a `v0.1.26`. Un `go get` por módulo y `go mod tidy`; sin `replace`. `procesamiento` no está en `go.mod` (`core` solo lo consume por HTTP, `PROCESAMIENTO_BASE_URL`): el SHA `1ec4640` de `pf-proc-m` es el que corre el E2E como `tracking`.
- `go build ./...` justo tras el bump (§8): la única falla fue la esperada, `BFFCatalogosEnProceso` sin `FijarUmbralAlertaSinSenal`; ningún renombre de constantes de enum.
- `internal/adapters/bff_catalogos.go`: `ObtenerUmbralAlertaSinSenal` y `FijarUmbralAlertaSinSenal`, con el patrón de frescura (`bff.PresupuestoCatalogos`, `traducirErrorBFFCatalogos`; el rol lo guarda el `bff`).
- Bus: no hay cambio de código. `busregistry.Nuevo()` se construye desde el registro del contrato `tracer.55`, que ya trae `sin_senal.detectado`, `sin_senal.recuperado` y `parametro.cambiado`; `TestNuevoAceptaTiposDelContrato` los exige ahora. `operacion` abre su durable `operacion-sin-senal` por el bus de `core` sin cableado nuevo.
- `cmd/migrate`: sin cambio. No migra `procesamiento` (es otro desplegable): su `cmd/migrate` (0009 y `ALTER ROLE op_procesamiento SET search_path`) debe correr después del de `core` y antes de arrancar `tracking`; el E2E lo hace en ese orden.
- Pruebas: los dos métodos entran a `TestBFFCatalogosFlota` y a los fakes de catalogos de `adapters`.
- E2E (fuera del CI de los repos, en `scripts/e2e-tracking-motive/` del repo `ai-27`): `core` de esta rama, `tracking` en `pf-proc-m` `1ec4640`, NATS real y Motive falso. 45 de 45 aserciones por la API de `core`. Plazo de 60 s: la condición se abre a los 63 s de la última muestra (no a los 40 s), la ve el monitorista del cliente y el administrador, no el monitorista de otro cliente (404) ni el cliente (403 en el detalle; su seguimiento no la trae); al volver a reportar se cierra con `cerrada_en`. El `PUT` del coordinador a 20 s llega a `tracking` por `parametro.cambiado` y la condición se abre a los 23 s; el jefe operativo recibe 403. Con dos unidades en el viaje hay una sola condición, un `detectado` y un `recuperado`; sigue abierta mientras una unidad no reporta. Sin líneas de error ni de aviso en `core` ni en `tracking`.

**Archivos modificados:** `go.mod`, `go.sum`, `internal/adapters/bff_catalogos.go`, `internal/adapters/bff_catalogos_test.go`, `internal/adapters/aptitud_recursos_test.go`, `internal/adapters/reportes_catalogos_test.go`, `internal/busregistry/busregistry_test.go`, `CHANGELOG.md`.

## 2026-12-07 — Movimiento de la escolta y dirección en el panel (E2-T13, DEC-165): pines `bff` v0.1.32 y contratos `tracer.54`

**Para quién:** quien despliega `core`. `posiciones` del seguimiento del cliente y `GET /api/v1/viajes/{id}/posiciones` (panel) traen `movimiento` (`en_marcha`, `detenido`, `estacionado`, `sin_senal`), aparte de `frescura`. El panel además recibe `direccion`; el cliente nunca recibe `direccion` ni `estado_vehiculo`.

**Cambios:**
- `go.mod`: `bff` `v0.1.31` a `v0.1.32` y contratos `tracer.53` a `tracer.54`. Un `go get` por módulo y `go mod tidy`: ningún otro módulo AI27 cambia (ni `platform-go` v0.1.13, `catalogos`, `identidad`, `mensajeria`, `operacion`, `reportes`); la versión mínima que exige cada dependencia ya estaba cubierta, así que MVS no subió nada más. Sin `replace`.
- Sin código nuevo: `go build ./...` (con y sin `-tags devauth`) compila sin tocar `internal/adapters`. `bff` v0.1.32 no cambió `CatalogosPort` ni `ProcesamientoPort`, y el compilador no pidió adaptadores. Tampoco hubo renombres de constantes de enum (§8 de git-workflow).
- Verificado de punta a punta (fuera del repo, arnés efímero con NATS real y Motive falso; `core` de esta rama y tracking en `pf-proc-m` 6fbe398, que incluye el PR #34): 186 de 186 aserciones por la API de core. Con `vehicle_state` por vehículo y direcciones sintéticas: `estacionado` con muestra de 4 días, `off` y 0 km/h (cliente y panel, con `frescura` `stale`); `en_marcha` (`moving` y `on` con velocidad > 0); `detenido` (`on` y 0 km/h); `sin_senal` con umbral de 10 s fijado por `PUT /api/v1/parametros/frescura-posicion` y muestra congelada (`on` y `moving`); `off` con 0 km/h nunca `sin_senal` (24 s de edad). El JSON del cliente no trae `direccion`, `estado_vehiculo`, `vehicle_id` ni `unidad_id`. `reaccion`, `ejecutivo` y `cotizacion` reciben 403 en las posiciones del panel; el cliente de otro tenant, 404 en el seguimiento. Incluye el caso del cliente que no ve la muestra tomada en el servicio de otro. La rama «sin umbral» queda cubierta solo por las pruebas unitarias del bff.
- `cmd/migrate` real dos veces seguidas sobre una base vacía: código 0 las dos veces, sin errores.

**Archivos modificados:** `go.mod`, `go.sum`, `CHANGELOG.md`.

## 2026-12-07 — Enlace de vehículos de Motive (E2-T12, DEC-163): pines `bff` v0.1.31, `catalogos` v0.1.10, `operacion` v0.1.25 y contratos `tracer.53`

**Para quién:** quien despliega `core`. El jefe operativo, el coordinador y el administrador enlazan un vehículo del catálogo con su `vehicle_id` de Motive desde la API de `core` y ven los vehículos de Motive «sin enlazar» con sugerencia por número económico. La posición llega al seguimiento del cliente sin sembrar nada en tracking.

**Cambios:**
- `go.mod`: `bff` `v0.1.30` a `v0.1.31`, `catalogos` `v0.1.9` a `v0.1.10`, `operacion` `v0.1.24` a `v0.1.25` y contratos `tracer.52` a `tracer.53`. Un `go get` por módulo y `go mod tidy`: ningún otro módulo AI27 cambia (ni `platform-go` v0.1.13, `identidad`, `mensajeria`, `reportes`); sin `replace`. `go build` no pidió renombrar constantes de enum (§8).
- `internal/adapters/bff_catalogos.go`: los cinco métodos nuevos de `bff.CatalogosPort` en proceso (`ObtenerEnlaceMotiveVehiculo`, `CrearEnlaceMotive`, `CambiarEnlaceMotive`, `QuitarEnlaceMotive`, `ListarEnlacesMotive`), con `bff.PresupuestoCatalogos` y `traducirErrorBFFCatalogos`. `ListarEnlacesMotive` copia el handler HTTP de catalogos (I3): `solo_vigentes` ausente es `true` y el cursor pasa tal cual.
- Cableado: sin cambios en `cmd/core/main.go`. Core ya inyecta `BusPublisher` y el pool `op_roster`, así que los workers nuevos entran solos por `Workers()`: `republicar-enlaces:catalogos`, `outbox-relay:roster` y `republicacion:unidad.cambiada`. Los tres salen listos en `/ready` y este no espera al bus. El `search_path=roster` de `op_roster` ya lo fija `cmd/migrate` (PR #114); lo confirma `TestMigrateDosVecesYLlegaLoNuevo`.
- Pruebas: los cinco métodos entran a `TestBFFCatalogosFlota`; `TestBFFCatalogosEnlacesMotive` cubre el default de `solo_vigentes`, `false` explícito, el cursor y la categoría `Conflicto` con su código; `TestCatalogosAportaRelay` exige también `republicar-enlaces:catalogos`; los fakes de catalogos implementan `ObtenerEnlaceMotiveVehiculo` y `ListarEnlacesMotive`.
- Verificado de punta a punta (fuera del repo, arnés efímero con NATS real y Motive falso, tracking en `pf-proc-m` f52ef2a): 91 de 91 aserciones por la API de core. Crear, cambiar, quitar y dar de baja el enlace; `sin-enlazar` con sugerencia; la posición aparece en el seguimiento del cliente en 4 s tras el `POST` (ciclo de 5 s); las muestras viejas conservan unidad; 403 a monitorista y cliente; el reinicio de core republica sin duplicar.
- `cmd/migrate` real dos veces seguidas sobre una base vacía: código 0 las dos veces, sin errores.

**Archivos modificados:** `go.mod`, `go.sum`, `internal/adapters/bff_catalogos.go`, `internal/adapters/bff_catalogos_test.go`, `internal/adapters/aptitud_recursos_test.go`, `internal/adapters/reportes_catalogos_test.go`, `cmd/core/wiring_test.go`, `CHANGELOG.md`.

## 2026-12-04 — `cmd/migrate` fija `search_path=roster` para `op_roster` (bloqueante del PR #119 de operacion)

**Para quién:** quien despliega `core`. Sin esto, al subir `operacion` con `roster.outbox` (`unidad.cambiada`), `crearUnidad` y `modificarUnidad` devuelven 500: el publicador y el relay de platform-go usan `outbox` sin calificar.

**Cambios:**
- `cmd/migrate/main.go`: `searchPathPorRol` agrega `{"op_roster", "roster"}`.
- Orden de mergeo: puede entrar ANTES que el pin de `operacion`. El rol `op_roster` lo crea `roster/0001_init.sql`, que ya está en `operacion` v0.1.24 (pin vigente), así que el `ALTER ROLE ... SET` no falla aunque `roster.outbox` (migración 0005) aún no exista; es un ajuste de rol, no toca tablas. No hizo falta un `ALTER` condicional.
- Despliegue: `cmd/migrate` antes que el `cmd/core` nuevo; el ajuste solo afecta sesiones nuevas.
- Prueba: `TestMigrateDosVecesYLlegaLoNuevo` ahora recorre todo `searchPathPorRol` (rolconfig exacto por rol) y comprueba `SHOW search_path` conectado como `op_roster`.

**Archivos modificados:** `cmd/migrate/main.go`, `cmd/migrate/migrate_integration_test.go`, `CHANGELOG.md`.

## 2026-12-04 — Pin: `platform-go` v0.1.13, migraciones por módulo en una transacción con candado (DT-37)

**Para quién:** quien despliega `core`. `cmd/migrate` ya no deja un módulo a medias si falla, y dos despliegues que migran a la vez se serializan.

**Cambios:**
- `go.mod`: `pf-pkg-platform-go` `v0.1.10` a `v0.1.13`. Ningún otro módulo AI27 cambia; sin `replace`. `go build` no pidió cambios de código.
- `migrate.Aplicar` aplica cada módulo en una transacción con `pg_advisory_xact_lock` y `lock_timeout` de 10 s. Un `Ejecutor` sin `Begin`, o un resolver que devuelva ejecutores distintos por rol, falla antes de tocar la base.
- `cmd/migrate` no requirió cambios: su resolver devuelve la misma `*pgx.Conn` administrativa para todos los roles, que es lo que exige la nueva versión.
- Fuera de alcance: el `ALTER ROLE ... SET search_path` de `cmd/migrate` se ejecuta después de `Aplicar`, fuera del candado (documentado en platform-go).
- Verificado con `cmd/migrate` real contra una base vacía: dos corridas seguidas y cuatro en paralelo terminan con código 0.

**Archivos modificados:** `go.mod`, `go.sum`, `CHANGELOG.md`.

## 2026-12-04 — Pines del corte D: `bff` v0.1.30, `catalogos` v0.1.9 y umbral de frescura (DEC-159 #16.12, #16.13)

**Para quién:** quien despliega `core`. El bff puede leer y fijar el umbral de frescura de la posición GPS (300 s por defecto), que vive en `catalogos`.

**Cambios:**
- `go.mod`: `bff` `v0.1.29` a `v0.1.30`, `catalogos` `v0.1.8` a `v0.1.9` y contratos `tracer.51` a `tracer.52` (los exigen ambos). Ningún otro módulo AI27 cambia; sin `replace`. `go build` no pidió renombrar constantes de enum.
- `internal/adapters/bff_catalogos.go`: `ObtenerUmbralFrescura` y `FijarUmbralFrescura` del puerto del bff, en proceso, con `bff.PresupuestoCatalogos` y la misma traducción de errores que los métodos vecinos (un `Validacion` de catalogos llega al bff como 400).
- `bff.Deps.Reloj` queda nil (usa `time.Now`); no hay otro cableado nuevo.
- Pruebas: los dos métodos entran a `TestBFFCatalogosFlota` (método, presupuesto y categoría del error); `catalogosFake` y `catalogosDimFake` implementan `ObtenerUmbralFrescura`.

**Archivos modificados:** `go.mod`, `go.sum`, `internal/adapters/bff_catalogos.go`, `internal/adapters/bff_catalogos_test.go`, `internal/adapters/aptitud_recursos_test.go`, `internal/adapters/reportes_catalogos_test.go`, `CHANGELOG.md`.

## 2026-12-03 — Corrección de revisión: `PROCESAMIENTO_BASE_URL` no filtra credenciales y se valida al arrancar (DEC-159)

**Para quién:** quien despliega `core`. Una `PROCESAMIENTO_BASE_URL` mal formada ya no deja la URL (ni `user:pass@`) en el log de arranque.

**Cambios:**
- `cmd/core/main.go`: `procesamientoDesdeEnv` devuelve un error fijo ("PROCESAMIENTO_BASE_URL inválida…") sin envolver el de `url.Parse`, que repite la URL cruda. Exige esquema `http`/`https` y host no vacío, así que `tracking:8080` falla al arrancar y no en la primera petición.
- `cmd/core/wiring_test.go`: pruebas de URL con credenciales (sin `user`, `pass` ni la URL en el error), sin esquema y válida.
- `.github/workflows/ci.yml`: el comentario de `arch-test` ya no dice que comparte versión con `platform-go` (`arch-test` v0.1.12, `platform-go` v0.1.10).

**Archivos modificados:** `cmd/core/main.go`, `cmd/core/wiring_test.go`, `.github/workflows/ci.yml`, `CHANGELOG.md`.

## 2026-12-03 — Pin: `bff` v0.1.29 y cableado de tracking (`PROCESAMIENTO_BASE_URL`, DEC-159 corte C)

**Para quién:** quien despliega `core`. `core` sirve las posiciones de la escolta del viaje si se le indica dónde está `tracking`; sin eso, V1 arranca igual.

**Cambios:**
- `go.mod`: `bff` `v0.1.28` a `v0.1.29` y contratos `tracer.49` a `tracer.51` (los exige `bff`). Ningún otro módulo AI27 cambia; sin `replace`. `go build` no pidió renombrar constantes.
- `cmd/core/main.go`: nueva variable opcional `PROCESAMIENTO_BASE_URL`. Definida, se cablea `bff.Deps.Procesamiento` con el adaptador HTTP de `bff` y `bff.PresupuestoProcesamiento`. Sin definir, `Deps.Procesamiento` queda nil (la ruta responde 503 `degradado`) y se registra un aviso al arrancar.
- `.github/workflows/ci.yml`: `arch-test` sube a `v0.1.12` (conoce el cliente de procesamiento heredado vía `bff`).
- `README.md`: documenta la variable. `cmd/core/wiring_test.go`: pruebas con y sin la variable.

**Archivos modificados:** `go.mod`, `go.sum`, `cmd/core/main.go`, `cmd/core/wiring_test.go`, `.github/workflows/ci.yml`, `README.md`, `CHANGELOG.md`.

## 2026-12-02 — Pin: `bff` v0.1.28 (guarda de rol de `listarGps`, DEC-158)

**Para quién:** quien despliega `core`. `core` adopta la guarda de rol de `listarGps` del `bff` (DEC-158 #1). Sin cambio de código propio.

**Cambios:**
- `go.mod`: `bff` `v0.1.27` a `v0.1.28` (tag sobre `fc8f95c`). Ningún otro módulo AI27 cambia (contratos `tracer.49`, `operacion` v0.1.24, `mensajeria` v0.1.12, `identidad` v0.1.10, `reportes` v0.1.7, `catalogos` v0.1.8); sin `replace`. `go build` no pidió renombrar constantes ni ajustar adaptadores.

**Archivos modificados:** `go.mod`, `go.sum`, `CHANGELOG.md`.

## 2026-12-01 — Pines de DEC-157: `operacion` v0.1.24, `bff` v0.1.27 y contratos tracer.49

**Para quién:** quien despliega `core`. `core` adopta la migración `viajes/0009_transicion_actor.sql` de `operacion` (columna `actor_id` en la historia de transiciones, DEC-156) y la cancelación que libera la reserva con el rol `op_asignacion`.

**Cambios:**
- `go.mod`: `operacion` `v0.1.23` a `v0.1.24`, `bff` `v0.1.26` a `v0.1.27` y contratos `tracer.48` a `tracer.49`. Ningún otro módulo AI27 cambia; sin `replace`. `go build` no pidió renombrar constantes ni ajustar adaptadores.
- Verificado sin cambios de código: `cmd/migrate` aplica `0009` (existe `viajes.transicion_viaje.actor_id`), el bootstrap corre limpio dos veces sobre una base vacía y `op_asignacion` conserva `INSERT` en `viajes.transicion_viaje` y `viajes.outbox`, `UPDATE` en `viajes.viaje` y `DELETE` en `asignacion.reserva_recurso`.
- El humo no ejerce la cancelación ni la liberación de la reserva (no asigna ningún viaje a mano); no se agregó aserción.

**Archivos modificados:** `go.mod`, `go.sum`, `CHANGELOG.md`.

## 2026-11-30 — Pines de la ola DEC-152: `bff` v0.1.26, `operacion` v0.1.23, `mensajeria` v0.1.12 y contratos tracer.48

**Para quién:** quien despliega `core`. Con estos pines el Administrador activa emergencias y atiende el chat del viaje, el Coordinador lee vehículos y custodios, y el histórico es de solo lectura para el `jefe_operativo` (DEC-152).

**Cambios:**
- `go.mod`: `bff` `v0.1.25` a `v0.1.26`, `operacion` `v0.1.22` a `v0.1.23`, `mensajeria` `v0.1.11` a `v0.1.12` y contratos `tracer.47` a `tracer.48`. Ningún otro módulo AI27 cambia; sin `replace`. `go build` no pidió renombrar constantes ni ajustar adaptadores.
- `cmd/core/humo_integration_test.go`: el humo comprueba que el `administrador` lee el chat del viaje por id y la bandeja de trabajo (200) por el cableado real. Con `mensajeria` v0.1.11 la lectura da 403.

**Archivos modificados:** `go.mod`, `go.sum`, `cmd/core/humo_integration_test.go`, `CHANGELOG.md`.

## 2026-11-25 — Pines: `mensajeria` v0.1.11 y contratos tracer.47

**Para quién:** quien despliega `core`. Sin cambio de comportamiento propio: `core` adopta las guardas de destino de la transferencia de `mensajeria` (DEC-148 #74 a #77).

**Cambios:**
- `go.mod`: `mensajeria` `v0.1.10` a `v0.1.11` y contratos `tracer.46` a `tracer.47` (ola solo de documentación). Ningún otro módulo AI27 cambia; sin `replace`. `go build` no pidió renombrar constantes ni ajustar adaptadores.

## 2026-11-24 17:00 — Seguimiento de la revisión del PR #90 (`core` ola 3)

**Para quién:** quien corre las pruebas de `core` y quien mantiene su CI.

**Cambios:**
- `internal/pgtest`: guarda de cluster dedicado a pruebas. `Nueva` resetea la configuración de todos los roles `op_*`/`svc_*` del cluster; ahora falla (no salta) si `CORE_TEST_PG_DESECHABLE` no es `1` o si el cluster tiene bases fuera de `postgres`, `template0`, `template1` y `core_it_*`. Con `pgtest_test.go` (la base ajena la ve la guarda; sin la variable falla).
- `README.md`: cómo correr las pruebas de integración con un Postgres efímero.
- `.github/workflows/ci.yml`: el job `build-test` tiene un servicio Postgres 17 (`trust`, superusuario `postgres` sin contraseña) con `CORE_TEST_PG_ADMIN_URL` y `CORE_TEST_PG_DESECHABLE=1`, y un NATS JetStream (`docker run`). Una verificación explícita falla el job si Postgres o NATS no responden. Ahora corren en CI `cmd/migrate`, el humo de `cmd/core` (con `-tags devauth`, con `-p 1`) y `bus_test.go` (`-tags nats`); el paso falla si hay pruebas `SKIP` o si el humo o `migrate` no pasan. Antes se saltaban en silencio.
- Pruebas de los adaptadores de solicitudes: los fakes de `bff_operacion_test.go` y `bff_mensajeria_test.go` registran id, cuerpo y parámetros, y cada prueba comprueba que llegan intactos a operacion y mensajeria (16 adaptadores nuevos, valores distintos por campo). Antes sobrevivían cinco mutaciones (cuerpo de `RechazarSolicitud`, id de `ObtenerSolicitud`, parámetros de `ListarSolicitudes`, cuerpo y parámetros de `EnviarMensajeSolicitud` y `ListarMensajesSolicitud`); ahora mueren las 27 mutaciones de id, cuerpo y parámetros que se probaron. `go.mod`: `oapi-codegen/runtime` pasa a dependencia directa (`go mod tidy`), porque la prueba usa `openapi_types.Date`.
- `internal/devauth`: el tenant de los claims es un UUID estable por alias (`tenant-dev-alfa` = `00000000-0000-4000-8000-0000000000a1`, `tenant-dev-beta` = `...0b1`) y el sujeto es un UUID derivado y estable por token (DEC-112, DEC-049: operacion respondía 403 con tenant no UUID y mensajeria 401 con sujeto no UUID). El token de desarrollo sigue siendo `<rol>@tenant-dev-alfa`. El humo ya no sustituye tenant ni sujeto: corre con el `devauth` real. Ninguna otra prueba dependía de los valores viejos (`identidad_tokens` usa sus propios claims).
- Textos: el comentario de `envDBOpSolicitudes`, el `README.md` y la entrada de la ola decían que sin el pool operacion no monta rutas de solicitudes; en realidad `core` no arranca sin `DB_OP_SOLICITUDES_URL`. `cmd/migrate/migrate_integration_test.go` prometía mensajeria `0011-0013` y solo comprobaba una tabla: ahora comprueba también `mensajeria.rol_sujeto.idp_subject`, `solicitudes.reprogramacion_solicitud` y el `INSERT` de `op_solicitudes` en `auditoria.registro_auditoria`.
- DT-26 (aclaración a "DT-26 sin tocar" del PR #90): `core` corre además en proceso los durables `mensajeria-conversacion-solicitud` y `mensajeria-roles`, y cuatro métodos más del adaptador de mensajeria. Pendiente en el workspace: DT-26 ya lo registra (no se edita desde este repo).
- Humo: con la solicitud en `PAGADO`, `cotizacion` ve la cotización y el pago y `jefe_operativo` recibe `cotizacion: null` y `pago: null` (la clave va, no se omite) sin el monto ni la referencia. Fija el comportamiento actual del contrato (DEC-148 #67 y #73), que no se cambia aquí.

## 2026-11-24 15:57 — `core` cablea las solicitudes (ola 3, tracer.46; DEC-148, ADR 38 y 39)

**Para quién:** quien despliega `core` y el portal del cliente y el panel, que ya pueden crear, cotizar, pagar y aprobar solicitudes de punta a punta. **Antes de desplegar:** exportar `DB_OP_SOLICITUDES_URL` (credencial del rol `op_solicitudes`) y correr `cmd/migrate`, que trae `solicitudes/0001-0007`, `viajes/0008`, `auditoria/0003` y `mensajeria/0013`. La variable es obligatoria: sin ella `core` termina de inmediato con `faltan variables de entorno requeridas: DB_OP_SOLICITUDES_URL`.

**Cambios:**
- `go.mod`: contratos `tracer.43` a `tracer.46`; `operacion` `v0.1.21` a `v0.1.22`, `identidad` `v0.1.9` a `v0.1.10`, `mensajeria` `v0.1.9` a `v0.1.10`, `bff` `v0.1.24` a `v0.1.25`, `reportes` `v0.1.6` a `v0.1.7`. Sin `replace`; `catalogos` queda en `v0.1.8`.
- `cmd/core/main.go`: pool y rol `op_solicitudes` (`DB_OP_SOLICITUDES_URL`, `rolesDeBD`, struct de pools), pasado como `operacion.Pools.Solicitudes`.
- `cmd/migrate/main.go`: `search_path` del rol `op_solicitudes` a `solicitudes`. El relay y el publicador de la plataforma usan `outbox` sin calificar y el outbox del módulo es `solicitudes.outbox`; `Aprobar` apunta a `viajes` solo dentro de su transacción.
- `internal/adapters/bff_operacion.go`: los 12 métodos de solicitudes de `bff.OperacionPort`, reenvío puro a `operacion.ConsultasAPI`.
- `internal/adapters/bff_mensajeria.go`: `ObtenerConversacionSolicitud`, `ListarMensajesSolicitud`, `EnviarMensajeSolicitud` (resuelven la conversación por solicitud y siguen por su id) y `ListarTrabajoBandejaSolicitudes`.
- `internal/devauth`: el stub exige nueve roles (contratos `tracer.46` trae `cotizacion`); con ocho fallaba al construirse.
- `internal/pgtest` (solo pruebas): base efímera por prueba; limpia el `search_path` de los roles del cluster, que sobrevive a las bases.
- Pruebas: adaptadores (12 + 4 métodos), registro del bus (`solicitud.*`, `rol.*`, `sujeto.*`), durables de mensajeria en el cableado, `cmd/migrate` dos veces sobre base vacía con grants y `search_path`, y el humo de `cmd/core` (cliente crea, `cotizacion` cotiza y confirma pago, `jefe_operativo` aprueba; el viaje existe con el id de la solicitud en `APROBADO`, cada evento en su outbox y la conversación de la solicitud en mensajeria).
- `README.md`: variable nueva y cómo correr las pruebas contra Postgres (`CORE_TEST_PG_ADMIN_URL`).

**Archivos modificados:**
- `go.mod`, `go.sum`, `README.md`, `CHANGELOG.md`
- `cmd/core/main.go`, `cmd/core/wiring_test.go`, `cmd/core/humo_integration_test.go`
- `cmd/migrate/main.go`, `cmd/migrate/migrate_integration_test.go`
- `internal/adapters/bff_operacion.go`, `internal/adapters/bff_operacion_test.go`, `internal/adapters/bff_mensajeria.go`, `internal/adapters/bff_mensajeria_test.go`
- `internal/busregistry/busregistry_test.go`, `internal/devauth/devauth.go`, `internal/devauth/devauth_test.go`, `internal/pgtest/pgtest.go`

## 2026-11-19 — `obtenerMiAlcance` en `core`: pins y adaptador en proceso (tracer.43, DEC-149 #24)

**Para quién:** quien despliega `core` y el panel, que ya puede leer su alcance con `GET /api/v1/sesion/alcance`.

**Cambios:**
- `BFFIdentidadEnProceso.ObtenerMiAlcance`: delega en la fachada de gobierno de identidad, sin id. Sin él `core` no compila con el `bff` nuevo, porque el puerto ganó el método.
- `go.mod`: contratos a `v0.1.0-tracer.43`, `pf-svc-identidad` a `v0.1.9` y `pf-svc-bff` a `v0.1.24`.
- Prueba del adaptador: sin la fachada construida responde `Degradado` sin panic, y con el contexto cancelado envuelve el error con su operación.

**Verificado:** `go build`, `vet`, `gofmt`, `go test ./...` y `arch-test@v0.1.10`. De punta a punta con los pins finales, `core` real (build `devauth`), Postgres 17 migrado con `cmd/migrate` y NATS, y un Monitorista, un Supervisor, un Jefe Operativo y un Administrador sembrados:
- Monitorista sin clientes: `200` con `[]`. Con "mis clientes" fijados por `fijarClientesSujeto`: sus dos clientes.
- Supervisor con ese Monitorista de subordinado: la unión de los clientes de sus subordinados.
- `jefe_operativo` y `administrador`: `403`. Sin token: `401`. `obtenerAlcanceSujeto` no cambia.
- Un cliente desactivado se rechaza con `400` al editar la lista (DEC-149 #21).

## 2026-11-19 — Pins: identidad `v0.1.8` y bff `v0.1.23`

**Para quién:** quien despliega `core`. `cmd/migrate` ya se puede correr más de una vez sobre la misma base (DT-25), y el panel recibe 403 en la ficha técnica para `ejecutivo` y `reaccion` (DEC-149 #23).

**Cambios:**
- `pf-svc-identidad` `v0.1.7` a `v0.1.8`: `0003_sesion_idp_session_id.sql` usa `ADD COLUMN IF NOT EXISTS`.
- `pf-svc-bff` `v0.1.22` a `v0.1.23`: `obtenerAsignacion` responde 403 a `ejecutivo` y `reaccion`.

**Verificado:** `cmd/migrate` dos veces sobre Postgres 17 vacío: con `v0.1.8` ambas pasadas salen con 0; con `v0.1.7` la segunda falla en `identidad/0003` (`column "idp_session_id" ... already exists`). `go build`, `vet`, `gofmt`, `go test ./...` y `arch-test@v0.1.10` en verde.

## 2026-11-18 16:20 — Alcance del monitoreo por cliente (DEC-149, tracer.42)

**Para quién:** el Monitorista, el Supervisor y el Coordinador, que en el binario compuesto ya ven solo los viajes, el dashboard y las emergencias de los clientes de su lista "mis clientes"; y el Jefe Operativo y el administrador, que la asignan desde `/roster`. Para quien opera el binario: tres workers nuevos (`operacion-alcance`, `reportes-alcance`, `mensajeria-alcance`) que dejan la réplica not-ready hasta cargar el snapshot de alcances de identidad.

**Resumen:** sube los pines a la ola `tracer.42` y cablea lo que piden identidad #37/#40, operacion #97, reportes #31, mensajeria #64 y bff #90. El evento `alcance.cambiado` sale por el relay de outbox de identidad (ya cableado) y cada módulo lo proyecta con su durable.

**Cambios:**
- `go.mod`/`go.sum`: contratos `v0.1.0-tracer.42`, platform-go `v0.1.10`, identidad `v0.1.7`, operacion `v0.1.21`, reportes `v0.1.6`, mensajeria `v0.1.9`, bff `v0.1.22`. catalogos sigue en `v0.1.8`. `go build` no pidió renombrar constantes de enum.
- `cmd/core/main.go`: `Alcances: idn.Consultas().Alcances()` en operacion, reportes y mensajeria. Sin adaptador: los puertos están tipados con el contrato y el presupuesto de 2 s lo aplica la reconstrucción de cada consumidor (I3).
- `internal/adapters/aptitud_recursos.go`: `ObtenerCliente` del puerto `AtomosCatalogo`, con `PresupuestoAptitud`.
- `internal/adapters/bff_identidad.go`: `FijarClientesSujeto` sobre la fachada de gobierno.
- `.github/workflows/ci.yml`: `arch-test@v0.1.10` (`listarAlcances` en `restricted_edges`).
- Pruebas: `TestAlcanceWorkersConReconstruccion` (falla si un módulo no recibe `Alcances`), `TestBFFIdentidadFijarClientesSujeto`, `ObtenerCliente` en `TestAtomosParidadConHTTP`, `TestBFFOperacionModificarUnidadClienteId` (`cliente_id` ausente, `null` e id llegan tal cual), `PUT .../alcance/clientes` en `TestAdministracionConIDPAdmin`, `GET /api/v1/alcances` como 404 público y `alcance.cambiado` en el registro de tipos.
- `cmd/migrate` no cambia: aplica `identidad/0011`, `viajes/0006`, `roster/0004`, `reportes/0004` y `mensajeria/0010` desde los pines.
- Rutas: core no monta las de identidad (DEC-137). `PUT /api/v1/sujetos/{id}/alcance/clientes` lo sirve el bff; `GET /api/v1/alcances` no es público.

**Verificado:** `gofmt`, `go vet`, `go test` (con y sin `devauth`, y `-tags nats`), `arch-test@v0.1.10`. Contra Postgres 17 y NATS reales: `cmd/migrate` en una base vacía aplica las cinco migraciones nuevas, con los grants a su rol dueño. `core -tags devauth` arranca con los tres workers en `ok`. Un `PUT` del administrador por el bff llena `viajes`, `reportes` y `mensajeria.alcance_sujeto` por el bus. Tras vaciar las proyecciones y reiniciar, el snapshot las reconstruye. Sin permiso de lectura en `identidad.alcance_efectivo`, `/ready` responde 503.

**Hueco conocido (anterior a este cambio):** volver a correr `cmd/migrate` sobre una base ya migrada falla en `identidad/0003_sesion_idp_session_id.sql`, que no usa `IF NOT EXISTS`. Pasa igual con el `cmd/migrate` de `pf-core-d`. Las cinco migraciones nuevas sí se pueden reaplicar.

**Archivos modificados:**
- `cmd/core/main.go`, `cmd/core/wiring_test.go`
- `internal/adapters/aptitud_recursos.go`, `internal/adapters/aptitud_recursos_test.go`, `internal/adapters/bff_identidad.go`, `internal/adapters/bff_identidad_test.go`, `internal/adapters/bff_operacion_test.go`
- `internal/busregistry/busregistry_test.go`
- `.github/workflows/ci.yml`, `go.mod`, `go.sum`, `README.md`
- `CHANGELOG.md`

## 2026-11-10 14:40 — Administración de usuarios, organizaciones y alcance (tracer.40, E8-T19)

**Para quién:** el administrador que da de alta usuarios y organizaciones desde `/administracion` del panel, y el Jefe Operativo que asigna unidades a Monitoristas. Antes, en core las rutas de administración del bff no existían, la lectura de clientes por lote ignoraba `ids` y `identidad` no recibía `IDPAdmin`, así que el alta, la edición y el cambio de rol habrían respondido 503. Ahora las quince rutas de administración del bff responden contra identidad, catalogos y Keycloak reales.

**Resumen:** los adaptadores en proceso delegan las operaciones nuevas y `construirModulos` pasa a identidad la administración del adaptador de Keycloak. Sin variables de entorno nuevas: la cuenta `IDENTIDAD_KEYCLOAK_ADMIN_*` ya era obligatoria.

**Cambios:**
- `internal/adapters/bff_identidad.go`: los 14 métodos de gobierno, alcance y tenants del `IdentidadPort` delegan en `identidad.Consultas().Gobierno()`, con el presupuesto del bff. Los errores pasan tal cual (el bff lee su `codigo`); un vencimiento sigue siendo Degradado.
- `internal/adapters/bff_catalogos.go`: `CrearCliente` y `ActualizarCliente` delegan en `catalogos.Comandos()`. `ListarClientes` con `ids` usa `ListarClientesPorLote`; antes ignoraba `ids` y devolvía la primera página. `ids` con `cursor` es 400, como en vehículos y custodios.
- `cmd/core/main.go`: `IDPAdmin: identidad.IDPAdminDe(proveedor)`. Las rutas HTTP nativas de gobierno de identidad siguen sin montarse (DEC-137).
- `cmd/core/wiring_test.go`: `TestAdministracionConIDPAdmin` (falla sin `IDPAdmin`: identidad no monta el gobierno; y ninguna de las 15 rutas del bff responde 404/501). `bff_catalogos_test.go` cubre el despacho de clientes; los fakes de catalogos suman `ListarClientesPorLote`.
- `go.mod`/`go.sum`: contrato a `v0.1.0-tracer.40`; identidad `v0.1.6` (#34), catalogos `v0.1.8` (#38) y bff `v0.1.21` (#85), ya promovidos a `-m`. Sin renombres de constantes de enum.
- `cmd/migrate` no cambia: toma las migraciones `0008`–`0010` de identidad y `0012` de catalogos del pin; ninguna crea rol ni necesita `search_path` nuevo.

## 2026-11-09 17:20 — catalogos publica `catalogo.actualizado` (DT-22)

**Para quién:** `operacion` dentro de core, y quien opera el binario. catalogos dejaba `catalogo.actualizado` en `catalogos.outbox` sin publicarlo, así que la caché de aptitud de operacion no se invalidaba al dar de baja un vehículo o custodio: tardaba hasta 30 s (su TTL). Ahora el aviso sale al bus en menos de un segundo. Para quien mantiene el servicio: un worker nuevo, `outbox-relay:catalogos`, que entra en readiness como `worker:outbox-relay:catalogos`.

**Resumen:** `construirModulos` pasa el Publisher durable del bus a `catalogos.Deps.BusPublisher`; catalogos arma su relay y `run()` lo recolecta como los demás workers.

**Cambios:**
- `cmd/core/main.go`: `BusPublisher: busPublisher` en `catalogos.New`.
- `cmd/core/wiring_test.go`: `TestCatalogosAportaRelay` (falla sin el cambio).
- `go.mod`/`go.sum`: pin de `pf-svc-catalogos` a la rama del PR #35. **Antes de mergear** se sube al tag `v0.1.7` de catalogos.

**Verificado:** `gofmt`, `go vet ./...`, `go build ./...`, `go test ./...` y `arch-test@v0.1.9` limpios. Demo (`scripts/demo`) con este core y panel/portal en `-m`: alta de vehículo desde `/catalogos` → 201, la fila de `catalogos.outbox` queda publicada en 0.34 s y el consumidor `operacion-catalogos` de NATS la entrega y acusa; recorrido 46/46. Gate G2: PASS.

**Archivos modificados:**
- `cmd/core/main.go`, `cmd/core/wiring_test.go`, `go.mod`, `go.sum`
- `CHANGELOG.md`

## 2026-11-09 14:30 — Roster del Jefe Operativo, vehículos y custodios, flota sin cliente (tracer.39)

**Para quién:** el binario del demo. Con esta rama, `core` cablea en proceso lo que el `bff` de la ola `tracer.39` proyecta: el Jefe Operativo y el Administrador arman el roster en `/roster` (E8-T21, DEC-142), el Administrador da de alta y edita vehículos y custodios en `/catalogos`, la ficha técnica lee la escolta de su viaje con `GET /viajes/{id}/asignacion` y la flota ya no pertenece a un cliente (DEC-143).

**Cambios:**
- `go.mod`/`go.sum`: `pf-svc-bff` v0.1.19 → v0.1.20 (PR #82: las 12 operaciones de `tracer.39`).
- `go.mod`/`go.sum`: `api-client-go` `tracer.38` → `tracer.39`, `pf-svc-operacion` v0.1.19 → v0.1.20 y `pf-svc-catalogos` v0.1.5 → v0.1.6. `go build` no pidió renombrar constantes de enum.
- `internal/adapters/bff_operacion.go`: `CrearUnidad`, `ObtenerUnidad` y `ModificarUnidad` en proceso, con `bff.PresupuestoOperacion`. Los `409` de operacion llegan con su `codigo` (`vehiculo_en_otra_unidad`, `custodio_en_otra_unidad`, `unidad_con_reserva_vigente`).
- `internal/adapters/bff_catalogos.go`: `ListarVehiculos`, `CrearVehiculo`, `ActualizarVehiculo`, `ListarCustodios`, `CrearCustodio` y `ActualizarCustodio`, con `bff.PresupuestoCatalogos`. Las escrituras van por `catalogos.Comandos()`, así que `NewBFFCatalogos` recibe también esa superficie. Los listados replican el despacho del handler HTTP de catalogos: con `ids`, lectura por lote; `ids` y `cursor` juntos, 400.
- `internal/adapters/aptitud_recursos.go`: el mismo adaptador de aptitud cubre el puerto `operacion.AtomosCatalogo` (`ObtenerVehiculo`, `ObtenerCustodio`), igual que su par HTTP en operacion. `cmd/core/main.go` lo inyecta en `operacion.Deps.Aptitud` y en `operacion.Deps.Atomos`. Sin `Atomos`, crear o cambiar unidades respondía 503.
- `cmd/migrate/main.go`: `svc_catalogos` recibe `search_path=catalogos`. El alta de un vehículo o un custodio escribe `catalogo.actualizado` en `outbox` sin calificar el esquema y respondía 500 (`relation "outbox" does not exist`). Antes de esta ola nadie escribía catalogos en `core`.
- Pruebas: paridad de presupuesto y error de los métodos nuevos, despacho por lote y rechazo de `ids` con `cursor`, y rutas públicas de roster y flota.

**Verificación:** `gofmt` limpio, `go vet ./...`, `go build ./...`, `go test -count=1 ./...` y `arch-test@v0.1.9` en verde, con los pins reales y sin `replace`. Con `scripts/demo` (`CORE_DIR` = esta rama, panel de PR #29): recorrido en navegador 46/46, sin fallas; la ficha técnica muestra la escolta del viaje y no cierra la sesión del monitorista. Por API del bff, 14/14: el administrador da de alta vehículos (sin cliente) y custodios; el Jefe Operativo arma una unidad; reusar vehículo o custodio da `409` con su `codigo`; editar o desactivar la P-101 reservada da `409 unidad_con_reserva_vigente`; el Jefe Operativo no puede dar de alta un vehículo (`403`); el monitorista lee la escolta con nombres. Gate G2: 17/17 (el gate ahora siembra su unidad en el roster, DEC-142 #7).

## 2026-11-09 10:30 — identidad v0.1.5: ninguna cuenta cruza entre cliente y roles internos (DEC-141)

**Para quién:** el binario del demo y Seguridad. `identidad` v0.1.5 rechaza con `409 rol_cruza_audiencia` el cambio de rol entre `cliente` y un rol interno, y el alta de un rol en un tenant del otro tipo. Antes, un cliente pasado a rol interno conservaba el tenant de su empresa y veía todo (DEC-129). En core la superficie de gobierno de identidad no es pública (DEC-137) y el `bff` todavía no la proyecta (llega con `tracer.39`), así que hoy nadie llega a esa ruta desde fuera; el cambio cierra el hueco antes de que la ola lo exponga.

**Cambios:**
- `go.mod`/`go.sum`: `pf-svc-identidad` v0.1.4 → v0.1.5. Sin cambio de código en `core`.

**Verificación:** `gofmt` limpio, `go build ./...`, `go vet ./...`, `go test -count=1 ./...` y `arch-test` en verde. `scripts/demo/demo.sh` con esta rama: `up` y `recorrido` 29/29 con Keycloak real y los dos portales de `-m`. Gate G2: 17/17.

## 2026-11-06 15:05 — bff v0.1.19 y contrato tracer.38: unidad del roster legible (DT-19)

**Para quién:** el binario del demo. El panel interno mostraba el vehículo y los custodios de cada unidad del roster como UUID. Con el bff `v0.1.19`, `GET /api/v1/unidades` trae el económico, las placas y el nombre de los custodios.

**Cambios:**
- `go.mod`/`go.sum`: `pf-svc-bff` v0.1.18 → v0.1.19 y `api-client-go` `tracer.37` → `tracer.38`. Sin cambio de código en `core`.

**Verificación:** `gofmt` limpio, `go build ./...`, `go vet ./...`, `go test -count=1 ./...` y `arch-test` en verde. Recorrido por el `bff` con login real de Keycloak 26.7.4: 92/92. Gate G2: 17/17. Recorrido en navegador con los dos portales de `-m`: 29/29, y "Asignar escolta" muestra "P-101 · ABC-1234 / Ana López, Juan Pérez".

## 2026-11-05 16:48 — Pins del demo: identidad v0.1.4, operacion v0.1.19, bff v0.1.18

**Para quién:** el binario del demo (DEC-088). Tres arreglos llegan a `core`:
- **identidad v0.1.4 (PR #28, DEC-138):** volver a entrar sin cerrar sesión ya no responde 500. El login nuevo reemplaza la sesión viva y el token viejo deja de servir. Un usuario de Keycloak sin sujeto recibe 401 en lugar de 500.
- **operacion v0.1.19 (PR #91, DEC-112/DEC-132):** un cliente solo lista y lee sus propios viajes. Antes veía los de todas las empresas. El viaje de otro cliente responde 404.
- **bff v0.1.18 (PR #76):** el filtro `estado` de la lista de viajes funciona en los dos portales.

**Cambios:**
- `go.mod`/`go.sum`: `pf-svc-identidad` v0.1.3 → v0.1.4, `pf-svc-operacion` v0.1.18 → v0.1.19, `pf-svc-bff` v0.1.17 → v0.1.18. Sin cambio de código en `core`.

**Verificación:** `gofmt` limpio, `go build ./...`, `go vet ./...`, `go test -count=1 ./...` y `arch-test` en verde. Recorrido del demo por el `bff` con login real de Keycloak 26.7.4: 92/92. Incluye un segundo login con la sesión viva, el aislamiento entre clientes (lista y detalle ajeno → 404) y el filtro por estado. Gate G2: 17/17.

## 2026-11-05 13:18 — El login de `core` corre contra Keycloak real

**Para quién:** los portales y quien opera `core`. `POST /api/v1/sesion` del `bff` ya inicia sesión de verdad: usuario, contraseña y TOTP contra Keycloak, y devuelve tokens firmados por Keycloak con `rol`, `audiencia`, `tenant_id` y `sesion_id`. El refresco (`POST /api/v1/sesion/refresh`) y el cierre (`DELETE /api/v1/sesion`, 204) también funcionan, y el cierre corta la sesión en Keycloak. Antes, el login y el logout entraban en panic por el IdP nil (B2). Quien opera `core` debe dar ahora las variables de Keycloak y del verificador (ver README); sin ellas, `core` no arranca y nombra las que faltan (DEC-095).

**Resumen:** sube `identidad` a v0.1.3 (E4-T1, E4-T3 a E4-T6), cablea el adaptador de Keycloak en `identidad.Deps.IDP` igual que el cmd de `identidad` y el `TokenParser` que activa el login. El verificador JWT de producción valida además `aud` e `iss` configurables.

**Cambios:**
- `go.mod`/`go.sum`: `pf-svc-identidad` v0.1.2 → v0.1.3. MVS no movió contratos (`tracer.37`) ni `platform-go` (v0.1.9); `go build` no pidió renombrar constantes de enum.
- `cmd/core/idp.go`: `construirIDP` arma el proveedor con `idpconfig.Cargar` (variables `IDENTIDAD_IDP` / `IDENTIDAD_KEYCLOAK_*`, secretos directos o `_FILE`) y `identidad.NewIDPKeycloak`. Exige `IDENTIDAD_IDP=keycloak` en los dos builds: `identidad.New` falla sin IdP y el doble en memoria vive en `internal/` de `identidad`.
- `cmd/core/auth_prod.go`: `construirAutenticador` exige `JWKS_URL`, `JWT_AUDIENCE` y `JWT_ISSUER` (todas las faltantes en un error). La audiencia ya no sale de `SERVICE_NAME`. `verificadorConEmisor` rechaza un `iss` distinto, porque `auth.Verifier` de `platform-go` v0.1.9 no lo valida. Devuelve también el `TokenParser` sobre el mismo verificador.
- `cmd/core/auth_devauth.go`: sin cambio para el stub; devuelve `TokenParser` nil, así que con `devauth` el login y el refresco responden 501.
- `internal/adapters/identidad_tokens.go`: `TokensIdentidad` implementa `identidad.TokenParser` (`sub` y `sesion_id` del access token, verificados).
- `cmd/core/main.go`: `construirModulos` recibe el proveedor y el `TokenParser` y los pasa a `identidad.Deps`. `IDPAdmin` no se cablea: las rutas de gobierno no son públicas en `core` (DEC-137).
- Pruebas: `idp_test.go` (con y sin Keycloak, faltantes nombradas, sin filtrar secretos), `auth_prod_test.go` (variables obligatorias y `iss`), `identidad_tokens_test.go` (lectura y fallo cerrado); `wiring_test.go` construye `identidad` con el adaptador real y configuración ficticia.
- `README.md`: variables de Keycloak y del verificador.

**Notas:**
- Con `devauth`, `core` ya no arranca sin Keycloak configurado: es consecuencia de `identidad` v0.1.3. Para arrancarlo sin Keycloak, `identidad` tendría que exportar su doble en memoria.
- Hallazgos de `identidad` v0.1.3 observados con Keycloak real, sin cambio aquí: un usuario de Keycloak sin `sujeto` en `identidad` recibe 500 en el login (el login no da de alta sujetos), y un segundo login del mismo usuario con su sesión viva también da 500 (`una_sesion_viva`). Expirar no libera esa sesión; solo la libera el logout.

**Verificación:** `gofmt` limpio, `go vet ./...` (con y sin `-tags devauth`), `go build ./...` y `-tags devauth`, `go test -race ./...` y `go test -tags devauth ./...`, `arch-test` v0.1.9 en verde; el binario de producción no contiene `internal/devauth`. Contra Keycloak 26.7.4 con el realm de `identidad` v0.1.3, solo por el `bff`: login de los 8 roles (201, claims correctos), refresh 200 con `sesion_id` estable, logout 204 sin panic, token previo rechazado en 1 s y la sesión de Keycloak cortada. Recorrido de la demo con tokens del login: 76 pasos, 0 fallas. Gate G2: 17/17.

**Archivos modificados:**
- `go.mod`, `go.sum`, `cmd/core/main.go`, `cmd/core/idp.go`, `cmd/core/idp_test.go`, `cmd/core/auth_prod.go`, `cmd/core/auth_prod_test.go`, `cmd/core/auth_devauth.go`, `cmd/core/wiring_test.go`, `internal/adapters/identidad_tokens.go`, `internal/adapters/identidad_tokens_test.go`, `README.md`, `CHANGELOG.md`

## 2026-11-04 18:16 — Grupo 2 del flujo interno compuesto en proceso y el bff como única puerta pública

**Para quién:** el panel interno, el portal cliente y quien opera `core`. En `core`, el panel ya lee el roster, completa la fecha/hora, lee el histórico de incidencias, lee y guarda la ficha técnica y lista los GPS, todo por el `bff`. Cambia también qué responde el servidor público: solo las rutas del `bff` (más `/health` y `/ready`) existen (DEC-137). Una ruta nativa de un módulo, por ejemplo `POST /api/v1/vehiculos` de `catalogos`, `POST /api/v1/viajes/{id}/descargas` de `operacion` o `DELETE /api/v1/sesiones/{id}` de `identidad`, ahora es 404. La sesión se inicia, refresca y cierra por `/api/v1/sesion` del `bff`. Quien opera `core` puede fijar con `MENSAJERIA_DISPONIBLE_MINUTOS` cuántos minutos sin actividad deja de estar disponible un Ejecutivo (DEC-128; vacío o inválido, 30).

**Resumen:** sube los pins a los tags publicados del grupo 2 y cablea los 6 métodos nuevos de los puertos del `bff` en los adaptadores en proceso. Cierra la caída de `montarRutas` al mux interno y deja de montar las rutas de `identidad` (DEC-137). Pasa a `mensajeria` la ventana de disponibilidad del Ejecutivo (DEC-128).

**Cambios:**
- `go.mod`/`go.sum`: `pf-svc-bff` v0.1.16 → v0.1.17; `pf-svc-operacion` v0.1.16 → v0.1.18; `pf-svc-catalogos` v0.1.3 → v0.1.5; `pf-svc-mensajeria` v0.1.7 → v0.1.8; `pf-svc-reportes` v0.1.4 → v0.1.5; `pf-pkg-platform-go` v0.1.8 → v0.1.9 (por MVS). Contratos siguen en `tracer.37` e `identidad` en v0.1.2. `go build` no pidió renombrar constantes de enum.
- `internal/adapters/bff_operacion.go`: `ListarUnidades`, `CompletarFechaHora`, `ListarIncidencias`, `ObtenerFicha`, `GuardarFicha` sobre `operacion.Consultas()`, con `bff.PresupuestoOperacion` y `traducirErrorOperacion`. `GuardarFicha` recibe el `&Tracto{}` que el handler del bff ya tradujo de `"tracto": null`.
- `internal/adapters/bff_catalogos.go`: `ListarGps` sobre `catalogos.Consultas().ListarGps(cursor)`.
- `cmd/core/main.go`: `montarRutas` solo monta las rutas del `bff`. Las `Routes` de `catalogos`, `operacion`, `reportes` y `mensajeria` ya no se llaman en `core`: solo arman handlers, sin efectos laterales, y sus `Workers` se recolectan aparte. Se quita `idn.Routes(srv.Mux(), ...)`: `identidad` conserva su relay de outbox y su fachada en proceso, que usa el `bff` para la sesión. `mensajeria.Deps.VentanaDisponible` sale de `MENSAJERIA_DISPONIBLE_MINUTOS` con `config.GetEnvInt`, la misma clave y default que el cmd de `mensajeria`.
- `cmd/core/wiring_test.go`: `TestMontarRutasSoloBFF` (los patrones del bff, incluidos los 6 nuevos y las 3 rutas de `/api/v1/sesion`) y `TestRutaNativaSinBFFEs404` (rutas nativas de `operacion`, `catalogos` e `identidad` dan 404).
- `internal/adapters/*_test.go`: los dobles de `ConsultasAPI` suman los métodos nuevos; la tabla de paridad del flujo interno suma 5 casos y `TestBFFCatalogosListarGps` cubre el cursor y la categoría del error.
- `.github/workflows/ci.yml`: `arch-test` pasa a v0.1.9, la versión de `platform-go` en `go.mod`, como pide el comentario del paso.

**Notas:**
- `pf-svc-realtime` llama a `identidad` por HTTP para la revocación. No está en el binario de la demo; queda como deuda para cuando se componga (DEC-137 #4, DT-17).
- Login y refresh por el `bff` llegan a `identidad` en proceso, pero `identidad` v0.1.2 no tiene IdP cableado ni `EmitirSesion`/`RefrescarSesion` implementados, así que hoy no emiten sesión. Era igual por la ruta propia de `identidad`. El logout (`DELETE /api/v1/sesion`) sí revoca: confirma la revocación y luego entra en panic por el IdP nil (B2), como antes.

**Verificación:** `gofmt` limpio, `go vet ./...` (con y sin `-tags devauth`), `go build ./...` y `-tags devauth`, `go test -race ./...` y `go test -tags devauth ./...`, `arch-test` v0.1.9 en verde; el binario de producción no contiene `internal/devauth`. Gate G2 contra el binario de esta rama, revocando por el `bff`: 17/17. Recorrido de la demo sobre el binario real: `/tmp/smoke-recorrido-demo.out`.

**Archivos modificados:**
- `go.mod`, `go.sum`, `cmd/core/main.go`, `cmd/core/wiring_test.go`, `internal/adapters/bff_operacion.go`, `internal/adapters/bff_operacion_test.go`, `internal/adapters/bff_catalogos.go`, `internal/adapters/bff_catalogos_test.go`, `internal/adapters/aptitud_recursos_test.go`, `internal/adapters/reportes_catalogos_test.go`, `.github/workflows/ci.yml`, `CHANGELOG.md`

## 2026-11-04 17:05 — Los 409 de mensajeria llegan con su código

**Para quién:** los frontends. Por `core`, un 409 de `mensajeria` deja de llegar como `"conflicto"` y trae el código del contrato (`emergencia_cerrada`, `conflicto_version_reclamo`, `conversacion_solo_lectura`, `stream_resync_required`, `transicion_invalida`).

**Resumen:** solo sube pins. `core` ya reenviaba el error de `mensajeria` tal cual; el código faltaba en origen y lo agrega `pf-svc-mensajeria` v0.1.7 (PR #57). `pf-svc-bff` v0.1.16 (PR #69) hace lo mismo en su carril HTTP, que `core` no usa, pero se sube para no quedar atrás.

**Cambios:**
- `go.mod`: `pf-svc-mensajeria` `v0.1.6` → `v0.1.7`; `pf-svc-bff` `v0.1.15` → `v0.1.16`.

**Archivos modificados:**
- `go.mod`, `go.sum`, `CHANGELOG.md`

## 2026-11-04 15:40 — Cablear en proceso las emergencias de E8-T18

**Para quién:** quien despliega `core`. Con este cambio, las rutas de emergencias del monitoreo y de la bandeja de Reacción del `bff` llegan a `mensajeria`, `operacion` y `catalogos` en proceso. Sin él, `core` no compilaría contra `bff v0.1.15`.

**Resumen:** los adaptadores en proceso implementan los métodos nuevos de los puertos del `bff` (E8-T18, DEC-135, DEC-121). Se suben los cuatro pins de la ola.

**Cambios:**
- `internal/adapters/bff_mensajeria.go`: `ActivarEmergencia` pasa la marca de reentrega que ya daba `mensajeria`, para que el `bff` responda 200 y no 201.
- `internal/adapters/bff_emergencias_por_id.go`: las 8 operaciones por id de la bandeja de Reacción en `BFFMensajeriaEnProceso`; `BFFOperacionEnProceso.ObtenerAsignacion`; `BFFCatalogosEnProceso.ObtenerCliente`, `ObtenerVehiculo` y `ObtenerCustodio` (versión vigente). Mismo presupuesto y traducción de error que el resto de cada adaptador (I3).
- `internal/adapters/bff_operacion_test.go`: el doble implementa `ObtenerAsignacion` y la prueba de paridad del flujo interno la incluye.
- `go.mod`: `api-client-go` `v0.1.0-tracer.36` → `v0.1.0-tracer.37`; `pf-svc-bff` `v0.1.14` → `v0.1.15`; `pf-svc-mensajeria` `v0.1.4` → `v0.1.6`; `pf-svc-operacion` `v0.1.15` → `v0.1.16`.

**Archivos modificados:**
- `internal/adapters/bff_mensajeria.go`, `internal/adapters/bff_emergencias_por_id.go`, `internal/adapters/bff_operacion_test.go`
- `go.mod`, `go.sum`, `CHANGELOG.md`

## 2026-11-04 — Cablear en el core compuesto los adjuntos y el dashboard del bff (E8-T17)

**Para quién:** el panel interno (E8-T17). El core compuesto es quien sirve el `bff` en producción; hasta ahora no compilaba contra el `bff` v0.1.14 (que amplió su `OperacionPort` con adjuntos y añadió un `ReportesPort`). Esto cierra el cableado de extremo a extremo: el dashboard y la evidencia responden en el core, no solo en el contrato.

**Resumen:** sube los pines y cablea las dos aristas nuevas en proceso.

- `BFFOperacionEnProceso` gana `ListarAdjuntos`, `CrearIntencionSubidaAdjunto` y `DescargarAdjunto`, reenviando a `operacion.Consultas()` con el presupuesto de operacion y la misma traducción de error (I3).
- Nuevo `BFFReportesEnProceso` (`internal/adapters/bff_reportes.go`): el adaptador en proceso de la arista bff → reportes, que antes no existía. `main.go` lo inyecta con `Reportes: adapters.NewBFFReportes(rep.Consultas())` en `bff.New`; `rep` ya se construía antes del `bff`. Conserva `proyeccion_al` y `stale` (DEC-033).

**Pines:** `pf-pkg-contracts` `tracer.33` → `tracer.36`; `pf-svc-bff` `v0.1.13` → `v0.1.14`; `pf-svc-operacion` `v0.1.14` → `v0.1.15`; `pf-svc-reportes` `v0.1.2` → `v0.1.4`. Sin renombres de enum; `go build` limpio.

**Cambios:**
- `internal/adapters/bff_operacion.go`: tres métodos de adjuntos.
- `internal/adapters/bff_reportes.go` (nuevo): adaptador en proceso bff → reportes.
- `cmd/core/main.go`: `Reportes:` en el `bff.New`.
- `internal/adapters/bff_operacion_test.go`: `operacionFake` gana los tres métodos de adjuntos.
- `internal/adapters/bff_reportes_test.go` (nuevo): paridad I3 del adaptador de reportes (presupuesto, timeout → Degradado, cancelación, propagación de taxonomía, conservación de frescura).
- `go.mod`/`go.sum`: los cuatro pines.

**Verificación:** `gofmt` limpio, `go build/vet ./...`, `go build ./cmd/core`, `go build -tags devauth ./...`, `go test ./...` y `arch-test` (v0.1.8) OK. La arista bff → reportes ya estaba declarada en las reglas; arch-test en verde.

**Siguiente (fuera de este PR):** el frontend sube su pin y construye el dashboard y la evidencia; el almacén real de objetos (DT-14) y el escaneo (DT-13) siguen pendientes.

**Archivos modificados:**
- `go.mod`, `go.sum`, `cmd/core/main.go`
- `internal/adapters/bff_operacion.go`, `internal/adapters/bff_reportes.go`
- `internal/adapters/bff_operacion_test.go`, `internal/adapters/bff_reportes_test.go`
- `CHANGELOG.md`

## 2026-11-03 11:54 CST — Resolver la conversación del viaje para el portal cliente (E9-T8)

**Resumen:** el adaptador en proceso bff → mensajeria traduce el viaje_id del portal cliente al conversacion_id con `ObtenerConversacionDeViaje` antes de leer o escribir. Antes el portal cliente recibía 404 en `GET/POST /api/v1/viajes/{id}/conversacion[/mensajes]` porque el viaje_id se buscaba como `conversacion.id`.

**Para quién:** para el cliente del binario de la demo (E9-T8) y para quien separe después los métodos de viaje en `bff.MensajeriaPort`: el despacho de este adaptador es provisional.

**Cambios:**
- `go.mod`/`go.sum`: mensajeria `v0.1.3 → v0.1.4` (`ConversacionesAPI.ObtenerConversacionDeViaje`, migración 0007); por MVS `api-client-go` `tracer.31 → tracer.33`. Sin renombres de enum (git-workflow §8).
- `internal/adapters/bff_mensajeria.go`: `ObtenerConversacion`, `ListarMensajes` y `EnviarMensaje` resuelven la conversación del viaje cuando la audiencia es Cliente y siguen por id; con audiencia interna el id pasa sin cambio. Un solo presupuesto `bff.PresupuestoMensajeria` y `traducirErrorMensajeria` para las dos llamadas. bff v0.1.13 usa esos tres métodos con viaje_id (rutas `/viajes/{id}/conversacion`, solo Cliente) y con conversacion_id (rutas `/conversaciones/{id}`, solo Interno); la audiencia es lo único que el adaptador ve para distinguirlos (comentario `shortcut`).
- `internal/adapters/bff_mensajeria_test.go`: `TestBFFMensajeriaConversacionDeViaje` comprueba, en los tres métodos, que el viaje_id llega como conversacion_id resuelto, que el id interno pasa sin cambio y que el 404 de la resolución se propaga sin llamar al método por id.

**Verificación:** `gofmt` limpio; `go build/vet/test ./...` con y sin `-tags devauth`; devauth ausente del build de producción; `arch-test` v0.1.8 OK. `cmd/migrate` aplica la 0007 de mensajeria (índice `reclamo_version_por_conversacion`). Smoke sobre el binario real con el arnés gate-g2, por rutas del bff: el cliente lee la conversación 200, envía 201 y lista 200; otro tenant y otro cliente del mismo tenant 404; el ejecutivo ve la conversación en la bandeja, reclama con la `version_reclamo` leída 201 y responde 201. El mismo smoke contra `pf-core-d` da 404 en las tres rutas del cliente (ver PR).

## 2026-11-03 10:40 CST — Componer el flujo interno del panel y la atención de la bandeja por el bff

**Resumen:** core cablea en proceso los ocho métodos nuevos de `bff.OperacionPort` (ETA, asignación, bitácora, incidencias, estadías) sobre `operacion.Consultas()`, y reenvía atendida y recibos de la bandeja a mensajeria. Con eso el panel interno hace el flujo operativo del viaje y la atención de la conversación por las rutas del bff, primer paso para que el bff sea la única puerta pública.

**Para quién:** para el binario de la demo y para quien cierre después el mux de respaldo de `montarRutas`: estas rutas ya no dependen de él.

**Cambios:**
- `go.mod`/`go.sum`: bff `v0.1.12 → v0.1.13`, operacion `v0.1.13 → v0.1.14` (roles de incidencia corregidos: `monitorista` ya abre incidencias) y mensajeria `v0.1.2 → v0.1.3` (`MarcarAtendida` y recibos en `ConversacionesAPI`, migración 0006). Todos tags publicados. `api-client-go` sigue en `tracer.31`. Sin renombres de enum (git-workflow §8).
- `internal/adapters/bff_operacion.go`: `FijarEta`, `AsignarRecursos`, `RegistrarEntradaBitacora`, `AbrirIncidencia`, `ResolverIncidencia`, `ListarEstadias`, `AbrirEstadia`, `CerrarEstadia`, con el mismo presupuesto y traducción de error que los existentes (I3).
- `internal/adapters/bff_mensajeria.go`: `MarcarAtendida`, `RegistrarReciboEntregado` y `RegistrarReciboLeido` reenvían a `mensajeria.ConversacionesAPI` con `bff.PresupuestoMensajeria` y `traducirErrorMensajeria`. Se borra `sinRutaEnMensajeria` (el `NoEncontrado` provisional).
- `internal/adapters/bff_operacion_test.go`: el fake implementa los ocho métodos; `TestBFFOperacionFlujoInterno` comprueba deadline y propagación del `codigo` del conflicto en cada uno.
- `internal/adapters/bff_mensajeria_test.go`: `TestBFFMensajeriaAtencionYRecibos` sustituye a la prueba del `NoEncontrado`: comprueba que los tres métodos llegan a mensajeria con id y cuerpo sin cambio y que el error categorizado se propaga.
- `cmd/core/wiring_test.go`: `POST .../asignacion` y `GET .../detalle` ya los sirve bff en el mux público; el ejemplo de ruta que cae al mux interno pasa a `PATCH .../asignacion` (reasignar, solo operacion). `montarRutas` no cambia.

**Verificación:** `gofmt` limpio; `go build/vet/test ./...` con y sin `-tags devauth`; devauth ausente del build de producción; `arch-test` v0.1.8 OK. `cmd/migrate` aplica la 0006 de mensajeria (`conversacion.leido_ai27_hasta`, `auditoria_mensajeria.registro_id` y sus índices). Smoke sobre el binario real con el arnés gate-g2, solo por rutas del bff: flujo interno completo (incidencia abierta por `monitorista` 201), bandeja (listar, reclamar 201, enviar 201, atendida 204, recibos 204, reclamo con versión obsoleta 409) y sujeto no-UUID en mensajeria 401 sin texto SQL (ver PR).

## 2026-11-02 17:10 CST — Componer bff v0.1.12 (tracer.31) y arrancar sin choque de rutas

**Resumen:** core sube bff a v0.1.12 y cablea en proceso los puertos nuevos: transición de viaje, tipos de servicio y la conversación/bandeja de mensajeria. Además corrige un panic de arranque que ya existía en `pf-core-d`: el binario compuesto no llegaba a `/ready`.

**Para quién:** para el binario de la demo (DEC-088). Con esto corren en core la transición interna (E8-T14) y del cliente (E9-T7), el selector de tipos de servicio (E9-T4), la conversación del cliente (E9-T8) y la bandeja interna (E8-T15).

**Cambios:**
- `go.mod`/`go.sum`: bff `v0.1.4→v0.1.12`; operacion `v0.1.8→v0.1.13` (fachada `TransicionarViaje`, PR #71); mensajeria `v0.1.0→v0.1.2` (fachada `ConversacionesAPI`, PR #33); por MVS `api-client-go` `tracer.21→tracer.31` y platform-go `v0.1.6→v0.1.8`. catalogos sigue en v0.1.3. Sin renombres de enum (§8).
- `internal/adapters/bff_operacion.go`: `TransicionarViaje` sobre `Consultas().TransicionarViaje`.
- `internal/adapters/bff_catalogos.go`: `ListarTiposServicio` sobre `ListarValoresCatalogo` con `catclient.TiposServicio` fijo, mismo presupuesto y traducción que `ListarClientes`.
- `internal/adapters/bff_mensajeria.go`: el adaptador también recibe `mensajeria.ConversacionesAPI` (cambia `NewBFFMensajeria`). Agrega los 10 métodos de conversación y bandeja. `MarcarAtendida`, `RegistrarReciboEntregado` y `RegistrarReciboLeido` devuelven el mismo `NoEncontrado` que el adaptador HTTP de bff traduce del 404 de mensajeria (mensajeria no tiene esos casos de uso). Los ids pasan sin cambio, igual que por HTTP.
- `cmd/core/main.go`: `montarRutas` monta bff en el mux público y el resto de los módulos en un mux interno al que el público delega. Antes todo iba a un solo mux y los patrones repetidos (bff vs catalogos `GET /api/v1/clientes`; vs operacion `POST .../transiciones`; vs mensajeria conversación/bandeja/emergencias) hacían panic al arrancar.
- `.github/workflows/ci.yml`: arch-test `v0.1.7→v0.1.8`, la misma versión de platform-go que ahora fija `go.mod`.
- Tests: `bff_catalogos_test.go` y `bff_mensajeria_test.go` (nuevos), `TestBFFOperacionTransicionarViaje`, `TestMontarRutasBFFGanaSinPanic`.

**Verificación:** `gofmt` limpio; `go build/vet/test ./...` con y sin `-tags devauth`; devauth ausente del build de producción; `arch-test` v0.1.7 y v0.1.8 OK. Smoke con el arnés gate-g2 (Postgres + `cmd/migrate` + NATS, auth real con jwtmint): `/ready` 200, crear viaje 201, transición interna 200 (a CANCELADO) y 409 (arista inválida), tipos de servicio 200, bandeja 404 de mensajeria (sujeto sin pool), atendida/recibo 404.

## 2026-10-28 — tracer.21: subir el pin de contrato

**Resumen:** se sube el pin de `pf-pkg-contracts` de `v0.1.0-tracer.20` a `v0.1.0-tracer.21`. Aditivo (ficha técnica E8-T12 / histórico E8-T13); los módulos que `core` compone no cambian su superficie. Solo `go.mod`/`go.sum`.

**Para quién:** alineación de versión de contrato de la raíz de composición con los módulos que cablea.

**Cambios:**
- `go.mod`/`go.sum`: `api-client-go` `v0.1.0-tracer.20` → `v0.1.0-tracer.21`.

**Verificación:** `go build/vet ./...`, `go test ./...` (3 paquetes ok), `gofmt` limpio, `arch-test` (v0.1.7, la del CI) OK. Sin renombres de enum (§8).

## 2026-10-27 — Componer mensajeria y cablear bff→catalogos, bff→operacion (E8-T11 + E6-T3 + E7)

**Resumen:** core sube los pines a bff v0.1.4, catalogos v0.1.3, operacion v0.1.8 y pinea mensajeria v0.1.0, y cablea en proceso las aristas que esos tags habilitan. Con esto el selector de cliente (E8-T11), la descarga del expediente (E6-T3) y el panel de emergencia (E7) quedan resueltos en el binario compuesto.

**Para quién:** para el deployment compuesto. El frontend interno obtiene `GET /api/v1/clientes` (selector), la descarga de UN viaje compone bitácora/auditoría desde operacion, y el panel de Reacción opera el carril de emergencia, todo a través de bff con las aristas resueltas en proceso.

**Cambios:**
- `go.mod`: bff `v0.1.3→v0.1.4`, catalogos `v0.1.2→v0.1.3`, operacion `v0.1.7→v0.1.8`, mensajeria nuevo `v0.1.0`. `api-client-go` sube a `tracer.20` por las dependencias.
- `internal/adapters/bff_catalogos.go` (nuevo): adaptador en proceso `bff→catalogos` para `listarClientes` (E8-T11).
- `internal/adapters/bff_mensajeria.go` (nuevo): adaptador en proceso `bff→mensajeria` sobre `mensajeria.Emergencias()` (los 8 métodos del carril de emergencia, E7). El `bearer` del puerto se ignora en proceso (claims en el ctx).
- `internal/adapters/bff_operacion.go`: suma `ListarBitacora`, `ConsultarAuditoria`, `RegistrarDescargaViaje` (E6-T3), que el `OperacionPort` de bff v0.1.4 exige.
- `cmd/core/main.go`: `construirModulos` arma `mensajeria.New` (dos pools del rol `svc_mensajeria`, Chat y Despacho con el MISMO pool en V1: no hay worker de despacho, DEC-023; upgrade a un segundo pool cuando exista), inyecta `bff.Deps.Catalogos` y `bff.Deps.Mensajeria`, y suma mensajeria a la lista de módulos. Nuevo env `DB_SVC_MENSAJERIA_URL` y pool en `rolesDeBD`/`pools`.
- `cmd/migrate/main.go`: bootstrap del esquema `mensajeria` (rol `svc_mensajeria`) y su `search_path` (su relay de outbox consulta sin calificar el esquema).
- Tests: los fakes de `internal/adapters` (operacionFake, catalogosFake, catalogosDimFake) se ponen al día con las interfaces ampliadas.

**Dependencia de tooling:** arch-test reconoce `core compone mensajeria` desde `pf-pkg-platform-go` (regla `requires_exactly` con mensajeria). El CI de core debe subir el pin del tool a la versión tagueada con esa regla (ver abajo). Verificado local: `arch-test` con la regla nueva da OK contra core.

**Verificación:** `go build ./...` + `go build ./cmd/core ./cmd/migrate`, `go vet ./...`, `go test ./...` (verde), `arch-test` con la regla nueva (OK). El pin del tool en el CI se sube en el mismo PR una vez exista el tag de platform-go.



**Resumen:** Nuevo binario `cmd/migrate`: el bootstrap de esquemas, roles y grants del deployable `core`. Corre una vez en el despliegue, con credencial administrativa (`DB_ADMIN_URL`), ANTES de `cmd/core`. Arma los `migrate.Modulo` de identidad, catalogos, operacion (sus 5 esquemas vía `migrations.Orden`/`RolPorEsquema`) y reportes, los aplica en dos fases con el paquete `migrate` de platform-go (v0.1.6), y fija el `search_path` de los roles cuyo relay/outbox/inbox consulta sin calificar el esquema.

**Por qué un binario aparte (DEC-096):** los `0001` de cada módulo hacen `CREATE SCHEMA`/`CREATE ROLE`, privilegio que los pools de app de `core` (privilegio mínimo, I1) no tienen ni deben tener. Meter esa credencial en el proceso del servicio la dejaría viva en cada arranque; `cmd/migrate` la confina al paso de despliegue y termina. `cmd/core` arranca después con sus roles de app y asume la base migrada.

**Cambios:**
- `cmd/migrate/main.go` (nuevo): bootstrap. Una sola conexión admin aplica todos los módulos (el `ResolverEjecutor` la devuelve para cualquier rol; la pertenencia de cada esquema a su rol la fijan los `.sql`). `search_path` por rol tras aplicar (DEC-096 nota 3).
- `cmd/core/main.go`: se retira el TODO de migraciones; se documenta que el bootstrap es externo (`cmd/migrate`) y que `core` asume la base migrada.
- `go.mod`/`go.sum`: `pf-pkg-platform-go` a `v0.1.6` (trae el paquete `migrate`); se importan los subpaquetes `migrations` de los cuatro módulos con esquema.

**Verificado:** `go build`/`vet` en verde, `gofmt` limpio, `arch-test@v0.1.3 OK`. Bootstrap probado end-to-end contra Postgres efímero: crea los 8 esquemas y 8 roles, la excepción de GRANT de `op_asignacion` sobre `viajes.outbox` queda efectiva (prueba que las dos fases corrieron en orden), los 4 `search_path` fijados, y reaplicar es idempotente.

**Fuera de este cambio:** cablear el mismo bootstrap en `pf-svc-mensajeria` (su `cmd/migrate`), y que el gate G2 reuse estos binarios en vez de su lógica bash inline.

## 2026:10:15 (hora local) — operacion consume catalogo.actualizado (E5-T5)

**Resumen:** core inyecta el Subscriber durable del bus a operacion, para que su consumidor de `catalogo.actualizado` (E5-T5) arranque como worker e invalide la caché en proceso de aptitud. Antes el camino quedaba cableado en operacion pero muerto: core lo construía sin Subscriber.

**Cambios:**
- `cmd/core/main.go`: el `operacion.Deps` recibe `Subscriber: subscriber` (el mismo `bc.durable` que ya se pasa a reportes). Con él, operacion envuelve su puerto Aptitud con la caché y abre el consumidor durable `operacion-catalogos`; aparece en readiness vía `RunGroup` como `worker:bus-durable:operacion-catalogos`. mensajeria NO se cablea aquí: vive en su propio deployable y su arista entrante (bff → mensajeria) es siempre HTTP.
- `cmd/core/wiring_test.go`: nuevo `TestOperacionConsumeCatalogosConSubscriber` (con Subscriber, operacion aporta el worker de catálogos; sin él, no). Se ajusta `TestReportesConsumeConSubscriber`: la aserción pasa de "delta total de workers = 1" a presencia/ausencia por consumidor, porque ahora operacion también aporta un consumidor cuando hay Subscriber.

**Nota de verificación:** build conjunto de core y wiring_test verdes con el bus en memoria. No se cambió `go.mod`: durante el desarrollo core se enlaza a la versión local de operacion (rama feature) vía `go.work` (de trabajo, no versionado, no se commitea). El bump de `pf-svc-operacion` a su versión publicada queda para cuando se libere.

## 2026:10:14 (hora local) — reportes consume el bus (E6-T1, Paso 3)

**Resumen:** core inyecta el Subscriber durable del bus a reportes, para que su consumidor de proyecciones (E6-T1, Pasos 1-2) arranque como worker y reportes consuma `viaje.*` end-to-end. Antes el camino estaba cableado en reportes pero muerto: core lo construía sin bus. Con esto, un core desplegado contra NATS puebla `hecho_viaje`/`hecho_transicion` de reportes a partir de lo que publica operacion.

**Cambios:**
- `go.mod`: `pf-svc-reportes` de `v0.1.1` a `v0.1.2` (la versión que expone `Deps.Subscriber`).
- `cmd/core/main.go`: `construirModulos` recibe un parámetro nuevo `subscriber bus.Subscriber` (sibling de `busPublisher` y `broadcaster`, cada capacidad del bus tipada por separado). En la raíz se pasa `bc.durable`, el mismo objeto que ya actúa de Publisher durable, que también implementa `bus.Subscriber`. reportes se construye con `Subscriber: subscriber`; su `Workers()` ya devuelve el consumidor cuando el Subscriber no es nil (reportes v0.1.2). El worker aparece en readiness vía `RunGroup` como `worker:bus-durable:reportes`.
- `cmd/core/wiring_test.go` (nuevo): test de cableado del Paso 3 con el bus en memoria (sin NATS ni Postgres). Afirma por diferencia que, con Subscriber, reportes aporta exactamente un worker más (su consumidor durable), y que sin Subscriber no aporta ninguno. La aserción fuerte es la diferencia de conteo; el nombre del worker se comprueba por substring para no acoplarse al prefijo del transporte (NATS y el bus en memoria usan `bus-durable:reportes`).

**Nota de verificación end-to-end:** la prueba contra NATS real (que el worker aparezca en `/ready` y que un `viaje.creado` publicado llegue a la proyección) sigue la frontera del `bus_test.go` existente (build tag `nats`, fuera de CI). Este cambio la deja lista; su ejercicio con broker + Postgres vivos es el Paso 4 (gate G2 #4/#8).

**Verificado:** gofmt limpio, `go vet ./...`, `go build ./...`, `go test ./...` (incluye el test de cableado nuevo), `go build -tags devauth ./...`, `go test -tags devauth ./...`, compuerta anti-stub (`go list -deps ./cmd/core` sin `internal/devauth`), build `-mod=readonly`, `go build ./cmd/core`, y arch-test@v0.1.3 OK.

**Archivos modificados:**
- `go.mod`, `go.sum`
- `cmd/core/main.go`, `cmd/core/wiring_test.go`

## 2026:10:07 17:27 — identidad + bff (composition root completo)

**Resumen:** Se cablean identidad y bff en core, completando el composition root de los cinco módulos de V1 (arch-test exige exactamente `[bff, identidad, operacion, catalogos, reportes]`). Para el deployable `core`: ya compone, autentica y monta las rutas de los cinco; las aristas síncronas co-ubicadas se resuelven con adaptadores en proceso con paridad I3.

**Cambios:**
- `go.mod`: se fijan las versiones nuevas (`catalogos v0.1.1`, `operacion v0.1.3`, `reportes v0.1.1`) y se agregan `identidad v0.1.1` y `bff v0.1.0`, todas exactas.
- `cmd/core/main.go`: pool `svc_identidad` (`DB_SVC_IDENTIDAD_URL`) en `rolesDeBD`, `pools` y `abrirPools`. `construirModulos` construye los cinco módulos y conecta las aristas: `Revocacion` en operacion/catalogos/reportes y `bff.Deps{Operacion, Identidad, Verificador}`. identidad se devuelve aparte porque su `Routes` pide verificador y revocación (firma distinta de la interfaz `module`); sus `Workers()` (relay de outbox) entran en la recolección. El autenticador (real o `devauth`) se inyecta en bff y en las rutas protegidas de identidad.
- `internal/adapters/revocacion.go` (nuevo): `RevocacionEnProceso`, un solo tipo que satisface los tres `RevocacionPort` (firma idéntica, DEC-051), sobre `identidad.Consultas().Revocacion()`. Tres constructores, cada uno con el `PresupuestoRevocacion` de su consumidor (I3).
- `internal/adapters/bff_identidad.go` (nuevo): `BFFIdentidadEnProceso`, satisface `bff.IdentidadPort` sobre `identidad.Consultas().Sesion()`, con `bff.PresupuestoIdentidad`.
- `internal/adapters/bff_operacion.go` (+ test, nuevos): `BFFOperacionEnProceso`, satisface `bff.OperacionPort` sobre `operacion.Consultas()`, con `bff.PresupuestoOperacion`. Pruebas de paridad I3 (presupuesto, timeout→Degradado, cancelación, propagación de error por clase).
- `.github/workflows/ci.yml`: pin de arch-test subido de `@v0.1.0` a `@v0.1.1` (la versión que valida `requires_exactly` y honra `shared_packages`/`roles`).
- `README.md`: tabla de los cinco módulos, adaptadores en proceso, env var de identidad, ejemplos de arranque y brechas conocidas.

**Verificado:** gofmt limpio, `go vet ./...`, `go build ./...`, `go test ./...` (nuevas pruebas de paridad bff→operacion), build y test `-tags devauth`, compuerta anti-stub (`go list -deps ./cmd/core` sin `internal/devauth`), build `-mod=readonly`, `go build ./cmd/core`, y **arch-test@v0.1.1 OK con los cinco módulos**. En runtime: core falla listando las ocho variables de BD faltantes incluida `DB_SVC_IDENTIDAD_URL`; con `-tags devauth` y `CORE_PRODUCCION=true` el stub se niega a arrancar.

**Brechas / alcance (no es evidencia de G2, DEC-049):** los servicios de dominio de los módulos son scaffold; las llamadas síncronas devuelven "no implementado" en runtime. La proyección de tombstones de bff (`bff.Deps.Revocacion`) va `nil`: su worker de `sesion.revocada` espera el bus (ADR 32), así que la revocación no es efectiva end-to-end todavía. bff cablea solo sus aristas de fase (a) (operacion, identidad); catalogos y reportes son fase (b). Paridad I3 de los adaptadores de identidad (bff→identidad, revocación): probada por conformación de tipos en el build; la paridad de runtime no se prueba en core porque `identidad.Consultas()` no expone un seam fakeable (el servicio vive en su `internal/`).

**Archivos modificados:**
- `go.mod`, `go.sum`
- `cmd/core/main.go`
- `internal/adapters/revocacion.go` (nuevo)
- `internal/adapters/bff_identidad.go` (nuevo)
- `internal/adapters/bff_operacion.go` (nuevo), `internal/adapters/bff_operacion_test.go` (nuevo)
- `.github/workflows/ci.yml`
- `README.md`

## 2026:10:05 (hora local) — reportes

**Resumen:** Segundo incremento de composición (prompt 09): `core` suma `reportes` (`v0.1.0`) a catalogos y operacion, resolviendo la arista `reportes → catalogos` con un adaptador EN PROCESO y sus pruebas de paridad (I3).

**Cambios:**
- `go.mod`: se fija `pf-svc-reportes v0.1.0` (versión exacta).
- `internal/adapters/reportes_catalogos.go` (nuevo): `ReportesCatalogosEnProceso`, adaptador en proceso del puerto `reportes.CatalogosPort` sobre `catalogos.Consultas()` (`ObtenerContrato`/`ObtenerSla`). Respeta `reportes.PresupuestoCatalogos` (leído del consumidor), la misma taxonomía de error (vencimiento/cancelación → Degradado; el resto se propaga sin recategorizar) y la cancelación.
- `internal/adapters/reportes_catalogos_test.go` (nuevo): pruebas de paridad I3 (deadline impuesto, timeout → Degradado, cancelación, propagación de cada clase de error del contrato).
- `cmd/core/main.go`: nuevo rol/pool `svc_reportes` en `rolesDeBD` y `abrirPools`; `construirModulos` construye `reportes.New(...)` con el adaptador en proceso. `config.Load` exige ahora siete cadenas de conexión por rol.
- `internal/adapters/doc.go`, `README.md`: tabla de módulos (reportes ✅), variable `DB_SVC_REPORTES_URL`, pendientes (faltan identidad y bff).

**Verificado:** gofmt limpio, `go vet ./...`, `go build ./...`, `go test ./...`, build+test `-tags devauth`, compuerta anti-stub, build `-mod=readonly`, arch-test OK (reportes ya requerido por la raíz de composición).

**Archivos modificados:**
- `go.mod`, `go.sum`
- `cmd/core/main.go`
- `internal/adapters/reportes_catalogos.go` (nuevo)
- `internal/adapters/reportes_catalogos_test.go` (nuevo)
- `internal/adapters/doc.go`
- `README.md`

## 2026:10:05 (hora local)

**Resumen:** Primer incremento de composición real (prompt 09, DEC-049): `core` ya cablea `catalogos` (`v0.1.0`) y `operacion` (`v0.1.1`), resolviendo la arista `operacion → catalogos` con el adaptador EN PROCESO de `internal/adapters/` y sus pruebas de paridad (I3). Antes `core` arrancaba sin módulos.

**Cambios:**
- `go.mod`: se fijan `pf-svc-catalogos v0.1.0` y `pf-svc-operacion v0.1.1` (versiones exactas, sin `replace` ni `go.work`).
- `internal/adapters/aptitud_recursos.go` (nuevo): `AptitudRecursosEnProceso`, el adaptador en proceso del puerto `operacion.AptitudRecursos` sobre `catalogos.Consultas()`. Respeta el mismo presupuesto de tiempo (`operacion.PresupuestoAptitud`, leído del consumidor, no duplicado), la misma taxonomía de error (vencimiento/cancelación → Degradado, igual que el HTTP; el resto se propaga sin recategorizar) y la cancelación del contexto.
- `internal/adapters/aptitud_recursos_test.go` (nuevo): pruebas de paridad I3 — impone el deadline del presupuesto, timeout → Degradado, cancelación propagada, y cada clase de error del contrato se propaga sin recategorizar.
- `cmd/core/main.go`: `construirModulos` ahora construye catalogos (hoja) y operacion (cinco pools/rol, ADR 33) con el adaptador en proceso; nuevo `abrirPools` abre un pool por rol (I1), los registra en readiness y los drena al apagar; `config.Load` exige las seis cadenas de conexión por rol (falla con todas las faltantes).
- `internal/adapters/doc.go`, `README.md`: tabla de módulos cableados, variables de entorno por rol y pendientes actualizados.

**Verificado:** gofmt limpio, `go vet ./...`, `go build ./...`, `go test ./...` (pruebas de paridad del adaptador), build+test `-tags devauth`, compuerta anti-stub (devauth ausente del build de producción), build `-mod=readonly`, arch-test OK.

**Nota:** los `Routes`/`Workers` de ambos módulos siguen en scaffold (sin rutas de negocio ni workers), así que todavía no hay outbox que relevar ni consumidores de `sesion.revocada` que arrancar; se cablean cuando los módulos los implementen. La arista restringida a identidad (`Revocacion`) se cablea cuando exista `identidad` (DEC-051).

**Archivos modificados:**
- `go.mod`, `go.sum`
- `cmd/core/main.go`
- `internal/adapters/aptitud_recursos.go` (nuevo)
- `internal/adapters/aptitud_recursos_test.go` (nuevo)
- `internal/adapters/doc.go`
- `README.md`

## 2026:10:06 12:55

**Resumen:** Se agregó la plantilla de Pull Request del backend, adaptada al stack Go de AI27.

**Cambios:**
- Se agregó `.github/pull_request_template.md` (core no tenía): invariantes de arquitectura (I1-I5, contrato primero), base de datos, eventos/bus, verificación (go build/vet/test, arch-test, gofmt), CHANGELOG y checklist de convenciones.

**Archivos modificados:**
- `.github/pull_request_template.md`

## 2026:10:06 12:00

**Resumen:** Se agregó la regla de steering de CHANGELOG y este archivo, para alinear `pf-svc-core` con la convención del resto de repos.

**Cambios:**
- Se agregó `.kiro/steering/changelog.md` (`inclusion: always`): toda modificación del repo debe registrarse aquí, en español, con marca de tiempo, resumen, cambios y archivos modificados.
- Se creó `CHANGELOG.md` con las entradas de los cambios ya realizados en el repo.

**Archivos modificados:**
- `.kiro/steering/changelog.md`
- `CHANGELOG.md`

## 2026:10:06 10:22

**Resumen:** Se corrigió el workflow de CI para autenticar siempre contra los repos privados de la organización.

**Cambios:**
- El paso que configuraba las credenciales de git tenía la guarda `if: ${{ env.GH_PAT != '' }}`, pero `GH_PAT` solo estaba definido en el `env` de ese mismo paso; el `if` se evalúa antes de aplicar ese `env`, así que la condición era siempre falsa y el paso se saltaba, dejando a `go mod download` sin credenciales (error 403 / "could not read Username").
- Se promovió `GH_PAT` al `env` del job y se configuró el acceso sin guarda, con un paso previo que falla claro si el secreto no está.
- El secreto `GH_PAT` es a nivel de repo (requerido en el plan Free: los secretos de organización no llegan a repos privados).

**Archivos modificados:**
- `.github/workflows/ci.yml`

## 2026:10:06 10:04

**Resumen:** Se completó `go.sum` y se fijaron las dependencias del tool `arch-test`.

**Cambios:**
- El `go.sum` del commit inicial se generó con un `go.work` temporal y le faltaban los hashes de `go.mod` de los dos deps privados (`pf-pkg-platform-go` v0.1.0 y `pf-pkg-contracts/.../api-client-go` v0.1.0-tracer.3), así que un build `-mod=readonly` (el de CI) fallaba con "missing go.sum entry". Con las credenciales resueltas, `go mod tidy` completó los hashes desde el remoto.
- Se agregó `tools.go` (build tag `tools`, no entra en ningún binario) que importa `github.com/AI27-Tech/pf-pkg-platform-go/tools/arch-test` para que `go mod tidy` conserve sus dependencias (p. ej. `gopkg.in/yaml.v3`) en `go.mod`/`go.sum`; el CI corre `go run .../tools/arch-test@<version> .` y las necesita.

**Archivos modificados:**
- `go.mod`
- `go.sum`
- `tools.go`

## 2026:10:05 17:04

**Resumen:** Esqueleto de la raíz de composición `pf-svc-core` (prompt 09, DEC-050). Arranque incremental (DEC-049): hoy no hay ningún `pf-svc-*` publicado, así que `core` arranca sin módulos y solo sirve `/health` y `/ready`.

**Cambios:**
- `go.mod`: requiere solo `pf-pkg-contracts` (api-client-go v0.1.0-tracer.3) y `pf-pkg-platform-go` v0.1.0; ningún `pf-svc-*` todavía. Sin `replace` ni `go.work` versionado.
- `cmd/core/main.go`: cableado puro — config, observabilidad (trazas+métricas), autenticador, servidor con `/health` y `/ready`, y arranque/drenado de workers vía `worker.RunGroup`. `construirModulos` devuelve lista vacía hoy; es el único punto que cambia por incremento.
- Autenticación por build tag: `auth_prod.go` (!devauth) usa el verificador JWT real y exige `JWKS_URL`; `auth_devauth.go` (devauth) usa el stub.
- `internal/devauth`: stub de desarrollo (DEC-049), solo con `//go:build devauth`. Modela los ocho roles de DEC-045 (del enum del contrato) en dos tenants fake; falla cerrado; se niega a arrancar en producción. No emite alcance (DEC-053). No es evidencia de G2.
- `internal/adapters/doc.go`: documenta las aristas co-ubicadas a cablear cuando los módulos existan; hoy vacío de adaptadores.
- CI: build/vet/test de producción, build+test con `-tags devauth`, compuerta anti-stub (devauth ausente del build de producción), `arch-test`, e imagen con la plantilla de `pf-pkg-platform-go` (`CMD_PATH=./cmd/core`, nunca con devauth).

**Archivos modificados:**
- `go.mod`
- `go.sum`
- `.gitignore`
- `README.md`
- `cmd/core/main.go`
- `cmd/core/auth_prod.go`
- `cmd/core/auth_devauth.go`
- `internal/devauth/devauth.go`
- `internal/devauth/devauth_test.go`
- `internal/adapters/doc.go`
- `.github/workflows/ci.yml`
