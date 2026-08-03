package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"taskmanager/internal/app"
	"taskmanager/internal/config"
	"taskmanager/internal/lib/logger"

	_ "taskmanager/docs"
)

var cfgPath = flag.String("c", config.DefaultConfigPath, "path to config env file")

// @title						Task Manager API
// @version					1.0
// @description				Task manager REST API.
// @BasePath					/api/v1
// @securityDefinitions.apikey	BearerAuth
// @in							header
// @name						Authorization
// @description				Use "Bearer {access_token}".
func main() {
	cfg, err := config.Load(configPathFromFlags())

	if err != nil {
		log.Fatal(err)
	}

	logApp, err := logger.InitLogger(
		logger.SlogEngine,
		"task-manager",
		cfg.Env,
		logger.WithLevel(logger.Level(cfg.Logger.Level)),
	)
	if err != nil {
		log.Fatal(err)
	}

	logApp.Info("application config loaded")
	logApp.Debug("logger configured", "env", cfg.Env, "level", cfg.Logger.Level)

	application := app.New(cfg, logApp)

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		errCh <- application.Run()
	}()

	select {
	case err := <-errCh:
		if err != nil {
			logApp.Error("application failed", "error", err.Error())
			os.Exit(1)
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			cfg.HTTP.ShutdownTimeout(),
		)
		defer cancel()

		if err := application.Stop(shutdownCtx); err != nil {
			logApp.Error("application shutdown failed", "error", err.Error())
			os.Exit(1)
		}

		if err := <-errCh; err != nil {
			logApp.Error("application failed during shutdown", "error", err.Error())
			os.Exit(1)
		}
	}
}

func configPathFromFlags() string {
	if !flag.Parsed() {
		flag.Parse()
	}

	path := strings.TrimSpace(*cfgPath)
	if path == "" {
		return config.DefaultConfigPath
	}

	return path
}
