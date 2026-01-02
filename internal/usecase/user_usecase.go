package usecase

import (
    "context"

    "github.com/rs/zerolog"

    "github.com/wahliyudin/go-starter/internal/domain/entity"
    "github.com/wahliyudin/go-starter/internal/domain/port"
)

type UserUsecase struct {
    users port.UserRepository
    log   zerolog.Logger
}

func NewUserUsecase(users port.UserRepository, log zerolog.Logger) *UserUsecase {
    return &UserUsecase{users: users, log: log}
}

func (u *UserUsecase) GetByID(ctx context.Context, id uint) (*entity.User, error) {
    return u.users.FindByID(ctx, id)
}
