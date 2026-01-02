package gorm

import (
    "context"

    "github.com/rs/zerolog"
    "gorm.io/gorm"

    "github.com/wahliyudin/go-starter/internal/domain/entity"
)

type OrderRepository struct {
    db  *gorm.DB
    log zerolog.Logger
}

func NewOrderRepository(db *gorm.DB, log zerolog.Logger) *OrderRepository {
    return &OrderRepository{db: db, log: log}
}

func (r *OrderRepository) Count(ctx context.Context) (int64, error) {
    var count int64
    err := DBFromContext(ctx, r.db).WithContext(ctx).Model(&entity.Order{}).Count(&count).Error
    if err != nil {
        return 0, err
    }
    return count, nil
}
