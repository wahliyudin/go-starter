package response

import (
    "context"
    "errors"
    "net/http"

    "github.com/gin-gonic/gin"

    "github.com/wahliyudin/go-starter/internal/pkg/breaker"
    "github.com/wahliyudin/go-starter/internal/pkg/util"
)

func HandleError(c *gin.Context, err error) {
    switch {
    case errors.Is(err, util.ErrNotFound):
        Error(c, http.StatusNotFound, "not_found", "resource not found", nil)
    case errors.Is(err, util.ErrInvalidCredentials):
        Error(c, http.StatusUnauthorized, "invalid_credentials", "invalid credentials", nil)
    case errors.Is(err, util.ErrEmailAlreadyExists):
        Error(c, http.StatusConflict, "email_exists", "email already exists", nil)
    case errors.Is(err, breaker.ErrCircuitOpen):
        Error(c, http.StatusServiceUnavailable, "circuit_open", "service temporarily unavailable", nil)
    case errors.Is(err, context.DeadlineExceeded):
        Error(c, http.StatusGatewayTimeout, "timeout", "request timed out", nil)
    case errors.Is(err, context.Canceled):
        Error(c, http.StatusRequestTimeout, "canceled", "request canceled", nil)
    default:
        Error(c, http.StatusInternalServerError, "internal_error", "internal server error", nil)
    }
}
