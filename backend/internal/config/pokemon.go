// PBH Ref: include/config/pokemon.h
package config

import "github.com/F4nk1/pokemno/backend/internal/constants"

// PokemonConfig agrupa las reglas de gameplay de especies, evolución, cría y generación
// de Pokémon definidas en include/config/pokemon.h.
type PokemonConfig struct {
	// Configuración de datos de especies
	UpdatedTypes      constants.Gen // Desde Gen 6, cambios de tipo (incl. tipo Hada).
	UpdatedStats      constants.Gen // Desde Gen 6, estadísticas base actualizadas por generación.
	UpdatedAbilities  constants.Gen // Desde Gen 6, habilidades actualizadas por especie.
	UpdatedEggGroups  constants.Gen // Desde Gen 8, nuevos grupos huevo en ciertas especies.
	UpdatedFriendship constants.Gen // Desde Gen 8, amistad base actualizada.
	UpdatedEVs        constants.Gen // Rendimiento de EVs actualizado por especie.
	UpdatedExpYields  constants.Gen // Desde Gen 5, experiencia base actualizada.

	// Aprendizajes
	LvlUpLearnsets       constants.Gen // Conjunto de aprendizajes por nivel según generación.
	EvolutionLevel1Learn constants.Gen // En Gen 8+, evolucionar al nivel 1 no aprende movimientos de nivel 1.

	// Evolución
	FriendshipEvoThreshold constants.Gen // Desde Gen 8, umbral de amistad 160 en lugar de 220.

	// Cría
	NidoranMDittoBreed       constants.Gen       // Desde Gen 5, Nidoran♂/Volbeat con Ditto pueden producir crías hembra.
	IncenseBreeding          constants.Gen       // Desde Gen 9, los Pokémon bebé no requieren incienso al criar.
	EggHatchLevel            constants.Gen       // Desde Gen 4, los huevos nacen a nivel 1 en lugar de 5.
	BallInheriting           constants.Gen       // Gen 6: hereda de la madre; Gen 7+: también del padre si misma especie.
	TMInheritance            constants.Gen       // Desde Gen 6, el padre ya no transmite MTs al huevo.
	MotherEggMoveInheritance constants.Gen       // Desde Gen 6, la madre también transmite movimientos huevo.
	NatureInheritance        constants.Gen       // Gen 3: 50% madre/Ditto; Gen 4: ambos padres; Gen 5+: 100% con Piedraeterna.
	AbilityInheritance       constants.Gen       // Probabilidades de herencia de habilidad normal/oculta.
	EggMoveTransfer          constants.Gen       // Gen 8: entre misma especie en Guardería; Gen 9+: con Hierba Espejo.
	ScatterbugLineFormBreed  constants.SpeciesID // Forma fija de Scatterbug resultante de cría.

	// Configuración específica de especies
	ShedinjaBall      constants.Gen // Desde Gen 4, requiere Poké Ball en bolsa; Gen 3 hereda la de Nincada.
	KadabraEverstone  constants.Gen // Desde Gen 4, Kadabra evoluciona incluso equipando Piedraeterna.
	ShuckleBerryJuice constants.Gen // En Gen 2, 1/16 de convertir Baya Aranja en Zumo de Baya.

	// Otras configuraciones de gameplay
	LegendaryPerfectIVs       constants.Gen // Desde Gen 6, legendarios/singulares/UE tienen al menos 3 IVs perfectos.
	EVCap                     constants.Gen // Desde Gen 6, tope de 252 EVs por estadística en lugar de 255.
	TMLiteracy                constants.Gen // Desde Gen 6, pueden aprender MTs si el movimiento está en su learnset por nivel.
	CanForgetHiddenMove       bool          // Permite olvidar MOs sin Quita-Movimientos.
	EggCycleLength            constants.Gen // Desde Gen 8, los ciclos de huevo requieren la mitad de pasos.
	OnlyObtainableShinies     bool          // Si es true, los Pokémon de la Pirámide Batalla no pueden ser shiny.
	NoShiniesWithoutPokeBalls bool          // Si es true, no aparecen shinies si el jugador no tiene Poké Balls.

	// Flags de scripting (0 = deshabilitada)
	FlagForceShiny   constants.FlagID // Fuerza encuentros salvajes y regalos a ser shiny.
	FlagForceNoShiny constants.FlagID // Impide que encuentros salvajes y regalos sean shiny.
}

// DefaultPokemonConfig devuelve la configuración de Pokémon por defecto de PBH.
func DefaultPokemonConfig() PokemonConfig {
	return PokemonConfig{
		// Datos de especies
		UpdatedTypes:      constants.GenLatest,
		UpdatedStats:      constants.GenLatest,
		UpdatedAbilities:  constants.GenLatest,
		UpdatedEggGroups:  constants.GenLatest,
		UpdatedFriendship: constants.GenLatest,
		UpdatedEVs:        constants.GenLatest,
		UpdatedExpYields:  constants.GenLatest,

		// Aprendizajes y evolución
		LvlUpLearnsets:         constants.GenLatest,
		EvolutionLevel1Learn:   constants.GenLatest,
		FriendshipEvoThreshold: constants.GenLatest,

		// Cría
		NidoranMDittoBreed:       constants.GenLatest,
		IncenseBreeding:          constants.GenLatest,
		EggHatchLevel:            constants.GenLatest,
		BallInheriting:           constants.GenLatest,
		TMInheritance:            constants.GenLatest,
		MotherEggMoveInheritance: constants.GenLatest,
		NatureInheritance:        constants.GenLatest,
		AbilityInheritance:       constants.GenLatest,
		EggMoveTransfer:          constants.GenLatest,
		ScatterbugLineFormBreed:  constants.SpeciesScatterbugFancy,

		// Específico de especies
		ShedinjaBall:      constants.GenLatest,
		KadabraEverstone:  constants.GenLatest,
		ShuckleBerryJuice: constants.GenLatest,

		// Otras configuraciones
		LegendaryPerfectIVs:       constants.GenLatest,
		EVCap:                     constants.GenLatest,
		TMLiteracy:                constants.GenLatest,
		CanForgetHiddenMove:       false,
		EggCycleLength:            constants.GenLatest,
		OnlyObtainableShinies:     false,
		NoShiniesWithoutPokeBalls: false,

		// Flags
		FlagForceShiny:   0,
		FlagForceNoShiny: 0,
	}
}