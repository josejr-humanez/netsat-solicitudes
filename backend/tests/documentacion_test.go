package tests

import (
	"net/http"
	"strings"
	"testing"
)

// La documentación es pública y se sirve desde el propio ejecutable.
func TestDocumentacionPublica(t *testing.T) {
	e := nuevoEntorno(t)

	r := e.pedir(t, http.MethodGet, "/openapi.yaml", "", "")
	esperarEstado(t, r, http.StatusOK)
	if !strings.HasPrefix(r.encabezados.Get("Content-Type"), "application/yaml") {
		t.Errorf("Content-Type de /openapi.yaml = %q", r.encabezados.Get("Content-Type"))
	}
	if !strings.HasPrefix(r.cuerpo, "openapi: 3") {
		t.Errorf("/openapi.yaml no parece una especificación OpenAPI 3")
	}
	// Cada ruta de la API aparece documentada.
	for _, ruta := range []string{"/health:", "/yo:", "/solicitudes:", "/solicitudes/{id}:", "/solicitudes/{id}/decision:"} {
		if !strings.Contains(r.cuerpo, "\n  "+ruta) {
			t.Errorf("la ruta %s no está en openapi.yaml", ruta)
		}
	}

	r = e.pedir(t, http.MethodGet, "/docs", "", "")
	esperarEstado(t, r, http.StatusOK)
	if !strings.Contains(r.cuerpo, "/openapi.yaml") {
		t.Errorf("/docs no carga /openapi.yaml")
	}

	esperarError(t, e.pedir(t, http.MethodPost, "/docs", "", ""), http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED")
}
