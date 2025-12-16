package main

import (
	"context"
	"os/signal"
	"syscall"
	"time"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/app"
	ordergateway "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/gateway/order"
	orderusecase "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/usecase/order"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/worker"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	ctx := context.Background()
	c, err := app.Build(ctx)
	if err != nil {

	}
	defer c.Pool.Close()

	conn, err := grpc.NewClient(c.Cfg.GRPCAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic("app build: " + err.Error())
	}
	defer conn.Close()
	client := proto.NewOrdersServiceClient(conn)

	ogw := ordergateway.New(client)
	ou := orderusecase.New(ogw, c.DS, 5*time.Second)
	wk := worker.New(ou, c.Log, 5*time.Second)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go wk.Start(ctx)
	<-ctx.Done()
}
