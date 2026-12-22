-- Records Champion Hall of Fame inductions per room and character.
CREATE TABLE IF NOT EXISTS hall_of_fame (
    id                UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    room_id           UUID        NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    character_id      UUID        NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    party_snapshot    JSONB       NOT NULL DEFAULT '[]'::jsonb,
    play_time_seconds INTEGER     NOT NULL DEFAULT 0,
    total_deaths      INTEGER     NOT NULL DEFAULT 0,
    inducted_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_hof_party_arr CHECK (jsonb_typeof(party_snapshot) = 'array'),
    CONSTRAINT chk_hof_play_time CHECK (play_time_seconds >= 0),
    CONSTRAINT chk_hof_deaths CHECK (total_deaths >= 0)
);

CREATE INDEX IF NOT EXISTS idx_hof_room_inducted
    ON hall_of_fame (room_id, inducted_at DESC);
