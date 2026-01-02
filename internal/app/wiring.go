package app

import (
    "time"

    "github.com/gin-gonic/gin"
    "github.com/rs/zerolog"

    "github.com/wahliyudin/go-starter/internal/config"
    "github.com/wahliyudin/go-starter/internal/db"
    httpdelivery "github.com/wahliyudin/go-starter/internal/delivery/http"
    "github.com/wahliyudin/go-starter/internal/delivery/http/handler"
    "github.com/wahliyudin/go-starter/internal/pkg/breaker"
    "github.com/wahliyudin/go-starter/internal/pkg/concurrency"
    jwtpkg "github.com/wahliyudin/go-starter/internal/pkg/jwt"
    "github.com/wahliyudin/go-starter/internal/pkg/logger"
    "github.com/wahliyudin/go-starter/internal/pkg/metrics"
    gormrepo "github.com/wahliyudin/go-starter/internal/repository/gorm"
    "github.com/wahliyudin/go-starter/internal/usecase"
)

type App struct {
    Router *gin.Engine
    Logger zerolog.Logger
}

func Build(cfg config.Config) (*App, error) {
    log := logger.New(cfg.Logging.Level)

    dbConn, err := db.NewGorm(cfg.DB, log)
    if err != nil {
        return nil, err
    }

    metric := metrics.New(cfg.Metrics.Enabled)

    sem := concurrency.NewSemaphore(cfg.Concurrency.Limit, metric)
    retryPolicy := concurrency.RetryPolicy{
        Attempts:    cfg.Retry.Attempts,
        BaseBackoff: cfg.Retry.BaseBackoff,
        MaxBackoff:  cfg.Retry.MaxBackoff,
        Jitter:      cfg.Retry.Jitter,
        IsRetryable: concurrency.DefaultRetryable,
        Observer:    metric,
    }

    br := breaker.New(breaker.Config{
        Enabled:          cfg.Breaker.Enabled,
        FailureThreshold: cfg.Breaker.FailureThreshold,
        SuccessThreshold: cfg.Breaker.SuccessThreshold,
        OpenTimeout:      cfg.Breaker.OpenTimeout,
        HalfOpenMax:      cfg.Breaker.HalfOpenMax,
    }, metric)

    jwtMgr := jwtpkg.New(cfg.JWT.Secret, cfg.JWT.TTL)

    userRepo := gormrepo.NewUserRepository(dbConn, log)
    orderRepo := gormrepo.NewOrderRepository(dbConn, log)
    txMgr := gormrepo.NewTxManager(dbConn)

    authUC := usecase.NewAuthUsecase(userRepo, txMgr, jwtMgr, log)
    userUC := usecase.NewUserUsecase(userRepo, log)
    dashTimeout := cfg.App.ReadTimeout
    if dashTimeout == 0 {
        dashTimeout = 3 * time.Second
    }
    dashUC := usecase.NewDashboardUsecase(userRepo, orderRepo, sem, retryPolicy, br, metric, dashTimeout, log)

    authHandler := handler.NewAuthHandler(authUC, log)
    userHandler := handler.NewUserHandler(userUC, log)
    dashHandler := handler.NewDashboardHandler(dashUC, log)

    router := httpdelivery.NewRouter(cfg, log, metric, jwtMgr, authHandler, userHandler, dashHandler)

    return &App{Router: router, Logger: log}, nil
}
