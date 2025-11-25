package main

import (
	"context"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler"
	courierhandler "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/courier"
	deliveryhandler "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/delivery"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/config"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/logger"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/server"
	courierrepository "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/repository/courier"
	deliveryrepository "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/repository/delivery"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/repository/postgres"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/scheduler"
	courierservice "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/service/courier"
	deliveryservice "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/service/delivery"
	tx "github.com/Avito-courses/course-go-avito-magabrotheeeer/pkg/txmanager"
	"github.com/spf13/pflag"
)

func main() {
	ctx := context.Background()

	portFlag := pflag.IntP("port", "p", 0, "HTTP server port")
	pflag.Parse()

	cfg, err := config.MustLoad()
	if err != nil {
		_, _ = os.Stderr.WriteString("load config: " + err.Error() + "\n")
		os.Exit(1)
	}

	if *portFlag != 0 {
		cfg.Port = *portFlag
	}

	log := logger.New(cfg.LogLevel, os.Stdout)

	pool, err := postgres.InitPool(ctx, cfg.DSN(), postgres.PoolOpts{
		MaxConns:        cfg.DB.Pool.MaxConns,
		MinConns:        cfg.DB.Pool.MinConns,
		MaxConnLifetime: cfg.DB.Pool.MaxConnLifetime,
	}, log)
	if err != nil {
		log.Error("init db pool", "err", err)
		os.Exit(1)
	}

	txm := tx.New(pool)
	cr := courierrepository.NewCourierRepository(txm)
	dr := deliveryrepository.NewDeliveryRepository(txm)

	cs := courierservice.NewCourierService(cr, txm)
	ds := deliveryservice.NewDeliveryService(dr, cr, txm)

	ch := courierhandler.NewCourierHandler(cs, log)
	dh := deliveryhandler.NewDeliveryHandler(ds, log)

	router := handler.RegisterRoutes(ch, dh)
	srv := server.New(strconv.Itoa(cfg.Port), router, log)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	sc := scheduler.NewScheduler(ds, log, cfg.SchedulerInterval)
	go sc.Start(ctx)

	go srv.Start()
	<-ctx.Done()
	srv.Shutdown(cfg.ShutdownTimeout)
	pool.Close()
}
