package middleware

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "github.com/rs/zerolog"

    "github.com/wahliyudin/go-starter/internal/delivery/http/response"
)

func Recovery(log zerolog.Logger) gin.HandlerFunc {
    return func(c *gin.Context) {
        defer func() {
            if rec := recover(); rec != nil {
                log.Error().Interface("panic", rec).Msg("panic recovered")
                response.Error(c, http.StatusInternalServerError, "panic", "unexpected server error", nil)
                c.Abort()
            }
        }()
        c.Next()
    }
}
