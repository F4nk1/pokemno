// PBH Ref: include/config/pokerus.h

package config

import "github.com/F4nk1/pokemno/backend/internal/constants"

// PokerusConfig agrupa las reglas generacionales, probabilidades y comportamientos
// de infección y propagación del Pokérus.
//
// En PBH, "infección" refiere a contraer Pokérus de un Pokémon rival (entrenador o salvaje)
// y "propagación" (spread) refiere al contagio desde otro Pokémon infectado del equipo.
type PokerusConfig struct {
	// Enabled activa el Pokérus (si false, no tiene efecto ni se adquiere sin alterar datos guardados).
	Enabled bool

	// StrainDistribution controla la distribución de las 16 cepas (Gen 3: Rubí/Zafiro; Gen 4+: Esmeralda/Gen 4).
	StrainDistribution constants.Gen

	// SpreadAdjacency controla el contagio adyacente (Gen 2: un adyacente; Gen 3+: ambos adyacentes).
	SpreadAdjacency constants.Gen

	// SpreadDaysLeft controla la duración al propagarse (Gen 2: duración completa según cepa; Gen 3+: copia días restantes del origen).
	SpreadDaysLeft constants.Gen

	// InfectAgain permite que un equipo ya infectado vuelva a contraer infección directa (solo Gen 2; no afecta propagación).
	InfectAgain constants.Gen

	// VisibleOnEgg controla si los Huevos muestran el símbolo de Pokérus en pantalla de resumen (true Gen 3-6; false Gen 2, 7, 8).
	VisibleOnEgg constants.Gen

	// InfectEgg permite infección directa en Huevos además de propagación (true: Gen 2; false: Gen 3, solo propagación).
	InfectEgg bool

	// FlagInfection restringe la infección directa hasta que esta flag esté activa (0 = sin restricción; no afecta propagación).
	FlagInfection constants.FlagID

	// HerdImmunity emula el comportamiento de Esmeralda vanilla donde Pokémon ya inmunes en el equipo pueden
	// ser elegidos como objetivo de infección y reducir así la probabilidad efectiva del equipo.
	HerdImmunity bool

	// WeakVariant emula el comportamiento de Esmeralda vanilla donde la variante 0 puede ser sobrescrita
	// por una variante más fuerte al propagarse.
	WeakVariant bool

	// InfectionOdds define la probabilidad de infección como InfectionOdds / 65536.
	InfectionOdds uint32

	// SpreadOdds define la probabilidad de propagación como SpreadOdds / 65536
	// (21846 corresponde al Random() % 3 vanilla).
	SpreadOdds uint32
}

// DefaultPokerusConfig devuelve la configuración de Pokérus por defecto de PBH.
func DefaultPokerusConfig() PokerusConfig {
	return PokerusConfig{
		Enabled:            true,
		StrainDistribution: constants.GenLatest,
		SpreadAdjacency:    constants.GenLatest,
		SpreadDaysLeft:     constants.GenLatest,
		InfectAgain:        constants.GenLatest,
		VisibleOnEgg:       constants.GenLatest,
		InfectEgg:          false,
		FlagInfection:      0,
		HerdImmunity:       false,
		WeakVariant:        false,
		InfectionOdds:      3,
		SpreadOdds:         21846,
	}
}