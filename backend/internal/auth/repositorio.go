package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// ErrNoEncontrado indica que ningún usuario tiene ese hash de token.
var ErrNoEncontrado = errors.New("usuario no encontrado")

// Repositorio contiene el SQL de la tabla usuarios.
// Solo trabaja con hashes: nunca recibe ni guarda un token en claro.
type Repositorio struct {
	db *sql.DB
}

func NuevoRepositorio(db *sql.DB) *Repositorio {
	return &Repositorio{db: db}
}

// BuscarPorTokenHash es la única consulta sin empresa_id: es la que descubre
// a qué empresa pertenece quien hace la petición.
func (r *Repositorio) BuscarPorTokenHash(ctx context.Context, hash string) (Usuario, error) {
	var u Usuario
	err := r.db.QueryRowContext(ctx,
		`SELECT id, empresa_id, nombre, rol FROM usuarios WHERE token_hash = ?`,
		hash,
	).Scan(&u.ID, &u.EmpresaID, &u.Nombre, &u.Rol)
	if errors.Is(err, sql.ErrNoRows) {
		return Usuario{}, ErrNoEncontrado
	}
	if err != nil {
		return Usuario{}, fmt.Errorf("buscar usuario por token: %w", err)
	}
	return u, nil
}

// ReemplazarTokenHashes cambia todos los hashes en UNA transacción (todos o ninguno).
func (r *Repositorio) ReemplazarTokenHashes(ctx context.Context, hashes map[string]string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("iniciar transacción: %w", err)
	}
	defer tx.Rollback()

	// Primero se borran todos: un token quitado de .env deja de servir y no hay
	// choques de UNIQUE si dos usuarios intercambian tokens.
	if _, err := tx.ExecContext(ctx, `UPDATE usuarios SET token_hash = NULL`); err != nil {
		return fmt.Errorf("borrar hashes anteriores: %w", err)
	}

	for usuarioID, hash := range hashes {
		resultado, err := tx.ExecContext(ctx,
			`UPDATE usuarios SET token_hash = ? WHERE id = ?`, hash, usuarioID)
		if err != nil {
			return fmt.Errorf("guardar hash del usuario %s: %w", usuarioID, err)
		}
		filas, err := resultado.RowsAffected()
		if err != nil {
			return fmt.Errorf("guardar hash del usuario %s: %w", usuarioID, err)
		}
		if filas != 1 {
			return fmt.Errorf("el usuario %s no existe en la base de datos", usuarioID)
		}
	}

	return tx.Commit()
}
