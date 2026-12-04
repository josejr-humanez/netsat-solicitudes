package tests

import (
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/josejr-humanez/netsat-solicitudes/backend/internal/solicitudes"
)

// Flujo principal: el solicitante crea, el aprobador aprueba y queda el historial.
func TestCrearYAprobar(t *testing.T) {
	e := nuevoEntorno(t)

	s := e.crearSolicitud(t, tokenAlbaSolicitante, "Monitor 27 pulgadas")

	// Lo que asigna el servidor (nunca el cliente).
	if _, err := uuid.Parse(s.ID); err != nil {
		t.Errorf("el id %q no es un UUID", s.ID)
	}
	if s.EmpresaID != "alba" || s.CreadorID != "alba-solicitante" {
		t.Errorf("empresa/creador = %q/%q, se esperaba alba/alba-solicitante", s.EmpresaID, s.CreadorID)
	}
	if s.Estado != solicitudes.EstadoPendiente {
		t.Errorf("estado inicial = %q, se esperaba PENDIENTE", s.Estado)
	}
	if _, err := time.Parse(solicitudes.FormatoFecha, s.CreadaEn); err != nil {
		t.Errorf("creada_en %q no tiene el formato UTC ISO 8601 esperado: %v", s.CreadaEn, err)
	}

	r := e.decidir(t, tokenAlbaAprobador, s.ID, `{"decision":"APROBAR"}`)
	esperarEstado(t, r, http.StatusOK)

	d := e.detalle(t, tokenAlbaSolicitante, s.ID)
	if d.Estado != solicitudes.EstadoAprobada {
		t.Errorf("estado = %q, se esperaba APROBADA", d.Estado)
	}
	if got := eventos(d); !slices.Equal(got, []string{"CREADA", "APROBADA"}) {
		t.Fatalf("historial = %v, se esperaba [CREADA APROBADA]", got)
	}
	if d.Historial[0].UsuarioID != "alba-solicitante" || d.Historial[1].UsuarioID != "alba-aprobador" {
		t.Errorf("autores del historial = %q y %q", d.Historial[0].UsuarioID, d.Historial[1].UsuarioID)
	}
}

// Rechazar con justificación: el estado cambia y el historial conserva todo.
func TestRechazarConJustificacionConservaHistorial(t *testing.T) {
	e := nuevoEntorno(t)
	s := e.crearSolicitud(t, tokenAlbaSolicitante, "Sillas")

	const justificacion = "Sin presupuesto este trimestre"
	r := e.decidir(t, tokenAlbaAprobador, s.ID, `{"decision":"RECHAZAR","justificacion":"`+justificacion+`"}`)
	esperarEstado(t, r, http.StatusOK)

	d := e.detalle(t, tokenAlbaSolicitante, s.ID)
	if d.Estado != solicitudes.EstadoRechazada {
		t.Errorf("estado = %q, se esperaba RECHAZADA", d.Estado)
	}
	if got := eventos(d); !slices.Equal(got, []string{"CREADA", "RECHAZADA"}) {
		t.Fatalf("historial = %v, se esperaba [CREADA RECHAZADA]", got)
	}
	if j := d.Historial[1].Justificacion; j == nil || *j != justificacion {
		t.Errorf("justificación guardada = %v, se esperaba %q", j, justificacion)
	}
	if d.Historial[0].Justificacion != nil {
		t.Errorf("el evento CREADA no debería tener justificación")
	}
}

// Montos inválidos: 422 si rompe la regla, 400 si ni siquiera es un entero.
func TestMontoInvalido(t *testing.T) {
	e := nuevoEntorno(t)

	casos := []struct {
		nombre string
		monto  string
		estado int
		codigo string
	}{
		{"cero", "0", http.StatusUnprocessableEntity, "VALIDATION_ERROR"},
		{"negativo", "-1", http.StatusUnprocessableEntity, "VALIDATION_ERROR"},
		{"mayor al tope", "1000000001", http.StatusUnprocessableEntity, "VALIDATION_ERROR"},
		{"con decimales", "100.5", http.StatusBadRequest, "BAD_REQUEST"},
		{"como texto", `"100"`, http.StatusBadRequest, "BAD_REQUEST"},
	}
	for _, c := range casos {
		// t.Run crea una sub-prueba con nombre propio: si falla, se sabe cuál.
		t.Run(c.nombre, func(t *testing.T) {
			cuerpo := `{"titulo":"Mouse","descripcion":"Inalámbrico","monto":` + c.monto + `}`
			r := e.pedir(t, http.MethodPost, "/solicitudes", tokenAlbaSolicitante, cuerpo)
			err := esperarError(t, r, c.estado, c.codigo)
			// El mensaje de la regla muestra el tope como se lee en pesos.
			if c.estado == http.StatusUnprocessableEntity && !strings.Contains(err.Error.Message, "1.000.000.000") {
				t.Errorf("el mensaje no muestra el tope legible: %q", err.Error.Message)
			}
		})
	}

	// Ningún intento inválido dejó solicitudes guardadas.
	if p := e.listar(t, tokenAlbaSolicitante, ""); p.Total != 0 {
		t.Errorf("hay %d solicitudes guardadas, se esperaba 0", p.Total)
	}

	// El tope exacto sí es válido.
	r := e.pedir(t, http.MethodPost, "/solicitudes", tokenAlbaSolicitante,
		`{"titulo":"Servidor","descripcion":"Infraestructura","monto":1000000000}`)
	esperarEstado(t, r, http.StatusCreated)
}

// Rechazar exige justificación de 5 a 500 caracteres; si falla, nada cambia.
func TestRechazoSinJustificacion(t *testing.T) {
	e := nuevoEntorno(t)
	s := e.crearSolicitud(t, tokenAlbaSolicitante, "Teclado")

	cuerpos := map[string]string{
		"sin justificación":  `{"decision":"RECHAZAR"}`,
		"solo espacios":      `{"decision":"RECHAZAR","justificacion":"    "}`,
		"muy corta (2)":      `{"decision":"RECHAZAR","justificacion":"no"}`,
		"decisión inventada": `{"decision":"TALVEZ"}`,
	}
	for nombre, cuerpo := range cuerpos {
		t.Run(nombre, func(t *testing.T) {
			esperarError(t, e.decidir(t, tokenAlbaAprobador, s.ID, cuerpo),
				http.StatusUnprocessableEntity, "VALIDATION_ERROR")
		})
	}

	d := e.detalle(t, tokenAlbaAprobador, s.ID)
	if d.Estado != solicitudes.EstadoPendiente || len(d.Historial) != 1 {
		t.Errorf("estado = %q con %d eventos; se esperaba PENDIENTE con 1", d.Estado, len(d.Historial))
	}
}

// Una solicitud solo se decide una vez: la segunda decisión es 409 y no duplica historial.
func TestSegundaDecisionRechazada(t *testing.T) {
	e := nuevoEntorno(t)
	s := e.crearSolicitud(t, tokenAlbaSolicitante, "Licencias")

	esperarEstado(t, e.decidir(t, tokenAlbaAprobador, s.ID, `{"decision":"APROBAR"}`), http.StatusOK)

	esperarError(t, e.decidir(t, tokenAlbaAprobador, s.ID, `{"decision":"APROBAR"}`),
		http.StatusConflict, "CONFLICT")
	esperarError(t, e.decidir(t, tokenAlbaAprobador, s.ID, `{"decision":"RECHAZAR","justificacion":"Cambio de idea"}`),
		http.StatusConflict, "CONFLICT")

	d := e.detalle(t, tokenAlbaAprobador, s.ID)
	if d.Estado != solicitudes.EstadoAprobada {
		t.Errorf("estado = %q, se esperaba APROBADA (la primera decisión gana)", d.Estado)
	}
	if got := eventos(d); !slices.Equal(got, []string{"CREADA", "APROBADA"}) {
		t.Errorf("historial = %v, se esperaba [CREADA APROBADA] sin duplicados", got)
	}
}

// Muchas decisiones al mismo tiempo: exactamente una gana, las demás reciben 409.
func TestDecisionesConcurrentes(t *testing.T) {
	e := nuevoEntorno(t)
	s := e.crearSolicitud(t, tokenAlbaSolicitante, "Escritorio")

	const cantidad = 20
	codigos := make([]int, cantidad)
	var espera sync.WaitGroup
	for i := range cantidad {
		espera.Add(1)
		go func() {
			defer espera.Done()
			cuerpo := `{"decision":"APROBAR"}`
			if i%2 == 1 {
				cuerpo = `{"decision":"RECHAZAR","justificacion":"Carrera de prueba"}`
			}
			codigos[i] = e.decidir(t, tokenAlbaAprobador, s.ID, cuerpo).estado
		}()
	}
	espera.Wait()

	exitos, conflictos := 0, 0
	for _, c := range codigos {
		switch c {
		case http.StatusOK:
			exitos++
		case http.StatusConflict:
			conflictos++
		default:
			t.Errorf("código inesperado %d", c)
		}
	}
	if exitos != 1 || conflictos != cantidad-1 {
		t.Fatalf("éxitos = %d y conflictos = %d; se esperaba 1 y %d", exitos, conflictos, cantidad-1)
	}

	d := e.detalle(t, tokenAlbaAprobador, s.ID)
	if len(d.Historial) != 2 || d.Historial[1].Evento != d.Estado {
		t.Errorf("historial = %v con estado %q; se esperaba CREADA + una sola decisión igual al estado",
			eventos(d), d.Estado)
	}
}

// Listado: filtro por estado, paginación estable y validación de parámetros.
func TestListadoFiltroYPaginacion(t *testing.T) {
	e := nuevoEntorno(t)
	creadas := []solicitudes.Solicitud{
		e.crearSolicitud(t, tokenAlbaSolicitante, "Uno"),
		e.crearSolicitud(t, tokenAlbaSolicitante, "Dos"),
		e.crearSolicitud(t, tokenAlbaSolicitante, "Tres"),
	}
	esperarEstado(t, e.decidir(t, tokenAlbaAprobador, creadas[0].ID, `{"decision":"APROBAR"}`), http.StatusOK)

	if p := e.listar(t, tokenAlbaSolicitante, ""); p.Total != 3 || p.Limit != 20 || p.Offset != 0 {
		t.Errorf("por defecto: total=%d limit=%d offset=%d; se esperaba 3, 20, 0", p.Total, p.Limit, p.Offset)
	}
	if p := e.listar(t, tokenAlbaSolicitante, "?estado=APROBADA"); p.Total != 1 || p.Solicitudes[0].ID != creadas[0].ID {
		t.Errorf("filtro APROBADA: total=%d; se esperaba solo la aprobada", p.Total)
	}
	if p := e.listar(t, tokenAlbaSolicitante, "?estado=PENDIENTE"); p.Total != 2 {
		t.Errorf("filtro PENDIENTE: total=%d; se esperaba 2", p.Total)
	}

	// Recorriendo de a 1 se ven las 3, sin repetir ni saltar ninguna.
	vistas := map[string]bool{}
	for _, consulta := range []string{"?limit=1&offset=0", "?limit=1&offset=1", "?limit=1&offset=2"} {
		p := e.listar(t, tokenAlbaSolicitante, consulta)
		if len(p.Solicitudes) != 1 || p.Total != 3 {
			t.Fatalf("%s: %d elementos, total %d; se esperaba 1 y 3", consulta, len(p.Solicitudes), p.Total)
		}
		vistas[p.Solicitudes[0].ID] = true
	}
	if len(vistas) != 3 {
		t.Errorf("la paginación mostró %d solicitudes distintas, se esperaban 3", len(vistas))
	}

	invalidas := map[string]int{
		"?limit=0":     http.StatusUnprocessableEntity,
		"?limit=101":   http.StatusUnprocessableEntity,
		"?offset=-1":   http.StatusUnprocessableEntity,
		"?estado=XYZ":  http.StatusUnprocessableEntity,
		"?limit=abc":   http.StatusBadRequest,
		"?offset=hola": http.StatusBadRequest,
	}
	for consulta, estado := range invalidas {
		t.Run(consulta, func(t *testing.T) {
			esperarEstado(t, e.pedir(t, http.MethodGet, "/solicitudes"+consulta, tokenAlbaSolicitante, ""), estado)
		})
	}
}

// Persistencia: los datos sobreviven a un reinicio (cerrar y reabrir la misma base).
func TestPersistenciaAlReiniciar(t *testing.T) {
	rutaBD := filepath.Join(t.TempDir(), "persistencia.db")

	primero := abrirEntorno(t, rutaBD)
	s := primero.crearSolicitud(t, tokenAlbaSolicitante, "Proyector")
	esperarEstado(t, primero.decidir(t, tokenAlbaAprobador, s.ID,
		`{"decision":"RECHAZAR","justificacion":"Ya tenemos uno"}`), http.StatusOK)
	primero.conexion.Close() // "apagar" el servidor

	segundo := abrirEntorno(t, rutaBD) // "volver a arrancar" con el mismo archivo
	d := segundo.detalle(t, tokenAlbaSolicitante, s.ID)
	if d.Estado != solicitudes.EstadoRechazada {
		t.Errorf("después de reiniciar, estado = %q; se esperaba RECHAZADA", d.Estado)
	}
	if got := eventos(d); !slices.Equal(got, []string{"CREADA", "RECHAZADA"}) {
		t.Errorf("después de reiniciar, historial = %v", got)
	}

	// Reabrir no duplicó los datos semilla.
	var empresas, usuarios int
	segundo.conexion.QueryRow(`SELECT count(*) FROM empresas`).Scan(&empresas)
	segundo.conexion.QueryRow(`SELECT count(*) FROM usuarios`).Scan(&usuarios)
	if empresas != 2 || usuarios != 4 {
		t.Errorf("semilla tras reiniciar: %d empresas y %d usuarios; se esperaba 2 y 4", empresas, usuarios)
	}
}
