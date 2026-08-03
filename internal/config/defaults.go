package config

const DefaultConfigPath = "config/local.yml"

const (
	defaultHTTPHost                     = "0.0.0.0"
	defaultHTTPPort                     = 8080
	defaultHTTPAccessLog                = true
	defaultHTTPReadHeaderTimeoutSeconds = 5
	defaultHTTPShutdownTimeoutSeconds   = 10
	defaultLogLevel                     = -3
	defaultEnv                          = "local"
)

const (
	defaultMySQLHost         = "localhost"
	defaultMySQLPort         = 3306
	defaultMySQLUser         = "root"
	defaultMySQLPassword     = "root"
	defaultMySQLName         = "taskmanager"
	defaultMySQLMaxOpenConns = 20
	defaultMySQLMaxIdleConns = 10
)

const (
	defaultRedisHost                = "localhost"
	defaultRedisPort                = 6379
	defaultRedisPassword            = ""
	defaultRedisDB                  = 0
	defaultRedisKeyPrefix           = "taskmanager"
	defaultRedisTeamTasksTTLSeconds = 300
)

const (
	defaultJWTSecret              = "local-dev-secret"
	defaultAccessTokenTTLMinutes  = 15
	defaultRefreshTokenTTLMinutes = 43200
)

const (
	defaultRateLimitEnabled       = true
	defaultRateLimitRequests      = 100
	defaultRateLimitWindowSeconds = 60
)

const (
	defaultEmailEnabled            = true
	defaultEmailFailureThreshold   = 3
	defaultEmailOpenTimeoutSeconds = 30
)
