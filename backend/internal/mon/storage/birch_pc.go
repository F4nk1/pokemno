// PBH Ref: include/birch_pc.h, src/birch_pc.c
// Nota de portado: los mensajes exclusivos de FRLG (GetProfOaksRatingMessage / GetFrlgPokedexCount)
// permanecen excluidos hasta la fase de evaluación FRLG conforme a AGENTS.md.
package storage

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/mon/pokedex"
)

// BirchDexStrings es la cantidad de rangos de evaluación del Profesor Abedul (0..20; PBH: BIRCH_DEX_STRINGS).
const BirchDexStrings = 21

// PokedexInfoResult resume los conteos vistos/capturados y si la Pokédex Nacional está habilitada
// (PBH: ScriptGetPokedexInfo en src/birch_pc.c).
type PokedexInfoResult struct {
	Seen               uint16
	Caught             uint16
	NationalDexEnabled bool
}

// GetPokedexInfo devuelve los conteos de la Pokédex regional (si queryNational == false) o nacional
// junto con el estado de desbloqueo de la Pokédex Nacional (PBH: ScriptGetPokedexInfo).
func GetPokedexInfo(dex *pokedex.State, queryNational bool, isFRLG bool) PokedexInfoResult {
	if dex == nil {
		return PokedexInfoResult{}
	}
	var seen, caught uint16
	if !queryNational {
		seen = dex.GetRegionalCount(constants.FlagGetSeen, isFRLG)
		caught = dex.GetRegionalCount(constants.FlagGetCaught, isFRLG)
	} else {
		seen = dex.GetNationalCount(constants.FlagGetSeen)
		caught = dex.GetNationalCount(constants.FlagGetCaught)
	}
	return PokedexInfoResult{
		Seen:               seen,
		Caught:             caught,
		NationalDexEnabled: dex.NationalDexEnabled,
	}
}

// GetBirchPokedexRatingIndex calcula el índice de evaluación 0..(BirchDexStrings-1) del Prof. Abedul
// excluyendo Pokémon singulares sin DexForceRequired (PBH: GetPokedexRatingText en src/birch_pc.c).
func GetBirchPokedexRatingIndex(count uint32, dex *pokedex.State, snap *catalog.CatalogSnapshot, isFRLG bool) uint32 {
	regCount := uint32(constants.RegionalDexCount(isFRLG))
	if regCount <= 1 {
		return 0
	}
	maxDex := regCount - 1

	for i := uint32(1); i < regCount; i++ {
		natDex := entity.RegionalToNationalOrder(uint16(i), isFRLG)
		sp := entity.NationalPokedexNumToSpecies(snap, natDex)
		if sp == constants.SpeciesNone {
			sp = constants.SpeciesID(natDex)
		}
		if snap != nil {
			info := snap.Species[sp]
			if info.IsMythical && !info.DexForceRequired {
				if dex != nil && dex.GetSetFlag(natDex, constants.FlagGetCaught) && count > 0 {
					count--
				}
				if maxDex > 0 {
					maxDex--
				}
			}
		}
	}

	if maxDex == 0 {
		return BirchDexStrings - 1
	}
	idx := (count * (BirchDexStrings - 1)) / maxDex
	if idx >= BirchDexStrings {
		idx = BirchDexStrings - 1
	}
	return idx
}
