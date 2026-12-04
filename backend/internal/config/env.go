package config

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

// marcaBOM: algunos editores de Windows la agregan al inicio del archivo.
var marcaBOM = string(rune(0xFEFF))

// CargarArchivoEnv pasa las líneas CLAVE=valor del archivo al entorno (si existe).
// No sobrescribe variables que ya existan: el entorno real tiene prioridad.
func CargarArchivoEnv(ruta string) error {
	archivo, err := os.Open(ruta)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("abrir %s: %w", ruta, err)
	}
	defer archivo.Close()

	lector := bufio.NewScanner(archivo)
	numeroLinea := 0
	for lector.Scan() {
		numeroLinea++
		linea := strings.TrimSpace(strings.TrimPrefix(lector.Text(), marcaBOM))
		if linea == "" || strings.HasPrefix(linea, "#") {
			continue
		}

		clave, valor, ok := strings.Cut(linea, "=")
		clave = strings.TrimSpace(clave)
		if !ok || clave == "" {
			// El mensaje NO incluye el contenido de la línea: podría ser un token.
			return fmt.Errorf("%s, línea %d: se esperaba CLAVE=valor", ruta, numeroLinea)
		}

		if _, existe := os.LookupEnv(clave); existe {
			continue
		}
		if err := os.Setenv(clave, strings.TrimSpace(valor)); err != nil {
			return fmt.Errorf("%s, línea %d: %w", ruta, numeroLinea, err)
		}
	}
	return lector.Err()
}
