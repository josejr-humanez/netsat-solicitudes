package solicitudes

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/josejr-humanez/netsat-solicitudes/backend/internal/auth"
)

// Servicio contiene las reglas de negocio de las solicitudes.
// No sabe nada de HTTP: recibe datos, valida y llama al repositorio.
type Servicio struct {
	repo *Repositorio
}

func NuevoServicio(repo *Repositorio) *Servicio {
	return &Servicio{repo: repo}
}

// Crear valida los datos y guarda una solicitud nueva.
// El servidor asigna id, empresa y creador (del usuario autenticado),
// estado inicial PENDIENTE y fechas. Nada de eso viene del cliente.
func (s *Servicio) Crear(ctx context.Context, usuario auth.Usuario, datos DatosNuevaSolicitud) (Solicitud, error) {
	titulo := strings.TrimSpace(datos.Titulo)
	descripcion := strings.TrimSpace(datos.Descripcion)

	// Se juntan TODOS los problemas para que el cliente los corrija de una vez.
	// RuneCountInString cuenta caracteres (la "á" vale 1), no bytes (la "á" ocupa 2).
	var problemas []string
	if n := utf8.RuneCountInString(titulo); n < TituloMin || n > TituloMax {
		problemas = append(problemas,
			fmt.Sprintf("El título debe tener entre %d y %d caracteres", TituloMin, TituloMax))
	}
	if n := utf8.RuneCountInString(descripcion); n < DescripcionMin || n > DescripcionMax {
		problemas = append(problemas,
			fmt.Sprintf("La descripción debe tener entre %d y %d caracteres", DescripcionMin, DescripcionMax))
	}
	if datos.Monto <= 0 || datos.Monto > MontoMaximo {
		problemas = append(problemas,
			fmt.Sprintf("El monto debe ser mayor que 0 y como máximo %s", conPuntosDeMiles(MontoMaximo)))
	}
	if len(problemas) > 0 {
		return Solicitud{}, &ErrorValidacion{Problemas: problemas}
	}

	ahora := time.Now().UTC().Format(FormatoFecha)
	solicitud := Solicitud{
		ID:            uuid.NewString(),
		EmpresaID:     usuario.EmpresaID,
		CreadorID:     usuario.ID,
		Titulo:        titulo,
		Descripcion:   descripcion,
		Monto:         datos.Monto,
		Estado:        EstadoPendiente,
		CreadaEn:      ahora,
		ActualizadaEn: ahora,
	}
	if err := s.repo.Crear(ctx, solicitud); err != nil {
		return Solicitud{}, err
	}
	return solicitud, nil
}

// Listar valida el filtro y devuelve una página de solicitudes de la
// empresa del usuario. La empresa sale del usuario, nunca del cliente.
func (s *Servicio) Listar(ctx context.Context, usuario auth.Usuario, filtro Filtro) (Pagina, error) {
	var problemas []string
	if filtro.Estado != "" && !estadoValido(filtro.Estado) {
		problemas = append(problemas, "El estado debe ser PENDIENTE, APROBADA o RECHAZADA")
	}
	if filtro.Limite < 1 || filtro.Limite > LimiteMaximo {
		problemas = append(problemas, fmt.Sprintf("El parámetro limit debe estar entre 1 y %d", LimiteMaximo))
	}
	if filtro.Desde < 0 {
		problemas = append(problemas, "El parámetro offset debe ser mayor o igual a 0")
	}
	if len(problemas) > 0 {
		return Pagina{}, &ErrorValidacion{Problemas: problemas}
	}

	lista, total, err := s.repo.Listar(ctx, usuario.EmpresaID, filtro)
	if err != nil {
		return Pagina{}, err
	}
	return Pagina{Solicitudes: lista, Total: total, Limit: filtro.Limite, Offset: filtro.Desde}, nil
}

func estadoValido(estado string) bool {
	return estado == EstadoPendiente || estado == EstadoAprobada || estado == EstadoRechazada
}

// conPuntosDeMiles escribe un número con puntos de miles, como se lee en
// Colombia: 1000000000 -> "1.000.000.000".
func conPuntosDeMiles(n int64) string {
	digitos := strconv.FormatInt(n, 10)
	var resultado strings.Builder
	for i, digito := range digitos {
		// Antes de cada grupo de 3 cifras contadas desde la derecha va un punto.
		if i > 0 && (len(digitos)-i)%3 == 0 {
			resultado.WriteByte('.')
		}
		resultado.WriteRune(digito)
	}
	return resultado.String()
}

// Obtener devuelve el detalle de una solicitud de la empresa del usuario.
// Si es de otra empresa, el repositorio responde ErrNoEncontrada (404).
func (s *Servicio) Obtener(ctx context.Context, usuario auth.Usuario, id string) (DetalleSolicitud, error) {
	return s.repo.Obtener(ctx, usuario.EmpresaID, id)
}

// Decidir aprueba o rechaza una solicitud y devuelve su detalle actualizado.
// Que el usuario sea APROBADOR ya lo garantizó el middleware de rol.
func (s *Servicio) Decidir(ctx context.Context, usuario auth.Usuario, id string, datos DatosDecision) (DetalleSolicitud, error) {
	justificacion := strings.TrimSpace(datos.Justificacion)

	var problemas []string
	var nuevoEstado, evento string
	switch datos.Decision {
	case DecisionAprobar:
		nuevoEstado, evento = EstadoAprobada, EventoAprobada
	case DecisionRechazar:
		nuevoEstado, evento = EstadoRechazada, EventoRechazada
		if justificacion == "" {
			problemas = append(problemas, "La justificación es obligatoria al rechazar")
		}
	default:
		problemas = append(problemas, "La decisión debe ser APROBAR o RECHAZAR")
	}
	// Si viene justificación (en cualquiera de los dos casos), debe cumplir el largo.
	if n := utf8.RuneCountInString(justificacion); justificacion != "" && (n < JustificacionMin || n > JustificacionMax) {
		problemas = append(problemas,
			fmt.Sprintf("La justificación debe tener entre %d y %d caracteres", JustificacionMin, JustificacionMax))
	}
	if len(problemas) > 0 {
		return DetalleSolicitud{}, &ErrorValidacion{Problemas: problemas}
	}

	// En la base, "sin justificación" se guarda como NULL (puntero nil), no como "".
	var justificacionGuardada *string
	if justificacion != "" {
		justificacionGuardada = &justificacion
	}

	err := s.repo.Decidir(ctx, decision{
		solicitudID:   id,
		empresaID:     usuario.EmpresaID,
		usuarioID:     usuario.ID,
		nuevoEstado:   nuevoEstado,
		evento:        evento,
		justificacion: justificacionGuardada,
		fecha:         time.Now().UTC().Format(FormatoFecha),
	})
	if err != nil {
		return DetalleSolicitud{}, err
	}
	return s.repo.Obtener(ctx, usuario.EmpresaID, id)
}
