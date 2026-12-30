// PBH Ref: src/debug.c, include/debug.h, src/data/debug_trainers.party, src/field_weather.c:1149-1175
// Utilidades no visuales de depuración y pruebas rescatadas de debug.c/debug.h ([mixto-grafico]):
// entrenadores de debug (Player y Debugger), contexto de combate de debug sin globales mutables,
// nombres de climas (GetWeatherName) y acciones directas sobre el equipo (curar, limpiar, amistad,
// Pokérus y nombres de habilidades). Se descartan las ventanas, menús y tareas gráficas GBA.
// --- cuidado revisar por ser implementacion de IA
package testutil

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/mon/storage"
)

// DebugBattleContext encapsula el estado que PBH guardaba en las globales gIsDebugBattle y gDebugAIFlags
// (include/debug.h:12-13) para enlazar con catalog.TrainerLookupContext.
type DebugBattleContext struct {
	IsDebugBattle bool
	DebugAIFlags  constants.AIFlag
	AITrainer     *model.Trainer
}

// NewDebugBattleContext crea un contexto de combate de debug listo para usar con GetDebugAITrainer().
func NewDebugBattleContext() DebugBattleContext {
	tr := GetDebugAITrainer()
	return DebugBattleContext{
		IsDebugBattle: true,
		DebugAIFlags:  tr.AIFlags,
		AITrainer:     tr,
	}
}

// ToTrainerLookupContext convierte el contexto de debug al contrato de catalog/trainers.go.
func (d DebugBattleContext) ToTrainerLookupContext() catalog.TrainerLookupContext {
	if !d.IsDebugBattle {
		return catalog.TrainerLookupContext{}
	}
	return catalog.TrainerLookupContext{
		DebugTrainer: d.AITrainer,
	}
}

func packAll31IVs() uint32 {
	// 6 stats * 5 bits = 30 bits a 31 (PBH: TRAINER_PARTY_IVS(31,31,31,31,31,31)).
	return (31 << 0) | (31 << 5) | (31 << 10) | (31 << 15) | (31 << 20) | (31 << 25)
}

// DebugPlayerTrainer devuelve el entrenador DEBUG_TRAINER_PLAYER de src/data/debug_trainers.party.
func DebugPlayerTrainer() *model.Trainer {
	return &model.Trainer{
		TrainerName:    "Player",
		TrainerClass:   constants.TrainerClassPkmnTrainer1,
		TrainerPic:     constants.TrainerPicFrontBrendan,
		Gender:         constants.TrainerGenderMale,
		EncounterMusic: constants.TrainerEncounterMusicMale,
		BattleType:     model.TrainerBattleTypeSingles,
		PartySize:      1,
		Party: []model.TrainerMon{
			{
				Nickname: "Buffie",
				Species:  constants.SpeciesWobbuffet,
				Nature:   constants.NatureBrave,
				Level:    100,
				IV:       packAll31IVs(),
				EV:       [constants.NumStats]uint8{0, 252, 252, 0, 6, 0},
				Moves: [constants.MaxMonMoves]constants.Move{
					constants.MoveEarthquake,
					constants.MoveFlamethrower,
					constants.MoveCelebrate,
					constants.MoveCelebrate,
				},
			},
		},
	}
}

// GetDebugAITrainer devuelve el entrenador DEBUG_TRAINER_AI de src/data/debug_trainers.party
// (PBH: GetDebugAiTrainer en src/debug.c:4919-4922).
func GetDebugAITrainer() *model.Trainer {
	iv31 := packAll31IVs()
	return &model.Trainer{
		TrainerName:    "Debugger",
		AIFlags:        constants.AIFlagBasicTrainer,
		TrainerClass:   constants.TrainerClassRival,
		TrainerPic:     constants.TrainerPicFrontSteven,
		Gender:         constants.TrainerGenderMale,
		EncounterMusic: constants.TrainerEncounterMusicMale,
		BattleType:     model.TrainerBattleTypeSingles,
		PartySize:      3,
		Party: []model.TrainerMon{
			{
				Species: constants.SpeciesMetang,
				Nature:  constants.NatureBrave,
				Level:   42,
				IV:      iv31,
				EV:      [constants.NumStats]uint8{0, 252, 252, 0, 6, 0},
				Moves: [constants.MaxMonMoves]constants.Move{
					constants.MoveLightScreen,
					constants.MovePsychic,
					constants.MoveReflect,
					constants.MoveMetalClaw,
				},
			},
			{
				Species: constants.SpeciesSkarmory,
				Nature:  constants.NatureImpish,
				Level:   43,
				IV:      iv31,
				EV:      [constants.NumStats]uint8{252, 0, 0, 0, 6, 252},
				Moves: [constants.MaxMonMoves]constants.Move{
					constants.MoveToxic,
					constants.MoveAerialAce,
					constants.MoveProtect,
					constants.MoveSteelWing,
				},
			},
			{
				Species: constants.SpeciesAggron,
				Nature:  constants.NatureAdamant,
				Level:   44,
				IV:      iv31,
				EV:      [constants.NumStats]uint8{0, 252, 0, 0, 252, 6},
				Moves: [constants.MaxMonMoves]constants.Move{
					constants.MoveThunder,
					constants.MoveProtect,
					constants.MoveSolarBeam,
					constants.MoveDragonClaw,
				},
			},
		},
	}
}

// Nombres exactos de clima (PBH: sWeatherNames en src/field_weather.c:1149-1177, declarado en include/debug.h).
var debugWeatherNames = map[constants.Weather]string{
	constants.WeatherNone:              "NONE",
	constants.WeatherSunnyClouds:       "SUNNY CLOUDS",
	constants.WeatherSunny:             "SUNNY",
	constants.WeatherRain:              "RAIN",
	constants.WeatherSnow:              "SNOW",
	constants.WeatherRainThunderstorm:  "RAIN THUNDERSTORM",
	constants.WeatherFogHorizontal:     "FOG HORIZONTAL",
	constants.WeatherVolcanicAsh:       "VOLCANIC ASH",
	constants.WeatherSandstorm:         "SANDSTORM",
	constants.WeatherFogDiagonal:       "FOG DIAGONAL",
	constants.WeatherUnderwater:        "UNDERWATER",
	constants.WeatherShade:             "SHADE",
	constants.WeatherDrought:           "DROUGHT",
	constants.WeatherDownpour:          "DOWNPOUR",
	constants.WeatherUnderwaterBubbles: "UNDERWATER BUBBLES",
	constants.WeatherAbnormal:          "ABNORMAL(NOT WORKING)",
	constants.WeatherRoute119Cycle:     "ROUTE119 CYCLE",
	constants.WeatherRoute123Cycle:     "ROUTE123 CYCLE",
	constants.WeatherFog:               "FOG",
}

// GetWeatherName devuelve el nombre de depuración del clima o "NOT DEFINED!!!"
// (PBH: GetWeatherName en src/field_weather.c:1172-1177, declarado en include/debug.h:6).
func GetWeatherName(weather constants.Weather) string {
	if name, ok := debugWeatherNames[weather]; ok {
		return name
	}
	return "NOT DEFINED!!!"
}

// DebugHealParty restaura PS, PP y estado de todo el equipo (PBH: DebugAction_Party_HealParty).
func DebugHealParty(party *storage.Party, snap *catalog.CatalogSnapshot) {
	if party == nil {
		return
	}
	for i := 0; i < constants.PartySize; i++ {
		mon := &party.Mons[i]
		if !mon.Box.HasSpecies || mon.Box.IsEgg {
			continue
		}
		mon.HP = mon.MaxHP
		mon.Status = constants.Status1None
		mon.Box.HPLost = 0
		if snap != nil {
			for slot := 0; slot < constants.MaxMonMoves; slot++ {
				mv := mon.Box.Moves[slot]
				if mv != constants.MoveNone {
					basePP := snap.GetMoveInfo(mv).PP
					bonus := (mon.Box.PPBonuses >> (uint(slot) * 2)) & 0x3
					mon.Box.PP[slot] = basePP + (basePP*bonus)/5
				}
			}
		}
	}
}

// DebugClearParty vacía el equipo completo (PBH: DebugAction_Party_ClearParty).
func DebugClearParty(party *storage.Party) {
	if party == nil {
		return
	}
	party.Zero()
}

// DebugSetPartyFriendship fija la amistad (0..255) del Pokémon en partyIdx
// (PBH: DebugNative_Party_SetFriendship en src/debug.c:4770-4777).
func DebugSetPartyFriendship(party *storage.Party, partyIdx uint8, friendship uint8) bool {
	if party == nil || int(partyIdx) >= constants.PartySize || !party.Mons[partyIdx].Box.HasSpecies {
		return false
	}
	party.Mons[partyIdx].Box.Friendship = friendship
	return true
}

// DebugSetPartyPokerus fija la cepa (0..15) y días restantes (0..15) de Pokérus
// (PBH: DebugNative_Party_SetPokerus en src/debug.c:4869-4876).
func DebugSetPartyPokerus(party *storage.Party, partyIdx uint8, strain, daysLeft uint8) bool {
	if party == nil || int(partyIdx) >= constants.PartySize || !party.Mons[partyIdx].Box.HasSpecies {
		return false
	}
	party.Mons[partyIdx].Box.Pokerus = ((strain & 0x0F) << 4) | (daysLeft & 0x0F)
	return true
}

// DebugClearPartyPokerus limpia el Pokérus de todo el equipo (PBH: DebugAction_Party_ClearPokerus).
func DebugClearPartyPokerus(party *storage.Party) {
	if party == nil {
		return
	}
	for i := 0; i < constants.PartySize; i++ {
		if party.Mons[i].Box.HasSpecies {
			party.Mons[i].Box.Pokerus = 0
		}
	}
}

// DebugGetAbilityNames devuelve los nombres de las 3 ranuras de habilidad de la especie del slot
// (PBH: DebugNative_GetAbilityNames en src/debug.c:4713-4719).
func DebugGetAbilityNames(party *storage.Party, snap *catalog.CatalogSnapshot, partyIdx uint8) [constants.NumAbilitySlots]string {
	var out [constants.NumAbilitySlots]string
	if party == nil || snap == nil || int(partyIdx) >= constants.PartySize || !party.Mons[partyIdx].Box.HasSpecies {
		return out
	}
	sp := snap.Species[party.Mons[partyIdx].Box.Species]
	for slot := 0; slot < constants.NumAbilitySlots; slot++ {
		ab := sp.Abilities[slot]
		if info, ok := snap.Abilities[ab]; ok {
			out[slot] = info.Name
		}
	}
	return out
}
