package scheduler

import (
	"context"
	"log/slog"
	"time"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/logger"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/pkg/sl"
)

type Scheduler struct {
	ds       deliveryService
	logger   logger.Logger
	interval time.Duration
}

func NewScheduler(ds deliveryService, logger logger.Logger, interval time.Duration) *Scheduler {
	return &Scheduler{
		ds:       ds,
		logger:   logger,
		interval: interval,
	}
}

func (s *Scheduler) Start(ctx context.Context) {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	s.run(ctx)

	for {
		select {
		case <-ctx.Done():
			s.logger.Info("scheduler stopped by context")
			return
		case <-ticker.C:
			s.logger.Info("starting scheduler")
			s.run(ctx)
		}
	}
}

func (s *Scheduler) run(ctx context.Context) {
	n, err := s.ds.ChangeStatusCourier(ctx)
	if err != nil {
		s.logger.Warn("scheduler: ", sl.Err(err))
		return
	}
	if n > 0 {
		s.logger.Info("scheduler: affected rows ", slog.Any("rows", n))
	}
	s.logger.Info("work is done")
}
