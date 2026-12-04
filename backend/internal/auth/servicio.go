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

// RegistrarTokens guarda en la BD el hash de cada token de demo (nunca el token).
func (s *Servicio) RegistrarTokens(ctx context.Context, tokens map[string]string) error {
	hashes := make(map[string]string, len(tokens))
	for usuarioID, token := range tokens {
		hashes[usuarioID] = hashToken(token)
	}
	return s.repo.ReemplazarTokenHashes(ctx, hashes)
}

// hashToken: SHA-256 sin sal basta porque los tokens son largos y aleatorios
// (no contraseñas), y así el hash se busca directo con el índice UNIQUE.
func hashToken(token string) string {
	suma := sha256.Sum256([]byte(token))
	return hex.EncodeToString(suma[:])
}
