package kafka

import (
	"fmt"
	"strings"

	"github.com/IBM/sarama"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/config"
)

func parseVersion(v string) (sarama.KafkaVersion, error) {
	kv, err := sarama.ParseKafkaVersion(v)
	if err != nil {
		return sarama.KafkaVersion{}, fmt.Errorf("parse kafka version %q: %w", v, err)
	}
	return kv, nil
}

func Init(cfg config.KafkaConfig) (*sarama.Config, error) {
	c := sarama.NewConfig()

	kv, err := parseVersion(cfg.Version)
	if err != nil {
		return nil, err
	}
	c.Version = kv

	switch strings.ToLower(cfg.OffsetsInitial) {
	case "oldest":
		c.Consumer.Offsets.Initial = sarama.OffsetOldest
	case "newest":
		c.Consumer.Offsets.Initial = sarama.OffsetNewest
	default:
		return nil, fmt.Errorf("unknown KAFKA_OFFSETS_INITIAL=%q (expected oldest|newest)", cfg.OffsetsInitial)

	}

	c.Consumer.Offsets.AutoCommit.Enable = cfg.AutoCommitEnabled
	c.Consumer.Offsets.AutoCommit.Interval = cfg.AutoCommitInterval

	return c, nil
}
