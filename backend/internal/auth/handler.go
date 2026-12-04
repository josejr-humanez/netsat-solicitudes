package auth

import (
	"errors"
	"net/http"

	"github.com/josejr-humanez/netsat-solicitudes/backend/internal/httpx"
)

// ManejarYo responde el usuario autenticado (GET /yo): con él, el frontend sabe qué mostrar.
func ManejarYo(w http.ResponseWriter, r *http.Request) {
	usuario, ok := UsuarioDesde(r.Context())
	if !ok {
		// Solo pasa si la ruta se registró sin el middleware (error del programa).
		httpx.ErrorInterno(w, r, errors.New("GET /yo sin middleware de identidad"))
		return
	}
	httpx.EscribirJSON(w, http.StatusOK, usuario)
}
