package app

import (
	"net/http"

	"github.com/josejr-humanez/netsat-solicitudes/backend"
)

// manejarOpenAPI sirve la especificación OpenAPI (pública).
func manejarOpenAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	_, _ = w.Write(backend.OpenAPI)
}

// manejarDocs sirve una página con Swagger UI que lee /openapi.yaml y permite
// probar la API desde el navegador (botón "Authorize" para poner el token).
// Swagger UI se carga desde un CDN con versión fija: no agrega dependencias
// de Go, pero la página necesita internet para verse.
func manejarDocs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(paginaDocs))
}

const paginaDocs = `<!doctype html>
<html lang="es">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>API de solicitudes de compra</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5.17.14/swagger-ui.css">
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5.17.14/swagger-ui-bundle.js"></script>
  <script>
    window.ui = SwaggerUIBundle({ url: "/openapi.yaml", dom_id: "#swagger-ui" });
  </script>
</body>
</html>
`
