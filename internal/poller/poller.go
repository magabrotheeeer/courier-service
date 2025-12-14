package poller

import (
	"context"
	"log/slog"
	"time"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/pkg/sl"
)

type Poller struct {
	gw       gateway
	ds       deliveryService
	logger   *slog.Logger
	interval time.Duration
	cursor   time.Time
}

func New(gw gateway, ds deliveryService, logger *slog.Logger, interval time.Duration) *Poller {
	now := time.Now()
	return &Poller{
		gw:       gw,
		ds:       ds,
		logger:   logger,
		interval: interval,
		cursor:   now.Add(-interval),
	}
}
func (p *Poller) Start(ctx context.Context) {
	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()

	p.run(ctx)

	for {
		select {
		case <-ctx.Done():
			p.logger.Info("orders poller stopped by context")
			return
		case <-ticker.C:
			p.run(ctx)
		}
	}
}

func (p *Poller) run(ctx context.Context) {
	from := p.cursor

	res, err := p.gw.GetOrders(ctx, from)
	if err != nil {
		p.logger.Warn("orders poller: get orders failed", sl.Err(err))
		return
	}

	orders := res.GetOrders()
	if len(orders) == 0 {
		return
	}

	maxCreated := p.cursor
	for _, o := range orders {
		created := o.GetCreatedAt().AsTime()

		if _, err := p.ds.DeliveryAssign(ctx, o.GetId()); err != nil {
			p.logger.Warn("orders poller: assign courier failed", slog.String("order_id", o.GetId()), sl.Err(err))
			continue
		}

		if created.After(maxCreated) {
			maxCreated = created
		}
	}

	p.cursor = maxCreated.Add(time.Nanosecond)
}