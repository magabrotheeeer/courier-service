package orderconsumer

import (
	"encoding/json"
	"log/slog"

	dtoorder "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/consumer/dto/order"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/pkg/sl"
	"github.com/IBM/sarama"
)

type OrderHandler struct {
	ocu OrderConsumerUsecase
	log *slog.Logger
}

func New(ocu OrderConsumerUsecase, log *slog.Logger) *OrderHandler {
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

		var msg dtoorder.OrderRequest
		err := json.Unmarshal(dtoMsg.Value, &msg)
		if err != nil {
			oh.log.Warn("order status changed: recieved message", sl.Err(err))
			sess.MarkMessage(dtoMsg, "")
			continue
		}
		err = oh.ocu.Process(ctx, *dtoorder.ToDomainOrder(msg))
		if err != nil {
			oh.log.Warn("order status changed: process message", sl.Err(err))
		}
		sess.MarkMessage(dtoMsg, "")
	}
	return nil
}
