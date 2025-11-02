package main

import (
	"context"
	"os/signal"
	"syscall"
	"time"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/api"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/config"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/server"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/storage"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/pkg/logger"
)

func main() {
	ctx := context.Background()
	logger := logger.Init()
	defer logger.Sync()

	cfg := config.MustLoad()

	st := storage.New(ctx, cfg.DSN())
	api := api.New(st)
	srv := server.New(cfg.Port, api.RegisterRoutes(), logger)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go srv.Start()

	<-ctx.Done()

	srv.Shutdown(5 * time.Second)
}
