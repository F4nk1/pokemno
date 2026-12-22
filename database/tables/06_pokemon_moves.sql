CREATE TABLE IF NOT EXISTS pokemon_moves (
    pokemon_id UUID     NOT NULL REFERENCES pokemon_instances(id) ON DELETE CASCADE,
    slot       SMALLINT NOT NULL,
    move_id    TEXT     NOT NULL,
    pp         SMALLINT NOT NULL,
    max_pp     SMALLINT NOT NULL,
    pp_ups     SMALLINT NOT NULL DEFAULT 0,

    PRIMARY KEY (pokemon_id, slot),
    CONSTRAINT uq_pokemon_moves_unique UNIQUE (pokemon_id, move_id),
    CONSTRAINT chk_pokemon_moves_slot CHECK (slot BETWEEN 0 AND 3),
    CONSTRAINT chk_pokemon_moves_pp CHECK (max_pp > 0 AND pp BETWEEN 0 AND max_pp),
    CONSTRAINT chk_pokemon_moves_pp_ups CHECK (pp_ups BETWEEN 0 AND 3)
);
