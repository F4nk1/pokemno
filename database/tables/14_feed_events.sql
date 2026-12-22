CREATE TABLE IF NOT EXISTS feed_events (
    id             BIGSERIAL   PRIMARY KEY,
    room_id        UUID        NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    character_id   UUID        REFERENCES characters(id) ON DELETE SET NULL,
    kind           TEXT        NOT NULL,
    message        TEXT        NOT NULL,
    metadata_jsonb JSONB       NOT NULL DEFAULT '{}'::jsonb,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_feed_kind_len CHECK (char_length(kind) BETWEEN 1 AND 32),
    CONSTRAINT chk_feed_msg_len CHECK (char_length(message) BETWEEN 1 AND 300),
    CONSTRAINT chk_feed_meta_obj CHECK (jsonb_typeof(metadata_jsonb) = 'object')
);

CREATE INDEX IF NOT EXISTS idx_feed_room_created
    ON feed_events (room_id, created_at DESC);
