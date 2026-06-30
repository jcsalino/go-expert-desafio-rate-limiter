package limiter

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	counterPrefix = "ratelimiter:count:"
	blockPrefix   = "ratelimiter:block:"
)

// RedisStorage é a implementação padrão da Storage usando Redis.
type RedisStorage struct {
	client *redis.Client
}

func NewRedisStorage(client *redis.Client) *RedisStorage {
	return &RedisStorage{client: client}
}

func (r *RedisStorage) Increment(ctx context.Context, key string, window time.Duration) (int64, error) {
	redisKey := counterPrefix + key

	count, err := r.client.Incr(ctx, redisKey).Result()
	if err != nil {
		return 0, err
	}

	// Define o TTL da janela somente na primeira requisição da janela atual,
	// para que o contador zere automaticamente ao expirar.
	if count == 1 {
		if err := r.client.Expire(ctx, redisKey, window).Err(); err != nil {
			return 0, err
		}
	}

	return count, nil
}

func (r *RedisStorage) IsBlocked(ctx context.Context, key string) (bool, error) {
	exists, err := r.client.Exists(ctx, blockPrefix+key).Result()
	if err != nil {
		return false, err
	}
	return exists > 0, nil
}

func (r *RedisStorage) Block(ctx context.Context, key string, duration time.Duration) error {
	return r.client.Set(ctx, blockPrefix+key, 1, duration).Err()
}
