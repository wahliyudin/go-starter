package gorm

import (
    "context"

    "gorm.io/gorm"
)

type txKey struct{}

var txKeyInstance = txKey{}

type TxManager struct {
    db *gorm.DB
}

func NewTxManager(db *gorm.DB) *TxManager {
    return &TxManager{db: db}
}

func (t *TxManager) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
    return t.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
        txCtx := context.WithValue(ctx, txKeyInstance, tx)
        return fn(txCtx)
    })
}

// DBFromContext returns a transactional *gorm.DB if present in the context.
func DBFromContext(ctx context.Context, base *gorm.DB) *gorm.DB {
    if tx, ok := ctx.Value(txKeyInstance).(*gorm.DB); ok {
        return tx
    }
    return base
}
