package httpx

import "net/http"

// EncabezadosSeguridad los pone en TODA respuesta antes de seguir: así los
// llevan también los errores y el 500 de RecuperarPanicos.
func EncabezadosSeguridad(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		// Sin "adivinar" el tipo de contenido.
		h.Set("X-Content-Type-Options", "nosniff")
		// Datos privados de una empresa: sin caché.
		h.Set("Cache-Control", "no-store")
		// Evita el clickjacking: nadie la muestra en un <iframe>.
		h.Set("X-Frame-Options", "DENY")
		// No enviar la URL de origen a otros sitios.
		h.Set("Referrer-Policy", "no-referrer")

		siguiente.ServeHTTP(w, r)
	})
}
