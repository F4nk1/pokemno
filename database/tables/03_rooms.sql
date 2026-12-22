-- A room represents one isolated multiplayer Randomlocke run/season with its own seed and rules.
CREATE TABLE IF NOT EXISTS rooms (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    code        TEXT        NOT NULL UNIQUE,
    name        TEXT        NOT NULL,
    seed        TEXT        NOT NULL,
    rules_jsonb JSONB       NOT NULL DEFAULT '{}'::jsonb,
    max_players SMALLINT    NOT NULL DEFAULT 10,
    status      TEXT        NOT NULL DEFAULT 'open',
    created_by  UUID        REFERENCES users(id) ON DELETE SET NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_rooms_code_len CHECK (char_length(code) BETWEEN 4 AND 16),
    CONSTRAINT chk_rooms_name_len CHECK (char_length(name) BETWEEN 2 AND 48),
    CONSTRAINT chk_rooms_seed_len CHECK (char_length(seed) BETWEEN 1 AND 64),
    CONSTRAINT chk_rooms_rules_obj CHECK (jsonb_typeof(rules_jsonb) = 'object'),
    CONSTRAINT chk_rooms_max_players CHECK (max_players BETWEEN 1 AND 50),
    CONSTRAINT chk_rooms_status CHECK (status IN ('open', 'active', 'finished', 'archived'))
);

CREATE INDEX IF NOT EXISTS idx_rooms_status ON rooms (status, created_at DESC);
