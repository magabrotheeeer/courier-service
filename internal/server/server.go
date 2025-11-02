package server

import (
	"context"
	"net/http"
	"time"

	"go.uber.org/zap"
)

type Server struct {
	httpServer *http.Server
	logger     *zap.Logger
}

func New(port string, router http.Handler, logger *zap.Logger) *Server {
	return &Server{
		httpServer: &http.Server{
			Addr:    ":" + port,
			Handler: router,
		},
		logger: logger,
	}
}

func (s *Server) Start() {
	s.logger.Info("Starting server", zap.String("address", s.httpServer.Addr))

	if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		s.logger.Fatal("Server error", zap.Error(err))
	}
}

func (s *Server) Shutdown(timeout time.Duration) {
	s.logger.Info("Shutting down server", zap.Duration("timeout", timeout))

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	if err := s.httpServer.Shutdown(ctx); err != nil {
		s.logger.Error("Graceful shutdown failed", zap.Error(err))

		if closeErr := s.httpServer.Close(); closeErr != nil {
			s.logger.Error("Forced close failed", zap.Error(closeErr))
		}
		return
	}

	s.logger.Info("Server shutdown completed successfully")
}
