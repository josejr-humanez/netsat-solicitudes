// Package httpx reúne utilidades HTTP compartidas: respuestas JSON,
// formato único de errores, request_id y registro (log) de peticiones.
package httpx

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// Códigos de error fijos: el frontend reacciona al código, no al mensaje.
const (
	CodigoPeticionInvalida  = "BAD_REQUEST"        // 400: JSON mal formado o tipo de dato incorrecto
	CodigoValidacion        = "VALIDATION_ERROR"   // 422: JSON correcto pero rompe una regla de negocio
	CodigoNoAutenticado     = "UNAUTHORIZED"       // 401
	CodigoProhibido         = "FORBIDDEN"          // 403
	CodigoNoEncontrado      = "NOT_FOUND"          // 404
	CodigoMetodoNoPermitido = "METHOD_NOT_ALLOWED" // 405
	CodigoConflicto         = "CONFLICT"           // 409: transición de estado inválida
	CodigoErrorInterno      = "INTERNAL_ERROR"     // 500
)

// respuestaError es la forma única de TODOS los errores de la API:
// {"error":{"code":"...","message":"...","request_id":"..."}}
type respuestaError struct {
	Error detalleError `json:"error"`
}

type detalleError struct {
	Codigo    string `json:"code"`
	Mensaje   string `json:"message"`
	RequestID string `json:"request_id"`
}

// EscribirJSON responde con el código de estado indicado y los datos en JSON.
func EscribirJSON(w http.ResponseWriter, estado int, datos any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(estado)
	if err := json.NewEncoder(w).Encode(datos); err != nil {
		slog.Error("no se pudo escribir la respuesta JSON", "error", err)
	}
}

// EscribirError responde un error con el formato único, incluido el request_id.
func EscribirError(w http.ResponseWriter, r *http.Request, estado int, codigo, mensaje string) {
	EscribirJSON(w, estado, respuestaError{
		Error: detalleError{
			Codigo:    codigo,
			Mensaje:   mensaje,
			RequestID: RequestID(r.Context()),
		},
	})
}

// Único texto que ve el cliente en un 500, sea por error o por panic.
const mensajeErrorInterno = "Ocurrió un error interno. Si persiste, reporta el request_id a soporte"

// ErrorInterno deja el detalle SOLO en el log; al cliente, un 500 genérico con el
// request_id para que soporte lo encuentre sin exponer información interna.
func ErrorInterno(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("error interno", "request_id", RequestID(r.Context()), "error", err)
	EscribirError(w, r, http.StatusInternalServerError, CodigoErrorInterno, mensajeErrorInterno)
}

// NoEncontrado responde 404 para rutas que no existen.
func NoEncontrado(w http.ResponseWriter, r *http.Request) {
	EscribirError(w, r, http.StatusNotFound, CodigoNoEncontrado, "La ruta no existe")
}

// MetodoNoPermitido responde 405 e indica en Allow los métodos aceptados.
func MetodoNoPermitido(permitidos string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", permitidos)
		EscribirError(w, r, http.StatusMethodNotAllowed, CodigoMetodoNoPermitido,
			"Método no permitido en esta ruta")
	}
}
