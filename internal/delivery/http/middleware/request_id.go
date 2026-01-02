package middleware

import (
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"

    "github.com/wahliyudin/go-starter/internal/pkg/util"
)

const RequestIDHeader = "X-Request-ID"

func RequestID() gin.HandlerFunc {
    return func(c *gin.Context) {
        reqID := c.GetHeader(RequestIDHeader)
        if reqID == "" {
            reqID = uuid.NewString()
        }

        c.Set("request_id", reqID)
        c.Header(RequestIDHeader, reqID)

        ctx := util.WithRequestID(c.Request.Context(), reqID)
        c.Request = c.Request.WithContext(ctx)

        c.Next()
    }
}
