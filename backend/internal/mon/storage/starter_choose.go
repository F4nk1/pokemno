// PBH Ref: include/starter_choose.h, src/starter_choose.c
// Nota de portado ([mixto-grafico]): la interfaz de la bolsa del Prof. Abedul (sprites de Poké Balls,
// mano de selección, etiquetas y callbacks gráficos GBA) pertenece al cliente y se descarta;
// aquí se porta la tabla autoritativa de Pokémon iniciales y GetStarterPokemon.
package storage

import "github.com/F4nk1/pokemno/backend/internal/constants"

// StarterMonCount es la cantidad de Pokémon iniciales seleccionables (PBH: STARTER_MON_COUNT).
const StarterMonCount = 3

var (
	emeraldStarters = [StarterMonCount]constants.SpeciesID{
		constants.SpeciesTreecko,
		constants.SpeciesTorchic,
		constants.SpeciesMudkip,
	}
	frlgStarters = [StarterMonCount]constants.SpeciesID{
		constants.SpeciesBulbasaur,
		constants.SpeciesCharmander,
		constants.SpeciesSquirtle,
	}
)

// GetStarterPokemon devuelve la SpeciesID del inicial correspondiente a chosenStarterID (0, 1 o 2).
// Si chosenStarterID está fuera de rango (>= StarterMonCount), devuelve el inicial de índice 0 (PBH: GetStarterPokemon).
func GetStarterPokemon(chosenStarterID uint16, isFRLG bool) constants.SpeciesID {
	if chosenStarterID >= StarterMonCount {
		chosenStarterID = 0
	}
	if isFRLG {
		return frlgStarters[chosenStarterID]
	}
	return emeraldStarters[chosenStarterID]
}
