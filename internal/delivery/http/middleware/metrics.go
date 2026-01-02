package middleware

import (
    "time"

    "github.com/gin-gonic/gin"

    "github.com/wahliyudin/go-starter/internal/pkg/metrics"
)

func Metrics(m *metrics.Metrics) gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        c.Next()

        path := c.FullPath()
        if path == "" {
            path = c.Request.URL.Path
        }

        m.ObserveHTTP(c.Request.Method, path, c.Writer.Status(), time.Since(start))
    }
}
