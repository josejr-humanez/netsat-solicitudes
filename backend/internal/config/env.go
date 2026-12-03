package config

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

// marcaBOM es el carácter invisible U+FEFF que algunos editores de Windows
// agregan al inicio de los archivos de texto. Si no se quita, la primera
// variable del archivo quedaría con un nombre "raro" y no se encontraría.
var marcaBOM = string(rune(0xFEFF))

// CargarArchivoEnv lee un archivo con líneas CLAVE=valor y las agrega a las
// variables de entorno del proceso. Si el archivo no existe, no hace nada.
//
// Una variable que YA existe en el entorno no se sobrescribe: el entorno real
// (por ejemplo, el de Docker o el de la terminal) tiene prioridad sobre el archivo.
//
// Formato: una variable por línea; se ignoran las líneas vacías y las que
// empiezan con #. No se admiten comillas ni comentarios al final de la línea.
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
