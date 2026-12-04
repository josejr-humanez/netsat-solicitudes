// Package app arma la aplicación HTTP completa: crea las capas de cada módulo
// y define qué función atiende cada URL. La usan main.go y las pruebas, así
// las pruebas ejercitan exactamente las mismas rutas y middlewares que el servidor.
package app

import (
	"database/sql"
	"net/http"

	"github.com/josejr-humanez/netsat-solicitudes/backend/internal/auth"
	"github.com/josejr-humanez/netsat-solicitudes/backend/internal/httpx"
	"github.com/josejr-humanez/netsat-solicitudes/backend/internal/solicitudes"
)

// NuevoHandler arma la aplicación sobre una base de datos ya abierta y la
// envuelve con tres middlewares, de afuera hacia adentro:
//  1. RecuperarPanicos: un panic se convierte en 500 JSON (el más externo).
//  2. EncabezadosSeguridad: nosniff, no-store, DENY y no-referrer en toda respuesta.
//  3. RegistrarPeticiones: request_id + una línea de log por petición.
//
// Cada ruta se registra dos veces:
//   - "GET /health" -> el handler real.
//   - "/health"     -> patrón SIN método. Es menos específico que "GET /health",
//     así que solo atiende los DEMÁS métodos: responde 405 en JSON.
//
// Y "/" atiende cualquier ruta que no exista: responde 404 en JSON.
func NuevoHandler(conexion *sql.DB) http.Handler {
	// Cada módulo se arma por capas: handler (HTTP) -> servicio (reglas) -> repositorio (SQL).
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

	// {id} es un comodín: el handler lo lee con r.PathValue("id").
	mux.Handle("GET /solicitudes/{id}", protegida(http.HandlerFunc(handlerSolicitudes.Obtener)))
	mux.HandleFunc("/solicitudes/{id}", httpx.MetodoNoPermitido("GET, HEAD"))

	mux.Handle("POST /solicitudes/{id}/decision", soloRol(auth.RolAprobador, handlerSolicitudes.Decidir))
	mux.HandleFunc("/solicitudes/{id}/decision", httpx.MetodoNoPermitido("POST"))

	// Cualquier otra ruta.
	mux.HandleFunc("/", httpx.NoEncontrado)

	return httpx.RecuperarPanicos(httpx.EncabezadosSeguridad(httpx.RegistrarPeticiones(mux)))
}

// manejarSalud responde si el proceso está vivo. Es pública y no toca la BD.
func manejarSalud(w http.ResponseWriter, r *http.Request) {
	httpx.EscribirJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
