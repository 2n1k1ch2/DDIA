package domain

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestEventJSONRoundTrip(t *testing.T) {
	payload, err := NewGeneratedPayload(false)
	if err != nil {
		t.Fatalf("create payload: %v", err)
	}

	event := Event{
		EventID:    uuid.New(),
		UserID:     "user-100",
		Type:       EventTypePageView,
		Seq:        1,
		ProducedAt: time.Date(2026, time.November, 28, 12, 0, 0, 0, time.UTC),
		Payload:    payload,
	}

	encoded, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("marshal event: %v", err)
	}

	var decoded Event
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("unmarshal event: %v", err)
	}
	if err := decoded.Validate(); err != nil {
		t.Fatalf("validate decoded event: %v", err)
	}
	if decoded.EventID != event.EventID ||
		decoded.UserID != event.UserID ||
		decoded.Type != event.Type ||
		decoded.Seq != event.Seq ||
		!decoded.ProducedAt.Equal(event.ProducedAt) ||
		!bytes.Equal(decoded.Payload, event.Payload) {
		t.Fatalf("decoded event differs: got %+v, want %+v", decoded, event)
	}
}

func TestEventValidateRejectsInvalidEvent(t *testing.T) {
	event := Event{
		EventID:    uuid.New(),
		UserID:     "user-100",
		Type:       EventType("unknown"),
		Seq:        0,
		ProducedAt: time.Now(),
		Payload:    json.RawMessage(`not-json`),
	}

	if err := event.Validate(); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestGeneratedPayloadKeepsPoisonFlag(t *testing.T) {
	payload, err := NewGeneratedPayload(true)
	if err != nil {
		t.Fatalf("create payload: %v", err)
	}

	parsed, err := ParseGeneratedPayload(payload)
	if err != nil {
		t.Fatalf("parse payload: %v", err)
	}
	if !parsed.Poison {
		t.Fatal("expected poison payload")
	}
	if parsed.Info != "generated" {
		t.Fatalf("unexpected info: %q", parsed.Info)
	}
}
