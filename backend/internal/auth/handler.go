package auth

import (
	"errors"
	"net/http"

	"github.com/josejr-humanez/netsat-solicitudes/backend/internal/httpx"
)

// ManejarYo responde los datos del usuario autenticado (GET /yo).
// Le sirve al frontend para saber quién inició sesión y qué acciones mostrar.
func ManejarYo(w http.ResponseWriter, r *http.Request) {
	usuario, ok := UsuarioDesde(r.Context())
	if !ok {
		// Solo pasa si la ruta se registró sin el middleware: es un error del programa.
		httpx.ErrorInterno(w, r, errors.New("GET /yo sin middleware de identidad"))
		return
	}
	httpx.EscribirJSON(w, http.StatusOK, usuario)
}
