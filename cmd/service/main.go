package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/app"
	courierhandler "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/http/courier"
	deliveryhandler "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/http/delivery"
	routeshttp "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/http/routes"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/scheduler"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/server"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/pkg/rlimiter"
	"github.com/spf13/pflag"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	portFlag := pflag.IntP("port", "p", 0, "HTTP server port")
	pflag.Parse()

	c, err := app.Build(ctx)
	if err != nil {
		return fmt.Errorf("app build: %w", err)
	}
	defer c.Pool.Close()

	if *portFlag != 0 {
		c.Cfg.Port = *portFlag
	}

	rateLimiter := rlimiter.NewTokenBucket(5, 5)

	ch := courierhandler.New(c.CS, c.Log)
	dh := deliveryhandler.New(c.DS, c.Log)

	router := routeshttp.RegisterRoutes(ch, dh, c.Log, c.HM, rateLimiter)
	srv := server.New(strconv.Itoa(c.Cfg.Port), router, c.Log)

	sc := scheduler.NewScheduler(c.DS, c.Log, c.Cfg.SchedulerInterval)
	go sc.Start(ctx)

	go srv.Start()

	<-ctx.Done()

	srv.Shutdown(c.Cfg.ShutdownTimeout)
	c.Log.Info("http server gracefully stopped")

	return nil
}
