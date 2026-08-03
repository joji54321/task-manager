package httpserver

import (
	"taskmanager/internal/config"
	"taskmanager/internal/http-server/handlers/auth/login"
	"taskmanager/internal/http-server/handlers/auth/logout"
	"taskmanager/internal/http-server/handlers/auth/refresh"
	"taskmanager/internal/http-server/handlers/auth/register"
	"taskmanager/internal/http-server/handlers/healthcheck"
	"taskmanager/internal/http-server/handlers/metrics"
	reportinvalidassignees "taskmanager/internal/http-server/handlers/report/invalidassignees"
	reportteamstats "taskmanager/internal/http-server/handlers/report/teamstats"
	reporttopcreators "taskmanager/internal/http-server/handlers/report/topcreators"
	taskcommentcreate "taskmanager/internal/http-server/handlers/task/comment/create"
	taskcommentlist "taskmanager/internal/http-server/handlers/task/comment/list"
	taskcreate "taskmanager/internal/http-server/handlers/task/create"
	taskget "taskmanager/internal/http-server/handlers/task/get"
	taskhistory "taskmanager/internal/http-server/handlers/task/history"
	tasklist "taskmanager/internal/http-server/handlers/task/list"
	taskupdate "taskmanager/internal/http-server/handlers/task/update"
	teamcreate "taskmanager/internal/http-server/handlers/team/create"
	teamget "taskmanager/internal/http-server/handlers/team/get"
	teaminvite "taskmanager/internal/http-server/handlers/team/invite"
	teamlist "taskmanager/internal/http-server/handlers/team/list"
	"taskmanager/internal/http-server/middleware"
	"taskmanager/internal/lib/logger"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func NewRouter(
	cfg *config.Config,
	log logger.Logger,
	services Services,
) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())
	metricsCollector := middleware.NewMetricsCollector()
	router.Use(middleware.Metrics(metricsCollector))

	if cfg.RateLimit.Enabled {
		router.Use(middleware.RateLimiter(
			cfg.RateLimit.Requests,
			cfg.RateLimit.Window(),
			log,
		))
	}

	api := router.Group("/api/v1")
	api.POST("/register", register.New(log, services.Auth))
	api.POST("/login", login.New(log, services.Auth))
	api.POST("/refresh", refresh.New(log, services.Auth))
	api.POST("/logout", logout.New(log, services.Auth))
	api.GET("/health", healthcheck.New(log))
	api.GET("/metrics", metrics.New(metricsCollector))
	api.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	protected := api.Group("")
	protected.Use(middleware.Auth(cfg.Auth.JWTSecret, log))
	protected.POST("/teams", teamcreate.New(log, services.Team))
	protected.GET("/teams", teamlist.New(log, services.Team))
	protected.GET("/teams/:id", teamget.New(log, services.Team))
	protected.POST("/teams/:id/invite", teaminvite.New(log, services.Team))
	protected.POST("/tasks", taskcreate.New(log, services.Task))
	protected.GET("/tasks", tasklist.New(log, services.Task))
	protected.GET("/tasks/:id", taskget.New(log, services.Task))
	protected.PUT("/tasks/:id", taskupdate.New(log, services.Task))
	protected.GET("/tasks/:id/history", taskhistory.New(log, services.Task))
	protected.POST("/tasks/:id/comments", taskcommentcreate.New(log, services.Task))
	protected.GET("/tasks/:id/comments", taskcommentlist.New(log, services.Task))
	protected.GET("/reports/team-stats", reportteamstats.New(log, services.Report))
	protected.GET("/reports/top-task-creators", reporttopcreators.New(log, services.Report))
	protected.GET("/reports/invalid-assignees", reportinvalidassignees.New(log, services.Report))

	return router
}
