-- Atomic Randomlocke encounter zone locking, badge awarding, and character state persistence.

CREATE OR REPLACE FUNCTION fn_ruta_bloquear(
    p_character_id   UUID,
    p_encounter_zone TEXT,
    p_map_id         TEXT,
    p_species_id     INTEGER,
    p_outcome        TEXT
) RETURNS BOOLEAN
LANGUAGE plpgsql
AS $$
DECLARE
    v_rows INTEGER;
BEGIN
    -- Shiny Clause bypasses must never consume a free encounter zone.
    IF p_outcome NOT IN ('caught', 'defeated', 'fled') THEN
        RETURN FALSE;
    END IF;

    INSERT INTO character_route_encounters (character_id, encounter_zone, map_id, species_id, outcome)
    VALUES (p_character_id, p_encounter_zone, p_map_id, p_species_id, p_outcome)
    ON CONFLICT (character_id, encounter_zone) DO NOTHING;

    GET DIAGNOSTICS v_rows = ROW_COUNT;
    RETURN v_rows > 0;
END;
$$;

CREATE OR REPLACE FUNCTION fn_medalla_otorgar(
    p_character_id UUID,
    p_badge_id     TEXT
) RETURNS BOOLEAN
LANGUAGE plpgsql
AS $$
DECLARE
    v_rows INTEGER;
BEGIN
    INSERT INTO character_badges (character_id, badge_id)
    VALUES (p_character_id, p_badge_id)
    ON CONFLICT (character_id, badge_id) DO NOTHING;

    GET DIAGNOSTICS v_rows = ROW_COUNT;
    RETURN v_rows > 0;
END;
$$;

CREATE OR REPLACE FUNCTION fn_personaje_guardar_estado(
    p_character_id UUID,
    p_map_id       TEXT,
    p_x            SMALLINT,
    p_y            SMALLINT,
    p_facing       TEXT,
    p_surfing      BOOLEAN DEFAULT FALSE,
    p_biking       BOOLEAN DEFAULT FALSE
) RETURNS VOID
LANGUAGE plpgsql
AS $$
DECLARE
    v_rows INTEGER;
BEGIN
    UPDATE characters
    SET map_id = p_map_id,
        x = p_x,
        y = p_y,
        facing = p_facing,
        surfing = p_surfing,
        biking = p_biking,
        updated_at = NOW()
    WHERE id = p_character_id;

    GET DIAGNOSTICS v_rows = ROW_COUNT;
    IF v_rows = 0 THEN
        RAISE EXCEPTION 'Personaje no encontrado.' USING ERRCODE = 'P0002';
    END IF;
END;
$$;
