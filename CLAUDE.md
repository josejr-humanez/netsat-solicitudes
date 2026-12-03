# Proyecto: API de solicitudes de compra (prueba técnica NetSat)

## Contexto
API pequeña para registrar y aprobar solicitudes de compra de dos empresas (Alba y Brisa) que comparten plataforma.
8 usuarios, ~3.000 solicitudes/mes. Dos roles: SOLICITANTE (crea) y APROBADOR (aprueba o rechaza).
Cada empresa ve y gestiona SOLO sus propios registros. Las decisiones tomadas están en `DECISIONES.md`.

Esto es una prueba técnica que yo (el desarrollador) debo sustentar en vivo. Prioridad: que yo entienda cada línea.

## Stack (no cambiar sin preguntar)
- Go 1.22+ con `net/http` de la librería estándar (sin frameworks web)
- SQLite con `modernc.org/sqlite` (sin CGO)
- `github.com/google/uuid` para IDs
- `log/slog` para logs, `testing` + `net/http/httptest` para pruebas
- Documentación: `backend/openapi.yaml`
- Frontend opcional al final: Vue 3 + Vite + TypeScript en `frontend/`

No agregues dependencias nuevas sin preguntarme primero y justificarlo.

## Estructura
```
backend/
  cmd/api/main.go
  internal/config/      variables de entorno
  internal/db/          conexión, schema.sql (go:embed), datos semilla
  internal/auth/        token -> usuario, middleware de identidad y de rol
  internal/solicitudes/ modelo.go, repositorio.go, servicio.go, handler.go
  internal/httpx/       errores JSON uniformes, request_id, logging
  tests/
```
Capas: handler (HTTP) -> servicio (reglas de negocio) -> repositorio (SQL). Ninguna capa salta a otra.

## Reglas de seguridad (NO negociables)
1. La empresa y el rol salen SIEMPRE del usuario autenticado en el servidor. Nunca del cliente.
   Si llega `X-Company-Id` y no coincide con la empresa del usuario -> 403.
2. Toda consulta filtra por `empresa_id` dentro del SQL. Recurso de otra empresa -> 404 (no 403).
3. La autorización por rol se valida en el backend (middleware o función central), nunca solo en el frontend.
4. Nunca registrar el header `Authorization`, tokens ni cuerpos completos en logs. Usar `request_id`.
5. Los tokens se guardan como hash SHA-256 en la BD. Los valores demo van en `.env` (solo `.env.example` en git).
6. Errores 500: detalle solo en el log del servidor; al cliente, mensaje genérico + `request_id`.

## Reglas de negocio
- Estados: PENDIENTE -> APROBADA, PENDIENTE -> RECHAZADA. Nada más. Estados finales no se editan ni eliminan.
- Decisión: `UPDATE ... WHERE id=? AND empresa_id=? AND estado='PENDIENTE'` + insert en historial, en UNA transacción.
  0 filas afectadas -> 404 si no existe/otra empresa, 409 si ya fue decidida. Nunca duplicar historial.
- Rechazo requiere justificación (5–500 caracteres). Aprobación: justificación opcional.
- Monto: entero en COP, > 0 y <= 1.000.000.000. Título 3–120. Descripción 1–2.000.
- Paginación: `limit` por defecto 20, máximo 100; `offset` >= 0. Filtro opcional `estado`.
- El servidor asigna: id (UUID), empresa, creador, estado inicial PENDIENTE y fechas (UTC, ISO 8601).

## Códigos de error
400/422 datos inválidos · 401 identidad no válida · 403 sin permiso · 404 no existe u otra empresa · 409 transición inválida.
Formato único: `{"error":{"code":"FORBIDDEN","message":"...","request_id":"..."}}`

## Forma de trabajar conmigo
- El plan está en `PLAN.md` (fases y tareas). Trabaja UNA fase a la vez, solo cuando te la pida.
- Al terminar una fase: corre la verificación indicada en PLAN.md, marca las tareas con [x] y dime qué quedó.
- No adelantes fases ni generes todo el proyecto de una vez.
- Responde y comenta en español.
- Antes de escribir código, dime en 3–5 líneas qué vas a hacer y por qué.
- Después de escribir código, explícame lo importante de cada archivo como para un desarrollador junior.
- Código simple y legible sobre código ingenioso. Nombres en español para el dominio (solicitud, estado, monto).
- Si ves un riesgo o algo que contradice estas reglas, dímelo antes de continuar.

## Comandos
- Ejecutar: `cd backend && go run ./cmd/api`
- Pruebas: `cd backend && go test ./...`
- Formato: `gofmt -w .` y `go vet ./...`
