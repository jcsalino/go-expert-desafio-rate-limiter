package limiter

import (
	"context"
	"time"
)

// Storage é a estratégia de persistência do rate limiter (Strategy pattern).
// Para trocar o Redis por outro mecanismo, basta fornecer outra implementação
// desta interface — a lógica de negócio do Limiter não muda.
type Storage interface {
	// Increment incrementa o contador da chave dentro de uma janela de tempo
	// e retorna o total acumulado na janela atual.
	Increment(ctx context.Context, key string, window time.Duration) (int64, error)

	// IsBlocked indica se a chave está atualmente bloqueada.
	IsBlocked(ctx context.Context, key string) (bool, error)

	// Block bloqueia a chave pelo período informado.
	Block(ctx context.Context, key string, duration time.Duration) error
}
