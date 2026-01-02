package port

import (
    "context"
    "time"

    "github.com/wahliyudin/go-starter/internal/domain/entity"
)

type AuthUsecase interface {
    Register(ctx context.Context, input RegisterInput) (*entity.User, error)
    Login(ctx context.Context, input LoginInput) (AuthToken, error)
    Me(ctx context.Context, userID uint) (*entity.User, error)
}

type UserUsecase interface {
    GetByID(ctx context.Context, id uint) (*entity.User, error)
}

type DashboardUsecase interface {
    GetOverview(ctx context.Context) (DashboardOverview, error)
}

type RegisterInput struct {
    Email    string
    Password string
    FullName string
}

type LoginInput struct {
    Email    string
    Password string
}

type AuthToken struct {
    AccessToken string
    ExpiresAt   time.Time
}

type DashboardOverview struct {
    UserCount  int64
    OrderCount int64
    Degraded   bool
    Errors     []string
    Generated  time.Time
}
