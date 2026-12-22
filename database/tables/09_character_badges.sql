CREATE TABLE IF NOT EXISTS character_badges (
    character_id UUID        NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    badge_id     TEXT        NOT NULL,
    earned_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (character_id, badge_id)
);
