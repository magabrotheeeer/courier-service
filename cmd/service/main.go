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
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/observability"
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
	pprofShutdown, err := observability.StartPprofServer(observability.PprofConfig{
		Enabled:   c.Cfg.Pprof.Enabled,
		Addr:      c.Cfg.Pprof.Addr,
		LocalOnly: c.Cfg.Pprof.LocalOnly,
		User:      c.Cfg.Pprof.User,
		Pass:      c.Cfg.Pprof.Pass,
	})
	if err != nil {
		return fmt.Errorf("pprof init: %w", err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), c.Cfg.ShutdownTimeout)
		defer cancel()
		_ = pprofShutdown(ctx)
	}()

	rateLimiter := rlimiter.NewTokenBucket(c.Cfg.RateLimiter.Capacity, c.Cfg.RateLimiter.Refill)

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
