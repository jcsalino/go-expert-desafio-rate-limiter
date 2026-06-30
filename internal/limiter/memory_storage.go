package limiter

import (
	"context"
	"sync"
	"time"
)

// MemoryStorage é uma implementação em memória da Storage. Serve como exemplo
// de troca de estratégia (Strategy) e é usada nos testes unitários.
// Não é adequada para produção/multi-instância (use o Redis).
type MemoryStorage struct {
	mu       sync.Mutex
	counters map[string]*memoryCounter
	blocks   map[string]time.Time
	// now permite controlar o tempo nos testes; em produção é time.Now.
	now func() time.Time
}

type memoryCounter struct {
	count     int64
	expiresAt time.Time
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		counters: make(map[string]*memoryCounter),
		blocks:   make(map[string]time.Time),
		now:      time.Now,
	}
}

func (m *MemoryStorage) Increment(_ context.Context, key string, window time.Duration) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := m.now()
	c, ok := m.counters[key]
	if !ok || now.After(c.expiresAt) {
		c = &memoryCounter{expiresAt: now.Add(window)}
		m.counters[key] = c
	}
	c.count++
	return c.count, nil
}

func (m *MemoryStorage) IsBlocked(_ context.Context, key string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	until, ok := m.blocks[key]
	if !ok {
		return false, nil
	}
	if m.now().After(until) {
		delete(m.blocks, key)
		return false, nil
	}
	return true, nil
}

func (m *MemoryStorage) Block(_ context.Context, key string, duration time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.blocks[key] = m.now().Add(duration)
	return nil
}
