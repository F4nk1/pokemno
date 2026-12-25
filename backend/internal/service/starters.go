package service

import (
	"context"
	"encoding/json"
	"math/rand"
	"time"

	"github.com/F4nk1/pokemno/backend/internal/battle"
	"github.com/F4nk1/pokemno/backend/internal/gamedata"
	"github.com/F4nk1/pokemno/backend/internal/model"
	"github.com/F4nk1/pokemno/backend/internal/randomizer"
)

func (s *service) GetOrCreateStarters(ctx context.Context, room *model.Room, characterId string) ([]randomizer.StarterOption, error) {
	rows, err := s.conn.Db.QueryContext(ctx, `
		SELECT slot, species_id, level
		FROM character_starters
		WHERE character_id = $1
		ORDER BY slot ASC
	`, characterId)
	if err != nil {
		return nil, classifyDBError(err)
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
			return nil, classifyDBError(err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, classifyDBError(err)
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
	isShiny := rng.Intn(4096) == 0
	nat := s.cat.NatureByName[natureName]
	stats := battle.ComputeStatsFull(sp.SpeciesID, sp.BaseStats, ivs, gamedata.BaseStats{}, nat, opt.Level)
	moves := battle.BuildStartingMoves(s.cat, sp, opt.Level)
	ability, abilitySlot := battle.RollAbility(sp.Abilities, rng)

	moveDTOs := make([]model.PokemonMove, 0, len(moves))
	for _, mv := range moves {
		moveDTOs = append(moveDTOs, model.PokemonMove{
			Slot: mv.Slot, MoveID: mv.MoveID, PP: mv.PP, MaxPP: mv.MaxPP,
		})
	}
	movesJSON, err := json.Marshal(moveDTOs)
	if err != nil {
		return nil, err
	}

	var monID string
	err = s.conn.Db.QueryRowContext(ctx, `
		SELECT fn_starter_elegir(
			$1, $2::smallint, $3, $4, $5::smallint, $6::smallint,
			ARRAY[$7::smallint,$8::smallint,$9::smallint,$10::smallint,$11::smallint,$12::smallint],
			$13, $14, $15, $16, $17::jsonb, $18, $19::smallint
		)
	`, ch.ID, slot, sp.SpeciesID, sp.Name, opt.Level, stats.MaxHP,
		ivs.HP, ivs.Atk, ivs.Def, ivs.SpAtk, ivs.SpDef, ivs.Spd,
		ability, natureName, gender, ch.MapID, string(movesJSON), isShiny, abilitySlot,
	).Scan(&monID)
	if err != nil {
		return nil, classifyDBError(err)
	}

	row := s.conn.Db.QueryRowContext(ctx, `SELECT `+pokemonSelectCols+` FROM pokemon_instances WHERE id = $1`, monID)
	monVal, err := scanPokemon(row)
	if err != nil {
		return nil, classifyDBError(err)
	}
	list := []model.PokemonInstance{monVal}
	if err := s.attachMovesBatch(ctx, list); err != nil {
		return nil, err
	}
	ch.HasStarter = true
	return &list[0], nil
}
