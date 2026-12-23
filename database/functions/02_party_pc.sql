-- Atomic party ordering, PC storage transfer, and Permadeath graveyard functions.
--
-- LOCK ORDER (all PL/pgSQL functions): characters -> trades -> pokemon_instances,
-- always ascending by id or slot_index within each table.

CREATE OR REPLACE FUNCTION fn_party_compactar(p_character_id UUID)
RETURNS VOID
LANGUAGE plpgsql
AS $$
DECLARE
    v_ids UUID[];
    v_id  UUID;
    v_idx SMALLINT := 0;
BEGIN
    SELECT ARRAY(
        SELECT id FROM pokemon_instances
        WHERE character_id = p_character_id AND location = 'party'
        ORDER BY slot_index ASC
        FOR UPDATE
    ) INTO v_ids;

    IF v_ids IS NULL OR array_length(v_ids, 1) IS NULL THEN
        RETURN;
    END IF;

    FOREACH v_id IN ARRAY v_ids LOOP
        UPDATE pokemon_instances SET location = 'transit' WHERE id = v_id;
    END LOOP;

    FOREACH v_id IN ARRAY v_ids LOOP
        UPDATE pokemon_instances
        SET location = 'party', box_index = 0, slot_index = v_idx, updated_at = NOW()
        WHERE id = v_id;
        v_idx := v_idx + 1;
    END LOOP;
END;
$$;

CREATE OR REPLACE FUNCTION fn_pokemon_swap_party(
    p_character_id UUID,
    p_from_slot    SMALLINT,
    p_to_slot      SMALLINT
) RETURNS VOID
LANGUAGE plpgsql
AS $$
DECLARE
    v_id_a UUID;
    v_id_b UUID;
    v_first_slot  SMALLINT;
    v_second_slot SMALLINT;
    v_id_first    UUID;
    v_id_second   UUID;
BEGIN
    IF p_from_slot < 0 OR p_from_slot > 5 OR p_to_slot < 0 OR p_to_slot > 5 OR p_from_slot = p_to_slot THEN
        RAISE EXCEPTION 'Slots de equipo inválidos.' USING ERRCODE = 'P0001';
    END IF;

    v_first_slot  := LEAST(p_from_slot, p_to_slot);
    v_second_slot := GREATEST(p_from_slot, p_to_slot);

    SELECT id INTO v_id_first
    FROM pokemon_instances
    WHERE character_id = p_character_id AND location = 'party' AND slot_index = v_first_slot
    FOR UPDATE;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'Pokémon no encontrado en el equipo.' USING ERRCODE = 'P0002';
    END IF;

    SELECT id INTO v_id_second
    FROM pokemon_instances
    WHERE character_id = p_character_id AND location = 'party' AND slot_index = v_second_slot
    FOR UPDATE;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'Pokémon no encontrado en el equipo.' USING ERRCODE = 'P0002';
    END IF;

    IF p_from_slot < p_to_slot THEN
        v_id_a := v_id_first;
        v_id_b := v_id_second;
    ELSE
        v_id_a := v_id_second;
        v_id_b := v_id_first;
    END IF;

    UPDATE pokemon_instances SET location = 'transit' WHERE id = v_id_a;
    UPDATE pokemon_instances SET slot_index = p_from_slot, updated_at = NOW() WHERE id = v_id_b;
    UPDATE pokemon_instances SET location = 'party', slot_index = p_to_slot, updated_at = NOW() WHERE id = v_id_a;
END;
$$;

CREATE OR REPLACE FUNCTION fn_pokemon_mover_pc(
    p_character_id UUID,
    p_pokemon_id   UUID,
    p_direction    TEXT
) RETURNS VOID
LANGUAGE plpgsql
AS $$
DECLARE
    v_party_count INTEGER;
    v_box_idx     SMALLINT := -1;
    v_slot_idx    SMALLINT := -1;
    v_b           SMALLINT;
    v_s           SMALLINT;
    v_rows        INTEGER;
BEGIN
    IF p_direction = 'deposit' THEN
        PERFORM 1 FROM pokemon_instances
        WHERE character_id = p_character_id AND location = 'party'
        FOR UPDATE;

        SELECT COUNT(*) INTO v_party_count
        FROM pokemon_instances
        WHERE character_id = p_character_id AND location = 'party';

        IF v_party_count <= 1 THEN
            RAISE EXCEPTION 'Necesitas llevar al menos 1 Pokémon en tu equipo.' USING ERRCODE = 'P0001';
        END IF;

        PERFORM 1 FROM pokemon_instances
        WHERE character_id = p_character_id AND location = 'pc'
        FOR UPDATE;

        <<find_pc>>
        FOR v_b IN 0..63 LOOP
            FOR v_s IN 0..29 LOOP
                IF NOT EXISTS (
                    SELECT 1 FROM pokemon_instances
                    WHERE character_id = p_character_id AND location = 'pc' AND box_index = v_b AND slot_index = v_s
                ) THEN
                    v_box_idx := v_b;
                    v_slot_idx := v_s;
                    EXIT find_pc;
                END IF;
            END LOOP;
        END LOOP;

        IF v_slot_idx < 0 THEN
            RAISE EXCEPTION 'Las cajas del PC están llenas.' USING ERRCODE = 'P0001';
        END IF;

        UPDATE pokemon_instances
        SET location = 'pc', box_index = v_box_idx, slot_index = v_slot_idx, updated_at = NOW()
        WHERE id = p_pokemon_id AND character_id = p_character_id AND location = 'party';
        GET DIAGNOSTICS v_rows = ROW_COUNT;

        IF v_rows = 0 THEN
            RAISE EXCEPTION 'Pokémon no encontrado en el equipo.' USING ERRCODE = 'P0002';
        END IF;

        PERFORM fn_party_compactar(p_character_id);

    ELSIF p_direction = 'withdraw' THEN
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

        IF v_slot_idx < 0 THEN
            RAISE EXCEPTION 'Tu equipo ya tiene 6 Pokémon.' USING ERRCODE = 'P0001';
        END IF;

        UPDATE pokemon_instances
        SET location = 'party', box_index = 0, slot_index = v_slot_idx, updated_at = NOW()
        WHERE id = p_pokemon_id AND character_id = p_character_id AND location = 'pc';
        GET DIAGNOSTICS v_rows = ROW_COUNT;

        IF v_rows = 0 THEN
            RAISE EXCEPTION 'Pokémon no encontrado en el PC.' USING ERRCODE = 'P0002';
        END IF;
    ELSE
        RAISE EXCEPTION 'Dirección de movimiento PC inválida: %', p_direction USING ERRCODE = 'P0001';
    END IF;
END;
$$;

CREATE OR REPLACE FUNCTION fn_pokemon_enviar_cementerio(
    p_character_id UUID,
    p_pokemon_id   UUID,
    p_death_map_id TEXT DEFAULT NULL,
    p_death_cause  TEXT DEFAULT NULL
) RETURNS VOID
LANGUAGE plpgsql
AS $$
DECLARE
    v_loc TEXT;
BEGIN
    SELECT location INTO v_loc
    FROM pokemon_instances
    WHERE id = p_pokemon_id AND character_id = p_character_id
    FOR UPDATE;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'Pokémon no encontrado.' USING ERRCODE = 'P0002';
    END IF;

    IF v_loc = 'graveyard' THEN
        RETURN;
    END IF;

    UPDATE pokemon_instances
    SET location = 'graveyard',
        hp = 0,
        status = 'none',
        box_index = 0,
        slot_index = 0,
        dead_at = NOW(),
        death_map_id = p_death_map_id,
        death_cause = p_death_cause,
        updated_at = NOW()
    WHERE id = p_pokemon_id AND character_id = p_character_id;

    IF v_loc = 'party' THEN
        PERFORM fn_party_compactar(p_character_id);
    END IF;
END;
$$;
