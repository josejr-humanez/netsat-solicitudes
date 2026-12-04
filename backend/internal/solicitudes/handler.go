package solicitudes

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/josejr-humanez/netsat-solicitudes/backend/internal/auth"
	"github.com/josejr-humanez/netsat-solicitudes/backend/internal/httpx"
)

// Handler traduce entre HTTP y el servicio: lee la petición, llama al
// servicio y escribe la respuesta. No contiene reglas de negocio.
type Handler struct {
	servicio *Servicio
}

func NuevoHandler(servicio *Servicio) *Handler {
	return &Handler{servicio: servicio}
}

// Crear atiende POST /solicitudes (solo SOLICITANTE; lo valida el middleware de rol).
func (h *Handler) Crear(w http.ResponseWriter, r *http.Request) {
	usuario, ok := usuarioAutenticado(w, r)
	if !ok {
		return
	}

	var datos DatosNuevaSolicitud
	if err := httpx.LeerJSON(w, r, &datos); err != nil {
		httpx.EscribirError(w, r, http.StatusBadRequest, httpx.CodigoPeticionInvalida, err.Error())
		return
	}

	solicitud, err := h.servicio.Crear(r.Context(), usuario, datos)
	if err != nil {
		responderError(w, r, err)
		return
	}
	// Location indica dónde consultar el recurso recién creado (convención REST).
	w.Header().Set("Location", "/solicitudes/"+solicitud.ID)
	httpx.EscribirJSON(w, http.StatusCreated, solicitud)
}

// Obtener atiende GET /solicitudes/{id} (ambos roles): solicitud + historial.
func (h *Handler) Obtener(w http.ResponseWriter, r *http.Request) {
	usuario, ok := usuarioAutenticado(w, r)
	if !ok {
		return
	}

	// r.PathValue lee el {id} de la ruta (Go 1.22+).
	detalle, err := h.servicio.Obtener(r.Context(), usuario, r.PathValue("id"))
	if err != nil {
		responderError(w, r, err)
		return
	}
	httpx.EscribirJSON(w, http.StatusOK, detalle)
}

// Decidir atiende POST /solicitudes/{id}/decision (solo APROBADOR; lo valida el middleware de rol).
func (h *Handler) Decidir(w http.ResponseWriter, r *http.Request) {
	usuario, ok := usuarioAutenticado(w, r)
	if !ok {
		return
	}

	var datos DatosDecision
	if err := httpx.LeerJSON(w, r, &datos); err != nil {
		httpx.EscribirError(w, r, http.StatusBadRequest, httpx.CodigoPeticionInvalida, err.Error())
		return
	}

	detalle, err := h.servicio.Decidir(r.Context(), usuario, r.PathValue("id"), datos)
	if err != nil {
		responderError(w, r, err)
		return
	}
	httpx.EscribirJSON(w, http.StatusOK, detalle)
}

// Listar atiende GET /solicitudes?estado=&limit=&offset= (ambos roles).
func (h *Handler) Listar(w http.ResponseWriter, r *http.Request) {
	usuario, ok := usuarioAutenticado(w, r)
	if !ok {
		return
	}

	// Aquí solo se convierte texto a número; los rangos los valida el servicio.
	consulta := r.URL.Query()
	filtro := Filtro{Estado: consulta.Get("estado"), Limite: LimitePorDefecto, Desde: 0}
	var err error
	if valor := consulta.Get("limit"); valor != "" {
		if filtro.Limite, err = strconv.Atoi(valor); err != nil {
			httpx.EscribirError(w, r, http.StatusBadRequest, httpx.CodigoPeticionInvalida, "El parámetro limit debe ser un número entero")
			return
		}
	}
	if valor := consulta.Get("offset"); valor != "" {
		if filtro.Desde, err = strconv.Atoi(valor); err != nil {
			httpx.EscribirError(w, r, http.StatusBadRequest, httpx.CodigoPeticionInvalida, "El parámetro offset debe ser un número entero")
			return
		}
	}

	pagina, err := h.servicio.Listar(r.Context(), usuario, filtro)
	if err != nil {
		responderError(w, r, err)
		return
	}
	httpx.EscribirJSON(w, http.StatusOK, pagina)
}

// usuarioAutenticado obtiene el usuario que dejó el middleware de identidad.
// Si no está, la ruta se registró mal: es un error del programa (500).
func usuarioAutenticado(w http.ResponseWriter, r *http.Request) (auth.Usuario, bool) {
	usuario, ok := auth.UsuarioDesde(r.Context())
	if !ok {
		httpx.ErrorInterno(w, r, errors.New("ruta de solicitudes sin middleware de identidad"))
	}
	return usuario, ok
}

// responderError convierte un error del servicio en la respuesta HTTP adecuada.
func responderError(w http.ResponseWriter, r *http.Request, err error) {
	var errValidacion *ErrorValidacion
	switch {
	case errors.As(err, &errValidacion):
		httpx.EscribirError(w, r, http.StatusUnprocessableEntity, httpx.CodigoValidacion, errValidacion.Error())
		return
	case errors.Is(err, ErrNoEncontrada):
		// Mismo mensaje si no existe o si es de otra empresa: no se revela nada.
		httpx.EscribirError(w, r, http.StatusNotFound, httpx.CodigoNoEncontrado, "La solicitud no existe")
		return
	case errors.Is(err, ErrYaDecidida):
		httpx.EscribirError(w, r, http.StatusConflict, httpx.CodigoConflicto,
			"La solicitud ya fue decidida: solo se puede decidir una solicitud PENDIENTE")
		return
	}
	// Cualquier otro error es inesperado: detalle al log, mensaje genérico al cliente.
	httpx.ErrorInterno(w, r, err)
}
