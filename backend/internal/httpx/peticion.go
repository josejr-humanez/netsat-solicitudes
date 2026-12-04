package httpx

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// tamanoMaximoCuerpo limita el cuerpo de las peticiones. Una solicitud válida
// ocupa pocos KB; el límite evita que alguien envíe megas para saturar el servidor.
const tamanoMaximoCuerpo = 64 << 10 // 64 KB

// LeerJSON decodifica el cuerpo JSON de la petición en destino.
// Rechaza cuerpos vacíos o demasiado grandes, JSON mal formado, tipos de dato
// incorrectos y campos que destino no tiene (por ejemplo "empresa_id").
// El error devuelto trae un mensaje pensado para el cliente, sin detalles internos.
func LeerJSON(w http.ResponseWriter, r *http.Request, destino any) error {
	r.Body = http.MaxBytesReader(w, r.Body, tamanoMaximoCuerpo)
	decodificador := json.NewDecoder(r.Body)
	decodificador.DisallowUnknownFields()

	err := decodificador.Decode(destino)
	if err == nil {
		return nil
	}

	var errSintaxis *json.SyntaxError
	var errTipo *json.UnmarshalTypeError
	var errTamano *http.MaxBytesError
	switch {
	case errors.Is(err, io.EOF):
		return errors.New("El cuerpo está vacío: se esperaba un objeto JSON")
	case errors.As(err, &errSintaxis), errors.Is(err, io.ErrUnexpectedEOF):
		return errors.New("El cuerpo no es un JSON válido")
	case errors.As(err, &errTipo) && errTipo.Field == "":
		return errors.New("Se esperaba un objeto JSON")
	case errors.As(err, &errTipo):
		return fmt.Errorf("El campo %q tiene un tipo de dato inválido", errTipo.Field)
	case errors.As(err, &errTamano):
		return fmt.Errorf("El cuerpo supera el máximo de %d KB", tamanoMaximoCuerpo>>10)
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		// Go no tiene un tipo de error propio para esto; solo el texto.
		return fmt.Errorf("El campo %s no está permitido", strings.TrimPrefix(err.Error(), "json: unknown field "))
	default:
		return errors.New("El cuerpo no es un JSON válido")
	}
}
