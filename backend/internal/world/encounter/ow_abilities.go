// PBH Ref: src/ow_abilities.c, include/ow_synchronize.h
package encounter

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

// GeneratedMonOrigin clasifica el origen de un Pokémon generado en el overworld (PBH: enum GeneratedMonOrigin).
type GeneratedMonOrigin uint8

const (
	WildMonOrigin GeneratedMonOrigin = iota
	StaticWildMonOrigin
	RoamerOrigin
	GiftMonOrigin
)

func hasHalfChance(r *rng.RNG) bool {
	return r != nil && (r.Random()%2) != 0
}

func hasTwoThirdsChance(r *rng.RNG) bool {
	return r != nil && (r.Random()%3) != 0
}

func isUndiscoveredEggGroup(snap *catalog.CatalogSnapshot, species constants.SpeciesID) bool {
	if snap == nil {
		return false
	}
	return snap.Species[species].EggGroups[0] == constants.EggGroupNoEggsDiscovered
}

func synchronizeApplies(origin GeneratedMonOrigin, species constants.SpeciesID, snap *catalog.CatalogSnapshot, gen constants.Gen, r *rng.RNG) bool {
	switch {
	case gen == constants.Gen3:
		return origin == WildMonOrigin && hasHalfChance(r)
	case gen <= constants.Gen5:
		return (origin == WildMonOrigin || origin == StaticWildMonOrigin) && hasHalfChance(r)
	case gen == constants.Gen6:
		switch origin {
		case WildMonOrigin, StaticWildMonOrigin:
			return hasHalfChance(r)
		case GiftMonOrigin:
			return isUndiscoveredEggGroup(snap, species)
		default:
			return false
		}
	case gen == constants.Gen7:
		switch origin {
		case WildMonOrigin, StaticWildMonOrigin:
			return hasHalfChance(r)
		case GiftMonOrigin:
			return true
		default:
			return false
		}
	case gen == constants.Gen8:
		return origin == WildMonOrigin || origin == RoamerOrigin
	default:
		// Gen 9+: Sincronía ya no afecta naturalezas en el overworld.
		return false
	}
}

func isLeadAbility(party []entity.Pokemon, snap *catalog.CatalogSnapshot, ability constants.Ability) bool {
	if len(party) == 0 || party[0].Box.IsEgg || party[0].Box.Species == constants.SpeciesNone {
		return false
	}
	return entity.GetMonAbility(snap, &party[0]) == ability
}

// GetSynchronizedNature devuelve la naturaleza sincronizada por el líder con Sincronía o NatureRandom
// (PBH: GetSynchronizedNature en src/ow_abilities.c).
func GetSynchronizedNature(
	origin GeneratedMonOrigin,
	species constants.SpeciesID,
	party []entity.Pokemon,
	snap *catalog.CatalogSnapshot,
	owCfg config.OverworldConfig,
	r *rng.RNG,
) constants.Nature {
	if !isLeadAbility(party, snap, constants.AbilitySynchronize) {
		return constants.NatureRandom
	}
	if !synchronizeApplies(origin, species, snap, owCfg.SynchronizeNature, r) {
		return constants.NatureRandom
	}
	return constants.Nature(party[0].Box.Personality % uint32(constants.NumNatures))
}

// GetSynchronizedGender devuelve el género opuesto forzado por Gran Encanto (2/3) o MonGenderRandom
// (PBH: GetSynchronizedGender en src/ow_abilities.c).
func GetSynchronizedGender(
	origin GeneratedMonOrigin,
	party []entity.Pokemon,
	snap *catalog.CatalogSnapshot,
	r *rng.RNG,
) uint8 {
	if !isLeadAbility(party, snap, constants.AbilityCuteCharm) {
		return uint8(constants.MonGenderRandom)
	}
	if origin != WildMonOrigin && origin != StaticWildMonOrigin {
		return uint8(constants.MonGenderRandom)
	}
	if !hasTwoThirdsChance(r) {
		return uint8(constants.MonGenderRandom)
	}
	leadGender := entity.GetMonGender(snap, &party[0])
	if leadGender == constants.MonFemale {
		return uint8(constants.MonMale)
	}
	return uint8(constants.MonFemale)
}
