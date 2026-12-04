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
	// Logger estructurado en JSON hacia la salida estándar.
	// SetDefault hace que slog.Info/slog.Error de cualquier paquete usen este logger.
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	if err := ejecutar(); err != nil {
		slog.Error("el servidor terminó con error", "error", err)
		os.Exit(1)
	}
}

// ejecutar arranca el servidor y bloquea hasta que se detiene.
// Devuelve un error en lugar de llamar a os.Exit para que los defer se ejecuten.
func ejecutar() error {
	// Las variables del archivo .env pasan al entorno antes de leer la configuración.
	if err := config.CargarArchivoEnv(".env"); err != nil {
		return err
	}
	cfg, err := config.Cargar()
	if err != nil {
		return err
	}

	// La base de datos se abre ANTES de arrancar el servidor: si falla,
	// no tiene sentido aceptar peticiones. El defer la cierra al salir de
	// ejecutar(), es decir, después de Shutdown, cuando ya no hay peticiones usándola.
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
		// app.NuevoHandler arma todas las rutas, middlewares y capas.
		Handler: app.NuevoHandler(conexion),
		// Tiempo máximo para leer los encabezados: protege contra clientes
		// que abren conexiones y envían datos muy lento (ataque Slowloris).
		ReadHeaderTimeout: 5 * time.Second,
		// Tiempo máximo para leer la petición completa (encabezados + cuerpo).
		ReadTimeout: 10 * time.Second,
		// Tiempo máximo para escribir la respuesta.
		WriteTimeout: 15 * time.Second,
		// Tiempo que una conexión keep-alive puede quedar inactiva.
		IdleTimeout: 60 * time.Second,
		// Errores internos de net/http (TLS, conexiones rotas, WriteHeader
		// repetido...): por defecto salen en texto plano; así salen en JSON
		// con el mismo logger de la aplicación (el que configuró SetDefault).
		ErrorLog: slog.NewLogLogger(slog.Default().Handler(), slog.LevelError),
	}

	// ctx se cancela cuando llega Ctrl+C (os.Interrupt) o SIGTERM
	// (la señal que envían Docker o un orquestador al detener el proceso).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// ListenAndServe bloquea, por eso corre en otra goroutine.
	// El canal tiene capacidad 1 para que la goroutine nunca quede bloqueada al enviar.
	errServidor := make(chan error, 1)
	go func() {
		errServidor <- servidor.ListenAndServe()
	}()
	slog.Info("servidor iniciando", "puerto", cfg.Puerto)

	// Esperamos lo primero que ocurra: un error al arrancar o una señal de apagado.
	select {
	case err := <-errServidor:
		// ListenAndServe solo vuelve aquí si falló (por ejemplo, puerto ocupado).
		return fmt.Errorf("no se pudo iniciar el servidor: %w", err)
	case <-ctx.Done():
	}

	// Dejamos de escuchar señales: si el usuario presiona Ctrl+C otra vez,
	// el proceso termina de inmediato con el comportamiento normal.
	stop()
	slog.Info("señal de apagado recibida, cerrando servidor")

	// Shutdown deja de aceptar conexiones nuevas y espera a que terminen
	// las peticiones en curso, con un máximo de 10 segundos.
	ctxApagado, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelar()
	if err := servidor.Shutdown(ctxApagado); err != nil {
		return fmt.Errorf("apagado ordenado: %w", err)
	}

	slog.Info("servidor detenido")
	return nil
}
