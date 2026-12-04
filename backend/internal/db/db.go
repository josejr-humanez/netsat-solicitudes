// Package db abre SQLite, crea las tablas si no existen y carga la semilla.
package db

import (
	"database/sql"
	_ "embed" // habilita la directiva //go:embed
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite" // registra el driver "sqlite" en database/sql
)

//go:embed schema.sql
var esquema string

//go:embed semilla.sql
var semilla string

// Abrir abre (o crea) la base en ruta con el esquema y la semilla aplicados.
// Quien la llama debe cerrarla con Close.
func Abrir(ruta string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
		return nil, fmt.Errorf("crear carpeta de la base de datos: %w", err)
	}

	// Pragmas en la DSN para que apliquen a CADA conexión del pool: llaves
	// foráneas activas, WAL (los lectores no bloquean al escritor) y espera
	// de 5 s si la base está ocupada, en vez de fallar con "database is locked".
	dsn := "file:" + ruta +
		"?_pragma=foreign_keys(1)" +
		"&_pragma=journal_mode(WAL)" +
		"&_pragma=busy_timeout(5000)"

	conexion, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("abrir base de datos: %w", err)
	}

	// Si la base no abre, que falle al arrancar y no en la primera petición.
	if err := conexion.Ping(); err != nil {
		conexion.Close()
		return nil, fmt.Errorf("conectar a la base de datos: %w", err)
	}

	if _, err := conexion.Exec(esquema); err != nil {
		conexion.Close()
		return nil, fmt.Errorf("aplicar esquema: %w", err)
	}

	if _, err := conexion.Exec(semilla); err != nil {
		conexion.Close()
		return nil, fmt.Errorf("cargar datos semilla: %w", err)
	}

	return conexion, nil
}
