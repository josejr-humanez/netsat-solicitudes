package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
)

// ErrTokenInvalido indica que el token no corresponde a ningún usuario.
var ErrTokenInvalido = errors.New("token inválido")

// Servicio contiene las reglas de identidad. Es el único lugar que convierte
// un token en su hash: el token en claro nunca llega a la base de datos.
type Servicio struct {
	repo *Repositorio
}

func NuevoServicio(repo *Repositorio) *Servicio {
	return &Servicio{repo: repo}
}

// Autenticar devuelve el usuario dueño del token, o ErrTokenInvalido.
func (s *Servicio) Autenticar(ctx context.Context, token string) (Usuario, error) {
	usuario, err := s.repo.BuscarPorTokenHash(ctx, hashToken(token))
	if errors.Is(err, ErrNoEncontrado) {
		return Usuario{}, ErrTokenInvalido
	}
	return usuario, err
}

// RegistrarTokens guarda en la base de datos el hash de cada token de demo.
// tokens: usuario_id -> token en claro (leído de .env, solo vive en memoria).
func (s *Servicio) RegistrarTokens(ctx context.Context, tokens map[string]string) error {
	hashes := make(map[string]string, len(tokens))
	for usuarioID, token := range tokens {
		hashes[usuarioID] = hashToken(token)
	}
	return s.repo.ReemplazarTokenHashes(ctx, hashes)
}

// hashToken calcula el SHA-256 del token en hexadecimal (64 caracteres).
// SHA-256 sin sal es suficiente porque los tokens son largos y aleatorios
// (no contraseñas elegidas por personas), y al ser siempre el mismo hash
// para el mismo token, se puede buscar directamente con el índice UNIQUE.
func hashToken(token string) string {
	suma := sha256.Sum256([]byte(token))
	return hex.EncodeToString(suma[:])
}
