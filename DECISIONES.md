# Nota inicial de decisiones — API de solicitudes de compra

**Candidato:** José David Humanez Herrera
**Fecha:** [fecha de envío]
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

- **Stack:** Go [versión, ver `go version`] con `net/http` de la librería estándar (rutas por método desde Go 1.22) + SQLite mediante `modernc.org/sqlite` (driver en Go puro, sin CGO). Justificación: Go es el lenguaje con el que trabajo en backend; la librería estándar evita dependencias innecesarias; SQLite es suficiente para ~3.000 solicitudes al mes, persiste en un archivo y simplifica la ejecución local. Documentación con OpenAPI (`openapi.yaml`).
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
