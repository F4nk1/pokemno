package service

import (
	"context"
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
	ability := battle.FirstAbility(sp.Abilities)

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
			PokemonID: mon.ID, Slot: mv.Slot, MoveID: mv.MoveID, PP: mv.PP, MaxPP: mv.MaxPP,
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
