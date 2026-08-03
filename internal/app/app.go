package app

import (
	"context"
	"fmt"
	"sync"
	httpapp "taskmanager/internal/app/http"
	"taskmanager/internal/config"
	httpserver "taskmanager/internal/http-server"
	"taskmanager/internal/lib/logger"
	notificationservice "taskmanager/internal/services/notification"
	"taskmanager/internal/storage/mysql"
	redisstorage "taskmanager/internal/storage/redis"
)

type App struct {
	cfg *config.Config
	log logger.Logger

	mysql *mysql.DB
	redis *redisstorage.DB
	http  *httpapp.App

	notificationProcessor *notificationservice.Processor
	backgroundCtx         context.Context
	backgroundCancel      context.CancelFunc
	backgroundWG          sync.WaitGroup
}

func New(cfg *config.Config, log logger.Logger) *App {
	return &App{
		cfg: cfg,
		log: log,
	}
}

func (a *App) Run() error {
	const op = "app.Run"

	if err := a.init(); err != nil {
		return err
	}
	defer func() {
		a.stopBackground()
		a.closeStorage()
	}()

	a.startBackground()
	a.log.Info("application started", "op", op)

	if err := a.http.Run(); err != nil {
		return fmt.Errorf("run http app: %w", err)
	}

	return nil
}

func (a *App) Stop(ctx context.Context) error {
	a.stopBackground()

	if a.http == nil {
		return nil
	}

	return a.http.Stop(ctx)
}

func (a *App) init() error {
	mysqlDB, redisDB, err := connectStorage(a.cfg)
	if err != nil {
		return err
	}

	a.mysql = mysqlDB
	a.redis = redisDB

	repositories := buildRepositories(mysqlDB, redisDB, a.cfg)
	services := buildServices(repositories, a.cfg, a.log)

	a.notificationProcessor = services.Processor
	a.backgroundCtx, a.backgroundCancel = context.WithCancel(context.Background())

	handler := httpserver.NewRouter(
		a.cfg,
		a.log,
		httpserver.Services{
			Auth:   services.Auth,
			Team:   services.Team,
			Task:   services.Task,
			Report: services.Report,
		},
	)

	a.http = httpapp.New(a.log, a.cfg, handler)

	return nil
}

func (a *App) startBackground() {
	if a.notificationProcessor == nil || a.backgroundCtx == nil {
		return
	}

	a.backgroundWG.Add(1)
	go func() {
		defer a.backgroundWG.Done()
		a.notificationProcessor.Run(a.backgroundCtx)
	}()
}

func (a *App) stopBackground() {
	if a.backgroundCancel != nil {
		a.backgroundCancel()
	}

	a.backgroundWG.Wait()
}

func (a *App) closeStorage() {
	if err := a.redis.Close(); err != nil && a.log != nil {
		a.log.Error("close redis failed", "error", err.Error())
	}

	if err := a.mysql.Close(); err != nil && a.log != nil {
		a.log.Error("close mysql failed", "error", err.Error())
	}
}
