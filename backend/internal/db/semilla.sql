-- Datos fijos de la demo: dos empresas y cuatro usuarios (un solicitante
-- y un aprobador por empresa). Se ejecuta en cada arranque.
-- "ON CONFLICT (id) DO NOTHING": si la fila ya existe, no hace nada.
-- Así reiniciar el servidor no duplica ni modifica estos datos.

INSERT INTO empresas (id, nombre) VALUES
    ('alba',  'Alba'),
    ('brisa', 'Brisa')
ON CONFLICT (id) DO NOTHING;

INSERT INTO usuarios (id, empresa_id, nombre, rol) VALUES
    ('alba-solicitante',  'alba',  'Solicitante Alba',  'SOLICITANTE'),
    ('alba-aprobador',    'alba',  'Aprobador Alba',    'APROBADOR'),
    ('brisa-solicitante', 'brisa', 'Solicitante Brisa', 'SOLICITANTE'),
    ('brisa-aprobador',   'brisa', 'Aprobador Brisa',   'APROBADOR')
ON CONFLICT (id) DO NOTHING;
