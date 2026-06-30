package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"desafio-rate-limiter/internal/config"
	"desafio-rate-limiter/internal/limiter"
	"desafio-rate-limiter/internal/middleware"

	"github.com/redis/go-redis/v9"
)

func main() {
	cfg := config.Load()

	storage := buildStorage(cfg)

	rateLimiter := limiter.New(storage, limiter.Config{
		IPLimit:           cfg.IPMaxRequests,
		DefaultTokenLimit: cfg.TokenMaxRequests,
		TokenLimits:       cfg.TokenLimits,
		BlockDuration:     cfg.BlockDuration,
	})

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("request ok\n"))
	})

	handler := middleware.RateLimiter(rateLimiter)(mux)

	log.Printf("rate limiter ativo (estratégia=%s, ip=%d req/s, token=%d req/s, bloqueio=%s)",
		cfg.StorageStrategy, cfg.IPMaxRequests, cfg.TokenMaxRequests, cfg.BlockDuration)
	log.Printf("servidor ouvindo na porta %s", cfg.WebServerPort)
	if err := http.ListenAndServe(":"+cfg.WebServerPort, handler); err != nil {
		log.Fatal(err)
	}
}

// buildStorage seleciona a estratégia de persistência (Strategy pattern).
// Trocar de Redis para outro mecanismo é só uma questão de configuração.
func buildStorage(cfg *config.Config) limiter.Storage {
	switch cfg.StorageStrategy {
	case "memory":
		log.Println("usando estratégia de persistência: memória")
		return limiter.NewMemoryStorage()
	default:
		client := redis.NewClient(&redis.Options{
			Addr:     cfg.RedisAddr,
			Password: cfg.RedisPassword,
			DB:       cfg.RedisDB,
		})
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := client.Ping(ctx).Err(); err != nil {
			log.Fatalf("erro ao conectar no Redis (%s): %v", cfg.RedisAddr, err)
		}
		log.Printf("usando estratégia de persistência: redis (%s)", cfg.RedisAddr)
		return limiter.NewRedisStorage(client)
	}
}
