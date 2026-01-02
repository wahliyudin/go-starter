package main

import (
    "context"
    "fmt"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/gin-gonic/gin"

    "github.com/wahliyudin/go-starter/docs"
    "github.com/wahliyudin/go-starter/internal/app"
    "github.com/wahliyudin/go-starter/internal/config"
    "github.com/wahliyudin/go-starter/internal/pkg/logger"
)

// @title Go Roadmap API
// @version 1.0
// @description Production-grade Go starter with Clean Architecture.
// @BasePath /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
    cfg, err := config.Load()
    if err != nil {
        fmt.Printf("config error: %v\n", err)
        os.Exit(1)
    }

    log := logger.New(cfg.Logging.Level)

    if cfg.App.Env == "prod" {
        gin.SetMode(gin.ReleaseMode)
    }

    if cfg.App.SwaggerEnabled {
        docs.SwaggerInfo.BasePath = cfg.App.BasePath
    }

    built, err := app.Build(cfg)
    if err != nil {
        log.Fatal().Err(err).Msg("failed to build app")
    }

    srv := &http.Server{
        Addr:         fmt.Sprintf(":%d", cfg.App.Port),
        Handler:      built.Router,
        ReadTimeout:  cfg.App.ReadTimeout,
        WriteTimeout: cfg.App.WriteTimeout,
    }

    go func() {
        log.Info().Msgf("http server listening on %s", srv.Addr)
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatal().Err(err).Msg("http server failed")
        }
    }()

    quit := make(chan os.Signal, 1)
    signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
    <-quit

    shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    if err := srv.Shutdown(shutdownCtx); err != nil {
        log.Error().Err(err).Msg("graceful shutdown failed")
    }
}
