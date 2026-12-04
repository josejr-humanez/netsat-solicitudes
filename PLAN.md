# Plan de trabajo — API de solicitudes de compra

Regla: una fase a la vez. Al terminar cada fase: probar, marcar tareas, commit y push.
Criterio de "fase terminada": todas sus tareas marcadas y su verificación pasa.

---

## Fase 0 — Preparación ✅
- [x] Nota inicial de decisiones (DECISIONES.md) — N1 a N4, decisiones técnicas, dudas
- [x] Repositorio local y en GitHub, .gitignore, .gitattributes
- [x] CLAUDE.md con contexto y reglas para Claude Code
- [x] Nota inicial a NetSat: **no se envió**; se aplicaron las suposiciones de la sección 3 de DECISIONES.md

## Fase 1 — Esqueleto del servidor ✅
- [x] Módulo Go en `backend/`
- [x] `internal/config`: PORT y DB_PATH desde entorno, con valores por defecto
- [x] `cmd/api/main.go`: servidor `net/http` con timeouts y apagado ordenado
- [x] `GET /health` → `{"status":"ok"}`

**Verificación:** `curl.exe http://localhost:8080/health` responde 200; `POST /health` responde 405.

## Fase 2 — Base de datos ✅
- [x] Driver `modernc.org/sqlite`; conexión con WAL, foreign_keys y busy_timeout
- [x] `schema.sql` embebido (`go:embed`): empresas, usuarios, solicitudes, historial
- [x] CHECKs: monto > 0, estado válido; índice único para una sola decisión por solicitud
- [x] Datos semilla: Alba, Brisa y los 4 usuarios demo

**Verificación:** al arrancar se crea `data/solicitudes.db`; reiniciar no duplica datos.

## Fase 3 — Identidad y errores ✅
- [x] `.env.example` con los 4 tokens demo; los tokens se guardan como hash SHA-256
- [x] Middleware de identidad: `Authorization: Bearer` → usuario, empresa y rol en el contexto
- [x] Validación de `X-Company-Id` (si llega y no coincide → 403)
- [x] `internal/httpx`: formato único de error, `request_id`, log sin datos sensibles

**Verificación:** sin token → 401; token inválido → 401; `X-Company-Id` ajeno → 403.

## Fase 4 — Crear y listar ✅
- [x] `POST /solicitudes` (solo solicitante): validaciones de título, descripción y monto
- [x] `GET /solicitudes`: filtro `estado`, `limit` (por defecto 20, máx. 100), `offset`
- [x] Todo filtrado por `empresa_id` del usuario autenticado
- [x] Evento CREADA en el historial al crear

**Verificación:** crear devuelve 201; monto 0 → 422; aprobador intenta crear → 403; Brisa no ve las de Alba.

## Fase 5 — Detalle y decisión ✅
- [x] `GET /solicitudes/{id}` con historial; de otra empresa → 404
- [x] `POST /solicitudes/{id}/decision` (solo aprobador): APROBAR o RECHAZAR
- [x] Rechazo exige justificación (5–500)
- [x] UPDATE condicional + historial en una transacción; ya decidida → 409

**Verificación:** solicitante decide → 403; segunda decisión → 409 sin historial duplicado.

## Fase 6 — Pruebas automatizadas ✅
- [x] Crear y aprobar; rechazar con justificación y conservar historial
- [x] Monto inválido; rechazo sin justificación; sin identidad válida
- [x] Solicitante no aprueba; aislamiento entre empresas (alterando id y X-Company-Id)
- [x] Segunda decisión rechazada; persistencia al reiniciar (automatizada en `TestPersistenciaAlReiniciar`; pasos manuales irán en el README)

**Verificación:** `go test ./...` en verde.

## Fase 7 — Documentación y entrega ✅
- [x] `openapi.yaml` + `/docs`
- [x] README: requisitos, ejecución, pruebas, ejemplos, tiempo invertido, alcance y pendientes
- [x] DECISIONES.md: sección de decisiones finales
- [x] USO_IA.md completo con un ejemplo concreto
- [x] Revisión final: ningún secreto en el repo, `gofmt`, `go vet`
- [x] Completar los campos pendientes de README.md, DECISIONES.md y USO_IA.md (tiempo invertido, nota a NetSat, herramientas previas)

## Fase 8 — Frontend (opcional, solo si sobra tiempo) ✅
- [x] Vue 3 + Vite + TypeScript consumiendo la API real

---

## Registro de tiempo
| Fecha | Inicio | Fin | Fases |
|---|---|---|---|
| 03/12 | 12:17 | 12:41 | Nota inicial de decisiones y Fase 0 |
| 03/12 | 12:41 | 16:29 | Fases 1–7 (núcleo obligatorio: 4 h 12 min en total) |
| 04/12 | — | — | Fase 8 (frontend opcional) y ajustes de cierre, en otra sesión, sin cronometrar |
