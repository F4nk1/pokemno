// PBH Ref: include/config/fishing.h

package config

import "github.com/F4nk1/pokemno/backend/internal/constants"

// FishingConfig agrupa las reglas generacionales y modificadores de pesca.
type FishingConfig struct {
	// BiteOdds controla la probabilidad base de picada por caña:
	// Gen 1-2: Vieja 100%, Buena 66%, Super 50%;
	// Gen 3: todas 50%;
	// Gen 4+: Vieja 25%, Buena 50%, Super 75%.
	BiteOdds constants.Gen

	// Minigame selecciona la variante del minijuego de pesca al enganchar
	// (en PBH solo están implementadas las variantes de Gen 1/2 y Gen 3).
	Minigame constants.Gen

	// Environment define el entorno de combate al pescar:
	// Gen 3 usa el tile donde está el jugador; Gen 4+ usa el tile donde se pesca (normalmente agua).
	Environment constants.Gen

	// StickyBoost controla el bono de Ventosas (Suction Cups) / Viscosidad (Sticky Hold) en el primer slot:
	// Gen 3: +~35%; Gen 4+: duplica la probabilidad base de picada.
	StickyBoost constants.Gen

	// FollowerBoost habilita el aumento de probabilidad según amistad del Pokémon seguidor (HGSS).
	FollowerBoost bool

	// Chain habilita la cadena de pesca (XY) que aumenta probabilidad de shiny al enganchar repetidamente.
	Chain bool

	// Proximity habilita el bono de picada por tiles no surfeables adyacentes al sedal (XY).
	Proximity bool

	// TimeOfDayBoost habilita el bono de picada durante la mañana y el atardecer (XY).
	TimeOfDayBoost bool
}

// DefaultFishingConfig devuelve la configuración de pesca por defecto de PBH.
func DefaultFishingConfig() FishingConfig {
	return FishingConfig{
		BiteOdds:       constants.GenLatest,
		Minigame:       constants.Gen3,
		Environment:    constants.GenLatest,
		StickyBoost:    constants.GenLatest,
		FollowerBoost:  false,
		Chain:          false,
		Proximity:      false,
		TimeOfDayBoost: false,
	}
}