package solicitudes

import (
	"context"
	"fmt"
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
			fmt.Sprintf("titulo debe tener entre %d y %d caracteres", TituloMin, TituloMax))
	}
	if n := utf8.RuneCountInString(descripcion); n < DescripcionMin || n > DescripcionMax {
		problemas = append(problemas,
			fmt.Sprintf("descripcion debe tener entre %d y %d caracteres", DescripcionMin, DescripcionMax))
	}
	if datos.Monto <= 0 || datos.Monto > MontoMaximo {
		problemas = append(problemas,
			fmt.Sprintf("monto debe ser mayor que 0 y menor o igual a %d", MontoMaximo))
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
		problemas = append(problemas, "estado debe ser PENDIENTE, APROBADA o RECHAZADA")
	}
	if filtro.Limite < 1 || filtro.Limite > LimiteMaximo {
		problemas = append(problemas, fmt.Sprintf("limit debe estar entre 1 y %d", LimiteMaximo))
	}
	if filtro.Desde < 0 {
		problemas = append(problemas, "offset debe ser mayor o igual a 0")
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
