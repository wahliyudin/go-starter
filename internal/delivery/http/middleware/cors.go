package middleware

import (
    "time"

    "github.com/gin-contrib/cors"
    "github.com/gin-gonic/gin"

    "github.com/wahliyudin/go-starter/internal/config"
)

func CORS(cfg config.CORSConfig) gin.HandlerFunc {
    c := cors.Config{
        AllowOrigins:     cfg.AllowOrigins,
        AllowMethods:     cfg.AllowMethods,
        AllowHeaders:     cfg.AllowHeaders,
        AllowCredentials: cfg.AllowCredentials,
        MaxAge:           12 * time.Hour,
    }
    if len(c.AllowOrigins) == 0 {
        c.AllowOrigins = []string{"*"}
    }
    return cors.New(c)
}
