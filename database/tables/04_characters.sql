-- One character per (user, room), so the same account can play multiple Randomlocke seeds.
CREATE TABLE IF NOT EXISTS characters (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id        UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    room_id        UUID        NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    avatar_id      SMALLINT    NOT NULL DEFAULT 0,
    avatar_style   JSONB       NOT NULL DEFAULT '{"base":"brendan","skin":0,"hair":0,"outfit":0,"accent":0,"pants":0}'::jsonb,
    map_id         TEXT        NOT NULL DEFAULT 'MAP_LITTLEROOT_TOWN',
    x              SMALLINT    NOT NULL DEFAULT 10,
    y              SMALLINT    NOT NULL DEFAULT 9,
    facing         TEXT        NOT NULL DEFAULT 'down',
    money          INTEGER     NOT NULL DEFAULT 3000,
    has_starter    BOOLEAN     NOT NULL DEFAULT FALSE,
    respawn_map_id TEXT        NOT NULL DEFAULT 'MAP_LITTLEROOT_TOWN',
    respawn_x      SMALLINT    NOT NULL DEFAULT 10,
    respawn_y      SMALLINT    NOT NULL DEFAULT 9,
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT uq_characters_user_room UNIQUE (user_id, room_id),
    CONSTRAINT chk_characters_facing CHECK (facing IN ('down', 'up', 'left', 'right')),
    CONSTRAINT chk_characters_coords CHECK (x >= 0 AND y >= 0 AND respawn_x >= 0 AND respawn_y >= 0),
    CONSTRAINT chk_characters_money CHECK (money >= 0)
);

CREATE INDEX IF NOT EXISTS idx_characters_room_map ON characters (room_id, map_id);
