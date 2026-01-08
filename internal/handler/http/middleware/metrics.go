package middleware

import (
	"net/http"
	"strconv"
	"time"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/logger"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/metrics"
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
)

func MetricsAndLogging(log logger.Logger, m *metrics.HTTPMetrics) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			ww := chimw.NewWrapResponseWriter(w, r.ProtoMajor)
			next.ServeHTTP(ww, r)

			dur := time.Since(start)
			status := ww.Status()

			pattern := chi.RouteContext(r.Context()).RoutePattern()
			if pattern == "" {
				pattern = r.URL.Path
			}

			m.RequestsTotal.WithLabelValues(r.Method, pattern, strconv.Itoa(status)).Inc()
			m.RequestDuration.WithLabelValues(pattern).Observe(dur.Seconds())

			log.Info("http request",
				"method", r.Method,
				"path", pattern,
				"status", status,
				"duration", dur.String(),
			)
		})
	}
}
