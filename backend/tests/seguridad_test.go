package tests

import (
	"net/http"
	"strings"
	"testing"

	"github.com/josejr-humanez/netsat-solicitudes/backend/internal/app"
	"github.com/josejr-humanez/netsat-solicitudes/backend/internal/solicitudes"
)

// Sin identidad válida, ninguna ruta protegida responde datos: siempre 401.
func TestSinIdentidadValida(t *testing.T) {
	e := nuevoEntorno(t)
	s := e.crearSolicitud(t, tokenAlbaSolicitante, "Monitor")

	credenciales := map[string]string{
		"sin Authorization":    "",
		"token inválido":       "Bearer token-que-no-existe",
		"esquema Basic":        "Basic " + tokenAlbaSolicitante,
		"Bearer sin token":     "Bearer ",
		"token sin la palabra": tokenAlbaSolicitante,
	}
	rutas := []struct{ metodo, ruta, cuerpo string }{
		{http.MethodGet, "/yo", ""},
		{http.MethodGet, "/solicitudes", ""},
		{http.MethodPost, "/solicitudes", `{"titulo":"Mouse","descripcion":"x","monto":10}`},
		{http.MethodGet, "/solicitudes/" + s.ID, ""},
		{http.MethodPost, "/solicitudes/" + s.ID + "/decision", `{"decision":"APROBAR"}`},
	}
	for nombre, valor := range credenciales {
		for _, ruta := range rutas {
			t.Run(nombre+" "+ruta.metodo+" "+ruta.ruta, func(t *testing.T) {
				encabezados := map[string]string{}
				if valor != "" {
					encabezados["Authorization"] = valor
				}
				r := e.pedirCon(t, ruta.metodo, ruta.ruta, "", ruta.cuerpo, encabezados)
				esperarError(t, r, http.StatusUnauthorized, "UNAUTHORIZED")
				if r.encabezados.Get("WWW-Authenticate") != "Bearer" {
					t.Errorf("falta el encabezado WWW-Authenticate: Bearer")
				}
			})
		}
	}

	// Ningún intento sin identidad cambió nada.
	if d := e.detalle(t, tokenAlbaSolicitante, s.ID); d.Estado != solicitudes.EstadoPendiente || len(d.Historial) != 1 {
		t.Errorf("la solicitud cambió: estado %q con %d eventos", d.Estado, len(d.Historial))
	}
	if p := e.listar(t, tokenAlbaSolicitante, ""); p.Total != 1 {
		t.Errorf("se crearon solicitudes sin identidad: total %d", p.Total)
	}
}

// El solicitante no puede aprobar ni rechazar: 403 y la solicitud no cambia.
func TestSolicitanteNoPuedeDecidir(t *testing.T) {
	e := nuevoEntorno(t)
	s := e.crearSolicitud(t, tokenAlbaSolicitante, "Monitor")

	esperarError(t, e.decidir(t, tokenAlbaSolicitante, s.ID, `{"decision":"APROBAR"}`),
		http.StatusForbidden, "FORBIDDEN")
	esperarError(t, e.decidir(t, tokenAlbaSolicitante, s.ID, `{"decision":"RECHAZAR","justificacion":"Me arrepentí"}`),
		http.StatusForbidden, "FORBIDDEN")

	d := e.detalle(t, tokenAlbaSolicitante, s.ID)
	if d.Estado != solicitudes.EstadoPendiente || len(d.Historial) != 1 {
		t.Errorf("estado %q con %d eventos; se esperaba PENDIENTE sin eventos nuevos", d.Estado, len(d.Historial))
	}
}

// El aprobador no puede crear solicitudes: 403 y no se guarda nada.
func TestAprobadorNoPuedeCrear(t *testing.T) {
	e := nuevoEntorno(t)

	r := e.pedir(t, http.MethodPost, "/solicitudes", tokenAlbaAprobador,
		`{"titulo":"Mouse","descripcion":"x","monto":10}`)
	esperarError(t, r, http.StatusForbidden, "FORBIDDEN")

	if p := e.listar(t, tokenAlbaAprobador, ""); p.Total != 0 {
		t.Errorf("el aprobador creó una solicitud: total %d", p.Total)
	}
}

// Aislamiento: Brisa no puede ver, listar ni decidir solicitudes de Alba (y al revés).
func TestAislamientoEntreEmpresas(t *testing.T) {
	e := nuevoEntorno(t)
	deAlba := e.crearSolicitud(t, tokenAlbaSolicitante, "Monitor de Alba")
	deBrisa := e.crearSolicitud(t, tokenBrisaSolicitante, "Sillas de Brisa")

	t.Run("ver una de otra empresa es 404, igual que un id inexistente", func(t *testing.T) {
		ajena := esperarError(t, e.pedir(t, http.MethodGet, "/solicitudes/"+deAlba.ID, tokenBrisaSolicitante, ""),
			http.StatusNotFound, "NOT_FOUND")
		inexistente := esperarError(t, e.pedir(t, http.MethodGet, "/solicitudes/00000000-0000-0000-0000-000000000000",
			tokenBrisaSolicitante, ""), http.StatusNotFound, "NOT_FOUND")
		if ajena.Error.Message != inexistente.Error.Message {
			t.Errorf("los mensajes difieren y revelan que el id existe: %q vs %q",
				ajena.Error.Message, inexistente.Error.Message)
		}
	})

	t.Run("decidir una de otra empresa es 404 y no la cambia", func(t *testing.T) {
		esperarError(t, e.decidir(t, tokenBrisaAprobador, deAlba.ID, `{"decision":"APROBAR"}`),
			http.StatusNotFound, "NOT_FOUND")
		esperarError(t, e.decidir(t, tokenAlbaAprobador, deBrisa.ID, `{"decision":"APROBAR"}`),
			http.StatusNotFound, "NOT_FOUND")
		if d := e.detalle(t, tokenAlbaSolicitante, deAlba.ID); d.Estado != solicitudes.EstadoPendiente || len(d.Historial) != 1 {
			t.Errorf("la solicitud de Alba cambió: %q con %d eventos", d.Estado, len(d.Historial))
		}
	})

	t.Run("cada empresa lista solo lo suyo", func(t *testing.T) {
		for token, empresa := range map[string]string{
			tokenAlbaSolicitante: "alba", tokenAlbaAprobador: "alba",
			tokenBrisaSolicitante: "brisa", tokenBrisaAprobador: "brisa",
		} {
			p := e.listar(t, token, "")
			if p.Total != 1 || len(p.Solicitudes) != 1 || p.Solicitudes[0].EmpresaID != empresa {
				t.Errorf("%s ve %d solicitudes (%v); se esperaba solo 1 de %s", empresa, p.Total, p.Solicitudes, empresa)
			}
		}
	})

	t.Run("el cliente no puede elegir la empresa en el cuerpo", func(t *testing.T) {
		r := e.pedir(t, http.MethodPost, "/solicitudes", tokenAlbaSolicitante,
			`{"titulo":"Intruso","descripcion":"x","monto":10,"empresa_id":"brisa"}`)
		esperarError(t, r, http.StatusBadRequest, "BAD_REQUEST")
		if p := e.listar(t, tokenBrisaSolicitante, ""); p.Total != 1 {
			t.Errorf("Brisa tiene %d solicitudes; se esperaba 1", p.Total)
		}
	})
}

// X-Company-Id solo se acepta si coincide con la empresa del usuario; si no, 403.
func TestXCompanyIdAjeno(t *testing.T) {
	e := nuevoEntorno(t)
	s := e.crearSolicitud(t, tokenAlbaSolicitante, "Monitor")
	ajena := map[string]string{"X-Company-Id": "brisa"}

	casos := []struct {
		nombre, metodo, ruta, token, cuerpo string
	}{
		{"listar", http.MethodGet, "/solicitudes", tokenAlbaSolicitante, ""},
		{"crear", http.MethodPost, "/solicitudes", tokenAlbaSolicitante, `{"titulo":"Mouse","descripcion":"x","monto":10}`},
		{"ver detalle", http.MethodGet, "/solicitudes/" + s.ID, tokenAlbaSolicitante, ""},
		{"decidir", http.MethodPost, "/solicitudes/" + s.ID + "/decision", tokenAlbaAprobador, `{"decision":"APROBAR"}`},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			esperarError(t, e.pedirCon(t, c.metodo, c.ruta, c.token, c.cuerpo, ajena), http.StatusForbidden, "FORBIDDEN")
		})
	}

	// Nada cambió con los intentos rechazados.
	if d := e.detalle(t, tokenAlbaSolicitante, s.ID); d.Estado != solicitudes.EstadoPendiente {
		t.Errorf("la solicitud cambió a %q", d.Estado)
	}
	if p := e.listar(t, tokenAlbaSolicitante, ""); p.Total != 1 {
		t.Errorf("total = %d, se esperaba 1", p.Total)
	}

	// Con la empresa correcta, el encabezado se acepta.
	esperarEstado(t, e.pedirCon(t, http.MethodGet, "/solicitudes", tokenAlbaSolicitante, "",
		map[string]string{"X-Company-Id": "alba"}), http.StatusOK)
}

// Un error interno responde 500 genérico; el detalle queda SOLO en el log.
func TestError500NoExponeDetalles(t *testing.T) {
	registro := capturarLog(t)
	e := nuevoEntorno(t)
	e.conexion.Close() // provoca un error real en la base de datos

	r := e.pedir(t, http.MethodGet, "/solicitudes", tokenAlbaSolicitante, "")
	err := esperarError(t, r, http.StatusInternalServerError, "INTERNAL_ERROR")

	for _, prohibido := range []string{"sql", "database", "closed", "goroutine", ".go:"} {
		if strings.Contains(strings.ToLower(r.cuerpo), prohibido) {
			t.Errorf("la respuesta 500 expone detalles internos (%q): %s", prohibido, r.cuerpo)
		}
	}
	// El detalle sí está en el log, con el mismo request_id para que soporte lo encuentre.
	log := registro.String()
	if !strings.Contains(log, err.Error.RequestID) || !strings.Contains(log, "database is closed") {
		t.Errorf("el log no tiene el detalle del error con su request_id:\n%s", log)
	}
}

// Un panic responde 500 genérico con request_id; el texto del panic y el
// stack quedan SOLO en el log del servidor.
func TestPanicResponde500Generico(t *testing.T) {
	registro := capturarLog(t)
	// La aplicación real, pero SIN base de datos (nil). La primera consulta SQL
	// (buscar el usuario del token) usa un puntero nulo y Go entra en pánico:
	// es un panic real que atraviesa todos los middlewares, no uno simulado.
	e := &entorno{handler: app.NuevoHandler(nil)}

	r := e.pedir(t, http.MethodGet, "/yo", tokenAlbaSolicitante, "")
	err := esperarError(t, r, http.StatusInternalServerError, "INTERNAL_ERROR")

	// La respuesta no expone el texto del panic ni el stack.
	for _, prohibido := range []string{"panic", "nil pointer", "runtime error", "goroutine", ".go:"} {
		if strings.Contains(strings.ToLower(r.cuerpo), prohibido) {
			t.Errorf("la respuesta 500 expone detalles internos (%q): %s", prohibido, r.cuerpo)
		}
	}

	// El log sí tiene el detalle, con el mismo request_id, pero nunca el token.
	log := registro.String()
	for _, esperado := range []string{err.Error.RequestID, "nil pointer dereference", "goroutine ", "runtime/debug.Stack"} {
		if !strings.Contains(log, esperado) {
			t.Errorf("el log no contiene %q:\n%s", esperado, log)
		}
	}
	if strings.Contains(log, tokenAlbaSolicitante) {
		t.Errorf("el log contiene el token")
	}
}

// Las respuestas llevan los 4 encabezados de seguridad, también las de error.
func TestEncabezadosDeSeguridad(t *testing.T) {
	e := nuevoEntorno(t)
	esperados := map[string]string{
		"X-Content-Type-Options": "nosniff",
		"Cache-Control":          "no-store",
		"X-Frame-Options":        "DENY",
		"Referrer-Policy":        "no-referrer",
	}
	casos := []struct {
		nombre, token string
		estado        int
	}{
		{"con token", tokenAlbaSolicitante, http.StatusOK},
		{"sin token", "", http.StatusUnauthorized},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			r := e.pedir(t, http.MethodGet, "/solicitudes", c.token, "")
			esperarEstado(t, r, c.estado)
			for encabezado, valor := range esperados {
				if obtenido := r.encabezados.Get(encabezado); obtenido != valor {
					t.Errorf("%s = %q, se esperaba %q", encabezado, obtenido, valor)
				}
			}
		})
	}
}

// El log no guarda tokens, Authorization ni contenido de las solicitudes.
func TestLogsSinDatosSensibles(t *testing.T) {
	registro := capturarLog(t)
	e := nuevoEntorno(t)

	s := e.crearSolicitud(t, tokenAlbaSolicitante, "TITULO-CONFIDENCIAL")
	e.decidir(t, tokenAlbaAprobador, s.ID, `{"decision":"RECHAZAR","justificacion":"JUSTIFICACION-CONFIDENCIAL"}`)
	e.pedir(t, http.MethodGet, "/solicitudes", "token-robado-123", "")
	e.pedirCon(t, http.MethodGet, "/solicitudes", tokenBrisaSolicitante, "", map[string]string{"X-Company-Id": "alba"})
	e.listar(t, tokenBrisaAprobador, "")

	log := registro.String()
	// Primero, que el log sí registre las peticiones (si estuviera vacío, la prueba no probaría nada).
	if !strings.Contains(log, `"request_id"`) || !strings.Contains(log, `"usuario_id":"alba-solicitante"`) {
		t.Fatalf("el log no registró las peticiones:\n%s", log)
	}
	prohibidos := []string{
		tokenAlbaSolicitante, tokenAlbaAprobador, tokenBrisaSolicitante, tokenBrisaAprobador,
		"token-robado-123", "Authorization", "Bearer", "TITULO-CONFIDENCIAL", "JUSTIFICACION-CONFIDENCIAL",
	}
	for _, p := range prohibidos {
		if strings.Contains(log, p) {
			t.Errorf("el log contiene %q", p)
		}
	}
}
