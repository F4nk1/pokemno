package service

import (
	"context"
	"encoding/json"

	"github.com/F4nk1/pokemno/backend/internal/gamedata"
	"github.com/F4nk1/pokemno/backend/internal/model"
)

const pokemonSelectCols = `
	id, character_id, species_id, form_id, nickname, level, exp, hp, max_hp, friendship,
	iv_hp, iv_atk, iv_def, iv_sp_atk, iv_sp_def, iv_spd,
	ev_hp, ev_atk, ev_def, ev_sp_atk, ev_sp_def, ev_spd,
	ability_id, ability_slot, nature, gender, is_shiny, status, held_item_id,
	ball_item_id, ot_character_id, ot_name, met_level,
	location, box_index, slot_index, caught_map_id, met_at, dead_at, death_map_id, death_cause, updated_at
`

func scanPokemon(scanner interface{ Scan(...any) error }) (model.PokemonInstance, error) {
	var m model.PokemonInstance
	err := scanner.Scan(
		&m.ID, &m.CharacterID, &m.SpeciesID, &m.FormID, &m.Nickname,
		&m.Level, &m.Exp, &m.HP, &m.MaxHP, &m.Friendship,
		&m.IVHP, &m.IVAtk, &m.IVDef, &m.IVSpAtk, &m.IVSpDef, &m.IVSpd,
		&m.EVHP, &m.EVAtk, &m.EVDef, &m.EVSpAtk, &m.EVSpDef, &m.EVSpd,
		&m.AbilityID, &m.AbilitySlot, &m.Nature, &m.Gender, &m.IsShiny, &m.Status, &m.HeldItemID,
		&m.BallItemID, &m.OTCharacterID, &m.OTName, &m.MetLevel,
		&m.Location, &m.BoxIndex, &m.SlotIndex, &m.CaughtMapID,
		&m.MetAt, &m.DeadAt, &m.DeathMapID, &m.DeathCause, &m.UpdatedAt,
	)
	return m, err
}

func (s *service) attachMovesBatch(ctx context.Context, list []model.PokemonInstance) error {
	if len(list) == 0 {
		return nil
	}
	ids := make([]string, len(list))
	byID := make(map[string]int, len(list))
	for i := range list {
		ids[i] = list[i].ID
		byID[list[i].ID] = i
	}
	rows, err := s.conn.Db.QueryContext(ctx, `
		SELECT pokemon_id, slot, move_id, pp, max_pp, pp_ups
		FROM pokemon_moves
		WHERE pokemon_id = ANY($1)
		ORDER BY pokemon_id, slot ASC
	`, ids)
	if err != nil {
		return classifyDBError(err)
	}
	defer rows.Close()
	for rows.Next() {
		var mv model.PokemonMove
		if err := rows.Scan(&mv.PokemonID, &mv.Slot, &mv.MoveID, &mv.PP, &mv.MaxPP, &mv.PPUps); err != nil {
			return err
		}
		if idx, ok := byID[mv.PokemonID]; ok {
			list[idx].Moves = append(list[idx].Moves, mv)
		}
	}
	return rows.Err()
}

func (s *service) ListParty(ctx context.Context, characterId string) ([]model.PokemonInstance, error) {
	rows, err := s.conn.Db.QueryContext(ctx, `
		SELECT `+pokemonSelectCols+`
		FROM pokemon_instances
		WHERE character_id = $1 AND location = 'party'
		ORDER BY slot_index ASC
	`, characterId)
	if err != nil {
		return nil, classifyDBError(err)
	}
	defer rows.Close()

	party := make([]model.PokemonInstance, 0, 6)
	for rows.Next() {
		m, err := scanPokemon(rows)
		if err != nil {
			return nil, err
		}
		party = append(party, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := s.attachMovesBatch(ctx, party); err != nil {
		return nil, err
	}
	return party, nil
}

func (s *service) ListOwnedFamilyRoots(ctx context.Context, characterId string) (map[int]bool, error) {
	rows, err := s.conn.Db.QueryContext(ctx, `
		SELECT DISTINCT species_id FROM pokemon_instances WHERE character_id = $1
	`, characterId)
	if err != nil {
		return nil, classifyDBError(err)
	}
	defer rows.Close()

	roots := make(map[int]bool)
	for rows.Next() {
		var spID int
		if err := rows.Scan(&spID); err != nil {
			return nil, err
		}
		if sp := s.cat.SpeciesByID[spID]; sp != nil {
			roots[sp.FamilyRootID] = true
		} else {
			roots[spID] = true
		}
	}
	return roots, rows.Err()
}

func (s *service) SaveCaughtPokemon(ctx context.Context, characterId, mapId string, mon *model.PokemonInstance) error {
	movesJSON, err := json.Marshal(mon.Moves)
	if err != nil {
		return err
	}
	ballID := mon.BallItemID
	if ballID == "" {
		ballID = "ITEM_POKE_BALL"
	}
	err = s.conn.Db.QueryRowContext(ctx, `
		SELECT fn_pokemon_capturar(
			$1, $2, $3, $4::smallint, $5::smallint, $6::smallint,
			ARRAY[$7::smallint,$8::smallint,$9::smallint,$10::smallint,$11::smallint,$12::smallint],
			ARRAY[$13::smallint,$14::smallint,$15::smallint,$16::smallint,$17::smallint,$18::smallint],
			$19, $20::smallint, $21, $22, $23, $24, $25, $26, $27::jsonb
		)
	`, characterId, mon.SpeciesID, mon.Nickname, mon.Level, mon.HP, mon.MaxHP,
		mon.IVHP, mon.IVAtk, mon.IVDef, mon.IVSpAtk, mon.IVSpDef, mon.IVSpd,
		mon.EVHP, mon.EVAtk, mon.EVDef, mon.EVSpAtk, mon.EVSpDef, mon.EVSpd,
		mon.AbilityID, mon.AbilitySlot, mon.Nature, mon.Gender, mon.IsShiny, mon.Status,
		ballID, mapId, string(movesJSON),
	).Scan(&mon.ID)
	return classifyDBError(err)
}

func (s *service) SavePokemonBattleState(ctx context.Context, pokemonId string, hp int, status string, moves []model.PokemonMove) error {
	if hp < 0 {
		hp = 0
	}
	if status == "" {
		status = "none"
	}
	_, err := s.conn.Db.ExecContext(ctx, `
		UPDATE pokemon_instances
		SET hp = LEAST(max_hp, $2), status = $3, updated_at = NOW()
		WHERE id = $1
	`, pokemonId, hp, status)
	if err != nil {
		return classifyDBError(err)
	}
	for _, mv := range moves {
		if _, err := s.conn.Db.ExecContext(ctx, `
			UPDATE pokemon_moves SET pp = LEAST(max_pp, GREATEST(0, $3))
			WHERE pokemon_id = $1 AND slot = $2
		`, pokemonId, mv.Slot, mv.PP); err != nil {
			return classifyDBError(err)
		}
	}
	return nil
}

func (s *service) SendToGraveyard(ctx context.Context, characterId, pokemonId string) error {
	_, err := s.conn.Db.ExecContext(ctx, `SELECT fn_pokemon_enviar_cementerio($1, $2, NULL, NULL)`, characterId, pokemonId)
	return classifyDBError(err)
}

func (s *service) HealParty(ctx context.Context, characterId string) error {
	_, err := s.conn.Db.ExecContext(ctx, `
		UPDATE pokemon_instances SET hp = max_hp, status = 'none', updated_at = NOW()
		WHERE character_id = $1 AND location = 'party' AND dead_at IS NULL
	`, characterId)
	if err != nil {
		return classifyDBError(err)
	}
	_, err = s.conn.Db.ExecContext(ctx, `
		UPDATE pokemon_moves SET pp = max_pp
		WHERE pokemon_id IN (SELECT id FROM pokemon_instances WHERE character_id = $1 AND location = 'party' AND dead_at IS NULL)
	`, characterId)
	return classifyDBError(err)
}

func (s *service) SavePokemonExpAndLevel(ctx context.Context, pokemonId string, exp, level, maxHP, hp int) error {
	_, err := s.conn.Db.ExecContext(ctx, `
		UPDATE pokemon_instances
		SET exp = $2, level = $3, max_hp = $4, hp = LEAST($4, GREATEST(0, $5)), updated_at = NOW()
		WHERE id = $1
	`, pokemonId, exp, level, maxHP, hp)
	return classifyDBError(err)
}

func (s *service) SavePokemonExpLevelAndEVs(ctx context.Context, pokemonId string, exp, level, maxHP, hp int, evs gamedata.BaseStats) error {
	_, err := s.conn.Db.ExecContext(ctx, `
		UPDATE pokemon_instances
		SET exp = $2, level = $3, max_hp = $4, hp = LEAST($4, GREATEST(0, $5)),
		    ev_hp = $6, ev_atk = $7, ev_def = $8, ev_sp_atk = $9, ev_sp_def = $10, ev_spd = $11,
		    updated_at = NOW()
		WHERE id = $1
	`, pokemonId, exp, level, maxHP, hp, evs.HP, evs.Atk, evs.Def, evs.SpAtk, evs.SpDef, evs.Spd)
	return classifyDBError(err)
}

func (s *service) UpdatePokemonFriendship(ctx context.Context, pokemonId string, friendship int) error {
	if friendship < 0 {
		friendship = 0
	} else if friendship > 255 {
		friendship = 255
	}
	_, err := s.conn.Db.ExecContext(ctx, `
		SELECT fn_pokemon_actualizar_amistad($1, $2::smallint)
	`, pokemonId, friendship)
	return classifyDBError(err)
}
