-- Enforces the core Randomlocke rule: one first encounter recorded per character per route/map.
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
