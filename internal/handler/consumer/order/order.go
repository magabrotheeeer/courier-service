package orderconsumer

import (
	"encoding/json"
	"log/slog"

	dtoorder "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/consumer/dto/order"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/logger"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/pkg/sl"
	"github.com/IBM/sarama"
)

type OrderHandler struct {
	ocu orderConsumerUsecase
	log logger.Logger
}

func New(ocu orderConsumerUsecase, log logger.Logger) *OrderHandler {
	return &OrderHandler{
		ocu: ocu,
		log: log,
	}
}

func (oh *OrderHandler) Setup(sarama.ConsumerGroupSession) error {
	return nil
}

func (oh *OrderHandler) Cleanup(sarama.ConsumerGroupSession) error {
	return nil
}

func (oh *OrderHandler) ConsumeClaim(sess sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for dtoMsg := range claim.Messages() {
		ctx := sess.Context()

		var req dtoorder.OrderRequest
		if err := json.Unmarshal(dtoMsg.Value, &req); err != nil {
			oh.log.Warn("order status changed: unmarshal", sl.Err(err))
			sess.MarkMessage(dtoMsg, "")
			continue
		}

		status := models.OrderStatus(req.Status)
		if !isValidStatus(status) {
			oh.log.Warn("order status changed: unsupported status", slog.Any("status", req.Status))
			sess.MarkMessage(dtoMsg, "")
			continue
		}

		if err := oh.ocu.Process(ctx, *dtoorder.ToDomainOrder(req)); err != nil {
			oh.log.Warn("order status changed: process", sl.Err(err))
			continue
		}

		sess.MarkMessage(dtoMsg, "")
	}
	return nil
}

func isValidStatus(s models.OrderStatus) bool {
	switch s {
	case models.OrderStatusCancelled, models.OrderStatusCompleted, models.OrderStatusCreated:
		return true
	default:
		return false
	}
}
