package util

import "context"

type ctxKey string

const (
    requestIDKey ctxKey = "request_id"
    userIDKey    ctxKey = "user_id"
)

func WithRequestID(ctx context.Context, id string) context.Context {
    return context.WithValue(ctx, requestIDKey, id)
}

func RequestIDFromContext(ctx context.Context) string {
    val := ctx.Value(requestIDKey)
    if id, ok := val.(string); ok {
        return id
    }
    return ""
}

func WithUserID(ctx context.Context, id uint) context.Context {
    return context.WithValue(ctx, userIDKey, id)
}

func UserIDFromContext(ctx context.Context) (uint, bool) {
    val := ctx.Value(userIDKey)
    id, ok := val.(uint)
    return id, ok
}
