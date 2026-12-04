// Package httpx reúne utilidades HTTP compartidas: respuestas JSON,
// formato único de errores, request_id y registro (log) de peticiones.
package httpx

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// Códigos de error que recibe el cliente. Son textos fijos para que el
// frontend reaccione según el código, sin depender del mensaje.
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
		// El código de estado ya se envió: solo queda dejarlo en el log.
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

// mensajeErrorInterno es el único texto que ve el cliente en un 500,
// venga de un error (ErrorInterno) o de un panic (RecuperarPanicos).
const mensajeErrorInterno = "Ocurrió un error interno. Si persiste, reporta el request_id a soporte"

// ErrorInterno deja el detalle del error SOLO en el log del servidor.
// Al cliente le responde un 500 genérico con el request_id, para que
// soporte pueda encontrar el detalle sin exponer información interna.
func ErrorInterno(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("error interno", "request_id", RequestID(r.Context()), "error", err)
	EscribirError(w, r, http.StatusInternalServerError, CodigoErrorInterno, mensajeErrorInterno)
}

// NoEncontrado responde 404 para rutas que no existen.
func NoEncontrado(w http.ResponseWriter, r *http.Request) {
	EscribirError(w, r, http.StatusNotFound, CodigoNoEncontrado, "La ruta no existe")
}

// MetodoNoPermitido devuelve un handler que responde 405 e indica en el
// encabezado Allow qué métodos sí acepta la ruta.
func MetodoNoPermitido(permitidos string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", permitidos)
		EscribirError(w, r, http.StatusMethodNotAllowed, CodigoMetodoNoPermitido,
			"Método no permitido en esta ruta")
	}
}
