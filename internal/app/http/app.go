package httpapp

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"taskmanager/internal/config"
	"taskmanager/internal/lib/logger"
)

type App struct {
	log    logger.Logger
	server *http.Server
}

func New(
	log logger.Logger,
	cfg *config.Config,
	handler http.Handler,
) *App {
	return &App{
		log: log,
		server: &http.Server{
			Addr:              cfg.HTTP.Address(),
			Handler:           handler,
			ReadHeaderTimeout: cfg.HTTP.ReadHeaderTimeout(),
		},
	}
}

func (a *App) Run() error {
	const op = "httpapp.Run"

	log := a.log.With("op", op)

	log.Info("HTTP server starting", "addr", a.server.Addr)

	err := a.server.ListenAndServe()

	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (a *App) MustRun() {
	if err := a.Run(); err != nil {
		panic(err)
	}
}

func (a *App) Stop(ctx context.Context) error {
	const op = "httpapp.Stop"

	log := a.log.With("op", op)

	log.Info("stopping HTTP server")

	return a.server.Shutdown(ctx)
}
