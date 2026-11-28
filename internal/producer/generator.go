package producer

import (
	"fmt"
	"time"

	"ddia-hw3/internal/domain"
	"github.com/google/uuid"
)

type Random interface {
	Intn(int) int
}

type Generator struct {
	users  []string
	seq    map[string]uint64
	random Random
	now    func() time.Time
}

func NewGenerator(userStart, userEnd int, random Random, now func() time.Time) (*Generator, error) {
	if userStart > userEnd || random == nil || now == nil {
		return nil, fmt.Errorf("invalid generator configuration")
	}
	users := make([]string, 0, userEnd-userStart+1)
	for userID := userStart; userID <= userEnd; userID++ {
		users = append(users, fmt.Sprintf("user-%d", userID))
	}
	return &Generator{users: users, seq: make(map[string]uint64), random: random, now: now}, nil
}

func (generator *Generator) Next() (domain.Event, error) {
	userID := generator.users[generator.random.Intn(len(generator.users))]
	generator.seq[userID]++
	payload, err := domain.NewGeneratedPayload(generator.random.Intn(100) < 2)
	if err != nil {
		return domain.Event{}, err
	}
	types := []domain.EventType{domain.EventTypePageView, domain.EventTypeAddToCart, domain.EventTypePurchase}
	return domain.Event{
		EventID:    uuid.New(),
		UserID:     userID,
		Type:       types[generator.random.Intn(len(types))],
		Seq:        generator.seq[userID],
		ProducedAt: generator.now().UTC(),
		Payload:    payload,
	}, nil
}
