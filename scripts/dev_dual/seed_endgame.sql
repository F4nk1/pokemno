-- ==============================================================================
-- Dev Dual-Screen Endgame Seed (IDEMPOTENT, TEST ACCOUNTS ONLY)
-- Applied by scripts/dev_dual/launch_dual_test.sh via psql variables:
--   room_id, p1_user, p2_user, spawn_map, spawn_x1, spawn_y1, spawn_x2, spawn_y2
-- ==============================================================================

\set ON_ERROR_STOP on

BEGIN;

SELECT set_config('pokemno.room_id',   :'room_id',   true);
SELECT set_config('pokemno.p1_user',   :'p1_user',   true);
SELECT set_config('pokemno.p2_user',   :'p2_user',   true);
SELECT set_config('pokemno.spawn_map', :'spawn_map', true);
SELECT set_config('pokemno.spawn_x1',  :'spawn_x1',  true);
SELECT set_config('pokemno.spawn_y1',  :'spawn_y1',  true);
SELECT set_config('pokemno.spawn_x2',  :'spawn_x2',  true);
SELECT set_config('pokemno.spawn_y2',  :'spawn_y2',  true);

DO $$
DECLARE
    v_room_id   UUID     := current_setting('pokemno.room_id')::uuid;
    v_p1_user   TEXT     := current_setting('pokemno.p1_user');
    v_p2_user   TEXT     := current_setting('pokemno.p2_user');
    v_spawn_map TEXT     := current_setting('pokemno.spawn_map');
    v_x1        SMALLINT := current_setting('pokemno.spawn_x1')::smallint;
    v_y1        SMALLINT := current_setting('pokemno.spawn_y1')::smallint;
    v_x2        SMALLINT := current_setting('pokemno.spawn_x2')::smallint;
    v_y2        SMALLINT := current_setting('pokemno.spawn_y2')::smallint;

    v_c1        UUID;
    v_c2        UUID;
    v_cid       UUID;
    v_mon_id    UUID;
BEGIN
    SELECT c.id INTO v_c1
    FROM characters c
    JOIN users u ON u.id = c.user_id
    WHERE c.room_id = v_room_id AND u.username = v_p1_user;

    SELECT c.id INTO v_c2
    FROM characters c
    JOIN users u ON u.id = c.user_id
    WHERE c.room_id = v_room_id AND u.username = v_p2_user;

    IF v_c1 IS NULL OR v_c2 IS NULL THEN
        RAISE EXCEPTION 'Dev characters not found in room % (p1=%, p2=%)', v_room_id, v_p1_user, v_p2_user;
    END IF;

    -- 1. Place both characters side-by-side with endgame progress & distinct avatars.
    UPDATE characters
    SET has_starter        = TRUE,
        money              = 999999,
        play_time_seconds  = 36000,
        map_id             = v_spawn_map,
        x                  = v_x1,
        y                  = v_y1,
        facing             = 'right',
        surfing            = FALSE,
        biking             = FALSE,
        registered_item_id = 'ITEM_MACH_BIKE',
        respawn_map_id     = v_spawn_map,
        respawn_x          = v_x1,
        respawn_y          = v_y1,
        avatar_style       = '{"base":"brendan","skin":0,"hair":1,"outfit":2,"accent":3,"pants":1}'::jsonb,
        updated_at         = NOW()
    WHERE id = v_c1;

    UPDATE characters
    SET has_starter        = TRUE,
        money              = 999999,
        play_time_seconds  = 36000,
        map_id             = v_spawn_map,
        x                  = v_x2,
        y                  = v_y2,
        facing             = 'left',
        surfing            = FALSE,
        biking             = FALSE,
        registered_item_id = 'ITEM_ACRO_BIKE',
        respawn_map_id     = v_spawn_map,
        respawn_x          = v_x2,
        respawn_y          = v_y2,
        avatar_style       = '{"base":"may","skin":0,"hair":4,"outfit":5,"accent":1,"pants":2}'::jsonb,
        updated_at         = NOW()
    WHERE id = v_c2;

    -- 2. Reset previous dev state for ONLY these two characters (idempotent re-runs).
    DELETE FROM trades WHERE initiator_char_id IN (v_c1, v_c2) OR partner_char_id IN (v_c1, v_c2);
    DELETE FROM pokemon_instances WHERE character_id IN (v_c1, v_c2);
    DELETE FROM character_items WHERE character_id IN (v_c1, v_c2);
    DELETE FROM character_badges WHERE character_id IN (v_c1, v_c2);
    DELETE FROM character_flags WHERE character_id IN (v_c1, v_c2);
    DELETE FROM character_route_encounters WHERE character_id IN (v_c1, v_c2);

    -- 3. Grant all 8 Hoenn badges, all 16 Fly cities, and full endgame bag to both characters.
    FOREACH v_cid IN ARRAY ARRAY[v_c1, v_c2] LOOP
        INSERT INTO character_badges (character_id, badge_id)
        SELECT v_cid, b
        FROM unnest(ARRAY[
            'BADGE_STONE', 'BADGE_KNUCKLE', 'BADGE_DYNAMO', 'BADGE_HEAT',
            'BADGE_BALANCE', 'BADGE_FEATHER', 'BADGE_MIND', 'BADGE_RAIN'
        ]) AS b
        ON CONFLICT DO NOTHING;

        INSERT INTO character_flags (character_id, flag_key, value)
        SELECT v_cid, 'visited:' || m, 1
        FROM unnest(ARRAY[
            'MAP_DEWFORD_TOWN', 'MAP_EVER_GRANDE_CITY', 'MAP_FALLARBOR_TOWN', 'MAP_FORTREE_CITY',
            'MAP_LAVARIDGE_TOWN', 'MAP_LILYCOVE_CITY', 'MAP_LITTLEROOT_TOWN', 'MAP_MAUVILLE_CITY',
            'MAP_MOSSDEEP_CITY', 'MAP_OLDALE_TOWN', 'MAP_PACIFIDLOG_TOWN', 'MAP_PETALBURG_CITY',
            'MAP_RUSTBORO_CITY', 'MAP_SLATEPORT_CITY', 'MAP_SOOTOPOLIS_CITY', 'MAP_VERDANTURF_TOWN'
        ]) AS m
        ON CONFLICT (character_id, flag_key) DO UPDATE SET value = 1;

        INSERT INTO character_items (character_id, item_id, quantity) VALUES
            -- Poké Balls (test 4-check capture, Quick Ball, Timer Ball, Master Ball)
            (v_cid, 'ITEM_POKE_BALL', 99),
            (v_cid, 'ITEM_GREAT_BALL', 99),
            (v_cid, 'ITEM_ULTRA_BALL', 99),
            (v_cid, 'ITEM_MASTER_BALL', 99),
            (v_cid, 'ITEM_QUICK_BALL', 99),
            (v_cid, 'ITEM_TIMER_BALL', 99),
            (v_cid, 'ITEM_NET_BALL', 99),
            (v_cid, 'ITEM_NEST_BALL', 99),
            -- Medicine & Rare Candies
            (v_cid, 'ITEM_POTION', 99),
            (v_cid, 'ITEM_SUPER_POTION', 99),
            (v_cid, 'ITEM_HYPER_POTION', 99),
            (v_cid, 'ITEM_MAX_POTION', 99),
            (v_cid, 'ITEM_FULL_RESTORE', 99),
            (v_cid, 'ITEM_REVIVE', 99),
            (v_cid, 'ITEM_MAX_REVIVE', 99),
            (v_cid, 'ITEM_FULL_HEAL', 99),
            (v_cid, 'ITEM_RARE_CANDY', 99),
            -- Field items & HMs (Bike, Rods, Surf, Fly, Cut, Strength, Rock Smash, Dive, Waterfall)
            (v_cid, 'ITEM_MACH_BIKE', 1),
            (v_cid, 'ITEM_ACRO_BIKE', 1),
            (v_cid, 'ITEM_OLD_ROD', 1),
            (v_cid, 'ITEM_GOOD_ROD', 1),
            (v_cid, 'ITEM_SUPER_ROD', 1),
            (v_cid, 'ITEM_HM_CUT', 1),
            (v_cid, 'ITEM_HM_FLY', 1),
            (v_cid, 'ITEM_HM_SURF', 1),
            (v_cid, 'ITEM_HM_STRENGTH', 1),
            (v_cid, 'ITEM_HM_FLASH', 1),
            (v_cid, 'ITEM_HM_ROCK_SMASH', 1),
            (v_cid, 'ITEM_HM_WATERFALL', 1),
            (v_cid, 'ITEM_HM_DIVE', 1),
            -- Competitive held items & berries (Choice, Eviolite, White Herb, Assault Vest, Berries)
            (v_cid, 'ITEM_CHOICE_BAND', 10),
            (v_cid, 'ITEM_CHOICE_SPECS', 10),
            (v_cid, 'ITEM_CHOICE_SCARF', 10),
            (v_cid, 'ITEM_EVIOLITE', 10),
            (v_cid, 'ITEM_WHITE_HERB', 10),
            (v_cid, 'ITEM_ASSAULT_VEST', 10),
            (v_cid, 'ITEM_LEFTOVERS', 10),
            (v_cid, 'ITEM_LIFE_ORB', 10),
            (v_cid, 'ITEM_FOCUS_SASH', 10),
            (v_cid, 'ITEM_ROCKY_HELMET', 10),
            (v_cid, 'ITEM_HEAVY_DUTY_BOOTS', 10),
            (v_cid, 'ITEM_SMOKE_BALL', 10),
            (v_cid, 'ITEM_SITRUS_BERRY', 20),
            (v_cid, 'ITEM_LUM_BERRY', 20),
            (v_cid, 'ITEM_ORAN_BERRY', 20),
            (v_cid, 'ITEM_CHERI_BERRY', 20),
            -- Mega Stones & Evolution Stones
            (v_cid, 'ITEM_CHARIZARDITE_X', 2),
            (v_cid, 'ITEM_SWAMPERTITE', 2),
            (v_cid, 'ITEM_BLAZIKENITE', 2),
            (v_cid, 'ITEM_GARDEVOIRITE', 2),
            (v_cid, 'ITEM_FIRE_STONE', 10),
            (v_cid, 'ITEM_WATER_STONE', 10),
            (v_cid, 'ITEM_THUNDER_STONE', 10),
            (v_cid, 'ITEM_LEAF_STONE', 10),
            (v_cid, 'ITEM_MOON_STONE', 10);
    END LOOP;

    -- ==========================================================================
    -- 4. PLAYER 1 (bruno_dev) — 6 Lv.70 Party + 2 PC (incl. Haunter for Trade Evo)
    -- ==========================================================================

    -- Slot 0: Charizard (Mega X, Fly, Will-O-Wisp, Protect)
    INSERT INTO pokemon_instances (
        character_id, species_id, nickname, level, exp, hp, max_hp, friendship,
        iv_hp, iv_atk, iv_def, iv_sp_atk, iv_sp_def, iv_spd,
        ev_sp_atk, ev_spd, ev_hp,
        ability_id, nature, gender, is_shiny, status, held_item_id, ball_item_id,
        ot_character_id, ot_name, met_level, location, box_index, slot_index, caught_map_id
    ) VALUES (
        v_c1, 6, 'Charizard', 70, 343000, 215, 215, 255,
        31, 31, 31, 31, 31, 31, 252, 252, 4,
        'ABILITY_BLAZE', 'Miedosa', 'male', TRUE, 'none', 'ITEM_CHARIZARDITE_X', 'ITEM_ULTRA_BALL',
        v_c1, v_p1_user, 5, 'party', 0, 0, 'MAP_LITTLEROOT_TOWN'
    ) RETURNING id INTO v_mon_id;
    INSERT INTO pokemon_moves (pokemon_id, slot, move_id, pp, max_pp) VALUES
        (v_mon_id, 0, 'MOVE_FLAMETHROWER', 15, 15),
        (v_mon_id, 1, 'MOVE_WILL_O_WISP', 15, 15),
        (v_mon_id, 2, 'MOVE_FLY', 15, 15),
        (v_mon_id, 3, 'MOVE_PROTECT', 10, 10);

    -- Slot 1: Azumarill (Huge Power + Choice Band -> test crits + Choice lock)
    INSERT INTO pokemon_instances (
        character_id, species_id, nickname, level, exp, hp, max_hp, friendship,
        iv_hp, iv_atk, iv_def, iv_sp_atk, iv_sp_def, iv_spd,
        ev_hp, ev_atk, ev_def,
        ability_id, ability_slot, nature, gender, is_shiny, status, held_item_id, ball_item_id,
        ot_character_id, ot_name, met_level, location, box_index, slot_index, caught_map_id
    ) VALUES (
        v_c1, 184, 'Azumarill', 70, 274400, 287, 287, 255,
        31, 31, 31, 31, 31, 31, 252, 252, 4,
        'ABILITY_HUGE_POWER', 1, 'Firme', 'female', FALSE, 'none', 'ITEM_CHOICE_BAND', 'ITEM_NET_BALL',
        v_c1, v_p1_user, 20, 'party', 0, 1, 'MAP_ROUTE117'
    ) RETURNING id INTO v_mon_id;
    INSERT INTO pokemon_moves (pokemon_id, slot, move_id, pp, max_pp) VALUES
        (v_mon_id, 0, 'MOVE_PLAY_ROUGH', 10, 10),
        (v_mon_id, 1, 'MOVE_WATERFALL', 15, 15),
        (v_mon_id, 2, 'MOVE_AQUA_JET', 20, 20),
        (v_mon_id, 3, 'MOVE_SUPERPOWER', 5, 5);

    -- Slot 2: Swampert (Sitrus Berry, Surf, Fissure OHKO, Protect)
    INSERT INTO pokemon_instances (
        character_id, species_id, nickname, level, exp, hp, max_hp, friendship,
        iv_hp, iv_atk, iv_def, iv_sp_atk, iv_sp_def, iv_spd,
        ev_hp, ev_atk, ev_def,
        ability_id, nature, gender, is_shiny, status, held_item_id, ball_item_id,
        ot_character_id, ot_name, met_level, location, box_index, slot_index, caught_map_id
    ) VALUES (
        v_c1, 260, 'Swampert', 70, 343000, 287, 287, 255,
        31, 31, 31, 31, 31, 31, 252, 252, 4,
        'ABILITY_TORRENT', 'Firme', 'male', FALSE, 'none', 'ITEM_SITRUS_BERRY', 'ITEM_POKE_BALL',
        v_c1, v_p1_user, 5, 'party', 0, 2, 'MAP_ROUTE101'
    ) RETURNING id INTO v_mon_id;
    INSERT INTO pokemon_moves (pokemon_id, slot, move_id, pp, max_pp) VALUES
        (v_mon_id, 0, 'MOVE_SURF', 15, 15),
        (v_mon_id, 1, 'MOVE_EARTHQUAKE', 10, 10),
        (v_mon_id, 2, 'MOVE_FISSURE', 5, 5),
        (v_mon_id, 3, 'MOVE_PROTECT', 10, 10);

    -- Slot 3: Gengar (Ghost guaranteed escape + Lum Berry immediate status cure)
    INSERT INTO pokemon_instances (
        character_id, species_id, nickname, level, exp, hp, max_hp, friendship,
        iv_hp, iv_atk, iv_def, iv_sp_atk, iv_sp_def, iv_spd,
        ev_sp_atk, ev_spd, ev_hp,
        ability_id, nature, gender, is_shiny, status, held_item_id, ball_item_id,
        ot_character_id, ot_name, met_level, location, box_index, slot_index, caught_map_id
    ) VALUES (
        v_c1, 94, 'Gengar', 70, 343000, 187, 187, 255,
        31, 31, 31, 31, 31, 31, 252, 252, 4,
        'ABILITY_LEVITATE', 'Miedosa', 'male', FALSE, 'none', 'ITEM_LUM_BERRY', 'ITEM_ULTRA_BALL',
        v_c1, v_p1_user, 30, 'party', 0, 3, 'MAP_MT_PYRE_1F'
    ) RETURNING id INTO v_mon_id;
    INSERT INTO pokemon_moves (pokemon_id, slot, move_id, pp, max_pp) VALUES
        (v_mon_id, 0, 'MOVE_SHADOW_BALL', 15, 15),
        (v_mon_id, 1, 'MOVE_SLUDGE_BOMB', 10, 10),
        (v_mon_id, 2, 'MOVE_THUNDERBOLT', 15, 15),
        (v_mon_id, 3, 'MOVE_HYPNOSIS', 20, 20);

    -- Slot 4: Absol (Knock Off vs Eviolite/White Herb/Mega Stone)
    INSERT INTO pokemon_instances (
        character_id, species_id, nickname, level, exp, hp, max_hp, friendship,
        iv_hp, iv_atk, iv_def, iv_sp_atk, iv_sp_def, iv_spd,
        ev_atk, ev_spd, ev_hp,
        ability_id, nature, gender, is_shiny, status, held_item_id, ball_item_id,
        ot_character_id, ot_name, met_level, location, box_index, slot_index, caught_map_id
    ) VALUES (
        v_c1, 359, 'Absol', 70, 343000, 194, 194, 255,
        31, 31, 31, 31, 31, 31, 252, 252, 4,
        'ABILITY_SUPER_LUCK', 'Alegre', 'female', TRUE, 'none', 'ITEM_LIFE_ORB', 'ITEM_ULTRA_BALL',
        v_c1, v_p1_user, 27, 'party', 0, 4, 'MAP_ROUTE120'
    ) RETURNING id INTO v_mon_id;
    INSERT INTO pokemon_moves (pokemon_id, slot, move_id, pp, max_pp) VALUES
        (v_mon_id, 0, 'MOVE_KNOCK_OFF', 20, 20),
        (v_mon_id, 1, 'MOVE_NIGHT_SLASH', 15, 15),
        (v_mon_id, 2, 'MOVE_SWORDS_DANCE', 20, 20),
        (v_mon_id, 3, 'MOVE_SUCKER_PUNCH', 5, 5);

    -- Slot 5: Jolteon (Volt Absorb + Thunder Wave + Rain Dance EFFECT_WEATHER)
    INSERT INTO pokemon_instances (
        character_id, species_id, nickname, level, exp, hp, max_hp, friendship,
        iv_hp, iv_atk, iv_def, iv_sp_atk, iv_sp_def, iv_spd,
        ev_sp_atk, ev_spd, ev_hp,
        ability_id, nature, gender, is_shiny, status, held_item_id, ball_item_id,
        ot_character_id, ot_name, met_level, location, box_index, slot_index, caught_map_id
    ) VALUES (
        v_c1, 135, 'Jolteon', 70, 343000, 194, 194, 255,
        31, 31, 31, 31, 31, 31, 252, 252, 4,
        'ABILITY_VOLT_ABSORB', 'Miedosa', 'male', FALSE, 'none', 'ITEM_CHOICE_SPECS', 'ITEM_QUICK_BALL',
        v_c1, v_p1_user, 25, 'party', 0, 5, 'MAP_NEW_MAUVILLE_INSIDE'
    ) RETURNING id INTO v_mon_id;
    INSERT INTO pokemon_moves (pokemon_id, slot, move_id, pp, max_pp) VALUES
        (v_mon_id, 0, 'MOVE_THUNDER_WAVE', 20, 20),
        (v_mon_id, 1, 'MOVE_THUNDERBOLT', 15, 15),
        (v_mon_id, 2, 'MOVE_RAIN_DANCE', 5, 5),
        (v_mon_id, 3, 'MOVE_VOLT_SWITCH', 20, 20);

    -- P1 PC Box 0 Slot 0: Haunter (Trade Evolution test!)
    INSERT INTO pokemon_instances (
        character_id, species_id, nickname, level, exp, hp, max_hp, friendship,
        iv_hp, iv_atk, iv_def, iv_sp_atk, iv_sp_def, iv_spd,
        ability_id, nature, gender, is_shiny, status, held_item_id, ball_item_id,
        ot_character_id, ot_name, met_level, location, box_index, slot_index, caught_map_id
    ) VALUES (
        v_c1, 93, 'Haunter', 45, 91125, 110, 110, 120,
        31, 15, 31, 31, 31, 31,
        'ABILITY_LEVITATE', 'Miedosa', 'male', FALSE, 'none', NULL, 'ITEM_ULTRA_BALL',
        v_c1, v_p1_user, 30, 'pc', 0, 0, 'MAP_MT_PYRE_1F'
    ) RETURNING id INTO v_mon_id;
    INSERT INTO pokemon_moves (pokemon_id, slot, move_id, pp, max_pp) VALUES
        (v_mon_id, 0, 'MOVE_SHADOW_BALL', 15, 15),
        (v_mon_id, 1, 'MOVE_SLUDGE_BOMB', 10, 10),
        (v_mon_id, 2, 'MOVE_HYPNOSIS', 20, 20),
        (v_mon_id, 3, 'MOVE_PROTECT', 10, 10);

    -- P1 PC Box 0 Slot 1: Magnemite (Sturdy + Magnet Pull)
    INSERT INTO pokemon_instances (
        character_id, species_id, nickname, level, exp, hp, max_hp, friendship,
        iv_hp, iv_atk, iv_def, iv_sp_atk, iv_sp_def, iv_spd,
        ability_id, ability_slot, nature, gender, is_shiny, status, held_item_id, ball_item_id,
        ot_character_id, ot_name, met_level, location, box_index, slot_index, caught_map_id
    ) VALUES (
        v_c1, 81, 'Magnemite', 50, 125000, 100, 100, 120,
        31, 31, 31, 31, 31, 31,
        'ABILITY_STURDY', 1, 'Modesta', 'genderless', FALSE, 'none', 'ITEM_EVIOLITE', 'ITEM_ULTRA_BALL',
        v_c1, v_p1_user, 22, 'pc', 0, 1, 'MAP_NEW_MAUVILLE_INSIDE'
    ) RETURNING id INTO v_mon_id;
    INSERT INTO pokemon_moves (pokemon_id, slot, move_id, pp, max_pp) VALUES
        (v_mon_id, 0, 'MOVE_THUNDERBOLT', 15, 15),
        (v_mon_id, 1, 'MOVE_FLASH_CANNON', 10, 10),
        (v_mon_id, 2, 'MOVE_THUNDER_WAVE', 20, 20),
        (v_mon_id, 3, 'MOVE_PROTECT', 10, 10);

    -- ==========================================================================
    -- 5. PLAYER 2 (aura_dev) — 6 Lv.70 Party + 2 PC (PvP/Trade/Mechanics mirror)
    -- ==========================================================================

    -- Slot 0: Gardevoir (Mega Gardevoir + Calm Mind + Protect)
    INSERT INTO pokemon_instances (
        character_id, species_id, nickname, level, exp, hp, max_hp, friendship,
        iv_hp, iv_atk, iv_def, iv_sp_atk, iv_sp_def, iv_spd,
        ev_sp_atk, ev_spd, ev_hp,
        ability_id, nature, gender, is_shiny, status, held_item_id, ball_item_id,
        ot_character_id, ot_name, met_level, location, box_index, slot_index, caught_map_id
    ) VALUES (
        v_c2, 282, 'Gardevoir', 70, 428750, 198, 198, 255,
        31, 31, 31, 31, 31, 31, 252, 252, 4,
        'ABILITY_TRACE', 'Miedosa', 'female', TRUE, 'none', 'ITEM_GARDEVOIRITE', 'ITEM_ULTRA_BALL',
        v_c2, v_p2_user, 4, 'party', 0, 0, 'MAP_ROUTE102'
    ) RETURNING id INTO v_mon_id;
    INSERT INTO pokemon_moves (pokemon_id, slot, move_id, pp, max_pp) VALUES
        (v_mon_id, 0, 'MOVE_MOONBLAST', 15, 15),
        (v_mon_id, 1, 'MOVE_PSYCHIC', 10, 10),
        (v_mon_id, 2, 'MOVE_CALM_MIND', 20, 20),
        (v_mon_id, 3, 'MOVE_PROTECT', 10, 10);

    -- Slot 1: Chansey (Eviolite -> test Knock Off & crit preservation)
    INSERT INTO pokemon_instances (
        character_id, species_id, nickname, level, exp, hp, max_hp, friendship,
        iv_hp, iv_atk, iv_def, iv_sp_atk, iv_sp_def, iv_spd,
        ev_hp, ev_def, ev_sp_def,
        ability_id, nature, gender, is_shiny, status, held_item_id, ball_item_id,
        ot_character_id, ot_name, met_level, location, box_index, slot_index, caught_map_id
    ) VALUES (
        v_c2, 113, 'Chansey', 70, 274400, 497, 497, 255,
        31, 31, 31, 31, 31, 31, 252, 252, 4,
        'ABILITY_NATURAL_CURE', 'Osada', 'female', FALSE, 'none', 'ITEM_EVIOLITE', 'ITEM_ULTRA_BALL',
        v_c2, v_p2_user, 30, 'party', 0, 1, 'MAP_SAFARI_ZONE_NORTHWEST'
    ) RETURNING id INTO v_mon_id;
    INSERT INTO pokemon_moves (pokemon_id, slot, move_id, pp, max_pp) VALUES
        (v_mon_id, 0, 'MOVE_SEISMIC_TOSS', 20, 20),
        (v_mon_id, 1, 'MOVE_SOFT_BOILED', 5, 5),
        (v_mon_id, 2, 'MOVE_TOXIC', 10, 10),
        (v_mon_id, 3, 'MOVE_PROTECT', 10, 10);

    -- Slot 2: Snorlax (Thick Fat + Assault Vest / White Herb)
    INSERT INTO pokemon_instances (
        character_id, species_id, nickname, level, exp, hp, max_hp, friendship,
        iv_hp, iv_atk, iv_def, iv_sp_atk, iv_sp_def, iv_spd,
        ev_hp, ev_atk, ev_sp_def,
        ability_id, ability_slot, nature, gender, is_shiny, status, held_item_id, ball_item_id,
        ot_character_id, ot_name, met_level, location, box_index, slot_index, caught_map_id
    ) VALUES (
        v_c2, 143, 'Snorlax', 70, 428750, 371, 371, 255,
        31, 31, 31, 31, 31, 31, 252, 252, 4,
        'ABILITY_THICK_FAT', 1, 'Firme', 'male', FALSE, 'none', 'ITEM_ASSAULT_VEST', 'ITEM_ULTRA_BALL',
        v_c2, v_p2_user, 30, 'party', 0, 2, 'MAP_ROUTE119'
    ) RETURNING id INTO v_mon_id;
    INSERT INTO pokemon_moves (pokemon_id, slot, move_id, pp, max_pp) VALUES
        (v_mon_id, 0, 'MOVE_BODY_SLAM', 15, 15),
        (v_mon_id, 1, 'MOVE_EARTHQUAKE', 10, 10),
        (v_mon_id, 2, 'MOVE_CRUNCH', 15, 15),
        (v_mon_id, 3, 'MOVE_SURF', 15, 15);

    -- Slot 3: Manectric (Lightning Rod -> test Thunder Wave immunity + SpAtk boost)
    INSERT INTO pokemon_instances (
        character_id, species_id, nickname, level, exp, hp, max_hp, friendship,
        iv_hp, iv_atk, iv_def, iv_sp_atk, iv_sp_def, iv_spd,
        ev_sp_atk, ev_spd, ev_hp,
        ability_id, ability_slot, nature, gender, is_shiny, status, held_item_id, ball_item_id,
        ot_character_id, ot_name, met_level, location, box_index, slot_index, caught_map_id
    ) VALUES (
        v_c2, 310, 'Manectric', 70, 428750, 201, 201, 255,
        31, 31, 31, 31, 31, 31, 252, 252, 4,
        'ABILITY_LIGHTNING_ROD', 1, 'Miedosa', 'male', FALSE, 'none', 'ITEM_WHITE_HERB', 'ITEM_QUICK_BALL',
        v_c2, v_p2_user, 13, 'party', 0, 3, 'MAP_ROUTE110'
    ) RETURNING id INTO v_mon_id;
    INSERT INTO pokemon_moves (pokemon_id, slot, move_id, pp, max_pp) VALUES
        (v_mon_id, 0, 'MOVE_THUNDERBOLT', 15, 15),
        (v_mon_id, 1, 'MOVE_FLAMETHROWER', 15, 15),
        (v_mon_id, 2, 'MOVE_THUNDER_WAVE', 20, 20),
        (v_mon_id, 3, 'MOVE_VOLT_SWITCH', 20, 20);

    -- Slot 4: Arcanine (Flash Fire -> test Will-O-Wisp immunity + Sitrus Berry)
    INSERT INTO pokemon_instances (
        character_id, species_id, nickname, level, exp, hp, max_hp, friendship,
        iv_hp, iv_atk, iv_def, iv_sp_atk, iv_sp_def, iv_spd,
        ev_atk, ev_spd, ev_hp,
        ability_id, ability_slot, nature, gender, is_shiny, status, held_item_id, ball_item_id,
        ot_character_id, ot_name, met_level, location, box_index, slot_index, caught_map_id
    ) VALUES (
        v_c2, 59, 'Arcanine', 70, 428750, 229, 229, 255,
        31, 31, 31, 31, 31, 31, 252, 252, 4,
        'ABILITY_FLASH_FIRE', 1, 'Alegre', 'male', FALSE, 'none', 'ITEM_SITRUS_BERRY', 'ITEM_ULTRA_BALL',
        v_c2, v_p2_user, 25, 'party', 0, 4, 'MAP_JAGGED_PASS'
    ) RETURNING id INTO v_mon_id;
    INSERT INTO pokemon_moves (pokemon_id, slot, move_id, pp, max_pp) VALUES
        (v_mon_id, 0, 'MOVE_FLARE_BLITZ', 15, 15),
        (v_mon_id, 1, 'MOVE_EXTREME_SPEED', 5, 5),
        (v_mon_id, 2, 'MOVE_WILL_O_WISP', 15, 15),
        (v_mon_id, 3, 'MOVE_PROTECT', 10, 10);

    -- Slot 5: Walrein (Ice type + Sheer Cold OHKO + Surf + Leftovers)
    INSERT INTO pokemon_instances (
        character_id, species_id, nickname, level, exp, hp, max_hp, friendship,
        iv_hp, iv_atk, iv_def, iv_sp_atk, iv_sp_def, iv_spd,
        ev_hp, ev_def, ev_sp_def,
        ability_id, nature, gender, is_shiny, status, held_item_id, ball_item_id,
        ot_character_id, ot_name, met_level, location, box_index, slot_index, caught_map_id
    ) VALUES (
        v_c2, 365, 'Walrein', 70, 343000, 301, 301, 255,
        31, 31, 31, 31, 31, 31, 252, 128, 128,
        'ABILITY_THICK_FAT', 'Osada', 'female', FALSE, 'none', 'ITEM_LEFTOVERS', 'ITEM_NET_BALL',
        v_c2, v_p2_user, 32, 'party', 0, 5, 'MAP_SHOAL_CAVE_LOW_TIDE_ICE_ROOM'
    ) RETURNING id INTO v_mon_id;
    INSERT INTO pokemon_moves (pokemon_id, slot, move_id, pp, max_pp) VALUES
        (v_mon_id, 0, 'MOVE_SHEER_COLD', 5, 5),
        (v_mon_id, 1, 'MOVE_SURF', 15, 15),
        (v_mon_id, 2, 'MOVE_ICE_BEAM', 10, 10),
        (v_mon_id, 3, 'MOVE_FLY', 15, 15);

    -- P2 PC Box 0 Slot 0: Kadabra (Trade Evolution test!)
    INSERT INTO pokemon_instances (
        character_id, species_id, nickname, level, exp, hp, max_hp, friendship,
        iv_hp, iv_atk, iv_def, iv_sp_atk, iv_sp_def, iv_spd,
        ability_id, nature, gender, is_shiny, status, held_item_id, ball_item_id,
        ot_character_id, ot_name, met_level, location, box_index, slot_index, caught_map_id
    ) VALUES (
        v_c2, 64, 'Kadabra', 45, 91125, 106, 106, 120,
        31, 15, 31, 31, 31, 31,
        'ABILITY_SYNCHRONIZE', 'Miedosa', 'female', FALSE, 'none', NULL, 'ITEM_ULTRA_BALL',
        v_c2, v_p2_user, 12, 'pc', 0, 0, 'MAP_GRANITE_CAVE_1F'
    ) RETURNING id INTO v_mon_id;
    INSERT INTO pokemon_moves (pokemon_id, slot, move_id, pp, max_pp) VALUES
        (v_mon_id, 0, 'MOVE_PSYCHIC', 10, 10),
        (v_mon_id, 1, 'MOVE_CALM_MIND', 20, 20),
        (v_mon_id, 2, 'MOVE_SHADOW_BALL', 15, 15),
        (v_mon_id, 3, 'MOVE_PROTECT', 10, 10);

    -- P2 PC Box 0 Slot 1: Wobbuffet (Shadow Tag)
    INSERT INTO pokemon_instances (
        character_id, species_id, nickname, level, exp, hp, max_hp, friendship,
        iv_hp, iv_atk, iv_def, iv_sp_atk, iv_sp_def, iv_spd,
        ability_id, nature, gender, is_shiny, status, held_item_id, ball_item_id,
        ot_character_id, ot_name, met_level, location, box_index, slot_index, caught_map_id
    ) VALUES (
        v_c2, 202, 'Wobbuffet', 60, 216000, 320, 320, 180,
        31, 31, 31, 31, 31, 31,
        'ABILITY_SHADOW_TAG', 'Osada', 'male', FALSE, 'none', 'ITEM_LEFTOVERS', 'ITEM_ULTRA_BALL',
        v_c2, v_p2_user, 30, 'pc', 0, 1, 'MAP_SAFARI_ZONE_NORTHWEST'
    ) RETURNING id INTO v_mon_id;
    INSERT INTO pokemon_moves (pokemon_id, slot, move_id, pp, max_pp) VALUES
        (v_mon_id, 0, 'MOVE_PROTECT', 10, 10),
        (v_mon_id, 1, 'MOVE_SURF', 15, 15),
        (v_mon_id, 2, 'MOVE_CUT', 30, 30),
        (v_mon_id, 3, 'MOVE_STRENGTH', 15, 15);

    -- 6. Populate Pokedex entries & Hall of Fame induction for both characters.
    INSERT INTO character_pokedex (character_id, species_id, seen, caught, shiny_caught)
    SELECT p.character_id, p.species_id, TRUE, TRUE, bool_or(p.is_shiny)
    FROM pokemon_instances p
    WHERE p.character_id IN (v_c1, v_c2)
    GROUP BY p.character_id, p.species_id
    ON CONFLICT (character_id, species_id) DO UPDATE
        SET seen = TRUE,
            caught = TRUE,
            shiny_caught = character_pokedex.shiny_caught OR EXCLUDED.shiny_caught,
            updated_at = NOW();

    IF NOT EXISTS (SELECT 1 FROM hall_of_fame WHERE character_id = v_c1) THEN
        INSERT INTO hall_of_fame (room_id, character_id, party_snapshot, play_time_seconds, total_deaths)
        VALUES (
            v_room_id, v_c1,
            '[{"speciesId":6,"name":"Charizard","level":70},{"speciesId":184,"name":"Azumarill","level":70},{"speciesId":260,"name":"Swampert","level":70},{"speciesId":94,"name":"Gengar","level":70},{"speciesId":359,"name":"Absol","level":70},{"speciesId":135,"name":"Jolteon","level":70}]'::jsonb,
            36000, 0
        );
    END IF;

    IF NOT EXISTS (SELECT 1 FROM hall_of_fame WHERE character_id = v_c2) THEN
        INSERT INTO hall_of_fame (room_id, character_id, party_snapshot, play_time_seconds, total_deaths)
        VALUES (
            v_room_id, v_c2,
            '[{"speciesId":282,"name":"Gardevoir","level":70},{"speciesId":113,"name":"Chansey","level":70},{"speciesId":143,"name":"Snorlax","level":70},{"speciesId":310,"name":"Manectric","level":70},{"speciesId":59,"name":"Arcanine","level":70},{"speciesId":365,"name":"Walrein","level":70}]'::jsonb,
            36000, 0
        );
    END IF;
END $$;

COMMIT;
