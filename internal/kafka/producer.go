package kafka

import (
	"context"
	"encoding/json"
	"fmt"

	"ddia-hw3/internal/domain"
	"github.com/twmb/franz-go/pkg/kgo"
)

type Producer struct {
	client *kgo.Client
}

func NewProducer(brokers []string) (*Producer, error) {
	client, err := kgo.NewClient(
		kgo.SeedBrokers(brokers...),
		kgo.RequiredAcks(kgo.AllISRAcks()),
	)
	if err != nil {
		return nil, fmt.Errorf("create kafka producer: %w", err)
	}
	return &Producer{client: client}, nil
}

func (producer *Producer) Send(ctx context.Context, event domain.Event, keyMode string) error {
	value, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}
	record := &kgo.Record{Topic: "events", Value: value}
	if keyMode == "user_id" {
		record.Key = []byte(event.UserID)
	}
	if err := producer.client.ProduceSync(ctx, record).FirstErr(); err != nil {
		return fmt.Errorf("produce event %s: %w", event.EventID, err)
	}
	return nil
}

func (producer *Producer) Flush(ctx context.Context) error {
	return producer.client.Flush(ctx)
}

func (producer *Producer) Close() {
	producer.client.Close()
}
