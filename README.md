# API de solicitudes de compra — prueba técnica NetSat

API para registrar y aprobar solicitudes de compra de dos empresas, **Alba** y **Brisa**, que comparten plataforma.
Hay dos roles: **SOLICITANTE** (crea) y **APROBADOR** (aprueba o rechaza). Cada empresa ve y gestiona **solo sus propios registros**.

- **Stack:** Go con `net/http` de la librería estándar, SQLite (`modernc.org/sqlite`, sin CGO), `log/slog`, `google/uuid`.
- **Documentación interactiva:** `http://localhost:8080/docs` (OpenAPI en [`backend/openapi.yaml`](backend/openapi.yaml)).
- **Frontend (opcional):** Vue 3 + Vite + TypeScript en [`frontend/`](frontend/), consume la API real.
- **Decisiones:** [`DECISIONES.md`](DECISIONES.md) · **Uso de IA:** [`USO_IA.md`](USO_IA.md) · **Plan por fases:** [`PLAN.md`](PLAN.md)

---

## Requisitos

- **Go 1.26 o superior.** `go.mod` declara `go 1.26.0` porque lo exige la versión actual del driver `modernc.org/sqlite` (v1.64).
  Si tienes Go 1.21 o más nuevo y conexión a internet, Go descarga automáticamente la versión necesaria la primera vez.
- No requiere CGO, ni instalar SQLite, ni Docker. La base de datos es un archivo que se crea solo.
- `curl` (opcional) para los ejemplos.
- **Solo para el frontend (opcional):** Node.js 20.19+ o 22.12+ con npm.

## Ejecución

```bash
cd backend
cp .env.example .env          # PowerShell: Copy-Item .env.example .env
go run ./cmd/api
```

- La API queda en `http://localhost:8080`.
- La base de datos se crea en `backend/data/solicitudes.db`. Reiniciar no borra ni duplica datos.
- **Ctrl+C** detiene el servidor de forma ordenada: termina las peticiones en curso y cierra la base de datos.
- `http://localhost:8080/docs` abre Swagger UI. Usa el botón **Authorize** para pegar un token. La página carga Swagger UI desde un CDN, así que necesita internet.

### Configuración

| Variable | Por defecto | Descripción |
|---|---|---|
| `PORT` | `8080` | Puerto HTTP |
| `DB_PATH` | `./data/solicitudes.db` | Archivo SQLite |
| `TOKEN_ALBA_SOLICITANTE`, `TOKEN_ALBA_APROBADOR`, `TOKEN_BRISA_SOLICITANTE`, `TOKEN_BRISA_APROBADOR` | *(obligatorias)* | Tokens de demo. Si falta alguno, el servidor no arranca e indica cuál |

El servidor lee `.env` al arrancar. Una variable que ya exista en el entorno tiene prioridad sobre el archivo.
`.env` no se sube a Git; solo `.env.example`.

### Usuarios de demostración

| Usuario | Empresa | Rol | Token (en `.env.example`) |
|---|---|---|---|
| `alba-solicitante` | alba | SOLICITANTE | `TOKEN_ALBA_SOLICITANTE` |
| `alba-aprobador` | alba | APROBADOR | `TOKEN_ALBA_APROBADOR` |
| `brisa-solicitante` | brisa | SOLICITANTE | `TOKEN_BRISA_SOLICITANTE` |
| `brisa-aprobador` | brisa | APROBADOR | `TOKEN_BRISA_APROBADOR` |

En la base de datos solo se guarda el **hash SHA-256** de cada token, nunca el token.

### Frontend (opcional)

Con el backend corriendo en el puerto 8080, en otra terminal:

```bash
cd frontend
npm install
npm run dev          # abre http://localhost:5173
```

- **Ingreso:** se pega el token de un usuario de demostración (`backend/.env.example`). La app lo valida con `GET /yo`.
- **Solicitante:** crea solicitudes y ve la lista (con filtro por estado y paginación) y el detalle con historial.
- **Aprobador:** además ve los botones **Aprobar** y **Rechazar** (con justificación) en las solicitudes `PENDIENTE`.
- **Errores:** los de validación aparecen **debajo de cada campo** (por ejemplo "El título debe tener entre 3 y 120 caracteres").
  Los demás se muestran en un recuadro con un título claro ("No tienes permiso para hacer esto") y el `request_id` como **código de soporte**.
- **Decisiones:** aprobar o rechazar abre un **diálogo propio** con el resumen de la solicitud, porque la decisión es definitiva.
  Al rechazar pide el motivo; al aprobar, un comentario opcional. Los avisos de éxito aparecen unos segundos.
- **Celular:** las solicitudes se ven como tarjetas, los diálogos suben desde abajo y, al tocar una solicitud,
  su detalle ocupa la pantalla con un botón **Volver a la lista**.

Ocultar botones según el rol es solo comodidad: **la autorización la aplica el backend** (un solicitante que llame la API directamente recibe 403).
Vite reenvía (proxy) `/yo` y `/solicitudes` al puerto 8080, así que el backend no necesita CORS.
El token se guarda en `sessionStorage`: sobrevive a recargar la página y se borra al cerrar la pestaña.

`npm run build` revisa los tipos (`vue-tsc`) y compila a `frontend/dist`; `npm run preview` sirve esa versión en `http://localhost:4173`.

## Endpoints

| Método y ruta | Quién | Descripción |
|---|---|---|
| `GET /health` | público | El servidor está vivo |
| `GET /docs`, `GET /openapi.yaml` | público | Documentación |
| `GET /yo` | autenticado | Usuario, empresa y rol del token |
| `POST /solicitudes` | SOLICITANTE | Crea una solicitud (`titulo`, `descripcion`, `monto`) |
| `GET /solicitudes?estado=&limit=&offset=` | ambos roles | Lista las de **su** empresa, la más nueva primero |
| `GET /solicitudes/{id}` | ambos roles | Detalle con historial. Otra empresa → 404 |
| `POST /solicitudes/{id}/decision` | APROBADOR | `{"decision":"APROBAR"}` o `{"decision":"RECHAZAR","justificacion":"..."}` |

**Errores**, siempre con el mismo formato: `{"error":{"code":"...","message":"...","request_id":"..."}}`

| Código | Cuándo |
|---|---|
| 400 | JSON mal formado, tipo de dato incorrecto o campo no permitido (por ejemplo `empresa_id`) |
| 401 | Sin token o token inválido |
| 403 | Rol sin permiso, o `X-Company-Id` distinto a la empresa del usuario |
| 404 | No existe **o es de otra empresa** (no se distingue a propósito) |
| 409 | La solicitud ya fue decidida |
| 422 | JSON válido que rompe una regla (monto, largos, justificación, paginación) |
| 500 | Mensaje genérico + `request_id`; el detalle queda solo en el log del servidor |

**Reglas:** monto entero en COP, mayor que 0 y hasta 1.000.000.000 · título de 3 a 120 caracteres · descripción de 1 a 2.000 ·
justificación de 5 a 500 (obligatoria al rechazar) · `limit` por defecto 20, máximo 100 · `offset` ≥ 0.

## Ejemplos con curl

Con el servidor corriendo y los tokens de `.env.example`:

```bash
SOL=demo-alba-solicitante-5f2c8e91a7     # solicitante de Alba
APR=demo-alba-aprobador-b3d7104c6e       # aprobador de Alba
BRISA=demo-brisa-solicitante-8a9e2f5d13  # solicitante de Brisa
API=http://localhost:8080

# ¿Quién soy?
curl -s $API/yo -H "Authorization: Bearer $SOL"

# Crear una solicitud (201). El servidor asigna id, empresa, creador, estado y fechas.
ID=$(curl -s -X POST $API/solicitudes -H "Authorization: Bearer $SOL" -H "Content-Type: application/json" \
  -d '{"titulo":"Monitor 27 pulgadas","descripcion":"Para el equipo de soporte","monto":1200000}' \
  | sed -E 's/.*"id":"([^"]+)".*/\1/')
echo $ID

# Listar (con filtro y paginación) y ver el detalle con historial
curl -s "$API/solicitudes?estado=PENDIENTE&limit=10&offset=0" -H "Authorization: Bearer $SOL"
curl -s $API/solicitudes/$ID -H "Authorization: Bearer $SOL"

# Aprobar (200)... o rechazar con justificación
curl -s -X POST $API/solicitudes/$ID/decision -H "Authorization: Bearer $APR" -H "Content-Type: application/json" \
  -d '{"decision":"APROBAR"}'
# curl -s -X POST $API/solicitudes/$ID/decision -H "Authorization: Bearer $APR" -H "Content-Type: application/json" \
#   -d '{"decision":"RECHAZAR","justificacion":"Sin presupuesto este trimestre"}'
```

Casos de error para comprobar las reglas:

```bash
# 401: sin token
curl -s $API/solicitudes
# 403: el solicitante intenta aprobar
curl -s -X POST $API/solicitudes/$ID/decision -H "Authorization: Bearer $SOL" -H "Content-Type: application/json" -d '{"decision":"APROBAR"}'
# 409: segunda decisión sobre la misma solicitud
curl -s -X POST $API/solicitudes/$ID/decision -H "Authorization: Bearer $APR" -H "Content-Type: application/json" -d '{"decision":"APROBAR"}'
# 404: Brisa intenta ver una solicitud de Alba
curl -s $API/solicitudes/$ID -H "Authorization: Bearer $BRISA"
# 403: Alba dice ser de Brisa con X-Company-Id
curl -s $API/solicitudes -H "Authorization: Bearer $SOL" -H "X-Company-Id: brisa"
# 422: monto 0
curl -s -X POST $API/solicitudes -H "Authorization: Bearer $SOL" -H "Content-Type: application/json" -d '{"titulo":"Mouse","descripcion":"x","monto":0}'
# 400: el cliente intenta elegir la empresa
curl -s -X POST $API/solicitudes -H "Authorization: Bearer $SOL" -H "Content-Type: application/json" -d '{"titulo":"Mouse","descripcion":"x","monto":10,"empresa_id":"brisa"}'
```

> **Windows:** en PowerShell usa `curl.exe` (no `curl`). Si el cuerpo lleva tildes o ñ, envíalo desde un archivo
> guardado en UTF-8 (`--data-binary "@cuerpo.json"`): al pasarlo como argumento, la consola puede cambiar la codificación.

## Pruebas

```bash
cd backend
go test ./...                              # todas
go test ./tests/ -v                        # con el nombre de cada prueba
go test ./tests/ -run Aislamiento -v       # solo una
```

Las pruebas no necesitan `.env` ni el servidor corriendo. Cada una arma la aplicación real (`app.NuevoHandler`)
sobre **su propia base de datos temporal** y le hace peticiones con `net/http/httptest`.
Son 18 pruebas con 50 sub-pruebas:

| Tema | Pruebas |
|---|---|
| Flujo principal | `TestCrearYAprobar`, `TestRechazarConJustificacionConservaHistorial` |
| Validaciones | `TestMontoInvalido`, `TestRechazoSinJustificacion`, `TestListadoFiltroYPaginacion` |
| Decisiones | `TestSegundaDecisionRechazada`, `TestDecisionesConcurrentes` (20 a la vez: gana 1, 19 reciben 409) |
| Identidad y rol | `TestSinIdentidadValida` (25 combinaciones → 401), `TestSolicitanteNoPuedeDecidir`, `TestAprobadorNoPuedeCrear` |
| Aislamiento | `TestAislamientoEntreEmpresas` (id ajeno → 404), `TestXCompanyIdAjeno` (→ 403) |
| Logs y errores | `TestLogsSinDatosSensibles` (sin tokens ni contenido), `TestError500NoExponeDetalles`, `TestPanicResponde500Generico` (un *panic* → 500 genérico; el stack solo en el log) |
| Encabezados | `TestEncabezadosDeSeguridad` (los 4 encabezados de seguridad, también en respuestas de error) |
| Persistencia | `TestPersistenciaAlReiniciar` (cierra y reabre la misma base) |
| Documentación | `TestDocumentacionPublica` |

**Persistencia, comprobación manual:**
1. Arranca el servidor, crea una solicitud y apruébala (ejemplos de arriba).
2. Detén el servidor con Ctrl+C y vuelve a arrancarlo con `go run ./cmd/api`.
3. `GET /solicitudes/{id}` sigue mostrando `APROBADA` con su historial `CREADA → APROBADA`.

Formato y análisis estático: `gofmt -l .` (sin salida) y `go vet ./...` (sin advertencias).

## Estructura

```
backend/
  cmd/api/main.go          arranque: configuración, BD, tokens, servidor y apagado ordenado
  openapi.yaml, openapi.go especificación OpenAPI (embebida en el ejecutable)
  internal/
    config/                variables de entorno y lector de .env
    db/                    conexión SQLite, schema.sql y semilla.sql (go:embed)
    auth/                  token -> usuario; middlewares de identidad y de rol
    solicitudes/           modelo, repositorio (SQL), servicio (reglas), handler (HTTP)
    httpx/                 errores JSON uniformes, request_id, log por petición, lectura de JSON,
                           recuperación de panic y encabezados de seguridad
    app/                   arma rutas y capas (la usan main.go y las pruebas)
  tests/                   pruebas de punta a punta
frontend/                  (opcional) Vue 3 + Vite + TypeScript
  src/api.ts               cliente de la API (token, errores con request_id)
  src/tipos.ts             tipos que reflejan las respuestas de la API
  src/App.vue              pantalla principal: ingreso, lista, creación y detalle
  src/components/          Ingreso, ListaSolicitudes, NuevaSolicitud, DetalleSolicitud, ...
  vite.config.ts           proxy de /yo y /solicitudes hacia el backend
```

Capas: **handler** (HTTP) → **servicio** (reglas de negocio) → **repositorio** (SQL). Ninguna capa se salta a otra.

## Seguridad (resumen)

- **La empresa y el rol salen del token**, resuelto en el servidor. `X-Company-Id` solo se acepta si coincide (si no → 403).
- **Toda consulta filtra por `empresa_id` dentro del SQL.** Un recurso de otra empresa responde 404, no 403, para no revelar que existe.
- **El rol se valida en un solo lugar** del backend (middleware `RequiereRol`).
- **La decisión es atómica:** `UPDATE ... WHERE id=? AND empresa_id=? AND estado='PENDIENTE'` + evento en el historial, en una transacción.
  Además, un índice único parcial impide dos decisiones por solicitud aunque el código fallara.
- **Logs:** una línea JSON por petición (`request_id`, método, ruta, estado, duración, usuario, empresa). Nunca encabezados, tokens ni cuerpos.
- **Errores 500:** mensaje genérico + `request_id` al cliente; el detalle queda solo en el log.
- **Recuperación de *panic*:** el middleware más externo (`RecuperarPanicos`) convierte cualquier *panic* en un 500 con el formato único
  y el `request_id`; el valor del panic y el stack quedan solo en el log. Los errores internos de `net/http` también salen en JSON (`ErrorLog`).
- **Encabezados de seguridad en toda respuesta**, incluidos los errores:
  - `X-Content-Type-Options: nosniff`: el navegador no "adivina" el tipo de contenido;
  - `Cache-Control: no-store`: las respuestas con datos de una empresa no se guardan en caché;
  - `X-Frame-Options: DENY`: ninguna página puede mostrar la API dentro de un iframe (clickjacking);
  - `Referrer-Policy: no-referrer`: no se envía la URL de origen a otros sitios.
- **Tokens:** hash SHA-256 en la base de datos; los valores de demo solo en `.env` / `.env.example`.

Detalle y justificación: [`DECISIONES.md`](DECISIONES.md).

## Tiempo invertido

Medido con las horas de los commits:

| Etapa | Fecha y hora | Duración |
|---|---|---|
| Nota inicial de decisiones y Fase 0 (plan) | 03/12, 12:17 – 12:41 | 24 min |
| Backend, pruebas y documentación (fases 1–7) | 03/12, 12:41 – 16:29 | 3 h 48 min |
| **Total del núcleo obligatorio** | 03/12, 12:17 – 16:29 | **4 h 12 min** |

**Frontend opcional y ajustes de cierre:** no se cronometraron (commits del 04/12 a las 00:44 y desde las 11:52), en otra sesión.

El núcleo obligatorio (API, pruebas y documentación) quedó **dentro del límite de tiempo** de la prueba.
El frontend fue un extra opcional, hecho después.

## Alcance y pendientes

**Incluido:** las 5 operaciones (crear, listar con filtro y paginación, detalle con historial, aprobar y rechazar),
aislamiento entre empresas, autorización por rol, decisiones concurrentes seguras, errores uniformes, logs sin datos sensibles,
persistencia en SQLite, OpenAPI con Swagger UI, pruebas automatizadas y un frontend opcional que consume la API real.

**No incluido / siguientes pasos:**
- **Identidad real:** proveedor OIDC con tokens firmados, vencimiento y rotación. Hoy son 4 tokens fijos de demostración.
- **Frontend:** no tiene pruebas automatizadas propias (se verificó recorriéndolo en Chrome). Tampoco se sirve desde el ejecutable de Go:
  en desarrollo corre con Vite.
- **Retención de logs (30 días):** la aplicación escribe a la salida estándar; la retención la aplica la plataforma de logs (por confirmar con NetSat).
- **Edición o cancelación** de solicitudes `PENDIENTE`, y **usuarios multiempresa** (`X-Company-Id` ya queda preparado).
- **Migraciones versionadas** del esquema (hoy `CREATE TABLE IF NOT EXISTS`), Docker y límite de peticiones (*rate limiting*).
- **`go test -race`** no se ejecutó: en Windows requiere CGO y un compilador de C. La concurrencia sí está probada por resultado.
- **Reportes y notificaciones** quedan fuera de esta versión (ver N4 en `DECISIONES.md`).
