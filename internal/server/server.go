package server

import (
	"context"
	"net/http"
	"time"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/logger"
)

type Server struct {
	httpServer *http.Server
	logger     logger.Logger
}

func New(port string, router http.Handler, logger logger.Logger) *Server {
	return &Server{
		httpServer: &http.Server{
			Addr:    ":" + port,
			Handler: router,
		},
		logger: logger,
	}
}

func (s *Server) Start() {
	s.logger.Info("Starting server", "address", s.httpServer.Addr)

	if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		s.logger.Error("Server error", "error", err)
	}
}

func (s *Server) Shutdown(timeout time.Duration) {
	s.logger.Info("Shutting down service-courier")

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	if err := s.httpServer.Shutdown(ctx); err != nil {
		s.logger.Error("Graceful shutdown failed", "error", err)

		if closeErr := s.httpServer.Close(); closeErr != nil {
			s.logger.Error("Forced close failed", "error", closeErr)
		}
		return
	}

	s.logger.Info("Server shutdown completed successfully")
}
