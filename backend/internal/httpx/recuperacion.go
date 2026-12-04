package httpx

import (
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/google/uuid"
)

// RecuperarPanicos (el más externo) convierte un panic en un 500 genérico con
// request_id; el valor y el stack van SOLO al log. Sin él, se corta la conexión.
func RecuperarPanicos(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			valor := recover()
			if valor == nil {
				return // no hubo panic: la petición terminó normal
			}

			// Va por fuera de RegistrarPeticiones: el request_id no está en el
			// contexto, pero ya quedó en el encabezado X-Request-Id.
			requestID := w.Header().Get("X-Request-Id")
			if requestID == "" {
				// El panic ocurrió antes de generarlo: se crea uno.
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
