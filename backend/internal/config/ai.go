// PBH Ref: include/config/ai.h

package config

// AIConfig agrupa los parámetros de probabilidad, umbrales y comportamiento
// de la IA de combate (cambios, puntuación de movimientos, predicción,
// Teracristalización, combates dobles y Movimientos Z de estado).
type AIConfig struct {
	// Probabilidades básicas de cambio de la IA (0..100).
	ShouldSwitchWonderGuardPercentage  int
	ShouldSwitchTruantPercentage       int
	ShouldSwitchAllMovesBadPercentage  int
	StayInStatsRaised                  int // Niveles de stats subidos totales a partir de los cuales la IA evita cambiar en ciertos casos.

	// Probabilidades de cambio inteligente (smart switching).
	ShouldSwitchAbsorbsMovePercentage                  int
	ShouldSwitchAbsorbsHiddenPowerPercentage           int
	ShouldSwitchTrapperPercentage                      int
	ShouldSwitchFreeTurnPercentage                     int
	StayInAbsorbingPercentage                          int // Probabilidad de quedarse si el Pokémon activo tiene un movimiento supereficaz contra el jugador.
	ShouldSwitchHasBadOddsPercentage                   int
	ShouldSwitchEncoreStatusPercentage                 int
	ShouldSwitchEncoreDamagePercentage                 int
	ShouldSwitchChoiceLockedPercentage                 int // Solo si está bloqueado en un movimiento de estado.
	ShouldSwitchAttackingStatMinusTwoPercentage        int
	ShouldSwitchAttackingStatMinusThreePlusPercentage  int
	ShouldSwitchAllScoresBadPercentage                 int
	ShouldSwitchDynFuncPercentage                      int // Probabilidad de cambio para funciones dinámicas.

	// Probabilidades de cambio inteligente ante estados negativos.
	ShouldSwitchPerishSongPercentage                int
	ShouldSwitchYawnPercentage                      int
	ShouldSwitchBadlyPoisonedPercentage             int
	ShouldSwitchBadlyPoisonedStatsRaisedPercentage  int
	ShouldSwitchCursedPercentage                    int
	ShouldSwitchCursedStatsRaisedPercentage         int
	ShouldSwitchNightmarePercentage                 int
	ShouldSwitchNightmareStatsRaisedPercentage      int
	ShouldSwitchSeededPercentage                    int
	ShouldSwitchSeededStatsRaisedPercentage         int
	ShouldSwitchInfatuationPercentage               int

	// Probabilidades de cambio inteligente por habilidades beneficiosas.
	ShouldSwitchNaturalCureStrongPercentage             int
	ShouldSwitchNaturalCureStrongStatsRaisedPercentage  int
	ShouldSwitchNaturalCureWeakPercentage               int
	ShouldSwitchNaturalCureWeakStatsRaisedPercentage    int
	ShouldSwitchRegeneratorPercentage                   int
	ShouldSwitchRegeneratorStatsRaisedPercentage        int

	// Consideraciones al elegir Pokémon de relevo (switch-in).
	AllMovesBadStatusMovesBad        bool   // Ignorar movimientos de estado que afectan al objetivo en ShouldSwitchIfAllMovesBad.
	AIBadScoreThreshold              int    // Puntuaciones por debajo se consideran "malas" al decidir cambio.
	AIGoodScoreThreshold             int    // Puntuaciones por encima se consideran "buenas" al decidir cambio.
	AllMovesBadNeedsGoodSwitchin     bool   // Solo disparar ShouldSwitchIfAllMovesBad si hay un buen relevo.
	AllScoresBadNeedsGoodSwitchin    bool   // Solo disparar ShouldSwitchIfAllScoresBad si hay un buen relevo.
	AIDefensiveKOThreshold           int    // Golpes mínimos que debe aguantar para considerarse "defensivo".
	AITypeMatchupThreshold           uint16 // Formato fijo UQ_4_12 (2.0 = 2<<12 = 8192, emparejamiento neutral por defecto).
	AIWishHealThreshold              int    // Denominador de fracción de PS a restaurar para ser buen receptor de Deseo (4 = 1/4 = 25%).
	AISwitchinDamageThreshold        int    // Daño mínimo a superar como candidato de relevo de respaldo.

	// Puntuación de movimientos basada en objetos equipados.
	LowAccuracyThreshold int // Precisión igual o inferior se considera baja.

	// Puntuación de movimientos de la IA.
	StatusMoveFocusPunchChance    int  // Probabilidad de usar movimiento de estado si el mejor movimiento del jugador es Puño Certero.
	BoostIntoHazeChance           int  // Probabilidad de boostearse si el jugador usó Niebla.
	ShouldRecoverChance           int  // Probabilidad de bonificar recuperación si PS < EnableRecoveryThreshold y sin peligro inmediato.
	EnableRecoveryThreshold       int  // Porcentaje de PS bajo el cual aplica ShouldRecoverChance.
	SuckerPunchChance             int  // Probabilidad de no usar Golpe Bajo si el jugador tiene un movimiento de estado.
	SuckerPunchPredictionChance   int  // Probabilidad adicional de no usar Golpe Bajo si predice estado y falla SuckerPunchChance.
	PrioritizeLastChanceChance    int  // Probabilidad de priorizar movimiento con prioridad antes de caer debilitado sobre Slow KO.
	LastMonPrefersNotSacrifice    bool // Si el último Pokémon evita movimientos de autosacrificio (Explosión, Sacrificio).
	ExplosionLowerHPThreshold     int  // % de PS en o bajo el cual aplica ExplosionMaximumChance.
	ExplosionHigherHPThreshold    int  // % de PS en o sobre el cual aplica ExplosionMinimumChance.
	ExplosionMinimumChance        int  // Probabilidad mínima (%) de usar Explosión según PS actuales.
	ExplosionMaximumChance        int  // Probabilidad máxima (%) de usar Explosión según PS actuales.
	FinalGambitChance             int  // Probabilidad de considerar Sacrificio si supera en velocidad y cree tener más PS.
	ShouldPivotBreakSashChance    int  // Probabilidad de pivotar para romper Compensación / Banda Focus teniendo buen relevo.

	// Consideraciones de cálculo de daño de la IA.
	RiskyAICritStageThreshold  int  // Etapa de crítico en la que Risky asume golpe crítico.
	RiskyAICritThresholdGen1   int  // Umbral X/255 de crítico asumido por Risky con mecánicas Gen 1.
	AIDamagesThroughBerries    bool // Ignorar bayas reductoras de tipo al evaluar ciertos umbrales de KO.
	AIIgnoreBerryKOThreshold   int  // Umbral de golpes para KO al ignorar la baya en el primer ataque (requiere AIDamagesThroughBerries).

	// Probabilidades de predicción de la IA.
	PredictSwitchChance int
	PredictMoveChance   int

	// Probabilidades de Teracristalización de la IA.
	AIConserveTeraChancePerMon int // Probabilidad de conservar Tera = valor * (X - 1), con X Pokémon vivos que pueden Teracristalizar.
	AITeraPredictChance        int // Probabilidad de Teracristalizar si evita un KO pero podría ser castigado por otro movimiento.

	// Ajustes de AIFlagPPStallPrevention.
	PPStallDisregardMovePercentage int // Probabilidad de detección por tirada.
	PPStallScoreReduction          int // Reducción de puntuación si alguna tirada detecta PP stall.

	// Ajustes de AIFlagAssumeSTAB.
	AssumeSTABSeesAbility bool // Si también otorga omnisciencia sobre la habilidad del jugador.

	// Ajustes de AIFlagAssumeStatusMoves.
	AssumeStatusMovesHasTuning bool // Tasas diferenciadas por tipo de movimiento de estado (false desactiva alerta de Sorpresa y Superdiente).
	AssumeStatusHighOdds       int  // Movimientos muy probables (p. ej. Espora).
	AssumeStatusMediumOdds     int  // Movimientos moderadamente probables (p. ej. Protección).
	AssumeStatusLowOdds        int  // Movimientos de nicho (p. ej. Danza Amiga).
	AssumeAllStatusOdds        int  // Probabilidad general de detectar cualquier movimiento de estado.

	// Ajustes de AIFlagSmartSwitching.
	SmartSwitchingOmniscient bool // Usar omnisciencia en cálculos de cambio independientemente de otras flags.

	// Ajustes de AIFlagRandomizeSwitchin.
	RandomizeSwitchinAnyValid bool // Elegir aleatoriamente entre todos los relevos válidos si no hay buenos candidatos.

	// Ajustes específicos de AIFlagDoubleBattle.
	FriendlyFireRiskyThreshold          int  // Golpes aceptables para KO al compañero con AIFlagRisky.
	FriendlyFireNormalThreshold         int  // Golpes aceptables habituales para KO al compañero.
	FriendlyFireConservativeThreshold   int  // Golpes aceptables con AIFlagConservative.
	DoubleTrickRoomOnLastTurnChance     int  // Ambos Pokémon usan Espacio Raro el turno en que expira esperando doble Protección.
	TailwindInTrickRoomChance           int  // Usar Viento Afín el turno en que expira Espacio Raro esperando doble Protección.
	AIFlagAttacksPartnerFocusesPartner  bool // Si true, AIFlagAttacksPartner prioriza atacar al compañero (siempre true en combates salvajes con IA).

	// Cambios de stats deseados para Isofuerza (Power Split) e Isoguardia (Guard Split), en %.
	GuardSplitAllyPercentage  int
	GuardSplitEnemyPercentage int
	PowerSplitAllyPercentage  int
	PowerSplitEnemyPercentage int

	// Umbrales de PS (%) para usar Movimientos Z de estado.
	ZEffectFollowMeThreshold        int
	ZEffectRestoreHPLowerThreshold  int // Umbral para movimientos usables más de una vez (por defecto igual a EnableRecoveryThreshold).
	ZEffectRestoreHPHigherThreshold int // Umbral para movimientos de un solo uso o que reducen PS.
}

// DefaultAIConfig devuelve la configuración de IA por defecto de PBH.
func DefaultAIConfig() AIConfig {
	const defaultEnableRecoveryThreshold = 60

	return AIConfig{
		// AI switch chances
		ShouldSwitchWonderGuardPercentage: 100,
		ShouldSwitchTruantPercentage:      100,
		ShouldSwitchAllMovesBadPercentage: 100,
		StayInStatsRaised:                 2,

		// AI smart switching chances
		ShouldSwitchAbsorbsMovePercentage:                 100,
		ShouldSwitchAbsorbsHiddenPowerPercentage:          50,
		ShouldSwitchTrapperPercentage:                     100,
		ShouldSwitchFreeTurnPercentage:                    50,
		StayInAbsorbingPercentage:                         66,
		ShouldSwitchHasBadOddsPercentage:                  50,
		ShouldSwitchEncoreStatusPercentage:                100,
		ShouldSwitchEncoreDamagePercentage:                50,
		ShouldSwitchChoiceLockedPercentage:                100,
		ShouldSwitchAttackingStatMinusTwoPercentage:       50,
		ShouldSwitchAttackingStatMinusThreePlusPercentage: 100,
		ShouldSwitchAllScoresBadPercentage:                100,
		ShouldSwitchDynFuncPercentage:                     50,

		// AI smart switching chances for bad statuses
		ShouldSwitchPerishSongPercentage:               100,
		ShouldSwitchYawnPercentage:                     100,
		ShouldSwitchBadlyPoisonedPercentage:            50,
		ShouldSwitchBadlyPoisonedStatsRaisedPercentage: 20,
		ShouldSwitchCursedPercentage:                   50,
		ShouldSwitchCursedStatsRaisedPercentage:        20,
		ShouldSwitchNightmarePercentage:                33,
		ShouldSwitchNightmareStatsRaisedPercentage:     15,
		ShouldSwitchSeededPercentage:                   25,
		ShouldSwitchSeededStatsRaisedPercentage:        10,
		ShouldSwitchInfatuationPercentage:              100,

		// AI smart switching chances for beneficial abilities
		ShouldSwitchNaturalCureStrongPercentage:            66,
		ShouldSwitchNaturalCureStrongStatsRaisedPercentage: 10,
		ShouldSwitchNaturalCureWeakPercentage:              25,
		ShouldSwitchNaturalCureWeakStatsRaisedPercentage:   10,
		ShouldSwitchRegeneratorPercentage:                  50,
		ShouldSwitchRegeneratorStatsRaisedPercentage:       20,

		// AI switchin considerations
		AllMovesBadStatusMovesBad:     false,
		AIBadScoreThreshold:           90,
		AIGoodScoreThreshold:          100,
		AllMovesBadNeedsGoodSwitchin:  false,
		AllScoresBadNeedsGoodSwitchin: false,
		AIDefensiveKOThreshold:        3,
		AITypeMatchupThreshold:        2 << 12, // UQ_4_12(2.0) = 8192
		AIWishHealThreshold:           4,
		AISwitchinDamageThreshold:     0,

		// AI held item-based move scoring
		LowAccuracyThreshold: 75,

		// AI move scoring
		StatusMoveFocusPunchChance:  50,
		BoostIntoHazeChance:         0,
		ShouldRecoverChance:         50,
		EnableRecoveryThreshold:     defaultEnableRecoveryThreshold,
		SuckerPunchChance:           50,
		SuckerPunchPredictionChance: 50,
		PrioritizeLastChanceChance:  50,
		LastMonPrefersNotSacrifice:  false,
		ExplosionLowerHPThreshold:   10,
		ExplosionHigherHPThreshold:  90,
		ExplosionMinimumChance:      0,
		ExplosionMaximumChance:      90,
		FinalGambitChance:           50,
		ShouldPivotBreakSashChance:  50,

		// AI damage calc considerations
		RiskyAICritStageThreshold: 2,
		RiskyAICritThresholdGen1:  128,
		AIDamagesThroughBerries:   true,
		AIIgnoreBerryKOThreshold:  2,

		// AI prediction chances
		PredictSwitchChance: 50,
		PredictMoveChance:   100,

		// AI Terastalization chances
		AIConserveTeraChancePerMon: 10,
		AITeraPredictChance:        40,

		// AI_FLAG_PP_STALL_PREVENTION settings
		PPStallDisregardMovePercentage: 50,
		PPStallScoreReduction:          20,

		// AI_FLAG_ASSUME_STAB settings
		AssumeSTABSeesAbility: false,

		// AI_FLAG_ASSUME_STATUS_MOVES settings
		AssumeStatusMovesHasTuning: true,
		AssumeStatusHighOdds:       90,
		AssumeStatusMediumOdds:     70,
		AssumeStatusLowOdds:        40,
		AssumeAllStatusOdds:        25,

		// AI_FLAG_SMART_SWITCHING settings
		SmartSwitchingOmniscient: false,

		// AI_FLAG_RANDOMIZE_SWITCHIN settings
		RandomizeSwitchinAnyValid: true,

		// AI_FLAG_DOUBLE_BATTLE settings
		FriendlyFireRiskyThreshold:         2,
		FriendlyFireNormalThreshold:        3,
		FriendlyFireConservativeThreshold:  4,
		DoubleTrickRoomOnLastTurnChance:    35,
		TailwindInTrickRoomChance:          35,
		AIFlagAttacksPartnerFocusesPartner: false,

		// Guard Split and Power Split
		GuardSplitAllyPercentage:  200,
		GuardSplitEnemyPercentage: 50,
		PowerSplitAllyPercentage:  150,
		PowerSplitEnemyPercentage: 50,

		// Status Z-Move HP thresholds
		ZEffectFollowMeThreshold:        30,
		ZEffectRestoreHPLowerThreshold:  defaultEnableRecoveryThreshold,
		ZEffectRestoreHPHigherThreshold: 90,
	}
}