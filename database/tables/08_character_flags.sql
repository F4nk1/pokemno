CREATE TABLE IF NOT EXISTS character_flags (
    character_id UUID        NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    flag_key     TEXT        NOT NULL,
    value        INTEGER     NOT NULL DEFAULT 1,
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (character_id, flag_key)
);

-- Supports prefix queries such as `flag_key LIKE 'visited:%'` without duplicating the PK btree.
CREATE INDEX IF NOT EXISTS idx_character_flags_key_prefix
    ON character_flags (character_id, flag_key text_pattern_ops);
