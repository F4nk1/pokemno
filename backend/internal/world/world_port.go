// PBH Ref: include/overworld.h, src/battle_setup.c:892-957, src/clock.c, include/battle_tv.h, data/specials.inc
// Adaptador integrador de P08 que implementa battle/state.WorldPort y conecta todos los subsistemas
// (world/*, scriptvm, social/*, minigames) sin ciclos de dependencia.
package world

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/engine"
	bstate "github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/economy/bag"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/minigames"
	"github.com/F4nk1/pokemno/backend/internal/mon/breeding"
	"github.com/F4nk1/pokemno/backend/internal/mon/pokedex"
	"github.com/F4nk1/pokemno/backend/internal/mon/storage"
	"github.com/F4nk1/pokemno/backend/internal/scriptvm"
	"github.com/F4nk1/pokemno/backend/internal/social/events"
	"github.com/F4nk1/pokemno/backend/internal/world/clock"
	"github.com/F4nk1/pokemno/backend/internal/world/encounter"
	"github.com/F4nk1/pokemno/backend/internal/world/farming"
	"github.com/F4nk1/pokemno/backend/internal/world/mapgrid"
	"github.com/F4nk1/pokemno/backend/internal/world/movement"
	"github.com/F4nk1/pokemno/backend/internal/world/secretbase"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

// WorldSession reúne los subsistemas de overworld, scripts, social y minijuegos de un jugador
// e implementa battle/state.WorldPort como puente autoritativo P08 -> P07.
type WorldSession struct {
	Snapshot   *catalog.CatalogSnapshot
	RNG        *rng.RNG
	Profile    state.PlayerProfilePort
	OwCfg      config.OverworldConfig
	BattleCfg  config.BattleConfig
	ItemCfg    config.ItemConfig
	PokemonCfg config.PokemonConfig
	CapsCfg    config.CapsConfig
	GameLang   constants.Language

	// Capa 1-4: Mundo y simulación
	State       *state.WorldState
	Clock       *clock.ClockState
	Movement    *movement.WorldMovement
	Berries     *farming.BerryFarmState
	Apricorns   *farming.ApricornFarmState
	SecretBases *secretbase.SecretBaseManager
	Wild        *encounter.WildEncounterEngine
	Safari      *encounter.SafariZoneState

	// Inventario y Pokémon
	Bag     *bag.Bag
	BagCtx  bag.BagContext
	Party   *storage.Party
	Storage *storage.PokemonStorage
	Pokedex *pokedex.State
	Daycare *breeding.DayCare
	Coins   uint16

	// Capa 6: Social y Minijuegos
	Social           *events.SocialSession
	MiningPlaces     *minigames.MiningPlacesState
	BerryCrushRec    minigames.BerryCrushRecords
	BerryPickRec     minigames.BerryPickingRecords
	PokeJumpRec      minigames.PokemonJumpRecords
	UnionRoomActive  bool
	ActiveBattle     *engine.Engine
	LinkOpponentName string
	LinkOpponentLang constants.Language
}

// Verificación en tiempo de compilación: WorldSession implementa battle/state.WorldPort.
var _ bstate.WorldPort = (*WorldSession)(nil)

// NewWorldSession inicializa una sesión autoritativa de mundo completa con TimeEventHooks conectados.
func NewWorldSession(
	snap *catalog.CatalogSnapshot,
	r *rng.RNG,
	profile state.PlayerProfilePort,
	owCfg config.OverworldConfig,
	battleCfg config.BattleConfig,
	itemCfg config.ItemConfig,
	pokemonCfg config.PokemonConfig,
	capsCfg config.CapsConfig,
	gameLang constants.Language,
) *WorldSession {
	if gameLang == 0 {
		gameLang = constants.LanguageSpanish
	}
	ws := state.NewWorldState()
	sess := &WorldSession{
		Snapshot:     snap,
		RNG:          r,
		Profile:      profile,
		OwCfg:        owCfg,
		BattleCfg:    battleCfg,
		ItemCfg:      itemCfg,
		PokemonCfg:   pokemonCfg,
		CapsCfg:      capsCfg,
		GameLang:     gameLang,
		State:        ws,
		Clock:        clock.NewClockState(owCfg, nil),
		Berries:      farming.NewBerryFarmState(owCfg),
		Apricorns:    farming.NewApricornFarmState(nil),
		SecretBases:  secretbase.NewSecretBaseManager(),
		Wild:         encounter.NewWildEncounterEngine(owCfg, battleCfg, itemCfg),
		Safari:       encounter.NewSafariZoneState(),
		Bag:          &bag.Bag{},
		BagCtx:       bag.BagContext{Snap: snap, ItemCfg: itemCfg},
		Party:        &storage.Party{},
		Storage:      &storage.PokemonStorage{},
		Pokedex:      &pokedex.State{},
		Daycare:      &breeding.DayCare{},
		Social:       events.NewSocialSession(gameLang),
		MiningPlaces: minigames.NewMiningPlacesState(),
	}
	sess.Storage.Reset()
	return sess
}

// BuildTimeEventHooks construye los hooks diarios y por minuto de world/clock hacia farming y social/*.
func (s *WorldSession) BuildTimeEventHooks() state.TimeEventHooks {
	return state.TimeEventHooks{
		OnDailyDewfordTrend: func(days uint16) {
			if s.Social != nil && s.Social.Trends != nil {
				s.Social.Trends.UpdateDewfordTrendPerDay(days, s.RNG)
			}
		},
		OnDailyTVShows: func(days uint16) {
			if s.Social != nil && s.Social.TV != nil {
				var name string
				var tid uint32
				if s.Profile != nil {
					name = s.Profile.PlayerName()
					tid = s.Profile.TrainerID()
				}
				var outbreak *encounter.MassOutbreakState
				if s.Wild != nil {
					outbreak = &s.Wild.Outbreak
				}
				s.Social.TV.UpdateTVShowsPerDay(s.State, s.RNG, outbreak, days, name, tid, s.GameLang)
			}
		},
		OnDailyLotteryNumber: func(days uint16) {
			events.SetRandomLotteryNumber(s.State, s.RNG, days)
		},
		OnDailyApricornTrees: func() {
			if s.Apricorns != nil {
				s.Apricorns.DailyResetApricornTrees()
			}
		},
		OnMinuteBerryTrees: func(minutes int32) {
			if s.Berries != nil {
				s.Berries.BerryTreeTimeUpdate(s.Snapshot, minutes, s.RNG)
			}
		},
	}
}

// AttachBattle vincula un combate activo para enrutar los 5 callbacks Battle TV desde battle/engine.
func (s *WorldSession) AttachBattle(eng *engine.Engine, opponentName string, opponentLang constants.Language) {
	if s == nil {
		return
	}
	s.ActiveBattle = eng
	s.LinkOpponentName = opponentName
	s.LinkOpponentLang = opponentLang
	if s.Social != nil && s.Social.BattleTV != nil {
		s.Social.BattleTV.Reset()
	}
}

// DetachBattle desvincula el combate activo al finalizar.
func (s *WorldSession) DetachBattle() {
	if s == nil {
		return
	}
	s.ActiveBattle = nil
	s.LinkOpponentName = ""
	s.LinkOpponentLang = 0
}

// WireAllSpecials registra los specials M7 (social) y M8 (minijuegos: tragaperras, ruleta, minería)
// en un HandlerRegistry de scriptvm.
func (s *WorldSession) WireAllSpecials(reg *scriptvm.HandlerRegistry) {
	if s == nil || reg == nil {
		return
	}
	if s.Social != nil {
		events.RegisterSocialSpecials(reg, s.Social)
	}

	reg.RegisterSpecial(scriptvm.SpecialGetSlotMachineId, func(ctx *scriptvm.ScriptContext) uint16 {
		if ctx == nil || ctx.Env == nil || ctx.Env.World == nil {
			return 0
		}
		isService := false
		if s.Social != nil && s.Social.TV != nil {
			var curMap constants.MapID
			if ctx.Env.Movement != nil && ctx.Env.Movement.MapView != nil {
				curMap = ctx.Env.Movement.MapView.Header.MapID
			}
			isService = s.Social.TV.IsPokeNewsActive(constants.PokeNewsGameCorner, curMap, constants.LocalID(ctx.Env.World.SpecialVarLastTalked))
		}
		var trends *events.DewfordTrendState
		if s.Social != nil {
			trends = s.Social.Trends
		}
		return uint16(minigames.GetSlotMachineID(uint8(ctx.Env.World.SpecialVar0x8004), trends, isService))
	})

	reg.RegisterSpecial(scriptvm.SpecialGetRandomSlotMachineId, func(ctx *scriptvm.ScriptContext) uint16 {
		if ctx == nil || ctx.Env == nil || ctx.Env.RNG == nil {
			return 0
		}
		return ctx.Env.RNG.Random() % uint16(constants.NumSlotMachineIDs)
	})

	reg.RegisterNative(scriptvm.NativeIsMiningPlaceActive, func(ctx *scriptvm.ScriptContext) {
		if ctx == nil || ctx.Env == nil || ctx.Env.World == nil {
			return
		}
		idx := uint8(ctx.Env.World.SpecialVar0x8001)
		if s.MiningPlaces != nil && s.MiningPlaces.IsPlaceActive(idx) {
			ctx.Env.World.SpecialVarResult = 1
		} else {
			ctx.Env.World.SpecialVarResult = 0
		}
	})

	reg.RegisterNative(scriptvm.NativeDesactiveMiningPlace, func(ctx *scriptvm.ScriptContext) {
		if ctx == nil || ctx.Env == nil || ctx.Env.World == nil || s.MiningPlaces == nil {
			return
		}
		s.MiningPlaces.DepletePlace(uint8(ctx.Env.World.SpecialVar0x8001))
	})
}

// =========================================================================
// Implementación de battle/state.WorldPort
// =========================================================================

func (s *WorldSession) FlagGet(flag constants.FlagID) bool {
	return s != nil && s.State != nil && s.State.FlagGet(flag)
}

func (s *WorldSession) FlagSet(flag constants.FlagID) {
	if s != nil && s.State != nil {
		s.State.FlagSet(flag)
	}
}

func (s *WorldSession) FlagClear(flag constants.FlagID) {
	if s != nil && s.State != nil {
		s.State.FlagClear(flag)
	}
}

func (s *WorldSession) VarGet(varID constants.VarID) uint16 {
	if s == nil || s.State == nil {
		return 0
	}
	return s.State.VarGet(varID)
}

func (s *WorldSession) VarSet(varID constants.VarID, val uint16) {
	if s != nil && s.State != nil {
		s.State.VarSet(varID, val)
	}
}

func (s *WorldSession) TrainerFlagGet(trainerID constants.TrainerID) bool {
	return s != nil && s.State != nil && s.State.TrainerFlagGet(trainerID)
}

func (s *WorldSession) TrainerFlagSet(trainerID constants.TrainerID) {
	if s != nil && s.State != nil {
		s.State.TrainerFlagSet(trainerID)
	}
}

func (s *WorldSession) TrainerFlagClear(trainerID constants.TrainerID) {
	if s != nil && s.State != nil {
		s.State.TrainerFlagClear(trainerID)
	}
}

func (s *WorldSession) IncrementGameStat(stat constants.GameStat) {
	if s != nil && s.State != nil {
		s.State.IncrementGameStat(stat)
	}
}

func (s *WorldSession) GetGameStat(stat constants.GameStat) uint32 {
	if s == nil || s.State == nil {
		return 0
	}
	return s.State.GetGameStat(stat)
}

func (s *WorldSession) SetGameStat(stat constants.GameStat, value uint32) {
	if s != nil && s.State != nil {
		s.State.SetGameStat(stat, value)
	}
}

func (s *WorldSession) GetSavedWeather() constants.Weather {
	if s == nil || s.State == nil {
		return constants.WeatherNone
	}
	return s.State.GetSavedWeather()
}

// GetMapEnvironment determina el entorno de combate según el metatile y MapType actuales
// (PBH: BattleSetup_GetEnvironmentId en src/battle_setup.c:892-957).
func (s *WorldSession) GetMapEnvironment() constants.BattleEnvironments {
	if s == nil || s.Movement == nil || s.Movement.MapView == nil {
		return constants.BattleEnvironmentPlain
	}
	mv := s.Movement.MapView
	px, py := s.Movement.PlayerGetDestCoords()
	mb := mv.GetMetatileBehaviorAt(int(px), int(py))

	if mapgrid.MetatileBehaviorIsTallGrass(mb) {
		return constants.BattleEnvironmentGrass
	}
	if mapgrid.MetatileBehaviorIsLongGrass(mb) {
		return constants.BattleEnvironmentLongGrass
	}
	if mapgrid.MetatileBehaviorIsSandOrDeepSand(mb) {
		return constants.BattleEnvironmentSand
	}
	switch s.Movement.GetCurrentMapType() {
	case constants.MapTypeTown, constants.MapTypeCity, constants.MapTypeRoute:
		if mb == constants.MBPondWater {
			return constants.BattleEnvironmentPond
		}
		if mapgrid.MetatileBehaviorIsSurfableWaterOrUnderwater(mb) {
			return constants.BattleEnvironmentWater
		}
		return constants.BattleEnvironmentPlain
	case constants.MapTypeUnderground:
		if mapgrid.MetatileBehaviorIsIndoorEncounter(mb) {
			return constants.BattleEnvironmentBuilding
		}
		if mapgrid.MetatileBehaviorIsSurfableWaterOrUnderwater(mb) {
			return constants.BattleEnvironmentPond
		}
		return constants.BattleEnvironmentCave
	case constants.MapTypeIndoor, constants.MapTypeSecretBase:
		return constants.BattleEnvironmentBuilding
	case constants.MapTypeUnderwater:
		return constants.BattleEnvironmentUnderwater
	case constants.MapTypeOceanRoute:
		if mapgrid.MetatileBehaviorIsSurfableWaterOrUnderwater(mb) {
			return constants.BattleEnvironmentWater
		}
		return constants.BattleEnvironmentPlain
	default:
		return constants.BattleEnvironmentPlain
	}
}

func (s *WorldSession) CurrentLocation() (mapGroup, mapNum uint16) {
	if s == nil || s.Movement == nil || s.Movement.MapView == nil {
		return 0, 0
	}
	hdr := s.Movement.MapView.Header
	return uint16(hdr.Group), uint16(hdr.Num)
}

func (s *WorldSession) InUnionRoom() bool {
	return s != nil && s.UnionRoomActive
}

func (s *WorldSession) InSafariZone() bool {
	return s != nil && s.State != nil && s.State.FlagGet(constants.FlagSysSafariMode)
}

func (s *WorldSession) playerNameAndTID() (string, uint32) {
	if s != nil && s.Profile != nil {
		return s.Profile.PlayerName(), s.Profile.TrainerID()
	}
	return "", 0
}

func (s *WorldSession) OnBattleStringTV(stringID constants.StringID, _ constants.BattlerID) {
	if s == nil || s.Social == nil || s.Social.BattleTV == nil || s.ActiveBattle == nil {
		return
	}
	name, tid := s.playerNameAndTID()
	s.Social.BattleTV.SetDataBasedOnString(s.Snapshot, s.ActiveBattle, s.Social.TV, stringID, name, tid, s.GameLang)
}

func (s *WorldSession) OnBattleMoveTV(move constants.Move, _ constants.BattlerID) {
	if s == nil || s.Social == nil || s.Social.BattleTV == nil || s.ActiveBattle == nil || s.ActiveBattle.S == nil {
		return
	}
	s.Social.BattleTV.SetDataBasedOnMove(s.Snapshot, s.ActiveBattle.S, move, uint16(s.ActiveBattle.S.BattleWeather))
}

func (s *WorldSession) OnBattleAnimTV(animID uint8, _ constants.BattlerID) {
	if s == nil || s.Social == nil || s.Social.BattleTV == nil || s.ActiveBattle == nil || s.ActiveBattle.S == nil {
		return
	}
	s.Social.BattleTV.SetDataBasedOnAnimation(s.Snapshot, s.ActiveBattle.S, animID)
}

func (s *WorldSession) ClearExplosionFaintCause() {
	if s == nil || s.Social == nil || s.Social.BattleTV == nil || s.ActiveBattle == nil || s.ActiveBattle.S == nil {
		return
	}
	s.Social.BattleTV.ClearExplosionFaintCause(s.ActiveBattle.S)
}

func (s *WorldSession) TryPutLinkBattleTvShowOnAir() {
	if s == nil || s.Social == nil || s.Social.BattleTV == nil || s.ActiveBattle == nil || s.ActiveBattle.S == nil {
		return
	}
	name, tid := s.playerNameAndTID()
	oppLang := s.LinkOpponentLang
	if oppLang == 0 {
		oppLang = s.GameLang
	}
	s.Social.BattleTV.TryPutLinkBattleTvShowOnAir(
		s.ActiveBattle.S,
		s.Social.TV,
		s.LinkOpponentName,
		oppLang,
		name,
		tid,
		s.GameLang,
	)
}
