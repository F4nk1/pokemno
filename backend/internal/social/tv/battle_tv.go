// PBH Ref: include/battle_tv.h, src/battle_tv.c, include/battle.h:322-406
package tv

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/engine"
	bstate "github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

// Constantes de animaciones de combate relevantes para Battle TV (PBH: include/constants/battle_anim.h:562-563).
const (
	BAnimFutureSightHit uint8 = 17
	BAnimDoomDesireHit  uint8 = 18
)

// Constantes de puntuación y causas de debilitamiento en Battle TV (PBH: src/battle_tv.c:21-145).
const (
	fntNone uint8 = iota
	fntOther
	fntCurse
	fntLeechSeed
	fntPoison
	fntToxic
	fntBurn
	fntNightmare
	fntWrap
	fntSpikes
	fntFutureSight
	fntDoomDesire
	fntPerishSong
	fntDestinyBond
	fntConfusion
	fntRecoil
)

// Categorías de AddMovePoints (PBH: enum PTS_* en src/battle_tv.c:30-60).
const (
	ptsMoveEffect uint8 = iota
	ptsEffectiveness
	ptsSetUp
	ptsStatusDmg
	ptsStatIncrease1
	ptsStatIncrease2
	ptsStatIncrease3
	ptsStatDecrease1
	ptsStatDecrease2
	ptsStatDecrease3
	ptsStatDecreaseSelf
	ptsStatIncreaseNotSelf
	ptsCriticalHit
	ptsRain
	ptsSun
	ptsSandstorm
	ptsHailSnow
	ptsElectric
	ptsFaint
	ptsFaintSetUp
	ptsBreakWall
	ptsStatusSkipTurn
	ptsSafeguard
	ptsFlinched
	ptsSpikes
	ptsMist
	ptsWaterSport
	ptsMudSport
	ptsReflect
	ptsLightScreen
)

// BattleTVSlot registra qué Pokémon (1-indexed; 0 = ninguno) y ranura de movimiento (0..3) causó un efecto.
type BattleTVSlot struct {
	MonID    uint8 // 1..6 (0 = ninguno)
	MoveSlot uint8 // 0..3
}

// BattleTVMon rastrea el origen de problemas de estado por Pokémon en el equipo (PBH: struct BattleTv_Mon).
type BattleTVMon struct {
	Psn    BattleTVSlot
	BadPsn BattleTVSlot
	Brn    BattleTVSlot
	Prlz   BattleTVSlot
	Slp    BattleTVSlot
	Frz    BattleTVSlot
}

// BattleTVPosition rastrea efectos volátiles y atacante por posición [side][flank] (PBH: struct BattleTv_Position).
type BattleTVPosition struct {
	Curse      BattleTVSlot
	LeechSeed  BattleTVSlot
	Nightmare  BattleTVSlot
	Wrap       BattleTVSlot
	Attract    BattleTVSlot
	Confusion  BattleTVSlot
	WaterSport BattleTVSlot
	MudSport   BattleTVSlot
	Ingrain    BattleTVSlot
	AttackedBy BattleTVSlot
}

// BattleTVSide rastrea efectos de campo y causa de debilitamiento por bando (PBH: struct BattleTv_Side).
type BattleTVSide struct {
	Spikes          BattleTVSlot
	Reflect         BattleTVSlot
	LightScreen     BattleTVSlot
	Safeguard       BattleTVSlot
	Mist            BattleTVSlot
	FutureSight     BattleTVSlot
	DoomDesire      BattleTVSlot
	PerishSong      BattleTVSlot
	Wish            BattleTVSlot
	Grudge          BattleTVSlot
	DestinyBond     BattleTVSlot
	Explosion       BattleTVSlot
	UsedMoveSlot    uint8
	FaintCause      uint8
	FaintCauseMonID uint8
	ExplosionActive bool
	PerishActive    bool
}

// BattleTVState encapsula `struct BattleTv` y `struct BattleTvMovePoints` de PBH sin globales mutables.
type BattleTVState struct {
	Mon    [2][constants.PartySize]BattleTVMon
	Pos    [2][2]BattleTVPosition
	Side   [2]BattleTVSide
	Points [2][constants.PartySize * constants.MaxMonMoves]int16
}

// Tablas de puntos (PBH: sPoints_Effectiveness, sPoints_SetUp, sPoints_StatusDmg en src/battle_tv.c:105-145).
var (
	pointsEffectiveness = [3]int16{4, -3, -6}           // Super, NotVery, NoEffect
	pointsSetUp         = [7]int16{4, 4, 6, 6, 7, 6, 2} // FutureSight, DoomDesire, _, Wish, Grudge, _, Ingrain
	pointsStatusDmg     = [7]int16{5, 3, 3, 3, 3, 3, 3} // Curse, LeechSeed, Psn, Toxic, Brn, Nightmare, Wrap

	// sVariableDmgMoves[22] excluidos de TVSHOW_BATTLE_SEMINAR (PBH: src/battle_tv.c:1229-1254).
	variableDmgMoves = map[constants.Move]bool{
		constants.MoveCounter:     true,
		constants.MoveFissure:     true,
		constants.MoveBide:        true,
		constants.MoveMirrorCoat:  true,
		constants.MoveHornDrill:   true,
		constants.MoveFlail:       true,
		constants.MoveReversal:    true,
		constants.MoveHiddenPower: true,
		constants.MoveSheerCold:   true,
		constants.MoveFocusPunch:  true,
		constants.MoveEruption:    true,
		constants.MoveWaterSpout:  true,
		constants.MoveDreamEater:  true,
		constants.MoveWeatherBall: true,
		constants.MoveSnore:       true,
		constants.MovePainSplit:   true,
		constants.MoveGuillotine:  true,
		constants.MoveFrustration: true,
		constants.MoveReturn:      true,
		constants.MoveEndeavor:    true,
		constants.MovePresent:     true,
		constants.MoveRevenge:     true,
	}
)

// Reset reinicia completamente el estado de Battle TV al inicio de un combate.
func (btv *BattleTVState) Reset() {
	if btv != nil {
		*btv = BattleTVState{}
	}
}

// GetBattlerMoveSlotID busca move entre los 4 movimientos del Pokémon activo de battler (0..3 o 4 si no está)
// (PBH: GetBattlerMoveSlotId en src/battle_tv.c:1398).
func GetBattlerMoveSlotID(s *bstate.BattleState, battler constants.BattlerID, move constants.Move) uint8 {
	if s == nil {
		return constants.MaxMonMoves
	}
	mon := s.GetBattlerMon(battler)
	if mon == nil {
		return constants.MaxMonMoves
	}
	for i := uint8(0); i < constants.MaxMonMoves; i++ {
		if mon.Box.Moves[i] == move {
			return i
		}
	}
	return constants.MaxMonMoves
}

func battlerSide(b constants.BattlerID) uint8 {
	return uint8(b) & 1
}

func battlerFlank(b constants.BattlerID) uint8 {
	return (uint8(b) >> 1) & 1
}

func (btv *BattleTVState) addPoints(side uint8, monIdx uint16, moveSlot uint8, delta int16) {
	if side >= 2 || monIdx >= constants.PartySize || moveSlot >= constants.MaxMonMoves {
		return
	}
	btv.Points[side][int(monIdx)*constants.MaxMonMoves+int(moveSlot)] += delta
}

// AddMovePoints aplica la puntuación exacta de PBH para cada categoría PTS_* (PBH: AddMovePoints en src/battle_tv.c:757-1094).
func (btv *BattleTVState) AddMovePoints(
	snap *catalog.CatalogSnapshot,
	s *bstate.BattleState,
	kind uint8,
	subIdx uint8,
	side uint8,
	monIdx uint16,
	moveSlot uint8,
	move constants.Move,
) {
	if btv == nil || side >= 2 || monIdx >= constants.PartySize || moveSlot >= constants.MaxMonMoves {
		return
	}
	switch kind {
	case ptsMoveEffect:
		btv.addPoints(side, monIdx, moveSlot, scoreMoveEffect(snap, move))
	case ptsEffectiveness:
		if int(subIdx) < len(pointsEffectiveness) {
			btv.addPoints(side, monIdx, moveSlot, pointsEffectiveness[subIdx])
		}
	case ptsSetUp:
		if int(subIdx) < len(pointsSetUp) {
			btv.addPoints(side, monIdx, moveSlot, pointsSetUp[subIdx])
		}
	case ptsStatusDmg:
		if int(subIdx) < len(pointsStatusDmg) {
			btv.addPoints(side, monIdx, moveSlot, pointsStatusDmg[subIdx])
		}
	case ptsStatIncrease1, ptsStatDecrease1:
		btv.addPoints(side, monIdx, moveSlot, 2)
	case ptsStatIncrease2, ptsStatDecrease2:
		btv.addPoints(side, monIdx, moveSlot, 4)
	case ptsStatIncrease3, ptsStatDecrease3, ptsCriticalHit:
		btv.addPoints(side, monIdx, moveSlot, 6)
	case ptsStatDecreaseSelf:
		btv.addPoints(side, monIdx, moveSlot, -1)
	case ptsStatIncreaseNotSelf:
		btv.addPoints(side, monIdx, moveSlot, -2)
	case ptsRain:
		btv.addPoints(side, monIdx, moveSlot, scoreRainMove(snap, move))
	case ptsSun:
		btv.addPoints(side, monIdx, moveSlot, scoreSunMove(snap, move))
	case ptsSandstorm, ptsHailSnow:
		btv.addPoints(side, monIdx, moveSlot, scoreSandOrHailMove(snap, move))
	case ptsElectric:
		if mv, ok := lookupMove(snap, move); ok && mv.Category != constants.DamageCategoryStatus && mv.Type == constants.TypeElectric {
			btv.addPoints(side, monIdx, moveSlot, 3)
		}
	case ptsFaint, ptsFaintSetUp:
		btv.addPoints(side, monIdx, moveSlot, 6)
		btv.Side[side].FaintCause = fntNone
	case ptsBreakWall:
		btv.addPoints(side, monIdx, moveSlot, 6)
	case ptsStatusSkipTurn:
		btv.addPoints(side, monIdx, moveSlot, 5)
	case ptsSafeguard, ptsFlinched, ptsSpikes:
		btv.addPoints(side, monIdx, moveSlot, 4)
	case ptsMist:
		btv.addPoints(side, monIdx, moveSlot, 3)
	case ptsWaterSport:
		if mv, ok := lookupMove(snap, move); ok && mv.Type == constants.TypeFire {
			for fl := 0; fl < 2; fl++ {
				sp := btv.Pos[side][fl].WaterSport
				if sp.MonID != 0 {
					btv.addPoints(side, uint16(sp.MonID-1), sp.MoveSlot, 5)
				}
			}
		}
	case ptsMudSport:
		if mv, ok := lookupMove(snap, move); ok && mv.Type == constants.TypeElectric {
			for fl := 0; fl < 2; fl++ {
				sp := btv.Pos[side][fl].MudSport
				if sp.MonID != 0 {
					btv.addPoints(side, uint16(sp.MonID-1), sp.MoveSlot, 5)
				}
			}
		}
	case ptsReflect:
		if mv, ok := lookupMove(snap, move); ok && mv.Power != 0 && mv.Category == constants.DamageCategoryPhysical {
			ref := btv.Side[side].Reflect
			if ref.MonID != 0 {
				btv.addPoints(side, uint16(ref.MonID-1), ref.MoveSlot, 3)
			}
		}
	case ptsLightScreen:
		// Nota PBH (src/battle_tv.c:1085): en PBH había un bug OOB indexando sPointsArray[PTS_LIGHT_SCREEN][0]
		// fuera de los límites del array. En Emerald vanilla corresponde +3 (simétrico con PTS_REFLECT).
		if mv, ok := lookupMove(snap, move); ok && mv.Power != 0 && mv.Category == constants.DamageCategorySpecial {
			ls := btv.Side[side].LightScreen
			if ls.MonID != 0 {
				btv.addPoints(side, uint16(ls.MonID-1), ls.MoveSlot, 3)
			}
		}
	}
}

func lookupMove(snap *catalog.CatalogSnapshot, move constants.Move) (model.MoveInfo, bool) {
	if snap == nil {
		return model.MoveInfo{}, false
	}
	mv, ok := snap.Moves[move]
	return mv, ok
}

func scoreMoveEffect(snap *catalog.CatalogSnapshot, move constants.Move) int16 {
	mv, ok := lookupMove(snap, move)
	if !ok {
		return 0
	}
	var base int16
	if eff, okEff := snap.MoveEffects[mv.Effect]; okEff {
		base = int16(eff.BattleTVScore)
	}
	switch mv.Effect {
	case constants.EffectFixedHPDamage:
		if mv.Argument.FixedDamage > 0 {
			base *= int16(mv.Argument.FixedDamage / 20)
		}
	case constants.EffectTwoTurnsAttack:
		for _, ae := range mv.AdditionalEffects {
			if ae.Self && (ae.Chance == 100 || ae.Chance == 0) {
				if isPlus1StatMoveEffect(ae.MoveEffect) {
					base += 2
				} else if isPlus2StatMoveEffect(ae.MoveEffect) {
					base += 3
				}
			} else if !ae.Self && ae.MoveEffect == constants.MoveEffectFlinch {
				base += 3
			}
		}
	case constants.EffectFirstTurnOnly:
		for _, ae := range mv.AdditionalEffects {
			if ae.MoveEffect == constants.MoveEffectFlinch && ae.Chance == 100 {
				base += 3
			}
		}
	case constants.EffectConfuse:
		if mv.Target == constants.TargetFoesAndAlly {
			base += 2
		}
	case constants.EffectReflectDamage:
		if mv.Argument.ReflectDamage != nil && mv.Argument.ReflectDamage.DamageCategories == (1<<constants.DamageCategorySpecial) {
			base++
		}
	case constants.EffectRecoil:
		if mv.Argument.RecoilPercentage > 0 {
			base++
		}
	}

	// Estado no volátil (PBH: GetMoveNonVolatileStatus).
	for _, ae := range mv.AdditionalEffects {
		switch ae.MoveEffect {
		case constants.MoveEffectSleep:
			base += 1
		case constants.MoveEffectParalysis:
			base += 3
		case constants.MoveEffectBurn, constants.MoveEffectPoison:
			base += 4
		case constants.MoveEffectToxic:
			base += 5
		}
	}

	if mv.Accuracy == 0 && mv.Priority >= 0 {
		base++
	}
	if mv.Explosion && base > 0 {
		base--
	}

	for _, ae := range mv.AdditionalEffects {
		switch ae.MoveEffect {
		case constants.MoveEffectBreakScreen:
			base += 1
		case constants.MoveEffectThrash:
			if ae.Self {
				base += 3
			}
		case constants.MoveEffectWrap:
			if !ae.Self {
				base += 3
			}
		case constants.MoveEffectRecharge:
			if ae.Self {
				base += 4
			}
		case constants.MoveEffectAtkDefDown, constants.MoveEffectAtkMinus2, constants.MoveEffectDefMinus2,
			constants.MoveEffectSpdMinus2, constants.MoveEffectSpAtkMinus2, constants.MoveEffectSpDefMinus2:
			if ae.Self && (ae.Chance == 100 || ae.Chance == 0) {
				base += 2
			}
		}
	}
	return base
}

func isPlus1StatMoveEffect(eff constants.MoveEffect) bool {
	switch eff {
	case constants.MoveEffectAtkPlus1, constants.MoveEffectDefPlus1, constants.MoveEffectSpdPlus1,
		constants.MoveEffectSpAtkPlus1, constants.MoveEffectSpDefPlus1, constants.MoveEffectAccPlus1,
		constants.MoveEffectEvsPlus1, constants.MoveEffectAllStatsUp:
		return true
	default:
		return false
	}
}

func isPlus2StatMoveEffect(eff constants.MoveEffect) bool {
	switch eff {
	case constants.MoveEffectAtkPlus2, constants.MoveEffectDefPlus2, constants.MoveEffectSpdPlus2,
		constants.MoveEffectSpAtkPlus2, constants.MoveEffectSpDefPlus2, constants.MoveEffectAccPlus2,
		constants.MoveEffectEvsPlus2:
		return true
	default:
		return false
	}
}

func scoreRainMove(snap *catalog.CatalogSnapshot, move constants.Move) int16 {
	mv, ok := lookupMove(snap, move)
	if !ok {
		return 0
	}
	var pts int16
	if mv.Category != constants.DamageCategoryStatus {
		if mv.Type == constants.TypeWater {
			pts += 3
		} else if mv.Type == constants.TypeFire {
			pts -= 4
		}
	} else if move == constants.MoveWithdraw {
		pts += 3
	}
	if mv.Effect == constants.EffectWeatherBall {
		pts += 3
	} else if mv.Effect == constants.EffectSolarBeam {
		pts -= 4
	}
	if mv.AlwaysHitsInRain {
		pts += 3
	}
	return pts
}

func scoreSunMove(snap *catalog.CatalogSnapshot, move constants.Move) int16 {
	mv, ok := lookupMove(snap, move)
	if !ok {
		return 0
	}
	var pts int16
	if mv.Category != constants.DamageCategoryStatus && mv.Type == constants.TypeFire {
		pts += 3
	}
	switch mv.Effect {
	case constants.EffectSolarBeam:
		pts += 5
	case constants.EffectWeatherBall, constants.EffectSynthesis, constants.EffectMorningSun, constants.EffectMoonlight:
		pts += 3
	}
	return pts
}

func scoreSandOrHailMove(snap *catalog.CatalogSnapshot, move constants.Move) int16 {
	mv, ok := lookupMove(snap, move)
	if !ok {
		return 0
	}
	if mv.Effect == constants.EffectWeatherBall {
		return 3
	}
	if mv.Effect == constants.EffectSolarBeam {
		return -3
	}
	return 0
}

// SetDataBasedOnMove registra la puntuación y estado de un movimiento en combate link
// (PBH: BattleTv_SetDataBasedOnMove en src/battle_tv.c:580-628).
func (btv *BattleTVState) SetDataBasedOnMove(snap *catalog.CatalogSnapshot, s *bstate.BattleState, move constants.Move, weatherFlags uint16) {
	if btv == nil || s == nil || (s.BattleTypeFlags&constants.BattleTypeLink) == 0 {
		return
	}
	atk := s.BattlerAttacker
	def := s.BattlerTarget
	atkSide := battlerSide(atk)
	defSide := battlerSide(def)
	atkFlank := battlerFlank(atk)
	atkMonIdx := s.BattlerPartyIndexes[atk]
	moveSlot := GetBattlerMoveSlotID(s, atk, move)
	if moveSlot >= constants.MaxMonMoves {
		btv.Side[atkSide].FaintCause = fntOther
		return
	}

	btv.Pos[defSide][atkFlank].AttackedBy = BattleTVSlot{MonID: uint8(atkMonIdx + 1), MoveSlot: moveSlot}
	btv.Side[atkSide].UsedMoveSlot = moveSlot

	btv.AddMovePoints(snap, s, ptsMoveEffect, 0, atkSide, atkMonIdx, moveSlot, move)

	// Clima activo
	switch {
	case (weatherFlags & uint16(constants.BWeatherRain)) != 0:
		btv.AddMovePoints(snap, s, ptsRain, 0, atkSide, atkMonIdx, moveSlot, move)
	case (weatherFlags & uint16(constants.BWeatherSun)) != 0:
		btv.AddMovePoints(snap, s, ptsSun, 0, atkSide, atkMonIdx, moveSlot, move)
	case (weatherFlags & uint16(constants.BWeatherSandstorm)) != 0:
		btv.AddMovePoints(snap, s, ptsSandstorm, 0, atkSide, atkMonIdx, moveSlot, move)
	case (weatherFlags & uint16(constants.BWeatherIcyAny)) != 0:
		btv.AddMovePoints(snap, s, ptsHailSnow, 0, atkSide, atkMonIdx, moveSlot, move)
	}

	if s.BattleMons[atk].Volatiles.ChargeTimer > 0 {
		btv.AddMovePoints(snap, s, ptsElectric, 0, atkSide, atkMonIdx, moveSlot, move)
	}
	if move == constants.MoveWish {
		btv.Side[atkSide].Wish = BattleTVSlot{MonID: uint8(atkMonIdx + 1), MoveSlot: moveSlot}
	}
	if mv, ok := lookupMove(snap, move); ok && mv.Explosion {
		oppSide := atkSide ^ 1
		btv.Side[oppSide].Explosion = BattleTVSlot{MonID: uint8(atkMonIdx + 1), MoveSlot: moveSlot}
		btv.Side[oppSide].ExplosionActive = true
	}

	btv.AddMovePoints(snap, s, ptsReflect, 0, defSide, atkMonIdx, moveSlot, move)
	btv.AddMovePoints(snap, s, ptsLightScreen, 0, defSide, atkMonIdx, moveSlot, move)
	btv.AddMovePoints(snap, s, ptsWaterSport, 0, defSide, atkMonIdx, moveSlot, move)
	btv.AddMovePoints(snap, s, ptsMudSport, 0, defSide, atkMonIdx, moveSlot, move)
}

// SetDataBasedOnAnimation registra golpes diferidos de Premonición / Deseo Oculto
// (PBH: BattleTv_SetDataBasedOnAnimation en src/battle_tv.c:630-659).
func (btv *BattleTVState) SetDataBasedOnAnimation(snap *catalog.CatalogSnapshot, s *bstate.BattleState, animID uint8) {
	if btv == nil || s == nil || (s.BattleTypeFlags&constants.BattleTypeLink) == 0 {
		return
	}
	atkSide := battlerSide(s.BattlerAttacker)
	defSide := battlerSide(s.BattlerTarget)
	switch animID {
	case BAnimFutureSightHit:
		fs := btv.Side[atkSide].FutureSight
		if fs.MonID != 0 {
			btv.AddMovePoints(snap, s, ptsSetUp, 0, atkSide, uint16(fs.MonID-1), fs.MoveSlot, constants.MoveFutureSight)
			btv.Side[defSide].FaintCause = fntFutureSight
			btv.Side[defSide].FaintCauseMonID = fs.MonID
		}
	case BAnimDoomDesireHit:
		dd := btv.Side[atkSide].DoomDesire
		if dd.MonID != 0 {
			btv.AddMovePoints(snap, s, ptsSetUp, 1, atkSide, uint16(dd.MonID-1), dd.MoveSlot, constants.MoveDoomDesire)
			btv.Side[defSide].FaintCause = fntDoomDesire
			btv.Side[defSide].FaintCauseMonID = dd.MonID
		}
	}
}

// ClearExplosionFaintCause limpia el estado de explosión y causa de KO al elegir nueva acción
// (PBH: BattleTv_ClearExplosionFaintCause en src/battle_tv.c:1375-1396).
func (btv *BattleTVState) ClearExplosionFaintCause(s *bstate.BattleState) {
	if btv == nil || s == nil || (s.BattleTypeFlags&constants.BattleTypeLink) == 0 {
		return
	}
	for side := 0; side < 2; side++ {
		btv.Side[side].FaintCause = fntNone
		btv.Side[side].FaintCauseMonID = 0
		btv.Side[side].Explosion = BattleTVSlot{}
		btv.Side[side].ExplosionActive = false
	}
}

// SetDataBasedOnString procesa los mensajes de combate para puntuar eventos en Battle TV
// y dispara TrySetBattleSeminarShow en combates individuales no-link ante baja efectividad
// (PBH: BattleTv_SetDataBasedOnString en src/battle_tv.c:147-578).
func (btv *BattleTVState) SetDataBasedOnString(
	snap *catalog.CatalogSnapshot,
	eng *engine.Engine,
	tvState *TVState,
	stringID constants.StringID,
	playerName string,
	trainerID uint32,
	gameLanguage constants.Language,
) {
	if btv == nil || eng == nil || eng.S == nil {
		return
	}
	s := eng.S
	isLink := (s.BattleTypeFlags & constants.BattleTypeLink) != 0

	// En combate no-link, solo procesa baja efectividad/inmunidad para Battle Seminar.
	if !isLink {
		if stringID == constants.StringIDItdoesntaffect || stringID == constants.StringIDNotveryeffective ||
			stringID == constants.StringIDItdoesntaffecttwofoes || stringID == constants.StringIDNotveryeffectivetwofoes {
			if s.BattleMons[s.BattlerTarget].HP != 0 {
				TrySetBattleSeminarShow(snap, eng, tvState, playerName, trainerID, gameLanguage)
			}
		}
		return
	}

	atk := s.BattlerAttacker
	def := s.BattlerTarget
	atkSide := battlerSide(atk)
	defSide := battlerSide(def)
	atkFlank := battlerFlank(atk)
	defFlank := battlerFlank(def)
	atkMonIdx := s.BattlerPartyIndexes[atk]
	defMonIdx := s.BattlerPartyIndexes[def]
	move := s.CurrentMove
	moveSlot := GetBattlerMoveSlotID(s, atk, move)

	switch stringID {
	case constants.StringIDSupereffective, constants.StringIDSupereffectivetwofoes:
		btv.AddMovePoints(snap, s, ptsEffectiveness, 0, atkSide, atkMonIdx, moveSlot, move)
	case constants.StringIDNotveryeffective, constants.StringIDNotveryeffectivetwofoes:
		btv.AddMovePoints(snap, s, ptsEffectiveness, 1, atkSide, atkMonIdx, moveSlot, move)
	case constants.StringIDItdoesntaffect, constants.StringIDItdoesntaffecttwofoes:
		btv.AddMovePoints(snap, s, ptsEffectiveness, 2, atkSide, atkMonIdx, moveSlot, move)
	case constants.StringIDCriticalhit:
		btv.AddMovePoints(snap, s, ptsCriticalHit, 0, atkSide, atkMonIdx, moveSlot, move)
	case constants.StringIDPkmntransformed:
		s.Struct.AnyMonHasTransformed = true
	case constants.StringIDPkmnforesawattack:
		btv.Side[atkSide].FutureSight = BattleTVSlot{MonID: uint8(atkMonIdx + 1), MoveSlot: moveSlot}
	case constants.StringIDPkmnchosexasdestiny:
		btv.Side[atkSide].DoomDesire = BattleTVSlot{MonID: uint8(atkMonIdx + 1), MoveSlot: moveSlot}
	case constants.StringIDPkmnwishcametrue:
		w := btv.Side[atkSide].Wish
		if w.MonID != 0 {
			btv.AddMovePoints(snap, s, ptsSetUp, 3, atkSide, uint16(w.MonID-1), w.MoveSlot, constants.MoveWish)
		}
	case constants.StringIDPkmnlostppgrudge:
		g := btv.Side[defSide].Grudge
		if g.MonID != 0 {
			btv.AddMovePoints(snap, s, ptsSetUp, 4, defSide, uint16(g.MonID-1), g.MoveSlot, constants.MoveGrudge)
		}
	case constants.StringIDPkmnabsorbednutrients:
		ing := btv.Pos[atkSide][atkFlank].Ingrain
		if ing.MonID != 0 {
			btv.AddMovePoints(snap, s, ptsSetUp, 6, atkSide, uint16(ing.MonID-1), ing.MoveSlot, constants.MoveIngrain)
		}
	case constants.StringIDPkmnplantedroots:
		btv.Pos[atkSide][atkFlank].Ingrain = BattleTVSlot{MonID: uint8(atkMonIdx + 1), MoveSlot: moveSlot}
	case constants.StringIDPkmnwantsgrudge:
		btv.Side[atkSide].Grudge = BattleTVSlot{MonID: uint8(atkMonIdx + 1), MoveSlot: moveSlot}
	case constants.StringIDPkmntryingtotakefoe:
		btv.Side[atkSide].DestinyBond = BattleTVSlot{MonID: uint8(atkMonIdx + 1), MoveSlot: moveSlot}
	case constants.StringIDPkmntookfoe:
		btv.Side[defSide].FaintCause = fntDestinyBond
	case constants.StringIDPkmnlaidcurse:
		btv.Pos[defSide][defFlank].Curse = BattleTVSlot{MonID: uint8(atkMonIdx + 1), MoveSlot: moveSlot}
	case constants.StringIDPkmnafflictedbycurse:
		c := btv.Pos[atkSide][atkFlank].Curse
		if c.MonID != 0 {
			btv.AddMovePoints(snap, s, ptsStatusDmg, 0, atkSide^1, uint16(c.MonID-1), c.MoveSlot, constants.MoveCurse)
			btv.Side[atkSide].FaintCause = fntCurse
		}
	case constants.StringIDPkmnseeded:
		btv.Pos[defSide][defFlank].LeechSeed = BattleTVSlot{MonID: uint8(atkMonIdx + 1), MoveSlot: moveSlot}
	case constants.StringIDPkmnsappedbyleechseed:
		ls := btv.Pos[atkSide][atkFlank].LeechSeed
		if ls.MonID != 0 {
			btv.AddMovePoints(snap, s, ptsStatusDmg, 1, atkSide^1, uint16(ls.MonID-1), ls.MoveSlot, constants.MoveLeechSeed)
			btv.Side[atkSide].FaintCause = fntLeechSeed
		}
	case constants.StringIDPkmnwaspoisoned:
		btv.Mon[defSide][defMonIdx].Psn = BattleTVSlot{MonID: uint8(atkMonIdx + 1), MoveSlot: moveSlot}
	case constants.StringIDPkmnbadlypoisoned:
		btv.Mon[defSide][defMonIdx].BadPsn = BattleTVSlot{MonID: uint8(atkMonIdx + 1), MoveSlot: moveSlot}
	case constants.StringIDPkmnhurtbypoison:
		ps := btv.Mon[atkSide][atkMonIdx].Psn
		if ps.MonID != 0 {
			btv.AddMovePoints(snap, s, ptsStatusDmg, 2, atkSide^1, uint16(ps.MonID-1), ps.MoveSlot, constants.MoveNone)
			btv.Side[atkSide].FaintCause = fntPoison
		} else if bp := btv.Mon[atkSide][atkMonIdx].BadPsn; bp.MonID != 0 {
			btv.AddMovePoints(snap, s, ptsStatusDmg, 3, atkSide^1, uint16(bp.MonID-1), bp.MoveSlot, constants.MoveToxic)
			btv.Side[atkSide].FaintCause = fntToxic
		}
	case constants.StringIDPkmnwasburned:
		btv.Mon[defSide][defMonIdx].Brn = BattleTVSlot{MonID: uint8(atkMonIdx + 1), MoveSlot: moveSlot}
	case constants.StringIDPkmnhurtbyburn:
		br := btv.Mon[atkSide][atkMonIdx].Brn
		if br.MonID != 0 {
			btv.AddMovePoints(snap, s, ptsStatusDmg, 4, atkSide^1, uint16(br.MonID-1), br.MoveSlot, constants.MoveNone)
			btv.Side[atkSide].FaintCause = fntBurn
		}
	case constants.StringIDPkmnlockedinnightmare:
		nm := btv.Pos[atkSide][atkFlank].Nightmare
		if nm.MonID != 0 {
			btv.AddMovePoints(snap, s, ptsStatusDmg, 5, atkSide^1, uint16(nm.MonID-1), nm.MoveSlot, constants.MoveNightmare)
			btv.Side[atkSide].FaintCause = fntNightmare
		}
	case constants.StringIDPkmnhurtby:
		wr := btv.Pos[atkSide][atkFlank].Wrap
		if wr.MonID != 0 {
			btv.AddMovePoints(snap, s, ptsStatusDmg, 6, atkSide^1, uint16(wr.MonID-1), wr.MoveSlot, constants.MoveWrap)
			btv.Side[atkSide].FaintCause = fntWrap
		}
	case constants.StringIDPkmnisparalyzed:
		pr := btv.Mon[atkSide][atkMonIdx].Prlz
		if pr.MonID != 0 {
			btv.AddMovePoints(snap, s, ptsStatusSkipTurn, 0, atkSide^1, uint16(pr.MonID-1), pr.MoveSlot, constants.MoveNone)
		}
	case constants.StringIDPkmnfastasleep:
		if move != constants.MoveSnore && move != constants.MoveSleepTalk {
			sl := btv.Mon[atkSide][atkMonIdx].Slp
			if sl.MonID != 0 {
				btv.AddMovePoints(snap, s, ptsStatusSkipTurn, 0, atkSide^1, uint16(sl.MonID-1), sl.MoveSlot, constants.MoveNone)
			}
		}
	case constants.StringIDPkmnisfrozen:
		fr := btv.Mon[atkSide][atkMonIdx].Frz
		if fr.MonID != 0 {
			btv.AddMovePoints(snap, s, ptsStatusSkipTurn, 0, atkSide^1, uint16(fr.MonID-1), fr.MoveSlot, constants.MoveNone)
		}
	case constants.StringIDPkmnwasparalyzed:
		btv.Mon[defSide][defMonIdx].Prlz = BattleTVSlot{MonID: uint8(atkMonIdx + 1), MoveSlot: moveSlot}
	case constants.StringIDPkmnfellasleep:
		btv.Mon[defSide][defMonIdx].Slp = BattleTVSlot{MonID: uint8(atkMonIdx + 1), MoveSlot: moveSlot}
	case constants.StringIDPkmnwasfrozen:
		btv.Mon[defSide][defMonIdx].Frz = BattleTVSlot{MonID: uint8(atkMonIdx + 1), MoveSlot: moveSlot}
	case constants.StringIDPkmnfellinlove:
		btv.Pos[defSide][defFlank].Attract = BattleTVSlot{MonID: uint8(atkMonIdx + 1), MoveSlot: moveSlot}
	case constants.StringIDPkmnimmobilizedbylove:
		at := btv.Pos[atkSide][atkFlank].Attract
		if at.MonID != 0 {
			btv.AddMovePoints(snap, s, ptsStatusSkipTurn, 0, atkSide^1, uint16(at.MonID-1), at.MoveSlot, constants.MoveAttract)
		}
	case constants.StringIDPkmnwasconfused:
		btv.Pos[defSide][defFlank].Confusion = BattleTVSlot{MonID: uint8(atkMonIdx + 1), MoveSlot: moveSlot}
	case constants.StringIDIthurtconfusion:
		cf := btv.Pos[atkSide][atkFlank].Confusion
		if cf.MonID != 0 {
			btv.AddMovePoints(snap, s, ptsStatusSkipTurn, 0, atkSide^1, uint16(cf.MonID-1), cf.MoveSlot, constants.MoveNone)
			btv.Side[atkSide].FaintCause = fntConfusion
		}
	case constants.StringIDSpikesscattered:
		btv.Side[defSide].Spikes = BattleTVSlot{MonID: uint8(atkMonIdx + 1), MoveSlot: moveSlot}
	case constants.StringIDPkmnhurtbyspikes:
		sp := btv.Side[atkSide].Spikes
		if sp.MonID != 0 {
			btv.AddMovePoints(snap, s, ptsSpikes, 0, atkSide^1, uint16(sp.MonID-1), sp.MoveSlot, constants.MoveSpikes)
			btv.Side[atkSide].FaintCause = fntSpikes
		}
	case constants.StringIDPkmnflinched:
		btv.AddMovePoints(snap, s, ptsFlinched, 0, defSide, defMonIdx, btv.Side[defSide].UsedMoveSlot, move)
	case constants.StringIDThewallshattered:
		btv.AddMovePoints(snap, s, ptsBreakWall, 0, atkSide, atkMonIdx, moveSlot, move)
	case constants.StringIDPkmncoveredbyveil:
		btv.Side[atkSide].Safeguard = BattleTVSlot{MonID: uint8(atkMonIdx + 1), MoveSlot: moveSlot}
	case constants.StringIDPkmnusedsafeguard:
		sg := btv.Side[defSide].Safeguard
		if sg.MonID != 0 {
			btv.AddMovePoints(snap, s, ptsSafeguard, 0, defSide, uint16(sg.MonID-1), sg.MoveSlot, constants.MoveSafeguard)
		}
	case constants.StringIDPkmnsafeguardexpired:
		btv.Side[atkSide].Safeguard = BattleTVSlot{}
	case constants.StringIDPkmnshroudedinmist:
		btv.Side[atkSide].Mist = BattleTVSlot{MonID: uint8(atkMonIdx + 1), MoveSlot: moveSlot}
	case constants.StringIDPkmnprotectedbymist:
		ms := btv.Side[defSide].Mist
		if ms.MonID != 0 {
			btv.AddMovePoints(snap, s, ptsMist, 0, defSide, uint16(ms.MonID-1), ms.MoveSlot, constants.MoveMist)
		}
	case constants.StringIDPkmnraiseddef:
		btv.Side[atkSide].Reflect = BattleTVSlot{MonID: uint8(atkMonIdx + 1), MoveSlot: moveSlot}
	case constants.StringIDPkmnraisedspdef:
		btv.Side[atkSide].LightScreen = BattleTVSlot{MonID: uint8(atkMonIdx + 1), MoveSlot: moveSlot}
	case constants.StringIDFireweakened:
		btv.Pos[atkSide][atkFlank].WaterSport = BattleTVSlot{MonID: uint8(atkMonIdx + 1), MoveSlot: moveSlot}
	case constants.StringIDElectricityweakened:
		btv.Pos[atkSide][atkFlank].MudSport = BattleTVSlot{MonID: uint8(atkMonIdx + 1), MoveSlot: moveSlot}
	case constants.StringIDPkmnhitwithrecoil, constants.StringIDPkmncrashed:
		btv.Side[atkSide].FaintCause = fntRecoil
	case constants.StringIDReturnmon:
		btv.Pos[atkSide][atkFlank].WaterSport = BattleTVSlot{}
		btv.Pos[atkSide][atkFlank].MudSport = BattleTVSlot{}
	case constants.StringIDBattlerfainted:
		btv.addPointsOnFainting(snap, s, def)
		btv.Pos[defSide][defFlank].WaterSport = BattleTVSlot{}
		btv.Pos[defSide][defFlank].MudSport = BattleTVSlot{}
	}
}

func (btv *BattleTVState) addPointsOnFainting(snap *catalog.CatalogSnapshot, s *bstate.BattleState, fainted constants.BattlerID) {
	fSide := battlerSide(fainted)
	fFlank := battlerFlank(fainted)
	oppSide := fSide ^ 1
	cause := btv.Side[fSide].FaintCause
	switch cause {
	case fntNone:
		if btv.Side[fSide].ExplosionActive && btv.Side[fSide].Explosion.MonID != 0 {
			ex := btv.Side[fSide].Explosion
			btv.AddMovePoints(snap, s, ptsFaint, 0, oppSide, uint16(ex.MonID-1), ex.MoveSlot, constants.MoveExplosion)
		} else {
			ab := btv.Pos[fSide][fFlank].AttackedBy
			if ab.MonID != 0 {
				btv.AddMovePoints(snap, s, ptsFaint, 0, oppSide, uint16(ab.MonID-1), ab.MoveSlot, s.CurrentMove)
			}
		}
	case fntFutureSight:
		fs := btv.Side[oppSide].FutureSight
		if fs.MonID != 0 {
			btv.AddMovePoints(snap, s, ptsFaintSetUp, 0, oppSide, uint16(fs.MonID-1), fs.MoveSlot, constants.MoveFutureSight)
		}
	case fntDoomDesire:
		dd := btv.Side[oppSide].DoomDesire
		if dd.MonID != 0 {
			btv.AddMovePoints(snap, s, ptsFaintSetUp, 0, oppSide, uint16(dd.MonID-1), dd.MoveSlot, constants.MoveDoomDesire)
		}
	case fntDestinyBond:
		db := btv.Side[oppSide].DestinyBond
		if db.MonID != 0 {
			btv.AddMovePoints(snap, s, ptsFaintSetUp, 0, oppSide, uint16(db.MonID-1), db.MoveSlot, constants.MoveDestinyBond)
		}
	default:
		btv.Side[fSide].FaintCause = fntNone
	}
}

// TryPutLinkBattleTvShowOnAir selecciona al mejor Pokémon y movimiento del jugador y al de peor puntuación del rival
// tras ganar un combate link y emite TVSHOW_BATTLE_UPDATE (PBH: TryPutLinkBattleTvShowOnAir en src/battle_tv.c:661-755).
func (btv *BattleTVState) TryPutLinkBattleTvShowOnAir(
	s *bstate.BattleState,
	tvState *TVState,
	opponentName string,
	opponentLang constants.Language,
	playerName string,
	trainerID uint32,
	gameLanguage constants.Language,
) bool {
	if btv == nil || s == nil || tvState == nil {
		return false
	}
	if s.Struct.AnyMonHasTransformed || (s.BattleTypeFlags&constants.BattleTypeLink) == 0 {
		return false
	}
	if s.PlayerParty == nil || s.EnemyParty == nil {
		return false
	}
	countParty := func(p *[constants.PartySize]entity.Pokemon) int {
		n := 0
		for i := 0; i < constants.PartySize; i++ {
			if p[i].Box.Species != constants.SpeciesNone && !p[i].Box.IsEgg {
				n++
			}
		}
		return n
	}
	countPlayer := countParty(s.PlayerParty)
	countOpponent := countParty(s.EnemyParty)
	if countPlayer == 0 || countPlayer != countOpponent {
		return false
	}

	// Mejor Pokémon del jugador (mayor suma de puntos de sus 4 movimientos).
	playerBestSum := int16(0)
	playerBestIdx := 0
	for i := 0; i < countPlayer; i++ {
		var sum int16
		for j := 0; j < constants.MaxMonMoves; j++ {
			sum += btv.Points[0][i*constants.MaxMonMoves+j]
		}
		if playerBestSum < sum {
			playerBestSum = sum
			playerBestIdx = i
		}
	}

	// Pokémon rival con menor suma de puntos (desempate por mayor EXP).
	oppBestSum := int16(0x7FFF)
	oppBestIdx := 0
	for i := 0; i < countOpponent; i++ {
		var sum int16
		for j := 0; j < constants.MaxMonMoves; j++ {
			sum += btv.Points[1][i*constants.MaxMonMoves+j]
		}
		if oppBestSum > sum || (oppBestSum == sum && s.EnemyParty[i].Box.Experience > s.EnemyParty[oppBestIdx].Box.Experience) {
			oppBestSum = sum
			oppBestIdx = i
		}
	}

	// Mejor movimiento del mejor Pokémon del jugador.
	bestMovePts := int16(-0x7FFF)
	bestMoveSlot := 0
	for j := 0; j < constants.MaxMonMoves; j++ {
		pts := btv.Points[0][playerBestIdx*constants.MaxMonMoves+j]
		if bestMovePts < pts {
			bestMovePts = pts
			bestMoveSlot = j
		}
	}

	bestMove := s.PlayerParty[playerBestIdx].Box.Moves[bestMoveSlot]
	if playerBestSum == 0 || bestMove == constants.MoveNone {
		return false
	}

	bType := TVBattleTypeSingle
	if (s.BattleTypeFlags & constants.BattleTypeMulti) != 0 {
		bType = TVBattleTypeMulti
	} else if (s.BattleTypeFlags & constants.BattleTypeDouble) != 0 {
		bType = TVBattleTypeDouble
	}

	return tvState.PutBattleUpdateOnTheAir(
		opponentName,
		opponentLang,
		bestMove,
		s.PlayerParty[playerBestIdx].Box.Species,
		s.EnemyParty[oppBestIdx].Box.Species,
		bType,
		playerName,
		trainerID,
		gameLanguage,
	)
}

// TrySetBattleSeminarShow evalúa si el jugador tenía un movimiento de mayor daño que el elegido
// usando engine.CalculateMoveDamage (PBH: TrySetBattleSeminarShow en src/battle_tv.c:1256-1373).
func TrySetBattleSeminarShow(
	snap *catalog.CatalogSnapshot,
	eng *engine.Engine,
	tvState *TVState,
	playerName string,
	trainerID uint32,
	gameLanguage constants.Language,
) bool {
	if snap == nil || eng == nil || eng.S == nil || tvState == nil {
		return false
	}
	s := eng.S
	if (s.BattleTypeFlags & (constants.BattleTypeDouble | constants.BattleTypeLink | constants.BattleTypeRecordedLink |
		constants.BattleTypePalace | constants.BattleTypePike | constants.BattleTypePyramid)) != 0 {
		return false
	}
	atk := s.BattlerAttacker
	def := s.BattlerTarget
	if battlerSide(atk) != 0 {
		return false
	}
	if s.BattleMons[atk].StatStages[constants.StatAcc] < constants.DefaultStatStage ||
		s.BattleMons[def].StatStages[constants.StatEvasion] > constants.DefaultStatStage {
		return false
	}
	curMove := s.CurrentMove
	if curMove == constants.MoveHiddenPower || curMove == constants.MoveWeatherBall || variableDmgMoves[curMove] {
		return false
	}
	mvInfo, ok := lookupMove(snap, curMove)
	if !ok || mvInfo.Category == constants.DamageCategoryStatus {
		return false
	}

	mon := s.GetBattlerMon(atk)
	if mon == nil {
		return false
	}
	chosenSlot := int(GetBattlerMoveSlotID(s, atk, curMove))
	if chosenSlot >= constants.MaxMonMoves {
		return false
	}

	actualDmg := int32(s.Struct.MoveDamage[def])
	bestDmg := actualDmg
	bestMove := constants.MoveNone

	for i := 0; i < constants.MaxMonMoves; i++ {
		if i == chosenSlot {
			continue
		}
		cand := mon.Box.Moves[i]
		if cand == constants.MoveNone || variableDmgMoves[cand] {
			continue
		}
		cInfo, okC := lookupMove(snap, cand)
		if !okC || cInfo.Category == constants.DamageCategoryStatus {
			continue
		}
		var dmg int32
		if cand == constants.MovePsywave {
			dmg = int32(s.BattleMons[atk].Level) / 2
		} else {
			ctx := bstate.BattleContext{
				BattlerAtk: atk,
				BattlerDef: def,
				Move:       cand,
			}
			if cand == constants.MoveMagnitude {
				ctx.FixedBasePower = 10
			}
			dmg = eng.CalculateMoveDamage(&ctx)
			if dmg == 0 && ctx.TypeEffectivenessModifier != 0 {
				dmg = 1
			}
		}
		if dmg > bestDmg {
			bestDmg = dmg
			bestMove = cand
		}
	}

	if bestMove == constants.MoveNone {
		return false
	}
	return tvState.TryPutBattleSeminarOnAir(
		s.BattleMons[def].Species,
		s.BattleMons[atk].Species,
		chosenSlot,
		mon.Box.Moves,
		bestMove,
		playerName,
		trainerID,
		gameLanguage,
	)
}
