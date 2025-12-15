package main

import (
	"context"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/app"
	courierhandler "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/courier"
	deliveryhandler "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/delivery"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/routes"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/scheduler"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/server"
	"github.com/spf13/pflag"
)

func main() {
	ctx := context.Background()

	portFlag := pflag.IntP("port", "p", 0, "HTTP server port")
	pflag.Parse()

	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	c, err := app.Build(ctx)
	if err != nil {
		//TODO
		// ("app build failed", "err", err)
		os.Exit(1)
	}
	defer c.Pool.Close()

	if *portFlag != 0 {
		c.Cfg.Port = *portFlag
	}

	ch := courierhandler.New(c.CS, c.Log)
	dh := deliveryhandler.New(c.DS, c.Log)

	router := routes.RegisterRoutes(ch, dh)
	srv := server.New(strconv.Itoa(c.Cfg.Port), router, c.Log)

	sc := scheduler.NewScheduler(c.DS, c.Log, c.Cfg.SchedulerInterval)
	go sc.Start(ctx)

	go srv.Start()
	<-ctx.Done()
	srv.Shutdown(c.Cfg.ShutdownTimeout)
}
