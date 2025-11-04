package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/api"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/config"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/server"
	service "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/service/courier"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/storage"
)

func main() {
	ctx := context.Background()
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))

	cfg := config.MustLoad()

	st := storage.New(ctx, cfg.DSN(), logger)
	defer st.Close()
	sc := service.NewServiceCourier(st, logger)
	httpAPI := api.New(sc, logger)
	srv := server.New(cfg.Port, httpAPI.RegisterRoutes(), logger)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go srv.Start()

	<-ctx.Done()

	srv.Shutdown(5 * time.Second)
}
