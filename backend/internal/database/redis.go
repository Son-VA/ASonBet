package database

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// NewRedisClient : Initialize a Redis client & verify connectivity
func NewRedisClient(ctx context.Context, addr, password string) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       0,
	})

	if err := CheckRedisHealth(ctx, client); err != nil {
		_ = client.Close()
		return nil, err
	}

	return client, nil
}

// CheckRedisHealth : Verify that Redis is alive & responding, used by the /health HTTP endpoint
func CheckRedisHealth(ctx context.Context, client *redis.Client) error {
	pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	if err := client.Ping(pingCtx).Err(); err != nil {
		return fmt.Errorf("redis ping failed: %w", err)
	}

	return nil
}
