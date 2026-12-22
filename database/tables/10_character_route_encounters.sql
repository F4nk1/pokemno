-- Enforces the core Randomlocke rule: one first encounter per character per encounter zone
-- (grouping multi-floor caves/dungeons under the same encounter_zone).
-- Shiny Clause bypasses must NOT insert into this table so free zones remain available.
CREATE TABLE IF NOT EXISTS character_route_encounters (
    character_id   UUID        NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    encounter_zone TEXT        NOT NULL,
    map_id         TEXT        NOT NULL,
    species_id     INTEGER     NOT NULL,
    outcome        TEXT        NOT NULL,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (character_id, encounter_zone),
    CONSTRAINT chk_route_enc_species CHECK (species_id > 0),
    CONSTRAINT chk_route_enc_outcome CHECK (outcome IN ('caught', 'defeated', 'fled'))
);
