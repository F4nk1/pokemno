// PBH Ref: src/follower_helper.c, include/follower_helper.h, include/constants/songs.h (rescate IDs de música)
package movement

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/world/mapgrid"
)

// Constantes de música rescatadas de PBH include/constants/songs.h para reglas de follower_helper.c.
const (
	MusPokeMart        uint16 = 404
	MusVictoryRoad     uint16 = 429
	MusSailing         uint16 = 431
	MusMtPyre          uint16 = 432
	MusAbnormalWeather uint16 = 443
)

// FollowerEmotion clasifica el estado anímico del Pokémon acompañante (PBH: enum FollowerEmotion).
type FollowerEmotion uint8

const (
	FollowerEmotionHappy FollowerEmotion = iota
	FollowerEmotionNeutral
	FollowerEmotionSad
	FollowerEmotionUpset
	FollowerEmotionAngry
	FollowerEmotionPensive
	FollowerEmotionLove
	FollowerEmotionSurprise
	FollowerEmotionCurious
	FollowerEmotionMusic
	FollowerEmotionPoisoned
	FollowerEmotionLength
)

// MessageConditionType identifica el tipo de predicado en FollowerCondition (PBH: enum MessageCondition).
type MessageConditionType uint8

const (
	MsgCondNone MessageConditionType = iota
	MsgCondSpecies
	MsgCondType
	MsgCondStatus
	MsgCondMapSec
	MsgCondMap
	MsgCondOnMB
	MsgCondWeather
	MsgCondMusic
	MsgCondTimeOfDay
	MsgCondNearMB
)

// ConditionalMessageID identifica cada una de las 31 reglas condicionales de PBH (PBH: enum ConditionalMessage).
type ConditionalMessageID uint8

const (
	CondMsgCelebi ConditionalMessageID = iota
	CondMsgFire
	CondMsgEverGrande
	CondMsgRoute112
	CondMsgDayCare
	CondMsgMart
	CondMsgVictoryRoad
	CondMsgBikeShop
	CondMsgMachines
	CondMsgSailing
	CondMsgPuddle
	CondMsgSand
	CondMsgGrass
	CondMsgFootprints
	CondMsgElevator
	CondMsgIceRoom
	CondMsgRoute117
	CondMsgDragonGrowl
	CondMsgFear
	CondMsgFireRain
	CondMsgFrozen
	CondMsgSeaside
	CondMsgWaterfall
	CondMsgRain
	CondMsgReflection
	CondMsgLeaves
	CondMsgIce
	CondMsgBurn
	CondMsgDay
	CondMsgNight
	CondMsgAbnormalWeather
	CondMsgCount
)

// FollowerCondition representa una condición individual de un mensaje condicional (PBH: struct MsgCondition).
type FollowerCondition struct {
	Type      MessageConditionType
	Negate    bool
	Species   constants.SpeciesID
	Type1     constants.Type
	Type2     constants.Type
	Status    constants.Status1
	MapSec    constants.MapSection
	MapID     constants.MapID
	MB1       constants.MetatileBehavior
	MB2       constants.MetatileBehavior
	Distance  uint8
	Weather1  constants.Weather
	Weather2  constants.Weather
	Music     uint16
	TimeOfDay constants.TimeOfDay
}

// FollowerConditionalMessage define un mensaje condicional completo del acompañante (PBH: struct FollowerMsgInfoExtended).
type FollowerConditionalMessage struct {
	ID         ConditionalMessageID
	Texts      []string
	ScriptID   string
	Emotion    FollowerEmotion
	OrFlag     bool
	Conditions []FollowerCondition
}

// FollowerMessagePool describe el pool básico incondicional para cada emoción (PBH: struct FollowerMessagePool).
type FollowerMessagePool struct {
	Emotion  FollowerEmotion
	ScriptID string
	Count    uint8
}

// FollowerMessageContext provee el estado actual del Pokémon acompañante y del entorno para evaluar reglas.
type FollowerMessageContext struct {
	Species   constants.SpeciesID
	Type1     constants.Type
	Type2     constants.Type
	Status1   constants.Status1
	MapID     constants.MapID
	MapSec    constants.MapSection
	OnMB      constants.MetatileBehavior
	Weather   constants.Weather
	Music     uint16
	TimeOfDay constants.TimeOfDay
}

// FollowerMessageMatch contiene un mensaje condicional coincidente y su texto/dirección elegida.
type FollowerMessageMatch struct {
	ID            ConditionalMessageID
	Text          string
	ScriptID      string
	Emotion       FollowerEmotion
	NearDirection constants.Direction
}

func matchSpecies(sp constants.SpeciesID) FollowerCondition {
	return FollowerCondition{Type: MsgCondSpecies, Species: sp}
}

func matchNotSpecies(sp constants.SpeciesID) FollowerCondition {
	return FollowerCondition{Type: MsgCondSpecies, Negate: true, Species: sp}
}

func matchTypes(t1, t2 constants.Type) FollowerCondition {
	return FollowerCondition{Type: MsgCondType, Type1: t1, Type2: t2}
}

func matchNotTypes(t1, t2 constants.Type) FollowerCondition {
	return FollowerCondition{Type: MsgCondType, Negate: true, Type1: t1, Type2: t2}
}

func matchStatus(st constants.Status1) FollowerCondition {
	return FollowerCondition{Type: MsgCondStatus, Status: st}
}

func matchMapSec(ms constants.MapSection) FollowerCondition {
	return FollowerCondition{Type: MsgCondMapSec, MapSec: ms}
}

func matchMap(m constants.MapID) FollowerCondition {
	return FollowerCondition{Type: MsgCondMap, MapID: m}
}

func matchOnMB(mb1, mb2 constants.MetatileBehavior) FollowerCondition {
	return FollowerCondition{Type: MsgCondOnMB, MB1: mb1, MB2: mb2}
}

func matchWeather(w1, w2 constants.Weather) FollowerCondition {
	return FollowerCondition{Type: MsgCondWeather, Weather1: w1, Weather2: w2}
}

func matchMusic(mus uint16) FollowerCondition {
	return FollowerCondition{Type: MsgCondMusic, Music: mus}
}

func matchTimeOfDay(tod constants.TimeOfDay) FollowerCondition {
	return FollowerCondition{Type: MsgCondTimeOfDay, TimeOfDay: tod}
}

func matchNearMB(mb constants.MetatileBehavior, dist uint8) FollowerCondition {
	return FollowerCondition{Type: MsgCondNearMB, MB1: mb, Distance: dist}
}

var followerConditionalMessages = [CondMsgCount]FollowerConditionalMessage{
	CondMsgCelebi: {
		ID:       CondMsgCelebi,
		Texts:    []string{"{STR_VAR_1} bailó felizmente.", "{STR_VAR_1} bailó hermosamente."},
		ScriptID: "EventScript_FollowerDance",
		Emotion:  FollowerEmotionNeutral,
		Conditions: []FollowerCondition{
			matchSpecies(constants.SpeciesCelebi),
		},
	},
	CondMsgFire: {
		ID: CondMsgFire,
		Texts: []string{
			"{STR_VAR_1} emitió fuego y rugió.",
			"{STR_VAR_1} está produciendo fuego\ncon gran energía!",
			"{STR_VAR_1} escupió fuego!",
			"{STR_VAR_1} está respirando llamas\ncon gran energía!",
		},
		Emotion: FollowerEmotionNeutral,
		Conditions: []FollowerCondition{
			matchTypes(constants.TypeFire, constants.TypeFire),
		},
	},
	CondMsgEverGrande: {
		ID:       CondMsgEverGrande,
		Texts:    []string{"{STR_VAR_1} está mirando fijamente\nla LIGA POKéMON."},
		ScriptID: "EventScript_FollowerFaceUp",
		Emotion:  FollowerEmotionHappy,
		Conditions: []FollowerCondition{
			matchMap(constants.MapEverGrandeCity),
		},
	},
	CondMsgRoute112: {
		ID:      CondMsgRoute112,
		Texts:   []string{"Tu POKéMON está mirando fijamente\nla cima de la montaña."},
		Emotion: FollowerEmotionHappy,
		Conditions: []FollowerCondition{
			matchMap(constants.MapRoute112),
		},
	},
	CondMsgDayCare: {
		ID:       CondMsgDayCare,
		Texts:    []string{"Snif snif, ¡huele algo delicioso!"},
		ScriptID: "EventScript_FollowerNostalgia",
		Emotion:  FollowerEmotionNeutral,
		Conditions: []FollowerCondition{
			matchMap(constants.MapRoute117PokemonDayCare),
		},
	},
	CondMsgMart: {
		ID: CondMsgMart,
		Texts: []string{
			"Tu POKéMON está observando las\nestanterías inquieto.",
			"{STR_VAR_1} está mirando fijamente\nlas estanterías.",
		},
		ScriptID: "EventScript_FollowerLookAround",
		Emotion:  FollowerEmotionNeutral,
		Conditions: []FollowerCondition{
			matchMusic(MusPokeMart),
		},
	},
	CondMsgVictoryRoad: {
		ID:      CondMsgVictoryRoad,
		Texts:   []string{"{STR_VAR_1} fijó su mirada intensamente!"},
		Emotion: FollowerEmotionPensive,
		Conditions: []FollowerCondition{
			matchMusic(MusVictoryRoad),
		},
	},
	CondMsgBikeShop: {
		ID:      CondMsgBikeShop,
		Texts:   []string{"{STR_VAR_1} parece muy interesado en\nlas bicicletas."},
		Emotion: FollowerEmotionPensive,
		Conditions: []FollowerCondition{
			matchMap(constants.MapMauvilleCityBikeShop),
		},
	},
	CondMsgMachines: {
		ID: CondMsgMachines,
		Texts: []string{
			"{STR_VAR_1} parece querer tocar\nlas máquinas!",
			"{STR_VAR_1} está escuchando el\nsonido de las máquinas.",
		},
		Emotion: FollowerEmotionMusic,
		OrFlag:  true,
		Conditions: []FollowerCondition{
			matchMap(constants.MapNewMauvilleInside),
			matchMap(constants.MapSlateportCitySternsShipyard1F),
			matchMap(constants.MapSlateportCitySternsShipyard2F),
		},
	},
	CondMsgSailing: {
		ID: CondMsgSailing,
		Texts: []string{
			"{STR_VAR_1} se balancea con\nel barco!",
			"{STR_VAR_1} baila junto con\nel vaivén del barco.",
			"{STR_VAR_1} no quiere bajarse\naún del barco!",
		},
		ScriptID: "EventScript_FollowerLookAround",
		Emotion:  FollowerEmotionMusic,
		Conditions: []FollowerCondition{
			matchMusic(MusSailing),
		},
	},
	CondMsgPuddle: {
		ID:       CondMsgPuddle,
		Texts:    []string{"¡WOW! ¡Tu POKéMON te salpicó con\nagua!"},
		ScriptID: "EventScript_FollowerHopping",
		Emotion:  FollowerEmotionMusic,
		Conditions: []FollowerCondition{
			matchOnMB(constants.MBShallowWater, constants.MBPuddle),
		},
	},
	CondMsgSand: {
		ID:      CondMsgSand,
		Texts:   []string{"¡Tu POKéMON está soplando arena\nal aire!"},
		Emotion: FollowerEmotionMusic,
		Conditions: []FollowerCondition{
			matchOnMB(constants.MBSand, constants.MBDeepSand),
		},
	},
	CondMsgGrass: {
		ID:      CondMsgGrass,
		Texts:   []string{"{STR_VAR_1} está jugando,\narrancando trozos de hierba."},
		Emotion: FollowerEmotionMusic,
		Conditions: []FollowerCondition{
			matchOnMB(constants.MBTallGrass, constants.MBLongGrass),
		},
	},
	CondMsgFootprints: {
		ID:      CondMsgFootprints,
		Texts:   []string{"¡Tu POKéMON mira felizmente\ntus huellas!"},
		Emotion: FollowerEmotionMusic,
		Conditions: []FollowerCondition{
			matchOnMB(constants.MBSand, constants.MBFootprints),
		},
	},
	CondMsgElevator: {
		ID: CondMsgElevator,
		Texts: []string{
			"{STR_VAR_1} se siente nervioso y un\npoco encerrado.",
			"¡{STR_VAR_1} actúa con cuidado\nen el lugar reducido!",
		},
		Emotion: FollowerEmotionSurprise,
		Conditions: []FollowerCondition{
			matchMap(constants.MapLilycoveCityDepartmentStoreElevator),
		},
	},
	CondMsgIceRoom: {
		ID: CondMsgIceRoom,
		Texts: []string{
			"¡De repente sopló un viento frío!",
			"¡Tu POKéMON casi resbala y se cae!",
			"Tu POKéMON parece sorprendido al tocar el hielo.",
		},
		Emotion: FollowerEmotionSurprise,
		Conditions: []FollowerCondition{
			matchMap(constants.MapShoalCaveLowTideIceRoom),
		},
	},
	CondMsgRoute117: {
		ID:      CondMsgRoute117,
		Texts:   []string{"¡Tu POKéMON tiene un pétalo de\nflor en la cara!"},
		Emotion: FollowerEmotionSurprise,
		Conditions: []FollowerCondition{
			matchMap(constants.MapRoute117),
		},
	},
	CondMsgDragonGrowl: {
		ID:      CondMsgDragonGrowl,
		Texts:   []string{"{STR_VAR_1} está gruñendo suavemente."},
		Emotion: FollowerEmotionUpset,
		Conditions: []FollowerCondition{
			matchTypes(constants.TypeDragon, constants.TypeDragon),
			matchMapSec(constants.MapSecSkyPillar),
		},
	},
	CondMsgFear: {
		ID: CondMsgFear,
		Texts: []string{
			"{STR_VAR_1} está temblando de miedo.",
			"{STR_VAR_1} parece estar algo triste…",
		},
		Emotion: FollowerEmotionUpset,
		Conditions: []FollowerCondition{
			matchNotTypes(constants.TypeGhost, constants.TypeGhost),
			matchMapSec(constants.MapSecMtPyre),
			matchMusic(MusMtPyre),
		},
	},
	CondMsgFireRain: {
		ID:      CondMsgFireRain,
		Texts:   []string{"{STR_VAR_1} se está refugiando en la\nhierba de la lluvia."},
		Emotion: FollowerEmotionUpset,
		Conditions: []FollowerCondition{
			matchTypes(constants.TypeFire, constants.TypeFire),
			matchWeather(constants.WeatherRain, constants.WeatherRainThunderstorm),
		},
	},
	CondMsgFrozen: {
		ID:      CondMsgFrozen,
		Texts:   []string{"{STR_VAR_1} parece tener mucho frío."},
		Emotion: FollowerEmotionUpset,
		Conditions: []FollowerCondition{
			matchStatus(constants.Status1Freeze),
		},
	},
	CondMsgSeaside: {
		ID: CondMsgSeaside,
		Texts: []string{
			"{STR_VAR_1} está mirando el mar.",
			"¡Tu POKéMON está mirando fijamente el mar!",
			"{STR_VAR_1} está contemplando el\nmar agitado.",
		},
		ScriptID: "EventScript_FollowerFaceResult",
		Emotion:  FollowerEmotionMusic,
		Conditions: []FollowerCondition{
			matchNearMB(constants.MBOceanWater, 5),
		},
	},
	CondMsgWaterfall: {
		ID:       CondMsgWaterfall,
		Texts:    []string{"{STR_VAR_1} está escuchando el\nsonido de la cascada."},
		ScriptID: "EventScript_FollowerFaceResult",
		Emotion:  FollowerEmotionMusic,
		Conditions: []FollowerCondition{
			matchNearMB(constants.MBWaterfall, 5),
		},
	},
	CondMsgRain: {
		ID:      CondMsgRain,
		Texts:   []string{"{STR_VAR_1} parece estar feliz con\nla lluvia."},
		Emotion: FollowerEmotionMusic,
		Conditions: []FollowerCondition{
			matchNotTypes(constants.TypeFire, constants.TypeFire),
			matchWeather(constants.WeatherRain, constants.WeatherRainThunderstorm),
		},
	},
	CondMsgReflection: {
		ID:       CondMsgReflection,
		Texts:    []string{"{STR_VAR_1} está mirando su\nreflejo en el agua."},
		ScriptID: "EventScript_FollowerFaceResult",
		Emotion:  FollowerEmotionPensive,
		Conditions: []FollowerCondition{
			matchNearMB(constants.MBPondWater, 1),
		},
	},
	CondMsgLeaves: {
		ID:      CondMsgLeaves,
		Texts:   []string{"{STR_VAR_1} parece relajarse al\nescuchar el susurro de las hojas…"},
		Emotion: FollowerEmotionPensive,
		Conditions: []FollowerCondition{
			matchMapSec(constants.MapSecPetalburgWoods),
		},
	},
	CondMsgIce: {
		ID: CondMsgIce,
		Texts: []string{
			"Tu POKéMON parece sorprendido al tocar el hielo.",
			"{STR_VAR_1} está mordiendo el hielo.",
			"{STR_VAR_1} está tocando el hielo.",
		},
		ScriptID: "EventScript_FollowerFaceResult",
		Emotion:  FollowerEmotionPensive,
		Conditions: []FollowerCondition{
			matchNearMB(constants.MBIce, 1),
		},
	},
	CondMsgBurn: {
		ID:      CondMsgBurn,
		Texts:   []string{"¡La quemadura de {STR_VAR_1} parece dolorosa!"},
		Emotion: FollowerEmotionSad,
		Conditions: []FollowerCondition{
			matchStatus(constants.Status1Burn),
		},
	},
	CondMsgDay: {
		ID: CondMsgDay,
		Texts: []string{
			"{STR_VAR_1} está feliz de ver lo que\nhay afuera.",
			"{STR_VAR_1} está mirando al\ncielo.",
		},
		Emotion: FollowerEmotionMusic,
		Conditions: []FollowerCondition{
			matchTimeOfDay(constants.TimeDay),
		},
	},
	CondMsgNight: {
		ID: CondMsgNight,
		Texts: []string{
			"¡Tu POKéMON está mirando fascinado\nel cielo nocturno!",
			"¡Tu POKéMON está mirando feliz\nel hermoso cielo estrellado!",
		},
		Emotion: FollowerEmotionMusic,
		Conditions: []FollowerCondition{
			matchTimeOfDay(constants.TimeNight),
		},
	},
	CondMsgAbnormalWeather: {
		ID:      CondMsgAbnormalWeather,
		Texts:   []string{"{STR_VAR_1} está perturbado por el\nclima anormal!"},
		Emotion: FollowerEmotionSurprise,
		Conditions: []FollowerCondition{
			matchMusic(MusAbnormalWeather),
			matchNotSpecies(constants.SpeciesKyogre),
			matchNotSpecies(constants.SpeciesGroudon),
			matchNotSpecies(constants.SpeciesRayquaza),
		},
	},
}

var followerBasicMessages = [FollowerEmotionLength]FollowerMessagePool{
	FollowerEmotionHappy:    {Emotion: FollowerEmotionHappy, ScriptID: "EventScript_FollowerGeneric", Count: constants.FollowerHappyMessageCount},
	FollowerEmotionNeutral:  {Emotion: FollowerEmotionNeutral, ScriptID: "EventScript_FollowerGeneric", Count: constants.FollowerNeutralMessageCount},
	FollowerEmotionSad:      {Emotion: FollowerEmotionSad, ScriptID: "EventScript_FollowerGeneric", Count: constants.FollowerSadMessageCount},
	FollowerEmotionUpset:    {Emotion: FollowerEmotionUpset, ScriptID: "EventScript_FollowerGeneric", Count: constants.FollowerUpsetMessageCount},
	FollowerEmotionAngry:    {Emotion: FollowerEmotionAngry, ScriptID: "EventScript_FollowerGeneric", Count: constants.FollowerAngryMessageCount},
	FollowerEmotionPensive:  {Emotion: FollowerEmotionPensive, ScriptID: "EventScript_FollowerGeneric", Count: constants.FollowerPensiveMessageCount},
	FollowerEmotionLove:     {Emotion: FollowerEmotionLove, ScriptID: "EventScript_FollowerGeneric", Count: constants.FollowerLoveMessageCount},
	FollowerEmotionSurprise: {Emotion: FollowerEmotionSurprise, ScriptID: "EventScript_FollowerGeneric", Count: constants.FollowerSurpriseMessageCount},
	FollowerEmotionCurious:  {Emotion: FollowerEmotionCurious, ScriptID: "EventScript_FollowerGeneric", Count: constants.FollowerCuriousMessageCount},
	FollowerEmotionMusic:    {Emotion: FollowerEmotionMusic, ScriptID: "EventScript_FollowerGeneric", Count: constants.FollowerMusicMessageCount},
	FollowerEmotionPoisoned: {Emotion: FollowerEmotionPoisoned, ScriptID: "EventScript_FollowerGeneric", Count: constants.FollowerPoisonedMessageCount},
}

// FollowerConditionalMessages devuelve una copia de las 31 reglas condicionales (PBH: gFollowerConditionalMessages).
func FollowerConditionalMessages() [CondMsgCount]FollowerConditionalMessage {
	return followerConditionalMessages
}

// FollowerBasicMessagePools devuelve una copia de la tabla de pools básicos (PBH: gFollowerBasicMessages).
func FollowerBasicMessagePools() [FollowerEmotionLength]FollowerMessagePool {
	return followerBasicMessages
}

func findNearMBDirection(mv *mapgrid.MapView, x, y int16, mb constants.MetatileBehavior, distance uint8) (constants.Direction, bool) {
	if mv == nil || distance == 0 {
		return constants.DirNone, false
	}
	dirs := [4]constants.Direction{constants.DirSouth, constants.DirNorth, constants.DirWest, constants.DirEast}
	for d := int16(1); d <= int16(distance); d++ {
		for _, dir := range dirs {
			dx, dy := mapgrid.DirectionVector(dir)
			tx := int(x) + dx*int(d)
			ty := int(y) + dy*int(d)
			if mv.GetMetatileBehaviorAt(tx, ty) == mb {
				return dir, true
			}
		}
	}
	return constants.DirNone, false
}

// MatchesFollowerCondition evalúa una condición individual del acompañante.
func MatchesFollowerCondition(cond FollowerCondition, ctx FollowerMessageContext, mv *mapgrid.MapView, x, y int16) (bool, constants.Direction) {
	switch cond.Type {
	case MsgCondNone:
		return true, constants.DirNone
	case MsgCondSpecies:
		eq := ctx.Species == cond.Species
		if cond.Negate {
			return !eq, constants.DirNone
		}
		return eq, constants.DirNone
	case MsgCondType:
		hasType := ctx.Type1 == cond.Type1 || ctx.Type2 == cond.Type1 || ctx.Type1 == cond.Type2 || ctx.Type2 == cond.Type2
		if cond.Negate {
			return !hasType, constants.DirNone
		}
		return hasType, constants.DirNone
	case MsgCondStatus:
		return (ctx.Status1 & cond.Status) != 0, constants.DirNone
	case MsgCondMapSec:
		return ctx.MapSec == cond.MapSec, constants.DirNone
	case MsgCondMap:
		return ctx.MapID == cond.MapID, constants.DirNone
	case MsgCondOnMB:
		return ctx.OnMB == cond.MB1 || ctx.OnMB == cond.MB2, constants.DirNone
	case MsgCondWeather:
		return ctx.Weather == cond.Weather1 || ctx.Weather == cond.Weather2, constants.DirNone
	case MsgCondMusic:
		return ctx.Music == cond.Music, constants.DirNone
	case MsgCondTimeOfDay:
		return ctx.TimeOfDay == cond.TimeOfDay, constants.DirNone
	case MsgCondNearMB:
		dir, ok := findNearMBDirection(mv, x, y, cond.MB1, cond.Distance)
		return ok, dir
	default:
		return false, constants.DirNone
	}
}

// MatchesConditionalMessage evalúa si todas (o cualquiera si OrFlag) las condiciones de msg se cumplen.
func MatchesConditionalMessage(msg FollowerConditionalMessage, ctx FollowerMessageContext, mv *mapgrid.MapView, x, y int16) (bool, constants.Direction) {
	if len(msg.Conditions) == 0 {
		return false, constants.DirNone
	}
	nearDir := constants.DirNone
	if msg.OrFlag {
		for _, cond := range msg.Conditions {
			if ok, dir := MatchesFollowerCondition(cond, ctx, mv, x, y); ok {
				if dir != constants.DirNone {
					nearDir = dir
				}
				return true, nearDir
			}
		}
		return false, constants.DirNone
	}

	for _, cond := range msg.Conditions {
		ok, dir := MatchesFollowerCondition(cond, ctx, mv, x, y)
		if !ok {
			return false, constants.DirNone
		}
		if dir != constants.DirNone {
			nearDir = dir
		}
	}
	return true, nearDir
}

// EvaluateFollowerConditionalMessages devuelve todas las reglas condicionales que aplican al estado actual.
func EvaluateFollowerConditionalMessages(ctx FollowerMessageContext, mv *mapgrid.MapView, x, y int16) []FollowerMessageMatch {
	var out []FollowerMessageMatch
	for _, msg := range followerConditionalMessages {
		if ok, nearDir := MatchesConditionalMessage(msg, ctx, mv, x, y); ok {
			text := ""
			if len(msg.Texts) > 0 {
				text = msg.Texts[0]
			}
			out = append(out, FollowerMessageMatch{
				ID:            msg.ID,
				Text:          text,
				ScriptID:      msg.ScriptID,
				Emotion:       msg.Emotion,
				NearDirection: nearDir,
			})
		}
	}
	return out
}

// SelectFollowerConditionalMessage elige determinísticamente (usando r si no es nil) un mensaje y variante
// entre las reglas coincidentes.
func SelectFollowerConditionalMessage(ctx FollowerMessageContext, mv *mapgrid.MapView, x, y int16, r *rng.RNG) (FollowerMessageMatch, bool) {
	var matching []FollowerMessageMatch
	var matchingIDs []ConditionalMessageID
	for _, msg := range followerConditionalMessages {
		if ok, nearDir := MatchesConditionalMessage(msg, ctx, mv, x, y); ok {
			matchingIDs = append(matchingIDs, msg.ID)
			matching = append(matching, FollowerMessageMatch{
				ID:            msg.ID,
				ScriptID:      msg.ScriptID,
				Emotion:       msg.Emotion,
				NearDirection: nearDir,
			})
		}
	}
	if len(matching) == 0 {
		return FollowerMessageMatch{}, false
	}

	idx := 0
	if r != nil && len(matching) > 1 {
		idx = int(r.Random()) % len(matching)
	}
	chosen := matching[idx]
	texts := followerConditionalMessages[matchingIDs[idx]].Texts
	if len(texts) > 0 {
		tIdx := 0
		if r != nil && len(texts) > 1 {
			tIdx = int(r.Random()) % len(texts)
		}
		chosen.Text = texts[tIdx]
	}
	return chosen, true
}
