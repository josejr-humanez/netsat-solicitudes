package httpx

import (
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/google/uuid"
)

// RecuperarPanicos es el middleware MÁS externo. Atrapa cualquier panic que
// ocurra dentro de la aplicación (en otro middleware o en un handler) y lo
// convierte en un 500 con el formato único de error.
//
// Sin él, net/http también atrapa el panic, pero corta la conexión: el cliente
// no recibe respuesta ni request_id.
//
// El detalle (valor del panic y stack) va SOLO al log del servidor. El cliente
// recibe el mismo mensaje genérico que en cualquier otro error 500.
func RecuperarPanicos(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			valor := recover()
			if valor == nil {
				return // no hubo panic: la petición terminó normal
			}

			// Este middleware está POR FUERA de RegistrarPeticiones, así que el
			// request_id no está en r.Context(). Pero RegistrarPeticiones ya lo
			// escribió en el encabezado X-Request-Id de esta misma respuesta.
			requestID := w.Header().Get("X-Request-Id")
			if requestID == "" {
				// El panic ocurrió antes de generarlo: se crea uno para poder rastrearlo.
				requestID = uuid.NewString()
				w.Header().Set("X-Request-Id", requestID)
			}

			slog.Error("panic recuperado",
				"request_id", requestID,
				"metodo", r.Method,
				"ruta", r.URL.Path,
				"panic", fmt.Sprint(valor),
				"stack", string(debug.Stack()),
			)

			EscribirJSON(w, http.StatusInternalServerError, respuestaError{
				Error: detalleError{
					Codigo:    CodigoErrorInterno,
					Mensaje:   mensajeErrorInterno,
					RequestID: requestID,
				},
			})
		}()

		siguiente.ServeHTTP(w, r)
	})
}
