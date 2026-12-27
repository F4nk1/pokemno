// PBH Ref: include/config/test.h
package config

import "github.com/F4nk1/pokemno/backend/internal/constants"

// TestPokemonNameLength sobrescribe POKEMON_NAME_LENGTH en entornos de pruebas.
const TestPokemonNameLength uint8 = 12

// TestSpeciesEnabledConfig devuelve una configuración de especies con todas las formas,
// evoluciones intergeneracionales y familias habilitadas (equivalente a los #undef/#define
// de include/config/test.h).
func TestSpeciesEnabledConfig() SpeciesEnabledConfig {
	cfg := DefaultSpeciesEnabledConfig()

	cfg.MegaEvolutions = true
	cfg.PrimalReversions = true
	cfg.UltraBurstForms = true
	cfg.GigantamaxForms = true
	cfg.TeraForms = true
	cfg.FusionForms = true

	cfg.AlolanForms = true
	cfg.GalarianForms = true
	cfg.HisuianForms = true
	cfg.PaldeanForms = true

	cfg.PikachuExtraForms = true
	cfg.CosplayPikachuForms = true
	cfg.CapPikachuForms = true

	cfg.Gen2CrossEvos = true
	cfg.Gen3CrossEvos = true
	cfg.Gen4CrossEvos = true
	cfg.Gen6CrossEvos = true
	cfg.Gen8CrossEvos = true
	cfg.Gen9CrossEvos = true

	for f := SpeciesFamily(0); f < NumSpeciesFamilies; f++ {
		cfg.Families[f] = true
	}
	return cfg
}

// TestBattleConfig devuelve una configuración de batalla con las flags y variables
// de testing activadas (equivalente a include/config/test.h).
func TestBattleConfig() BattleConfig {
	cfg := DefaultBattleConfig()
	cfg.VarDifficulty = uint16(constants.TestingVarDifficulty)
	cfg.FlagSleepClause = constants.TestingFlagSleepClause
	cfg.FlagInverseBattle = constants.TestingFlagInverseBattle
	return cfg
}