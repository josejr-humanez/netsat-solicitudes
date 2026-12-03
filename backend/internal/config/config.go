// Package config lee la configuración de la aplicación desde variables de entorno.
package config

import (
	"fmt"
	"os"
)

// Config agrupa los valores que el servidor necesita para arrancar.
type Config struct {
	Puerto string // puerto HTTP donde escucha el servidor (variable PORT)
	RutaBD string // ruta del archivo SQLite (variable DB_PATH)

	// Tokens de demo: usuario_id -> token en claro. Solo viven en memoria;
	// a la base de datos va únicamente su hash SHA-256. Nunca se registran en logs.
	Tokens map[string]string
}

// tokensDemo asocia cada usuario semilla con la variable de entorno de su token.
// Es una lista (no un mapa) para que el orden sea siempre el mismo.
var tokensDemo = []struct {
	usuarioID string
	variable  string
}{
	{"alba-solicitante", "TOKEN_ALBA_SOLICITANTE"},
	{"alba-aprobador", "TOKEN_ALBA_APROBADOR"},
	{"brisa-solicitante", "TOKEN_BRISA_SOLICITANTE"},
	{"brisa-aprobador", "TOKEN_BRISA_APROBADOR"},
}

// Cargar lee las variables de entorno. PORT y DB_PATH tienen valor por
// defecto; los tokens son obligatorios y, si falta alguno, devuelve error.
func Cargar() (Config, error) {
	cfg := Config{
		Puerto: leerVariable("PORT", "8080"),
		RutaBD: leerVariable("DB_PATH", "./data/solicitudes.db"),
		Tokens: make(map[string]string, len(tokensDemo)),
	}

	for _, t := range tokensDemo {
		token := os.Getenv(t.variable)
		if token == "" {
			return Config{}, fmt.Errorf("falta la variable %s (copia .env.example como .env)", t.variable)
		}
		cfg.Tokens[t.usuarioID] = token
	}

	return cfg, nil
}

// leerVariable devuelve el valor de la variable de entorno indicada,
// o porDefecto si no existe o está vacía.
func leerVariable(nombre, porDefecto string) string {
	if valor := os.Getenv(nombre); valor != "" {
		return valor
	}
	return porDefecto
}
