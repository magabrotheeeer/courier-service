package main

import (
	"context"
	"fmt"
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
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "worker error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	c, err := app.Build(ctx)
	if err != nil {
		return fmt.Errorf("app build: %w", err)
	}
	defer c.Pool.Close()

	conn, err := grpc.NewClient(
		c.Cfg.GRPCAddress,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return fmt.Errorf("grpc client: %w", err)
	}
	defer func() {
		if err := conn.Close(); err != nil {
			c.Log.Error("failed to close grpc conn", "error", err)
		}
	}()

	client := proto.NewOrdersServiceClient(conn)
	og := ordergrpc.New(client)

	configKafka, err := kafka.Init(c.Cfg.Kafka)
	if err != nil {
		c.Log.Error("kafka config", "error", err)
		return fmt.Errorf("kafka config: %w", err)
	}

	kafkaClient, err := sarama.NewConsumerGroup(
		[]string{"kafka:" + c.Cfg.Kafka.KafkaClientPort},
		c.Cfg.Kafka.GroupID,
		configKafka,
	)
	if err != nil {
		c.Log.Error("failed to init kafka", "error", err)
		return fmt.Errorf("init kafka consumer: %w", err)
	}
	defer func() {
		if err := kafkaClient.Close(); err != nil {
			c.Log.Error("failed to close kafka consumer", "error", err)
		}
	}()

	factory := ocu.NewFactory(c.DS)
	uc := ocu.New(factory, og)
	h := orderconsumer.New(uc, c.Log)

	for ctx.Err() == nil {
		if err := kafkaClient.Consume(ctx, []string{c.Cfg.Kafka.TopicName}, h); err != nil {
			c.Log.Warn("kafka consume", "error", err)
		}
	}

	c.Log.Info("worker stopped")
	return nil
}
