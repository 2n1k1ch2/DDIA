package main

import (
	"context"
	"log"
	"math/rand"
	"os/signal"
	"syscall"
	"time"

	"ddia-hw3/internal/config"
	"ddia-hw3/internal/domain"
	"ddia-hw3/internal/kafka"
	"ddia-hw3/internal/producer"
)

func main() {
	config, err := config.LoadProducer()
	if err != nil {
		log.Fatal(err)
	}
	random := rand.New(rand.NewSource(time.Now().UnixNano()))
	generator, err := producer.NewGenerator(config.UserStart, config.UserEnd, random, time.Now)
	if err != nil {
		log.Fatal(err)
	}
	kafkaProducer, err := kafka.NewProducer(config.Brokers)
	if err != nil {
		log.Fatal(err)
	}
	defer kafkaProducer.Close()
	log.Printf("pod=%s started users=%d..%d", config.PodID, config.UserStart, config.UserEnd)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	ticker := time.NewTicker(time.Second / time.Duration(config.EventsPerSecond))
	defer ticker.Stop()
	var pending *domain.Event

	for {
		select {
		case <-ctx.Done():
			flushContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			if err := kafkaProducer.Flush(flushContext); err != nil {
				log.Printf("pod=%s flush error: %v", config.PodID, err)
			}
			cancel()
			return
		case <-ticker.C:
			if pending == nil {
				event, err := generator.Next()
				if err != nil {
					log.Printf("pod=%s generate error: %v", config.PodID, err)
					continue
				}
				pending = &event
			}
			sendContext, cancel := context.WithTimeout(ctx, 5*time.Second)
			err := kafkaProducer.Send(sendContext, *pending, config.KeyMode)
			cancel()
			if err != nil {
				log.Printf("pod=%s event_id=%s send error: %v", config.PodID, pending.EventID, err)
			} else {
				pending = nil
			}
		}
	}
}
