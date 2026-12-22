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
