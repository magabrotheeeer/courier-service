package middleware

import (
	"net/http"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/logger"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/metrics"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/pkg/rlimiter"
)

func RateLimiter(log logger.Logger, m *metrics.HTTPMetrics, rate *rlimiter.TokenBucket) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !rate.Allow() {
				m.RateLimitExceeded.Inc()
				log.Warn("rate limit exceeded for %s", r.URL.Path)
				w.WriteHeader(http.StatusTooManyRequests)
				w.Write([]byte("Rate limit exceeded"))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
