package auth

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/josejr-humanez/netsat-solicitudes/backend/internal/httpx"
)

// MiddlewareIdentidad protege una ruta. Exige "Authorization: Bearer <token>",
// obtiene el usuario en el servidor y lo deja en el contexto de la petición.
//   - sin token o con formato inválido   -> 401
//   - token que no es de ningún usuario   -> 401
//   - X-Company-Id distinto a su empresa  -> 403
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

		// La empresa SIEMPRE es la del usuario autenticado. X-Company-Id solo
		// se acepta si coincide con ella; nunca se usa para elegir empresa.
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

// RequiereRol deja pasar solo a usuarios con el rol indicado; a los demás les
// responde 403. Va DESPUÉS de MiddlewareIdentidad, que es quien pone al usuario
// en el contexto. Es el único lugar del backend donde se valida el rol.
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

// extraerTokenBearer separa "Bearer <token>". La palabra Bearer no distingue
// mayúsculas (así lo define el estándar HTTP); el token sí.
func extraerTokenBearer(encabezado string) (string, bool) {
	esquema, token, encontrado := strings.Cut(encabezado, " ")
	if !encontrado || !strings.EqualFold(esquema, "Bearer") {
		return "", false
	}
	token = strings.TrimSpace(token)
	return token, token != ""
}

// responderNoAutenticado responde 401. El encabezado WWW-Authenticate es el
// estándar HTTP para indicar qué tipo de credencial se espera.
func responderNoAutenticado(w http.ResponseWriter, r *http.Request, mensaje string) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	httpx.EscribirError(w, r, http.StatusUnauthorized, httpx.CodigoNoAutenticado, mensaje)
}
