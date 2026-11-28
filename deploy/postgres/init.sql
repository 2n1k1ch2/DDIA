CREATE TABLE processed_events (
    event_id UUID PRIMARY KEY,
    user_id TEXT NOT NULL,
    seq BIGINT NOT NULL CHECK (seq >= 1),
    consumer_pod TEXT NOT NULL,
    source_topic TEXT NOT NULL,
    source_partition INTEGER NOT NULL CHECK (source_partition >= 0),
    source_offset BIGINT NOT NULL CHECK (source_offset >= 0),
    processed_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX processed_events_user_seq_idx ON processed_events (user_id, seq);
CREATE INDEX processed_events_processed_at_idx ON processed_events (processed_at);

CREATE TABLE processing_stats (name TEXT PRIMARY KEY, value BIGINT NOT NULL DEFAULT 0);
INSERT INTO processing_stats (name, value) VALUES ('duplicates', 0);
