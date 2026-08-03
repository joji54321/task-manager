package app

import (
	"fmt"
	"taskmanager/internal/clients/email"
	"taskmanager/internal/config"
	"taskmanager/internal/domain/models"
	"taskmanager/internal/lib/circuitbreaker"
	"taskmanager/internal/lib/logger"
	authservice "taskmanager/internal/services/auth"
	notificationservice "taskmanager/internal/services/notification"
	reportservice "taskmanager/internal/services/report"
	taskservice "taskmanager/internal/services/task"
	teamservice "taskmanager/internal/services/team"
	"taskmanager/internal/storage/mysql"
	redisstorage "taskmanager/internal/storage/redis"
)

type repositories struct {
	Users         *mysql.UserRepository
	RefreshTokens *mysql.RefreshTokenRepository
	Teams         *mysql.TeamRepository
	TeamMembers   *mysql.TeamMemberRepository
	Tasks         *mysql.TaskRepository
	TaskHistory   *mysql.TaskHistoryRepository
	TaskComments  *mysql.TaskCommentRepository
	Reports       *mysql.ReportRepository
	TaskCache     *redisstorage.TaskCache
	Notifications *redisstorage.NotificationQueue
	Tx            *mysql.TransactionManager
}

type services struct {
	Auth         *authservice.AuthService
	Team         *teamservice.TeamService
	Task         *taskservice.TaskService
	Report       *reportservice.ReportService
	Notification *notificationservice.Service
	Processor    *notificationservice.Processor
}

func connectStorage(cfg *config.Config) (*mysql.DB, *redisstorage.DB, error) {
	mysqlDB, err := mysql.New(&cfg.MySQL)
	if err != nil {
		return nil, nil, fmt.Errorf("connect mysql: %w", err)
	}

	redisDB, err := redisstorage.New(&cfg.Redis)
	if err != nil {
		_ = mysqlDB.Close()
		return nil, nil, fmt.Errorf("connect redis: %w", err)
	}

	return mysqlDB, redisDB, nil
}

func buildRepositories(
	mysqlDB *mysql.DB,
	redisDB *redisstorage.DB,
	cfg *config.Config,
) repositories {
	gormDB := mysqlDB.Gorm()

	return repositories{
		Users:         mysql.NewUserRepository(gormDB),
		RefreshTokens: mysql.NewRefreshTokenRepository(gormDB),
		Teams:         mysql.NewTeamRepository(gormDB),
		TeamMembers:   mysql.NewTeamMemberRepository(gormDB),
		Tasks:         mysql.NewTaskRepository(gormDB),
		TaskHistory:   mysql.NewTaskHistoryRepository(gormDB),
		TaskComments:  mysql.NewTaskCommentRepository(gormDB),
		Reports:       mysql.NewReportRepository(gormDB),
		TaskCache: redisstorage.NewTaskCache(
			redisDB.Client(),
			cfg.Redis.KeyPrefix,
			cfg.Redis.TeamTasksTTL(),
		),
		Notifications: redisstorage.NewNotificationQueue(
			redisDB.Client(),
			cfg.Redis.KeyPrefix,
		),
		Tx: mysql.NewTransactionManager(gormDB),
	}
}

func buildServices(repos repositories, cfg *config.Config, log logger.Logger) services {

	var notification *notificationservice.Service
	var processor *notificationservice.Processor

	if cfg.Email.Enabled {
		notification = notificationservice.New(repos.Notifications, log)
		emailSender := email.NewMockSender(log)
		breakerSender := notificationservice.NewBreakerSender(
			emailSender,
			circuitbreaker.New(
				cfg.Email.FailureThreshold,
				cfg.Email.OpenTimeout(),
			),
			log,
		)
		processor = notificationservice.NewProcessor(
			repos.Notifications,
			map[models.NotificationChannel]notificationservice.Sender{
				models.NotificationChannelEmail: breakerSender,
			},
			log,
			cfg.Email.OpenTimeout(),
		)
	}

	return services{
		Auth: authservice.New(
			repos.Users,
			repos.RefreshTokens,
			repos.Tx,
			log,
			cfg.Auth.JWTSecret,
			cfg.Auth.AccessTokenTTL(),
			cfg.Auth.RefreshTokenTTL(),
		),
		Team: teamservice.New(
			repos.Teams,
			repos.TeamMembers,
			repos.Users,
			repos.Tx,
			notification,
			log,
		),
		Task: taskservice.New(
			repos.Tasks,
			repos.TaskHistory,
			repos.TaskComments,
			repos.TeamMembers,
			repos.TaskCache,
			repos.Tx,
			log,
		),
		Report: reportservice.New(
			repos.Reports,
			log,
		),
		Notification: notification,
		Processor:    processor,
	}
}
