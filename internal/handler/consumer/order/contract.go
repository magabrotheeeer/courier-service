package orderconsumer

import (
	"context"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
)

type OrderConsumerUsecase interface {
	Process(ctx context.Context, order models.Order) error
}