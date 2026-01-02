package http

import (
    "net/http"

    "github.com/gin-gonic/gin"
    swaggerFiles "github.com/swaggo/files"
    ginSwagger "github.com/swaggo/gin-swagger"

    "github.com/prometheus/client_golang/prometheus/promhttp"
    "github.com/rs/zerolog"

    "github.com/wahliyudin/go-starter/internal/config"
    "github.com/wahliyudin/go-starter/internal/delivery/http/handler"
    "github.com/wahliyudin/go-starter/internal/delivery/http/middleware"
    jwtpkg "github.com/wahliyudin/go-starter/internal/pkg/jwt"
    "github.com/wahliyudin/go-starter/internal/pkg/metrics"
)

func NewRouter(
    cfg config.Config,
    log zerolog.Logger,
    metric *metrics.Metrics,
    jwt *jwtpkg.Manager,
    authHandler *handler.AuthHandler,
    userHandler *handler.UserHandler,
    dashHandler *handler.DashboardHandler,
) *gin.Engine {
    r := gin.New()

    r.Use(
        middleware.Recovery(log),
        middleware.RequestID(),
        middleware.Logging(log),
        middleware.CORS(cfg.CORS),
        middleware.RateLimit(cfg.RateLimit),
        middleware.Metrics(metric),
    )

    if cfg.Metrics.Enabled {
        r.GET(cfg.Metrics.Path, gin.WrapH(promhttp.Handler()))
    }

    if cfg.App.SwaggerEnabled {
        r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
    }

    api := r.Group(cfg.App.BasePath)

    api.GET("/healthz", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{"status": "ok"})
    })
    api.GET("/readyz", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{"status": "ready"})
    })

    authMiddleware := middleware.Auth(jwt)

    auth := api.Group("/auth")
    auth.POST("/register", authHandler.Register)
    auth.POST("/login", authHandler.Login)

    api.GET("/me", authMiddleware, authHandler.Me)

    users := api.Group("/users")
    users.Use(authMiddleware)
    users.GET("/:id", userHandler.GetByID)

    api.GET("/dashboard", authMiddleware, dashHandler.Overview)

    return r
}
