package main

import (
	"context"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/app"
	courierhandler "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/http/courier"
	deliveryhandler "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/http/delivery"
	routeshttp "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/http/routes"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/metrics"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/scheduler"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/server"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/spf13/pflag"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	portFlag := pflag.IntP("port", "p", 0, "HTTP server port")
	pflag.Parse()

	c, err := app.Build(ctx)
	if err != nil {
		panic("app build: " + err.Error())
	}
	defer c.Pool.Close()

	if *portFlag != 0 {
		c.Cfg.Port = *portFlag
	}
	httpMetrics := metrics.NewHTTPMetrics(prometheus.DefaultRegisterer)

	ch := courierhandler.New(c.CS, c.Log)
	dh := deliveryhandler.New(c.DS, c.Log)

	router := routeshttp.RegisterRoutes(ch, dh, c.Log, httpMetrics)
	srv := server.New(strconv.Itoa(c.Cfg.Port), router, c.Log)

	sc := scheduler.NewScheduler(c.DS, c.Log, c.Cfg.SchedulerInterval)
	go sc.Start(ctx)

	go srv.Start()
	<-ctx.Done()
	srv.Shutdown(c.Cfg.ShutdownTimeout)
}
