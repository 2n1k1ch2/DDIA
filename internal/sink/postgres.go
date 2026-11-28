package sink

import (
	"context"
	"fmt"
	"time"

	"ddia-hw3/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Postgres struct{ pool *pgxpool.Pool }

func NewPostgres(ctx context.Context, url string) (*Postgres, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("connect postgres: %w", err)
	}
	return &Postgres{pool: pool}, nil
}

func (store *Postgres) Save(ctx context.Context, event domain.Event, pod, topic string, partition int32, offset int64) (bool, error) {
	result, err := store.pool.Exec(ctx, `INSERT INTO processed_events (event_id,
                              user_id,
                              seq,
                              consumer_pod,
                              source_topic,
                              source_partition,
                              source_offset,
                              processed_at)
								VALUES ($1,$2,$3,$4,$5,$6,$7,$8) 
								ON CONFLICT (event_id) DO NOTHING`, event.EventID,
								event.UserID, event.Seq, pod, topic, partition, offset, time.Now().UTC())
	if err != nil {
		return false, fmt.Errorf("insert event: %w", err)
	}
	duplicate := result.RowsAffected() == 0
	if duplicate { _, err = store.pool.Exec(ctx, `UPDATE processing_stats SET value=value+1 WHERE name='duplicates'`); if err != nil { return false, err } }
	return duplicate, nil
}

func (store *Postgres) Close() { store.pool.Close() }
