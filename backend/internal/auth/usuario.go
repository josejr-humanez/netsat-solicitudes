// Package auth resuelve la identidad: a partir del token de la petición
// obtiene el usuario, su empresa y su rol, siempre del lado del servidor.
package auth

import "context"

// Roles posibles de un usuario.
const (
	RolSolicitante = "SOLICITANTE"
	RolAprobador   = "APROBADOR"
)

// Usuario es la identidad autenticada: sale de la BD, nunca del cliente.
type Usuario struct {
	ID        string `json:"id"`
	EmpresaID string `json:"empresa_id"`
	Nombre    string `json:"nombre"`
	Rol       string `json:"rol"`
}

type claveUsuario struct{}

// ConUsuario guarda el usuario autenticado en el contexto.
func ConUsuario(ctx context.Context, usuario Usuario) context.Context {
	return context.WithValue(ctx, claveUsuario{}, usuario)
}

// UsuarioDesde obtiene el usuario autenticado del contexto.
// ok es false si la petición no pasó por el middleware de identidad.
func UsuarioDesde(ctx context.Context) (usuario Usuario, ok bool) {
	usuario, ok = ctx.Value(claveUsuario{}).(Usuario)
	return usuario, ok
}
