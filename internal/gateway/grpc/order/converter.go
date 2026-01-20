package ordergrpc

import (
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/proto"
)

func toDomainOrderList(src []*proto.Order) []models.Order {
	out := make([]models.Order, 0, len(src))
	for _, o := range src {
		out = append(out, toDomainOrder(o))
	}
	return out
}

func toDomainOrder(o *proto.Order) models.Order {
	return models.Order{
		OrderID:   o.GetId(),
		CreatedAt: o.GetCreatedAt().AsTime(),
		Status:    models.OrderStatus(o.GetStatus()),
	}
}
