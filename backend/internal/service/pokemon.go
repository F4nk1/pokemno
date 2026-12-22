package service

import (
	"context"
	"database/sql"

	"github.com/F4nk1/pokemno/backend/internal/gamedata"
	"github.com/F4nk1/pokemno/backend/internal/model"
)

const pokemonSelectCols = `
	id, character_id, species_id, form_id, nickname, level, exp, hp, max_hp,
	iv_hp, iv_atk, iv_def, iv_sp_atk, iv_sp_def, iv_spd,
	ev_hp, ev_atk, ev_def, ev_sp_atk, ev_sp_def, ev_spd,
	ability_id, nature, gender, is_shiny, status, held_item_id,
	location, box_index, slot_index, caught_map_id, met_at, dead_at, updated_at
`

func scanPokemon(scanner interface{ Scan(...any) error }) (model.PokemonInstance, error) {
	var m model.PokemonInstance
	err := scanner.Scan(
		&m.ID, &m.CharacterID, &m.SpeciesID, &m.FormID, &m.Nickname,
		&m.Level, &m.Exp, &m.HP, &m.MaxHP,
		&m.IVHP, &m.IVAtk, &m.IVDef, &m.IVSpAtk, &m.IVSpDef, &m.IVSpd,
		&m.EVHP, &m.EVAtk, &m.EVDef, &m.EVSpAtk, &m.EVSpDef, &m.EVSpd,
		&m.AbilityID, &m.Nature, &m.Gender, &m.IsShiny, &m.Status, &m.HeldItemID,
		&m.Location, &m.BoxIndex, &m.SlotIndex, &m.CaughtMapID,
		&m.MetAt, &m.DeadAt, &m.UpdatedAt,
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
		SELECT pokemon_id, slot, move_id, pp, max_pp
		FROM pokemon_moves
		WHERE pokemon_id = ANY($1)
		ORDER BY pokemon_id, slot ASC
	`, ids)
	if err != nil {
		return classifyError(err, false)
	}
	defer rows.Close()
	for rows.Next() {
		var mv model.PokemonMove
		if err := rows.Scan(&mv.PokemonID, &mv.Slot, &mv.MoveID, &mv.PP, &mv.MaxPP); err != nil {
			return err
		}
		if idx, ok := byID[mv.PokemonID]; ok {
			list[idx].Moves = append(list[idx].Moves, mv)
		}
	}
	return rows.Err()
}

func findFreePartySlot(ctx context.Context, tx *sql.Tx, characterId string) (int, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT slot_index FROM pokemon_instances
		WHERE character_id = $1 AND location = 'party'
		ORDER BY slot_index ASC
		FOR UPDATE
	`, characterId)
	if err != nil {
		return -1, classifyError(err, false)
	}
	defer rows.Close()
	used := make([]bool, 6)
	count := 0
	for rows.Next() {
		var slot int
		if err := rows.Scan(&slot); err != nil {
			return -1, err
		}
		if slot >= 0 && slot < 6 {
			used[slot] = true
		}
		count++
	}
	if err := rows.Err(); err != nil {
		return -1, err
	}
	if count >= 6 {
		return -1, nil
	}
	for i := 0; i < 6; i++ {
		if !used[i] {
			return i, nil
		}
	}
	return -1, nil
}

func findFreePCSlot(ctx context.Context, tx *sql.Tx, characterId string) (int, int, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT box_index, slot_index FROM pokemon_instances
		WHERE character_id = $1 AND location = 'pc'
		ORDER BY box_index ASC, slot_index ASC
		FOR UPDATE
	`, characterId)
	if err != nil {
		return 0, 0, classifyError(err, false)
	}
	defer rows.Close()
	occupied := make(map[[2]int]bool)
	for rows.Next() {
		var b, sl int
		if err := rows.Scan(&b, &sl); err != nil {
			return 0, 0, err
		}
		occupied[[2]int{b, sl}] = true
	}
	if err := rows.Err(); err != nil {
		return 0, 0, err
	}
	for b := 0; b < 64; b++ {
		for sl := 0; sl < 30; sl++ {
			if !occupied[[2]int{b, sl}] {
				return b, sl, nil
			}
		}
	}
	return 0, 0, &BusinessError{Message: "Las cajas del PC están llenas."}
}

func compactPartySlotsTx(ctx context.Context, tx *sql.Tx, characterId string) error {
	rows, err := tx.QueryContext(ctx, `
		SELECT id FROM pokemon_instances
		WHERE character_id = $1 AND location = 'party'
		ORDER BY slot_index ASC
		FOR UPDATE
	`, characterId)
	if err != nil {
		return classifyError(err, false)
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, id := range ids {
		if _, err := tx.ExecContext(ctx, `UPDATE pokemon_instances SET location = 'daycare' WHERE id = $1`, id); err != nil {
			return classifyError(err, false)
		}
	}
	for idx, id := range ids {
		if _, err := tx.ExecContext(ctx, `
			UPDATE pokemon_instances SET location = 'party', box_index = 0, slot_index = $2, updated_at = NOW()
			WHERE id = $1
		`, id, idx); err != nil {
			return classifyError(err, false)
		}
	}
	return nil
}

func (s *service) ListParty(ctx context.Context, characterId string) ([]model.PokemonInstance, error) {
	rows, err := s.conn.Db.QueryContext(ctx, `
		SELECT `+pokemonSelectCols+`
		FROM pokemon_instances
		WHERE character_id = $1 AND location = 'party'
		ORDER BY slot_index ASC
	`, characterId)
	if err != nil {
		return nil, classifyError(err, false)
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
		return nil, classifyError(err, false)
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
	tx, err := s.conn.Db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	location := "party"
	boxIdx := 0
	slotIdx, err := findFreePartySlot(ctx, tx, characterId)
	if err != nil {
		return err
	}
	if slotIdx < 0 {
		location = "pc"
		boxIdx, slotIdx, err = findFreePCSlot(ctx, tx, characterId)
		if err != nil {
			return err
		}
	}
	gender := mon.Gender
	if gender != "male" && gender != "female" && gender != "genderless" {
		gender = "genderless"
	}

	err = tx.QueryRowContext(ctx, `
		INSERT INTO pokemon_instances (
			character_id, species_id, nickname, level, hp, max_hp,
			iv_hp, iv_atk, iv_def, iv_sp_atk, iv_sp_def, iv_spd,
			ev_hp, ev_atk, ev_def, ev_sp_atk, ev_sp_def, ev_spd,
			ability_id, nature, gender, is_shiny, status,
			location, box_index, slot_index, caught_map_id
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24, $25, $26, $27)
		RETURNING id
	`, characterId, mon.SpeciesID, mon.Nickname, mon.Level, mon.HP, mon.MaxHP,
		mon.IVHP, mon.IVAtk, mon.IVDef, mon.IVSpAtk, mon.IVSpDef, mon.IVSpd,
		mon.EVHP, mon.EVAtk, mon.EVDef, mon.EVSpAtk, mon.EVSpDef, mon.EVSpd,
		mon.AbilityID, mon.Nature, gender, mon.IsShiny, mon.Status, location, boxIdx, slotIdx, mapId,
	).Scan(&mon.ID)
	if err != nil {
		return classifyError(err, false)
	}

	for _, mv := range mon.Moves {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO pokemon_moves (pokemon_id, slot, move_id, pp, max_pp)
			VALUES ($1, $2, $3, $4, $5)
		`, mon.ID, mv.Slot, mv.MoveID, mv.PP, mv.MaxPP); err != nil {
			return classifyError(err, false)
		}
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO character_pokedex (character_id, species_id, seen, caught, shiny_caught)
		VALUES ($1, $2, TRUE, TRUE, $3)
		ON CONFLICT (character_id, species_id)
		DO UPDATE SET seen = TRUE, caught = TRUE, shiny_caught = (character_pokedex.shiny_caught OR EXCLUDED.shiny_caught), updated_at = NOW()
	`, characterId, mon.SpeciesID, mon.IsShiny); err != nil {
		return classifyError(err, false)
	}

	return classifyError(tx.Commit(), false)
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
		return classifyError(err, false)
	}
	for _, mv := range moves {
		if _, err := s.conn.Db.ExecContext(ctx, `
			UPDATE pokemon_moves SET pp = LEAST(max_pp, GREATEST(0, $3))
			WHERE pokemon_id = $1 AND slot = $2
		`, pokemonId, mv.Slot, mv.PP); err != nil {
			return classifyError(err, false)
		}
	}
	return nil
}

func (s *service) SendToGraveyard(ctx context.Context, characterId, pokemonId string) error {
	tx, err := s.conn.Db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `
		UPDATE pokemon_instances
		SET location = 'graveyard', hp = 0, status = 'none', box_index = 0, slot_index = 0, dead_at = NOW(), updated_at = NOW()
		WHERE id = $1 AND character_id = $2 AND location = 'party'
	`, pokemonId, characterId)
	if err != nil {
		return classifyError(err, false)
	}
	if n, _ := res.RowsAffected(); n > 0 {
		if err := compactPartySlotsTx(ctx, tx, characterId); err != nil {
			return err
		}
	}
	return classifyError(tx.Commit(), false)
}

func (s *service) HealParty(ctx context.Context, characterId string) error {
	_, err := s.conn.Db.ExecContext(ctx, `
		UPDATE pokemon_instances SET hp = max_hp, status = 'none', updated_at = NOW()
		WHERE character_id = $1 AND location = 'party' AND dead_at IS NULL
	`, characterId)
	if err != nil {
		return classifyError(err, false)
	}
	_, err = s.conn.Db.ExecContext(ctx, `
		UPDATE pokemon_moves SET pp = max_pp
		WHERE pokemon_id IN (SELECT id FROM pokemon_instances WHERE character_id = $1 AND location = 'party' AND dead_at IS NULL)
	`, characterId)
	return classifyError(err, false)
}

func (s *service) SavePokemonExpAndLevel(ctx context.Context, pokemonId string, exp, level, maxHP, hp int) error {
	_, err := s.conn.Db.ExecContext(ctx, `
		UPDATE pokemon_instances
		SET exp = $2, level = $3, max_hp = $4, hp = LEAST($4, GREATEST(0, $5)), updated_at = NOW()
		WHERE id = $1
	`, pokemonId, exp, level, maxHP, hp)
	return classifyError(err, false)
}

func (s *service) SavePokemonExpLevelAndEVs(ctx context.Context, pokemonId string, exp, level, maxHP, hp int, evs gamedata.BaseStats) error {
	_, err := s.conn.Db.ExecContext(ctx, `
		UPDATE pokemon_instances
		SET exp = $2, level = $3, max_hp = $4, hp = LEAST($4, GREATEST(0, $5)),
		    ev_hp = $6, ev_atk = $7, ev_def = $8, ev_sp_atk = $9, ev_sp_def = $10, ev_spd = $11,
		    updated_at = NOW()
		WHERE id = $1
	`, pokemonId, exp, level, maxHP, hp, evs.HP, evs.Atk, evs.Def, evs.SpAtk, evs.SpDef, evs.Spd)
	return classifyError(err, false)
}
