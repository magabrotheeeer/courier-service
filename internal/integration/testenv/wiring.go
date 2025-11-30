//go:build integration
// +build integration

package testenv

import (
	"io"
	"log/slog"

	"github.com/go-chi/chi/v5"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler"
	courierhandler "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/courier"
	deliveryhandler "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/delivery"
	courierrepo "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/repository/courier"
	deliveryrepo "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/repository/delivery"
	couriersvc "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/service/courier"
	deliverysvc "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/service/delivery"
	tx "github.com/Avito-courses/course-go-avito-magabrotheeeer/pkg/txmanager"
)

type App struct {
	Router *chi.Mux
}

func Wire(pg *PG) (*App, error) {
	logger := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelWarn}))

	pool := pg.Pool

	txm := tx.New(pool)

	cr := courierrepo.NewCourierRepository(txm)
	dr := deliveryrepo.NewDeliveryRepository(txm)

	cs := couriersvc.NewCourierService(cr, txm)
	ds := deliverysvc.NewDeliveryService(dr, cr, txm)

	ch := courierhandler.NewCourierHandler(cs, logger)
	dh := deliveryhandler.NewDeliveryHandler(ds, logger)

	r := handler.RegisterRoutes(ch, dh)

	return &App{Router: r}, nil
}
