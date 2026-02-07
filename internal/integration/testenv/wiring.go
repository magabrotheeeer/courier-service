//go:build integration
// +build integration

package testenv

import (
	"io"
	"log/slog"

	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus"

	courierhandler "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/http/courier"
	deliveryhandler "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/http/delivery"
	routeshttp "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/http/routes"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/metrics"
	courierrepo "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/repository/courier"
	deliveryrepo "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/repository/delivery"
	couriersvc "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/service/courier"
	deliverysvc "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/service/delivery"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/pkg/rlimiter"
	tx "github.com/Avito-courses/course-go-avito-magabrotheeeer/pkg/txmanager"
)

type App struct {
	Router *chi.Mux
}

func Wire(pg *PG) (*App, error) {
	logger := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelWarn}))
	pool := pg.Pool
	httpMetrics := metrics.NewHTTPMetrics(prometheus.DefaultRegisterer)

	txm := tx.New(pool)

	cr := courierrepo.New(txm)
	dr := deliveryrepo.New(txm)

	cs := couriersvc.New(cr, txm)
	fac := deliverysvc.NewFactory()
	ds := deliverysvc.New(dr, cr, txm, fac)

	ch := courierhandler.New(cs, logger)
	dh := deliveryhandler.New(ds, logger)
	rateLimiter := rlimiter.NewTokenBucket(5, 5)

	r := routeshttp.RegisterRoutes(ch, dh, logger, httpMetrics, rateLimiter)

	return &App{Router: r}, nil
}
