// Package db abre la base de datos SQLite y la deja lista para usar:
// crea las tablas si no existen y carga los datos semilla.
package db

import (
	"database/sql"
	_ "embed" // habilita la directiva //go:embed
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite" // registra el driver "sqlite" en database/sql
)

// go:embed copia el contenido del archivo dentro del ejecutable al compilar.
// Así el binario no depende de encontrar los .sql en disco al ejecutarse.

//go:embed schema.sql
var esquema string

//go:embed semilla.sql
var semilla string

// Abrir abre (o crea) la base de datos en ruta, aplica el esquema y la semilla,
// y devuelve la conexión lista para usar. Quien la llama debe cerrarla con Close.
func Abrir(ruta string) (*sql.DB, error) {
	// SQLite crea el archivo, pero no la carpeta que lo contiene.
	if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
		return nil, fmt.Errorf("crear carpeta de la base de datos: %w", err)
	}

	// Los _pragma de la cadena de conexión se aplican a CADA conexión nueva.
	// Importa porque database/sql mantiene un pool de varias conexiones, y
	// foreign_keys y busy_timeout son ajustes por conexión, no de la base.
	//   foreign_keys(1):    SQLite NO valida las llaves foráneas si no se activa.
	//   journal_mode(WAL):  los lectores no bloquean al escritor ni al revés.
	//   busy_timeout(5000): si la base está ocupada escribiendo, espera hasta
	//                       5 s en lugar de fallar de inmediato con "database is locked".
	dsn := "file:" + ruta +
		"?_pragma=foreign_keys(1)" +
		"&_pragma=journal_mode(WAL)" +
		"&_pragma=busy_timeout(5000)"

	// sql.Open no se conecta todavía: solo prepara el pool.
	conexion, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("abrir base de datos: %w", err)
	}

	// Ping fuerza la primera conexión real: si el archivo no se puede
	// abrir o crear, el error aparece aquí y no en la primera petición.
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
