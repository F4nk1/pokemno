CREATE TABLE IF NOT EXISTS chat_messages (
    id           BIGSERIAL   PRIMARY KEY,
    room_id      UUID        NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    character_id UUID        REFERENCES characters(id) ON DELETE SET NULL,
    channel      TEXT        NOT NULL DEFAULT 'local',
    map_id       TEXT,
    body         TEXT        NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_chat_channel CHECK (channel IN ('local', 'global', 'trade', 'system')),
    CONSTRAINT chk_chat_body_len CHECK (char_length(body) BETWEEN 1 AND 300)
);

CREATE INDEX IF NOT EXISTS idx_chat_room_channel_created
    ON chat_messages (room_id, channel, created_at DESC);
