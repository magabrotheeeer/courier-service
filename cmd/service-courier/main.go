package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/config"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/server"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/repository"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/repository/postgres"
	service "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/service"
)

func main() {
	ctx := context.Background()
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))

	cfg := config.MustLoad()

	dbConnection := postgres.InitPool(ctx, cfg.DSN(), logger)

	st := repository.New(dbConnection)
	defer st.Close()

	sc := service.NewServiceCourier(st)
	h := handler.New(sc, logger)
	router := handler.RegisterRoutes(h)
	srv := server.New(cfg.Port, router, logger)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go srv.Start()

	<-ctx.Done()

	srv.Shutdown(5 * time.Second)
}
