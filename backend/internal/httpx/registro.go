package httpx

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
)

// datosPeticion viaja con cada petición dentro del contexto.
// Es un puntero para que una capa interna (el middleware de identidad)
// pueda anotar el usuario y el log final, que se escribe aquí, lo vea.
type datosPeticion struct {
	requestID string
	usuarioID string
	empresaID string
}

// claveDatos es la llave para guardar datosPeticion en el contexto.
// Un tipo propio y no exportado evita choques con llaves de otros paquetes.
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

// RegistrarPeticiones es el middleware más interno (el orden está en
// app/rutas.go). Por cada petición:
//  1. genera un request_id y lo devuelve en el encabezado X-Request-Id;
//  2. deja pasar la petición al resto de la aplicación;
//  3. al terminar, escribe UNA línea de log solo con datos no sensibles.
//
// Nunca registra encabezados (Authorization incluido), query string ni cuerpos.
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

// respuestaConEstado envuelve el ResponseWriter para recordar qué código de
// estado escribió el handler, porque http.ResponseWriter no permite leerlo.
type respuestaConEstado struct {
	http.ResponseWriter
	estado int
}

func (r *respuestaConEstado) WriteHeader(estado int) {
	r.estado = estado
	r.ResponseWriter.WriteHeader(estado)
}
