// PBH Ref: data/specials.inc, include/tv.h, include/dewford_trend.h, include/lottery_corner.h,
//
//	include/walda_phrase.h, include/mauville_old_man.h, include/trader.h, include/lilycove_lady.h, include/match_call.h
//
// Integración acíclica de los subsistemas M7 (social/lobby, social/tv, social/events) con scriptvm y world/state.TVSocialPort.
package events

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/scriptvm"
	"github.com/F4nk1/pokemno/backend/internal/social/lobby"
	"github.com/F4nk1/pokemno/backend/internal/social/tv"
	"github.com/F4nk1/pokemno/backend/internal/world/encounter"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

// SocialSession agrupa todo el estado social M7 de un jugador sin variables globales mutables.
type SocialSession struct {
	EasyChat      *lobby.EasyChatState
	OldMan        *lobby.OldMan
	Lilycove      *lobby.LilycoveLady
	MatchCall     *lobby.MatchCallState
	TV            *tv.TVState
	BattleTV      *tv.BattleTVState
	Trends        *DewfordTrendState
	MysteryGift   *MysteryGiftSave
	RecordMixGift *RecordMixingGift
	Apprentices   *ApprenticeSaveState
	RankingHall   *RankingHallSaveState
	GameLanguage  constants.Language
}

// NewSocialSession crea e inicializa una sesión social completa lista para partida nueva.
func NewSocialSession(gameLanguage constants.Language) *SocialSession {
	if gameLanguage == 0 {
		gameLanguage = constants.LanguageSpanish
	}
	return &SocialSession{
		EasyChat:      &lobby.EasyChatState{},
		OldMan:        &lobby.OldMan{},
		Lilycove:      &lobby.LilycoveLady{},
		MatchCall:     &lobby.MatchCallState{},
		TV:            tv.NewTVState(),
		BattleTV:      &tv.BattleTVState{},
		Trends:        &DewfordTrendState{},
		MysteryGift:   &MysteryGiftSave{},
		RecordMixGift: &RecordMixingGift{},
		Apprentices:   &ApprenticeSaveState{},
		RankingHall:   &RankingHallSaveState{},
		GameLanguage:  gameLanguage,
	}
}

// TVSocialAdapter implementa state.TVSocialPort delegando en SocialSession + contexto de mundo.
type TVSocialAdapter struct {
	Session  *SocialSession
	World    *state.WorldState
	Profile  state.PlayerProfilePort
	RNG      *rng.RNG
	Outbreak *encounter.MassOutbreakState
	LayoutID func() constants.LayoutID
}

var _ state.TVSocialPort = (*TVSocialAdapter)(nil)

func (a *TVSocialAdapter) playerMeta() (name string, tid uint32, mapSec constants.MapSection, lang constants.Language) {
	lang = constants.LanguageSpanish
	if a != nil && a.Session != nil && a.Session.GameLanguage != 0 {
		lang = a.Session.GameLanguage
	}
	if a != nil && a.Profile != nil {
		name = a.Profile.PlayerName()
		tid = a.Profile.TrainerID()
		mapSec = a.Profile.CurrentMapSec()
	}
	return
}

func (a *TVSocialAdapter) TryPutTreasureInvestigatorsOnAir(item constants.Item, _ uint16) {
	if a == nil || a.Session == nil || a.Session.TV == nil {
		return
	}
	name, tid, mapSec, lang := a.playerMeta()
	var layoutID constants.LayoutID
	if a.LayoutID != nil {
		layoutID = a.LayoutID()
	}
	a.Session.TV.TryPutTreasureInvestigatorsOnAir(item, mapSec, layoutID, name, tid, lang)
}

func (a *TVSocialAdapter) PutNameRaterShowOnTheAir() {
	// Disparado desde el special TryPutNameRaterShowOnTheAir cuando se conoce el Pokémon renombrado.
}

func (a *TVSocialAdapter) TryPutLotteryWinnerReportOnAir() {
	if a == nil || a.Session == nil || a.Session.TV == nil || a.World == nil {
		return
	}
	name, tid, _, lang := a.playerMeta()
	a.Session.TV.TryPutLotteryWinnerReportOnAir(
		a.World.SpecialVar0x8004,
		constants.Item(a.World.SpecialVar0x8005),
		name,
		tid,
		lang,
	)
}

func (a *TVSocialAdapter) UpdateTVShowsPerDay(days uint16) {
	if a == nil || a.Session == nil || a.Session.TV == nil {
		return
	}
	name, tid, _, lang := a.playerMeta()
	a.Session.TV.UpdateTVShowsPerDay(a.World, a.RNG, a.Outbreak, days, name, tid, lang)
}

func (a *TVSocialAdapter) OnWildEncounter(_ constants.SpeciesID) {
	if a != nil && a.World != nil {
		a.World.VarSet(constants.VarDailyWilds, a.World.VarGet(constants.VarDailyWilds)+1)
	}
}

func (a *TVSocialAdapter) OnBerryPlanted(_ uint8) {
	if a != nil && a.World != nil {
		tv.IncrementDailyPlantedBerries(a.World)
	}
}

func (a *TVSocialAdapter) OnBerryHarvested(_ uint8, _ uint8) {
	if a != nil && a.World != nil {
		tv.IncrementDailyPickedBerries(a.World)
	}
}

// RegisterSocialSpecials conecta los specials PBH de M7 (TV, Pokénoticias, Gabby&Ty, Walda,
// Ancianos de Malvalona, Mercader, Damas de Calagua, Tendencias de Azuliza, Lotería y Match Call)
// en el registro extensible de scriptvm sin introducir ciclos en el DAG.
func RegisterSocialSpecials(reg *scriptvm.HandlerRegistry, ss *SocialSession) {
	if reg == nil || ss == nil {
		return
	}

	boolToU16 := func(b bool) uint16 {
		if b {
			return 1
		}
		return 0
	}

	playerMeta := func(ctx *scriptvm.ScriptContext) (name string, tid uint32, gender constants.TrainerGender, mapSec constants.MapSection) {
		if ctx != nil && ctx.Env != nil && ctx.Env.Profile != nil {
			name = ctx.Env.Profile.PlayerName()
			tid = ctx.Env.Profile.TrainerID()
			gender = ctx.Env.Profile.PlayerGender()
			mapSec = ctx.Env.Profile.CurrentMapSec()
		}
		return
	}

	// --- Walda Phrase ---
	reg.RegisterSpecial(scriptvm.SpecialTryBufferWaldaPhrase, func(ctx *scriptvm.ScriptContext) uint16 {
		if ctx == nil || ctx.Env == nil {
			return 0
		}
		phrase, ok := lobby.TryBufferWaldaPhrase(ctx.Env.Storage)
		if ok {
			ctx.Env.StringVars[0] = phrase
		}
		return boolToU16(ok)
	})
	reg.RegisterSpecial(scriptvm.SpecialTryGetWallpaperWithWaldaPhrase, func(ctx *scriptvm.ScriptContext) uint16 {
		if ctx == nil || ctx.Env == nil {
			return 0
		}
		_, tid, _, _ := playerMeta(ctx)
		_, ok := lobby.TryGetWallpaperWithWaldaPhrase(ctx.Env.Storage, tid)
		return boolToU16(ok)
	})

	// --- Mauville Old Man & Trader ---
	reg.RegisterSpecial(scriptvm.SpecialHasBardSongBeenChanged, func(ctx *scriptvm.ScriptContext) uint16 {
		return boolToU16(lobby.HasBardSongBeenChanged(ss.OldMan))
	})
	reg.RegisterSpecial(scriptvm.SpecialSetHipsterTaughtWord, func(ctx *scriptvm.ScriptContext) uint16 {
		lobby.SetHipsterSpokenFlag(ss.OldMan)
		return 0
	})
	reg.RegisterSpecial(scriptvm.SpecialHipsterTryTeachWord, func(ctx *scriptvm.ScriptContext) uint16 {
		if ctx == nil || ctx.Env == nil {
			return 0
		}
		_, text, ok := lobby.HipsterTryTeachWord(ss.EasyChat, ctx.Env.Snapshot, ctx.Env.RNG)
		if ok {
			ctx.Env.StringVars[0] = text
		}
		return boolToU16(ok)
	})
	reg.RegisterSpecial(scriptvm.SpecialGiddyShouldTellAnotherTale, func(ctx *scriptvm.ScriptContext) uint16 {
		return boolToU16(lobby.GiddyShouldTellAnotherTale(ss.OldMan))
	})
	reg.RegisterSpecial(scriptvm.SpecialStorytellerGetFreeStorySlot, func(ctx *scriptvm.ScriptContext) uint16 {
		return uint16(lobby.StorytellerGetFreeSlot(ss.OldMan))
	})
	reg.RegisterSpecial(scriptvm.SpecialStorytellerUpdateStat, func(ctx *scriptvm.ScriptContext) uint16 {
		if ctx == nil || ctx.Env == nil {
			return 0
		}
		name, _, _, _ := playerMeta(ctx)
		return boolToU16(lobby.StorytellerUpdateStat(ss.OldMan, ctx.Env.World, int(ss.OldMan.SelectedStory), name, ss.GameLanguage))
	})
	reg.RegisterSpecial(scriptvm.SpecialTraderDoDecorationTrade, func(ctx *scriptvm.ScriptContext) uint16 {
		if ctx == nil || ctx.Env == nil || ctx.Env.World == nil || ctx.Env.SecretBases == nil {
			return 0
		}
		name, _, _, _ := playerMeta(ctx)
		slot := int(ctx.Env.World.SpecialVar0x8005)
		playerDecor := constants.DecorationID(ctx.Env.World.SpecialVar0x8006)
		ok := lobby.TraderDoDecorationTrade(
			ss.OldMan,
			ctx.Env.Snapshot,
			&ctx.Env.SecretBases.Inventory,
			ctx.Env.SecretBases,
			slot,
			playerDecor,
			name,
			ss.GameLanguage,
		)
		return boolToU16(ok)
	})

	// --- Lilycove Ladies ---
	reg.RegisterSpecial(scriptvm.SpecialFavorLadyGetPrize, func(ctx *scriptvm.ScriptContext) uint16 {
		return uint16(lobby.FavorLadyGetPrize(ss.Lilycove))
	})
	reg.RegisterSpecial(scriptvm.SpecialQuizLadyTakePrizeForCustomQuiz, func(ctx *scriptvm.ScriptContext) uint16 {
		if ctx == nil || ctx.Env == nil {
			return 0
		}
		return boolToU16(lobby.QuizLadyTakePrizeForCustomQuiz(ss.Lilycove, ctx.Env.Bag, ctx.Env.BagCtx))
	})
	reg.RegisterSpecial(scriptvm.SpecialQuizLadyRecordCustomQuizData, func(ctx *scriptvm.ScriptContext) uint16 {
		if ctx == nil || ctx.Env == nil || ctx.Env.World == nil {
			return 0
		}
		name, tid, _, _ := playerMeta(ctx)
		lobby.QuizLadyRecordCustomQuizData(ss.Lilycove, constants.Item(ctx.Env.World.SpecialVar0x8005), name, tid, ss.GameLanguage)
		return 0
	})
	reg.RegisterSpecial(scriptvm.SpecialQuizLadySetWaitingForChallenger, func(ctx *scriptvm.ScriptContext) uint16 {
		lobby.QuizLadySetWaitingForChallenger(ss.Lilycove)
		return 0
	})
	reg.RegisterSpecial(scriptvm.SpecialQuizLadyPickNewQuestion, func(ctx *scriptvm.ScriptContext) uint16 {
		if ctx == nil || ctx.Env == nil {
			return 0
		}
		name, tid, _, _ := playerMeta(ctx)
		lobby.QuizLadyPickNewQuestion(ss.Lilycove, ss.EasyChat, ctx.Env.Snapshot, ctx.Env.World, ctx.Env.Pokedex, ctx.Env.RNG, name, tid)
		return 0
	})

	// --- Dewford Trend ---
	reg.RegisterSpecial(scriptvm.SpecialBufferTrendyPhraseString, func(ctx *scriptvm.ScriptContext) uint16 {
		if ctx == nil || ctx.Env == nil || ctx.Env.World == nil {
			return 0
		}
		ctx.Env.StringVars[0] = ss.Trends.BufferTrendyPhraseString(ctx.Env.Snapshot, ctx.Env.World.SpecialVar0x8004)
		return 0
	})
	reg.RegisterSpecial(scriptvm.SpecialIsTrendyPhraseBoring, func(ctx *scriptvm.ScriptContext) uint16 {
		return boolToU16(ss.Trends.IsTrendyPhraseBoring())
	})
	reg.RegisterSpecial(scriptvm.SpecialGetDewfordHallPaintingNameIndex, func(ctx *scriptvm.ScriptContext) uint16 {
		return ss.Trends.GetDewfordHallPaintingNameIndex()
	})

	// --- Lottery Corner ---
	reg.RegisterSpecial(scriptvm.SpecialRetrieveLotteryNumber, func(ctx *scriptvm.ScriptContext) uint16 {
		if ctx == nil || ctx.Env == nil {
			return 0
		}
		return RetrieveLotteryNumber(ctx.Env.World)
	})
	reg.RegisterSpecial(scriptvm.SpecialPickLotteryCornerTicket, func(ctx *scriptvm.ScriptContext) uint16 {
		if ctx == nil || ctx.Env == nil || ctx.Env.World == nil {
			return 0
		}
		res := PickLotteryCornerTicket(ctx.Env.World, ctx.Env.Party, ctx.Env.Storage, ctx.Env.World.SpecialVarResult)
		if res.PrizePlace != 0 {
			ctx.Env.StringVars[0] = res.Nickname
		}
		return ctx.Env.World.SpecialVarResult
	})

	// --- Match Call ---
	reg.RegisterSpecial(scriptvm.SpecialSetMatchCallRegisteredFlag, func(ctx *scriptvm.ScriptContext) uint16 {
		if ctx == nil || ctx.Env == nil || ctx.Env.World == nil {
			return 0
		}
		return boolToU16(lobby.SetMatchCallRegisteredFlag(ctx.Env.World, constants.TrainerID(ctx.Env.World.SpecialVar0x8004)))
	})

	// --- TV, PokeNews & Gabby and Ty ---
	reg.RegisterSpecial(scriptvm.SpecialGetRandomActiveShowIdx, func(ctx *scriptvm.ScriptContext) uint16 {
		if ctx == nil || ctx.Env == nil {
			return uint16(tv.NoActiveTVShow)
		}
		return uint16(ss.TV.GetRandomActiveShowIdx(ctx.Env.RNG))
	})
	reg.RegisterSpecial(scriptvm.SpecialGetSelectedTVShow, func(ctx *scriptvm.ScriptContext) uint16 {
		if ctx == nil || ctx.Env == nil || ctx.Env.World == nil {
			return 0
		}
		return uint16(ss.TV.GetSelectedTVShow(uint8(ctx.Env.World.SpecialVar0x8004)))
	})
	reg.RegisterSpecial(scriptvm.SpecialDoTVShow, func(ctx *scriptvm.ScriptContext) uint16 {
		if ctx == nil || ctx.Env == nil || ctx.Env.World == nil {
			return 1
		}
		var outbreak *encounter.MassOutbreakState
		if ctx.Env.Wild != nil {
			outbreak = &ctx.Env.Wild.Outbreak
		}
		frame := ss.TV.DoTVShow(uint8(ctx.Env.World.SpecialVar0x8004), ctx.Env.Snapshot, outbreak, ctx.Env.RNG)
		ctx.Env.StringVars[0] = frame.Var1
		ctx.Env.StringVars[1] = frame.Var2
		ctx.Env.StringVars[2] = frame.Var3
		return boolToU16(frame.Done)
	})
	reg.RegisterSpecial(scriptvm.SpecialDoPokeNews, func(ctx *scriptvm.ScriptContext) uint16 {
		if ctx == nil || ctx.Env == nil {
			return 0
		}
		var hour int8
		if ctx.Env.Clock != nil {
			hour = ctx.Env.Clock.LocalTime.Hours
		}
		frame, ok := ss.TV.DoPokeNews(hour)
		if ok {
			ctx.Env.StringVars[0] = frame.Var1
		}
		return boolToU16(ok)
	})
	reg.RegisterSpecial(scriptvm.SpecialInterviewBefore, func(ctx *scriptvm.ScriptContext) uint16 {
		if ctx == nil || ctx.Env == nil || ctx.Env.World == nil {
			return 1
		}
		return boolToU16(ss.TV.InterviewBefore(constants.TVShowID(ctx.Env.World.SpecialVar0x8005)))
	})
	reg.RegisterSpecial(scriptvm.SpecialInterviewAfter, func(ctx *scriptvm.ScriptContext) uint16 {
		if ctx == nil || ctx.Env == nil {
			return 0
		}
		name, tid, _, _ := playerMeta(ctx)
		return boolToU16(ss.TV.InterviewAfter(ctx.Env.World, name, tid, ss.GameLanguage))
	})
	reg.RegisterSpecial(scriptvm.SpecialCheckForPlayersHouseNews, func(ctx *scriptvm.ScriptContext) uint16 {
		if ctx == nil || ctx.Env == nil {
			return 0
		}
		_, _, gender, _ := playerMeta(ctx)
		var curMap constants.MapID
		if ctx.Env.Movement != nil && ctx.Env.Movement.MapView != nil {
			curMap = ctx.Env.Movement.MapView.Header.MapID
		}
		return uint16(tv.CheckForPlayersHouseNews(ctx.Env.World, curMap, gender))
	})
	reg.RegisterSpecial(scriptvm.SpecialTryPutNameRaterShowOnTheAir, func(ctx *scriptvm.ScriptContext) uint16 {
		if ctx == nil || ctx.Env == nil || ctx.Env.World == nil || ctx.Env.Party == nil {
			return 0
		}
		slot := int(ctx.Env.World.SpecialVar0x8004)
		if slot < 0 || slot >= int(ctx.Env.Party.Count) {
			return 0
		}
		name, tid, _, _ := playerMeta(ctx)
		return boolToU16(ss.TV.PutNameRaterShowOnTheAir(ctx.Env.RNG, ctx.Env.Pokedex, &ctx.Env.Party.Mons[slot], name, tid, ss.GameLanguage))
	})
	reg.RegisterSpecial(scriptvm.SpecialTryPutTreasureInvestigatorsOnAir, func(ctx *scriptvm.ScriptContext) uint16 {
		if ctx == nil || ctx.Env == nil || ctx.Env.World == nil {
			return 0
		}
		name, tid, _, mapSec := playerMeta(ctx)
		var layoutID constants.LayoutID
		if ctx.Env.Movement != nil && ctx.Env.Movement.MapView != nil {
			layoutID = ctx.Env.Movement.MapView.Header.LayoutID
		}
		return boolToU16(ss.TV.TryPutTreasureInvestigatorsOnAir(
			constants.Item(ctx.Env.World.SpecialVar0x8005), mapSec, layoutID, name, tid, ss.GameLanguage,
		))
	})
	reg.RegisterSpecial(scriptvm.SpecialTryPutLotteryWinnerReportOnAir, func(ctx *scriptvm.ScriptContext) uint16 {
		if ctx == nil || ctx.Env == nil || ctx.Env.World == nil {
			return 0
		}
		name, tid, _, _ := playerMeta(ctx)
		return boolToU16(ss.TV.TryPutLotteryWinnerReportOnAir(
			ctx.Env.World.SpecialVar0x8004, constants.Item(ctx.Env.World.SpecialVar0x8005), name, tid, ss.GameLanguage,
		))
	})
	reg.RegisterSpecial(scriptvm.SpecialTryPutTrainerFanClubOnAir, func(ctx *scriptvm.ScriptContext) uint16 {
		if ctx == nil || ctx.Env == nil {
			return 0
		}
		name, tid, _, _ := playerMeta(ctx)
		return boolToU16(ss.TV.TryPutTrainerFanClubOnAir(ss.EasyChat, name, tid, ss.GameLanguage))
	})
	reg.RegisterSpecial(scriptvm.SpecialPutLilycoveContestLadyShowOnTheAir, func(ctx *scriptvm.ScriptContext) uint16 {
		if ctx == nil || ctx.Env == nil {
			return 0
		}
		_, tid, _, _ := playerMeta(ctx)
		return boolToU16(ss.TV.PutLilycoveContestLadyShowOnTheAir(ss.Lilycove, tid, ss.GameLanguage))
	})
	reg.RegisterSpecial(scriptvm.SpecialIncrementDailyPlantedBerries, func(ctx *scriptvm.ScriptContext) uint16 {
		if ctx != nil && ctx.Env != nil {
			tv.IncrementDailyPlantedBerries(ctx.Env.World)
		}
		return 0
	})
	reg.RegisterSpecial(scriptvm.SpecialIncrementDailyPickedBerries, func(ctx *scriptvm.ScriptContext) uint16 {
		if ctx != nil && ctx.Env != nil {
			tv.IncrementDailyPickedBerries(ctx.Env.World)
		}
		return 0
	})
	reg.RegisterSpecial(scriptvm.SpecialGabbyAndTyGetBattleNum, func(ctx *scriptvm.ScriptContext) uint16 {
		return ss.TV.GabbyAndTyGetBattleNum()
	})
	reg.RegisterSpecial(scriptvm.SpecialGabbyAndTyGetLastQuote, func(ctx *scriptvm.ScriptContext) uint16 {
		return uint16(ss.TV.GabbyAndTyGetLastQuote())
	})
	reg.RegisterSpecial(scriptvm.SpecialGabbyAndTyGetLastBattleTrivia, func(ctx *scriptvm.ScriptContext) uint16 {
		return ss.TV.GabbyAndTyGetLastBattleTrivia()
	})
	reg.RegisterSpecial(scriptvm.SpecialDoTVShowInSearchOfTrainers, func(ctx *scriptvm.ScriptContext) uint16 {
		if ctx == nil || ctx.Env == nil {
			return 1
		}
		frame := ss.TV.DoTVShowInSearchOfTrainers(ctx.Env.Snapshot)
		ctx.Env.StringVars[0] = frame.Var1
		ctx.Env.StringVars[1] = frame.Var2
		return boolToU16(frame.Done)
	})
}
