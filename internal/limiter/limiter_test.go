package limiter

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// clock controlável para tornar os testes determinísticos.
type fakeClock struct{ t time.Time }

func (c *fakeClock) Now() time.Time      { return c.t }
func (c *fakeClock) Advance(d time.Duration) { c.t = c.t.Add(d) }

func newTestLimiter(cfg Config) (*Limiter, *fakeClock) {
	clock := &fakeClock{t: time.Unix(0, 0)}
	storage := NewMemoryStorage()
	storage.now = clock.Now
	return New(storage, cfg), clock
}

func allowN(t *testing.T, l *Limiter, ip, token string, n int) []bool {
	t.Helper()
	results := make([]bool, n)
	for i := 0; i < n; i++ {
		allowed, err := l.Allow(context.Background(), ip, token)
		require.NoError(t, err)
		results[i] = allowed
	}
	return results
}

func TestLimiter_IP_BlocksAfterLimit(t *testing.T) {
	l, _ := newTestLimiter(Config{IPLimit: 5, BlockDuration: time.Minute})

	results := allowN(t, l, "1.1.1.1", "", 6)

	// 5 primeiras permitidas, a 6ª excede e é bloqueada.
	for i := 0; i < 5; i++ {
		assert.True(t, results[i], "requisição %d deveria ser permitida", i+1)
	}
	assert.False(t, results[5], "6ª requisição deveria ser bloqueada (429)")

	// Já bloqueado: novas requisições continuam negadas.
	allowed, err := l.Allow(context.Background(), "1.1.1.1", "")
	require.NoError(t, err)
	assert.False(t, allowed)
}

func TestLimiter_TokenTakesPrecedenceOverIP(t *testing.T) {
	// IP permite só 2/s, mas o token default permite 5/s.
	l, _ := newTestLimiter(Config{IPLimit: 2, DefaultTokenLimit: 5, BlockDuration: time.Minute})

	// Com token presente, vale o limite do token (5), não o do IP (2).
	results := allowN(t, l, "1.1.1.1", "abc", 5)
	for i, ok := range results {
		assert.True(t, ok, "requisição %d com token deveria ser permitida (limite do token)", i+1)
	}
	// 6ª com token excede o limite do token.
	allowed, _ := l.Allow(context.Background(), "1.1.1.1", "abc")
	assert.False(t, allowed)
}

func TestLimiter_PerTokenOverride(t *testing.T) {
	// Token "vip" tem limite específico maior que o default.
	l, _ := newTestLimiter(Config{
		IPLimit:           10,
		DefaultTokenLimit: 5,
		TokenLimits:       map[string]int{"vip": 100},
		BlockDuration:     time.Minute,
	})

	results := allowN(t, l, "1.1.1.1", "vip", 100)
	for i, ok := range results {
		assert.True(t, ok, "requisição %d do token vip deveria passar", i+1)
	}
	allowed, _ := l.Allow(context.Background(), "1.1.1.1", "vip")
	assert.False(t, allowed, "101ª do token vip deveria bloquear")
}

func TestLimiter_TokenAndIPAreIndependent(t *testing.T) {
	l, _ := newTestLimiter(Config{IPLimit: 1, DefaultTokenLimit: 1, BlockDuration: time.Minute})

	// Esgota o IP.
	assert.True(t, allowN(t, l, "9.9.9.9", "", 1)[0])
	blocked, _ := l.Allow(context.Background(), "9.9.9.9", "")
	assert.False(t, blocked)

	// O token, mesmo do mesmo IP, tem contagem própria.
	allowed, _ := l.Allow(context.Background(), "9.9.9.9", "tok")
	assert.True(t, allowed, "token não deveria herdar o bloqueio do IP")
}

func TestLimiter_BlockExpiresAndWindowResets(t *testing.T) {
	l, clock := newTestLimiter(Config{IPLimit: 2, BlockDuration: 5 * time.Minute})

	// Excede e bloqueia.
	allowN(t, l, "2.2.2.2", "", 3)
	allowed, _ := l.Allow(context.Background(), "2.2.2.2", "")
	assert.False(t, allowed)

	// Passa o tempo de bloqueio -> volta a permitir.
	clock.Advance(6 * time.Minute)
	allowed, err := l.Allow(context.Background(), "2.2.2.2", "")
	require.NoError(t, err)
	assert.True(t, allowed, "após expirar o bloqueio deveria permitir de novo")
}
