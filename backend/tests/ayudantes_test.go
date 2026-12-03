// Package tests contiene las pruebas de punta a punta de la API. Cada prueba
// arma la aplicación real (app.NuevoHandler) sobre una base de datos temporal
// y le hace peticiones HTTP con httptest, sin abrir puertos de red.
package tests

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/josejr-humanez/netsat-solicitudes/backend/internal/app"
	"github.com/josejr-humanez/netsat-solicitudes/backend/internal/auth"
	"github.com/josejr-humanez/netsat-solicitudes/backend/internal/db"
	"github.com/josejr-humanez/netsat-solicitudes/backend/internal/solicitudes"
)

// Tokens de prueba. Son distintos a los de .env: las pruebas no dependen de él.
const (
	tokenAlbaSolicitante  = "prueba-alba-solicitante"
	tokenAlbaAprobador    = "prueba-alba-aprobador"
	tokenBrisaSolicitante = "prueba-brisa-solicitante"
	tokenBrisaAprobador   = "prueba-brisa-aprobador"
)

// entorno es una instancia completa de la API sobre una base de datos de prueba.
type entorno struct {
	conexion *sql.DB
	handler  http.Handler
}

// nuevoEntorno crea una API con una base de datos NUEVA dentro de una carpeta
// temporal que Go borra al terminar la prueba. Cada prueba empieza de cero.
func nuevoEntorno(t *testing.T) *entorno {
	t.Helper()
	return abrirEntorno(t, filepath.Join(t.TempDir(), "prueba.db"))
}

// abrirEntorno abre (o reabre) la base de datos en rutaBD, registra los tokens
// de prueba y arma la aplicación, igual que hace main.go al arrancar.
func abrirEntorno(t *testing.T, rutaBD string) *entorno {
	t.Helper()
	conexion, err := db.Abrir(rutaBD)
	if err != nil {
		t.Fatalf("abrir base de datos de prueba: %v", err)
	}
	// t.Cleanup se ejecuta al terminar la prueba (aunque falle).
	t.Cleanup(func() { conexion.Close() })

	tokens := map[string]string{
		"alba-solicitante":  tokenAlbaSolicitante,
		"alba-aprobador":    tokenAlbaAprobador,
		"brisa-solicitante": tokenBrisaSolicitante,
		"brisa-aprobador":   tokenBrisaAprobador,
	}
	servicioAuth := auth.NuevoServicio(auth.NuevoRepositorio(conexion))
	if err := servicioAuth.RegistrarTokens(context.Background(), tokens); err != nil {
		t.Fatalf("registrar tokens de prueba: %v", err)
	}

	return &entorno{conexion: conexion, handler: app.NuevoHandler(conexion)}
}

// respuesta guarda lo que devolvió la API.
type respuesta struct {
	estado      int
	encabezados http.Header
	cuerpo      string
}

// pedir hace una petición a la API. token "" significa "sin Authorization".
func (e *entorno) pedir(t *testing.T, metodo, ruta, token, cuerpo string) respuesta {
	t.Helper()
	return e.pedirCon(t, metodo, ruta, token, cuerpo, nil)
}

// pedirCon es como pedir, pero permite agregar encabezados (por ejemplo X-Company-Id).
func (e *entorno) pedirCon(t *testing.T, metodo, ruta, token, cuerpo string, encabezados map[string]string) respuesta {
	t.Helper()
	peticion := httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo))
	if cuerpo != "" {
		peticion.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		peticion.Header.Set("Authorization", "Bearer "+token)
	}
	for nombre, valor := range encabezados {
		peticion.Header.Set(nombre, valor)
	}

	// La "grabadora" hace de cliente: guarda el código, los encabezados y el cuerpo.
	grabadora := httptest.NewRecorder()
	e.handler.ServeHTTP(grabadora, peticion)
	return respuesta{estado: grabadora.Code, encabezados: grabadora.Header(), cuerpo: grabadora.Body.String()}
}

// esperarEstado detiene la prueba si el código HTTP no es el esperado.
func esperarEstado(t *testing.T, r respuesta, esperado int) {
	t.Helper()
	if r.estado != esperado {
		t.Fatalf("código HTTP = %d, se esperaba %d; cuerpo: %s", r.estado, esperado, r.cuerpo)
	}
}

// cuerpoError es el formato único de los errores de la API.
type cuerpoError struct {
	Error struct {
		Code      string `json:"code"`
		Message   string `json:"message"`
		RequestID string `json:"request_id"`
	} `json:"error"`
}

// esperarError verifica el código HTTP, el código de error y que el request_id
// del cuerpo sea el mismo del encabezado X-Request-Id. Devuelve el error leído.
func esperarError(t *testing.T, r respuesta, estado int, codigo string) cuerpoError {
	t.Helper()
	esperarEstado(t, r, estado)
	var e cuerpoError
	decodificar(t, r, &e)
	if e.Error.Code != codigo {
		t.Fatalf("code = %q, se esperaba %q; cuerpo: %s", e.Error.Code, codigo, r.cuerpo)
	}
	if e.Error.RequestID == "" || e.Error.RequestID != r.encabezados.Get("X-Request-Id") {
		t.Fatalf("request_id del cuerpo (%q) no coincide con X-Request-Id (%q)",
			e.Error.RequestID, r.encabezados.Get("X-Request-Id"))
	}
	return e
}

// decodificar convierte el cuerpo JSON de la respuesta en destino.
func decodificar(t *testing.T, r respuesta, destino any) {
	t.Helper()
	if err := json.Unmarshal([]byte(r.cuerpo), destino); err != nil {
		t.Fatalf("la respuesta no es JSON válido: %v; cuerpo: %s", err, r.cuerpo)
	}
}

// crearSolicitud crea una solicitud válida con ese título y la devuelve.
func (e *entorno) crearSolicitud(t *testing.T, token, titulo string) solicitudes.Solicitud {
	t.Helper()
	cuerpo := `{"titulo":"` + titulo + `","descripcion":"Descripción de prueba","monto":150000}`
	r := e.pedir(t, http.MethodPost, "/solicitudes", token, cuerpo)
	esperarEstado(t, r, http.StatusCreated)
	var s solicitudes.Solicitud
	decodificar(t, r, &s)
	return s
}

// decidir envía una decisión sobre la solicitud id (no exige ningún código).
func (e *entorno) decidir(t *testing.T, token, id, cuerpo string) respuesta {
	t.Helper()
	return e.pedir(t, http.MethodPost, "/solicitudes/"+id+"/decision", token, cuerpo)
}

// detalle obtiene una solicitud con su historial y exige 200.
func (e *entorno) detalle(t *testing.T, token, id string) solicitudes.DetalleSolicitud {
	t.Helper()
	r := e.pedir(t, http.MethodGet, "/solicitudes/"+id, token, "")
	esperarEstado(t, r, http.StatusOK)
	var d solicitudes.DetalleSolicitud
	decodificar(t, r, &d)
	return d
}

// listar obtiene una página del listado y exige 200.
func (e *entorno) listar(t *testing.T, token, consulta string) solicitudes.Pagina {
	t.Helper()
	r := e.pedir(t, http.MethodGet, "/solicitudes"+consulta, token, "")
	esperarEstado(t, r, http.StatusOK)
	var p solicitudes.Pagina
	decodificar(t, r, &p)
	return p
}

// eventos devuelve los nombres de los eventos del historial, en orden.
func eventos(d solicitudes.DetalleSolicitud) []string {
	nombres := make([]string, 0, len(d.Historial))
	for _, ev := range d.Historial {
		nombres = append(nombres, ev.Evento)
	}
	return nombres
}

// capturarLog redirige el log de la aplicación a un buffer durante la prueba
// y lo devuelve. Al terminar la prueba se restaura el logger original.
func capturarLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buffer bytes.Buffer
	anterior := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buffer, nil)))
	t.Cleanup(func() { slog.SetDefault(anterior) })
	return &buffer
}
