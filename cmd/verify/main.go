package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"ddia-hw3/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/twmb/franz-go/pkg/kerr"
	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/pkg/kmsg"
)

type row struct {
	user   string
	seq    int64
	at     time.Time
	offset int64
}

func main() {
	ctx := context.Background()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		url = "postgres://events:change-me@localhost:5432/events?sslmode=disable"
	}
	fmt.Printf("github=%s time=%s\n", os.Getenv("GITHUB_LOGIN"), time.Now().Format(time.RFC3339))
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		panic(err)
	}
	defer pool.Close()
	processed, rows := readSink(ctx, pool)
	dlt := readDLT()
	lost, orders := verify(rows, processed, dlt)
	var duplicates int64
	if err := pool.QueryRow(ctx, "SELECT value FROM processing_stats WHERE name='duplicates'").Scan(&duplicates); err != nil {
		panic(err)
	}
	fmt.Printf("users=%d lost=%d dlt=%d duplicates=%d order_violations=%d\n", len(rows), lost, len(dlt), duplicates, orders)
}

func readSink(ctx context.Context, pool *pgxpool.Pool) (map[string]map[int64]bool, map[string][]row) {
	rs, err := pool.Query(ctx, "SELECT user_id,seq,processed_at,source_offset FROM processed_events")
	if err != nil {
		panic(err)
	}
	defer rs.Close()
	processed, rows := map[string]map[int64]bool{}, map[string][]row{}
	for rs.Next() {
		var r row
		if err := rs.Scan(&r.user, &r.seq, &r.at, &r.offset); err != nil {
			panic(err)
		}
		if processed[r.user] == nil {
			processed[r.user] = map[int64]bool{}
		}
		processed[r.user][r.seq] = true
		rows[r.user] = append(rows[r.user], r)
	}
	return processed, rows
}

func readDLT() map[string]map[int64]bool {
	brokers := os.Getenv("KAFKA_BROKERS")
	if brokers == "" {
		brokers = "localhost:9092,localhost:9094,localhost:9096"
	}
	client, err := kgo.NewClient(kgo.SeedBrokers(strings.Split(brokers, ",")...), kgo.ConsumeTopics("events.dlt"), kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()))
	if err != nil {
		panic(err)
	}
	defer client.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	topic := "events.dlt"
	meta := kmsg.NewPtrMetadataRequest()
	meta.Topics = []kmsg.MetadataRequestTopic{{Topic: &topic}}
	metadata, err := meta.RequestWith(ctx, client)
	if err != nil {
		panic(fmt.Errorf("DLT metadata: %w", err))
	}
	req := kmsg.NewPtrListOffsetsRequest()
	rt := kmsg.ListOffsetsRequestTopic{Topic: topic}
	for _, t := range metadata.Topics {
		if err := kerr.ErrorForCode(t.ErrorCode); err != nil {
			panic(err)
		}
		for _, p := range t.Partitions {
			if err := kerr.ErrorForCode(p.ErrorCode); err != nil {
				panic(err)
			}
			part := kmsg.NewListOffsetsRequestTopicPartition()
			part.Partition, part.Timestamp = p.Partition, -1
			rt.Partitions = append(rt.Partitions, part)
		}
	}
	if len(rt.Partitions) == 0 {
		panic("DLT has no partitions")
	}
	req.Topics = append(req.Topics, rt)
	ends := map[int32]int64{}
	for _, shard := range client.RequestSharded(ctx, req) {
		if shard.Err != nil {
			panic(fmt.Errorf("DLT end offsets: %w", shard.Err))
		}
		for _, t := range shard.Resp.(*kmsg.ListOffsetsResponse).Topics {
			for _, p := range t.Partitions {
				if err := kerr.ErrorForCode(p.ErrorCode); err != nil {
					panic(err)
				}
				ends[p.Partition] = p.Offset
			}
		}
	}
	if len(ends) != len(rt.Partitions) {
		panic("incomplete DLT offsets")
	}
	for p, end := range ends {
		if end == 0 {
			delete(ends, p)
		}
	}
	dlt := map[string]map[int64]bool{}
	for len(ends) > 0 {
		fetches := client.PollRecords(ctx, 1000)
		if ctx.Err() != nil {
			panic(fmt.Errorf("DLT read incomplete: %w", ctx.Err()))
		}
		fetches.EachRecord(func(record *kgo.Record) {
			end, pending := ends[record.Partition]
			if !pending {
				return
			}
			var event domain.Event
			if json.Unmarshal(record.Value, &event) == nil {
				if dlt[event.UserID] == nil {
					dlt[event.UserID] = map[int64]bool{}
				}
				dlt[event.UserID][int64(event.Seq)] = true
			} else {
				panic("invalid JSON in DLT")
			}
			if record.Offset+1 >= end {
				delete(ends, record.Partition)
			}
		})
	}
	return dlt
}

func verify(rows map[string][]row, processed, dlt map[string]map[int64]bool) (int, int) {
	lost, orders := 0, 0
	users := map[string]bool{}
	for user := range processed {
		users[user] = true
	}
	for user := range dlt {
		users[user] = true
	}
	for user := range users {
		max := int64(0)
		for seq := range processed[user] {
			if seq > max {
				max = seq
			}
		}
		for seq := range dlt[user] {
			if seq > max {
				max = seq
			}
		}
		for seq := int64(1); seq <= max; seq++ {
			if !processed[user][seq] && !dlt[user][seq] {
				lost++
			}
		}
		a := rows[user]
		sort.Slice(a, func(i, j int) bool {
			if a[i].at.Equal(a[j].at) {
				return a[i].offset < a[j].offset
			}
			return a[i].at.Before(a[j].at)
		})
		seen := int64(0)
		for _, r := range a {
			if r.seq < seen {
				orders++
			}
			if r.seq > seen {
				seen = r.seq
			}
		}
	}
	return lost, orders
}
