package middleware

import (
	"net"
	"net/http"
	"strings"

	"desafio-rate-limiter/internal/limiter"
)

// TooManyRequestsMessage é a mensagem exata exigida quando o limite é excedido.
const TooManyRequestsMessage = "you have reached the maximum number of requests or actions allowed within a certain time frame"

// TokenHeader é o header onde o token de acesso é informado.
const TokenHeader = "API_KEY"

// RateLimiter retorna um middleware HTTP que aplica o rate limiting.
// Toda a decisão fica no pacote limiter; aqui só extraímos IP/token do
// request e traduzimos o resultado para HTTP (desacoplamento).
func RateLimiter(l *limiter.Limiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := clientIP(r)
			token := r.Header.Get(TokenHeader)

			allowed, err := l.Allow(r.Context(), ip, token)
			if err != nil {
				http.Error(w, "internal error", http.StatusInternalServerError)
				return
			}

			if !allowed {
				w.Header().Set("Content-Type", "text/plain; charset=utf-8")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(TooManyRequestsMessage))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// clientIP extrai o IP do solicitante, considerando X-Forwarded-For (proxy).
func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return strings.TrimSpace(strings.Split(xff, ",")[0])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
