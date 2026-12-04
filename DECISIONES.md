# Nota inicial de decisiones — API de solicitudes de compra

**Candidato:** José David Humanez Herrera
**Fecha de redacción:** 3 de diciembre de 2026, antes de iniciar la implementación.
**Estado:** nota previa a la implementación. Si no recibo respuesta, continúo con las decisiones aquí descritas.
---
## 1. Decisiones sobre las notas del solicitante
### N1 — Empresa activa en `X-Company-Id` sin validar pertenencia
| | |
|---|---|
| **Decisión** | **Ajustar.** No acepto el encabezado como fuente de verdad. |
| **Impacto** | Si el backend confía en ese valor, un usuario de Alba podría cambiarlo y consultar o aprobar solicitudes de Brisa. Rompe el aislamiento entre empresas, que es el objetivo principal del negocio. Afecta a ambas empresas y es un riesgo de fuga de información. |
| **Alternativa** | La empresa se obtiene del usuario autenticado, resuelto en el servidor a partir del token. Si el frontend envía `X-Company-Id`, solo se acepta cuando coincide con la empresa del usuario; si no coincide, respondo `403`. Así la pantalla puede seguir enviándolo sin que sea un riesgo, y queda preparado para usuarios multiempresa en el futuro. **Costo:** una comparación adicional por petición, despreciable. |
| **Validación** | Pruebas automatizadas: un usuario de Alba con `X-Company-Id` de Brisa recibe `403`; un usuario de Alba que consulta el ID de una solicitud de Brisa recibe `404`. |
### N2 — Endpoint de aprobación abierto a cualquier usuario autenticado
| | |
|---|---|
| **Decisión** | **Descartar.** |
| **Impacto** | Ocultar el botón en la interfaz no protege nada: cualquiera puede llamar al endpoint directamente (curl, Postman). Un solicitante podría aprobar sus propias compras, lo que anula el control que el proceso busca. |
| **Alternativa** | La autorización por rol se valida en el backend, en un solo lugar (middleware o función de política reutilizable), para no repetir validaciones en cada handler, que era la preocupación de fondo. El frontend puede seguir ocultando el botón como mejora de experiencia. **Costo:** ninguno relevante. |
| **Validación** | Prueba: un solicitante que llama al endpoint de decisión recibe `403` y la solicitud sigue en `PENDIENTE` sin registros nuevos en el historial. |
### N3 — Registrar todos los encabezados (incluido `Authorization`) y cuerpos completos, sin vencimiento
| | |
|---|---|
| **Decisión** | **Ajustar.** La necesidad es válida (que soporte pueda diagnosticar), la solución propuesta no. |
| **Impacto** | Guardar `Authorization` equivale a guardar credenciales: quien acceda a los logs puede suplantar usuarios. Guardar cuerpos completos indefinidamente acumula datos de negocio y personales sin control, en tensión con la Ley 1581 de 2012 (protección de datos). Los logs suelen tener menos controles de acceso que la base de datos. |
| **Alternativa** | Logs estructurados por petición con: `request_id` (devuelto también en la respuesta para que el usuario lo reporte), método, ruta, código de estado, duración, ID de usuario y empresa. `Authorization` y campos sensibles se enmascaran; los cuerpos no se registran por defecto. Retención propuesta: 30 días (a confirmar). Los errores internos se registran con detalle en el servidor, pero al cliente solo se le devuelve un mensaje genérico con el `request_id`. **Costo:** algunos casos requieren correlacionar logs con el historial en base de datos en lugar de tener el cuerpo exacto. |
| **Validación** | Revisión del log generado durante las pruebas: no contiene tokens. Prueba de que una respuesta de error `500` no expone trazas ni detalles internos. |
### N4 — Seis microservicios en Kubernetes desde la primera versión
| | |
|---|---|
| **Decisión** | **Aplazar.** |
| **Impacto** | Con 8 usuarios y unas 3.000 solicitudes al mes (≈100 al día), la carga no lo justifica. Seis servicios implican comunicación en red, consistencia distribuida entre solicitudes, aprobaciones e historial, y operación de un clúster. No cabe en el tiempo de la prueba y entregaría más superficie de fallo con menos calidad en el flujo principal. |
| **Alternativa** | Monolito modular: un solo servicio con módulos internos separados (identidad, solicitudes, decisiones/historial) y límites claros entre ellos. Si en el futuro aparece una razón real (escala, equipos independientes, despliegues separados), los módulos pueden extraerse. Reportes y notificaciones quedan fuera del alcance de esta versión. **Costo:** se escala como una sola unidad; suficiente para el volumen actual. |
| **Validación** | Confirmar con producto si hay una restricción organizacional (por ejemplo, plataforma Kubernetes existente) que yo no conozca. Docker opcional para facilitar la ejecución local. |
---
## 2. Decisiones técnicas iniciales
- **Stack:** Go 1.26 con `net/http` de la librería estándar (rutas por método desde Go 1.22) + SQLite mediante `modernc.org/sqlite` (driver en Go puro, sin CGO). Justificación: Go es el lenguaje con el que trabajo en backend; la librería estándar evita dependencias innecesarias; SQLite es suficiente para ~3.000 solicitudes al mes, persiste en un archivo y simplifica la ejecución local. Documentación con OpenAPI (`openapi.yaml`).
- **Aislamiento:** toda consulta filtra por `empresa_id` del usuario autenticado dentro de la propia consulta SQL, no después. Una solicitud de otra empresa responde `404` (no `403`) para no revelar que el ID existe.
- **Identificadores:** UUID para las solicitudes, para evitar la enumeración de registros.
- **Identidad de demostración:** cuatro tokens ficticios (solicitante y aprobador de Alba y de Brisa) asociados en el servidor a usuario, empresa y rol, cargados desde configuración local (`.env.example` con valores claramente de prueba). Para producción: proveedor de identidad (OIDC), tokens firmados con expiración y gestión de secretos.
- **Decisiones concurrentes:** la transición se hace con un `UPDATE ... WHERE id = ? AND empresa_id = ? AND estado = 'PENDIENTE'` dentro de una transacción junto con la inserción en el historial. Si el `UPDATE` afecta 0 filas, la decisión se rechaza con `409` y no se escribe historial. Así la primera decisión gana y la segunda no reemplaza ni duplica nada.
- **Errores:** `400/422` datos inválidos · `401` identidad no válida · `403` sin permiso · `404` no existe o pertenece a otra empresa · `409` transición inválida. Sin trazas internas en las respuestas.
- **Fechas:** ISO 8601 en UTC.
### Límites propuestos (a confirmar)
| Campo | Regla |
|---|---|
| Título | Obligatorio, 3–120 caracteres |
| Descripción | Obligatoria, 1–2.000 caracteres |
| Monto | Entero en COP, > 0 y ≤ 1.000.000.000 |
| Justificación de rechazo | Obligatoria al rechazar, 5–500 caracteres |
| Paginación | `limit` por defecto 20, máximo 100 |
---
## 3. Dudas para el equipo
1. ¿El límite máximo de monto propuesto es razonable, o existe un tope por empresa o por aprobador?
2. ¿El solicitante debe ver todas las solicitudes de su empresa o solo las propias? (Asumo **todas**, según el enunciado.)
3. ¿Se requiere justificación opcional al aprobar? (Asumo opcional.)
4. ¿Debe existir edición o cancelación de solicitudes `PENDIENTE`? (Asumo que **no** en esta versión.)
5. ¿La retención de logs de 30 días es aceptable para soporte?
Si no recibo respuesta, implemento las suposiciones indicadas entre paréntesis y lo dejo registrado en la versión final de este documento.

---

## 4. Decisiones finales (implementación)

**Estado:** implementado y verificado con pruebas automatizadas (`cd backend && go test ./...`).
La nota inicial (secciones 1 a 3) se redactó antes de programar, como lo muestra el primer commit del repositorio (`ec8e4a9`), pero no se envió por separado a NetSat. Por eso no hubo respuesta y se aplicaron las suposiciones de la sección 3.

### 4.1 Cómo quedaron N1–N4

| Nota | Decisión | Implementación | Prueba que lo valida |
|---|---|---|---|
| **N1** `X-Company-Id` | Ajustar | La empresa sale del usuario resuelto a partir del token (middleware de identidad). `X-Company-Id` solo se acepta si coincide; si no, `403`. Todas las consultas filtran por `empresa_id` dentro del SQL; un recurso de otra empresa responde `404`, con el mismo mensaje que un id inexistente. | `TestXCompanyIdAjeno`, `TestAislamientoEntreEmpresas` |
| **N2** Aprobación abierta | Descartar | Middleware `RequiereRol`, un único punto de control: `POST /solicitudes` solo SOLICITANTE; `POST /solicitudes/{id}/decision` solo APROBADOR. | `TestSolicitanteNoPuedeDecidir`, `TestAprobadorNoPuedeCrear` |
| **N3** Logs completos | Ajustar | Una línea JSON por petición: `request_id`, método, ruta, estado, duración, usuario y empresa. No se registran encabezados (tampoco `Authorization`), query string ni cuerpos. El `request_id` vuelve al cliente en `X-Request-Id` y en cada error. Un `500` responde un mensaje genérico; el detalle queda solo en el log. | `TestLogsSinDatosSensibles`, `TestError500NoExponeDetalles` |
| **N4** Microservicios | Aplazar | Monolito modular: `internal/auth`, `internal/solicitudes`, `internal/httpx`, `internal/db`, con capas handler → servicio → repositorio y sin dependencias cruzadas entre módulos de negocio. | Estructura del código |

### 4.2 Dudas de la sección 3: lo que se implementó

1. **Monto máximo:** 1.000.000.000 COP para todos; no hay tope por empresa ni por aprobador.
2. **Visibilidad:** el solicitante ve **todas** las solicitudes de su empresa.
3. **Justificación al aprobar:** opcional. Si se envía, debe tener de 5 a 500 caracteres, la misma regla que al rechazar.
4. **Edición o cancelación:** no existen en esta versión. Los estados finales no se modifican.
5. **Retención de logs:** la aplicación escribe a la salida estándar. Los 30 días de retención los debe aplicar la plataforma de logs; sigue pendiente de confirmar.

### 4.3 Decisiones tomadas durante la implementación

**Base de datos**
- **Go 1.26:** lo exige la versión actual del driver `modernc.org/sqlite` (v1.64). Con Go 1.21 o más nuevo, el toolchain se descarga automáticamente.
- **SQLite** con `foreign_keys`, WAL y `busy_timeout` de 5 s, aplicados en la cadena de conexión para que valgan en **cada** conexión del pool.
- **Tablas `STRICT`**, con CHECKs de monto, estado, rol y evento.
- **Índice único parcial** `historial(solicitud_id) WHERE evento IN ('APROBADA','RECHAZADA')`: una segunda barrera contra decisiones duplicadas, aunque el código fallara.

**Decisión y concurrencia**
- **Transacción de decisión:** primero el `UPDATE` condicional. Si afecta 0 filas, una consulta distingue `404` (no existe o es de otra empresa) de `409` (ya decidida).
- **Probado con 20 decisiones simultáneas:** gana exactamente una y las demás reciben `409`.
- **El detalle** (solicitud + historial) se lee en una transacción, para que ambos datos correspondan al mismo momento.

**Tokens e identificadores**
- **Tokens:** se leen de `.env` al arrancar y en la base se guarda solo su hash SHA-256 (`usuarios.token_hash`), reemplazando los anteriores en una transacción.
  Basta SHA-256 sin sal porque los tokens son largos y aleatorios, no contraseñas elegidas por personas, y así el hash se busca con un índice.
- **Identificadores:** UUID para las solicitudes, que se exponen en la URL y no deben poder adivinarse. Para empresas y usuarios semilla, identificadores legibles (`alba`, `alba-aprobador`).

**Validación y respuestas**
- **400 contra 422:** `400` si el JSON está mal formado, un tipo de dato es incorrecto o llega un **campo no permitido**; `422` si el JSON es válido pero rompe una regla.
  Los campos desconocidos se rechazan, así que el cliente no puede enviar `empresa_id`, `estado` ni `id`.
- **Paginación:** `limit` fuera de 1–100 u `offset` negativo responden `422`, no se ajustan en silencio. El orden es `creada_en DESC, id DESC`, para paginar sin repetir ni saltar filas.
- **Fechas:** UTC, ISO 8601 con milisegundos y ancho fijo (`2026-12-03T21:00:22.543Z`), para que ordenar el texto sea ordenar por fecha.
- **Respuestas:** `201` con encabezado `Location` al crear. La decisión responde `200` con la solicitud y su historial actualizados.
  Los `404` y `405` de rutas inexistentes también usan el formato JSON único.

**Rutas y documentación**
- **`GET /yo`:** ruta protegida que devuelve el usuario autenticado; le sirve al frontend para saber qué acciones mostrar.
- **`internal/app`:** arma rutas y capas en un solo lugar, compartido por `main.go` y las pruebas.
- **Documentación:** OpenAPI 3.0.3 embebido en el ejecutable (`/openapi.yaml`) y Swagger UI en `/docs`, cargado desde un CDN con versión fija, sin dependencias de Go.
  Se verificó que el servidor responde exactamente lo documentado: 28 casos, 0 diferencias.

**Cierre de seguridad**
- **Recuperación de *panic*:** `httpx.RecuperarPanicos` es el middleware más externo. Con `defer` + `recover()` convierte un *panic*
  en un `500` con el formato único y el `request_id`. El valor del panic y el stack (`debug.Stack()`) quedan solo en el log.
  Sin él, `net/http` corta la conexión y el cliente no recibe respuesta ni `request_id`. Prueba: `TestPanicResponde500Generico`.
- **`ErrorLog` en JSON:** los errores internos de `net/http` (por ejemplo, conexiones cortadas) salen con el mismo logger JSON
  (`slog.NewLogLogger`), no en texto plano.
- **Cuatro encabezados en toda respuesta**, incluidos los errores:
  - `X-Content-Type-Options: nosniff`: el navegador usa el `Content-Type` enviado, sin adivinar;
  - `Cache-Control: no-store`: los datos de cada empresa no quedan en cachés;
  - `X-Frame-Options: DENY`: evita el *clickjacking*;
  - `Referrer-Policy: no-referrer`: no se envía la URL de origen a otros sitios.

  Se verificó en Chrome que Swagger UI (`/docs`) sigue funcionando con los cuatro, incluido "Try it out". Prueba: `TestEncabezadosDeSeguridad`.
- **Sin `Content-Security-Policy`:** una CSP estricta rompería Swagger UI, porque `/docs` usa un `<script>` en línea y carga sus archivos desde unpkg.
  Para agregarla habría que servir Swagger UI desde el propio servidor, con el script en un archivo aparte.
- **Tokens de demostración en `.env.example`:** son ficticios y solo sirven en el entorno local. Están en el repositorio para que los evaluadores
  puedan ejecutar el proyecto sin pedir credenciales, y en la base de datos se guarda solo su hash.
  En producción: proveedor de identidad (OIDC), tokens firmados con vencimiento y secretos en un gestor de secretos, nunca en el repositorio.

### 4.4 Riesgos conocidos y siguientes pasos

- **Tokens fijos de demostración, sin vencimiento.** En producción: OIDC con tokens firmados, vencimiento y rotación.
- **Retención de logs, migraciones versionadas, Docker y límite de peticiones:** pendientes (ver README, "Alcance y pendientes").
- **`go test -race` no se ejecutó** porque en Windows requiere CGO. La concurrencia se probó por resultado.
