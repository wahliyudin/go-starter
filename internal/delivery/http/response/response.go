package response

import (
    "net/http"

    "github.com/gin-gonic/gin"
)

type ErrorResponse struct {
    Error     string      `json:"error"`
    Message   string      `json:"message"`
    Details   interface{} `json:"details,omitempty"`
    RequestID string      `json:"request_id,omitempty"`
}

func JSON(c *gin.Context, status int, payload interface{}) {
    c.JSON(status, payload)
}

func Error(c *gin.Context, status int, code, message string, details interface{}) {
    reqID, _ := c.Get("request_id")
    resp := ErrorResponse{
        Error:     code,
        Message:   message,
        Details:   details,
        RequestID: toString(reqID),
    }
    c.JSON(status, resp)
}

func ValidationError(c *gin.Context, details interface{}) {
    Error(c, http.StatusUnprocessableEntity, "validation_error", "validation failed", details)
}

func toString(val interface{}) string {
    if s, ok := val.(string); ok {
        return s
    }
    return ""
}
