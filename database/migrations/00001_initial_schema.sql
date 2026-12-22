-- +goose Up
-- ==============================================================================
-- Migration 00001: Initial PokeMNO relational schema (PostgreSQL)
-- Consolidates all base extensions, tables, constraints, and indexes.
-- ==============================================================================

-- Extensions
CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE EXTENSION IF NOT EXISTS citext;

-- 01: users
CREATE TABLE IF NOT EXISTS users (
    id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    username      CITEXT      NOT NULL UNIQUE,
    password_hash TEXT        NOT NULL,
    role          TEXT        NOT NULL DEFAULT 'player',
    is_active     BOOLEAN     NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_users_username_len CHECK (char_length(username::text) BETWEEN 3 AND 24),
    CONSTRAINT chk_users_role CHECK (role IN ('player', 'admin'))
);

-- 02: sessions
CREATE TABLE IF NOT EXISTS sessions (
    id                 UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id            UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    refresh_token_hash TEXT        NOT NULL UNIQUE,
    expires_at         TIMESTAMPTZ NOT NULL,
    revoked_at         TIMESTAMPTZ,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_sessions_expiry CHECK (expires_at > created_at)
);

CREATE INDEX IF NOT EXISTS idx_sessions_user_active
    ON sessions (user_id)
    WHERE revoked_at IS NULL;

-- 03: rooms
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

-- 04: characters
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

-- 05: pokemon_instances
CREATE TABLE IF NOT EXISTS pokemon_instances (
    id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    character_id  UUID        NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    species_id    INTEGER     NOT NULL,
    form_id       TEXT,
    nickname      TEXT        NOT NULL,
    level         SMALLINT    NOT NULL DEFAULT 5,
    exp           INTEGER     NOT NULL DEFAULT 0,
    hp            SMALLINT    NOT NULL,
    max_hp        SMALLINT    NOT NULL,
    iv_hp         SMALLINT    NOT NULL DEFAULT 0,
    iv_atk        SMALLINT    NOT NULL DEFAULT 0,
    iv_def        SMALLINT    NOT NULL DEFAULT 0,
    iv_sp_atk     SMALLINT    NOT NULL DEFAULT 0,
    iv_sp_def     SMALLINT    NOT NULL DEFAULT 0,
    iv_spd        SMALLINT    NOT NULL DEFAULT 0,
    ev_hp         SMALLINT    NOT NULL DEFAULT 0,
    ev_atk        SMALLINT    NOT NULL DEFAULT 0,
    ev_def        SMALLINT    NOT NULL DEFAULT 0,
    ev_sp_atk     SMALLINT    NOT NULL DEFAULT 0,
    ev_sp_def     SMALLINT    NOT NULL DEFAULT 0,
    ev_spd        SMALLINT    NOT NULL DEFAULT 0,
    ability_id    TEXT        NOT NULL,
    nature        TEXT        NOT NULL,
    gender        TEXT        NOT NULL DEFAULT 'genderless',
    is_shiny      BOOLEAN     NOT NULL DEFAULT FALSE,
    status        TEXT        NOT NULL DEFAULT 'none',
    held_item_id  TEXT,
    location      TEXT        NOT NULL DEFAULT 'party',
    box_index     SMALLINT    NOT NULL DEFAULT 0,
    slot_index    SMALLINT    NOT NULL DEFAULT 0,
    caught_map_id TEXT,
    met_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    dead_at       TIMESTAMPTZ,
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_pokemon_species CHECK (species_id > 0),
    CONSTRAINT chk_pokemon_nickname CHECK (char_length(nickname) BETWEEN 1 AND 16),
    CONSTRAINT chk_pokemon_level CHECK (level BETWEEN 1 AND 100),
    CONSTRAINT chk_pokemon_exp CHECK (exp >= 0),
    CONSTRAINT chk_pokemon_hp CHECK (max_hp > 0 AND hp BETWEEN 0 AND max_hp),
    CONSTRAINT chk_pokemon_ivs CHECK (
        iv_hp BETWEEN 0 AND 31 AND iv_atk BETWEEN 0 AND 31 AND iv_def BETWEEN 0 AND 31 AND
        iv_sp_atk BETWEEN 0 AND 31 AND iv_sp_def BETWEEN 0 AND 31 AND iv_spd BETWEEN 0 AND 31
    ),
    CONSTRAINT chk_pokemon_evs CHECK (
        ev_hp BETWEEN 0 AND 252 AND ev_atk BETWEEN 0 AND 252 AND ev_def BETWEEN 0 AND 252 AND
        ev_sp_atk BETWEEN 0 AND 252 AND ev_sp_def BETWEEN 0 AND 252 AND ev_spd BETWEEN 0 AND 252 AND
        (ev_hp + ev_atk + ev_def + ev_sp_atk + ev_sp_def + ev_spd) <= 510
    ),
    CONSTRAINT chk_pokemon_gender CHECK (gender IN ('male', 'female', 'genderless')),
    CONSTRAINT chk_pokemon_status CHECK (status IN ('none', 'psn', 'tox', 'brn', 'par', 'slp', 'frz')),
    CONSTRAINT chk_pokemon_location CHECK (location IN ('party', 'pc', 'graveyard', 'daycare')),
    CONSTRAINT chk_pokemon_slot CHECK (box_index >= 0 AND slot_index >= 0),
    CONSTRAINT chk_pokemon_party_slot CHECK (location <> 'party' OR slot_index BETWEEN 0 AND 5),
    CONSTRAINT chk_pokemon_dead_state CHECK ((location = 'graveyard') = (dead_at IS NOT NULL))
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_pokemon_party_slot
    ON pokemon_instances (character_id, slot_index)
    WHERE location = 'party';

CREATE UNIQUE INDEX IF NOT EXISTS uq_pokemon_pc_slot
    ON pokemon_instances (character_id, box_index, slot_index)
    WHERE location = 'pc';

CREATE INDEX IF NOT EXISTS idx_pokemon_character_location
    ON pokemon_instances (character_id, location, box_index, slot_index);

-- 06: pokemon_moves
CREATE TABLE IF NOT EXISTS pokemon_moves (
    pokemon_id UUID     NOT NULL REFERENCES pokemon_instances(id) ON DELETE CASCADE,
    slot       SMALLINT NOT NULL,
    move_id    TEXT     NOT NULL,
    pp         SMALLINT NOT NULL,
    max_pp     SMALLINT NOT NULL,

    PRIMARY KEY (pokemon_id, slot),
    CONSTRAINT chk_pokemon_moves_slot CHECK (slot BETWEEN 0 AND 3),
    CONSTRAINT chk_pokemon_moves_pp CHECK (max_pp > 0 AND pp BETWEEN 0 AND max_pp)
);

-- 07: character_items
CREATE TABLE IF NOT EXISTS character_items (
    character_id UUID    NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    item_id      TEXT    NOT NULL,
    quantity     INTEGER NOT NULL,

    PRIMARY KEY (character_id, item_id),
    CONSTRAINT chk_character_items_qty CHECK (quantity > 0)
);

-- 08: character_flags
CREATE TABLE IF NOT EXISTS character_flags (
    character_id UUID        NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    flag_key     TEXT        NOT NULL,
    value        INTEGER     NOT NULL DEFAULT 1,
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (character_id, flag_key)
);

-- 09: character_badges
CREATE TABLE IF NOT EXISTS character_badges (
    character_id UUID        NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    badge_id     TEXT        NOT NULL,
    earned_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (character_id, badge_id)
);

-- 10: character_route_encounters
CREATE TABLE IF NOT EXISTS character_route_encounters (
    character_id UUID        NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    map_id       TEXT        NOT NULL,
    species_id   INTEGER     NOT NULL,
    outcome      TEXT        NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (character_id, map_id),
    CONSTRAINT chk_route_enc_species CHECK (species_id > 0),
    CONSTRAINT chk_route_enc_outcome CHECK (outcome IN ('caught', 'defeated', 'fled', 'shiny_bypass'))
);

-- 11: character_pokedex
CREATE TABLE IF NOT EXISTS character_pokedex (
    character_id UUID        NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    species_id   INTEGER     NOT NULL,
    seen         BOOLEAN     NOT NULL DEFAULT TRUE,
    caught       BOOLEAN     NOT NULL DEFAULT FALSE,
    shiny_caught BOOLEAN     NOT NULL DEFAULT FALSE,
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (character_id, species_id),
    CONSTRAINT chk_pokedex_species CHECK (species_id > 0),
    CONSTRAINT chk_pokedex_consistency CHECK (NOT caught OR seen),
    CONSTRAINT chk_pokedex_shiny CHECK (NOT shiny_caught OR caught)
);

-- 12: trades
CREATE TABLE IF NOT EXISTS trades (
    id                  UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    room_id             UUID        NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    initiator_char_id   UUID        NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    partner_char_id     UUID        NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    initiator_mon_id    UUID        REFERENCES pokemon_instances(id) ON DELETE SET NULL,
    partner_mon_id      UUID        REFERENCES pokemon_instances(id) ON DELETE SET NULL,
    initiator_confirmed BOOLEAN     NOT NULL DEFAULT FALSE,
    partner_confirmed   BOOLEAN     NOT NULL DEFAULT FALSE,
    status              TEXT        NOT NULL DEFAULT 'pending',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_trades_distinct_chars CHECK (initiator_char_id <> partner_char_id),
    CONSTRAINT chk_trades_distinct_mons CHECK (
        initiator_mon_id IS NULL OR partner_mon_id IS NULL OR initiator_mon_id <> partner_mon_id
    ),
    CONSTRAINT chk_trades_status CHECK (status IN ('pending', 'open', 'completed', 'cancelled'))
);

CREATE INDEX IF NOT EXISTS idx_trades_room_status
    ON trades (room_id, status, updated_at DESC);

-- 13: chat_messages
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

-- 14: feed_events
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

-- 15: character_starters
CREATE TABLE IF NOT EXISTS character_starters (
    character_id UUID     NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    slot         SMALLINT NOT NULL,
    species_id   INTEGER  NOT NULL,
    level        SMALLINT NOT NULL DEFAULT 5,
    chosen       BOOLEAN  NOT NULL DEFAULT FALSE,

    PRIMARY KEY (character_id, slot),
    CONSTRAINT chk_char_starters_slot CHECK (slot BETWEEN 0 AND 2),
    CONSTRAINT chk_char_starters_species CHECK (species_id > 0),
    CONSTRAINT chk_char_starters_level CHECK (level BETWEEN 1 AND 100)
);

-- +goose Down
DROP TABLE IF EXISTS character_starters;
DROP TABLE IF EXISTS feed_events;
DROP TABLE IF EXISTS chat_messages;
DROP TABLE IF EXISTS trades;
DROP TABLE IF EXISTS character_pokedex;
DROP TABLE IF EXISTS character_route_encounters;
DROP TABLE IF EXISTS character_badges;
DROP TABLE IF EXISTS character_flags;
DROP TABLE IF EXISTS character_items;
DROP TABLE IF EXISTS pokemon_moves;
DROP TABLE IF EXISTS pokemon_instances;
DROP TABLE IF EXISTS characters;
DROP TABLE IF EXISTS rooms;
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS users;
DROP EXTENSION IF EXISTS citext;
DROP EXTENSION IF EXISTS pgcrypto;
