-- Atomic capture & starter selection functions.

CREATE OR REPLACE FUNCTION fn_pokemon_capturar(
    p_character_id UUID,
    p_species_id   INTEGER,
    p_nickname     TEXT,
    p_level        SMALLINT,
    p_hp           SMALLINT,
    p_max_hp       SMALLINT,
    p_ivs          SMALLINT[],
    p_evs          SMALLINT[],
    p_ability_id   TEXT,
    p_ability_slot SMALLINT,
    p_nature       TEXT,
    p_gender       TEXT,
    p_is_shiny     BOOLEAN,
    p_status       TEXT,
    p_ball_item_id TEXT,
    p_caught_map_id TEXT,
    p_moves_json   JSONB
) RETURNS UUID
LANGUAGE plpgsql
AS $$
DECLARE
    v_location   TEXT := 'party';
    v_box_idx    SMALLINT := 0;
    v_slot_idx   SMALLINT := -1;
    v_gender     TEXT := COALESCE(NULLIF(p_gender, ''), 'genderless');
    v_status     TEXT := COALESCE(NULLIF(p_status, ''), 'none');
    v_ball       TEXT := COALESCE(NULLIF(p_ball_item_id, ''), 'ITEM_POKE_BALL');
    v_ot_name    TEXT := '';
    v_mon_id     UUID;
    v_s          SMALLINT;
    v_b          SMALLINT;
    v_mv         JSONB;
BEGIN
    SELECT COALESCE(u.username::text, '')
    INTO v_ot_name
    FROM characters c
    LEFT JOIN users u ON u.id = c.user_id
    WHERE c.id = p_character_id
    FOR UPDATE OF c;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'Personaje no encontrado.' USING ERRCODE = 'P0002';
    END IF;

    IF v_gender NOT IN ('male', 'female', 'genderless') THEN
        v_gender := 'genderless';
    END IF;

    -- Lock active party rows and locate first free slot (0..5).
    PERFORM 1 FROM pokemon_instances
    WHERE character_id = p_character_id AND location = 'party'
    FOR UPDATE;

    FOR v_s IN 0..5 LOOP
        IF NOT EXISTS (
            SELECT 1 FROM pokemon_instances
            WHERE character_id = p_character_id AND location = 'party' AND slot_index = v_s
        ) THEN
            v_slot_idx := v_s;
            EXIT;
        END IF;
    END LOOP;

    -- Party full -> locate first free PC slot across boxes 0..63, slots 0..29.
    IF v_slot_idx < 0 THEN
        v_location := 'pc';
        PERFORM 1 FROM pokemon_instances
        WHERE character_id = p_character_id AND location = 'pc'
        FOR UPDATE;

        <<box_search>>
        FOR v_b IN 0..63 LOOP
            FOR v_s IN 0..29 LOOP
                IF NOT EXISTS (
                    SELECT 1 FROM pokemon_instances
                    WHERE character_id = p_character_id
                      AND location = 'pc'
                      AND box_index = v_b
                      AND slot_index = v_s
                ) THEN
                    v_box_idx := v_b;
                    v_slot_idx := v_s;
                    EXIT box_search;
                END IF;
            END LOOP;
        END LOOP;

        IF v_slot_idx < 0 THEN
            RAISE EXCEPTION 'Las cajas del PC están llenas.' USING ERRCODE = 'P0001';
        END IF;
    END IF;

    INSERT INTO pokemon_instances (
        character_id, species_id, nickname, level, hp, max_hp,
        iv_hp, iv_atk, iv_def, iv_sp_atk, iv_sp_def, iv_spd,
        ev_hp, ev_atk, ev_def, ev_sp_atk, ev_sp_def, ev_spd,
        ability_id, ability_slot, nature, gender, is_shiny, status,
        ball_item_id, ot_character_id, ot_name, met_level,
        location, box_index, slot_index, caught_map_id
    ) VALUES (
        p_character_id, p_species_id, p_nickname, p_level, p_hp, p_max_hp,
        COALESCE(p_ivs[1], 0), COALESCE(p_ivs[2], 0), COALESCE(p_ivs[3], 0),
        COALESCE(p_ivs[4], 0), COALESCE(p_ivs[5], 0), COALESCE(p_ivs[6], 0),
        COALESCE(p_evs[1], 0), COALESCE(p_evs[2], 0), COALESCE(p_evs[3], 0),
        COALESCE(p_evs[4], 0), COALESCE(p_evs[5], 0), COALESCE(p_evs[6], 0),
        p_ability_id, p_ability_slot, p_nature, v_gender, p_is_shiny, v_status,
        v_ball, p_character_id, v_ot_name, p_level,
        v_location, v_box_idx, v_slot_idx, p_caught_map_id
    )
    RETURNING id INTO v_mon_id;

    IF p_moves_json IS NOT NULL AND jsonb_typeof(p_moves_json) = 'array' THEN
        FOR v_mv IN SELECT value FROM jsonb_array_elements(p_moves_json) LOOP
            INSERT INTO pokemon_moves (pokemon_id, slot, move_id, pp, max_pp, pp_ups)
            VALUES (
                v_mon_id,
                (v_mv->>'slot')::SMALLINT,
                v_mv->>'moveId',
                (v_mv->>'pp')::SMALLINT,
                (v_mv->>'maxPp')::SMALLINT,
                COALESCE((v_mv->>'ppUps')::SMALLINT, 0)
            )
            ON CONFLICT (pokemon_id, move_id) DO NOTHING;
        END LOOP;
    END IF;

    INSERT INTO character_pokedex (character_id, species_id, seen, caught, shiny_caught)
    VALUES (p_character_id, p_species_id, TRUE, TRUE, p_is_shiny)
    ON CONFLICT (character_id, species_id)
    DO UPDATE SET
        seen = TRUE,
        caught = TRUE,
        shiny_caught = (character_pokedex.shiny_caught OR EXCLUDED.shiny_caught),
        updated_at = NOW();

    RETURN v_mon_id;
END;
$$;

CREATE OR REPLACE FUNCTION fn_starter_elegir(
    p_character_id UUID,
    p_slot         SMALLINT,
    p_species_id   INTEGER,
    p_nickname     TEXT,
    p_level        SMALLINT,
    p_max_hp       SMALLINT,
    p_ivs          SMALLINT[],
    p_ability_id   TEXT,
    p_nature       TEXT,
    p_gender       TEXT,
    p_map_id       TEXT,
    p_moves_json   JSONB,
    p_is_shiny     BOOLEAN DEFAULT FALSE,
    p_ability_slot SMALLINT DEFAULT 0
) RETURNS UUID
LANGUAGE plpgsql
AS $$
DECLARE
    v_has_starter BOOLEAN;
    v_ot_name     TEXT := '';
    v_mon_id      UUID;
    v_mv          JSONB;
BEGIN
    SELECT c.has_starter, COALESCE(u.username::text, '')
    INTO v_has_starter, v_ot_name
    FROM characters c
    LEFT JOIN users u ON u.id = c.user_id
    WHERE c.id = p_character_id
    FOR UPDATE OF c;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'Personaje no encontrado.' USING ERRCODE = 'P0002';
    END IF;

    IF v_has_starter THEN
        RAISE EXCEPTION 'Ya elegiste tu Pokémon inicial' USING ERRCODE = 'P0001';
    END IF;

    PERFORM 1 FROM character_starters
    WHERE character_id = p_character_id AND slot = p_slot
    FOR UPDATE;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'Opción de inicial no encontrada.' USING ERRCODE = 'P0002';
    END IF;

    INSERT INTO pokemon_instances (
        character_id, species_id, nickname, level, hp, max_hp,
        iv_hp, iv_atk, iv_def, iv_sp_atk, iv_sp_def, iv_spd,
        ability_id, ability_slot, nature, gender, is_shiny, status,
        ball_item_id, ot_character_id, ot_name, met_level,
        location, box_index, slot_index, caught_map_id
    ) VALUES (
        p_character_id, p_species_id, p_nickname, p_level, p_max_hp, p_max_hp,
        COALESCE(p_ivs[1], 0), COALESCE(p_ivs[2], 0), COALESCE(p_ivs[3], 0),
        COALESCE(p_ivs[4], 0), COALESCE(p_ivs[5], 0), COALESCE(p_ivs[6], 0),
        p_ability_id, p_ability_slot, p_nature, p_gender, COALESCE(p_is_shiny, FALSE), 'none',
        'ITEM_POKE_BALL', p_character_id, v_ot_name, p_level,
        'party', 0, 0, p_map_id
    )
    RETURNING id INTO v_mon_id;

    IF p_moves_json IS NOT NULL AND jsonb_typeof(p_moves_json) = 'array' THEN
        FOR v_mv IN SELECT value FROM jsonb_array_elements(p_moves_json) LOOP
            INSERT INTO pokemon_moves (pokemon_id, slot, move_id, pp, max_pp, pp_ups)
            VALUES (
                v_mon_id,
                (v_mv->>'slot')::SMALLINT,
                v_mv->>'moveId',
                (v_mv->>'pp')::SMALLINT,
                (v_mv->>'maxPp')::SMALLINT,
                0
            )
            ON CONFLICT (pokemon_id, move_id) DO NOTHING;
        END LOOP;
    END IF;

    UPDATE character_starters
    SET chosen = TRUE
    WHERE character_id = p_character_id AND slot = p_slot;

    UPDATE characters
    SET has_starter = TRUE, updated_at = NOW()
    WHERE id = p_character_id;

    INSERT INTO character_pokedex (character_id, species_id, seen, caught, shiny_caught)
    VALUES (p_character_id, p_species_id, TRUE, TRUE, COALESCE(p_is_shiny, FALSE))
    ON CONFLICT (character_id, species_id)
    DO UPDATE SET
        seen = TRUE,
        caught = TRUE,
        shiny_caught = (character_pokedex.shiny_caught OR EXCLUDED.shiny_caught),
        updated_at = NOW();

    RETURN v_mon_id;
END;
$$;
