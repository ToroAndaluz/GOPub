package redis

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"

	"primsvc/internal/config"
	"primsvc/internal/repositories/cache"
)

type Repository struct {
	client *redis.Client
}

func NewRepository() cache.Repository {
	return &Repository{
		client: redis.NewClient(
			&redis.Options{
				Addr:     config.RedisHost + ":" + config.RedisPort,
				Username: config.RedisUser,
				Password: config.RedisPass,
				DB:       config.RedisDB,
			},
		),
	}
}

func (r *Repository) GetCache(key string) (string, error) {
	return r.client.Get(context.Background(), key).Result()
}

func (r *Repository) SetCache(key string, value string) error {
	return r.client.Set(context.Background(), key, value, time.Minute).Err()
}

func (r *Repository) DeleteCache(key string) error {
	return r.client.Del(context.Background(), key).Err()
}
