// Package backend incluye openapi.yaml en el ejecutable. Está en la raíz del
// módulo porque go:embed solo alcanza la carpeta del paquete y sus subcarpetas.
package backend

import _ "embed" // habilita la directiva //go:embed

// OpenAPI es openapi.yaml; se sirve en GET /openapi.yaml y lo usa GET /docs.
//
//go:embed openapi.yaml
var OpenAPI []byte
