package config

import (
    "fmt"
    "os"
    "strings"
    "time"

    "github.com/spf13/viper"
)

type Config struct {
    App         AppConfig
    DB          DBConfig
    JWT         JWTConfig
    Concurrency ConcurrencyConfig
    Retry       RetryConfig
    Breaker     BreakerConfig
    Metrics     MetricsConfig
    Logging     LoggingConfig
    RateLimit   RateLimitConfig
    CORS        CORSConfig
}

type AppConfig struct {
    Env            string
    Port           int
    BasePath       string
    SwaggerEnabled bool
    ReadTimeout    time.Duration
    WriteTimeout   time.Duration
}

type DBConfig struct {
    DSN             string
    MaxOpenConns    int
    MaxIdleConns    int
    ConnMaxLifetime time.Duration
}

type JWTConfig struct {
    Secret string
    TTL    time.Duration
}

type ConcurrencyConfig struct {
    Limit int
}

type RetryConfig struct {
    Attempts    int
    BaseBackoff time.Duration
    MaxBackoff  time.Duration
    Jitter      time.Duration
}

type BreakerConfig struct {
    Enabled          bool
    FailureThreshold int
    SuccessThreshold int
    OpenTimeout      time.Duration
    HalfOpenMax      int
}

type MetricsConfig struct {
    Enabled bool
    Path    string
}

type LoggingConfig struct {
    Level string
}

type RateLimitConfig struct {
    RPS   float64
    Burst int
}

type CORSConfig struct {
    AllowOrigins     []string
    AllowMethods     []string
    AllowHeaders     []string
    AllowCredentials bool
}

func Load() (Config, error) {
    env := os.Getenv("APP_ENV")
    if env == "" {
        env = "dev"
    }

    v := viper.New()
    v.SetConfigFile(fmt.Sprintf(".env.%s", env))
    v.SetConfigType("env")
    v.AutomaticEnv()
    v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

    setDefaults(v, env)

    if err := v.ReadInConfig(); err != nil {
        if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
            return Config{}, err
        }
    }

    return parseConfig(v)
}

func setDefaults(v *viper.Viper, env string) {
    v.SetDefault("APP_ENV", env)
    v.SetDefault("APP_PORT", 8080)
    v.SetDefault("APP_BASE_PATH", "/api/v1")
    v.SetDefault("APP_SWAGGER_ENABLED", true)
    v.SetDefault("APP_READ_TIMEOUT", "5s")
    v.SetDefault("APP_WRITE_TIMEOUT", "10s")

    v.SetDefault("DB_MAX_OPEN_CONNS", 25)
    v.SetDefault("DB_MAX_IDLE_CONNS", 10)
    v.SetDefault("DB_CONN_MAX_LIFETIME", "30m")

    v.SetDefault("JWT_TTL", "15m")

    v.SetDefault("CONCURRENCY_LIMIT", 10)

    v.SetDefault("RETRY_ATTEMPTS", 3)
    v.SetDefault("RETRY_BASE_BACKOFF", "100ms")
    v.SetDefault("RETRY_MAX_BACKOFF", "2s")
    v.SetDefault("RETRY_JITTER", "50ms")

    v.SetDefault("BREAKER_ENABLED", true)
    v.SetDefault("BREAKER_FAILURE_THRESHOLD", 5)
    v.SetDefault("BREAKER_SUCCESS_THRESHOLD", 2)
    v.SetDefault("BREAKER_OPEN_TIMEOUT", "5s")
    v.SetDefault("BREAKER_HALF_OPEN_MAX", 1)

    v.SetDefault("METRICS_ENABLED", true)
    v.SetDefault("METRICS_PATH", "/metrics")

    v.SetDefault("LOG_LEVEL", "info")

    v.SetDefault("RATE_LIMIT_RPS", 50)
    v.SetDefault("RATE_LIMIT_BURST", 100)

    v.SetDefault("CORS_ALLOW_ORIGINS", "*")
    v.SetDefault("CORS_ALLOW_METHODS", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
    v.SetDefault("CORS_ALLOW_HEADERS", "Authorization,Content-Type,X-Request-ID")
    v.SetDefault("CORS_ALLOW_CREDENTIALS", false)
}

func parseConfig(v *viper.Viper) (Config, error) {
    cfg := Config{
        App: AppConfig{
            Env:            v.GetString("APP_ENV"),
            Port:           v.GetInt("APP_PORT"),
            BasePath:       v.GetString("APP_BASE_PATH"),
            SwaggerEnabled: v.GetBool("APP_SWAGGER_ENABLED"),
            ReadTimeout:    getDuration(v, "APP_READ_TIMEOUT", 5*time.Second),
            WriteTimeout:   getDuration(v, "APP_WRITE_TIMEOUT", 10*time.Second),
        },
        DB: DBConfig{
            DSN:             v.GetString("DB_DSN"),
            MaxOpenConns:    v.GetInt("DB_MAX_OPEN_CONNS"),
            MaxIdleConns:    v.GetInt("DB_MAX_IDLE_CONNS"),
            ConnMaxLifetime: getDuration(v, "DB_CONN_MAX_LIFETIME", 30*time.Minute),
        },
        JWT: JWTConfig{
            Secret: v.GetString("JWT_SECRET"),
            TTL:    getDuration(v, "JWT_TTL", 15*time.Minute),
        },
        Concurrency: ConcurrencyConfig{
            Limit: v.GetInt("CONCURRENCY_LIMIT"),
        },
        Retry: RetryConfig{
            Attempts:    v.GetInt("RETRY_ATTEMPTS"),
            BaseBackoff: getDuration(v, "RETRY_BASE_BACKOFF", 100*time.Millisecond),
            MaxBackoff:  getDuration(v, "RETRY_MAX_BACKOFF", 2*time.Second),
            Jitter:      getDuration(v, "RETRY_JITTER", 50*time.Millisecond),
        },
        Breaker: BreakerConfig{
            Enabled:          v.GetBool("BREAKER_ENABLED"),
            FailureThreshold: v.GetInt("BREAKER_FAILURE_THRESHOLD"),
            SuccessThreshold: v.GetInt("BREAKER_SUCCESS_THRESHOLD"),
            OpenTimeout:      getDuration(v, "BREAKER_OPEN_TIMEOUT", 5*time.Second),
            HalfOpenMax:      v.GetInt("BREAKER_HALF_OPEN_MAX"),
        },
        Metrics: MetricsConfig{
            Enabled: v.GetBool("METRICS_ENABLED"),
            Path:    v.GetString("METRICS_PATH"),
        },
        Logging: LoggingConfig{
            Level: v.GetString("LOG_LEVEL"),
        },
        RateLimit: RateLimitConfig{
            RPS:   v.GetFloat64("RATE_LIMIT_RPS"),
            Burst: v.GetInt("RATE_LIMIT_BURST"),
        },
        CORS: CORSConfig{
            AllowOrigins:     splitCSV(v.GetString("CORS_ALLOW_ORIGINS")),
            AllowMethods:     splitCSV(v.GetString("CORS_ALLOW_METHODS")),
            AllowHeaders:     splitCSV(v.GetString("CORS_ALLOW_HEADERS")),
            AllowCredentials: v.GetBool("CORS_ALLOW_CREDENTIALS"),
        },
    }

    if cfg.DB.DSN == "" {
        return Config{}, fmt.Errorf("DB_DSN is required")
    }

    if cfg.JWT.Secret == "" {
        return Config{}, fmt.Errorf("JWT_SECRET is required")
    }

    return cfg, nil
}

func getDuration(v *viper.Viper, key string, def time.Duration) time.Duration {
    raw := v.GetString(key)
    if raw == "" {
        return def
    }
    d, err := time.ParseDuration(raw)
    if err != nil {
        return def
    }
    return d
}

func splitCSV(raw string) []string {
    if raw == "" {
        return nil
    }
    parts := strings.Split(raw, ",")
    out := make([]string, 0, len(parts))
    for _, p := range parts {
        val := strings.TrimSpace(p)
        if val != "" {
            out = append(out, val)
        }
    }
    return out
}
