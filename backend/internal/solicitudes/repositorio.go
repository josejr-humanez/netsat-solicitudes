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

// Crear guarda la solicitud y su evento CREADA en UNA transacción:
// o quedan las dos cosas guardadas, o ninguna.
func (r *Repositorio) Crear(ctx context.Context, s Solicitud) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("iniciar transacción: %w", err)
	}
	// Si algo falla antes del Commit, se deshace todo. Después del Commit no tiene efecto.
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

// Listar devuelve una página de solicitudes de UNA empresa, de la más nueva
// a la más antigua, y el total que cumple el filtro (para paginar).
//
// La consulta es siempre la misma: los valores van como parámetros (?), nunca
// pegados al texto del SQL, así que no hay forma de inyectar SQL.
func (r *Repositorio) Listar(ctx context.Context, empresaID string, f Filtro) ([]Solicitud, int, error) {
	// El filtro de estado es opcional gracias a "(? = '' OR estado = ?)":
	// si estado llega vacío, la primera parte es verdadera y no se filtra;
	// si llega un estado, solo pasan las solicitudes con ese estado.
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
	// filas.Err() informa errores ocurridos DURANTE el recorrido.
	if err := filas.Err(); err != nil {
		return nil, 0, fmt.Errorf("recorrer solicitudes: %w", err)
	}

	return lista, total, nil
}

// Obtener devuelve una solicitud de la empresa indicada, con su historial.
// Si no existe o es de otra empresa devuelve ErrNoEncontrada (el handler responde 404).
//
// Las dos consultas van en una transacción para que vean la misma "foto" de la
// base: si justo en medio alguien decide, no se mezclan datos de antes y de después.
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

	// El historial también filtra por empresa (con JOIN a solicitudes),
	// aunque ya sepamos que la solicitud es de esta empresa: la regla es que
	// TODA consulta lleve empresa_id.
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
		// Justificacion es *string: si en la base es NULL, queda nil.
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

// Decidir aprueba o rechaza una solicitud. Todo ocurre en UNA transacción:
//
//  1. UPDATE condicional: solo cambia la fila si es de esa empresa Y sigue PENDIENTE.
//  2. Si no cambió ninguna fila, averigua por qué: no existe u otra empresa
//     (ErrNoEncontrada -> 404) o ya fue decidida (ErrYaDecidida -> 409).
//  3. Si cambió, inserta el evento de decisión en el historial.
//
// Si dos aprobadores deciden al mismo tiempo, SQLite deja escribir a uno solo
// por vez: el segundo espera (busy_timeout) y, cuando le toca, la solicitud ya
// no está PENDIENTE, así que su UPDATE afecta 0 filas y recibe 409.
// Gana la primera decisión y el historial nunca se duplica.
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
