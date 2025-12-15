package worker

import (
	"context"
	"log/slog"
	"time"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/pkg/sl"
)

type Worker struct {
	gw       gateway
	ds       deliveryService
	logger   *slog.Logger
	interval time.Duration
	cursor   time.Time
}

func New(gw gateway, ds deliveryService, logger *slog.Logger, interval time.Duration) *Worker {
	now := time.Now()
	return &Worker{
		gw:       gw,
		ds:       ds,
		logger:   logger,
		interval: interval,
		cursor:   now.Add(-interval),
	}
}
func (w *Worker) Start(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	w.run(ctx)

	for {
		select {
		case <-ctx.Done():
			w.logger.Info("orders poller stopped by context")
			return
		case <-ticker.C:
			w.run(ctx)
		}
	}
}

func (w *Worker) run(ctx context.Context) {
	from := w.cursor

	// получить заказы, начиная с from
	res, err := w.gw.GetOrders(ctx, from)
	if err != nil {
		w.logger.Warn("orders poller: get orders", sl.Err(err))
		return
	}

	orders := res.GetOrders()
	if len(orders) == 0 {
		return
	}

	maxCreated := w.cursor
	for _, o := range orders {
		created := o.GetCreatedAt().AsTime()

		if _, err := w.ds.DeliveryAssign(ctx, o.GetId()); err != nil {
			w.logger.Warn("orders poller: assign courier", slog.String("order_id", o.GetId()), sl.Err(err))
			continue
		}

		if created.After(maxCreated) {
			maxCreated = created
		}
	}

	// берем тольк самые свежие заказыб обновляя курсор
	w.cursor = maxCreated.Add(time.Nanosecond)
}
