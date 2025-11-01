package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/api"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/storage"
	"github.com/joho/godotenv"
	"github.com/spf13/pflag"
	"go.uber.org/zap"
)

func main() {
	ctx := context.Background()
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatal("Failed to create logger: ", err)
	}
	defer logger.Sync()
	zap.ReplaceGlobals(logger)

	_ = godotenv.Load()
	
	envPort := os.Getenv("PORT")
	port := pflag.StringP("port", "p", "", "HTTP server port")
	pflag.Parse()

	if *port == "" && envPort != "" {
		*port = envPort
	}

	if *port == "" {
		logger.Fatal("PORT must be specified either in .env or via --port number")
	}
	storage := storage.New(ctx)
	API := api.New(storage)
	router := API.RegisterRoutes()
	srv := &http.Server{
		Addr:    ":" + *port,
		Handler: router,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("Starting server on port",
			zap.String("port", *port),
			zap.String("address", srv.Addr),
		)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Server error",
				zap.Error(err),
				zap.String("address", srv.Addr),
			)
		}
	}()

	<-ctx.Done()
	logger.Info("Shutting down service-courier",
		zap.String("service", "service-courier"),
	)

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("Graceful shutdown failed",
			zap.Error(err),
			zap.Duration("timeout", 5*time.Second),
		)
		if closeErr := srv.Close(); closeErr != nil {
			logger.Error("Forced close failed",
				zap.Error(closeErr),
			)
		}
	} else {
		logger.Info("Server shutdown completed successfully")
	}
}
