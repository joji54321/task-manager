package redis

import (
	"context"
	"fmt"
	"taskmanager/internal/config"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

const connectTimeout = 5 * time.Second

type DB struct {
	client *goredis.Client
}

func New(cfg *config.Redis) (*DB, error) {
	client := goredis.NewClient(&goredis.Options{
		Addr:     cfg.Address(),
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), connectTimeout)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()

		return nil, fmt.Errorf("ping redis: %w", err)
	}

	return &DB{
		client: client,
	}, nil
}

func (d *DB) Close() error {
	if d == nil || d.client == nil {
		return nil
	}

	return d.client.Close()
}

func (d *DB) Client() *goredis.Client {
	return d.client
}
