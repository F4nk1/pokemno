// PBH Ref: include/config/overworld.h

package config

import "github.com/F4nk1/pokemno/backend/internal/constants"

// Selectores generacionales extendidos usados para Bayas y ratios de tiempo.
// Candidatos a promoción a package constants (junto a constants.Gen1..Gen9).
const (
	Gen6XY    constants.Gen = constants.Gen6
	Gen6ORAS  constants.Gen = constants.GenCount + 1
	Gen8PLA   constants.Gen = constants.GenCount + 2
	TimeDebug constants.Gen = constants.GenCount + 3
)

// OverworldConfig agrupa las configuraciones de gameplay del mundo exterior
// (movimiento, PC, bayas, seguidores, habilidades fuera de combate, tiempo/RTC,
// flags de control, Pirámide Batalla, Centro Pokémon y revanchas).
//
// Notas de port ([mixto-grafico]):
//   - Se descartan configuraciones puramente visuales/UI/VRAM/animación/debug de GBA:
//     OW_HIDE_REPEAT_MAP_POPUP, OW_ITEM_DESCRIPTIONS_* / OW_SHOW_ITEM_DESCRIPTIONS,
//     OW_PC_PRESS_B, OW_PC_JAPAN_WALDA_ICONS, OW_PC_MOVE_ORDER, OW_BERRY_COLORS,
//     OW_POKEMON_OBJECT_EVENTS, OW_SUBSTITUTE_PLACEHOLDER, OW_LARGE_OW_SUPPORT,
//     OW_PKMN_OBJECTS_SHARE_PALETTES, OW_GFX_COMPRESS, OW_MON_WANDER_WALK,
//     OW_FOLLOWERS_BOBBING, OW_FOLLOWERS_POKEBALLS, OW_BATTLE_ONLY_FORMS,
//     OW_SHADOW_INTENSITY, OW_OBJECT_SUBPRIORITY, OW_ENABLE_DNS,
//     OW_OBJECT_VANILLA_SHADOWS, OW_FLAG_NO_COLLISION, OW_POPUP_* y
//     BERRY_BLENDER_THROW_ALL_BERRIES_AT_ONCE.
type OverworldConfig struct {
	// Configuración de movimiento
	RunningIndoors       constants.Gen // Gen 4+: permite correr en interiores
	SlowMovementOnStairs bool          // Movimiento más lento en escaleras (estilo FRLG)

	// Mecánicas generales del mundo exterior
	PoisonDamage             constants.Gen // Gen 4: no debilita en OW; Gen 5+: sin daño por veneno en OW
	DoubleApproachWithOneMon bool          // Permite ser avistado por dos entrenadores con un solo Pokémon elegible
	WhiteoutCutscene         constants.Gen // Gen 4+: mensaje adicional y escena post-derrota con NPC sanador
	DefogFieldMove           bool          // Habilita Despejar como movimiento de campo (DPPt)
	RockClimbFieldMove       bool          // Habilita Treparrocas como movimiento de campo (DPPt)
	ChooseFromPCAndParty     bool          // Tutores/intercambios NPC permiten elegir Pokémon desde PC o equipo

	// Configuración de datos del PC
	PCHeal        constants.Gen // Gen 8+: depositar un Pokémon en el PC ya no lo cura
	PCReleaseItem constants.Gen // Gen 8+: liberar un Pokémon con objeto equipado lo devuelve a la bolsa

	// Simulación de bayas
	BerryMutations      bool          // Permite mutaciones de bayas según plantas adyacentes
	BerryMutationChance int           // Porcentaje de probabilidad de mutación (0..100)
	BerryMoisture       bool          // Riego basado en humedad continua del suelo en lugar de 1 vez por etapa
	BerryAlwaysWaterable bool         // Con BerryMoisture: permite regar continuamente (Gen 4) vs solo en seco (Gen 6)
	BerryMulchUsage     bool          // Permite usar Abono en el suelo (efectos de humedad requieren BerryMoisture)
	BerryWeeds          bool          // Permite crecimiento de malezas en plantas de bayas
	BerryPests          bool          // Permite aparición de plagas en plantas de bayas
	BerrySixStages      bool          // Bayas pasan por 6 etapas en lugar de 4 (XY)
	BerryGrowthRate     constants.Gen // Preajuste de tiempo de crecimiento
	BerryYieldRate      constants.Gen // Preajuste de producción de bayas
	BerryDrainRate      constants.Gen // Rapidez de secado con BerryMoisture (Gen4, Gen6XY o Gen6ORAS)
	BerryImmortal       bool          // El árbol con bayas maduras no desaparece hasta cosecharlo

	// Pokémon seguidores (lógica y restricciones)
	FollowersEnabled        bool   // Habilita Pokémon seguidores (estilo HGSS)
	FollowersWeatherForms   bool   // Castform y Cherrim cambian de forma según el clima en OW
	FollowersCopyWildPkmn   bool   // Seguidores con Transformación o Ilusión/Impostor copian Pokémon salvajes
	FlagFollowersDisabled   constants.FlagID // Flag que deshabilita temporalmente seguidores (0 = sin asignar)
	FollowersScriptMovement bool   // Colisiones por script ocultan al seguidor (FLAG_SAFE_FOLLOWER_MOVEMENT)
	FollowersAllowedSpecies uint16 // Especie o VarID permitida como seguidor (0 = sin restricción)
	FollowersAllowedMetLvl  uint16 // Nivel de encuentro o VarID permitida como seguidor (0 = sin restricción)
	FollowersAllowedMetLoc  uint16 // MapSec de encuentro o VarID permitida como seguidor (0 = sin restricción)

	// Efectos de habilidad fuera de batalla (líder del equipo)
	SynchronizeNature constants.Gen // Gen 8+: 100% misma naturaleza en salvajes (50% antes); Gen 6/7: reglas en regalos
	SuperLuck         constants.Gen // Gen 8+: tasa de objetos equipados salvajes sube a 60%/20%
	Infiltrator       constants.Gen // Gen 8+: reduce a la mitad la tasa de encuentros salvajes
	Harvest           constants.Gen // Gen 8+: 50% de probabilidad de encontrar tipo Planta
	LightningRod      constants.Gen // Gen 8+: 50% de probabilidad de encontrar tipo Eléctrico
	StormDrain        constants.Gen // Gen 8+: 50% de probabilidad de encontrar tipo Agua
	FlashFire         constants.Gen // Gen 8+: 50% de probabilidad de encontrar tipo Fuego

	// Tiempo y encuentros por hora del día
	TimesOfDay               constants.Gen       // Franjas horarias según generación
	UseFakeRTC               bool                // Reloj simulado por ticks/frames en lugar de reloj real
	AlteredTimeRatio         constants.Gen       // Velocidad del reloj simulado (Gen8PLA: 60s/s, Gen9: 20s/s)
	TimeOfDayEncounters      bool                // Tablas de encuentros salvajes diferenciadas por hora del día
	TimeOfDayDisableFallback bool                // Si la tabla de esa franja está vacía, no recurre a la tabla vanilla
	TimeOfDayFallback        constants.TimeOfDay // Franja horaria por defecto para respaldo

	// Flags de control del mundo exterior (0 = sin asignar)
	FlagPauseTime    constants.FlagID // Pausa el avance de tiempo cuando UseFakeRTC está activo
	FlagNoEncounter  constants.FlagID // Deshabilita encuentros salvajes
	FlagNoTrainerSee constants.FlagID // Los entrenadores no inician combate al ver al jugador (solo al hablarles)
	FlagPokeRider    constants.FlagID // Habilita Vuelo rápido desde el mapa de región

	// Pirámide Batalla
	BattlePyramidRandomEncounters bool // Genera encuentros salvajes de la Pirámide aleatoriamente por ronda

	// Centro Pokémon
	IgnoreEggsOnHeal       constants.Gen // Gen 4+: la enfermera no cura Huevos
	UnionDisableCheck      bool          // Omite comprobación de entrenadores esperando en Sala Unión
	FlagMoveUnionRoomCheck constants.FlagID // Flag para comprobar Sala Unión solo al curar (0 = sin asignar)

	// Revanchas de entrenadores
	RematchBadgeCount int // Medallas necesarias para habilitar revanchas (Match Call / VS Seeker)
}

// DefaultOverworldConfig devuelve la configuración de mundo exterior por defecto de PBH.
func DefaultOverworldConfig() OverworldConfig {
	return OverworldConfig{
		RunningIndoors:       constants.GenLatest,
		SlowMovementOnStairs: false,

		PoisonDamage:             constants.GenLatest,
		DoubleApproachWithOneMon: false,
		WhiteoutCutscene:         constants.GenLatest,
		DefogFieldMove:           false,
		RockClimbFieldMove:       false,
		ChooseFromPCAndParty:     true,

		PCHeal:        constants.GenLatest,
		PCReleaseItem: constants.GenLatest,

		BerryMutations:       false,
		BerryMutationChance:  25,
		BerryMoisture:        false,
		BerryAlwaysWaterable: false,
		BerryMulchUsage:      false,
		BerryWeeds:           false,
		BerryPests:           false,
		BerrySixStages:       false,
		BerryGrowthRate:      constants.Gen3,
		BerryYieldRate:       constants.Gen3,
		BerryDrainRate:       Gen6ORAS,
		BerryImmortal:        false,

		FollowersEnabled:        false,
		FollowersWeatherForms:   false,
		FollowersCopyWildPkmn:   false,
		FlagFollowersDisabled:   0,
		FollowersScriptMovement: true,
		FollowersAllowedSpecies: 0,
		FollowersAllowedMetLvl:  0,
		FollowersAllowedMetLoc:  0,

		SynchronizeNature: constants.GenLatest,
		SuperLuck:         constants.GenLatest,
		Infiltrator:       constants.GenLatest,
		Harvest:           constants.GenLatest,
		LightningRod:      constants.GenLatest,
		StormDrain:        constants.GenLatest,
		FlashFire:         constants.GenLatest,

		TimesOfDay:               constants.GenLatest,
		UseFakeRTC:               false,
		AlteredTimeRatio:         constants.GenLatest,
		TimeOfDayEncounters:      false,
		TimeOfDayDisableFallback: false,
		TimeOfDayFallback:        constants.TimeMorning,

		FlagPauseTime:    0,
		FlagNoEncounter:  0,
		FlagNoTrainerSee: 0,
		FlagPokeRider:    0,

		BattlePyramidRandomEncounters: false,

		IgnoreEggsOnHeal:       constants.GenLatest,
		UnionDisableCheck:      false,
		FlagMoveUnionRoomCheck: 0,

		RematchBadgeCount: 5,
	}
}