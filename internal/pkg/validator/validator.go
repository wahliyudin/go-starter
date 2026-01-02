package validator

import (
    "errors"
    "fmt"
    "strings"

    playground "github.com/go-playground/validator/v10"
)

func FormatValidationErrors(err error) map[string]string {
    if err == nil {
        return nil
    }

    var ve playground.ValidationErrors
    if !errors.As(err, &ve) {
        return nil
    }

    out := make(map[string]string, len(ve))
    for _, fe := range ve {
        field := strings.ToLower(fe.Field())
        out[field] = messageForTag(fe.Tag(), fe.Param())
    }

    return out
}

func messageForTag(tag, param string) string {
    switch tag {
    case "required":
        return "is required"
    case "email":
        return "must be a valid email"
    case "min":
        return fmt.Sprintf("must be at least %s characters", param)
    case "max":
        return fmt.Sprintf("must be at most %s characters", param)
    case "gte":
        return fmt.Sprintf("must be greater than or equal to %s", param)
    default:
        return "is invalid"
    }
}
