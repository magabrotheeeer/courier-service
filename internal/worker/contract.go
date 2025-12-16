package worker

import (
	"context"
)

type OrderGRPCUsecase interface {
	Process(ctx context.Context) error
}
