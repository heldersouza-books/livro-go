package main

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

type rateLimiter struct {
	mu       sync.Mutex
	limiters map[string]*rate.Limiter
}

func novoRateLimiter() *rateLimiter {
	return &rateLimiter{
		limiters: make(map[string]*rate.Limiter),
	}
}

func (rl *rateLimiter) obter(ip string) *rate.Limiter {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	l, ok := rl.limiters[ip]
	if !ok {
		l = rate.NewLimiter(rate.Limit(5), 3) // 5 req/s, burst 3
		rl.limiters[ip] = l
	}
	return l
}

func rateLimitMiddleware(
	next http.Handler,
	rl *rateLimiter,
) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			ip := r.RemoteAddr
			if idx := strings.LastIndex(ip, ":"); idx >= 0 {
				ip = ip[:idx]
			}
			if !rl.obter(ip).Allow() {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusTooManyRequests)
				fmt.Fprintln(w, `{"erro":"muitas requisicoes"}`)
				return
			}
			next.ServeHTTP(w, r)
		},
	)
}

func processarHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	select {
	case <-r.Context().Done():
		http.Error(
			w, "requisicao cancelada",
			http.StatusServiceUnavailable,
		)
		return
	case <-time.After(100 * time.Millisecond):
	}
	fmt.Fprintln(w, `{"status":"processado"}`)
}
