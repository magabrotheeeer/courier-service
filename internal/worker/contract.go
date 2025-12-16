package worker

import (
	"context"
)

type OrderUsecase interface {
	ProcessAssignCourier(ctx context.Context) error
}
