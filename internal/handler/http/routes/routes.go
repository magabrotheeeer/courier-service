package routeshttp

import (
	commonhttp "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/http/common"
	courierhandler "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/http/courier"
	deliveryhandler "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/http/delivery"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/http/middleware"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/logger"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/metrics"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/pkg/rlimiter"
	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func RegisterRoutes(ch *courierhandler.CourierHandler, dh *deliveryhandler.DeliveryHandler, log logger.Logger, m *metrics.HTTPMetrics, rl *rlimiter.TokenBucket) *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.RateLimiter(log, m, rl))
	r.Use(middleware.MetricsAndLogging(log, m))
	// General
	r.Get("/ping", commonhttp.Ping)
	r.Head("/healthcheck", commonhttp.HealthCheck)

	// Courier
	r.Get("/courier/{id}", ch.GetCourier)
	r.Get("/couriers", ch.ListCouriers)
	r.Post("/courier", ch.CreateCourier)
	r.Put("/courier", ch.UpdateCourier)

	// Delivery
	r.Post("/delivery/assign", dh.DeliveryAssign)
	r.Post("/delivery/unassign", dh.DeliveryUnassign)

	// Metrics
	r.Get("/metrics", promhttp.Handler().ServeHTTP)

	return r
}
