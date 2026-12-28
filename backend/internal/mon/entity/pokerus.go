// PBH Ref: include/pokerus.h, src/pokerus.c
package entity

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
)

// effectivePokerusConfig resuelve las opciones runtime de Pokérus combinando PokerusConfig
// con los overrides dinámicos de GenChanges (si overrides != nil), replicando GetConfig(POKERUS_*).
type effectivePokerusConfig struct {
	enabled            bool
	strainDistribution constants.Gen
	spreadAdjacency    constants.Gen
	spreadDaysLeft     constants.Gen
	infectAgain        constants.Gen
	visibleOnEgg       constants.Gen
	infectEgg          bool
	flagInfection      constants.FlagID
	herdImmunity       bool
	weakVariant        bool
	infectionOdds      uint32
	spreadOdds         uint32
}

func resolvePokerusConfig(cfg config.PokerusConfig, overrides *config.GenChanges) effectivePokerusConfig {
	eff := effectivePokerusConfig{
		enabled:            cfg.Enabled,
		strainDistribution: cfg.StrainDistribution,
		spreadAdjacency:    cfg.SpreadAdjacency,
		spreadDaysLeft:     cfg.SpreadDaysLeft,
		infectAgain:        cfg.InfectAgain,
		visibleOnEgg:       cfg.VisibleOnEgg,
		infectEgg:          cfg.InfectEgg,
		flagInfection:      cfg.FlagInfection,
		herdImmunity:       cfg.HerdImmunity,
		weakVariant:        cfg.WeakVariant,
		infectionOdds:      cfg.InfectionOdds,
		spreadOdds:         cfg.SpreadOdds,
	}
	if overrides != nil {
		eff.enabled = overrides.GetConfig(constants.ConfigPokerusEnabled) != 0
		eff.spreadAdjacency = constants.Gen(overrides.GetConfig(constants.ConfigPokerusSpreadAdjacency))
		eff.spreadDaysLeft = constants.Gen(overrides.GetConfig(constants.ConfigPokerusSpreadDaysLeft))
		eff.infectAgain = constants.Gen(overrides.GetConfig(constants.ConfigPokerusInfectAgain))
		eff.infectEgg = overrides.GetConfig(constants.ConfigPokerusInfectEgg) != 0
		eff.herdImmunity = overrides.GetConfig(constants.ConfigPokerusHerdImmunity) != 0
		eff.weakVariant = overrides.GetConfig(constants.ConfigPokerusWeakVariant) != 0
	}
	return eff
}

// GetDaysLeftBasedOnStrain calcula la duración inicial en días según la cepa (PBH: GetDaysLeftBasedOnStrain).
func GetDaysLeftBasedOnStrain(strain uint32) uint32 {
	return (strain % 4) + 1
}

// GetRandomPokerusStrain selecciona una cepa aleatoria 0..15 usando los pesos generacionales exactos de PBH.
func GetRandomPokerusStrain(r *rng.RNG, cfg config.PokerusConfig) uint32 {
	if cfg.StrainDistribution < constants.Gen3 {
		// Gen 1-2
		return r.RandomWeighted(rng.RNGPokerusStrainDistribution, 15, 30, 30, 30, 30, 30, 30, 30, 30, 1, 1, 1, 1, 1, 1, 1)
	}
	if cfg.StrainDistribution < constants.Gen4 {
		// Gen 3 (Rubí/Zafiro)
		return r.RandomWeighted(rng.RNGPokerusStrainDistribution, 30, 31, 31, 31, 31, 31, 31, 31, 1, 1, 1, 1, 1, 1, 1, 1)
	}
	// Gen 4+ (Esmeralda / Gen 4+)
	return r.RandomWeighted(rng.RNGPokerusStrainDistribution, 0, 31, 31, 31, 31, 31, 31, 31, 0, 1, 1, 1, 1, 1, 1, 1)
}

// RandomlyGivePartyPokerus intenta infectar un miembro aleatorio del equipo con Pokérus (PBH: RandomlyGivePartyPokerus).
func RandomlyGivePartyPokerus(r *rng.RNG, party []Pokemon, cfg config.PokerusConfig, overrides *config.GenChanges, flagGet func(constants.FlagID) bool) {
	eff := resolvePokerusConfig(cfg, overrides)
	if !eff.enabled {
		return
	}
	if eff.infectAgain > constants.Gen2 && IsPokerusInParty(party, cfg, overrides) {
		return
	}
	if eff.flagInfection != 0 && (flagGet == nil || !flagGet(eff.flagInfection)) {
		return
	}

	if r.RandomUniform(rng.RNGPokerusInfection, 0, 0xFFFF) < eff.infectionOdds {
		var validTargets [constants.PartySize]int
		validCount := 0

		limit := min(len(party), constants.PartySize)
		for i := 0; i < limit; i++ {
			mon := &party[i]
			if mon.Box.EffectiveSpecies() == constants.SpeciesNone {
				continue
			}
			if !eff.infectEgg && mon.Box.IsEggOrBadEgg() {
				continue
			}
			if !eff.herdImmunity && CheckMonHasHadPokerus(mon, cfg, overrides) {
				continue
			}
			validTargets[validCount] = i
			validCount++
		}

		if validCount == 0 {
			return
		}

		randomIdx := r.RandomUniform(rng.RNGPokerusPartyMember, 0, uint32(validCount-1))
		mon := &party[validTargets[randomIdx]]

		if !CheckMonHasHadPokerus(mon, cfg, overrides) {
			strain := GetRandomPokerusStrain(r, cfg)
			daysLeft := GetDaysLeftBasedOnStrain(strain)
			mon.Box.SetPokerusStrain(uint8(strain))
			mon.Box.SetPokerusDaysLeft(uint8(daysLeft))
		}
	}
}

// IsPokerusInParty devuelve true si algún Pokémon del equipo tiene Pokérus activo (PBH: IsPokerusInParty).
func IsPokerusInParty(party []Pokemon, cfg config.PokerusConfig, overrides *config.GenChanges) bool {
	eff := resolvePokerusConfig(cfg, overrides)
	if !eff.enabled {
		return false
	}
	limit := min(len(party), constants.PartySize)
	for i := 0; i < limit; i++ {
		if party[i].Box.EffectiveSpecies() == constants.SpeciesNone {
			continue
		}
		if party[i].Box.PokerusDaysLeft() != 0 {
			return true
		}
	}
	return false
}

// CheckMonPokerus devuelve true si el Pokémon tiene Pokérus activo (días restantes > 0; PBH: CheckMonPokerus).
func CheckMonPokerus(mon *Pokemon, cfg config.PokerusConfig, overrides *config.GenChanges) bool {
	if mon == nil {
		return false
	}
	eff := resolvePokerusConfig(cfg, overrides)
	if !eff.enabled {
		return false
	}
	return mon.Box.PokerusDaysLeft() != 0
}

// CheckMonHasHadPokerus devuelve true si el Pokémon tiene o tuvo Pokérus (byte pokerus != 0; PBH: CheckMonHasHadPokerus).
func CheckMonHasHadPokerus(mon *Pokemon, cfg config.PokerusConfig, overrides *config.GenChanges) bool {
	if mon == nil {
		return false
	}
	eff := resolvePokerusConfig(cfg, overrides)
	if !eff.enabled {
		return false
	}
	return mon.Box.Pokerus != 0
}

// IsPokerusVisible indica si el indicador de Pokérus es visible para el Pokémon (PBH: IsPokerusVisible).
func IsPokerusVisible(mon *Pokemon, cfg config.PokerusConfig) bool {
	if mon == nil {
		return false
	}
	if (cfg.VisibleOnEgg >= constants.Gen3 && cfg.VisibleOnEgg <= constants.Gen6) || !mon.Box.IsEggOrBadEgg() {
		return true
	}
	return false
}

// ShouldPokemonShowActivePokerus indica si debe mostrarse el icono de Pokérus activo (PBH: ShouldPokemonShowActivePokerus).
func ShouldPokemonShowActivePokerus(mon *Pokemon, cfg config.PokerusConfig, overrides *config.GenChanges) bool {
	if !IsPokerusVisible(mon, cfg) {
		return false
	}
	return CheckMonPokerus(mon, cfg, overrides)
}

// ShouldPokemonShowCuredPokerus indica si debe mostrarse el icono de Pokérus curado (PBH: ShouldPokemonShowCuredPokerus).
func ShouldPokemonShowCuredPokerus(mon *Pokemon, cfg config.PokerusConfig, overrides *config.GenChanges) bool {
	if !IsPokerusVisible(mon, cfg) {
		return false
	}
	if CheckMonPokerus(mon, cfg, overrides) {
		return false
	}
	return CheckMonHasHadPokerus(mon, cfg, overrides)
}

// UpdatePartyPokerusTime descuenta los días transcurridos de Pokérus en el equipo,
// cambiando la cepa 0 a 1 al curarse para preservar la inmunidad (PBH: UpdatePartyPokerusTime).
func UpdatePartyPokerusTime(party []Pokemon, days uint32, cfg config.PokerusConfig, overrides *config.GenChanges) {
	eff := resolvePokerusConfig(cfg, overrides)
	if !eff.enabled {
		return
	}
	limit := min(len(party), constants.PartySize)
	for i := 0; i < limit; i++ {
		if party[i].Box.EffectiveSpecies() == constants.SpeciesNone {
			continue
		}
		strain := party[i].Box.PokerusStrain()
		daysLeft := uint32(party[i].Box.PokerusDaysLeft())
		if daysLeft != 0 {
			if daysLeft < days {
				daysLeft = 0
			} else {
				daysLeft -= days
			}

			// Si la cepa era 0 y se cura, se cambia a 1 para conservar el registro de inmunidad.
			if daysLeft == 0 && strain == 0 {
				strain = 1
				party[i].Box.SetPokerusStrain(strain)
			}
			party[i].Box.SetPokerusDaysLeft(uint8(daysLeft))
		}
	}
}

func spreadPokerusToSpecificMon(mon *Pokemon, strain uint8, daysLeft uint8, eff effectivePokerusConfig) {
	mon.Box.SetPokerusStrain(strain)
	if eff.spreadDaysLeft < constants.Gen3 {
		daysLeft = uint8(GetDaysLeftBasedOnStrain(uint32(strain)))
	}
	mon.Box.SetPokerusDaysLeft(daysLeft)
}

func canReceivePokerusFromSpread(mon *Pokemon, eff effectivePokerusConfig) bool {
	if eff.weakVariant {
		return mon.Box.PokerusStrain() == 0
	}
	return mon.Box.Pokerus == 0
}

// PartySpreadPokerus propaga Pokérus activo a los slots adyacentes del equipo (PBH: PartySpreadPokerus).
func PartySpreadPokerus(r *rng.RNG, party []Pokemon, partyCount int, cfg config.PokerusConfig, overrides *config.GenChanges) {
	eff := resolvePokerusConfig(cfg, overrides)
	if !eff.enabled {
		return
	}
	if r.RandomUniform(rng.RNGPokerusSpread, 0, 0xFFFF) >= eff.spreadOdds {
		return
	}

	limit := min(len(party), constants.PartySize)
	for i := 0; i < limit; i++ {
		if party[i].Box.EffectiveSpecies() == constants.SpeciesNone {
			continue
		}
		strain := party[i].Box.PokerusStrain()
		daysLeft := party[i].Box.PokerusDaysLeft()
		if daysLeft != 0 {
			spreadUp := true
			spreadDown := true
			if eff.spreadAdjacency < constants.Gen3 {
				if i == partyCount-1 {
					spreadUp = false
				} else if r.RandomUniform(rng.RNGPokerusSpreadSide, 0, 1) != 0 {
					spreadDown = false
				} else {
					spreadUp = false
				}
			}
			if spreadDown && i != 0 && canReceivePokerusFromSpread(&party[i-1], eff) {
				spreadPokerusToSpecificMon(&party[i-1], strain, daysLeft, eff)
			}
			if spreadUp && i+1 < limit && canReceivePokerusFromSpread(&party[i+1], eff) {
				spreadPokerusToSpecificMon(&party[i+1], strain, daysLeft, eff)
				i++
			}
		}
	}
}
