package middleware

import (
    "time"

    "github.com/gin-gonic/gin"
    "github.com/rs/zerolog"

    "github.com/wahliyudin/go-starter/internal/pkg/util"
)

func Logging(log zerolog.Logger) gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        c.Next()

        latency := time.Since(start)
        reqID := util.RequestIDFromContext(c.Request.Context())

        log.Info().
            Str("request_id", reqID).
            Str("method", c.Request.Method).
            Str("path", c.FullPath()).
            Int("status", c.Writer.Status()).
            Str("client_ip", c.ClientIP()).
            Dur("latency", latency).
            Msg("http request")
    }
}
