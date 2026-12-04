package solicitudes

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Repositorio contiene el SQL de solicitudes e historial.
// Regla: TODA consulta filtra por empresa_id dentro del propio SQL.
type Repositorio struct {
	db *sql.DB
}

func NuevoRepositorio(db *sql.DB) *Repositorio {
	return &Repositorio{db: db}
}

// Crear guarda la solicitud y su evento CREADA en UNA transacción (todo o nada).
func (r *Repositorio) Crear(ctx context.Context, s Solicitud) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("iniciar transacción: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO solicitudes
			(id, empresa_id, creador_id, titulo, descripcion, monto, estado, creada_en, actualizada_en)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		s.ID, s.EmpresaID, s.CreadorID, s.Titulo, s.Descripcion, s.Monto, s.Estado, s.CreadaEn, s.ActualizadaEn,
	)
	if err != nil {
		return fmt.Errorf("insertar solicitud: %w", err)
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO historial (solicitud_id, usuario_id, evento, justificacion, creado_en)
		VALUES (?, ?, ?, NULL, ?)`,
		s.ID, s.CreadorID, EventoCreada, s.CreadaEn,
	)
	if err != nil {
		return fmt.Errorf("insertar evento CREADA: %w", err)
	}

	return tx.Commit()
}

// Listar devuelve una página de UNA empresa (más nuevas primero) y el total del filtro.
// Los valores van como parámetros (?), nunca pegados al SQL: no hay inyección.
func (r *Repositorio) Listar(ctx context.Context, empresaID string, f Filtro) ([]Solicitud, int, error) {
	// "(? = '' OR estado = ?)": con estado vacío no filtra; si no, filtra por ese estado.
	var total int
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM solicitudes
		WHERE empresa_id = ? AND (? = '' OR estado = ?)`,
		empresaID, f.Estado, f.Estado,
	).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("contar solicitudes: %w", err)
	}

	filas, err := r.db.QueryContext(ctx, `
		SELECT id, empresa_id, creador_id, titulo, descripcion, monto, estado, creada_en, actualizada_en
		FROM solicitudes
		WHERE empresa_id = ? AND (? = '' OR estado = ?)
		ORDER BY creada_en DESC, id DESC
		LIMIT ? OFFSET ?`,
		empresaID, f.Estado, f.Estado, f.Limite, f.Desde,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("listar solicitudes: %w", err)
	}
	defer filas.Close()

	// Lista vacía (no nil) para que el JSON sea [] y no null.
	lista := []Solicitud{}
	for filas.Next() {
		var s Solicitud
		if err := filas.Scan(&s.ID, &s.EmpresaID, &s.CreadorID, &s.Titulo, &s.Descripcion,
			&s.Monto, &s.Estado, &s.CreadaEn, &s.ActualizadaEn); err != nil {
			return nil, 0, fmt.Errorf("leer solicitud: %w", err)
		}
		lista = append(lista, s)
	}
	if err := filas.Err(); err != nil {
		return nil, 0, fmt.Errorf("recorrer solicitudes: %w", err)
	}

	return lista, total, nil
}

// Obtener: solicitud + historial, o ErrNoEncontrada (404) si no existe o es de otra empresa.
// Una sola transacción: las dos consultas ven la misma "foto" aunque alguien decida en medio.
func (r *Repositorio) Obtener(ctx context.Context, empresaID, id string) (DetalleSolicitud, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return DetalleSolicitud{}, fmt.Errorf("iniciar transacción: %w", err)
	}
	defer tx.Rollback()

	var d DetalleSolicitud
	err = tx.QueryRowContext(ctx, `
		SELECT id, empresa_id, creador_id, titulo, descripcion, monto, estado, creada_en, actualizada_en
		FROM solicitudes
		WHERE id = ? AND empresa_id = ?`,
		id, empresaID,
	).Scan(&d.ID, &d.EmpresaID, &d.CreadorID, &d.Titulo, &d.Descripcion,
		&d.Monto, &d.Estado, &d.CreadaEn, &d.ActualizadaEn)
	if errors.Is(err, sql.ErrNoRows) {
		return DetalleSolicitud{}, ErrNoEncontrada
	}
	if err != nil {
		return DetalleSolicitud{}, fmt.Errorf("obtener solicitud: %w", err)
	}

	// El historial también filtra por empresa (JOIN): TODA consulta lleva empresa_id.
	filas, err := tx.QueryContext(ctx, `
		SELECT h.evento, h.usuario_id, h.justificacion, h.creado_en
		FROM historial h
		JOIN solicitudes s ON s.id = h.solicitud_id
		WHERE h.solicitud_id = ? AND s.empresa_id = ?
		ORDER BY h.id`,
		id, empresaID,
	)
	if err != nil {
		return DetalleSolicitud{}, fmt.Errorf("obtener historial: %w", err)
	}
	defer filas.Close()

	d.Historial = []Evento{}
	for filas.Next() {
		var e Evento
		if err := filas.Scan(&e.Evento, &e.UsuarioID, &e.Justificacion, &e.CreadoEn); err != nil {
			return DetalleSolicitud{}, fmt.Errorf("leer evento: %w", err)
		}
		d.Historial = append(d.Historial, e)
	}
	if err := filas.Err(); err != nil {
		return DetalleSolicitud{}, fmt.Errorf("recorrer historial: %w", err)
	}

	return d, tx.Commit()
}

// Decidir aprueba o rechaza en UNA transacción:
//
//  1. UPDATE condicional: solo cambia la fila si es de esa empresa Y sigue PENDIENTE.
//  2. 0 filas: no existe u otra empresa (404) o ya fue decidida (409).
//  3. Si cambió, inserta el evento en el historial.
//
// Con dos aprobadores a la vez, SQLite escribe de a uno: el segundo espera
// (busy_timeout), su UPDATE afecta 0 filas y recibe 409. Nunca se duplica el historial.
func (r *Repositorio) Decidir(ctx context.Context, d decision) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("iniciar transacción: %w", err)
	}
	defer tx.Rollback()

	resultado, err := tx.ExecContext(ctx, `
		UPDATE solicitudes
		SET estado = ?, actualizada_en = ?
		WHERE id = ? AND empresa_id = ? AND estado = 'PENDIENTE'`,
		d.nuevoEstado, d.fecha, d.solicitudID, d.empresaID,
	)
	if err != nil {
		return fmt.Errorf("actualizar estado: %w", err)
	}
	filas, err := resultado.RowsAffected()
	if err != nil {
		return fmt.Errorf("actualizar estado: %w", err)
	}

	if filas == 0 {
		// Nada cambió. ¿La solicitud existe en esta empresa?
		var estado string
		err := tx.QueryRowContext(ctx,
			`SELECT estado FROM solicitudes WHERE id = ? AND empresa_id = ?`,
			d.solicitudID, d.empresaID,
		).Scan(&estado)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNoEncontrada
		}
		if err != nil {
			return fmt.Errorf("consultar estado: %w", err)
		}
		// Existe pero no estaba PENDIENTE: ya fue decidida.
		return ErrYaDecidida
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO historial (solicitud_id, usuario_id, evento, justificacion, creado_en)
		VALUES (?, ?, ?, ?, ?)`,
		d.solicitudID, d.usuarioID, d.evento, d.justificacion, d.fecha,
	)
	if err != nil {
		return fmt.Errorf("insertar evento de decisión: %w", err)
	}

	return tx.Commit()
}
