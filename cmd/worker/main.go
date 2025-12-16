package main

import (
	"context"
	"os/signal"
	"syscall"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/app"
)

func main() {
	ctx := context.Background()
	c, err := app.Build(ctx)
	if err != nil {

	}
	defer c.Pool.Close()


	// conn, err := grpc.NewClient(c.Cfg.GRPCAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	// if err != nil {
	// 	panic("app build: " + err.Error())
	// }
	// defer conn.Close()
	// client := proto.NewOrdersServiceClient(conn)

	// ogw := ordergateway.New(client)
	// ou := orderusecase.New(ogw, c.DS, c.Cfg.OrderWorkerInterval)
	// wk := worker.New(ou, c.Log, c.Cfg.OrderWorkerInterval)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// go wk.Start(ctx)
	<-ctx.Done()
}
