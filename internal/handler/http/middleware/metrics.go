package middleware

import (
	"net/http"
	"strconv"
	"time"

	"log/slog"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/logger"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	httpRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "path", "status"},
	)

	httpRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Duration of HTTP requests.",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"path"},
	)
)

func MetricsAndLogging(log logger.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			next.ServeHTTP(ww, r)

			dur := time.Since(start)
			status := ww.Status()
			pattern := chi.RouteContext(r.Context()).RoutePattern()
			if pattern == "" {
				pattern = r.URL.Path
			}
			httpRequestsTotal.WithLabelValues(r.Method, pattern, strconv.Itoa(status)).Inc()
			httpRequestDuration.WithLabelValues(pattern).Observe(dur.Seconds())

			log.Info("http request",
				slog.String("method", r.Method),
				slog.String("path", pattern),
				slog.Int("status", status),
				slog.Duration("duration", dur),
			)
		})
	}
}

