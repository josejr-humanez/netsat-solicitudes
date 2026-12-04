package httpx

import "net/http"

// EncabezadosSeguridad agrega a TODAS las respuestas (también a los errores)
// encabezados que le piden al navegador tratarlas de forma más estricta.
//
// Los pone ANTES de llamar al resto de la aplicación: así ya están en la
// respuesta pase lo que pase después, incluso si RecuperarPanicos responde un 500.
func EncabezadosSeguridad(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		// Usar el Content-Type que enviamos, sin "adivinar" otro tipo de archivo.
		h.Set("X-Content-Type-Options", "nosniff")
		// No guardar la respuesta en ninguna caché: tiene datos privados de una empresa.
		h.Set("Cache-Control", "no-store")
		// Ninguna página puede mostrar esta dentro de un <iframe> (evita el clickjacking).
		h.Set("X-Frame-Options", "DENY")
		// Al pedir recursos o seguir enlaces, no enviar desde qué URL se viene.
		h.Set("Referrer-Policy", "no-referrer")

		siguiente.ServeHTTP(w, r)
	})
}
