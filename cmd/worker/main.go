package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/app"
	ordergateway "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/gateway/order"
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
		c.Log.Error("init grpc", "err", err)
		os.Exit(1)
	}
	defer conn.Close()
	client := proto.NewOrdersServiceClient(conn)

	ogw := ordergateway.New(client)
	wk := worker.New(ogw, c.DS, c.Log, 5*time.Second)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go wk.Start(ctx)
	<-ctx.Done()
}
