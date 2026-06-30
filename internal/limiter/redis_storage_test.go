package limiter

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestRedis conecta ao Redis indicado por REDIS_ADDR. Se a variável não
// estiver definida, o teste de integração é pulado (rode via docker compose).
func newTestRedis(t *testing.T) *redis.Client {
	t.Helper()
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		t.Skip("REDIS_ADDR não definido; pulando teste de integração com Redis")
	}
	client := redis.NewClient(&redis.Options{Addr: addr})
	require.NoError(t, client.Ping(context.Background()).Err())
	require.NoError(t, client.FlushDB(context.Background()).Err())
	t.Cleanup(func() { _ = client.Close() })
	return client
}

func TestRedisStorage_IncrementAndBlock(t *testing.T) {
	storage := NewRedisStorage(newTestRedis(t))
	ctx := context.Background()

	for i := 1; i <= 3; i++ {
		count, err := storage.Increment(ctx, "k", time.Minute)
		require.NoError(t, err)
		assert.Equal(t, int64(i), count)
	}

	blocked, err := storage.IsBlocked(ctx, "k")
	require.NoError(t, err)
	assert.False(t, blocked)

	require.NoError(t, storage.Block(ctx, "k", time.Minute))

	blocked, err = storage.IsBlocked(ctx, "k")
	require.NoError(t, err)
	assert.True(t, blocked)
}

func TestRedisStorage_WindowExpires(t *testing.T) {
	storage := NewRedisStorage(newTestRedis(t))
	ctx := context.Background()

	count, err := storage.Increment(ctx, "win", time.Second)
	require.NoError(t, err)
	assert.Equal(t, int64(1), count)

	// Após a janela, o contador zera.
	time.Sleep(1200 * time.Millisecond)
	count, err = storage.Increment(ctx, "win", time.Second)
	require.NoError(t, err)
	assert.Equal(t, int64(1), count, "o contador deveria reiniciar após a janela")
}

func TestRedisStorage_WithLimiter_Precedence(t *testing.T) {
	l := New(NewRedisStorage(newTestRedis(t)), Config{
		IPLimit:           2,
		DefaultTokenLimit: 5,
		BlockDuration:     time.Minute,
	})
	ctx := context.Background()

	// Token tem precedência: 5 permitidas mesmo com IP limit = 2.
	for i := 0; i < 5; i++ {
		allowed, err := l.Allow(ctx, "1.1.1.1", "tok")
		require.NoError(t, err)
		assert.True(t, allowed, "req %d com token deveria passar", i+1)
	}
	allowed, err := l.Allow(ctx, "1.1.1.1", "tok")
	require.NoError(t, err)
	assert.False(t, allowed, "6ª com token deveria bloquear (limite do token = 5)")
}
