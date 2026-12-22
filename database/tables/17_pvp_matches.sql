-- Records completed PvP match results per room.
CREATE TABLE IF NOT EXISTS pvp_matches (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    room_id         UUID        NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    player_a_char_id UUID       NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    player_b_char_id UUID       NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    winner_char_id  UUID        REFERENCES characters(id) ON DELETE SET NULL,
    turns           INTEGER     NOT NULL DEFAULT 1,
    ended_reason    TEXT        NOT NULL DEFAULT 'knockout',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_pvp_distinct_players CHECK (player_a_char_id <> player_b_char_id),
    CONSTRAINT chk_pvp_winner_participant CHECK (
        winner_char_id IS NULL OR winner_char_id IN (player_a_char_id, player_b_char_id)
    ),
    CONSTRAINT chk_pvp_turns CHECK (turns >= 0),
    CONSTRAINT chk_pvp_ended_reason CHECK (ended_reason IN ('knockout', 'forfeit', 'disconnect', 'draw'))
);

CREATE INDEX IF NOT EXISTS idx_pvp_matches_room_created
    ON pvp_matches (room_id, created_at DESC);
