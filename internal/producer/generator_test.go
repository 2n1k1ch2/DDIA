package producer

import (
	"testing"
	"time"

	"ddia-hw3/internal/domain"
)

type scriptedRandom struct {
	values []int
	index  int
}

func (random *scriptedRandom) Intn(limit int) int {
	value := random.values[random.index]
	random.index++
	return value % limit
}

func TestGeneratorKeepsSequencePerUser(t *testing.T) {
	random := &scriptedRandom{values: []int{0, 0, 1, 0, 99, 2}}
	generator, err := NewGenerator(100, 100, random, func() time.Time {
		return time.Date(2026, time.November, 28, 12, 0, 0, 0, time.UTC)
	})
	if err != nil {
		t.Fatalf("create generator: %v", err)
	}

	first, err := generator.Next()
	if err != nil {
		t.Fatalf("generate first event: %v", err)
	}
	second, err := generator.Next()
	if err != nil {
		t.Fatalf("generate second event: %v", err)
	}

	if first.UserID != "user-100" || first.Seq != 1 || first.Type != domain.EventTypeAddToCart {
		t.Fatalf("unexpected first event: %+v", first)
	}
	if second.UserID != "user-100" || second.Seq != 2 || second.Type != domain.EventTypePurchase {
		t.Fatalf("unexpected second event: %+v", second)
	}
	payload, err := domain.ParseGeneratedPayload(second.Payload)
	if err != nil {
		t.Fatalf("parse second payload: %v", err)
	}
	if payload.Poison {
		t.Fatal("second event must not be poison")
	}
}

func TestGeneratorCreatesPoisonEvent(t *testing.T) {
	random := &scriptedRandom{values: []int{0, 1, 0}}
	generator, err := NewGenerator(100, 100, random, time.Now)
	if err != nil {
		t.Fatalf("create generator: %v", err)
	}

	event, err := generator.Next()
	if err != nil {
		t.Fatalf("generate event: %v", err)
	}
	payload, err := domain.ParseGeneratedPayload(event.Payload)
	if err != nil {
		t.Fatalf("parse payload: %v", err)
	}
	if !payload.Poison {
		t.Fatal("expected poison event")
	}
}
