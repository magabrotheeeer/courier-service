package app

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/config"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/logger"
	courierrepository "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/repository/courier"
	deliveryrepository "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/repository/delivery"
	courierservice "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/service/courier"
	deliveryservice "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/service/delivery"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/pkg/postgres"
	tx "github.com/Avito-courses/course-go-avito-magabrotheeeer/pkg/txmanager"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Container struct {
	Cfg  *config.Config
	Log  *slog.Logger
	Pool *pgxpool.Pool

	CS *courierservice.CourierService
	DS *deliveryservice.DeliveryService
}

func Build(ctx context.Context) (*Container, error) {
	cfg, err := config.MustLoad()
	if err != nil {
		return nil, fmt.Errorf("init config: %v", err.Error())
	}

	log := logger.New(cfg.LogLevel, os.Stdout)

	pool, err := postgres.InitPool(ctx, cfg.DSN(), postgres.PoolOpts{
		MaxConns:        cfg.DB.Pool.MaxConns,
		MinConns:        cfg.DB.Pool.MinConns,
		MaxConnLifetime: cfg.DB.Pool.MaxConnLifetime,
	}, log)
	if err != nil {
		return nil, fmt.Errorf("init DB: %v", err.Error())
	}

	txm := tx.New(pool)
	cr := courierrepository.New(txm)
	dr := deliveryrepository.New(txm)
	fac := deliveryservice.NewFactory()

	cs := courierservice.New(cr, txm)
	ds := deliveryservice.New(dr, cr, txm, fac)

	return &Container{Cfg: cfg, Log: log, Pool: pool, CS: cs, DS: ds}, nil
}
