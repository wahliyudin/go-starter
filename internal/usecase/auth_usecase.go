package usecase

import (
    "context"
    "errors"

    "github.com/rs/zerolog"
    "golang.org/x/crypto/bcrypt"

    "github.com/wahliyudin/go-starter/internal/domain/entity"
    "github.com/wahliyudin/go-starter/internal/domain/port"
    jwtpkg "github.com/wahliyudin/go-starter/internal/pkg/jwt"
    "github.com/wahliyudin/go-starter/internal/pkg/util"
)

type AuthUsecase struct {
    users port.UserRepository
    tx    port.TxManager
    jwt   *jwtpkg.Manager
    log   zerolog.Logger
}

func NewAuthUsecase(users port.UserRepository, tx port.TxManager, jwt *jwtpkg.Manager, log zerolog.Logger) *AuthUsecase {
    return &AuthUsecase{users: users, tx: tx, jwt: jwt, log: log}
}

func (u *AuthUsecase) Register(ctx context.Context, input port.RegisterInput) (*entity.User, error) {
    existing, err := u.users.FindByEmail(ctx, input.Email)
    if err == nil && existing != nil {
        return nil, util.ErrEmailAlreadyExists
    }
    if err != nil && !errors.Is(err, util.ErrNotFound) {
        return nil, err
    }

    hashed, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
    if err != nil {
        return nil, err
    }

    user := entity.User{
        Email:        input.Email,
        PasswordHash: string(hashed),
    }
    profile := entity.Profile{
        FullName: input.FullName,
    }

    if err := u.tx.WithinTransaction(ctx, func(ctx context.Context) error {
        if err := u.users.Create(ctx, &user); err != nil {
            return err
        }
        profile.UserID = user.ID
        if err := u.users.CreateProfile(ctx, &profile); err != nil {
            return err
        }
        return nil
    }); err != nil {
        return nil, err
    }

    user.Profile = profile

    return &user, nil
}

func (u *AuthUsecase) Login(ctx context.Context, input port.LoginInput) (port.AuthToken, error) {
    user, err := u.users.FindByEmail(ctx, input.Email)
    if err != nil {
        if errors.Is(err, util.ErrNotFound) {
            return port.AuthToken{}, util.ErrInvalidCredentials
        }
        return port.AuthToken{}, err
    }

    if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)); err != nil {
        return port.AuthToken{}, util.ErrInvalidCredentials
    }

    token, exp, err := u.jwt.Generate(user.ID)
    if err != nil {
        return port.AuthToken{}, err
    }

    return port.AuthToken{AccessToken: token, ExpiresAt: exp}, nil
}

func (u *AuthUsecase) Me(ctx context.Context, userID uint) (*entity.User, error) {
    return u.users.FindByID(ctx, userID)
}
