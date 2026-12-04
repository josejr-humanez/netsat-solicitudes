package auth

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/josejr-humanez/netsat-solicitudes/backend/internal/httpx"
)

// MiddlewareIdentidad resuelve el usuario a partir del token Bearer, en el servidor.
// Sin token o token inválido -> 401; X-Company-Id de otra empresa -> 403.
func MiddlewareIdentidad(servicio *Servicio, siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := extraerTokenBearer(r.Header.Get("Authorization"))
		if !ok {
			responderNoAutenticado(w, r, "Falta el encabezado Authorization con el formato: Bearer TOKEN")
			return
		}

		usuario, err := servicio.Autenticar(r.Context(), token)
		if errors.Is(err, ErrTokenInvalido) {
			responderNoAutenticado(w, r, "El token no es válido")
			return
		}
		if err != nil {
			httpx.ErrorInterno(w, r, err)
			return
		}

		// Desde aquí, el log de la petición muestra quién la hizo.
		httpx.AnotarUsuario(r.Context(), usuario.ID, usuario.EmpresaID)

		// La empresa SIEMPRE es la del usuario: X-Company-Id se valida, nunca la elige.
		if empresa := r.Header.Get("X-Company-Id"); empresa != "" && empresa != usuario.EmpresaID {
			slog.Warn("X-Company-Id no coincide con la empresa del usuario",
				"request_id", httpx.RequestID(r.Context()),
				"usuario_id", usuario.ID,
				"empresa_usuario", usuario.EmpresaID,
				"empresa_solicitada", empresa,
			)
			httpx.EscribirError(w, r, http.StatusForbidden, httpx.CodigoProhibido,
				"X-Company-Id no corresponde a la empresa del usuario")
			return
		}

		siguiente.ServeHTTP(w, r.WithContext(ConUsuario(r.Context(), usuario)))
	})
}

// RequiereRol responde 403 si el usuario no tiene el rol. Va después de
// MiddlewareIdentidad y es el único lugar del backend que valida el rol.
func RequiereRol(rol string, siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		usuario, ok := UsuarioDesde(r.Context())
		if !ok {
			// Solo pasa si la ruta se registró sin el middleware de identidad.
			httpx.ErrorInterno(w, r, errors.New("RequiereRol sin middleware de identidad"))
			return
		}
		if usuario.Rol != rol {
			httpx.EscribirError(w, r, http.StatusForbidden, httpx.CodigoProhibido,
				"Esta acción requiere el rol "+rol)
			return
		}
		siguiente.ServeHTTP(w, r)
	})
}

// extraerTokenBearer: "Bearer" no distingue mayúsculas (estándar HTTP); el token sí.
func extraerTokenBearer(encabezado string) (string, bool) {
	esquema, token, encontrado := strings.Cut(encabezado, " ")
	if !encontrado || !strings.EqualFold(esquema, "Bearer") {
		return "", false
	}
	token = strings.TrimSpace(token)
	return token, token != ""
}

// responderNoAutenticado responde 401 con WWW-Authenticate: Bearer.
func responderNoAutenticado(w http.ResponseWriter, r *http.Request, mensaje string) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	httpx.EscribirError(w, r, http.StatusUnauthorized, httpx.CodigoNoAutenticado, mensaje)
}
