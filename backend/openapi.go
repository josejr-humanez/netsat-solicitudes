// Package backend expone archivos de la raíz del módulo que se incluyen
// dentro del ejecutable. Vive aquí (y no en internal/) porque go:embed solo
// puede incluir archivos de la carpeta del paquete o de sus subcarpetas,
// y openapi.yaml está en backend/.
package backend

import _ "embed" // habilita la directiva //go:embed

// OpenAPI es el contenido de openapi.yaml, copiado al ejecutable al compilar.
// Se sirve en GET /openapi.yaml y lo usa la página GET /docs.
//
//go:embed openapi.yaml
var OpenAPI []byte
