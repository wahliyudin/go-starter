package middleware

import (
    "net/http"
    "strings"

    "github.com/gin-gonic/gin"

    "github.com/wahliyudin/go-starter/internal/delivery/http/response"
    jwtpkg "github.com/wahliyudin/go-starter/internal/pkg/jwt"
    "github.com/wahliyudin/go-starter/internal/pkg/util"
)

const UserIDKey = "user_id"

func Auth(jwt *jwtpkg.Manager) gin.HandlerFunc {
    return func(c *gin.Context) {
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
            response.Error(c, http.StatusUnauthorized, "unauthorized", "missing bearer token", nil)
            c.Abort()
            return
        }

        token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
        userID, err := jwt.Parse(token)
        if err != nil {
            response.Error(c, http.StatusUnauthorized, "unauthorized", "invalid token", nil)
            c.Abort()
            return
        }

        c.Set(UserIDKey, userID)
        ctx := util.WithUserID(c.Request.Context(), userID)
        c.Request = c.Request.WithContext(ctx)

        c.Next()
    }
}
