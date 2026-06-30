package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"desafio-rate-limiter/internal/limiter"

	"github.com/stretchr/testify/assert"
)

func okHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
}

func doReq(handler http.Handler, remoteAddr, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = remoteAddr
	if token != "" {
		req.Header.Set(TokenHeader, token)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestRateLimiter_IP_Returns429WithExactMessage(t *testing.T) {
	l := limiter.New(limiter.NewMemoryStorage(), limiter.Config{IPLimit: 2, BlockDuration: time.Minute})
	handler := RateLimiter(l)(okHandler())

	for i := 0; i < 2; i++ {
		rec := doReq(handler, "1.2.3.4:5555", "")
		assert.Equal(t, http.StatusOK, rec.Code, "req %d deveria passar", i+1)
	}

	rec := doReq(handler, "1.2.3.4:5555", "")
	assert.Equal(t, http.StatusTooManyRequests, rec.Code)
	assert.Equal(t,
		"you have reached the maximum number of requests or actions allowed within a certain time frame",
		rec.Body.String(),
		"o corpo deve ser exatamente a mensagem do enunciado")
}

func TestRateLimiter_TokenTakesPrecedenceOverIP(t *testing.T) {
	// IP limit = 1, mas o token permite 3/s -> deve valer o do token.
	l := limiter.New(limiter.NewMemoryStorage(), limiter.Config{
		IPLimit:           1,
		DefaultTokenLimit: 3,
		BlockDuration:     time.Minute,
	})
	handler := RateLimiter(l)(okHandler())

	for i := 0; i < 3; i++ {
		rec := doReq(handler, "9.9.9.9:1234", "my-token")
		assert.Equal(t, http.StatusOK, rec.Code, "req %d com token deveria passar", i+1)
	}

	rec := doReq(handler, "9.9.9.9:1234", "my-token")
	assert.Equal(t, http.StatusTooManyRequests, rec.Code, "4ª com token deveria bloquear")
}

func TestRateLimiter_PerTokenOverride(t *testing.T) {
	l := limiter.New(limiter.NewMemoryStorage(), limiter.Config{
		IPLimit:           1,
		DefaultTokenLimit: 2,
		TokenLimits:       map[string]int{"vip": 5},
		BlockDuration:     time.Minute,
	})
	handler := RateLimiter(l)(okHandler())

	// token "vip" tem limite 5, acima do default 2.
	for i := 0; i < 5; i++ {
		rec := doReq(handler, "8.8.8.8:1", "vip")
		assert.Equal(t, http.StatusOK, rec.Code, "req %d do vip deveria passar", i+1)
	}
	rec := doReq(handler, "8.8.8.8:1", "vip")
	assert.Equal(t, http.StatusTooManyRequests, rec.Code)
}
