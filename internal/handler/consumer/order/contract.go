//go:generate mockgen -source=contract.go -destination=contract_mock.go -package=orderconsumer
package orderconsumer

import (
	"context"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
)

type orderConsumerUsecase interface {
	Process(ctx context.Context, order models.Order) error
}
