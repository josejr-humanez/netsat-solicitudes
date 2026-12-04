package httpx

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
)

// datosPeticion va en el contexto como puntero: así el middleware de identidad
// anota el usuario y la línea de log final (escrita aquí) lo incluye.
type datosPeticion struct {
	requestID string
	usuarioID string
	empresaID string
}

type claveDatos struct{}

// RequestID devuelve el identificador de la petición actual ("" si no hay).
func RequestID(ctx context.Context) string {
	if datos, ok := ctx.Value(claveDatos{}).(*datosPeticion); ok {
		return datos.requestID
	}
	return ""
}

// AnotarUsuario registra quién hace la petición para que aparezca en el log.
func AnotarUsuario(ctx context.Context, usuarioID, empresaID string) {
	if datos, ok := ctx.Value(claveDatos{}).(*datosPeticion); ok {
		datos.usuarioID = usuarioID
		datos.empresaID = empresaID
	}
}

// RegistrarPeticiones genera el request_id (también en X-Request-Id) y escribe UNA
// línea de log por petición. Nunca registra encabezados, query string ni cuerpos.
func RegistrarPeticiones(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		datos := &datosPeticion{requestID: uuid.NewString()}
		w.Header().Set("X-Request-Id", datos.requestID)

		respuesta := &respuestaConEstado{ResponseWriter: w, estado: http.StatusOK}
		ctx := context.WithValue(r.Context(), claveDatos{}, datos)
		siguiente.ServeHTTP(respuesta, r.WithContext(ctx))

		slog.Info("petición",
			"request_id", datos.requestID,
			"metodo", r.Method,
			"ruta", r.URL.Path,
			"estado", respuesta.estado,
			"duracion_ms", float64(time.Since(inicio).Microseconds())/1000,
			"usuario_id", datos.usuarioID,
			"empresa_id", datos.empresaID,
		)
	})
}

// respuestaConEstado recuerda el código de estado para el log.
type respuestaConEstado struct {
	http.ResponseWriter
	estado int
}

func (r *respuestaConEstado) WriteHeader(estado int) {
	r.estado = estado
	r.ResponseWriter.WriteHeader(estado)
}
