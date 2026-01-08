//go:generate mockgen -source=contract.go -destination=contract_mock.go -package=worker
package worker

import (
	"context"
)

type orderGRPCUsecase interface {
	Process(ctx context.Context) error
}
