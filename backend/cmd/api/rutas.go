package main

import (
	"net/http"

	"github.com/josejr-humanez/netsat-solicitudes/backend/internal/auth"
	"github.com/josejr-humanez/netsat-solicitudes/backend/internal/httpx"
	"github.com/josejr-humanez/netsat-solicitudes/backend/internal/solicitudes"
)

// construirRutas define qué función atiende cada URL y envuelve todo con
// el middleware de registro (request_id + una línea de log por petición).
//
// Cada ruta se registra dos veces:
//   - "GET /health" -> el handler real.
//   - "/health"     -> patrón SIN método. Es menos específico que "GET /health",
//     así que solo atiende los DEMÁS métodos: responde 405 en JSON.
//
// Y "/" atiende cualquier ruta que no exista: responde 404 en JSON.
func construirRutas(servicioAuth *auth.Servicio, handlerSolicitudes *solicitudes.Handler) http.Handler {
	mux := http.NewServeMux()

	// protegida exige un token válido antes de llegar al handler.
	protegida := func(manejador http.Handler) http.Handler {
		return auth.MiddlewareIdentidad(servicioAuth, manejador)
	}
	// soloRol exige token válido Y el rol indicado, en ese orden.
	soloRol := func(rol string, manejador http.HandlerFunc) http.Handler {
		return protegida(auth.RequiereRol(rol, manejador))
	}

	// Pública: no requiere token.
	mux.HandleFunc("GET /health", manejarSalud)
	mux.HandleFunc("/health", httpx.MetodoNoPermitido("GET, HEAD"))

	// Protegidas: requieren Authorization: Bearer <token>.
	mux.Handle("GET /yo", protegida(http.HandlerFunc(auth.ManejarYo)))
	mux.HandleFunc("/yo", httpx.MetodoNoPermitido("GET, HEAD"))

	mux.Handle("POST /solicitudes", soloRol(auth.RolSolicitante, handlerSolicitudes.Crear))
	mux.Handle("GET /solicitudes", protegida(http.HandlerFunc(handlerSolicitudes.Listar)))
	mux.HandleFunc("/solicitudes", httpx.MetodoNoPermitido("GET, HEAD, POST"))

	// {id} es un comodín: el handler lo lee con r.PathValue("id").
	mux.Handle("GET /solicitudes/{id}", protegida(http.HandlerFunc(handlerSolicitudes.Obtener)))
	mux.HandleFunc("/solicitudes/{id}", httpx.MetodoNoPermitido("GET, HEAD"))

	mux.Handle("POST /solicitudes/{id}/decision", soloRol(auth.RolAprobador, handlerSolicitudes.Decidir))
	mux.HandleFunc("/solicitudes/{id}/decision", httpx.MetodoNoPermitido("POST"))

	// Cualquier otra ruta.
	mux.HandleFunc("/", httpx.NoEncontrado)

	return httpx.RegistrarPeticiones(mux)
}

// manejarSalud responde si el proceso está vivo. Es pública y no toca la BD.
func manejarSalud(w http.ResponseWriter, r *http.Request) {
	httpx.EscribirJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
