package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math/rand"
	"time"

	"github.com/F4nk1/pokemno/backend/source/battle"
	"github.com/F4nk1/pokemno/backend/source/gamedata"
	"github.com/F4nk1/pokemno/backend/source/model"
	"github.com/F4nk1/pokemno/backend/source/randomizer"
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

// findFreePartySlot locks existing party rows and returns the lowest free slot_index in [0..5].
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

// findFreePCSlot locks PC rows and returns the first free (box_index, slot_index) with slot in 0..29.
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

// compactPartySlotsTx re-indexes remaining party members to contiguous 0..N-1 without violating uq_pokemon_party_slot.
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
	// Park in 'daycare' momentarily inside the transaction to avoid chk_pokemon_party_slot (0..5) & unique slot collisions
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

// consumeItemTx atomically decrements or deletes a character_items row without violating CHECK (quantity > 0).
func consumeItemTx(ctx context.Context, tx *sql.Tx, characterId, itemId string, qty int) (bool, error) {
	if qty <= 0 {
		return false, ErrInvalidInput
	}
	var current int
	err := tx.QueryRowContext(ctx, `
		SELECT quantity FROM character_items
		WHERE character_id = $1 AND item_id = $2
		FOR UPDATE
	`, characterId, itemId).Scan(&current)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, classifyError(err, false)
	}
	if current < qty {
		return false, nil
	}
	if current == qty {
		if _, err := tx.ExecContext(ctx, `
			DELETE FROM character_items WHERE character_id = $1 AND item_id = $2
		`, characterId, itemId); err != nil {
			return false, classifyError(err, false)
		}
	} else {
		if _, err := tx.ExecContext(ctx, `
			UPDATE character_items SET quantity = quantity - $3
			WHERE character_id = $1 AND item_id = $2
		`, characterId, itemId, qty); err != nil {
			return false, classifyError(err, false)
		}
	}
	return true, nil
}

func (s *service) GetOrCreateStarters(ctx context.Context, room *model.Room, characterId string) ([]randomizer.StarterOption, error) {
	rows, err := s.conn.Db.QueryContext(ctx, `
		SELECT slot, species_id, level
		FROM character_starters
		WHERE character_id = $1
		ORDER BY slot ASC
	`, characterId)
	if err != nil {
		return nil, classifyError(err, false)
	}
	defer rows.Close()

	var existing []randomizer.StarterOption
	for rows.Next() {
		var opt randomizer.StarterOption
		if err := rows.Scan(&opt.Slot, &opt.SpeciesID, &opt.Level); err != nil {
			return nil, err
		}
		existing = append(existing, opt)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(existing) == 3 {
		return existing, nil
	}

	generated := randomizer.GeneratePlayerStarters(s.cat, room.Seed, characterId, room.Rules)
	if len(generated) != 3 {
		return nil, &BusinessError{Message: "No hay suficientes iniciales disponibles para las reglas de esta sala"}
	}

	tx, err := s.conn.Db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	for _, opt := range generated {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO character_starters (character_id, slot, species_id, level, chosen)
			VALUES ($1, $2, $3, $4, FALSE)
			ON CONFLICT (character_id, slot) DO NOTHING
		`, characterId, opt.Slot, opt.SpeciesID, opt.Level); err != nil {
			return nil, classifyError(err, false)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, classifyError(err, false)
	}
	return generated, nil
}

func (s *service) ChooseStarter(ctx context.Context, room *model.Room, ch *model.Character, slot int) (*model.PokemonInstance, error) {
	if ch.HasStarter {
		return nil, &BusinessError{Message: "Ya elegiste tu Pokémon inicial"}
	}
	if slot < 0 || slot > 2 {
		return nil, ErrInvalidInput
	}
	options, err := s.GetOrCreateStarters(ctx, room, ch.ID)
	if err != nil {
		return nil, err
	}
	opt := options[slot]
	sp := s.cat.SpeciesByID[opt.SpeciesID]
	if sp == nil {
		return nil, ErrNotFound
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	ivs := battle.RollIVs(rng)
	natureName := battle.RollNature(s.cat, rng)
	gender := battle.RollGender(sp.GenderRatio, rng)
	nat := s.cat.NatureByName[natureName]
	stats := battle.ComputeStatsFull(sp.SpeciesID, sp.BaseStats, ivs, gamedata.BaseStats{}, nat, opt.Level)
	moves := battle.BuildStartingMoves(s.cat, sp, opt.Level)
	ability := "ABILITY_NONE"
	if len(sp.Abilities) > 0 {
		ability = sp.Abilities[0]
	}

	tx, err := s.conn.Db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	row := tx.QueryRowContext(ctx, `
		INSERT INTO pokemon_instances (
			character_id, species_id, nickname, level, hp, max_hp,
			iv_hp, iv_atk, iv_def, iv_sp_atk, iv_sp_def, iv_spd,
			ability_id, nature, gender, is_shiny, status,
			location, box_index, slot_index, caught_map_id
		) VALUES ($1, $2, $3, $4, $5, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, FALSE, 'none', 'party', 0, 0, $15)
		RETURNING `+pokemonSelectCols,
		ch.ID, sp.SpeciesID, sp.Name, opt.Level, stats.MaxHP,
		ivs.HP, ivs.Atk, ivs.Def, ivs.SpAtk, ivs.SpDef, ivs.Spd,
		ability, natureName, gender, ch.MapID,
	)
	monVal, err := scanPokemon(row)
	if err != nil {
		return nil, classifyError(err, false)
	}
	mon := &monVal

	for _, mv := range moves {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO pokemon_moves (pokemon_id, slot, move_id, pp, max_pp)
			VALUES ($1, $2, $3, $4, $5)
		`, mon.ID, mv.Slot, mv.MoveID, mv.PP, mv.MaxPP); err != nil {
			return nil, classifyError(err, false)
		}
		mon.Moves = append(mon.Moves, model.PokemonMove{
			PokemonID: mon.ID,
			Slot:      mv.Slot,
			MoveID:    mv.MoveID,
			PP:        mv.PP,
			MaxPP:     mv.MaxPP,
		})
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE character_starters SET chosen = TRUE WHERE character_id = $1 AND slot = $2
	`, ch.ID, slot); err != nil {
		return nil, classifyError(err, false)
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE characters SET has_starter = TRUE, updated_at = NOW() WHERE id = $1
	`, ch.ID); err != nil {
		return nil, classifyError(err, false)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO character_pokedex (character_id, species_id, seen, caught, shiny_caught)
		VALUES ($1, $2, TRUE, TRUE, FALSE)
		ON CONFLICT (character_id, species_id) DO UPDATE SET seen = TRUE, caught = TRUE, updated_at = NOW()
	`, ch.ID, sp.SpeciesID); err != nil {
		return nil, classifyError(err, false)
	}

	if err := tx.Commit(); err != nil {
		return nil, classifyError(err, false)
	}
	ch.HasStarter = true
	return mon, nil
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

func (s *service) SaveCharacterPosition(ctx context.Context, ch *model.Character) error {
	_, err := s.conn.Db.ExecContext(ctx, `
		UPDATE characters
		SET map_id = $2, x = $3, y = $4, facing = $5, updated_at = NOW()
		WHERE id = $1
	`, ch.ID, ch.MapID, ch.X, ch.Y, ch.Facing)
	return classifyError(err, false)
}

func (s *service) IsRouteLocked(ctx context.Context, characterId, mapId string) (bool, error) {
	var outcome string
	err := s.conn.Db.QueryRowContext(ctx, `
		SELECT outcome FROM character_route_encounters WHERE character_id = $1 AND map_id = $2
	`, characterId, mapId).Scan(&outcome)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, classifyError(err, false)
	}
	return true, nil
}

func (s *service) LockRouteEncounter(ctx context.Context, characterId, mapId string, speciesId int, outcome string) error {
	_, err := s.conn.Db.ExecContext(ctx, `
		INSERT INTO character_route_encounters (character_id, map_id, species_id, outcome)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (character_id, map_id) DO NOTHING
	`, characterId, mapId, speciesId, outcome)
	return classifyError(err, false)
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

func (s *service) UpdateAvatarStyle(ctx context.Context, ch *model.Character, style model.AvatarStyle) error {
	if style.Base != "brendan" && style.Base != "may" {
		style.Base = "brendan"
	}
	clamp := func(v int) int {
		if v < 0 {
			return 0
		}
		if v > 7 {
			return 7
		}
		return v
	}
	style.Skin = clamp(style.Skin)
	style.Hair = clamp(style.Hair)
	style.Outfit = clamp(style.Outfit)
	style.Accent = clamp(style.Accent)
	style.Pants = clamp(style.Pants)

	raw, err := json.Marshal(style)
	if err != nil {
		return err
	}
	_, err = s.conn.Db.ExecContext(ctx, `
		UPDATE characters SET avatar_style = $2::jsonb, updated_at = NOW() WHERE id = $1
	`, ch.ID, string(raw))
	if err != nil {
		return classifyError(err, false)
	}
	ch.AvatarStyle = style
	return nil
}

func (s *service) ListItems(ctx context.Context, characterId string) ([]model.InventoryItem, error) {
	rows, err := s.conn.Db.QueryContext(ctx, `
		SELECT item_id, quantity FROM character_items
		WHERE character_id = $1 AND quantity > 0
		ORDER BY item_id ASC
	`, characterId)
	if err != nil {
		return nil, classifyError(err, false)
	}
	defer rows.Close()
	out := make([]model.InventoryItem, 0)
	for rows.Next() {
		var it model.InventoryItem
		if err := rows.Scan(&it.ItemID, &it.Quantity); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func (s *service) ConsumeItem(ctx context.Context, characterId, itemId string, qty int) (bool, error) {
	tx, err := s.conn.Db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	ok, err := consumeItemTx(ctx, tx, characterId, itemId, qty)
	if err != nil || !ok {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, classifyError(err, false)
	}
	return true, nil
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

func (s *service) HasItem(ctx context.Context, characterId, itemId string) (bool, error) {
	var qty int
	err := s.conn.Db.QueryRowContext(ctx, `
		SELECT quantity FROM character_items WHERE character_id = $1 AND item_id = $2
	`, characterId, itemId).Scan(&qty)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, classifyError(err, false)
	}
	return qty > 0, nil
}

func (s *service) SellShopItem(ctx context.Context, ch *model.Character, itemId string, qty, sellPrice int) (bool, error) {
	if qty <= 0 || sellPrice <= 0 {
		return false, ErrInvalidInput
	}
	tx, err := s.conn.Db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	ok, err := consumeItemTx(ctx, tx, ch.ID, itemId, qty)
	if err != nil || !ok {
		return false, err
	}
	total := qty * sellPrice
	var newMoney int
	if err := tx.QueryRowContext(ctx, `
		UPDATE characters SET money = money + $2, updated_at = NOW()
		WHERE id = $1
		RETURNING money
	`, ch.ID, total).Scan(&newMoney); err != nil {
		return false, classifyError(err, false)
	}
	if err := tx.Commit(); err != nil {
		return false, classifyError(err, false)
	}
	ch.Money = newMoney
	return true, nil
}

func (s *service) ListGraveyard(ctx context.Context, characterId string) ([]model.PokemonInstance, error) {
	rows, err := s.conn.Db.QueryContext(ctx, `
		SELECT `+pokemonSelectCols+`
		FROM pokemon_instances
		WHERE character_id = $1 AND location = 'graveyard'
		ORDER BY dead_at DESC NULLS LAST, updated_at DESC
	`, characterId)
	if err != nil {
		return nil, classifyError(err, false)
	}
	defer rows.Close()
	out := make([]model.PokemonInstance, 0)
	for rows.Next() {
		m, err := scanPokemon(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := s.attachMovesBatch(ctx, out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *service) RenamePokemon(ctx context.Context, characterId, pokemonId, nickname string) error {
	if len(nickname) < 1 || len(nickname) > 16 {
		return &BusinessError{Message: "El apodo debe tener entre 1 y 16 caracteres."}
	}
	res, err := s.conn.Db.ExecContext(ctx, `
		UPDATE pokemon_instances SET nickname = $3, updated_at = NOW()
		WHERE id = $1 AND character_id = $2 AND location IN ('party', 'pc')
	`, pokemonId, characterId, nickname)
	if err != nil {
		return classifyError(err, false)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *service) ReleasePokemon(ctx context.Context, characterId, pokemonId string) error {
	tx, err := s.conn.Db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var loc string
	if err := tx.QueryRowContext(ctx, `
		SELECT location FROM pokemon_instances
		WHERE id = $1 AND character_id = $2
		FOR UPDATE
	`, pokemonId, characterId).Scan(&loc); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return classifyError(err, false)
	}
	if loc == "party" {
		var partyCount int
		if err := tx.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM pokemon_instances WHERE character_id = $1 AND location = 'party'
		`, characterId).Scan(&partyCount); err != nil {
			return classifyError(err, false)
		}
		if partyCount <= 1 {
			return &BusinessError{Message: "No puedes liberar a tu último Pokémon del equipo."}
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM pokemon_instances WHERE id = $1 AND character_id = $2`, pokemonId, characterId); err != nil {
		return classifyError(err, false)
	}
	if loc == "party" {
		if err := compactPartySlotsTx(ctx, tx, characterId); err != nil {
			return err
		}
	}
	return classifyError(tx.Commit(), false)
}
