// Package config lee la configuración de la aplicación desde variables de entorno.
package config

import "os"

// Config agrupa los valores que el servidor necesita para arrancar.
type Config struct {
	Puerto string // puerto HTTP donde escucha el servidor (variable PORT)
	RutaBD string // ruta del archivo SQLite (variable DB_PATH); se usa desde la Fase 2
}

// Cargar lee las variables de entorno y usa un valor por defecto
// cuando alguna no está definida.
func Cargar() Config {
	return Config{
		Puerto: leerVariable("PORT", "8080"),
		RutaBD: leerVariable("DB_PATH", "./data/solicitudes.db"),
	}
}

// leerVariable devuelve el valor de la variable de entorno indicada,
// o porDefecto si no existe o está vacía.
func leerVariable(nombre, porDefecto string) string {
	if valor := os.Getenv(nombre); valor != "" {
		return valor
	}
	return porDefecto
}
