// Package solicitudes contiene el dominio principal: crear, listar y
// (en la Fase 5) decidir solicitudes de compra.
//
// Capas: handler.go (HTTP) -> servicio.go (reglas) -> repositorio.go (SQL).
package solicitudes

import "strings"

// Estados posibles de una solicitud.
const (
	EstadoPendiente = "PENDIENTE"
	EstadoAprobada  = "APROBADA"
	EstadoRechazada = "RECHAZADA"
)

// Eventos que se registran en el historial.
const (
	EventoCreada = "CREADA"
)

// Límites de las reglas de negocio.
const (
	TituloMin      = 3
	TituloMax      = 120
	DescripcionMin = 1
	DescripcionMax = 2000
	MontoMaximo    = 1_000_000_000 // pesos colombianos

	LimitePorDefecto = 20
	LimiteMaximo     = 100
)

// FormatoFecha: UTC, ISO 8601, siempre con 3 decimales. Al tener ancho fijo,
// ordenar el texto equivale a ordenar por fecha (lo usa ORDER BY creada_en).
const FormatoFecha = "2006-01-02T15:04:05.000Z"

// Solicitud es una solicitud de compra tal como se guarda y se devuelve.
type Solicitud struct {
	ID            string `json:"id"`
	EmpresaID     string `json:"empresa_id"`
	CreadorID     string `json:"creador_id"`
	Titulo        string `json:"titulo"`
	Descripcion   string `json:"descripcion"`
	Monto         int64  `json:"monto"`
	Estado        string `json:"estado"`
	CreadaEn      string `json:"creada_en"`
	ActualizadaEn string `json:"actualizada_en"`
}

// DatosNuevaSolicitud son los ÚNICOS campos que el cliente puede enviar al crear.
// id, empresa, creador, estado y fechas los asigna el servidor.
type DatosNuevaSolicitud struct {
	Titulo      string `json:"titulo"`
	Descripcion string `json:"descripcion"`
	Monto       int64  `json:"monto"`
}

// Filtro son las opciones del listado.
type Filtro struct {
	Estado string // "" = todos los estados
	Limite int
	Desde  int // offset: cuántas solicitudes saltar
}

// Pagina es la respuesta del listado.
type Pagina struct {
	Solicitudes []Solicitud `json:"solicitudes"`
	Total       int         `json:"total"` // total que cumple el filtro, sin paginar
	Limit       int         `json:"limit"`
	Offset      int         `json:"offset"`
}

// ErrorValidacion agrupa los problemas de datos que rompen una regla de negocio.
// El handler lo convierte en 422.
type ErrorValidacion struct {
	Problemas []string
}

func (e *ErrorValidacion) Error() string {
	return strings.Join(e.Problemas, "; ")
}
