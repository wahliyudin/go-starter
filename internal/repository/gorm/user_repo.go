package gorm

import (
    "context"
    "errors"

    "github.com/rs/zerolog"
    "gorm.io/gorm"

    "github.com/wahliyudin/go-starter/internal/domain/entity"
    "github.com/wahliyudin/go-starter/internal/pkg/util"
)

type UserRepository struct {
    db  *gorm.DB
    log zerolog.Logger
}

func NewUserRepository(db *gorm.DB, log zerolog.Logger) *UserRepository {
    return &UserRepository{db: db, log: log}
}

func (r *UserRepository) Create(ctx context.Context, user *entity.User) error {
    return DBFromContext(ctx, r.db).WithContext(ctx).Create(user).Error
}

func (r *UserRepository) CreateProfile(ctx context.Context, profile *entity.Profile) error {
    return DBFromContext(ctx, r.db).WithContext(ctx).Create(profile).Error
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*entity.User, error) {
    var user entity.User
    err := DBFromContext(ctx, r.db).WithContext(ctx).Preload("Profile").Where("email = ?", email).First(&user).Error
    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, util.ErrNotFound
    }
    if err != nil {
        return nil, err
    }
    return &user, nil
}

func (r *UserRepository) FindByID(ctx context.Context, id uint) (*entity.User, error) {
    var user entity.User
    err := DBFromContext(ctx, r.db).WithContext(ctx).Preload("Profile").First(&user, id).Error
    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, util.ErrNotFound
    }
    if err != nil {
        return nil, err
    }
    return &user, nil
}

func (r *UserRepository) Count(ctx context.Context) (int64, error) {
    var count int64
    err := DBFromContext(ctx, r.db).WithContext(ctx).Model(&entity.User{}).Count(&count).Error
    if err != nil {
        return 0, err
    }
    return count, nil
}
