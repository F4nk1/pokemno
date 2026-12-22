-- One character per (user, room), with PBH traversal/repel/escape/playtime parity fields.
CREATE TABLE IF NOT EXISTS characters (
    id                UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id           UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    room_id           UUID        NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    avatar_style      JSONB       NOT NULL DEFAULT '{"base":"brendan","skin":0,"hair":0,"outfit":0,"accent":0,"pants":0}'::jsonb,
    map_id            TEXT        NOT NULL DEFAULT 'MAP_LITTLEROOT_TOWN',
    x                 SMALLINT    NOT NULL DEFAULT 10,
    y                 SMALLINT    NOT NULL DEFAULT 9,
    facing            TEXT        NOT NULL DEFAULT 'down',
    surfing           BOOLEAN     NOT NULL DEFAULT FALSE,
    biking            BOOLEAN     NOT NULL DEFAULT FALSE,
    repel_steps       SMALLINT    NOT NULL DEFAULT 0,
    repel_item_id     TEXT,
    escape_map_id     TEXT,
    escape_x          SMALLINT,
    escape_y          SMALLINT,
    registered_item_id TEXT,
    play_time_seconds INTEGER     NOT NULL DEFAULT 0,
    money             INTEGER     NOT NULL DEFAULT 3000,
    has_starter       BOOLEAN     NOT NULL DEFAULT FALSE,
    respawn_map_id    TEXT        NOT NULL DEFAULT 'MAP_LITTLEROOT_TOWN',
    respawn_x         SMALLINT    NOT NULL DEFAULT 10,
    respawn_y         SMALLINT    NOT NULL DEFAULT 9,
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT uq_characters_user_room UNIQUE (user_id, room_id),
    CONSTRAINT chk_characters_facing CHECK (facing IN ('down', 'up', 'left', 'right')),
    CONSTRAINT chk_characters_coords CHECK (x >= 0 AND y >= 0 AND respawn_x >= 0 AND respawn_y >= 0),
    CONSTRAINT chk_characters_escape_x CHECK (escape_x IS NULL OR escape_x >= 0),
    CONSTRAINT chk_characters_escape_y CHECK (escape_y IS NULL OR escape_y >= 0),
    CONSTRAINT chk_characters_repel_steps CHECK (repel_steps >= 0),
    CONSTRAINT chk_characters_play_time CHECK (play_time_seconds >= 0),
    CONSTRAINT chk_characters_money CHECK (money >= 0)
);

CREATE INDEX IF NOT EXISTS idx_characters_room_map ON characters (room_id, map_id);
