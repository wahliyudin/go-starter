package port

import (
    "context"

    "github.com/wahliyudin/go-starter/internal/domain/entity"
)

type UserRepository interface {
    Create(ctx context.Context, user *entity.User) error
    CreateProfile(ctx context.Context, profile *entity.Profile) error
    FindByEmail(ctx context.Context, email string) (*entity.User, error)
    FindByID(ctx context.Context, id uint) (*entity.User, error)
    Count(ctx context.Context) (int64, error)
}

type OrderRepository interface {
    Count(ctx context.Context) (int64, error)
}
