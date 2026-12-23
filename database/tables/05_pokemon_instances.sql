-- Pokemon instances with full Gen 1-9 / BoxPokemon parity and Randomlocke graveyard invariants.
CREATE TABLE IF NOT EXISTS pokemon_instances (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    character_id    UUID        NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    species_id      INTEGER     NOT NULL,
    form_id         TEXT,
    nickname        TEXT        NOT NULL,
    level           SMALLINT    NOT NULL DEFAULT 5,
    exp             INTEGER     NOT NULL DEFAULT 0,
    hp              SMALLINT    NOT NULL,
    max_hp          SMALLINT    NOT NULL,
    friendship      SMALLINT    NOT NULL DEFAULT 70,
    iv_hp           SMALLINT    NOT NULL DEFAULT 0,
    iv_atk          SMALLINT    NOT NULL DEFAULT 0,
    iv_def          SMALLINT    NOT NULL DEFAULT 0,
    iv_sp_atk       SMALLINT    NOT NULL DEFAULT 0,
    iv_sp_def       SMALLINT    NOT NULL DEFAULT 0,
    iv_spd          SMALLINT    NOT NULL DEFAULT 0,
    ev_hp           SMALLINT    NOT NULL DEFAULT 0,
    ev_atk          SMALLINT    NOT NULL DEFAULT 0,
    ev_def          SMALLINT    NOT NULL DEFAULT 0,
    ev_sp_atk       SMALLINT    NOT NULL DEFAULT 0,
    ev_sp_def       SMALLINT    NOT NULL DEFAULT 0,
    ev_spd          SMALLINT    NOT NULL DEFAULT 0,
    ability_id      TEXT        NOT NULL,
    ability_slot    SMALLINT    NOT NULL DEFAULT 0,
    nature          TEXT        NOT NULL,
    gender          TEXT        NOT NULL DEFAULT 'genderless',
    is_shiny        BOOLEAN     NOT NULL DEFAULT FALSE,
    status          TEXT        NOT NULL DEFAULT 'none',
    held_item_id    TEXT,
    ball_item_id    TEXT        NOT NULL DEFAULT 'ITEM_POKE_BALL',
    ot_character_id UUID        REFERENCES characters(id) ON DELETE SET NULL,
    ot_name         TEXT        NOT NULL DEFAULT '',
    met_level       SMALLINT    NOT NULL DEFAULT 5,
    location        TEXT        NOT NULL DEFAULT 'party',
    box_index       SMALLINT    NOT NULL DEFAULT 0,
    slot_index      SMALLINT    NOT NULL DEFAULT 0,
    caught_map_id   TEXT,
    met_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    dead_at         TIMESTAMPTZ,
    death_map_id    TEXT,
    death_cause     TEXT,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_pokemon_species CHECK (species_id > 0),
    CONSTRAINT chk_pokemon_nickname CHECK (char_length(nickname) BETWEEN 1 AND 16),
    CONSTRAINT chk_pokemon_level CHECK (level BETWEEN 1 AND 100),
    CONSTRAINT chk_pokemon_met_level CHECK (met_level BETWEEN 1 AND 100),
    CONSTRAINT chk_pokemon_exp CHECK (exp >= 0),
    CONSTRAINT chk_pokemon_hp CHECK (max_hp > 0 AND hp BETWEEN 0 AND max_hp),
    CONSTRAINT chk_pokemon_friendship CHECK (friendship BETWEEN 0 AND 255),
    CONSTRAINT chk_pokemon_ability_slot CHECK (ability_slot BETWEEN 0 AND 2),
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
    CONSTRAINT chk_pokemon_location CHECK (location IN ('party', 'pc', 'graveyard', 'daycare', 'transit')),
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
