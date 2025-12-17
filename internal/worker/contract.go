package worker

import (
	"context"
)

type orderGRPCUsecase interface {
	Process(ctx context.Context) error
}
