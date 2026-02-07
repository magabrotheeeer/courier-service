package worker

import (
	"context"
	"time"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/logger"
)

type Worker struct {
	ogu      orderGRPCUsecase
	logger   logger.Logger
	interval time.Duration
}

func New(ogu orderGRPCUsecase, logger logger.Logger, interval time.Duration) *Worker {
	return &Worker{
		ogu:      ogu,
		logger:   logger,
		interval: interval,
	}
}
func (w *Worker) Start(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	if err := w.ogu.Process(ctx); err != nil {
		w.logger.Warn("orders worker: ", "error", err)
	}

	for {
		select {
		case <-ctx.Done():
			w.logger.Info("orders worker stopped by context")
			return
		case <-ticker.C:
			if err := w.ogu.Process(ctx); err != nil {
				w.logger.Warn("orders worker: ", "error", err)
			}
		}
	}
}
