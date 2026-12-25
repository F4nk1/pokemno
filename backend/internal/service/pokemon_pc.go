package service

import (
	"context"
	"database/sql"
	"errors"

	"github.com/F4nk1/pokemno/backend/internal/model"
)

func (s *service) ListPC(ctx context.Context, characterId string) ([]model.PokemonInstance, error) {
	rows, err := s.conn.Db.QueryContext(ctx, `
		SELECT `+pokemonSelectCols+`
		FROM pokemon_instances
		WHERE character_id = $1 AND location = 'pc'
		ORDER BY box_index ASC, slot_index ASC
	`, characterId)
	if err != nil {
		return nil, classifyDBError(err)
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

func (s *service) ListGraveyard(ctx context.Context, characterId string) ([]model.PokemonInstance, error) {
	rows, err := s.conn.Db.QueryContext(ctx, `
		SELECT `+pokemonSelectCols+`
		FROM pokemon_instances
		WHERE character_id = $1 AND location = 'graveyard'
		ORDER BY dead_at DESC NULLS LAST, updated_at DESC
	`, characterId)
	if err != nil {
		return nil, classifyDBError(err)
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

func (s *service) DepositToPC(ctx context.Context, characterId, pokemonId string) error {
	_, err := s.conn.Db.ExecContext(ctx, `SELECT fn_pokemon_mover_pc($1, $2, 'deposit')`, characterId, pokemonId)
	return classifyDBError(err)
}

func (s *service) WithdrawFromPC(ctx context.Context, characterId, pokemonId string) error {
	_, err := s.conn.Db.ExecContext(ctx, `SELECT fn_pokemon_mover_pc($1, $2, 'withdraw')`, characterId, pokemonId)
	return classifyDBError(err)
}

func (s *service) SwapPartySlots(ctx context.Context, characterId string, fromSlot, toSlot int) error {
	_, err := s.conn.Db.ExecContext(ctx, `SELECT fn_pokemon_swap_party($1, $2::smallint, $3::smallint)`, characterId, fromSlot, toSlot)
	return classifyDBError(err)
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
		return classifyDBError(err)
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
		return classifyDBError(err)
	}
	if loc == "party" {
		var partyCount int
		if err := tx.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM pokemon_instances WHERE character_id = $1 AND location = 'party'
		`, characterId).Scan(&partyCount); err != nil {
			return classifyDBError(err)
		}
		if partyCount <= 1 {
			return &BusinessError{Message: "No puedes liberar a tu último Pokémon del equipo."}
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM pokemon_instances WHERE id = $1 AND character_id = $2`, pokemonId, characterId); err != nil {
		return classifyDBError(err)
	}
	if loc == "party" {
		if _, err := tx.ExecContext(ctx, `SELECT fn_party_compactar($1)`, characterId); err != nil {
			return classifyDBError(err)
		}
	}
	return classifyDBError(tx.Commit())
}

func (s *service) EvolvePokemon(
	ctx context.Context,
	characterId, pokemonId string,
	oldSpeciesName string,
	newSpeciesId int,
	newName, newAbility string,
	isShiny bool,
	newMaxHP, newHP int,
) error {
	tx, err := s.conn.Db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if newAbility == "" {
		newAbility = "ABILITY_NONE"
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE pokemon_instances
		SET species_id = $2,
		    nickname = CASE WHEN nickname = $3 THEN $4 ELSE nickname END,
		    ability_id = $5,
		    max_hp = $6,
		    hp = LEAST($6, GREATEST(1, $7)),
		    updated_at = NOW()
		WHERE id = $1 AND character_id = $8
	`, pokemonId, newSpeciesId, oldSpeciesName, newName, newAbility, newMaxHP, newHP, characterId); err != nil {
		return classifyDBError(err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO character_pokedex (character_id, species_id, seen, caught, shiny_caught)
		VALUES ($1, $2, TRUE, TRUE, $3)
		ON CONFLICT (character_id, species_id)
		DO UPDATE SET seen = TRUE, caught = TRUE, shiny_caught = (character_pokedex.shiny_caught OR EXCLUDED.shiny_caught), updated_at = NOW()
	`, characterId, newSpeciesId, isShiny); err != nil {
		return classifyDBError(err)
	}
	return classifyDBError(tx.Commit())
}

func (s *service) LearnMove(ctx context.Context, pokemonId, moveId string, pp int) (bool, error) {
	rows, err := s.conn.Db.QueryContext(ctx, `SELECT slot, move_id FROM pokemon_moves WHERE pokemon_id = $1 ORDER BY slot ASC`, pokemonId)
	if err != nil {
		return false, classifyDBError(err)
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		var slot int
		var existing string
		if err := rows.Scan(&slot, &existing); err != nil {
			return false, err
		}
		if existing == moveId {
			return false, nil
		}
		count++
	}
	if err := rows.Err(); err != nil {
		return false, classifyDBError(err)
	}
	if count >= 4 {
		return false, nil
	}
	_, err = s.conn.Db.ExecContext(ctx, `
		INSERT INTO pokemon_moves (pokemon_id, slot, move_id, pp, max_pp)
		VALUES ($1, $2, $3, $4, $4)
		ON CONFLICT (pokemon_id, slot) DO NOTHING
	`, pokemonId, count, moveId, pp)
	return err == nil, classifyDBError(err)
}

func (s *service) ReplaceMove(ctx context.Context, characterId, pokemonId string, slot int, moveId string, pp int) error {
	if slot < 0 || slot > 3 {
		return ErrInvalidInput
	}
	var ownerID string
	if err := s.conn.Db.QueryRowContext(ctx, `SELECT character_id FROM pokemon_instances WHERE id = $1`, pokemonId).Scan(&ownerID); err != nil {
		return classifyDBError(err)
	}
	if ownerID != characterId {
		return ErrInvalidInput
	}
	_, err := s.conn.Db.ExecContext(ctx, `
		INSERT INTO pokemon_moves (pokemon_id, slot, move_id, pp, max_pp)
		VALUES ($1, $2, $3, $4, $4)
		ON CONFLICT (pokemon_id, slot) DO UPDATE SET move_id = EXCLUDED.move_id, pp = EXCLUDED.pp, max_pp = EXCLUDED.max_pp, pp_ups = 0
	`, pokemonId, slot, moveId, pp)
	return classifyDBError(err)
}
