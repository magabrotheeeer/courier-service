package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/app"
	ordergrpc "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/gateway/grpc/order"
	orderconsumer "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/handler/consumer/order"
	ocu "github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/usecase/order/consumer"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/pkg/kafka"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/proto"
	"github.com/IBM/sarama"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	c, err := app.Build(ctx)
	if err != nil {
		panic("app build: " + err.Error())
	}
	defer c.Pool.Close()

	conn, err := grpc.NewClient(c.Cfg.GRPCAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic("app build: " + err.Error())
	}
	defer conn.Close()

	client := proto.NewOrdersServiceClient(conn)
	og := ordergrpc.New(client)
	ogw := ordergrpc.NewWithRetry(og, c.HM)

	configKafka, err := kafka.Init(c.Cfg.Kafka)
	if err != nil {
		c.Log.Error("kafka config", "error", err)
		os.Exit(1)
	}
	kafkaClient, err := sarama.NewConsumerGroup(
		[]string{"kafka:" + c.Cfg.Kafka.KafkaClientPort}, c.Cfg.Kafka.GroupID, configKafka)
	if err != nil {
		c.Log.Error("failed to init kafka", "error", err)
		os.Exit(1)
	}
	defer kafkaClient.Close()

	factory := ocu.NewFactory(c.DS)
	uc := ocu.New(factory, ogw)
	h := orderconsumer.New(uc, c.Log)

	for ctx.Err() == nil {
		if err := kafkaClient.Consume(ctx, []string{c.Cfg.Kafka.TopicName}, h); err != nil {
			c.Log.Warn("kafka consume", "error", err)
		}
	}
	c.Log.Info("worker stopped")
}
