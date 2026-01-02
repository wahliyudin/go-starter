package db

import (
    "log"
    "os"
    "time"

    "github.com/rs/zerolog"
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
    gormLogger "gorm.io/gorm/logger"

    "github.com/wahliyudin/go-starter/internal/config"
)

func NewGorm(cfg config.DBConfig, logg zerolog.Logger) (*gorm.DB, error) {
    gormLog := gormLogger.New(
        log.New(os.Stdout, "gorm: ", log.LstdFlags),
        gormLogger.Config{
            SlowThreshold:             time.Second,
            LogLevel:                  gormLogger.Warn,
            IgnoreRecordNotFoundError: true,
            Colorful:                  false,
        },
    )

    db, err := gorm.Open(postgres.Open(cfg.DSN), &gorm.Config{Logger: gormLog})
    if err != nil {
        logg.Error().Err(err).Msg("failed to open database")
        return nil, err
    }

    sqlDB, err := db.DB()
    if err != nil {
        logg.Error().Err(err).Msg("failed to get sql db")
        return nil, err
    }

    if cfg.MaxOpenConns > 0 {
        sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
    }
    if cfg.MaxIdleConns > 0 {
        sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
    }
    if cfg.ConnMaxLifetime > 0 {
        sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)
    }

    return db, nil
}
