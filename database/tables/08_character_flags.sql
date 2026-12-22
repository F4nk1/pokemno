CREATE TABLE IF NOT EXISTS character_flags (
    character_id UUID        NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    flag_key     TEXT        NOT NULL,
    value        INTEGER     NOT NULL DEFAULT 1,
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (character_id, flag_key)
);
