// PBH Ref: include/new_game.h, src/new_game.c, src/field_specials.c:4043-4047 (ResetFanClub)
// Inicialización completa y determinista de nueva partida (NewGameInitData), gestión de
// Trainer ID, opciones por defecto, reset de minijuegos/DexNav/ItemFlags y registro de specials P09.
// Nota de alcance FRLG: las ramas IS_FRLG (rivalName, Pallet Town, EventScript_ResetAllMapFlagsFrlg,
// ResetTrainerTowerResults) permanecen excluidas por regla [frlg-pendiente].
// --- cuidado revisar por ser implementacion de IA
package player

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/setup"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/economy/bag"
	"github.com/F4nk1/pokemno/backend/internal/minigames"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/mon/pokedex"
	"github.com/F4nk1/pokemno/backend/internal/mon/storage"
	"github.com/F4nk1/pokemno/backend/internal/scriptvm"
	"github.com/F4nk1/pokemno/backend/internal/social/events"
	"github.com/F4nk1/pokemno/backend/internal/social/lobby"
	"github.com/F4nk1/pokemno/backend/internal/social/tv"
	"github.com/F4nk1/pokemno/backend/internal/world"
	"github.com/F4nk1/pokemno/backend/internal/world/encounter"
	"github.com/F4nk1/pokemno/backend/internal/world/movement"
	"github.com/F4nk1/pokemno/backend/internal/world/secretbase"
	wstate "github.com/F4nk1/pokemno/backend/internal/world/state"
)

const (
	// NewGameStartingMoney es el saldo inicial al comenzar una nueva partida (PBH: src/new_game.c:191).
	NewGameStartingMoney uint32 = 3000

	// NewGameMiningPlacesMask inicializa todos los puntos de minería subterránea como activos
	// (PBH: gSaveBlock2Ptr->miningPlaces = 0xFFFFFFFF en src/new_game.c:230).
	NewGameMiningPlacesMask uint32 = 0xFFFFFFFF
)

// SetTrainerID escribe un trainerId de 32 bits en formato little-endian sobre dst[4]
// (PBH: SetTrainerId en src/new_game.c:73-79).
func SetTrainerID(trainerID uint32, dst *[constants.TrainerIDLength]uint8) {
	if dst == nil {
		return
	}
	dst[0] = uint8(trainerID)
	dst[1] = uint8(trainerID >> 8)
	dst[2] = uint8(trainerID >> 16)
	dst[3] = uint8(trainerID >> 24)
}

// GetTrainerID lee el trainerId de 32 bits en formato little-endian desde src[4]
// (PBH: GetTrainerId en src/new_game.c:81-84).
func GetTrainerID(src [constants.TrainerIDLength]uint8) uint32 {
	return (uint32(src[3]) << 24) |
		(uint32(src[2]) << 16) |
		(uint32(src[1]) << 8) |
		uint32(src[0])
}

// CopyTrainerID copia los 4 bytes del TrainerID (PBH: CopyTrainerId en src/new_game.c:86-91).
func CopyTrainerID(dst *[constants.TrainerIDLength]uint8, src [constants.TrainerIDLength]uint8) {
	if dst == nil {
		return
	}
	*dst = src
}

// InitPlayerTrainerID genera el TrainerID de 32 bits combinando Random() en los 16 bits altos
// y lower16 (PBH: GetGeneratedTrainerIdLower() en src/main.c:228) en los 16 bits bajos
// (PBH: InitPlayerTrainerId en src/new_game.c:93-97).
func InitPlayerTrainerID(profile *Profile, r *rng.RNG, lower16 uint16) uint32 {
	if profile == nil {
		return 0
	}
	var upper uint16
	if r != nil {
		upper = r.Random()
	}
	tid := (uint32(upper) << 16) | uint32(lower16)
	SetTrainerID(tid, &profile.TrainerIDBytes)
	return tid
}

// SetDefaultOptions restablece las opciones por defecto de PBH en el perfil
// (PBH: SetDefaultOptions en src/new_game.c:99-108).
func SetDefaultOptions(profile *Profile) {
	if profile == nil {
		return
	}
	profile.Options = DefaultPlayerOptions()
}

// Sav2ClearSetDefault limpia los campos de SaveBlock2 del perfil y aplica opciones por defecto
// (PBH: Sav2_ClearSetDefault en src/new_game.c:142-146).
func Sav2ClearSetDefault(profile *Profile) {
	if profile == nil {
		return
	}
	profile.Name = ""
	profile.Gender = constants.TrainerGenderMale
	profile.SpecialSaveWarpFlags = 0
	profile.TrainerIDBytes = [constants.TrainerIDLength]uint8{}
	profile.PlayTime.Reset()
	profile.GCNLinkFlags = 0
	SetDefaultOptions(profile)
}

// ResetMenuAndMonGlobals reinicia el indicador de archivo diferente y limpia los equipos de jugador y rival
// (PBH: ResetMenuAndMonGlobals en src/new_game.c:148-156; se descartan posiciones de scroll UI GBA).
func ResetMenuAndMonGlobals(profile *Profile, playerParty, enemyParty *storage.Party) {
	if profile != nil {
		profile.DifferentSaveFile = false
	}
	if playerParty != nil {
		playerParty.Zero()
	}
	if enemyParty != nil {
		enemyParty.Zero()
	}
}

// WarpToTruck fija el destino inicial de Emerald dentro del camión de mudanza y ejecuta el warp
// (PBH: WarpToTruck en src/new_game.c:133-140, rama Emerald).
func WarpToTruck(wm *movement.WorldMovement, sess *world.WorldSession) error {
	if wm == nil {
		return nil
	}
	wm.SetWarpDestinationByMapID(constants.MapInsideOfTruck, constants.WarpIDNone, -1, -1)
	if sess != nil && sess.Snapshot != nil {
		return wm.WarpIntoMap(sess.Snapshot)
	}
	return nil
}

// ResetFanClub reinicia las variables del Club de Fans de Ciudad Calagua
// (PBH: ResetFanClub en src/field_specials.c:4043-4047).
func ResetFanClub(ws *wstate.WorldState) {
	if ws == nil {
		return
	}
	ws.VarSet(constants.VarFanclubFanCounter, 0)
	ws.VarSet(constants.VarFanclubLoseFanTimer, 0)
}

// ResetMiniGamesRecords reinicia los récords de Berry Crush, Pokémon Jump y Dodrio Berry Picking
// (PBH: ResetMiniGamesRecords en src/new_game.c:235-241).
func ResetMiniGamesRecords(sess *world.WorldSession) {
	if sess == nil {
		return
	}
	sess.BerryCrushRec = minigames.BerryCrushRecords{}
	sess.PokeJumpRec = minigames.PokemonJumpRecords{}
	sess.BerryPickRec = minigames.BerryPickingRecords{}
}

// ResetDexNav reinicia los niveles de búsqueda y cadena del DexNav
// (PBH: ResetDexNav en src/new_game.c:249-256).
func ResetDexNav(dexNav *encounter.DexNavState, ws *wstate.WorldState) {
	if dexNav == nil {
		return
	}
	if dexNav.Cfg.UseSearchLevels {
		dexNav.SearchLevels = make(map[constants.SpeciesID]uint8)
	}
	dexNav.ResetDexNavSearch(ws)
}

// NewGameDeps agrupa las dependencias y subsistemas que NewGameInitData reinicia en una partida nueva.
type NewGameDeps struct {
	Profile            *Profile
	Session            *world.WorldSession
	EnemyParty         *storage.Party
	Mail               *entity.MailStorage
	Decorations        *secretbase.DecorationInventory
	Roamers            *encounter.RoamerManager
	DexNav             *encounter.DexNavState
	Frontier           FrontierPlayerPort
	Contest            ContestPlayerPort
	SaveEmptyOrCorrupt bool
	GeneratedTIDLower  uint16
	RunImmediateScript func(label string) bool // PBH: RunScriptImmediately(EventScript_ResetAllMapFlags)
}

// NewGameInitData ejecuta la inicialización completa de una nueva partida Emerald
// traduciendo línea por línea src/new_game.c:158-233.
func NewGameInitData(d NewGameDeps) error {
	profile := d.Profile
	sess := d.Session

	// 1. Si el guardado estaba vacío o corrupto, reiniciar RTC (PBH: RtcReset en src/rtc.c:232-243)
	if d.SaveEmptyOrCorrupt && sess != nil && sess.Clock != nil {
		if sess.Clock.OwCfg.UseFakeRTC {
			sess.Clock.FakeRtcReset()
		} else {
			sess.Clock.LastRTC = sess.Clock.RtcGetInfo()
		}
	}

	if profile != nil {
		profile.DifferentSaveFile = true
		profile.SpecialSaveWarpFlags = 0
		profile.GCNLinkFlags = 0
		profile.RegisteredItem = constants.ItemNone
		profile.HasHallOfFameRecords = false
		profile.WhiteOutPending = false
		profile.HallOfFamePending = false
		profile.GiftRibbons = [constants.GiftRibbonsCount]uint8{}
		profile.ExternalEventData = ExternalEventData{}
		profile.ExternalEventFlags = ExternalEventFlags{}
		profile.TrainerCards = [4]TrainerCard{}
	}

	// 2. Limpiar equipos jugador y rival
	if sess != nil && sess.Party != nil {
		sess.Party.Zero()
	}
	if d.EnemyParty != nil {
		d.EnemyParty.Zero()
	}

	// 3. Pokédex y Frente Batalla
	if sess != nil && sess.Pokedex != nil {
		sess.Pokedex.Reset()
	}
	if d.Frontier != nil {
		d.Frontier.ClearFrontierRecord()
	}

	// 4. Limpieza lógica equivalente a ClearSav1 / ClearSav3 (FakeRtcReset) y Mail
	if sess != nil && sess.Clock != nil && sess.Clock.OwCfg.UseFakeRTC {
		sess.Clock.FakeRtcReset()
	}
	if d.Mail != nil {
		d.Mail.ClearAll()
	}

	// 5. Generar TrainerID y reiniciar PlayTime
	var r *rng.RNG
	if sess != nil {
		r = sess.RNG
	}
	if profile != nil {
		InitPlayerTrainerID(profile, r, d.GeneratedTIDLower)
		profile.PlayTime.Reset()
	}

	// 6. Flags/Vars/GameStats (InitEventData + ResetGameStats)
	if sess != nil && sess.State != nil {
		sess.State.InitEventData()
		sess.State.DisableNationalPokedex()
		sess.State.ResetGameStats()
	}

	// 7. TV, Gabby & Ty, Bases Secretas y Bayas
	if sess != nil {
		if sess.Social != nil && sess.Social.TV != nil {
			sess.Social.TV.ClearTVShowData()
			sess.Social.TV.ResetGabbyAndTy()
		}
		if sess.SecretBases != nil {
			sess.SecretBases.ClearSecretBases()
		}
		if sess.Berries != nil {
			sess.Berries.ClearBerryTrees()
		}
		if sess.Apricorns != nil {
			sess.Apricorns.DailyResetApricornTrees()
		}
	}

	// 8. Dinero inicial (3000) y fichas (0)
	if profile != nil {
		profile.Money = NewGameStartingMoney
	}
	if sess != nil {
		sess.Coins = 0
	}

	// 9. Concursos (P11) y registros de combate link
	if d.Contest != nil {
		d.Contest.ResetLinkContestBoolean()
		d.Contest.ClearAllContestWinnerPics()
	}
	setup.ClearPlayerLinkBattleRecords(profile, sess)

	// 10. Récords de tamaño Seedot / Lotad
	if sess != nil && sess.State != nil {
		pokedex.InitSeedotSizeRecord(func(id constants.VarID, val uint16) {
			sess.State.VarSet(id, val)
		})
		pokedex.InitLotadSizeRecord(func(id constants.VarID, val uint16) {
			sess.State.VarSet(id, val)
		})
	}

	// 11. Equipo, PC de Pokémon y Roamers
	if sess != nil {
		if sess.Party != nil {
			sess.Party.Zero()
		}
		if sess.Storage != nil {
			sess.Storage.Reset()
		}
	}
	if d.Roamers != nil {
		d.Roamers.DeactivateAllRoamers()
	}

	// 12. Bolsa, objetos PC iniciales (1 Poción), Pokécubos y Decoraciones
	if sess != nil && sess.Bag != nil {
		sess.Bag.Clear()
		bag.NewGameInitPCItems(sess.Bag)
	}
	if d.Contest != nil {
		d.Contest.ClearPokeblocks()
	}
	if d.Decorations != nil {
		d.Decorations.ClearAll()
	}

	// 13. Social: EasyChat, Anciano Malvalona, Moda Azuliza, Club de Fans, Lotería
	var tid uint32
	if profile != nil {
		tid = profile.TrainerID()
	}
	if sess != nil && sess.Social != nil {
		if sess.Social.EasyChat != nil {
			lobby.InitEasyChatPhrases(sess.Social.EasyChat, d.Mail)
		}
		if sess.Social.OldMan != nil {
			lobby.SetMauvilleOldMan(sess.Social.OldMan, tid, sess.GameLang)
		}
		if sess.Social.Trends != nil {
			sess.Social.Trends.InitDewfordTrend(sess.Snapshot, sess.RNG)
		}
	}
	if sess != nil && sess.State != nil {
		ResetFanClub(sess.State)
		events.ResetLotteryCorner(sess.State, sess.RNG)
	}

	// 14. Warp al camión y ejecución de EventScript_ResetAllMapFlags
	var warpErr error
	if sess != nil && sess.Movement != nil {
		warpErr = WarpToTruck(sess.Movement, sess)
	}
	if d.RunImmediateScript != nil {
		d.RunImmediateScript(scriptvm.LabelEventScriptResetAllMapFlags)
	}

	// 15. Minijuegos, Sala Unión, Dama Calagua, Aprendices, Ranking Hall, Match Call, Regalo Misterioso
	ResetMiniGamesRecords(sess)
	if profile != nil {
		profile.InitUnionRoomChatRegisteredTexts()
		profile.WipeTrainerNameRecords()
		profile.ClearItemFlags()
	}
	if sess != nil && sess.Social != nil {
		if sess.Social.Lilycove != nil {
			lobby.InitLilycoveLady(sess.Social.Lilycove, tid, sess.RNG, sess.GameLang)
		}
		if sess.Social.MatchCall != nil && sess.Clock != nil {
			sess.Social.MatchCall.InitMatchCallCounters(sess.Clock.LocalTime)
		}
		if sess.Social.MysteryGift != nil {
			sess.Social.MysteryGift.ClearMysteryGift(sess.State)
		}
		if sess.Social.Apprentices != nil {
			*sess.Social.Apprentices = events.ApprenticeSaveState{}
		}
		if sess.Social.RankingHall != nil {
			*sess.Social.RankingHall = events.RankingHallSaveState{}
		}
	}
	if d.Frontier != nil {
		d.Frontier.ResetAllApprenticeData()
		d.Frontier.ClearRankingHallRecords()
		d.Frontier.ResetTrainerHillResults()
	}
	if d.Contest != nil {
		d.Contest.ResetContestLinkResults()
	}

	// 16. Puntos de minería (0xFFFFFFFF), dificultad Normal, DexNav y seguidor NPC
	if sess != nil {
		if sess.MiningPlaces != nil {
			sess.MiningPlaces.Mask = NewGameMiningPlacesMask
		}
		if sess.State != nil {
			sess.State.SetCurrentDifficultyLevel(sess.BattleCfg, constants.DifficultyNormal)
		}
		if sess.Movement != nil {
			sess.Movement.ClearFollowerNPCData()
		}
	}
	if sess != nil {
		ResetDexNav(d.DexNav, sess.State)
	} else {
		ResetDexNav(d.DexNav, nil)
	}

	return warpErr
}

// RegisterPlayerSpecials registra los specials de P09 en un HandlerRegistry de scriptvm
// (SetChampionSaveWarp, GameClear, AccessHallOfFamePC y Script_ShowLinkTrainerCard).
func RegisterPlayerSpecials(
	reg *scriptvm.HandlerRegistry,
	profile *Profile,
	sess *world.WorldSession,
	hofPC *HallOfFamePCState,
	hofStore HallOfFameStorePort,
	frontierPort FrontierPlayerPort,
	contestPort ContestPlayerPort,
) {
	if reg == nil {
		return
	}

	reg.RegisterSpecial(scriptvm.SpecialSetChampionSaveWarp, func(_ *scriptvm.ScriptContext) uint16 {
		if profile != nil {
			profile.SetChampionSaveWarp()
		}
		return 0
	})

	reg.RegisterSpecial(scriptvm.SpecialGameClear, func(ctx *scriptvm.ScriptContext) uint16 {
		if sess == nil {
			return 0
		}
		var tvPtr *tv.TVState
		if sess.Social != nil {
			tvPtr = sess.Social.TV
		}
		var healFn func()
		if ctx != nil {
			healFn = ctx.HealPlayerParty
		}
		GameClear(profile, sess.State, sess.Movement, sess.Party, sess.Snapshot, tvPtr, sess.GameLang, healFn)
		return 0
	})

	reg.RegisterSpecial(scriptvm.SpecialAccessHallOfFamePC, func(_ *scriptvm.ScriptContext) uint16 {
		if hofPC == nil {
			return 0
		}
		var records HallOfFameRecords
		loadOK := true
		if hofStore != nil {
			loaded, ok, err := hofStore.LoadHallOfFameTeams()
			if err != nil || !ok {
				loadOK = false
			} else {
				records = loaded
			}
		}
		var ws *wstate.WorldState
		if sess != nil {
			ws = sess.State
		}
		hofPC.AccessHallOfFamePC(records, loadOK, ws)
		return 0
	})

	reg.RegisterSpecial(scriptvm.SpecialScriptShowLinkTrainerCard, func(_ *scriptvm.ScriptContext) uint16 {
		if profile == nil || sess == nil {
			return 0
		}
		var ec *lobby.EasyChatState
		if sess.Social != nil {
			ec = sess.Social.EasyChat
		}
		profile.TrainerCards[0] = GenerateCardForLinkPlayer(
			profile,
			sess.State,
			sess.Pokedex,
			sess.Snapshot,
			ec,
			frontierPort,
			contestPort,
		)
		return 0
	})
}
