-- Atomic player-to-player trade opening, offering, and completion functions.
--
-- LOCK ORDER (all PL/pgSQL functions): characters -> trades -> pokemon_instances,
-- always ascending by id or slot_index within each table.

CREATE OR REPLACE FUNCTION fn_trade_abrir(
    p_room_id           UUID,
    p_initiator_char_id UUID,
    p_partner_char_id   UUID
) RETURNS trades
LANGUAGE plpgsql
AS $$
DECLARE
    v_trade trades%ROWTYPE;
BEGIN
    IF p_initiator_char_id = p_partner_char_id THEN
        RAISE EXCEPTION 'No puedes intercambiar contigo mismo.' USING ERRCODE = 'P0001';
    END IF;

    INSERT INTO trades (room_id, initiator_char_id, partner_char_id, status)
    VALUES (p_room_id, p_initiator_char_id, p_partner_char_id, 'pending')
    RETURNING * INTO v_trade;

    RETURN v_trade;
END;
$$;

CREATE OR REPLACE FUNCTION fn_trade_ofrecer(
    p_trade_id   UUID,
    p_char_id    UUID,
    p_pokemon_id UUID
) RETURNS trades
LANGUAGE plpgsql
AS $$
DECLARE
    v_owner_id UUID;
    v_trade    trades%ROWTYPE;
BEGIN
    SELECT * INTO v_trade
    FROM trades
    WHERE id = p_trade_id
    FOR UPDATE;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'Intercambio no encontrado.' USING ERRCODE = 'P0002';
    END IF;

    IF v_trade.status <> 'open' THEN
        RAISE EXCEPTION 'El intercambio ya no está abierto.' USING ERRCODE = 'P0001';
    END IF;

    IF p_char_id <> v_trade.initiator_char_id AND p_char_id <> v_trade.partner_char_id THEN
        RAISE EXCEPTION 'No formas parte de este intercambio.' USING ERRCODE = 'P0001';
    END IF;

    SELECT character_id INTO v_owner_id
    FROM pokemon_instances
    WHERE id = p_pokemon_id AND location = 'party' AND dead_at IS NULL
    FOR UPDATE;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'Pokémon no disponible en tu equipo.' USING ERRCODE = 'P0002';
    END IF;

    IF v_owner_id <> p_char_id THEN
        RAISE EXCEPTION 'Ese Pokémon no pertenece a tu equipo.' USING ERRCODE = 'P0001';
    END IF;

    -- Prevent offering a Pokemon already locked in another active trade.
    IF EXISTS (
        SELECT 1 FROM trades
        WHERE id <> p_trade_id
          AND status IN ('pending', 'open')
          AND (initiator_mon_id = p_pokemon_id OR partner_mon_id = p_pokemon_id)
    ) THEN
        RAISE EXCEPTION 'Ese Pokémon ya está ofrecido en otro intercambio activo.' USING ERRCODE = '23505';
    END IF;

    IF p_char_id = v_trade.initiator_char_id THEN
        UPDATE trades
        SET initiator_mon_id = p_pokemon_id,
            initiator_confirmed = FALSE,
            partner_confirmed = FALSE,
            updated_at = NOW()
        WHERE id = p_trade_id
        RETURNING * INTO v_trade;
    ELSIF p_char_id = v_trade.partner_char_id THEN
        UPDATE trades
        SET partner_mon_id = p_pokemon_id,
            initiator_confirmed = FALSE,
            partner_confirmed = FALSE,
            updated_at = NOW()
        WHERE id = p_trade_id
        RETURNING * INTO v_trade;
    ELSE
        RAISE EXCEPTION 'No formas parte de este intercambio.' USING ERRCODE = 'P0001';
    END IF;

    RETURN v_trade;
END;
$$;

CREATE OR REPLACE FUNCTION fn_trade_completar(
    p_trade_id UUID,
    p_char_id  UUID
) RETURNS TABLE(
    id                  UUID,
    room_id             UUID,
    initiator_char_id   UUID,
    partner_char_id     UUID,
    initiator_mon_id    UUID,
    partner_mon_id      UUID,
    initiator_confirmed BOOLEAN,
    partner_confirmed   BOOLEAN,
    status              TEXT,
    created_at          TIMESTAMPTZ,
    updated_at          TIMESTAMPTZ,
    completed           BOOLEAN
)
LANGUAGE plpgsql
AS $$
DECLARE
    v_trade      trades%ROWTYPE;
    v_i_mon      pokemon_instances%ROWTYPE;
    v_p_mon      pokemon_instances%ROWTYPE;
    v_completed  BOOLEAN := FALSE;
BEGIN
    SELECT * INTO v_trade
    FROM trades
    WHERE trades.id = p_trade_id
    FOR UPDATE;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'Intercambio no encontrado.' USING ERRCODE = 'P0002';
    END IF;

    IF v_trade.status <> 'open' THEN
        RAISE EXCEPTION 'El intercambio no está activo.' USING ERRCODE = 'P0001';
    END IF;

    IF v_trade.initiator_mon_id IS NULL OR v_trade.partner_mon_id IS NULL THEN
        RAISE EXCEPTION 'Ambos jugadores deben elegir un Pokémon antes de confirmar.' USING ERRCODE = 'P0001';
    END IF;

    IF p_char_id = v_trade.initiator_char_id THEN
        v_trade.initiator_confirmed := TRUE;
    ELSIF p_char_id = v_trade.partner_char_id THEN
        v_trade.partner_confirmed := TRUE;
    ELSE
        RAISE EXCEPTION 'No formas parte de este intercambio.' USING ERRCODE = 'P0001';
    END IF;

    IF v_trade.initiator_confirmed AND v_trade.partner_confirmed THEN
        -- Lock in deterministic UUID order to prevent deadlocks.
        IF v_trade.initiator_mon_id < v_trade.partner_mon_id THEN
            SELECT * INTO v_i_mon FROM pokemon_instances WHERE pokemon_instances.id = v_trade.initiator_mon_id FOR UPDATE;
            SELECT * INTO v_p_mon FROM pokemon_instances WHERE pokemon_instances.id = v_trade.partner_mon_id FOR UPDATE;
        ELSE
            SELECT * INTO v_p_mon FROM pokemon_instances WHERE pokemon_instances.id = v_trade.partner_mon_id FOR UPDATE;
            SELECT * INTO v_i_mon FROM pokemon_instances WHERE pokemon_instances.id = v_trade.initiator_mon_id FOR UPDATE;
        END IF;

        IF v_i_mon.id IS NULL OR v_p_mon.id IS NULL
           OR v_i_mon.character_id <> v_trade.initiator_char_id
           OR v_p_mon.character_id <> v_trade.partner_char_id
           OR v_i_mon.location <> 'party'
           OR v_p_mon.location <> 'party' THEN
            RAISE EXCEPTION 'Uno de los Pokémon ya no está disponible en el equipo.' USING ERRCODE = 'P0001';
        END IF;

        -- Swap atomically via temporary transit location to avoid unique slot collision.
        UPDATE pokemon_instances
        SET location = 'transit', box_index = 0, slot_index = 0, updated_at = NOW()
        WHERE pokemon_instances.id = v_i_mon.id;

        UPDATE pokemon_instances
        SET character_id = v_trade.initiator_char_id, location = 'party', box_index = 0, slot_index = v_i_mon.slot_index, updated_at = NOW()
        WHERE pokemon_instances.id = v_p_mon.id;

        UPDATE pokemon_instances
        SET character_id = v_trade.partner_char_id, location = 'party', box_index = 0, slot_index = v_p_mon.slot_index, updated_at = NOW()
        WHERE pokemon_instances.id = v_i_mon.id;

        INSERT INTO character_pokedex (character_id, species_id, seen, caught, shiny_caught)
        VALUES (v_trade.initiator_char_id, v_p_mon.species_id, TRUE, TRUE, v_p_mon.is_shiny)
        ON CONFLICT (character_id, species_id)
        DO UPDATE SET seen = TRUE, caught = TRUE, shiny_caught = (character_pokedex.shiny_caught OR EXCLUDED.shiny_caught), updated_at = NOW();

        INSERT INTO character_pokedex (character_id, species_id, seen, caught, shiny_caught)
        VALUES (v_trade.partner_char_id, v_i_mon.species_id, TRUE, TRUE, v_i_mon.is_shiny)
        ON CONFLICT (character_id, species_id)
        DO UPDATE SET seen = TRUE, caught = TRUE, shiny_caught = (character_pokedex.shiny_caught OR EXCLUDED.shiny_caught), updated_at = NOW();

        v_trade.status := 'completed';
        v_completed := TRUE;
    END IF;

    UPDATE trades
    SET initiator_confirmed = v_trade.initiator_confirmed,
        partner_confirmed = v_trade.partner_confirmed,
        status = v_trade.status,
        updated_at = NOW()
    WHERE trades.id = p_trade_id
    RETURNING * INTO v_trade;

    RETURN QUERY SELECT
        v_trade.id, v_trade.room_id, v_trade.initiator_char_id, v_trade.partner_char_id,
        v_trade.initiator_mon_id, v_trade.partner_mon_id,
        v_trade.initiator_confirmed, v_trade.partner_confirmed,
        v_trade.status, v_trade.created_at, v_trade.updated_at,
        v_completed;
END;
$$;
