// Package app arma rutas, middlewares y capas en un solo lugar. Lo usan main.go
// y las pruebas, así las pruebas ejercitan exactamente lo mismo que el servidor.
package app

import (
	"database/sql"
	"net/http"

	"github.com/josejr-humanez/netsat-solicitudes/backend/internal/auth"
	"github.com/josejr-humanez/netsat-solicitudes/backend/internal/httpx"
	"github.com/josejr-humanez/netsat-solicitudes/backend/internal/solicitudes"
)

// NuevoHandler arma la app. Middlewares de afuera hacia adentro: panic, encabezados
// y registro. Cada ruta va con método (handler) y sin método (405 en JSON).
func NuevoHandler(conexion *sql.DB) http.Handler {
	servicioAuth := auth.NuevoServicio(auth.NuevoRepositorio(conexion))
	handlerSolicitudes := solicitudes.NuevoHandler(
		solicitudes.NuevoServicio(solicitudes.NuevoRepositorio(conexion)))

	mux := http.NewServeMux()

	// protegida exige un token válido antes de llegar al handler.
	protegida := func(manejador http.Handler) http.Handler {
		return auth.MiddlewareIdentidad(servicioAuth, manejador)
	}
	// soloRol exige token válido Y el rol indicado, en ese orden.
	soloRol := func(rol string, manejador http.HandlerFunc) http.Handler {
		return protegida(auth.RequiereRol(rol, manejador))
	}

	// Públicas: no requieren token.
	mux.HandleFunc("GET /health", manejarSalud)
	mux.HandleFunc("/health", httpx.MetodoNoPermitido("GET, HEAD"))

	mux.HandleFunc("GET /openapi.yaml", manejarOpenAPI)
	mux.HandleFunc("/openapi.yaml", httpx.MetodoNoPermitido("GET, HEAD"))
	mux.HandleFunc("GET /docs", manejarDocs)
	mux.HandleFunc("/docs", httpx.MetodoNoPermitido("GET, HEAD"))

	// Protegidas: requieren Authorization: Bearer <token>.
	mux.Handle("GET /yo", protegida(http.HandlerFunc(auth.ManejarYo)))
	mux.HandleFunc("/yo", httpx.MetodoNoPermitido("GET, HEAD"))

	mux.Handle("POST /solicitudes", soloRol(auth.RolSolicitante, handlerSolicitudes.Crear))
	mux.Handle("GET /solicitudes", protegida(http.HandlerFunc(handlerSolicitudes.Listar)))
	mux.HandleFunc("/solicitudes", httpx.MetodoNoPermitido("GET, HEAD, POST"))

	mux.Handle("GET /solicitudes/{id}", protegida(http.HandlerFunc(handlerSolicitudes.Obtener)))
	mux.HandleFunc("/solicitudes/{id}", httpx.MetodoNoPermitido("GET, HEAD"))

	mux.Handle("POST /solicitudes/{id}/decision", soloRol(auth.RolAprobador, handlerSolicitudes.Decidir))
	mux.HandleFunc("/solicitudes/{id}/decision", httpx.MetodoNoPermitido("POST"))

	// Cualquier otra ruta: 404 en JSON.
	mux.HandleFunc("/", httpx.NoEncontrado)

	return httpx.RecuperarPanicos(httpx.EncabezadosSeguridad(httpx.RegistrarPeticiones(mux)))
}

// manejarSalud responde si el proceso está vivo. Es pública y no toca la BD.
func manejarSalud(w http.ResponseWriter, r *http.Request) {
	httpx.EscribirJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
