package config

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Env       string     `mapstructure:"env"`
	HTTP      HTTPServer `mapstructure:"http_server"`
	MySQL     MySQL      `mapstructure:"mysql"`
	Redis     Redis      `mapstructure:"redis"`
	Auth      Auth       `mapstructure:"auth"`
	RateLimit RateLimit  `mapstructure:"rate_limit"`
	Email     Email      `mapstructure:"email"`
	Logger    Logger     `mapstructure:"logger"`
}

type HTTPServer struct {
	Host                     string `mapstructure:"host"`
	Port                     int    `mapstructure:"port"`
	AccessLog                bool   `mapstructure:"access_log"`
	ReadHeaderTimeoutSeconds int    `mapstructure:"read_header_timeout_seconds"`
	ShutdownTimeoutSeconds   int    `mapstructure:"shutdown_timeout_seconds"`
}

type Logger struct {
	Level int `mapstructure:"level"`
}

type MySQL struct {
	Host         string `mapstructure:"host"`
	Port         int    `mapstructure:"port"`
	User         string `mapstructure:"user"`
	Password     string `mapstructure:"password"`
	Name         string `mapstructure:"name"`
	MaxOpenConns int    `mapstructure:"max_open_conns"`
	MaxIdleConns int    `mapstructure:"max_idle_conns"`
}

type Redis struct {
	Host                string `mapstructure:"host"`
	Port                int    `mapstructure:"port"`
	Password            string `mapstructure:"password"`
	DB                  int    `mapstructure:"db"`
	KeyPrefix           string `mapstructure:"key_prefix"`
	TeamTasksTTLSeconds int    `mapstructure:"team_tasks_ttl_seconds"`
}

type Auth struct {
	JWTSecret              string `mapstructure:"jwt_secret"`
	AccessTokenTTLMinutes  int    `mapstructure:"access_token_ttl_minutes"`
	RefreshTokenTTLMinutes int    `mapstructure:"refresh_token_ttl_minutes"`
}

type RateLimit struct {
	Enabled       bool `mapstructure:"enabled"`
	Requests      int  `mapstructure:"requests"`
	WindowSeconds int  `mapstructure:"window_seconds"`
}

type Email struct {
	Enabled            bool `mapstructure:"enabled"`
	FailureThreshold   int  `mapstructure:"failure_threshold"`
	OpenTimeoutSeconds int  `mapstructure:"open_timeout_seconds"`
}

func Load(path string) (*Config, error) {
	if strings.TrimSpace(path) == "" {
		path = DefaultConfigPath
	}

	v := viper.New()
	setDefaults(v)
	bindEnv(v)
	v.SetConfigFile(path)
	v.SetConfigType("yaml")
	v.AutomaticEnv()

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("read config %q: %w", path, err)
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("config validation error: %w", err)
	}

	return &cfg, nil
}

func MustLoad(path string) *Config {
	cfg, err := Load(path)
	if err != nil {
		panic(err)
	}

	return cfg
}

func (c *Config) validate() error {
	if strings.TrimSpace(c.HTTP.Host) == "" {
		return fmt.Errorf("HTTP_HOST is required")
	}
	if c.HTTP.Port <= 0 {
		return fmt.Errorf("HTTP_PORT must be greater than 0")
	}
	if c.HTTP.ReadHeaderTimeoutSeconds <= 0 {
		return fmt.Errorf("HTTP_READ_HEADER_TIMEOUT_SECONDS must be greater than 0")
	}
	if c.HTTP.ShutdownTimeoutSeconds <= 0 {
		return fmt.Errorf("HTTP_SHUTDOWN_TIMEOUT_SECONDS must be greater than 0")
	}

	if strings.TrimSpace(c.MySQL.Host) == "" {
		return fmt.Errorf("MYSQL_HOST is required")
	}
	if c.MySQL.Port <= 0 {
		return fmt.Errorf("MYSQL_PORT must be greater than 0")
	}
	if strings.TrimSpace(c.MySQL.User) == "" || strings.TrimSpace(c.MySQL.Name) == "" {
		return fmt.Errorf("MYSQL_USER and MYSQL_DB are required")
	}
	if c.MySQL.MaxOpenConns <= 0 {
		return fmt.Errorf("MYSQL_MAX_OPEN_CONNS must be greater than 0")
	}
	if c.MySQL.MaxIdleConns < 0 {
		return fmt.Errorf("MYSQL_MAX_IDLE_CONNS must be greater than or equal to 0")
	}

	if strings.TrimSpace(c.Redis.Host) == "" {
		return fmt.Errorf("REDIS_HOST is required")
	}
	if c.Redis.Port <= 0 {
		return fmt.Errorf("REDIS_PORT must be greater than 0")
	}
	if c.Redis.DB < 0 {
		return fmt.Errorf("REDIS_DB must be greater than or equal to 0")
	}
	if strings.TrimSpace(c.Redis.KeyPrefix) == "" {
		return fmt.Errorf("REDIS_KEY_PREFIX is required")
	}
	if c.Redis.TeamTasksTTLSeconds <= 0 {
		return fmt.Errorf("REDIS_TEAM_TASKS_TTL_SECONDS must be greater than 0")
	}

	if strings.TrimSpace(c.Auth.JWTSecret) == "" {
		return fmt.Errorf("JWT_SECRET is required")
	}
	if c.Auth.AccessTokenTTLMinutes <= 0 {
		return fmt.Errorf("ACCESS_TOKEN_TTL_MINUTES must be greater than 0")
	}
	if c.Auth.RefreshTokenTTLMinutes <= 0 {
		return fmt.Errorf("REFRESH_TOKEN_TTL_MINUTES must be greater than 0")
	}

	if c.RateLimit.Enabled {
		if c.RateLimit.Requests <= 0 {
			return fmt.Errorf("RATE_LIMIT_REQUESTS must be greater than 0")
		}
		if c.RateLimit.WindowSeconds <= 0 {
			return fmt.Errorf("RATE_LIMIT_WINDOW_SECONDS must be greater than 0")
		}
	}

	if c.Email.Enabled {
		if c.Email.FailureThreshold <= 0 {
			return fmt.Errorf("EMAIL_FAILURE_THRESHOLD must be greater than 0")
		}
		if c.Email.OpenTimeoutSeconds <= 0 {
			return fmt.Errorf("EMAIL_OPEN_TIMEOUT_SECONDS must be greater than 0")
		}
	}

	switch c.Logger.Level {
	case -4, -3, -2, -1:
	default:
		return fmt.Errorf("LOG_LEVEL must be one of: -4 (debug), -3 (info), -2 (warn), -1 (error)")
	}

	if strings.TrimSpace(c.Env) == "" {
		return fmt.Errorf("ENV is required")
	}

	c.Env = strings.TrimSpace(c.Env)
	return nil
}

func (h *HTTPServer) Address() string {
	return fmt.Sprintf("%s:%d", h.Host, h.Port)
}

func (h *HTTPServer) ReadHeaderTimeout() time.Duration {
	return time.Duration(h.ReadHeaderTimeoutSeconds) * time.Second
}

func (h *HTTPServer) ShutdownTimeout() time.Duration {
	return time.Duration(h.ShutdownTimeoutSeconds) * time.Second
}

func (m *MySQL) DSN() string {
	params := url.Values{}
	params.Set("charset", "utf8mb4")
	params.Set("parseTime", "true")
	params.Set("multiStatements", "true")
	params.Set("loc", "Local")

	return fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/%s?%s",
		m.User,
		m.Password,
		m.Host,
		m.Port,
		m.Name,
		params.Encode(),
	)
}

func (r *Redis) Address() string {
	return fmt.Sprintf("%s:%d", r.Host, r.Port)
}

func (r *Redis) TeamTasksTTL() time.Duration {
	return time.Duration(r.TeamTasksTTLSeconds) * time.Second
}

func (a *Auth) AccessTokenTTL() time.Duration {
	return time.Duration(a.AccessTokenTTLMinutes) * time.Minute
}

func (a *Auth) RefreshTokenTTL() time.Duration {
	return time.Duration(a.RefreshTokenTTLMinutes) * time.Minute
}

func (r *RateLimit) Window() time.Duration {
	return time.Duration(r.WindowSeconds) * time.Second
}

func (e *Email) OpenTimeout() time.Duration {
	return time.Duration(e.OpenTimeoutSeconds) * time.Second
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("env", defaultEnv)
	v.SetDefault("http_server.host", defaultHTTPHost)
	v.SetDefault("http_server.port", defaultHTTPPort)
	v.SetDefault("http_server.access_log", defaultHTTPAccessLog)
	v.SetDefault("http_server.read_header_timeout_seconds", defaultHTTPReadHeaderTimeoutSeconds)
	v.SetDefault("http_server.shutdown_timeout_seconds", defaultHTTPShutdownTimeoutSeconds)
	v.SetDefault("mysql.host", defaultMySQLHost)
	v.SetDefault("mysql.port", defaultMySQLPort)
	v.SetDefault("mysql.user", defaultMySQLUser)
	v.SetDefault("mysql.password", defaultMySQLPassword)
	v.SetDefault("mysql.name", defaultMySQLName)
	v.SetDefault("mysql.max_open_conns", defaultMySQLMaxOpenConns)
	v.SetDefault("mysql.max_idle_conns", defaultMySQLMaxIdleConns)
	v.SetDefault("redis.host", defaultRedisHost)
	v.SetDefault("redis.port", defaultRedisPort)
	v.SetDefault("redis.password", defaultRedisPassword)
	v.SetDefault("redis.db", defaultRedisDB)
	v.SetDefault("redis.key_prefix", defaultRedisKeyPrefix)
	v.SetDefault("redis.team_tasks_ttl_seconds", defaultRedisTeamTasksTTLSeconds)
	v.SetDefault("auth.jwt_secret", defaultJWTSecret)
	v.SetDefault("auth.access_token_ttl_minutes", defaultAccessTokenTTLMinutes)
	v.SetDefault("auth.refresh_token_ttl_minutes", defaultRefreshTokenTTLMinutes)
	v.SetDefault("rate_limit.enabled", defaultRateLimitEnabled)
	v.SetDefault("rate_limit.requests", defaultRateLimitRequests)
	v.SetDefault("rate_limit.window_seconds", defaultRateLimitWindowSeconds)
	v.SetDefault("email.enabled", defaultEmailEnabled)
	v.SetDefault("email.failure_threshold", defaultEmailFailureThreshold)
	v.SetDefault("email.open_timeout_seconds", defaultEmailOpenTimeoutSeconds)
	v.SetDefault("logger.level", defaultLogLevel)
}

func bindEnv(v *viper.Viper) {
	envs := map[string]string{
		"env":                    "ENV",
		"http_server.host":       "HTTP_HOST",
		"http_server.port":       "HTTP_PORT",
		"http_server.access_log": "HTTP_ACCESS_LOG",
		"http_server.read_header_timeout_seconds": "HTTP_READ_HEADER_TIMEOUT_SECONDS",
		"http_server.shutdown_timeout_seconds":    "HTTP_SHUTDOWN_TIMEOUT_SECONDS",
		"mysql.host":                              "MYSQL_HOST",
		"mysql.port":                              "MYSQL_PORT",
		"mysql.user":                              "MYSQL_USER",
		"mysql.password":                          "MYSQL_PASSWORD",
		"mysql.name":                              "MYSQL_DB",
		"mysql.max_open_conns":                    "MYSQL_MAX_OPEN_CONNS",
		"mysql.max_idle_conns":                    "MYSQL_MAX_IDLE_CONNS",
		"redis.host":                              "REDIS_HOST",
		"redis.port":                              "REDIS_PORT",
		"redis.password":                          "REDIS_PASSWORD",
		"redis.db":                                "REDIS_DB",
		"redis.key_prefix":                        "REDIS_KEY_PREFIX",
		"redis.team_tasks_ttl_seconds":            "REDIS_TEAM_TASKS_TTL_SECONDS",
		"auth.jwt_secret":                         "JWT_SECRET",
		"auth.access_token_ttl_minutes":           "ACCESS_TOKEN_TTL_MINUTES",
		"auth.refresh_token_ttl_minutes":          "REFRESH_TOKEN_TTL_MINUTES",
		"rate_limit.enabled":                      "RATE_LIMIT_ENABLED",
		"rate_limit.requests":                     "RATE_LIMIT_REQUESTS",
		"rate_limit.window_seconds":               "RATE_LIMIT_WINDOW_SECONDS",
		"email.enabled":                           "EMAIL_ENABLED",
		"email.failure_threshold":                 "EMAIL_FAILURE_THRESHOLD",
		"email.open_timeout_seconds":              "EMAIL_OPEN_TIMEOUT_SECONDS",
		"logger.level":                            "LOG_LEVEL",
	}

	for key, env := range envs {
		_ = v.BindEnv(key, env)
	}
}
