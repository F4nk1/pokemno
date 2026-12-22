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
