package domain

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type EventType string

const (
	EventTypePageView  EventType = "page_view"
	EventTypeAddToCart EventType = "add_to_cart"
	EventTypePurchase  EventType = "purchase"
)

type Event struct {
	EventID    uuid.UUID       `json:"event_id"`
	UserID     string          `json:"user_id"`
	Type       EventType       `json:"type"`
	Seq        uint64          `json:"seq"`
	ProducedAt time.Time       `json:"produced_at"`
	Payload    json.RawMessage `json:"payload"`
}

type GeneratedPayload struct {
	Poison bool   `json:"poison"`
	Info   string `json:"info"`
}

func NewGeneratedPayload(poison bool) (json.RawMessage, error) {
	payload, err := json.Marshal(GeneratedPayload{
		Poison: poison,
		Info:   "generated",
	})
	if err != nil {
		return nil, fmt.Errorf("marshal generated payload: %w", err)
	}

	return payload, nil
}

func ParseGeneratedPayload(payload json.RawMessage) (GeneratedPayload, error) {
	var parsed GeneratedPayload
	if err := json.Unmarshal(payload, &parsed); err != nil {
		return GeneratedPayload{}, fmt.Errorf("unmarshal generated payload: %w", err)
	}

	return parsed, nil
}

func (event Event) Validate() error {
	if event.EventID == uuid.Nil {
		return errors.New("event_id is required")
	}
	if event.UserID == "" {
		return errors.New("user_id is required")
	}
	if !event.Type.Valid() {
		return fmt.Errorf("unknown event type %q", event.Type)
	}
	if event.Seq == 0 {
		return errors.New("seq must be greater than zero")
	}
	if event.ProducedAt.IsZero() {
		return errors.New("produced_at is required")
	}
	if len(event.Payload) == 0 || !json.Valid(event.Payload) {
		return errors.New("payload must contain valid JSON")
	}

	return nil
}

func (eventType EventType) Valid() bool {
	switch eventType {
	case EventTypePageView, EventTypeAddToCart, EventTypePurchase:
		return true
	default:
		return false
	}
}
