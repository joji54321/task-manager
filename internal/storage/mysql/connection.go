package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"taskmanager/internal/config"
	"time"

	gormmysql "gorm.io/driver/mysql"

	"gorm.io/gorm"
)

const connectTimeout = 5 * time.Second

type DB struct {
	gorm *gorm.DB
	sql  *sql.DB
}

func New(cfg *config.MySQL) (*DB, error) {
	gormDB, err := gorm.Open(
		gormmysql.Open(cfg.DSN()),
		&gorm.Config{},
	)
	if err != nil {
		return nil, fmt.Errorf("open mysql2: %w", err)
	}

	sqlDB, err := gormDB.DB()
	if err != nil {
		return nil, fmt.Errorf("get sql db: %w", err)
	}

	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(time.Hour)
	sqlDB.SetConnMaxIdleTime(10 * time.Minute)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		connectTimeout,
	)
	defer cancel()

	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()

		return nil, fmt.Errorf("ping mysql2: %w", err)
	}

	return &DB{
		gorm: gormDB,
		sql:  sqlDB,
	}, nil
}

func (d *DB) Close() error {
	if d == nil || d.sql == nil {
		return nil
	}

	return d.sql.Close()
}

func (d *DB) Gorm() *gorm.DB {
	return d.gorm
}
