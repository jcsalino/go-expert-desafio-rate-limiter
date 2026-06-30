package config

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config reúne todas as definições do rate limiter, vindas de variáveis de
// ambiente (ou de um arquivo .env na raiz).
type Config struct {
	WebServerPort   string
	StorageStrategy string // "redis" (default) ou "memory"

	IPMaxRequests    int
	TokenMaxRequests int
	BlockDuration    time.Duration
	TokenLimits      map[string]int

	RedisAddr     string
	RedisPassword string
	RedisDB       int
}

func Load() *Config {
	_ = godotenv.Load() // carrega .env da raiz, se existir

	return &Config{
		WebServerPort:   getEnv("WEB_SERVER_PORT", "8080"),
		StorageStrategy: getEnv("STORAGE_STRATEGY", "redis"),

		IPMaxRequests:    getEnvInt("RATE_LIMITER_IP_MAX_REQUESTS", 10),
		TokenMaxRequests: getEnvInt("RATE_LIMITER_TOKEN_MAX_REQUESTS", 100),
		BlockDuration:    getEnvDuration("RATE_LIMITER_BLOCK_DURATION", 5*time.Minute),
		TokenLimits:      parseTokenLimits(os.Getenv("RATE_LIMITER_TOKEN_LIMITS")),

		RedisAddr:     getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		RedisDB:       getEnvInt("REDIS_DB", 0),
	}
}

// parseTokenLimits converte "tokenA:100,tokenB:50" em um mapa token->limite.
func parseTokenLimits(raw string) map[string]int {
	limits := make(map[string]int)
	for _, pair := range strings.Split(raw, ",") {
		pair = strings.TrimSpace(pair)
		if pair == "" {
			continue
		}
		parts := strings.SplitN(pair, ":", 2)
		if len(parts) != 2 {
			continue
		}
		token := strings.TrimSpace(parts[0])
		limit, err := strconv.Atoi(strings.TrimSpace(parts[1]))
		if err != nil || token == "" {
			continue
		}
		limits[token] = limit
	}
	return limits
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}
