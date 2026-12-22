-- Stores each character's unique randomized trio of first-stage starters.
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

CREATE UNIQUE INDEX IF NOT EXISTS uq_char_starters_chosen
    ON character_starters (character_id)
    WHERE chosen = TRUE;
