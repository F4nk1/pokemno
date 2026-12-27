// PBH Ref: include/config/dexnav.h
package config

import "github.com/F4nk1/pokemno/backend/internal/constants"

// DexNavTierProbabilities agrupa las probabilidades (%) de beneficios del DexNav
// para un umbral mínimo de nivel de búsqueda (0, 5, 10, 25, 50, 100).
// Ref: https://bulbapedia.bulbagarden.net/wiki/DexNav#Benefits
type DexNavTierProbabilities struct {
	MinSearchLevel uint8
	MoveChance     uint8 // Probabilidad de movimiento huevo
	AbilityChance  uint8 // Probabilidad de habilidad oculta
	ItemChance     uint8 // Probabilidad de objeto equipado
	OneStar        uint8 // Probabilidad de potencial de 1 estrella
	TwoStar        uint8 // Probabilidad de potencial de 2 estrellas
	ThreeStar      uint8 // Probabilidad de potencial de 3 estrellas
}

// DexNavConfig agrupa la configuración de gameplay de DexNav de include/config/dexnav.h.
type DexNavConfig struct {
	Enabled         bool // Si es true, las flags y vars siguientes deben ser distintas de cero.
	UseSearchLevels bool // En GBA advertía límite de saveblock; en el MMO se persiste en DB.

	// Flags y variables de scripting (0 = sin asignar)
	FlagSearching    constants.FlagID // Buscando Pokémon
	FlagDexNavGet    constants.FlagID // DexNav disponible en el menú
	FlagDetectorMode constants.FlagID // Permite detectar Pokémon ocultos
	VarSpecies       uint16           // Especie registrada en DexNav
	VarStepCounter   uint16           // Contador de pasos para encontrar Pokémon ocultos

	// Parámetros de búsqueda
	TimeoutSeconds    uint16 // Tiempo límite en segundos (por defecto 15; máximo 1092)
	SneakingProximity uint8  // Distancia en tiles caminando sigilosamente
	CreepingProximity uint8  // Distancia en tiles avanzando lento
	MaxProximity      uint8  // Distancia máxima en tiles
	ChainMax          uint8  // Valor máximo de cadena

	// Opciones de Pokémon ocultos
	HiddenMonStepCount   uint16 // Buscar Pokémon oculto cada X pasos
	HiddenMonSearchRate  uint8  // % de probabilidad cada X pasos
	HiddenMonProbability uint8  // % de probabilidad frente a encuentros normales (PBH: HIDDEN_MON_PROBABILTY)

	// Tabla de probabilidades por umbral de nivel de búsqueda (orden ascendente: 0, 5, 10, 25, 50, 100)
	SearchProbabilities [6]DexNavTierProbabilities
}

// DefaultDexNavConfig devuelve la configuración de DexNav por defecto de PBH.
func DefaultDexNavConfig() DexNavConfig {
	return DexNavConfig{
		Enabled:         false,
		UseSearchLevels: false,

		FlagSearching:    0,
		FlagDexNavGet:    0,
		FlagDetectorMode: 0,
		VarSpecies:       0,
		VarStepCounter:   0,

		TimeoutSeconds:    15,
		SneakingProximity: 4,
		CreepingProximity: 2,
		MaxProximity:      20,
		ChainMax:          100,

		HiddenMonStepCount:   100,
		HiddenMonSearchRate:  25,
		HiddenMonProbability: 15,

		SearchProbabilities: [6]DexNavTierProbabilities{
			{MinSearchLevel: 0, MoveChance: 0, AbilityChance: 0, ItemChance: 0, OneStar: 0, TwoStar: 0, ThreeStar: 0},
			{MinSearchLevel: 5, MoveChance: 21, AbilityChance: 0, ItemChance: 0, OneStar: 14, TwoStar: 1, ThreeStar: 0},
			{MinSearchLevel: 10, MoveChance: 46, AbilityChance: 5, ItemChance: 1, OneStar: 17, TwoStar: 9, ThreeStar: 1},
			{MinSearchLevel: 25, MoveChance: 58, AbilityChance: 15, ItemChance: 7, OneStar: 17, TwoStar: 16, ThreeStar: 7},
			{MinSearchLevel: 50, MoveChance: 63, AbilityChance: 20, ItemChance: 6, OneStar: 15, TwoStar: 17, ThreeStar: 6},
			{MinSearchLevel: 100, MoveChance: 83, AbilityChance: 23, ItemChance: 12, OneStar: 8, TwoStar: 24, ThreeStar: 12},
		},
	}
}

// TierForSearchLevel devuelve las probabilidades correspondientes al nivel de búsqueda dado.
func (c DexNavConfig) TierForSearchLevel(searchLevel uint8) DexNavTierProbabilities {
	res := c.SearchProbabilities[0]
	for _, tier := range c.SearchProbabilities {
		if searchLevel >= tier.MinSearchLevel {
			res = tier
		}
	}
	return res
}