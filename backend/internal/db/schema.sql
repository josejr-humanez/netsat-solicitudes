-- Esquema de la base de datos. Se ejecuta en cada arranque:
-- "IF NOT EXISTS" hace que solo cree lo que falta y nunca borre datos.
-- STRICT obliga a respetar el tipo de cada columna (sin STRICT, SQLite
-- aceptaría por ejemplo el texto 'abc' en una columna INTEGER).

CREATE TABLE IF NOT EXISTS empresas (
    id     TEXT PRIMARY KEY,
    nombre TEXT NOT NULL UNIQUE
) STRICT;

CREATE TABLE IF NOT EXISTS usuarios (
    id         TEXT PRIMARY KEY,
    empresa_id TEXT NOT NULL REFERENCES empresas (id),
    nombre     TEXT NOT NULL,
    rol        TEXT NOT NULL CHECK (rol IN ('SOLICITANTE', 'APROBADOR')),
    -- Hash SHA-256 del token del usuario. Nunca se guarda el token en claro.
    -- Queda vacío (NULL) hasta la Fase 3, cuando se carga desde .env.
    token_hash TEXT UNIQUE
) STRICT;

CREATE TABLE IF NOT EXISTS solicitudes (
    id             TEXT PRIMARY KEY, -- UUID asignado por el servidor
    empresa_id     TEXT NOT NULL REFERENCES empresas (id),
    creador_id     TEXT NOT NULL REFERENCES usuarios (id),
    titulo         TEXT NOT NULL,
    descripcion    TEXT NOT NULL,
    monto          INTEGER NOT NULL CHECK (monto > 0), -- pesos colombianos, sin decimales
    estado         TEXT NOT NULL DEFAULT 'PENDIENTE'
                   CHECK (estado IN ('PENDIENTE', 'APROBADA', 'RECHAZADA')),
    creada_en      TEXT NOT NULL, -- fecha UTC en formato ISO 8601
    actualizada_en TEXT NOT NULL
) STRICT;

-- El listado siempre filtra por empresa y ordena por fecha:
-- este índice permite hacerlo sin recorrer toda la tabla.
CREATE INDEX IF NOT EXISTS idx_solicitudes_empresa_fecha
    ON solicitudes (empresa_id, creada_en);

CREATE TABLE IF NOT EXISTS historial (
    id            INTEGER PRIMARY KEY, -- autoincremental: da el orden de los eventos
    solicitud_id  TEXT NOT NULL REFERENCES solicitudes (id),
    usuario_id    TEXT NOT NULL REFERENCES usuarios (id),
    evento        TEXT NOT NULL CHECK (evento IN ('CREADA', 'APROBADA', 'RECHAZADA')),
    justificacion TEXT,
    creado_en     TEXT NOT NULL
) STRICT;

CREATE INDEX IF NOT EXISTS idx_historial_solicitud
    ON historial (solicitud_id);

-- Índice único PARCIAL: solo aplica a las filas de decisión.
-- Una solicitud puede tener un evento CREADA, pero como máximo UNA decisión
-- (APROBADA o RECHAZADA). Es la última barrera contra un historial duplicado,
-- incluso si el código tuviera un error.
CREATE UNIQUE INDEX IF NOT EXISTS uq_historial_una_decision
    ON historial (solicitud_id)
    WHERE evento IN ('APROBADA', 'RECHAZADA');
