// Comando api: punto de entrada del servidor HTTP de solicitudes de compra.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/josejr-humanez/netsat-solicitudes/backend/internal/app"
	"github.com/josejr-humanez/netsat-solicitudes/backend/internal/auth"
	"github.com/josejr-humanez/netsat-solicitudes/backend/internal/config"
	"github.com/josejr-humanez/netsat-solicitudes/backend/internal/db"
)

func main() {
	// Log en JSON para toda la aplicación.
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	if err := ejecutar(); err != nil {
		slog.Error("el servidor terminó con error", "error", err)
		os.Exit(1)
	}
}

// ejecutar devuelve error (no llama a os.Exit) para que se ejecuten los defer.
func ejecutar() error {
	if err := config.CargarArchivoEnv(".env"); err != nil {
		return err
	}
	cfg, err := config.Cargar()
	if err != nil {
		return err
	}

	// La BD se abre antes del servidor y se cierra (defer) después de Shutdown.
	conexion, err := db.Abrir(cfg.RutaBD)
	if err != nil {
		return err
	}
	defer conexion.Close()
	slog.Info("base de datos lista", "ruta", cfg.RutaBD)

	// Identidad: se guarda en la BD el hash de cada token de demo (nunca el token).
	servicioAuth := auth.NuevoServicio(auth.NuevoRepositorio(conexion))
	if err := servicioAuth.RegistrarTokens(context.Background(), cfg.Tokens); err != nil {
		return fmt.Errorf("registrar tokens de demo: %w", err)
	}
	slog.Info("tokens de demo registrados", "usuarios", len(cfg.Tokens))

	servidor := &http.Server{
		Addr: ":" + cfg.Puerto,
		// Rutas, middlewares y capas.
		Handler: app.NuevoHandler(conexion),
		// Protege contra clientes que envían datos muy lento (Slowloris).
		ReadHeaderTimeout: 5 * time.Second,
		// Petición completa (encabezados + cuerpo).
		ReadTimeout: 10 * time.Second,
		// Escribir la respuesta.
		WriteTimeout: 15 * time.Second,
		// Conexión inactiva (keep-alive).
		IdleTimeout: 60 * time.Second,
		// Errores internos de net/http en JSON, como el resto del log.
		ErrorLog: slog.NewLogLogger(slog.Default().Handler(), slog.LevelError),
	}

	// Apagado ordenado con Ctrl+C o SIGTERM (la señal de Docker y orquestadores).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errServidor := make(chan error, 1)
	go func() {
		errServidor <- servidor.ListenAndServe()
	}()
	slog.Info("servidor iniciando", "puerto", cfg.Puerto)

	select {
	case err := <-errServidor:
		return fmt.Errorf("no se pudo iniciar el servidor: %w", err)
	case <-ctx.Done():
	}

	// Un segundo Ctrl+C termina el proceso de inmediato.
	stop()
	slog.Info("señal de apagado recibida, cerrando servidor")

	// Espera hasta 10 s a que terminen las peticiones en curso.
	ctxApagado, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelar()
	if err := servidor.Shutdown(ctxApagado); err != nil {
		return fmt.Errorf("apagado ordenado: %w", err)
	}

	slog.Info("servidor detenido")
	return nil
}
