package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"ddia-hw3/internal/domain"
	"ddia-hw3/internal/sink"
	"github.com/twmb/franz-go/pkg/kgo"
)

func main() {
	pod, databaseURL := os.Getenv("CONSUMER_POD"), os.Getenv("DATABASE_URL")
	brokers := strings.Split(os.Getenv("KAFKA_BROKERS"), ",")
	delay, err := time.ParseDuration(os.Getenv("PROCESSING_DELAY_MS") + "ms")
	if err != nil || pod == "" || databaseURL == "" || brokers[0] == "" {
		log.Fatal("invalid consumer configuration")
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	store, err := sink.NewPostgres(ctx, databaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()
	client, err := kgo.NewClient(kgo.SeedBrokers(brokers...),
		kgo.ConsumerGroup("events-processor"),
		kgo.ConsumeTopics("events"),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()),
		kgo.DisableAutoCommit())
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()
	for ctx.Err() == nil {
		fetches := client.PollFetches(ctx)

		fetches.EachPartition(func(partition kgo.FetchTopicPartition) {
			for _, record := range partition.Records {
				for ctx.Err() == nil {
					if err := handle(ctx, client, store, pod, delay, record); err != nil {
						log.Printf("pod=%s partition=%d offset=%d error=%v; retrying", pod, record.Partition, record.Offset, err)
						select {
						case <-ctx.Done():
							return
						case <-time.After(time.Second):
						}
						continue
					}
					break
				}
			}
		})
	}
}

func handle(ctx context.Context, client *kgo.Client, store *sink.Postgres, pod string, delay time.Duration, record *kgo.Record) error {
	var event domain.Event
	if err := json.Unmarshal(record.Value, &event); err != nil || event.Validate() != nil {
		return fmt.Errorf("invalid event")
	}
	for attempt := 1; attempt <= 3; attempt++ {
		if attempt > 1 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(attempt-1) * 100 * time.Millisecond):
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
		payload, err := domain.ParseGeneratedPayload(event.Payload)
		if err == nil && !payload.Poison {
			duplicate, err := store.Save(ctx, event, pod, record.Topic, record.Partition, record.Offset)
			if err != nil {
				return err
			}
			if duplicate {
				log.Printf("duplicate event_id=%s", event.EventID)
			}
			return client.CommitRecords(ctx, record)
		}
	}
	headers := []kgo.RecordHeader{{Key: "error_reason", Value: []byte("poison event")},
		{Key: "source_topic", Value: []byte(record.Topic)},
		{Key: "source_partition", Value: []byte(strconv.Itoa(int(record.Partition)))},
		{Key: "source_offset", Value: []byte(strconv.FormatInt(record.Offset, 10))}}
	if err := client.ProduceSync(ctx, &kgo.Record{
		Topic: "events.dlt",
		Key: record.Key, Value: record.Value,
		Headers: headers}).FirstErr(); err != nil {
		return err
	}
	return client.CommitRecords(ctx, record)
}
