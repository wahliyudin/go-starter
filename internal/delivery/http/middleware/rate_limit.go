package middleware

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "golang.org/x/time/rate"

    "github.com/wahliyudin/go-starter/internal/config"
    "github.com/wahliyudin/go-starter/internal/delivery/http/response"
)

func RateLimit(cfg config.RateLimitConfig) gin.HandlerFunc {
    if cfg.RPS <= 0 {
        return func(c *gin.Context) { c.Next() }
    }

    limiter := rate.NewLimiter(rate.Limit(cfg.RPS), cfg.Burst)

    return func(c *gin.Context) {
        if !limiter.Allow() {
            response.Error(c, http.StatusTooManyRequests, "rate_limited", "too many requests", nil)
            c.Abort()
            return
        }
        c.Next()
    }
}
