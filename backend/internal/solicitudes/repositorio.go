package solicitudes

import (
	"context"
	"database/sql"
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
