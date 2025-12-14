package main

import (
	"context"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/config"
	ordergateway "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/gateway/order"
	courierhandler "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/courier"
	deliveryhandler "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/delivery"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/routes"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/logger"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/poller"
	courierrepository "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/repository/courier"
	deliveryrepository "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/repository/delivery"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/scheduler"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/server"
	courierservice "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/service/courier"
	deliveryservice "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/service/delivery"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/pkg/postgres"
	tx "github.com/Avito-courses/course-go-avito-magabrotheeeer/pkg/txmanager"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/proto"
	"github.com/spf13/pflag"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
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
	conn, err := grpc.NewClient(cfg.GRPCAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Error("init gprc", "err", err)
		os.Exit(1)
	}
	defer conn.Close()
	client := proto.NewOrdersServiceClient(conn)

	txm := tx.New(pool)
	cr := courierrepository.New(txm)
	dr := deliveryrepository.New(txm)

	cs := courierservice.New(cr, txm)
	fac := deliveryservice.NewFactory()
	ds := deliveryservice.New(dr, cr, txm, fac)

	ch := courierhandler.New(cs, log)
	dh := deliveryhandler.New(ds, log)

	router := routes.RegisterRoutes(ch, dh)
	srv := server.New(strconv.Itoa(cfg.Port), router, log)

	ogw := ordergateway.New(client)
	pl := poller.New(ogw, ds, log, 5*time.Second)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	sc := scheduler.NewScheduler(ds, log, cfg.SchedulerInterval)
	go sc.Start(ctx)
	go pl.Start(ctx)

	go srv.Start()
	<-ctx.Done()
	srv.Shutdown(cfg.ShutdownTimeout)
	pool.Close()
}
