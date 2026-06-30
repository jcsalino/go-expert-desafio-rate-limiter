package limiter

import (
	"context"
	"time"
)

// window é a janela de contagem: o limite é "requisições por segundo".
const window = time.Second

// Config define os limites e o tempo de bloqueio do rate limiter.
type Config struct {
	// IPLimit é o máximo de requisições por segundo por IP.
	IPLimit int
	// DefaultTokenLimit é o limite por segundo aplicado a tokens sem override.
	DefaultTokenLimit int
	// TokenLimits são limites específicos por token (sobrepõem o default).
	TokenLimits map[string]int
	// BlockDuration é por quanto tempo a chave fica bloqueada ao exceder o limite.
	BlockDuration time.Duration
}

// Limiter contém a lógica de negócio do rate limiter, desacoplada do
// transporte (HTTP) e da persistência (Storage).
type Limiter struct {
	storage Storage
	config  Config
}

func New(storage Storage, config Config) *Limiter {
	if config.TokenLimits == nil {
		config.TokenLimits = map[string]int{}
	}
	return &Limiter{storage: storage, config: config}
}

// Allow decide se uma requisição é permitida.
//
// Regra de ouro: quando há token, o limite do token tem precedência sobre o IP.
func (l *Limiter) Allow(ctx context.Context, ip, token string) (bool, error) {
	if token != "" {
		return l.check(ctx, "token:"+token, l.tokenLimit(token))
	}
	return l.check(ctx, "ip:"+ip, l.config.IPLimit)
}

func (l *Limiter) tokenLimit(token string) int {
	if limit, ok := l.config.TokenLimits[token]; ok {
		return limit
	}
	return l.config.DefaultTokenLimit
}

func (l *Limiter) check(ctx context.Context, key string, limit int) (bool, error) {
	blocked, err := l.storage.IsBlocked(ctx, key)
	if err != nil {
		return false, err
	}
	if blocked {
		return false, nil
	}

	count, err := l.storage.Increment(ctx, key, window)
	if err != nil {
		return false, err
	}

	if count > int64(limit) {
		if err := l.storage.Block(ctx, key, l.config.BlockDuration); err != nil {
			return false, err
		}
		return false, nil
	}

	return true, nil
}
