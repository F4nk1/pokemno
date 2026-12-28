// PBH Ref: include/caps.h, src/caps.c
package growth

import (
	"errors"

	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
)

// ValidateCapsConfig verifica en tiempo de arranque las mismas invariantes de compilación
// que las directivas #if/#error de include/caps.h:4-19.
func ValidateCapsConfig(cfg config.CapsConfig) error {
	if cfg.ExpCapType != config.ExpCapNone && cfg.ExpCapType != config.ExpCapHard && cfg.ExpCapType != config.ExpCapSoft {
		return errors.New("caps: invalid ExpCapType (must be ExpCapNone, ExpCapHard or ExpCapSoft)")
	}
	if cfg.ExpCapType == config.ExpCapHard || cfg.ExpCapType == config.ExpCapSoft {
		if cfg.LevelCapType != config.LevelCapFlagList && cfg.LevelCapType != config.LevelCapVariable {
			return errors.New("caps: invalid LevelCapType (must be LevelCapFlagList or LevelCapVariable)")
		}
		if cfg.LevelCapType == config.LevelCapVariable && cfg.LevelCapVariable == 0 {
			return errors.New("caps: LevelCapType is LevelCapVariable but LevelCapVariable is 0")
		}
	}
	if cfg.EVCapType != config.EVCapNone &&
		cfg.EVCapType != config.EVCapFlagList &&
		cfg.EVCapType != config.EVCapVariable &&
		cfg.EVCapType != config.EVCapNoGain {
		return errors.New("caps: invalid EVCapType (must be EVCapNone, EVCapFlagList, EVCapVariable or EVCapNoGain)")
	}
	return nil
}

// LevelCapFlagEntry asocia una flag de progreso con el límite de nivel correspondiente.
type LevelCapFlagEntry struct {
	Flag constants.FlagID
	Cap  uint32
}

// EVCapFlagEntry asocia una flag de progreso con el límite de EVs totales correspondiente.
type EVCapFlagEntry struct {
	Flag constants.FlagID
	Cap  uint32
}

var levelCapFlagMap = [9]LevelCapFlagEntry{
	{Flag: constants.FlagBadge01Get, Cap: 15},
	{Flag: constants.FlagBadge02Get, Cap: 19},
	{Flag: constants.FlagBadge03Get, Cap: 24},
	{Flag: constants.FlagBadge04Get, Cap: 29},
	{Flag: constants.FlagBadge05Get, Cap: 31},
	{Flag: constants.FlagBadge06Get, Cap: 33},
	{Flag: constants.FlagBadge07Get, Cap: 42},
	{Flag: constants.FlagBadge08Get, Cap: 46},
	{Flag: constants.FlagIsChampion, Cap: 58},
}

// LevelCapFlagMap devuelve una copia de solo lectura de la tabla de límites de nivel por medallas/Campeón (PBH: sLevelCapFlagMap).
func LevelCapFlagMap() [9]LevelCapFlagEntry { return levelCapFlagMap }

var evCapFlagMap = [9]EVCapFlagEntry{
	{Flag: constants.FlagBadge01Get, Cap: constants.MaxTotalEVs * 1 / 17},
	{Flag: constants.FlagBadge02Get, Cap: constants.MaxTotalEVs * 3 / 17},
	{Flag: constants.FlagBadge03Get, Cap: constants.MaxTotalEVs * 5 / 17},
	{Flag: constants.FlagBadge04Get, Cap: constants.MaxTotalEVs * 7 / 17},
	{Flag: constants.FlagBadge05Get, Cap: constants.MaxTotalEVs * 9 / 17},
	{Flag: constants.FlagBadge06Get, Cap: constants.MaxTotalEVs * 11 / 17},
	{Flag: constants.FlagBadge07Get, Cap: constants.MaxTotalEVs * 13 / 17},
	{Flag: constants.FlagBadge08Get, Cap: constants.MaxTotalEVs * 15 / 17},
	{Flag: constants.FlagIsChampion, Cap: constants.MaxTotalEVs},
}

// EVCapFlagMap devuelve una copia de solo lectura de la tabla de límites de EVs por medallas/Campeón (PBH: sEvCapFlagMap).
func EVCapFlagMap() [9]EVCapFlagEntry { return evCapFlagMap }

var (
	expScalingDown = [5]uint32{4, 8, 16, 32, 64}
	expScalingUp   = [5]uint32{16, 8, 4, 2, 1}
)

// ExpScalingDown devuelve una copia de los divisores de reducción de experiencia (PBH: sExpScalingDown).
func ExpScalingDown() [5]uint32 { return expScalingDown }

// ExpScalingUp devuelve una copia de los divisores de bonificación de experiencia (PBH: sExpScalingUp).
func ExpScalingUp() [5]uint32 { return expScalingUp }

// GetCurrentLevelCap devuelve el límite de nivel actual según CapsConfig (PBH: GetCurrentLevelCap).
func GetCurrentLevelCap(cfg config.CapsConfig, flagGet func(constants.FlagID) bool, varGet func(constants.VarID) uint16) uint32 {
	if cfg.LevelCapType == config.LevelCapFlagList {
		for _, entry := range levelCapFlagMap {
			if flagGet == nil || !flagGet(entry.Flag) {
				return entry.Cap
			}
		}
	} else if cfg.LevelCapType == config.LevelCapVariable {
		if varGet != nil {
			return uint32(varGet(cfg.LevelCapVariable))
		}
		return 0
	}
	return constants.MaxLevel
}

// GetSoftLevelCapExpValue ajusta la experiencia ganada según el límite de nivel activo (PBH: GetSoftLevelCapExpValue).
func GetSoftLevelCapExpValue(
	level uint32,
	expValue uint32,
	cfg config.CapsConfig,
	flagGet func(constants.FlagID) bool,
	varGet func(constants.VarID) uint16,
) uint32 {
	if cfg.ExpCapType == config.ExpCapNone {
		return expValue
	}

	currentLevelCap := GetCurrentLevelCap(cfg, flagGet, varGet)

	if level < currentLevelCap {
		if cfg.LevelCapExpUp {
			levelDiff := currentLevelCap - level
			maxIdx := uint32(len(expScalingUp) - 1)
			if levelDiff > maxIdx {
				return expValue + (expValue / expScalingUp[maxIdx])
			}
			return expValue + (expValue / expScalingUp[levelDiff])
		}
		return expValue
	}

	if cfg.ExpCapType == config.ExpCapHard {
		return 0
	}
	if cfg.ExpCapType == config.ExpCapSoft {
		levelDiff := level - currentLevelCap
		maxIdx := uint32(len(expScalingDown) - 1)
		if levelDiff > maxIdx {
			return expValue / expScalingDown[maxIdx]
		}
		return expValue / expScalingDown[levelDiff]
	}
	return expValue
}

// GetCurrentEVCap devuelve el límite total de EVs actual según CapsConfig (PBH: GetCurrentEVCap).
func GetCurrentEVCap(cfg config.CapsConfig, flagGet func(constants.FlagID) bool, varGet func(constants.VarID) uint16) uint32 {
	switch cfg.EVCapType {
	case config.EVCapFlagList:
		for _, entry := range evCapFlagMap {
			if flagGet == nil || !flagGet(entry.Flag) {
				return entry.Cap
			}
		}
	case config.EVCapVariable:
		if varGet != nil {
			return uint32(varGet(cfg.EVCapVariable))
		}
		return 0
	case config.EVCapNoGain:
		return 0
	}
	return constants.MaxTotalEVs
}
