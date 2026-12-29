// PBH Ref: src/battle_util.c (CalculateMoveDamage, CalcTypeEffectivenessMultiplier, CalcCritChanceStage, DoFixedDamageMoveCalc, gNaturalGiftTable), src/battle_main.c (GetDynamicMoveType, SetTypeBeforeUsingMove), src/data/types_info.h (gTypeEffectivenessTable)
package engine

import (
	"math"

	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/mathutil"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/economy/bag"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

// PercentToUQ4_12 convierte un porcentaje entero a UQ4.12 redondeando al más cercano (PBH: PercentToUQ4_12 en src/battle_util.c:967).
func PercentToUQ4_12(percent uint32) mathutil.UQ4_12 {
	return mathutil.UQ4_12((4096*percent + 50) / 100)
}

// PercentToUQ4_12Floored convierte un porcentaje entero a UQ4.12 truncando hacia abajo (PBH: PercentToUQ4_12_Floored en src/battle_util.c:972).
func PercentToUQ4_12Floored(percent uint32) mathutil.UQ4_12 {
	return mathutil.UQ4_12((4096 * percent) / 100)
}

// PercentToUQ4_12AddOne devuelve 1.0 + PercentToUQ4_12(percent) (PBH: PercentToUQ4_12AddOne en src/battle_util.c:977).
func PercentToUQ4_12AddOne(percent uint32) mathutil.UQ4_12 {
	return mathutil.UQ4_12Add(mathutil.UQ4_12One, PercentToUQ4_12(percent))
}

// Tablas estáticas encapsuladas (cero var exportados mutables).
var (
	statStageRatios = [constants.MaxStatStage + 1][2]uint8{
		{10, 40}, // -6 (0.25)
		{10, 35}, // -5 (0.28)
		{10, 30}, // -4 (0.33)
		{10, 25}, // -3 (0.40)
		{10, 20}, // -2 (0.50)
		{10, 15}, // -1 (0.66)
		{10, 10}, //  0 (1.00)
		{15, 10}, // +1 (1.50)
		{20, 10}, // +2 (2.00)
		{25, 10}, // +3 (2.50)
		{30, 10}, // +4 (3.00)
		{35, 10}, // +5 (3.50)
		{40, 10}, // +6 (4.00)
	}

	flailHPScaleToPowerTable = [...]uint8{
		1, 200,
		4, 150,
		9, 100,
		16, 80,
		32, 40,
		48, 20,
	}

	weightToDamageTable = [...]uint16{
		100, 20,
		250, 40,
		500, 60,
		1000, 80,
		2000, 100,
		0xFFFF, 0xFFFF,
	}

	speedDiffPowerTable = [...]uint8{40, 60, 80, 120, 150}
	heatCrashPowerTable = [...]uint8{40, 40, 60, 80, 100, 120}
	trumpCardPowerTable = [...]uint8{200, 80, 60, 50, 40}

	gen7CriticalHitOdds = [...]uint32{24, 8, 2, 1, 1}
	gen6CriticalHitOdds = [...]uint32{16, 8, 2, 1, 1}
	criticalHitOdds     = [...]uint32{16, 8, 4, 3, 2}
	gen2CriticalHitOdds = [...]uint32{17, 32, 64, 85, 128}
)

// StatStageRatio devuelve el par (numerador, denominador) para un nivel de estadística [0..12] (PBH: gStatStageRatios).
func StatStageRatio(stage int8) (uint32, uint32) {
	if stage < 0 {
		stage = 0
	} else if int(stage) >= len(statStageRatios) {
		stage = int8(len(statStageRatios) - 1)
	}
	return uint32(statStageRatios[stage][0]), uint32(statStageRatios[stage][1])
}

// naturalGiftTable replica gNaturalGiftTable en src/battle_util.c:6108-6176 indexada por ItemID.
var naturalGiftByItem = map[constants.Item]state.TypePower{
	constants.ItemCheriBerry:   {Type: constants.TypeFire, Power: 80},
	constants.ItemChestoBerry:  {Type: constants.TypeWater, Power: 80},
	constants.ItemPechaBerry:   {Type: constants.TypeElectric, Power: 80},
	constants.ItemRawstBerry:   {Type: constants.TypeGrass, Power: 80},
	constants.ItemAspearBerry:  {Type: constants.TypeIce, Power: 80},
	constants.ItemLeppaBerry:   {Type: constants.TypeFighting, Power: 80},
	constants.ItemOranBerry:    {Type: constants.TypePoison, Power: 80},
	constants.ItemPersimBerry:  {Type: constants.TypeGround, Power: 80},
	constants.ItemLumBerry:     {Type: constants.TypeFlying, Power: 80},
	constants.ItemSitrusBerry:  {Type: constants.TypePsychic, Power: 80},
	constants.ItemFigyBerry:    {Type: constants.TypeBug, Power: 80},
	constants.ItemWikiBerry:    {Type: constants.TypeRock, Power: 80},
	constants.ItemMagoBerry:    {Type: constants.TypeGhost, Power: 80},
	constants.ItemAguavBerry:   {Type: constants.TypeDragon, Power: 80},
	constants.ItemIapapaBerry:  {Type: constants.TypeDark, Power: 80},
	constants.ItemRazzBerry:    {Type: constants.TypeSteel, Power: 80},
	constants.ItemOccaBerry:    {Type: constants.TypeFire, Power: 80},
	constants.ItemPasshoBerry:  {Type: constants.TypeWater, Power: 80},
	constants.ItemWacanBerry:   {Type: constants.TypeElectric, Power: 80},
	constants.ItemRindoBerry:   {Type: constants.TypeGrass, Power: 80},
	constants.ItemYacheBerry:   {Type: constants.TypeIce, Power: 80},
	constants.ItemChopleBerry:  {Type: constants.TypeFighting, Power: 80},
	constants.ItemKebiaBerry:   {Type: constants.TypePoison, Power: 80},
	constants.ItemShucaBerry:   {Type: constants.TypeGround, Power: 80},
	constants.ItemCobaBerry:    {Type: constants.TypeFlying, Power: 80},
	constants.ItemPayapaBerry:  {Type: constants.TypePsychic, Power: 80},
	constants.ItemTangaBerry:   {Type: constants.TypeBug, Power: 80},
	constants.ItemChartiBerry:  {Type: constants.TypeRock, Power: 80},
	constants.ItemKasibBerry:   {Type: constants.TypeGhost, Power: 80},
	constants.ItemHabanBerry:   {Type: constants.TypeDragon, Power: 80},
	constants.ItemColburBerry:  {Type: constants.TypeDark, Power: 80},
	constants.ItemBabiriBerry:  {Type: constants.TypeSteel, Power: 80},
	constants.ItemChilanBerry:  {Type: constants.TypeNormal, Power: 80},
	constants.ItemRoseliBerry:  {Type: constants.TypeFairy, Power: 80},
	constants.ItemBlukBerry:    {Type: constants.TypeFire, Power: 90},
	constants.ItemNanabBerry:   {Type: constants.TypeWater, Power: 90},
	constants.ItemWepearBerry:  {Type: constants.TypeElectric, Power: 90},
	constants.ItemPinapBerry:   {Type: constants.TypeGrass, Power: 90},
	constants.ItemPomegBerry:   {Type: constants.TypeIce, Power: 90},
	constants.ItemKelpsyBerry:  {Type: constants.TypeFighting, Power: 90},
	constants.ItemQualotBerry:  {Type: constants.TypePoison, Power: 90},
	constants.ItemHondewBerry:  {Type: constants.TypeGround, Power: 90},
	constants.ItemGrepaBerry:   {Type: constants.TypeFlying, Power: 90},
	constants.ItemTamatoBerry:  {Type: constants.TypePsychic, Power: 90},
	constants.ItemCornnBerry:   {Type: constants.TypeBug, Power: 90},
	constants.ItemMagostBerry:  {Type: constants.TypeRock, Power: 90},
	constants.ItemRabutaBerry:  {Type: constants.TypeGhost, Power: 90},
	constants.ItemNomelBerry:   {Type: constants.TypeDragon, Power: 90},
	constants.ItemSpelonBerry:  {Type: constants.TypeDark, Power: 90},
	constants.ItemPamtreBerry:  {Type: constants.TypeSteel, Power: 90},
	constants.ItemWatmelBerry:  {Type: constants.TypeFire, Power: 100},
	constants.ItemDurinBerry:   {Type: constants.TypeWater, Power: 100},
	constants.ItemBelueBerry:   {Type: constants.TypeElectric, Power: 100},
	constants.ItemLiechiBerry:  {Type: constants.TypeGrass, Power: 100},
	constants.ItemGanlonBerry:  {Type: constants.TypeIce, Power: 100},
	constants.ItemSalacBerry:   {Type: constants.TypeFighting, Power: 100},
	constants.ItemPetayaBerry:  {Type: constants.TypePoison, Power: 100},
	constants.ItemApicotBerry:  {Type: constants.TypeGround, Power: 100},
	constants.ItemLansatBerry:  {Type: constants.TypeFlying, Power: 100},
	constants.ItemStarfBerry:   {Type: constants.TypePsychic, Power: 100},
	constants.ItemEnigmaBerry:  {Type: constants.TypeBug, Power: 100},
	constants.ItemMicleBerry:   {Type: constants.TypeRock, Power: 100},
	constants.ItemCustapBerry:  {Type: constants.TypeGhost, Power: 100},
	constants.ItemJabocaBerry:  {Type: constants.TypeDragon, Power: 100},
	constants.ItemRowapBerry:   {Type: constants.TypeDark, Power: 100},
	constants.ItemKeeBerry:     {Type: constants.TypeFairy, Power: 100},
	constants.ItemMarangaBerry: {Type: constants.TypeDark, Power: 100},
}

// GetNaturalGiftData devuelve el tipo y potencia de Don Natural para una baya (PBH: gNaturalGiftTable).
func GetNaturalGiftData(item constants.Item) (state.TypePower, bool) {
	tp, ok := naturalGiftByItem[item]
	return tp, ok
}

// --- Tabla de efectividad de tipos (src/data/types_info.h:15-38) ---

const (
	eff0  mathutil.UQ4_12 = 0
	eff05 mathutil.UQ4_12 = 2048 // UQ_4_12(0.5)
	eff1  mathutil.UQ4_12 = 4096 // UQ_4_12(1.0)
	eff2  mathutil.UQ4_12 = 8192 // UQ_4_12(2.0)
)

// baseTypeChart contiene la tabla Gen 6+ de src/data/types_info.h; las 5 diferencias generacionales
// se aplican dinámicamente en RawTypeModifier según BattleCfg.UpdatedTypeMatchups.
var baseTypeChart = [constants.NumberOfMonTypes][constants.NumberOfMonTypes]mathutil.UQ4_12{
	constants.TypeNone:     {eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1},
	constants.TypeNormal:   {eff1, eff1, eff1, eff1, eff1, eff1, eff05, eff1, eff0, eff05, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1},
	constants.TypeFighting: {eff1, eff2, eff1, eff05, eff05, eff1, eff2, eff05, eff0, eff2, eff1, eff1, eff1, eff1, eff1, eff05, eff2, eff1, eff2, eff05, eff1},
	constants.TypeFlying:   {eff1, eff1, eff2, eff1, eff1, eff1, eff05, eff2, eff1, eff05, eff1, eff1, eff1, eff2, eff05, eff1, eff1, eff1, eff1, eff1, eff1},
	constants.TypePoison:   {eff1, eff1, eff1, eff1, eff05, eff05, eff05, eff1, eff05, eff0, eff1, eff1, eff1, eff2, eff1, eff1, eff1, eff1, eff1, eff2, eff1},
	constants.TypeGround:   {eff1, eff1, eff1, eff0, eff2, eff1, eff2, eff05, eff1, eff2, eff1, eff2, eff1, eff05, eff2, eff1, eff1, eff1, eff1, eff1, eff1},
	constants.TypeRock:     {eff1, eff1, eff05, eff2, eff1, eff05, eff1, eff2, eff1, eff05, eff1, eff2, eff1, eff1, eff1, eff1, eff2, eff1, eff1, eff1, eff1},
	constants.TypeBug:      {eff1, eff1, eff05, eff05, eff05, eff1, eff1, eff1, eff05, eff05, eff1, eff05, eff1, eff2, eff1, eff2, eff1, eff1, eff2, eff05, eff1},
	constants.TypeGhost:    {eff1, eff0, eff1, eff1, eff1, eff1, eff1, eff1, eff2, eff1, eff1, eff1, eff1, eff1, eff1, eff2, eff1, eff1, eff05, eff1, eff1},
	constants.TypeSteel:    {eff1, eff1, eff1, eff1, eff1, eff1, eff2, eff1, eff1, eff05, eff1, eff05, eff05, eff1, eff05, eff1, eff2, eff1, eff1, eff2, eff1},
	constants.TypeMystery:  {eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1},
	constants.TypeFire:     {eff1, eff1, eff1, eff1, eff1, eff1, eff05, eff2, eff1, eff2, eff1, eff05, eff05, eff2, eff1, eff1, eff2, eff05, eff1, eff1, eff1},
	constants.TypeWater:    {eff1, eff1, eff1, eff1, eff1, eff2, eff2, eff1, eff1, eff1, eff1, eff2, eff05, eff05, eff1, eff1, eff1, eff05, eff1, eff1, eff1},
	constants.TypeGrass:    {eff1, eff1, eff1, eff05, eff05, eff2, eff2, eff05, eff1, eff05, eff1, eff05, eff2, eff05, eff1, eff1, eff1, eff05, eff1, eff1, eff1},
	constants.TypeElectric: {eff1, eff1, eff1, eff2, eff1, eff0, eff1, eff1, eff1, eff1, eff1, eff1, eff2, eff05, eff05, eff1, eff1, eff05, eff1, eff1, eff1},
	constants.TypePsychic:  {eff1, eff1, eff2, eff1, eff2, eff1, eff1, eff1, eff1, eff05, eff1, eff1, eff1, eff1, eff1, eff05, eff1, eff1, eff0, eff1, eff1},
	constants.TypeIce:      {eff1, eff1, eff1, eff2, eff1, eff2, eff1, eff1, eff1, eff05, eff1, eff05, eff05, eff2, eff1, eff1, eff05, eff2, eff1, eff1, eff1},
	constants.TypeDragon:   {eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff05, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff2, eff1, eff0, eff1},
	constants.TypeDark:     {eff1, eff1, eff05, eff1, eff1, eff1, eff1, eff1, eff2, eff1, eff1, eff1, eff1, eff1, eff1, eff2, eff1, eff1, eff05, eff05, eff1},
	constants.TypeFairy:    {eff1, eff1, eff2, eff1, eff05, eff1, eff1, eff1, eff1, eff05, eff1, eff05, eff1, eff1, eff1, eff1, eff1, eff2, eff2, eff1, eff1},
	constants.TypeStellar:  {eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1, eff1},
}

// RawTypeModifier consulta gTypeEffectivenessTable[atkType][defType] respetando B_UPDATED_TYPE_MATCHUPS
// (PBH: src/data/types_info.h:9-38).
func (e *Engine) RawTypeModifier(atkType, defType constants.Type) mathutil.UQ4_12 {
	if atkType >= constants.NumberOfMonTypes || defType >= constants.NumberOfMonTypes {
		return eff1
	}
	gen := e.S.BattleCfg.UpdatedTypeMatchups
	if (atkType == constants.TypeGhost || atkType == constants.TypeDark) && defType == constants.TypeSteel && gen < constants.Gen6 {
		return eff05
	}
	if gen < constants.Gen2 {
		switch {
		case atkType == constants.TypeBug && defType == constants.TypePoison:
			return eff2
		case atkType == constants.TypePoison && defType == constants.TypeBug:
			return eff2
		case atkType == constants.TypeGhost && defType == constants.TypePsychic:
			return eff0
		case atkType == constants.TypeIce && defType == constants.TypeFire:
			return eff1
		}
	}
	return baseTypeChart[atkType][defType]
}

func getInverseTypeMultiplier(mult mathutil.UQ4_12) mathutil.UQ4_12 {
	switch mult {
	case eff0, eff05:
		return eff2
	case eff2:
		return eff05
	default:
		return eff1
	}
}

// IsInverseBattle indica si el combate inverso está activo (PBH: FlagGet(B_FLAG_INVERSE_BATTLE)).
func (e *Engine) IsInverseBattle() bool {
	return e.S.BattleCfg.FlagInverseBattle != 0 && e.worldFlagGet(e.S.BattleCfg.FlagInverseBattle)
}

// GetTypeModifier devuelve el multiplicador de tabla de tipos aplicando Combate Inverso si aplica
// (PBH: GetTypeModifier en src/battle_util.c:8452-8457).
func (e *Engine) GetTypeModifier(atkType, defType constants.Type) mathutil.UQ4_12 {
	raw := e.RawTypeModifier(atkType, defType)
	if e.IsInverseBattle() {
		return getInverseTypeMultiplier(raw)
	}
	return raw
}

func (e *Engine) mulByTypeEffectiveness(ctx *state.BattleContext, modifier *mathutil.UQ4_12, defType constants.Type) {
	s := e.S
	mod := e.GetTypeModifier(ctx.MoveType, defType)

	if mod == eff0 && ctx.HoldEffectDef == constants.HoldEffectRingTarget {
		mod = eff1
		if ctx.UpdateFlags {
			s.RecordItemEffectBattle(ctx.BattlerDef, constants.HoldEffectRingTarget)
		}
	} else if (ctx.MoveType == constants.TypeFighting || ctx.MoveType == constants.TypeNormal) &&
		defType == constants.TypeGhost && s.BattleMons[ctx.BattlerDef].Volatiles.Foresight && mod == eff0 {
		mod = eff1
	} else if (ctx.MoveType == constants.TypeFighting || ctx.MoveType == constants.TypeNormal) &&
		defType == constants.TypeGhost &&
		(ctx.AbilityAtk == constants.AbilityScrappy || ctx.AbilityAtk == constants.AbilityMindsEye) && mod == eff0 {
		mod = eff1
		if ctx.UpdateFlags {
			s.RecordAbilityBattle(ctx.BattlerAtk, ctx.AbilityAtk)
		}
	}

	if ctx.MoveType == constants.TypePsychic && defType == constants.TypeDark &&
		s.BattleMons[ctx.BattlerDef].Volatiles.MiracleEye && mod == eff0 {
		mod = eff1
	}
	if s.Snap != nil && s.Snap.GetMoveEffect(ctx.Move) == constants.EffectSuperEffectiveOnArg &&
		defType == s.Snap.GetMoveArgType(ctx.Move) && !ctx.IsAnticipation {
		mod = eff2
	}
	if ctx.MoveType == constants.TypeGround && defType == constants.TypeFlying &&
		e.IsBattlerGrounded(ctx.BattlerDef, ctx.AbilityDef, ctx.HoldEffectDef) && mod == eff0 {
		mod = eff1
	}
	if ctx.MoveType == constants.TypeStellar && e.GetActiveGimmick(ctx.BattlerDef) == state.GimmickTera {
		mod = eff2
	}

	if (ctx.Weather&constants.BWeatherStrongWinds) != 0 && !ctx.IsAnticipation {
		if defType == constants.TypeFlying && mod >= eff2 {
			mod = eff1
		}
	}

	if s.SpecialStatuses[ctx.BattlerDef].DistortedTypeMatchups ||
		(mod > eff0 && e.ShouldTeraShellDistortTypeMatchups(ctx.Move, ctx.BattlerDef, ctx.AbilityDef)) {
		mod = eff05
		if ctx.UpdateFlags {
			s.RecordAbilityBattle(ctx.BattlerDef, ctx.AbilityDef)
			s.SpecialStatuses[ctx.BattlerDef].DistortedTypeMatchups = true
			s.SpecialStatuses[ctx.BattlerDef].TeraShellAbilityDone = true
		}
	}

	*modifier = mathutil.UQ4_12Multiply(*modifier, mod)
}

func (e *Engine) tryNoticeIllusionInTypeEffectiveness(
	move constants.Move,
	moveType constants.Type,
	battlerAtk, battlerDef constants.BattlerID,
	resultingModifier mathutil.UQ4_12,
	illusionSpecies constants.SpeciesID,
) {
	s := e.S
	if s.Snap == nil {
		return
	}
	sp, ok := s.Snap.Species[illusionSpecies]
	if !ok {
		return
	}
	presumed := eff1
	ctx := state.BattleContext{
		BattlerAtk:    battlerAtk,
		BattlerDef:    battlerDef,
		Move:          move,
		ChosenMove:    move,
		MoveType:      moveType,
		UpdateFlags:   false,
		AbilityAtk:    e.GetBattlerAbility(battlerAtk),
		AbilityDef:    constants.AbilityIllusion,
		HoldEffectAtk: e.GetBattlerHoldEffect(battlerAtk),
		HoldEffectDef: e.GetBattlerHoldEffect(battlerDef),
	}
	e.mulByTypeEffectiveness(&ctx, &presumed, sp.Types[0])
	if sp.Types[1] != sp.Types[0] {
		e.mulByTypeEffectiveness(&ctx, &presumed, sp.Types[1])
	}
	if presumed != resultingModifier {
		s.RecordAbilityBattle(battlerDef, constants.AbilityIllusion)
	}
}

// UpdateMoveResultFlags actualiza los bits de efectividad en resultFlags (PBH: UpdateMoveResultFlags en src/battle_util.c:8255-8276).
func (e *Engine) UpdateMoveResultFlags(modifier mathutil.UQ4_12, resultFlags *constants.MoveResult) {
	switch {
	case modifier == eff0:
		*resultFlags |= constants.MoveResultDoesntAffectFoe
		*resultFlags &^= constants.MoveResultNotVeryEffective | constants.MoveResultSuperEffective
		e.S.Struct.BlunderPolicy = false
	case modifier == eff1:
		*resultFlags &^= constants.MoveResultNotVeryEffective | constants.MoveResultSuperEffective | constants.MoveResultDoesntAffectFoe
	case modifier > eff1:
		*resultFlags |= constants.MoveResultSuperEffective
		*resultFlags &^= constants.MoveResultNotVeryEffective | constants.MoveResultDoesntAffectFoe
	default:
		*resultFlags |= constants.MoveResultNotVeryEffective
		*resultFlags &^= constants.MoveResultSuperEffective | constants.MoveResultDoesntAffectFoe
	}
}

func (e *Engine) calcTypeEffectivenessMultiplierInternal(ctx *state.BattleContext, modifier mathutil.UQ4_12) mathutil.UQ4_12 {
	s := e.S
	types := e.GetBattlerTypes(ctx.BattlerDef, false)

	e.mulByTypeEffectiveness(ctx, &modifier, types[0])
	if types[1] != types[0] {
		e.mulByTypeEffectiveness(ctx, &modifier, types[1])
	}
	if types[2] != constants.TypeMystery && types[2] != types[1] && types[2] != types[0] {
		e.mulByTypeEffectiveness(ctx, &modifier, types[2])
	}
	if ctx.MoveType == constants.TypeFire && s.BattleMons[ctx.BattlerDef].Volatiles.TarShot {
		modifier = mathutil.UQ4_12Multiply(modifier, eff2)
	}
	if ctx.UpdateFlags {
		if illusionSpecies := e.GetIllusionMonSpecies(ctx.BattlerDef); illusionSpecies != constants.SpeciesNone {
			e.tryNoticeIllusionInTypeEffectiveness(ctx.Move, ctx.MoveType, ctx.BattlerAtk, ctx.BattlerDef, modifier, illusionSpecies)
		}
	}

	var moveEffect constants.BattleMoveEffects
	var moveCat constants.DamageCategory
	var movePower uint16
	var moveBaseType constants.Type
	if s.Snap != nil {
		moveEffect = s.Snap.GetMoveEffect(ctx.Move)
		moveCat = s.Snap.GetMoveCategory(ctx.Move)
		movePower = s.Snap.GetMovePower(ctx.Move)
		moveBaseType = s.Snap.GetMoveType(ctx.Move)
	}

	isPresentHealing := moveEffect == constants.EffectPresent && s.Struct.PresentBasePower == 0
	ignoreTypeCalc := isPresentHealing || moveCat == constants.DamageCategoryStatus
	if ignoreTypeCalc && ctx.Move != constants.MoveThunderWave {
		modifier = eff1
		if s.BattleCfg.GlareGhost < constants.Gen4 && ctx.Move == constants.MoveGlare && state.HasAnyType(types, constants.TypeGhost) {
			modifier = eff0
		}
	} else if ctx.MoveType == constants.TypeGround &&
		!e.IsBattlerGroundedInverseCheck(ctx.BattlerDef, ctx.AbilityDef, ctx.HoldEffectDef, e.IsInverseBattle(), ctx.IsAnticipation) &&
		!(s.Snap != nil && s.Snap.MoveIgnoresTypeIfFlyingAndUngrounded(ctx.Move)) {
		modifier = eff0
		if ctx.UpdateFlags && ctx.AbilityDef == constants.AbilityLevitate {
			s.Struct.MoveResultFlags[ctx.BattlerDef] |= constants.MoveResultMissed | constants.MoveResultDoesntAffectFoe
			s.LastUsedAbility = constants.AbilityLevitate
			ctx.AbilityBlocked = true
			s.RecordAbilityBattle(ctx.BattlerDef, constants.AbilityLevitate)
		} else if ctx.HoldEffectDef == constants.HoldEffectAirBalloon {
			ctx.AirBalloonBlocked = true
		}
	} else if s.Snap != nil && s.Snap.MoveHasNoEffectOnSameType(ctx.Move, s.BattleCfg.SheerColdImmunity) &&
		state.HasAnyType(types, moveBaseType) {
		modifier = eff0
	}

	if s.Snap != nil && s.Snap.MoveIgnoresTypeIfFlyingAndUngrounded(ctx.Move) &&
		!e.IsBattlerGrounded(ctx.BattlerDef, ctx.AbilityDef, ctx.HoldEffectDef) &&
		state.HasAnyType(types, constants.TypeFlying) {
		modifier = eff1
	}

	if s.BattleCfg.IronBall >= constants.Gen5 &&
		ctx.MoveType == constants.TypeGround &&
		ctx.HoldEffectDef == constants.HoldEffectIronBall &&
		state.HasAnyType(types, constants.TypeFlying) &&
		!e.IsBattlerGrounded(ctx.BattlerDef, ctx.AbilityDef, constants.HoldEffectNone) &&
		!e.IsInverseBattle() {
		modifier = eff1
	}

	if ((ctx.AbilityDef == constants.AbilityWonderGuard && modifier <= eff1 && !isPresentHealing) ||
		(ctx.AbilityDef == constants.AbilityTelepathy && ctx.BattlerDef == constants.BattlePartner(ctx.BattlerAtk))) &&
		movePower != 0 {
		modifier = eff0
		ctx.AbilityBlocked = true
		if ctx.UpdateFlags {
			s.LastUsedAbility = ctx.AbilityDef
			s.Struct.MoveResultFlags[ctx.BattlerDef] |= constants.MoveResultMissed
			s.RecordAbilityBattle(ctx.BattlerDef, s.BattleMons[ctx.BattlerDef].Ability)
		}
	}

	return modifier
}

// CalcTypeEffectivenessMultiplier calcula el multiplicador UQ4.12 de efectividad de tipos completo
// (PBH: CalcTypeEffectivenessMultiplier en src/battle_util.c:8363-8380).
func (e *Engine) CalcTypeEffectivenessMultiplier(ctx *state.BattleContext) mathutil.UQ4_12 {
	s := e.S
	modifier := eff1
	if ctx.Move != constants.MoveStruggle && ctx.MoveType != constants.TypeMystery {
		modifier = e.calcTypeEffectivenessMultiplierInternal(ctx, modifier)
		if s.Snap != nil && s.Snap.GetMoveEffect(ctx.Move) == constants.EffectTwoTypedMove && !ctx.IsAnticipation {
			origType := ctx.MoveType
			ctx.MoveType = s.Snap.GetMoveArgType(ctx.Move)
			modifier = e.calcTypeEffectivenessMultiplierInternal(ctx, modifier)
			ctx.MoveType = origType
		}
	}
	if ctx.UpdateFlags {
		e.UpdateMoveResultFlags(modifier, &s.Struct.MoveResultFlags[ctx.BattlerDef])
	}
	return modifier
}

// CalcPartyMonTypeEffectivenessMultiplier evalúa efectividad contra una especie de equipo (p. ej. IA al cambiar)
// (PBH: CalcPartyMonTypeEffectivenessMultiplier en src/battle_util.c:8382-8406).
func (e *Engine) CalcPartyMonTypeEffectivenessMultiplier(move constants.Move, speciesDef constants.SpeciesID, abilityDef constants.Ability) mathutil.UQ4_12 {
	s := e.S
	modifier := eff1
	moveType := e.GetBattleMoveType(move)
	if move == constants.MoveStruggle || moveType == constants.TypeMystery || s.Snap == nil {
		return modifier
	}
	sp, ok := s.Snap.Species[speciesDef]
	if !ok {
		return modifier
	}
	ctx := state.BattleContext{
		Move:        move,
		ChosenMove:  move,
		MoveType:    moveType,
		UpdateFlags: false,
		AbilityDef:  abilityDef,
	}
	e.mulByTypeEffectiveness(&ctx, &modifier, sp.Types[0])
	if sp.Types[1] != sp.Types[0] {
		e.mulByTypeEffectiveness(&ctx, &modifier, sp.Types[1])
	}
	if ctx.MoveType == constants.TypeGround && abilityDef == constants.AbilityLevitate && (s.FieldStatuses&constants.StatusFieldGravity) == 0 {
		modifier = eff0
	}
	if abilityDef == constants.AbilityWonderGuard && modifier <= eff1 && s.Snap.GetMovePower(move) != 0 {
		modifier = eff0
	}
	return modifier
}

// GetOverworldTypeEffectiveness evalúa la efectividad de un tipo sobre un Pokémon del equipo
// (PBH: GetOverworldTypeEffectiveness en src/battle_util.c:8423-8450).
func (e *Engine) GetOverworldTypeEffectiveness(mon *entity.Pokemon, moveType constants.Type) mathutil.UQ4_12 {
	s := e.S
	modifier := eff1
	if mon == nil || s.Snap == nil || moveType == constants.TypeMystery {
		return modifier
	}
	sp, ok := s.Snap.Species[mon.Box.Species]
	if !ok {
		return modifier
	}
	ctx := state.BattleContext{
		AbilityDef:  entity.GetAbilityBySpecies(s.Snap, mon.Box.Species, mon.Box.AbilityNum),
		Move:        constants.MovePound,
		ChosenMove:  constants.MovePound,
		MoveType:    moveType,
		UpdateFlags: false,
	}
	e.mulByTypeEffectiveness(&ctx, &modifier, sp.Types[0])
	if sp.Types[1] != sp.Types[0] {
		e.mulByTypeEffectiveness(&ctx, &modifier, sp.Types[1])
	}
	if (modifier <= eff1 && ctx.AbilityDef == constants.AbilityWonderGuard) || e.CanAbilityAbsorbMove(&ctx) {
		modifier = eff0
	}
	return modifier
}

// GetStealthHazardDamageByTypesAndHP calcula el daño de Trampa Rocas / Acero Afilado según tipos y MaxHP
// (PBH: GetStealthHazardDamageByTypesAndHP en src/battle_util.c:8459-8498).
func (e *Engine) GetStealthHazardDamageByTypesAndHP(hazardType constants.TypeSideHazard, type1, type2 constants.Type, maxHP uint32) int32 {
	modifier := eff1
	modifier = mathutil.UQ4_12Multiply(modifier, e.GetTypeModifier(constants.Type(hazardType), type1))
	if type2 != type1 {
		modifier = mathutil.UQ4_12Multiply(modifier, e.GetTypeModifier(constants.Type(hazardType), type2))
	}
	var dmg uint32
	switch modifier {
	case eff0:
		return 0
	case mathutil.ToUQ4_12(0.25):
		dmg = maxHP / 32
	case eff05:
		dmg = maxHP / 16
	case eff1:
		dmg = maxHP / 8
	case eff2:
		dmg = maxHP / 4
	case mathutil.ToUQ4_12(4.0):
		dmg = maxHP / 2
	default:
		return 0
	}
	if dmg == 0 {
		dmg = 1
	}
	return int32(dmg)
}

// GetStealthHazardDamage calcula el daño de Trampa Rocas / Acero Afilado para un combatiente en campo
// (PBH: GetStealthHazardDamage en src/battle_util.c:8500-8507).
func (e *Engine) GetStealthHazardDamage(hazardType constants.TypeSideHazard, battler constants.BattlerID) int32 {
	types := e.GetBattlerTypes(battler, false)
	return e.GetStealthHazardDamageByTypesAndHP(hazardType, types[0], types[1], uint32(e.S.BattleMons[battler].MaxHP))
}

// --- Potencia base, Ataque, Defensa y Modificadores de daño ---

func (e *Engine) getSupremeOverlordModifier(battler constants.BattlerID) mathutil.UQ4_12 {
	return mathutil.UQ4_12One + PercentToUQ4_12(uint32(e.S.Struct.SupremeOverlordCounter[battler])*10)
}

func (e *Engine) getFlingPowerFromItemID(itemID constants.Item) uint32 {
	s := e.S
	if s.Snap == nil {
		return 0
	}
	if bag.GetItemPocket(s.Snap, itemID) == constants.PocketTMHM {
		moveID := constants.GetTMHMMoveId(constants.GetItemTMHMIndex(itemID))
		if p := s.Snap.GetMovePower(moveID); p > 1 {
			return uint32(p)
		}
		return 10
	}
	return uint32(bag.GetItemFlingPower(s.Snap, itemID))
}

func (e *Engine) calcRolloutBasePower(battlerAtk constants.BattlerID, basePower uint32) uint32 {
	v := &e.S.BattleMons[battlerAtk].Volatiles
	for i := uint8(0); i < v.RolloutTimer; i++ {
		basePower *= 2
	}
	if v.DefenseCurl {
		basePower *= 2
	}
	return basePower
}

func (e *Engine) calcFuryCutterBasePower(battlerAtk constants.BattlerID, basePower uint32) uint32 {
	for i := uint8(0); i < e.S.BattleMons[battlerAtk].Volatiles.FuryCutterCounter; i++ {
		basePower *= 2
	}
	if basePower > 160 {
		return 160
	}
	return basePower
}

func (e *Engine) calcTerrainBoostedPower(ctx *state.BattleContext, basePower uint32) uint32 {
	snap := e.S.Snap
	if snap == nil {
		return basePower
	}
	terrain := constants.FieldStatus(snap.GetMoveTerrainBoostTerrain(ctx.Move))
	var affected bool
	switch snap.GetMoveTerrainBoostGroundCheck(ctx.Move) {
	case model.GroundCheckUser:
		affected = e.IsBattlerTerrainAffected(ctx.BattlerAtk, ctx.AbilityAtk, ctx.HoldEffectAtk, ctx.FieldStatuses, terrain)
	case model.GroundCheckTarget:
		affected = e.IsBattlerTerrainAffected(ctx.BattlerDef, ctx.AbilityDef, ctx.HoldEffectDef, ctx.FieldStatuses, terrain)
	default:
		affected = (ctx.FieldStatuses & terrain) != 0
	}
	if affected {
		basePower = uint32(mathutil.UQ4_12Multiply(mathutil.UQ4_12(basePower), PercentToUQ4_12AddOne(uint32(snap.GetMoveTerrainBoostPercent(ctx.Move)))))
	}
	return basePower
}

func (e *Engine) isFieldMudSportAffected(moveType constants.Type) bool {
	if moveType != constants.TypeElectric {
		return false
	}
	if (e.S.FieldStatuses & constants.StatusFieldMudSport) != 0 {
		return true
	}
	if e.S.BattleCfg.SportTurns < constants.Gen6 {
		for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
			if e.S.BattleMons[b].Volatiles.MudSport {
				return true
			}
		}
	}
	return false
}

func (e *Engine) isFieldWaterSportAffected(moveType constants.Type) bool {
	if moveType != constants.TypeFire {
		return false
	}
	if (e.S.FieldStatuses & constants.StatusFieldWaterSport) != 0 {
		return true
	}
	if e.S.BattleCfg.SportTurns < constants.Gen6 {
		for b := constants.BattlerID(0); uint8(b) < e.S.BattlersCount; b++ {
			if e.S.BattleMons[b].Volatiles.WaterSport {
				return true
			}
		}
	}
	return false
}

func (e *Engine) calcBeatUpPower() uint32 {
	s := e.S
	if int(s.Struct.BeatUpSlot) >= len(s.Struct.BeatUpSpecies) {
		return 0
	}
	spID := constants.SpeciesID(s.Struct.BeatUpSpecies[s.Struct.BeatUpSlot])
	s.Struct.BeatUpSlot++
	if spID == 0xFFFF || s.Snap == nil {
		return 0
	}
	return uint32(s.Snap.Species[spID].BaseAttack)/10 + 5
}

func (e *Engine) calcBeatUpDamage(ctx *state.BattleContext) int32 {
	s := e.S
	if int(s.Struct.BeatUpSlot) >= len(s.Struct.BeatUpSpecies) || s.Snap == nil {
		return 1
	}
	partyIdx := s.Struct.BeatUpSpecies[s.Struct.BeatUpSlot]
	s.Struct.BeatUpSlot++
	party := s.GetBattlerParty(ctx.BattlerAtk)
	if party == nil || partyIdx >= constants.PartySize {
		return 1
	}
	mon := &party[partyIdx]
	spAtk := s.Snap.Species[mon.Box.Species]
	spDef := s.Snap.Species[s.BattleMons[ctx.BattlerDef].Species]
	baseDef := int32(spDef.BaseDefense)
	if baseDef == 0 {
		baseDef = 1
	}
	levelFactor := int32(mon.Level)*2/5 + 2
	dmg := int32(spAtk.BaseAttack) * int32(s.Snap.GetMovePower(ctx.Move)) * levelFactor / baseDef
	dmg = dmg/50 + 2
	if s.ProtectStructs[ctx.BattlerAtk].HelpingHand != 0 {
		dmg = dmg * 15 / 10
	}
	if ctx.IsCrit {
		dmg *= 2
	}
	return dmg
}

func (e *Engine) calcMoveBasePower(ctx *state.BattleContext) uint32 {
	s := e.S
	if s.Snap == nil {
		return 1
	}
	battlerAtk := ctx.BattlerAtk
	battlerDef := ctx.BattlerDef
	move := ctx.Move

	if e.GetActiveGimmick(battlerAtk) == state.GimmickZMove {
		return e.GetZMovePower(s.CurrentMove)
	}
	if e.GetActiveGimmick(battlerAtk) == state.GimmickDynamax {
		return e.GetMaxMovePower(move)
	}

	basePower := uint32(s.Snap.GetMovePower(move))
	moveEffect := s.Snap.GetMoveEffect(move)

	switch moveEffect {
	case constants.EffectPledge:
		if s.Struct.PledgeMove {
			basePower = 150
		}
	case constants.EffectFling:
		basePower = e.getFlingPowerFromItemID(s.BattleMons[battlerAtk].Item)
	case constants.EffectPowerBasedOnUserHP:
		if s.BattleMons[battlerAtk].MaxHP > 0 {
			basePower = uint32(s.BattleMons[battlerAtk].HP) * basePower / uint32(s.BattleMons[battlerAtk].MaxHP)
		}
	case constants.EffectFlail:
		hpFrac := GetScaledHPFraction(uint32(s.BattleMons[battlerAtk].HP), uint32(s.BattleMons[battlerAtk].MaxHP), 48)
		idx := 0
		for idx = 0; idx < len(flailHPScaleToPowerTable)-2; idx += 2 {
			if hpFrac <= uint32(flailHPScaleToPowerTable[idx]) {
				break
			}
		}
		basePower = uint32(flailHPScaleToPowerTable[idx+1])
	case constants.EffectReturn:
		basePower = 10 * uint32(s.BattleMons[battlerAtk].Friendship) / 25
	case constants.EffectFrustration:
		basePower = 10 * uint32(constants.MaxFriendship-s.BattleMons[battlerAtk].Friendship) / 25
	case constants.EffectFuryCutter:
		basePower = e.calcFuryCutterBasePower(battlerAtk, basePower)
	case constants.EffectRollout:
		basePower = e.calcRolloutBasePower(battlerAtk, basePower)
	case constants.EffectMagnitude:
		basePower = uint32(s.Struct.MagnitudeBasePower)
	case constants.EffectPresent:
		basePower = uint32(s.Struct.PresentBasePower)
	case constants.EffectTripleKick:
		basePower *= 1 + uint32(s.Snap.GetMoveStrikeCount(move)) - uint32(s.MultiHitCounter)
	case constants.EffectSpitUp:
		basePower = 100 * uint32(s.BattleMons[battlerAtk].Volatiles.StockpileCounter)
	case constants.EffectRevenge:
		if (s.ProtectStructs[battlerAtk].RevengeDoubled & (1 << battlerDef)) != 0 {
			basePower *= 2
		}
	case constants.EffectWeatherBall:
		if (ctx.Weather & constants.BWeatherAny) != 0 {
			basePower *= 2
		}
	case constants.EffectPursuit:
		if s.Struct.BattlerState[battlerDef].PursuitTarget {
			basePower *= 2
		}
	case constants.EffectNaturalGift:
		if tp, ok := GetNaturalGiftData(s.BattleMons[battlerAtk].Item); ok {
			basePower = uint32(tp.Power)
		} else {
			basePower = 0
		}
	case constants.EffectDoublePowerOnArgStatus:
		effStatus := s.BattleMons[battlerDef].Status1
		if ctx.AbilityDef == constants.AbilityComatose {
			effStatus |= constants.Status1Sleep
		}
		firstAdd, hasAdd := s.Snap.GetMoveAdditionalEffectByID(move, 0)
		blockedBySub := hasAdd && firstAdd.MoveEffect == constants.MoveEffectRemoveStatus && e.DoesSubstituteBlockMove(battlerAtk, battlerDef, move)
		if (uint32(effStatus)&s.Snap.GetMoveEffectArgStatus(move)) != 0 && !blockedBySub {
			basePower *= 2
		}
	case constants.EffectPowerBasedOnTargetHP:
		if s.BattleMons[battlerDef].MaxHP > 0 {
			basePower = uint32(s.BattleMons[battlerDef].HP) * basePower / uint32(s.BattleMons[battlerDef].MaxHP)
		}
	case constants.EffectAssurance:
		if s.ProtectStructs[battlerDef].AssuranceDoubled {
			basePower *= 2
		}
	case constants.EffectTrumpCard:
		if slot := getMoveSlot(s.BattleMons[battlerAtk].Moves, move); slot < constants.MaxMonMoves {
			pp := int(s.BattleMons[battlerAtk].PP[slot])
			if pp >= len(trumpCardPowerTable) {
				basePower = uint32(trumpCardPowerTable[len(trumpCardPowerTable)-1])
			} else {
				basePower = uint32(trumpCardPowerTable[pp])
			}
		}
	case constants.EffectAcrobatics:
		if s.BattleMons[battlerAtk].Item == constants.ItemNone ||
			(s.SpecialStatuses[battlerAtk].GemBoost && e.GetBattlerHoldEffect(battlerAtk) == constants.HoldEffectGems) {
			basePower *= 2
		}
	case constants.EffectLowKick:
		w := e.GetBattlerWeight(battlerDef)
		idx := 0
		for weightToDamageTable[idx] != 0xFFFF {
			if uint32(weightToDamageTable[idx]) > w {
				break
			}
			idx += 2
		}
		if weightToDamageTable[idx] != 0xFFFF {
			basePower = uint32(weightToDamageTable[idx+1])
		} else {
			basePower = 120
		}
	case constants.EffectHeatCrash:
		defW := e.GetBattlerWeight(battlerDef)
		if defW == 0 {
			defW = 1
		}
		ratio := int(e.GetBattlerWeight(battlerAtk) / defW)
		if ratio >= len(heatCrashPowerTable) {
			basePower = uint32(heatCrashPowerTable[len(heatCrashPowerTable)-1])
		} else {
			basePower = uint32(heatCrashPowerTable[ratio])
		}
	case constants.EffectPunishment:
		basePower = 60 + e.CountBattlerStatIncreases(battlerDef, false)*20
		if basePower > 200 {
			basePower = 200
		}
	case constants.EffectStoredPower:
		basePower += e.CountBattlerStatIncreases(battlerAtk, true) * 20
	case constants.EffectElectroBall:
		defSpd := e.GetBattlerTotalSpeedStat(battlerDef, ctx.AbilityDef, ctx.HoldEffectDef)
		if defSpd == 0 {
			defSpd = 1
		}
		ratio := int(e.GetBattlerTotalSpeedStat(battlerAtk, ctx.AbilityAtk, ctx.HoldEffectAtk) / defSpd)
		if ratio >= len(speedDiffPowerTable) {
			ratio = len(speedDiffPowerTable) - 1
		}
		basePower = uint32(speedDiffPowerTable[ratio])
	case constants.EffectGyroBall:
		atkSpd := e.GetBattlerTotalSpeedStat(battlerAtk, ctx.AbilityAtk, ctx.HoldEffectAtk)
		if atkSpd == 0 {
			basePower = 1
		} else {
			basePower = (25*e.GetBattlerTotalSpeedStat(battlerDef, ctx.AbilityDef, ctx.HoldEffectDef))/atkSpd + 1
			if basePower > 150 {
				basePower = 150
			}
		}
	case constants.EffectEchoedVoice:
		if s.Struct.EchoedVoiceCounter != 0 {
			basePower += basePower * uint32(s.Struct.EchoedVoiceCounter)
			if basePower > 200 {
				basePower = 200
			}
		}
	case constants.EffectPayback:
		if e.HasBattlerActedThisTurn(battlerDef) &&
			(s.BattleCfg.PaybackSwitchBoost < constants.Gen5 || s.Struct.BattlerState[battlerDef].IsFirstTurn != 2) {
			basePower *= 2
		}
	case constants.EffectBoltBeak:
		if !e.HasBattlerActedThisTurn(battlerDef) || s.Struct.BattlerState[battlerDef].IsFirstTurn == 2 {
			basePower *= 2
		}
	case constants.EffectFusionCombo:
		if move != s.LastUsedMove &&
			s.CurrentTurnActionNum != 0 &&
			s.ActionsByTurnOrder[s.CurrentTurnActionNum-1] == state.BActionUseMove &&
			s.Snap.GetMoveEffect(s.LastUsedMove) == moveEffect {
			basePower *= 2
		}
	case constants.EffectRound:
		if s.CurrentTurnActionNum != 0 &&
			s.ActionsByTurnOrder[s.CurrentTurnActionNum-1] == state.BActionUseMove &&
			s.Snap.GetMoveEffect(s.LastUsedMove) == moveEffect {
			basePower *= 2
		}
	case constants.EffectLashOut:
		if s.ProtectStructs[battlerAtk].LashOutAffected {
			basePower *= 2
		}
	case constants.EffectTerrainBoost:
		basePower = e.calcTerrainBoostedPower(ctx, basePower)
	case constants.EffectDynamaxDoubleDmg:
		if e.GetActiveGimmick(battlerDef) == state.GimmickDynamax {
			basePower *= 2
		}
	case constants.EffectHiddenPower:
		if s.BattleCfg.HiddenPowerDmg < constants.Gen6 {
			bm := &s.BattleMons[battlerAtk]
			powerBits := ((bm.HPIV & 2) >> 1) |
				((bm.AttackIV & 2) << 0) |
				((bm.DefenseIV & 2) << 1) |
				((bm.SpeedIV & 2) << 2) |
				((bm.SpAttackIV & 2) << 3) |
				((bm.SpDefenseIV & 2) << 4)
			basePower = (40*uint32(powerBits))/63 + 30
		}
	case constants.EffectGravApple:
		if (ctx.FieldStatuses & constants.StatusFieldGravity) != 0 {
			basePower = uint32(mathutil.UQ4_12Multiply(mathutil.UQ4_12(basePower), mathutil.ToUQ4_12(1.5)))
		}
	case constants.EffectTerrainPulse:
		if e.IsAnyTerrainAffected(battlerAtk, ctx.AbilityAtk, ctx.HoldEffectAtk, ctx.FieldStatuses) {
			basePower *= 2
		}
	case constants.EffectBeatUp:
		if s.BattleCfg.BeatUp >= constants.Gen5 {
			basePower = e.calcBeatUpPower()
		}
	case constants.EffectMaxMove:
		basePower = e.GetMaxMovePower(s.GetBattlerChosenMove(battlerAtk))
	case constants.EffectRageFist:
		if ps := s.GetBattlerPartyState(battlerAtk); ps != nil {
			basePower += 50 * uint32(ps.TimesGotHit)
			if basePower > 350 {
				basePower = 350
			}
		}
	case constants.EffectFickleBeam:
		if s.Struct.FickleBeamBoosted {
			basePower *= 2
		}
	case constants.EffectTeraBlast:
		if e.GetActiveGimmick(battlerAtk) == state.GimmickTera && e.GetBattlerTeraType(battlerAtk) == constants.TypeStellar {
			basePower = 100
		}
	case constants.EffectLastRespects:
		faints := e.GetBattlerSideFaintCounter(battlerAtk)
		if faints > 100 {
			faints = 100
		}
		basePower += basePower * uint32(faints)
	case constants.EffectSpeciesPowerOverride:
		if s.BattleMons[battlerAtk].Species == s.Snap.GetMoveSpeciesPowerOverrideSpecies(move) {
			basePower = uint32(s.Snap.GetMoveSpeciesPowerOverridePower(move))
		}
	}

	if basePower == 0 {
		basePower = 1
	}
	return basePower
}

func (e *Engine) calcMoveBasePowerAfterModifiers(ctx *state.BattleContext) uint32 {
	s := e.S
	snap := s.Snap
	basePower := e.calcMoveBasePower(ctx)
	if snap == nil {
		return basePower
	}
	battlerAtk := ctx.BattlerAtk
	battlerDef := ctx.BattlerDef
	move := ctx.Move
	moveType := ctx.MoveType
	moveEffect := snap.GetMoveEffect(move)
	modifier := mathutil.UQ4_12One
	atkSide := s.GetBattlerSide(battlerAtk)

	switch moveEffect {
	case constants.EffectFacade:
		if (s.BattleMons[battlerAtk].Status1 & (constants.Status1Burn | constants.Status1PsnAny | constants.Status1Paralysis | constants.Status1Frostbite)) != 0 {
			modifier = mathutil.UQ4_12Multiply(modifier, eff2)
		}
	case constants.EffectBrine:
		if s.BattleMons[battlerDef].HP <= s.BattleMons[battlerDef].MaxHP/2 {
			modifier = mathutil.UQ4_12Multiply(modifier, eff2)
		}
	case constants.EffectRetaliate:
		if s.SideTimers[atkSide].RetaliateTimer == 1 {
			modifier = mathutil.UQ4_12Multiply(modifier, eff2)
		}
	case constants.EffectSolarBeam:
		if (s.BattleCfg.SandstormSolarBeam >= constants.Gen3 && e.IsBattlerWeatherAffected(battlerAtk, constants.BWeatherLowLight)) ||
			e.IsBattlerWeatherAffected(battlerAtk, constants.BWeatherRain|constants.BWeatherIcyAny|constants.BWeatherFog) {
			modifier = mathutil.UQ4_12Multiply(modifier, eff05)
		}
	case constants.EffectStompingTantrum:
		if s.Struct.BattlerState[battlerAtk].StompingTantrumTimer == 1 {
			modifier = mathutil.UQ4_12Multiply(modifier, eff2)
		}
	case constants.EffectMagnitude, constants.EffectEarthquake:
		if (ctx.FieldStatuses&constants.StatusFieldGrassyTerrain) != 0 && !e.IsSemiInvulnerable(battlerDef, constants.CheckAll) {
			modifier = mathutil.UQ4_12Multiply(modifier, eff05)
		}
	case constants.EffectKnockOff:
		if s.BattleCfg.KnockOffDmg >= constants.Gen6 &&
			s.BattleMons[battlerDef].Item != constants.ItemNone &&
			e.CanBattlerGetOrLoseItem(battlerDef, battlerAtk, s.BattleMons[battlerDef].Item) {
			modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.5))
		}
	}

	for i := uint8(0); i < s.ProtectStructs[battlerAtk].HelpingHand; i++ {
		modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.5))
	}
	if s.SpecialStatuses[battlerAtk].GemBoost {
		modifier = mathutil.UQ4_12Multiply(modifier, PercentToUQ4_12AddOne(uint32(s.SpecialStatuses[battlerAtk].GemParam)))
	}
	if moveType == constants.TypeElectric && s.BattleMons[battlerAtk].Volatiles.ChargeTimer > 0 {
		modifier = mathutil.UQ4_12Multiply(modifier, eff2)
	}
	if snap.GetMoveEffect(ctx.ChosenMove) == constants.EffectMeFirst {
		modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.5))
	}

	terrainMult := mathutil.ToUQ4_12(1.5)
	if s.BattleCfg.TerrainTypeBoost >= constants.Gen8 {
		terrainMult = mathutil.ToUQ4_12(1.3)
	}
	if e.IsBattlerTerrainAffected(battlerAtk, ctx.AbilityAtk, ctx.HoldEffectAtk, ctx.FieldStatuses, constants.StatusFieldGrassyTerrain) && moveType == constants.TypeGrass {
		modifier = mathutil.UQ4_12Multiply(modifier, terrainMult)
	}
	if e.IsBattlerTerrainAffected(battlerDef, ctx.AbilityDef, ctx.HoldEffectDef, ctx.FieldStatuses, constants.StatusFieldMistyTerrain) && moveType == constants.TypeDragon {
		modifier = mathutil.UQ4_12Multiply(modifier, eff05)
	}
	if e.IsBattlerTerrainAffected(battlerAtk, ctx.AbilityAtk, ctx.HoldEffectAtk, ctx.FieldStatuses, constants.StatusFieldElectricTerrain) && moveType == constants.TypeElectric {
		modifier = mathutil.UQ4_12Multiply(modifier, terrainMult)
	}
	if e.IsBattlerTerrainAffected(battlerAtk, ctx.AbilityAtk, ctx.HoldEffectAtk, ctx.FieldStatuses, constants.StatusFieldPsychicTerrain) && moveType == constants.TypePsychic {
		modifier = mathutil.UQ4_12Multiply(modifier, terrainMult)
	}
	sportMult := eff05
	if s.BattleCfg.SportDmgReduction >= constants.Gen5 {
		sportMult = mathutil.ToUQ4_12(0.33)
	}
	if e.isFieldMudSportAffected(moveType) {
		modifier = mathutil.UQ4_12Multiply(modifier, sportMult)
	}
	if e.isFieldWaterSportAffected(moveType) {
		modifier = mathutil.UQ4_12Multiply(modifier, sportMult)
	}

	ateMult := mathutil.ToUQ4_12(1.3)
	if s.BattleCfg.AteMultiplier >= constants.Gen7 {
		ateMult = mathutil.ToUQ4_12(1.2)
	}
	switch ctx.AbilityAtk {
	case constants.AbilityTechnician:
		if basePower <= 60 {
			modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.5))
		}
	case constants.AbilityFlareBoost:
		if (s.BattleMons[battlerAtk].Status1&constants.Status1Burn) != 0 && e.IsBattleMoveSpecial(move) {
			modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.5))
		}
	case constants.AbilityToxicBoost:
		if (s.BattleMons[battlerAtk].Status1&constants.Status1PsnAny) != 0 && e.IsBattleMovePhysical(move) {
			modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.5))
		}
	case constants.AbilityReckless:
		if moveEffect == constants.EffectRecoil || moveEffect == constants.EffectRecoilIfMiss {
			modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.2))
		}
	case constants.AbilityIronFist:
		if snap.IsPunchingMove(move) {
			modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.2))
		}
	case constants.AbilitySheerForce:
		if e.MoveIsAffectedBySheerForce(move) {
			modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.3))
		}
	case constants.AbilitySandForce:
		if (moveType == constants.TypeSteel || moveType == constants.TypeRock || moveType == constants.TypeGround) &&
			(ctx.Weather&constants.BWeatherSandstorm) != 0 {
			modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.3))
		}
	case constants.AbilityRivalry:
		if e.AreBattlersOfSameGender(battlerAtk, battlerDef) {
			modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.25))
		} else if e.AreBattlersOfOppositeGender(battlerAtk, battlerDef) {
			modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(0.75))
		}
	case constants.AbilityAnalytic:
		if e.IsLastMonToMove(battlerAtk) && moveEffect != constants.EffectFutureSight {
			modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.3))
		}
	case constants.AbilityToughClaws:
		if e.IsMoveMakingContact(battlerAtk, battlerDef, ctx.AbilityAtk, ctx.HoldEffectAtk, move) {
			modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.3))
		}
	case constants.AbilityStrongJaw:
		if snap.IsBitingMove(move) {
			modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.5))
		}
	case constants.AbilityMegaLauncher:
		if snap.IsPulseMove(move) {
			modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.5))
		}
	case constants.AbilityWaterBubble:
		if moveType == constants.TypeWater {
			modifier = mathutil.UQ4_12Multiply(modifier, eff2)
		}
	case constants.AbilitySteelworker, constants.AbilitySteelySpirit:
		if moveType == constants.TypeSteel {
			modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.5))
		}
	case constants.AbilityPixilate:
		if moveType == constants.TypeFairy && s.Struct.BattlerState[battlerAtk].AteBoost {
			modifier = mathutil.UQ4_12Multiply(modifier, ateMult)
		}
	case constants.AbilityGalvanize:
		if moveType == constants.TypeElectric && s.Struct.BattlerState[battlerAtk].AteBoost {
			modifier = mathutil.UQ4_12Multiply(modifier, ateMult)
		}
	case constants.AbilityRefrigerate:
		if moveType == constants.TypeIce && s.Struct.BattlerState[battlerAtk].AteBoost {
			modifier = mathutil.UQ4_12Multiply(modifier, ateMult)
		}
	case constants.AbilityAerilate:
		if moveType == constants.TypeFlying && s.Struct.BattlerState[battlerAtk].AteBoost {
			modifier = mathutil.UQ4_12Multiply(modifier, ateMult)
		}
	case constants.AbilityNormalize:
		if moveType == constants.TypeNormal && s.Struct.BattlerState[battlerAtk].AteBoost && s.BattleCfg.AteMultiplier >= constants.Gen7 {
			modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.2))
		}
	case constants.AbilityPunkRock:
		if snap.IsSoundMove(move) {
			modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.3))
		}
	case constants.AbilitySharpness:
		if snap.IsSlicingMove(move) {
			modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.5))
		}
	case constants.AbilitySupremeOverlord:
		modifier = mathutil.UQ4_12Multiply(modifier, e.getSupremeOverlordModifier(battlerAtk))
	}

	if (e.IsAbilityOnField(constants.AbilityDarkAura) != 0 && moveType == constants.TypeDark) ||
		(e.IsAbilityOnField(constants.AbilityFairyAura) != 0 && moveType == constants.TypeFairy) {
		if e.IsAbilityOnField(constants.AbilityAuraBreak) != 0 {
			modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(0.75))
		} else {
			modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.33))
		}
	}

	partnerAtk := constants.BattlePartner(battlerAtk)
	if s.IsBattlerAlive(partnerAtk) {
		switch e.GetBattlerAbility(partnerAtk) {
		case constants.AbilityBattery:
			if e.IsBattleMoveSpecial(move) {
				modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.3))
			}
		case constants.AbilityPowerSpot:
			modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.3))
		case constants.AbilitySteelySpirit:
			if moveType == constants.TypeSteel {
				modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.5))
			}
		}
	}

	switch ctx.AbilityDef {
	case constants.AbilityHeatproof, constants.AbilityWaterBubble:
		if moveType == constants.TypeFire {
			modifier = mathutil.UQ4_12Multiply(modifier, eff05)
			if ctx.UpdateFlags {
				s.RecordAbilityBattle(battlerDef, ctx.AbilityDef)
			}
		}
	case constants.AbilityDrySkin:
		if moveType == constants.TypeFire {
			modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.25))
		}
	}

	holdParam := uint32(e.GetBattlerHoldEffectParam(battlerAtk))
	if holdParam > 100 {
		holdParam = 100
	}
	holdMod := mathutil.UQ4_12Add(mathutil.UQ4_12One, PercentToUQ4_12(holdParam))
	atkBaseSp := entity.GetBaseSpeciesID(snap, s.BattleMons[battlerAtk].Species)

	switch ctx.HoldEffectAtk {
	case constants.HoldEffectMuscleBand:
		if e.IsBattleMovePhysical(move) {
			modifier = mathutil.UQ4_12Multiply(modifier, mathutil.UQ4_12Add(mathutil.UQ4_12One, PercentToUQ4_12Floored(holdParam)))
		}
	case constants.HoldEffectWiseGlasses:
		if e.IsBattleMoveSpecial(move) {
			modifier = mathutil.UQ4_12Multiply(modifier, mathutil.UQ4_12Add(mathutil.UQ4_12One, PercentToUQ4_12Floored(holdParam)))
		}
	case constants.HoldEffectLustrousOrb:
		if atkBaseSp == constants.SpeciesPalkia && (moveType == constants.TypeWater || moveType == constants.TypeDragon) {
			modifier = mathutil.UQ4_12Multiply(modifier, holdMod)
		}
	case constants.HoldEffectAdamantOrb:
		if atkBaseSp == constants.SpeciesDialga && (moveType == constants.TypeSteel || moveType == constants.TypeDragon) {
			modifier = mathutil.UQ4_12Multiply(modifier, holdMod)
		}
	case constants.HoldEffectGriseousOrb:
		if atkBaseSp == constants.SpeciesGiratina && (moveType == constants.TypeGhost || moveType == constants.TypeDragon) {
			modifier = mathutil.UQ4_12Multiply(modifier, holdMod)
		}
	case constants.HoldEffectSoulDew:
		if (s.BattleMons[battlerAtk].Species == constants.SpeciesLatias || s.BattleMons[battlerAtk].Species == constants.SpeciesLatios) &&
			((s.BattleCfg.SoulDewBoost >= constants.Gen7 && (moveType == constants.TypePsychic || moveType == constants.TypeDragon)) ||
				(s.BattleCfg.SoulDewBoost < constants.Gen7 && (s.BattleTypeFlags&constants.BattleTypeFrontier) == 0 && e.IsBattleMoveSpecial(move))) {
			modifier = mathutil.UQ4_12Multiply(modifier, holdMod)
		}
	case constants.HoldEffectTypePower, constants.HoldEffectPlate:
		if uint16(moveType) == bag.GetItemSecondaryID(snap, s.BattleMons[battlerAtk].Item) {
			modifier = mathutil.UQ4_12Multiply(modifier, holdMod)
		}
	case constants.HoldEffectPunchingGlove:
		if snap.IsPunchingMove(move) {
			modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.1))
		}
	case constants.HoldEffectOgerponMask:
		if atkBaseSp == constants.SpeciesOgerpon {
			modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.2))
		}
	}

	// Teracristalización sube movimientos débiles no prioritarios/no multi-hit a 60 BP
	finalBP := mathutil.UQ4_12MultiplyByIntHalfDown(modifier, basePower)
	if e.GetActiveGimmick(battlerAtk) == state.GimmickTera &&
		(moveType == e.GetBattlerTeraType(battlerAtk) ||
			(e.GetBattlerTeraType(battlerAtk) == constants.TypeStellar && e.IsTypeStellarBoosted(battlerAtk, moveType))) &&
		finalBP < 60 &&
		snap.GetMovePower(move) > 1 &&
		snap.GetMoveStrikeCount(move) < 2 &&
		!snap.IsMultiHitMove(move) &&
		moveEffect != constants.EffectPowerBasedOnUserHP &&
		moveEffect != constants.EffectPowerBasedOnTargetHP &&
		snap.GetMovePriority(move) == 0 {
		return 60
	}
	return finalBP
}

func (e *Engine) getBadgeBoostModifier() mathutil.UQ4_12 {
	if e.S.BattleCfg.BadgeBoost < constants.Gen3 {
		return mathutil.ToUQ4_12(1.125)
	}
	return mathutil.ToUQ4_12(1.1)
}

func (e *Engine) shouldGetStatBadgeBoost(flag constants.FlagID, battler constants.BattlerID) bool {
	s := e.S
	if s.BattleCfg.BadgeBoost > constants.Gen3 || flag == 0 {
		return false
	}
	if (s.BattleTypeFlags & (constants.BattleTypeLink | constants.BattleTypeEReaderTrainer | constants.BattleTypeRecordedLink | constants.BattleTypeFrontier)) != 0 {
		return false
	}
	if !s.IsOnPlayerSide(battler) {
		return false
	}
	return e.worldFlagGet(flag)
}

func (e *Engine) applyOffensiveBadgeBoost(mod mathutil.UQ4_12, battler constants.BattlerID, move constants.Move) mathutil.UQ4_12 {
	if e.shouldGetStatBadgeBoost(e.S.BattleCfg.FlagBadgeBoostAttack, battler) && e.IsBattleMovePhysical(move) {
		mod = mathutil.UQ4_12MultiplyHalfDown(mod, e.getBadgeBoostModifier())
	}
	if e.shouldGetStatBadgeBoost(e.S.BattleCfg.FlagBadgeBoostSpAtk, battler) && e.IsBattleMoveSpecial(move) {
		mod = mathutil.UQ4_12MultiplyHalfDown(mod, e.getBadgeBoostModifier())
	}
	return mod
}

func (e *Engine) applyDefensiveBadgeBoost(mod mathutil.UQ4_12, battler constants.BattlerID, move constants.Move) mathutil.UQ4_12 {
	if e.shouldGetStatBadgeBoost(e.S.BattleCfg.FlagBadgeBoostDefense, battler) && e.IsBattleMovePhysical(move) {
		mod = mathutil.UQ4_12MultiplyHalfDown(mod, e.getBadgeBoostModifier())
	}
	if e.shouldGetStatBadgeBoost(e.S.BattleCfg.FlagBadgeBoostSpDef, battler) && e.IsBattleMoveSpecial(move) {
		mod = mathutil.UQ4_12MultiplyHalfDown(mod, e.getBadgeBoostModifier())
	}
	return mod
}

func (e *Engine) isRuinStatusActive(check func(v *state.Volatiles) bool) bool {
	s := e.S
	gasOnField := e.IsNeutralizingGasOnField()
	for b := constants.BattlerID(0); uint8(b) < s.BattlersCount; b++ {
		if s.BattleMons[b].Volatiles.GastroAcid {
			continue
		}
		if e.GetBattlerHoldEffectIgnoreAbility(b) != constants.HoldEffectAbilityShield &&
			gasOnField && s.BattleMons[b].Ability != constants.AbilityNeutralizingGas {
			continue
		}
		if check(&s.BattleMons[b].Volatiles) {
			return true
		}
	}
	return false
}

func (e *Engine) calcAttackStat(ctx *state.BattleContext) uint32 {
	s := e.S
	battlerAtk := ctx.BattlerAtk
	battlerDef := ctx.BattlerDef
	move := ctx.Move
	moveType := ctx.MoveType
	var moveEffect constants.BattleMoveEffects
	if s.Snap != nil {
		moveEffect = s.Snap.GetMoveEffect(move)
	}
	atkBaseSp := entity.GetBaseSpeciesID(s.Snap, s.BattleMons[battlerAtk].Species)

	var atkStat uint32
	var atkStage int8
	switch moveEffect {
	case constants.EffectFoulPlay:
		if e.IsBattleMovePhysical(move) {
			atkStat = uint32(s.BattleMons[battlerDef].Attack)
			atkStage = s.BattleMons[battlerDef].StatStages[constants.StatAtk]
		} else {
			atkStat = uint32(s.BattleMons[battlerDef].SpAttack)
			atkStage = s.BattleMons[battlerDef].StatStages[constants.StatSpAtk]
		}
	case constants.EffectBodyPress:
		if e.IsBattleMovePhysical(move) {
			atkStat = uint32(s.BattleMons[battlerAtk].Defense)
			if (ctx.FieldStatuses & constants.StatusFieldWonderRoom) != 0 {
				atkStage = s.BattleMons[battlerAtk].StatStages[constants.StatSpDef]
			} else {
				atkStage = s.BattleMons[battlerAtk].StatStages[constants.StatDef]
			}
		} else {
			atkStat = uint32(s.BattleMons[battlerAtk].SpDefense)
			atkStage = s.BattleMons[battlerAtk].StatStages[constants.StatSpDef]
		}
	default:
		if e.IsBattleMovePhysical(move) {
			atkStat = uint32(s.BattleMons[battlerAtk].Attack)
			atkStage = s.BattleMons[battlerAtk].StatStages[constants.StatAtk]
		} else {
			atkStat = uint32(s.BattleMons[battlerAtk].SpAttack)
			atkStage = s.BattleMons[battlerAtk].StatStages[constants.StatSpAtk]
		}
	}

	if ctx.IsCrit && atkStage < constants.DefaultStatStage {
		atkStage = constants.DefaultStatStage
	}
	if ctx.AbilityDef == constants.AbilityUnaware {
		atkStage = constants.DefaultStatStage
	}

	num, den := StatStageRatio(atkStage)
	atkStat = atkStat * num / den
	modifier := mathutil.UQ4_12One

	if ctx.IsSelfInflicted {
		return mathutil.UQ4_12MultiplyByIntHalfDown(e.applyOffensiveBadgeBoost(modifier, battlerAtk, move), atkStat)
	}

	switch ctx.AbilityAtk {
	case constants.AbilityHugePower, constants.AbilityPurePower:
		if e.IsBattleMovePhysical(move) {
			modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, eff2)
		}
	case constants.AbilitySlowStart:
		if s.BattleMons[battlerAtk].Volatiles.SlowStartTimer > 0 {
			modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, eff05)
		}
	case constants.AbilitySolarPower:
		if e.IsBattleMoveSpecial(move) && e.IsBattlerWeatherAffected(battlerAtk, constants.BWeatherSun) {
			modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, mathutil.ToUQ4_12(1.5))
		}
	case constants.AbilityDefeatist:
		if s.BattleMons[battlerAtk].HP <= s.BattleMons[battlerAtk].MaxHP/2 {
			modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, eff05)
		}
	case constants.AbilityFlashFire:
		if moveType == constants.TypeFire && s.BattleMons[battlerAtk].Volatiles.FlashFireBoosted {
			modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, mathutil.ToUQ4_12(1.5))
		}
	case constants.AbilitySwarm:
		if moveType == constants.TypeBug && s.BattleMons[battlerAtk].HP <= s.BattleMons[battlerAtk].MaxHP/3 {
			modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, mathutil.ToUQ4_12(1.5))
		}
	case constants.AbilityTorrent:
		if moveType == constants.TypeWater && s.BattleMons[battlerAtk].HP <= s.BattleMons[battlerAtk].MaxHP/3 {
			modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, mathutil.ToUQ4_12(1.5))
		}
	case constants.AbilityBlaze:
		if moveType == constants.TypeFire && s.BattleMons[battlerAtk].HP <= s.BattleMons[battlerAtk].MaxHP/3 {
			modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, mathutil.ToUQ4_12(1.5))
		}
	case constants.AbilityOvergrow:
		if moveType == constants.TypeGrass && s.BattleMons[battlerAtk].HP <= s.BattleMons[battlerAtk].MaxHP/3 {
			modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, mathutil.ToUQ4_12(1.5))
		}
	case constants.AbilityPlus:
		partner := constants.BattlePartner(battlerAtk)
		if e.IsBattleMoveSpecial(move) && s.IsBattlerAlive(partner) {
			pa := e.GetBattlerAbility(partner)
			if pa == constants.AbilityMinus || (s.BattleCfg.PlusMinusInteraction >= constants.Gen5 && pa == constants.AbilityPlus) {
				modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, mathutil.ToUQ4_12(1.5))
			}
		}
	case constants.AbilityMinus:
		partner := constants.BattlePartner(battlerAtk)
		if e.IsBattleMoveSpecial(move) && s.IsBattlerAlive(partner) {
			pa := e.GetBattlerAbility(partner)
			if pa == constants.AbilityPlus || (s.BattleCfg.PlusMinusInteraction >= constants.Gen5 && pa == constants.AbilityMinus) {
				modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, mathutil.ToUQ4_12(1.5))
			}
		}
	case constants.AbilityFlowerGift:
		if s.BattleMons[battlerAtk].Species == constants.SpeciesCherrimSunshine &&
			e.IsBattlerWeatherAffected(battlerAtk, constants.BWeatherSun) && e.IsBattleMovePhysical(move) {
			modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, mathutil.ToUQ4_12(1.5))
		}
	case constants.AbilityHustle:
		if e.IsBattleMovePhysical(move) {
			modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, mathutil.ToUQ4_12(1.5))
		}
	case constants.AbilityStakeout:
		if s.Struct.BattlerState[battlerDef].IsFirstTurn == 2 {
			modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, eff2)
		}
	case constants.AbilityGuts:
		if (s.BattleMons[battlerAtk].Status1&constants.Status1Any) != 0 && e.IsBattleMovePhysical(move) {
			modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, mathutil.ToUQ4_12(1.5))
		}
	case constants.AbilityTransistor:
		if moveType == constants.TypeElectric {
			if s.BattleCfg.TransistorBoost >= constants.Gen9 {
				modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.3))
			} else {
				modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.5))
			}
		}
	case constants.AbilityDragonsMaw:
		if moveType == constants.TypeDragon {
			modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.5))
		}
	case constants.AbilityGorillaTactics:
		if e.IsBattleMovePhysical(move) {
			modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.5))
		}
	case constants.AbilityRockyPayload:
		if moveType == constants.TypeRock {
			modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.5))
		}
	case constants.AbilityProtosynthesis:
		if !s.BattleMons[battlerAtk].Volatiles.Transformed &&
			((ctx.Weather&constants.BWeatherSun) != 0 || s.BattleMons[battlerAtk].Volatiles.BoosterEnergyActivated) {
			hs := e.GetParadoxBoostedStatID(battlerAtk)
			if (e.IsBattleMovePhysical(move) && hs == constants.StatAtk) || (e.IsBattleMoveSpecial(move) && hs == constants.StatSpAtk) {
				modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.3))
			}
		}
	case constants.AbilityQuarkDrive:
		if !s.BattleMons[battlerAtk].Volatiles.Transformed &&
			((ctx.FieldStatuses&constants.StatusFieldElectricTerrain) != 0 || s.BattleMons[battlerAtk].Volatiles.BoosterEnergyActivated) {
			hs := e.GetParadoxBoostedStatID(battlerAtk)
			if (e.IsBattleMovePhysical(move) && hs == constants.StatAtk) || (e.IsBattleMoveSpecial(move) && hs == constants.StatSpAtk) {
				modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.3))
			}
		}
	case constants.AbilityOrichalcumPulse:
		if (ctx.Weather&constants.BWeatherSun) != 0 && e.IsBattleMovePhysical(move) && ctx.HoldEffectAtk != constants.HoldEffectUtilityUmbrella {
			modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.3333))
		}
	case constants.AbilityHadronEngine:
		if (ctx.FieldStatuses&constants.StatusFieldElectricTerrain) != 0 && e.IsBattleMoveSpecial(move) {
			modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.3333))
		}
	}

	switch ctx.AbilityDef {
	case constants.AbilityThickFat:
		if moveType == constants.TypeFire || moveType == constants.TypeIce {
			modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, eff05)
			if ctx.UpdateFlags {
				s.RecordAbilityBattle(battlerDef, constants.AbilityThickFat)
			}
		}
	case constants.AbilityPurifyingSalt:
		if moveType == constants.TypeGhost {
			modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, eff05)
			if ctx.UpdateFlags {
				s.RecordAbilityBattle(battlerDef, constants.AbilityPurifyingSalt)
			}
		}
	}

	partnerAtk := constants.BattlePartner(battlerAtk)
	if s.IsBattlerAlive(partnerAtk) && e.GetBattlerAbility(partnerAtk) == constants.AbilityFlowerGift &&
		s.BattleMons[partnerAtk].Species == constants.SpeciesCherrimSunshine &&
		e.IsBattlerWeatherAffected(partnerAtk, constants.BWeatherSun) && e.IsBattleMovePhysical(move) {
		modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, mathutil.ToUQ4_12(1.5))
	}

	if e.IsBattleMoveSpecial(move) && !s.BattleMons[battlerAtk].Volatiles.VesselOfRuin &&
		e.isRuinStatusActive(func(v *state.Volatiles) bool { return v.VesselOfRuin }) {
		modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, mathutil.ToUQ4_12(0.75))
	}
	if e.IsBattleMovePhysical(move) && !s.BattleMons[battlerAtk].Volatiles.TabletsOfRuin &&
		e.isRuinStatusActive(func(v *state.Volatiles) bool { return v.TabletsOfRuin }) {
		modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, mathutil.ToUQ4_12(0.75))
	}

	switch ctx.HoldEffectAtk {
	case constants.HoldEffectThickClub:
		if (atkBaseSp == constants.SpeciesCubone || atkBaseSp == constants.SpeciesMarowak) && e.IsBattleMovePhysical(move) {
			modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, eff2)
		}
	case constants.HoldEffectDeepSeaTooth:
		if s.BattleMons[battlerAtk].Species == constants.SpeciesClamperl && e.IsBattleMoveSpecial(move) {
			modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, eff2)
		}
	case constants.HoldEffectLightBall:
		if atkBaseSp == constants.SpeciesPikachu && (s.BattleCfg.LightBallAttackBoost >= constants.Gen4 || e.IsBattleMoveSpecial(move)) {
			modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, eff2)
		}
	case constants.HoldEffectChoiceBand:
		if e.IsBattleMovePhysical(move) && e.GetActiveGimmick(battlerAtk) != state.GimmickDynamax {
			modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, mathutil.ToUQ4_12(1.5))
		}
	case constants.HoldEffectChoiceSpecs:
		if e.IsBattleMoveSpecial(move) && e.GetActiveGimmick(battlerAtk) != state.GimmickDynamax {
			modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, mathutil.ToUQ4_12(1.5))
		}
	}

	modifier = e.applyOffensiveBadgeBoost(modifier, battlerAtk, move)
	return mathutil.UQ4_12MultiplyByIntHalfDown(modifier, atkStat)
}

func (e *Engine) canSpeciesEvolve(species constants.SpeciesID) bool {
	if e.S.Snap == nil {
		return false
	}
	sp, ok := e.S.Snap.Species[species]
	if !ok {
		return false
	}
	for _, ev := range sp.Evolutions {
		if ev.Method != 0 && ev.TargetSpecies != constants.SpeciesNone {
			return true
		}
	}
	return false
}

func (e *Engine) calcDefenseStat(ctx *state.BattleContext) uint32 {
	s := e.S
	battlerDef := ctx.BattlerDef
	move := ctx.Move
	var moveEffect constants.BattleMoveEffects
	if s.Snap != nil {
		moveEffect = s.Snap.GetMoveEffect(move)
	}

	def := uint32(s.BattleMons[battlerDef].Defense)
	spDef := uint32(s.BattleMons[battlerDef].SpDefense)
	var defStat uint32
	var usesDefStat bool
	var defStage int8

	if moveEffect == constants.EffectPsyshock || e.IsBattleMovePhysical(move) {
		if (ctx.FieldStatuses & constants.StatusFieldWonderRoom) != 0 {
			defStat = spDef
			usesDefStat = false
		} else {
			defStat = def
			usesDefStat = true
		}
		defStage = s.BattleMons[battlerDef].StatStages[constants.StatDef]
	} else {
		if (ctx.FieldStatuses & constants.StatusFieldWonderRoom) != 0 {
			defStat = def
			usesDefStat = true
		} else {
			defStat = spDef
			usesDefStat = false
		}
		defStage = s.BattleMons[battlerDef].StatStages[constants.StatSpDef]
	}

	if s.BattleCfg.ExplosionDefense < constants.Gen5 && s.Snap != nil && s.Snap.IsExplosionMove(move) {
		defStat /= 2
	}
	if ctx.IsCrit && defStage > constants.DefaultStatStage {
		defStage = constants.DefaultStatStage
	}
	if ctx.AbilityAtk == constants.AbilityUnaware {
		defStage = constants.DefaultStatStage
	}
	if s.Snap != nil && s.Snap.MoveIgnoresDefenseEvasionStages(move) {
		defStage = constants.DefaultStatStage
	}

	num, den := StatStageRatio(defStage)
	defStat = defStat * num / den
	modifier := mathutil.UQ4_12One

	if ctx.IsSelfInflicted {
		res := mathutil.UQ4_12MultiplyByIntHalfDown(e.applyDefensiveBadgeBoost(modifier, battlerDef, move), defStat)
		if res == 0 {
			return 1
		}
		return res
	}

	switch ctx.AbilityDef {
	case constants.AbilityMarvelScale:
		if (s.BattleMons[battlerDef].Status1&constants.Status1Any) != 0 && usesDefStat {
			modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, mathutil.ToUQ4_12(1.5))
			if ctx.UpdateFlags {
				s.RecordAbilityBattle(battlerDef, constants.AbilityMarvelScale)
			}
		}
	case constants.AbilityFurCoat:
		if usesDefStat {
			modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, eff2)
			if ctx.UpdateFlags {
				s.RecordAbilityBattle(battlerDef, constants.AbilityFurCoat)
			}
		}
	case constants.AbilityGrassPelt:
		if (ctx.FieldStatuses&constants.StatusFieldGrassyTerrain) != 0 && usesDefStat {
			modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, mathutil.ToUQ4_12(1.5))
			if ctx.UpdateFlags {
				s.RecordAbilityBattle(battlerDef, constants.AbilityGrassPelt)
			}
		}
	case constants.AbilityFlowerGift:
		if s.BattleMons[battlerDef].Species == constants.SpeciesCherrimSunshine &&
			e.IsBattlerWeatherAffected(battlerDef, constants.BWeatherSun) && !usesDefStat {
			modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, mathutil.ToUQ4_12(1.5))
		}
	case constants.AbilityProtosynthesis:
		if !s.BattleMons[battlerDef].Volatiles.Transformed &&
			(((ctx.Weather&constants.BWeatherSun) != 0 && e.HasWeatherEffect()) || s.BattleMons[battlerDef].Volatiles.BoosterEnergyActivated) {
			hs := e.GetParadoxBoostedStatID(battlerDef)
			if (e.IsBattleMovePhysical(move) && hs == constants.StatDef) || (e.IsBattleMoveSpecial(move) && hs == constants.StatSpDef) {
				modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.3))
			}
		}
	case constants.AbilityQuarkDrive:
		if !s.BattleMons[battlerDef].Volatiles.Transformed &&
			((s.FieldStatuses&constants.StatusFieldElectricTerrain) != 0 || s.BattleMons[battlerDef].Volatiles.BoosterEnergyActivated) {
			hs := e.GetParadoxBoostedStatID(battlerDef)
			if (e.IsBattleMovePhysical(move) && hs == constants.StatDef) || (e.IsBattleMoveSpecial(move) && hs == constants.StatSpDef) {
				modifier = mathutil.UQ4_12Multiply(modifier, mathutil.ToUQ4_12(1.3))
			}
		}
	}

	partnerDef := constants.BattlePartner(battlerDef)
	if s.IsBattlerAlive(partnerDef) && e.GetBattlerAbility(partnerDef) == constants.AbilityFlowerGift &&
		s.BattleMons[partnerDef].Species == constants.SpeciesCherrimSunshine &&
		e.IsBattlerWeatherAffected(partnerDef, constants.BWeatherSun) && !usesDefStat {
		modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, mathutil.ToUQ4_12(1.5))
	}

	if usesDefStat && !s.BattleMons[battlerDef].Volatiles.SwordOfRuin &&
		e.isRuinStatusActive(func(v *state.Volatiles) bool { return v.SwordOfRuin }) {
		modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, mathutil.ToUQ4_12(0.75))
	}
	if !usesDefStat && !s.BattleMons[battlerDef].Volatiles.BeadsOfRuin &&
		e.isRuinStatusActive(func(v *state.Volatiles) bool { return v.BeadsOfRuin }) {
		modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, mathutil.ToUQ4_12(0.75))
	}

	switch ctx.HoldEffectDef {
	case constants.HoldEffectDeepSeaScale:
		if s.BattleMons[battlerDef].Species == constants.SpeciesClamperl && !usesDefStat {
			modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, eff2)
		}
	case constants.HoldEffectMetalPowder:
		if s.BattleMons[battlerDef].Species == constants.SpeciesDitto && usesDefStat && !s.BattleMons[battlerDef].Volatiles.Transformed {
			modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, eff2)
		}
	case constants.HoldEffectEviolite:
		sp := s.BattleMons[battlerDef].Species
		if s.BattleMons[battlerDef].Volatiles.Transformed && s.BattleMons[battlerDef].Volatiles.TransformedMonSpecies != constants.SpeciesNone {
			sp = s.BattleMons[battlerDef].Volatiles.TransformedMonSpecies
		}
		if e.canSpeciesEvolve(sp) {
			modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, mathutil.ToUQ4_12(1.5))
		}
	case constants.HoldEffectAssaultVest:
		if !usesDefStat {
			modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, mathutil.ToUQ4_12(1.5))
		}
	case constants.HoldEffectSoulDew:
		if s.BattleCfg.SoulDewBoost < constants.Gen7 &&
			(s.BattleMons[battlerDef].Species == constants.SpeciesLatias || s.BattleMons[battlerDef].Species == constants.SpeciesLatios) &&
			(s.BattleTypeFlags&constants.BattleTypeFrontier) == 0 && !usesDefStat {
			modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, mathutil.ToUQ4_12(1.5))
		}
	}

	defTypes := e.GetBattlerTypes(battlerDef, false)
	if s.BattleCfg.SandstormSpDefBoost >= constants.Gen4 && state.HasAnyType(defTypes, constants.TypeRock) &&
		e.IsBattlerWeatherAffected(battlerDef, constants.BWeatherSandstorm) && !usesDefStat {
		modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, mathutil.ToUQ4_12(1.5))
	}
	if state.HasAnyType(defTypes, constants.TypeIce) &&
		e.IsBattlerWeatherAffected(battlerDef, constants.BWeatherSnow) && usesDefStat {
		modifier = mathutil.UQ4_12MultiplyHalfDown(modifier, mathutil.ToUQ4_12(1.5))
	}

	modifier = e.applyDefensiveBadgeBoost(modifier, battlerDef, move)
	res := mathutil.UQ4_12MultiplyByIntHalfDown(modifier, defStat)
	if res == 0 {
		return 1
	}
	return res
}

func calculateBaseDamage(power, userFinalAttack, level, targetFinalDefense uint32) int32 {
	if targetFinalDefense == 0 {
		targetFinalDefense = 1
	}
	return int32(power*userFinalAttack*(2*level/5+2)/targetFinalDefense/50 + 2)
}

func applyDmgMod(dmg int32, mod mathutil.UQ4_12) int32 {
	if dmg <= 0 {
		return dmg
	}
	return int32(mathutil.UQ4_12MultiplyByIntHalfDown(mod, uint32(dmg)))
}

func (e *Engine) getTargetDamageModifier(ctx *state.BattleContext) mathutil.UQ4_12 {
	if e.S.IsDoubleBattle() {
		cnt := e.GetMoveTargetCount(ctx)
		if cnt == 2 {
			if e.S.BattleCfg.MultipleTargetsDmg >= constants.Gen4 {
				return mathutil.ToUQ4_12(0.75)
			}
			return eff05
		}
		if cnt >= 3 {
			if e.S.BattleCfg.MultipleTargetsDmg >= constants.Gen4 {
				return mathutil.ToUQ4_12(0.75)
			}
			return eff1
		}
	}
	return eff1
}

func (e *Engine) getParentalBondModifier(battlerAtk constants.BattlerID) mathutil.UQ4_12 {
	if e.S.SpecialStatuses[battlerAtk].ParentalBondState != constants.ParentalBond2ndHit {
		return eff1
	}
	if e.S.BattleCfg.ParentalBondDmg >= constants.Gen7 {
		return mathutil.ToUQ4_12(0.25)
	}
	return eff05
}

func (e *Engine) getSameTypeAttackBonusModifier(ctx *state.BattleContext) mathutil.UQ4_12 {
	if ctx.MoveType == constants.TypeMystery {
		return eff1
	}
	if e.S.Struct.PledgeMove && state.HasAnyType(e.GetBattlerTypes(constants.BattlePartner(ctx.BattlerAtk), false), ctx.MoveType) {
		if ctx.AbilityAtk == constants.AbilityAdaptability {
			return eff2
		}
		return mathutil.ToUQ4_12(1.5)
	}
	if !state.HasAnyType(e.GetBattlerTypes(ctx.BattlerAtk, false), ctx.MoveType) || ctx.Move == constants.MoveStruggle || ctx.Move == constants.MoveNone {
		return eff1
	}
	if ctx.AbilityAtk == constants.AbilityAdaptability {
		return eff2
	}
	return mathutil.ToUQ4_12(1.5)
}

func (e *Engine) getWeatherDamageModifier(ctx *state.BattleContext) mathutil.UQ4_12 {
	if ctx.Weather == constants.BWeatherNone {
		return eff1
	}
	if e.S.Snap != nil && e.S.Snap.GetMoveEffect(ctx.Move) == constants.EffectHydroSteam &&
		(ctx.Weather&constants.BWeatherSun) != 0 && ctx.HoldEffectAtk != constants.HoldEffectUtilityUmbrella {
		return mathutil.ToUQ4_12(1.5)
	}
	if ctx.HoldEffectDef == constants.HoldEffectUtilityUmbrella {
		return eff1
	}
	if (ctx.Weather & constants.BWeatherRain) != 0 {
		if ctx.MoveType == constants.TypeFire {
			return eff05
		}
		if ctx.MoveType == constants.TypeWater {
			return mathutil.ToUQ4_12(1.5)
		}
		return eff1
	}
	if (ctx.Weather & constants.BWeatherSun) != 0 {
		if ctx.MoveType == constants.TypeWater {
			return eff05
		}
		if ctx.MoveType == constants.TypeFire {
			return mathutil.ToUQ4_12(1.5)
		}
		return eff1
	}
	return eff1
}

func (e *Engine) getBurnOrFrostbiteModifier(ctx *state.BattleContext) mathutil.UQ4_12 {
	var moveEffect constants.BattleMoveEffects
	if e.S.Snap != nil {
		moveEffect = e.S.Snap.GetMoveEffect(ctx.Move)
	}
	st := e.S.BattleMons[ctx.BattlerAtk].Status1
	if (st&constants.Status1Burn) != 0 && e.IsBattleMovePhysical(ctx.Move) &&
		(e.S.BattleCfg.BurnFacadeDmg < constants.Gen6 || moveEffect != constants.EffectFacade) &&
		ctx.AbilityAtk != constants.AbilityGuts {
		return eff05
	}
	if (st&constants.Status1Frostbite) != 0 && e.IsBattleMoveSpecial(ctx.Move) &&
		(e.S.BattleCfg.BurnFacadeDmg < constants.Gen6 || moveEffect != constants.EffectFacade) {
		return eff05
	}
	return eff1
}

func (e *Engine) getCriticalModifier(isCrit bool) mathutil.UQ4_12 {
	if !isCrit {
		return eff1
	}
	if e.S.BattleCfg.CritMultiplier >= constants.Gen6 {
		return mathutil.ToUQ4_12(1.5)
	}
	return eff2
}

func (e *Engine) getZMaxMoveAgainstProtectionModifier(ctx *state.BattleContext) mathutil.UQ4_12 {
	if !IsZMove(ctx.Move) && !IsMaxMove(ctx.Move) {
		return eff1
	}
	prot := model.ProtectMethod(e.S.ProtectStructs[ctx.BattlerDef].Protected)
	if prot != model.ProtectNone && prot != model.ProtectMaxGuard &&
		prot != model.ProtectWideGuard && prot != model.ProtectQuickGuard && prot != model.ProtectCraftyShield && prot != model.ProtectMatBlock {
		return mathutil.ToUQ4_12(0.25)
	}
	return eff1
}

func (e *Engine) getScreensModifier(ctx *state.BattleContext) mathutil.UQ4_12 {
	sideSt := e.S.SideStatuses[e.S.GetBattlerSide(ctx.BattlerDef)]
	lightScreen := (sideSt&constants.SideStatusLightScreen) != 0 && e.IsBattleMoveSpecial(ctx.Move)
	reflect := (sideSt&constants.SideStatusReflect) != 0 && e.IsBattleMovePhysical(ctx.Move)
	auroraVeil := (sideSt & constants.SideStatusAuroraVeil) != 0
	if ctx.IsCrit || ctx.IsSelfInflicted {
		return eff1
	}
	if ctx.AbilityAtk == constants.AbilityInfiltrator && !e.S.IsBattlerAlly(ctx.BattlerAtk, ctx.BattlerDef) {
		if ctx.UpdateFlags {
			e.S.RecordAbilityBattle(ctx.BattlerAtk, ctx.AbilityAtk)
		}
		return eff1
	}
	if reflect || lightScreen || auroraVeil {
		if e.S.IsDoubleBattle() {
			return mathutil.ToUQ4_12(0.667)
		}
		return eff05
	}
	return eff1
}

func (e *Engine) getAttackerAbilitiesModifier(ctx *state.BattleContext) mathutil.UQ4_12 {
	switch ctx.AbilityAtk {
	case constants.AbilityNeuroforce:
		if ctx.TypeEffectivenessModifier >= eff2 {
			return mathutil.ToUQ4_12(1.25)
		}
	case constants.AbilitySniper:
		if ctx.IsCrit {
			return mathutil.ToUQ4_12(1.5)
		}
	case constants.AbilityTintedLens:
		if ctx.TypeEffectivenessModifier <= eff05 {
			return eff2
		}
	}
	return eff1
}

func (e *Engine) getDefenderAbilitiesModifier(ctx *state.BattleContext) mathutil.UQ4_12 {
	mod := eff1
	record := false
	switch ctx.AbilityDef {
	case constants.AbilityMultiscale, constants.AbilityShadowShield:
		if e.S.IsBattlerAtMaxHP(ctx.BattlerDef) {
			mod = eff05
			record = true
		}
	case constants.AbilityFilter, constants.AbilitySolidRock, constants.AbilityPrismArmor:
		if ctx.TypeEffectivenessModifier >= eff2 {
			mod = mathutil.ToUQ4_12(0.75)
			record = true
		}
	case constants.AbilityFluffy:
		contact := e.IsMoveMakingContact(ctx.BattlerAtk, ctx.BattlerDef, ctx.AbilityAtk, ctx.HoldEffectAtk, ctx.Move)
		if ctx.MoveType == constants.TypeFire && !contact {
			mod = eff2
			record = true
		}
		if ctx.MoveType != constants.TypeFire && contact {
			mod = eff05
			record = true
		}
	case constants.AbilityPunkRock:
		if e.S.Snap != nil && e.S.Snap.IsSoundMove(ctx.Move) {
			mod = eff05
			record = true
		}
	case constants.AbilityIceScales:
		if e.IsBattleMoveSpecial(ctx.Move) {
			mod = eff05
			record = true
		}
	}
	if record && ctx.UpdateFlags {
		e.S.RecordAbilityBattle(ctx.BattlerDef, ctx.AbilityDef)
	}
	return mod
}

func (e *Engine) getAttackerItemsModifier(ctx *state.BattleContext) mathutil.UQ4_12 {
	switch ctx.HoldEffectAtk {
	case constants.HoldEffectMetronome:
		base := PercentToUQ4_12(uint32(e.GetBattlerHoldEffectParam(ctx.BattlerAtk)))
		turns := uint32(e.S.BattleMons[ctx.BattlerAtk].Volatiles.MetronomeItemCounter)
		if turns > 5 {
			turns = 5
		}
		return mathutil.UQ4_12Add(eff1, base*mathutil.UQ4_12(turns))
	case constants.HoldEffectExpertBelt:
		if ctx.TypeEffectivenessModifier >= eff2 {
			return mathutil.ToUQ4_12(1.2)
		}
	case constants.HoldEffectLifeOrb:
		return mathutil.ToUQ4_12Floored(1.3)
	}
	return eff1
}

func (e *Engine) getDefenderItemsModifier(ctx *state.BattleContext) mathutil.UQ4_12 {
	if ctx.HoldEffectDef == constants.HoldEffectResistBerry {
		if e.IsUnnerveBlocked(ctx.BattlerDef, e.S.BattleMons[ctx.BattlerDef].Item) {
			return eff1
		}
		paramType := constants.Type(e.GetBattlerHoldEffectParam(ctx.BattlerDef))
		if ctx.MoveType == paramType && (ctx.MoveType == constants.TypeNormal || ctx.TypeEffectivenessModifier >= eff2) {
			if ctx.UpdateFlags {
				e.S.SpecialStatuses[ctx.BattlerDef].BerryReduced = true
			}
			if ctx.AICalc && e.S.AICfg.AIDamagesThroughBerries {
				ctx.AICheckBerryModifier = true
			}
			if ctx.AbilityDef == constants.AbilityRipen {
				return mathutil.ToUQ4_12(0.25)
			}
			return eff05
		}
	}
	return eff1
}

func (e *Engine) getOtherModifiers(ctx *state.BattleContext) mathutil.UQ4_12 {
	s := e.S
	snap := s.Snap
	finalMod := eff1
	mul := func(m mathutil.UQ4_12) {
		finalMod = mathutil.UQ4_12MultiplyHalfDown(m, finalMod)
	}

	if snap != nil {
		if snap.MoveIncreasesPowerToMinimizedTargets(ctx.Move) && s.BattleMons[ctx.BattlerDef].Volatiles.Minimize {
			mul(eff2)
		}
		if snap.MoveDamagesUnderground(ctx.Move) && s.BattleMons[ctx.BattlerDef].Volatiles.SemiInvulnerable == constants.StateUnderground {
			mul(eff2)
		}
		if snap.MoveDamagesUnderWater(ctx.Move) && s.BattleMons[ctx.BattlerDef].Volatiles.SemiInvulnerable == constants.StateUnderwater {
			mul(eff2)
		}
		if snap.MoveDamagesAirborneDoubleDamage(ctx.Move) && s.BattleMons[ctx.BattlerDef].Volatiles.SemiInvulnerable == constants.StateOnAir {
			mul(eff2)
		}
	}
	mul(e.getScreensModifier(ctx))
	if snap != nil && snap.GetMoveEffect(ctx.Move) == constants.EffectCollisionCourse && ctx.TypeEffectivenessModifier >= eff2 {
		mul(mathutil.ToUQ4_12(1.3333))
	}

	defPartner := constants.BattlePartner(ctx.BattlerDef)
	defPartnerMod := eff1
	if s.IsBattlerAlive(defPartner) && e.GetBattlerAbility(defPartner) == constants.AbilityFriendGuard {
		defPartnerMod = mathutil.ToUQ4_12(0.75)
	}

	if s.BattleMons[ctx.BattlerAtk].Speed >= s.BattleMons[ctx.BattlerDef].Speed {
		mul(e.getAttackerAbilitiesModifier(ctx))
		mul(e.getDefenderAbilitiesModifier(ctx))
		mul(defPartnerMod)
		mul(e.getAttackerItemsModifier(ctx))
		mul(e.getDefenderItemsModifier(ctx))
	} else {
		mul(e.getDefenderAbilitiesModifier(ctx))
		mul(defPartnerMod)
		mul(e.getAttackerAbilitiesModifier(ctx))
		mul(e.getDefenderItemsModifier(ctx))
		mul(e.getAttackerItemsModifier(ctx))
	}
	return finalMod
}

// ApplyModifiersAfterDmgRoll aplica STAB/Tera, efectividad, quemadura/congelación, Z/Max vs Protect y otros modificadores
// (PBH: ApplyModifiersAfterDmgRoll en src/battle_util.c:7721-7733).
func (e *Engine) ApplyModifiersAfterDmgRoll(ctx *state.BattleContext, dmg int32) int32 {
	if e.GetActiveGimmick(ctx.BattlerAtk) == state.GimmickTera {
		dmg = applyDmgMod(dmg, e.GetTeraMultiplier(ctx))
	} else {
		dmg = applyDmgMod(dmg, e.getSameTypeAttackBonusModifier(ctx))
	}
	dmg = applyDmgMod(dmg, ctx.TypeEffectivenessModifier)
	dmg = applyDmgMod(dmg, e.getBurnOrFrostbiteModifier(ctx))
	dmg = applyDmgMod(dmg, e.getZMaxMoveAgainstProtectionModifier(ctx))
	dmg = applyDmgMod(dmg, e.getOtherModifiers(ctx))
	return dmg
}

// DoFixedDamageMoveCalc calcula movimientos de daño fijo o especial, devolviendo math.MaxInt32 si el movimiento usa la fórmula normal
// (PBH: DoFixedDamageMoveCalc en src/battle_util.c:7735-7814).
func (e *Engine) DoFixedDamageMoveCalc(ctx *state.BattleContext) int32 {
	s := e.S
	if s.Snap == nil {
		return math.MaxInt32
	}
	dmg := int32(math.MaxInt32)

	switch s.Snap.GetMoveEffect(ctx.Move) {
	case constants.EffectLevelDamage:
		dmg = int32(s.BattleMons[ctx.BattlerAtk].Level)
	case constants.EffectPsywave:
		lvl := int32(s.BattleMons[ctx.BattlerAtk].Level)
		if s.BattleCfg.PsywaveDmg >= constants.Gen5 {
			r := int32(s.RNG.Random() % 101)
			dmg = lvl * (r + 50) / 100
		} else if s.BattleCfg.PsywaveDmg >= constants.Gen3 {
			r := int32(s.RNG.Random() % 11)
			dmg = lvl * (r*10 + 50) / 100
		} else {
			dmg = int32(s.RNG.Random()) % (lvl + lvl/2 + 1)
		}
	case constants.EffectFixedHPDamage:
		dmg = int32(s.Snap.GetMoveFixedHPDamage(ctx.Move))
	case constants.EffectFixedPercentDamage:
		dmg = int32(e.GetNonDynamaxHP(ctx.BattlerDef) * s.Snap.GetMoveDamagePercentage(ctx.Move) / 100)
	case constants.EffectFinalGambit:
		dmg = int32(e.GetNonDynamaxHP(ctx.BattlerAtk))
	case constants.EffectBeatUp:
		if s.BattleCfg.BeatUp < constants.Gen5 {
			dmg = e.calcBeatUpDamage(ctx)
		}
	case constants.EffectReflectDamage:
		if !ctx.AICalc {
			pct := int32(s.Snap.GetMoveReflectDamagePercent(ctx.Move))
			var base int32
			if e.GetReflectDamageMoveDamageCategory(ctx.BattlerAtk, ctx.Move) == constants.DamageCategoryPhysical {
				base = int32(s.ProtectStructs[ctx.BattlerAtk].PhysicalDmg)
			} else {
				base = int32(s.ProtectStructs[ctx.BattlerAtk].SpecialDmg)
			}
			dmg = (base - 1) * pct / 100
		}
	case constants.EffectEndeavor:
		defHP := e.GetNonDynamaxHP(ctx.BattlerDef)
		atkHP := uint32(s.BattleMons[ctx.BattlerAtk].HP)
		if defHP <= atkHP {
			dmg = 0
			s.Struct.MoveResultFlags[ctx.BattlerDef] |= constants.MoveResultDoesntAffectFoe
		} else {
			dmg = int32(defHP - atkHP)
		}
	case constants.EffectOHKO:
		dmg = int32(s.BattleMons[ctx.BattlerDef].HP)
	}

	if dmg == math.MaxInt32 {
		return dmg
	}
	s.Struct.MoveResultFlags[ctx.BattlerDef] &^= constants.MoveResultNotVeryEffective | constants.MoveResultSuperEffective
	if dmg == 0 {
		dmg = 1
	}
	return dmg
}

func (e *Engine) doMoveDamageCalcVars(ctx *state.BattleContext) int32 {
	s := e.S
	if ctx.FixedBasePower != 0 {
		s.BattleMovePower = uint16(ctx.FixedBasePower)
	} else {
		s.BattleMovePower = uint16(e.calcMoveBasePowerAfterModifiers(ctx))
	}

	userFinalAtk := e.calcAttackStat(ctx)
	targetFinalDef := e.calcDefenseStat(ctx)
	dmg := calculateBaseDamage(uint32(s.BattleMovePower), userFinalAtk, uint32(s.BattleMons[ctx.BattlerAtk].Level), targetFinalDef)
	dmg = applyDmgMod(dmg, e.getTargetDamageModifier(ctx))
	dmg = applyDmgMod(dmg, e.getParentalBondModifier(ctx.BattlerAtk))
	dmg = applyDmgMod(dmg, e.getWeatherDamageModifier(ctx))
	dmg = applyDmgMod(dmg, e.getCriticalModifier(ctx.IsCrit))
	if s.BattleMons[ctx.BattlerDef].Volatiles.GlaiveRush {
		dmg = applyDmgMod(dmg, eff2)
	}

	if ctx.RandomFactor {
		roll := int32(state.DmgRollPercentHi) - int32(s.RNG.RandomUniform(rng.RNGDamageModifier, 0, state.DmgRollPercentHi-state.DmgRollPercentLo))
		dmg = dmg * roll / 100
	} else {
		if dmg == 0 {
			dmg = 1
		}
		return dmg
	}

	dmg = e.ApplyModifiersAfterDmgRoll(ctx, dmg)
	if dmg == 0 {
		dmg = 1
	}
	return dmg
}

// IsFutureSightAttackerInParty indica si el usuario de Premonición/Deseo Oculto ya no está en campo
// (PBH: IsFutureSightAttackerInParty en src/battle_util.c:7871-7884).
func (e *Engine) IsFutureSightAttackerInParty(battlerAtk, battlerDef constants.BattlerID, move constants.Move) bool {
	s := e.S
	if s.Snap == nil || s.Snap.GetMoveEffect(move) != constants.EffectFutureSight {
		return false
	}
	fsIdx := uint16(s.Struct.FutureSight[battlerDef].PartyIndex)
	if s.IsDoubleBattle() {
		return fsIdx != s.BattlerPartyIndexes[battlerAtk] && fsIdx != s.BattlerPartyIndexes[constants.BattlePartner(battlerAtk)]
	}
	return fsIdx != s.BattlerPartyIndexes[battlerAtk]
}

func (e *Engine) doFutureSightAttackDamageCalc(ctx *state.BattleContext) int32 {
	s := e.S
	if ctx.TypeEffectivenessModifier == eff0 || s.Snap == nil {
		return 0
	}
	party := s.GetBattlerParty(ctx.BattlerAtk)
	fsIdx := s.Struct.FutureSight[ctx.BattlerDef].PartyIndex
	if party == nil || fsIdx >= constants.PartySize {
		return 0
	}
	mon := &party[fsIdx]
	s.BattleMovePower = s.Snap.GetMovePower(ctx.Move)
	var userAtk uint32
	if e.IsBattleMovePhysical(ctx.Move) {
		userAtk = uint32(mon.Attack)
	} else {
		userAtk = uint32(mon.SpAttack)
	}
	targetDef := e.calcDefenseStat(ctx)
	dmg := calculateBaseDamage(uint32(s.BattleMovePower), userAtk, uint32(mon.Level), targetDef)
	dmg = applyDmgMod(dmg, e.getCriticalModifier(ctx.IsCrit))
	if ctx.RandomFactor {
		roll := int32(state.DmgRollPercentHi) - int32(s.RNG.RandomUniform(rng.RNGDamageModifier, 0, state.DmgRollPercentHi-state.DmgRollPercentLo))
		dmg = dmg * roll / 100
	}
	if sp, ok := s.Snap.Species[mon.Box.Species]; ok && (sp.Types[0] == ctx.MoveType || sp.Types[1] == ctx.MoveType) {
		dmg = applyDmgMod(dmg, mathutil.ToUQ4_12(1.5))
	}
	dmg = applyDmgMod(dmg, ctx.TypeEffectivenessModifier)
	if dmg == 0 {
		dmg = 1
	}
	return dmg
}

// --- Críticos y ajuste final ---

func (e *Engine) getCriticalHitOdds(stage int32) uint32 {
	if stage < 0 {
		stage = 0
	}
	if int(stage) >= len(criticalHitOdds) {
		stage = int32(len(criticalHitOdds) - 1)
	}
	switch {
	case e.S.BattleCfg.CritChance >= constants.Gen7:
		return gen7CriticalHitOdds[stage]
	case e.S.BattleCfg.CritChance == constants.Gen6:
		return gen6CriticalHitOdds[stage]
	case e.S.BattleCfg.CritChance == constants.Gen2:
		return gen2CriticalHitOdds[stage]
	default:
		return criticalHitOdds[stage]
	}
}

func (e *Engine) getHoldEffectCritChanceIncrease(battler constants.BattlerID, holdEffect constants.HoldEffect) int32 {
	sp := e.S.BattleMons[battler].Species
	switch holdEffect {
	case constants.HoldEffectScopeLens:
		return 1
	case constants.HoldEffectLuckyPunch:
		if sp == constants.SpeciesChansey {
			return 2
		}
	case constants.HoldEffectLeek:
		if entity.GetBaseSpeciesID(e.S.Snap, sp) == constants.SpeciesFarfetchd || sp == constants.SpeciesSirfetchd {
			return 2
		}
	}
	return 0
}

// CalcCritChanceStage calcula la etapa de golpe crítico (Gen 2–9) (PBH: CalcCritChanceStage en src/battle_util.c:7953-7995).
func (e *Engine) CalcCritChanceStage(ctx *state.BattleContext) int32 {
	s := e.S
	var crit int32
	if (s.SideStatuses[s.GetBattlerSide(ctx.BattlerDef)] & constants.SideStatusLuckyChant) != 0 {
		crit = state.CriticalHitBlocked
	} else if s.BattleMons[ctx.BattlerAtk].Volatiles.LaserFocus ||
		(s.Snap != nil && s.Snap.MoveAlwaysCrits(ctx.Move)) ||
		(ctx.AbilityAtk == constants.AbilityMerciless && (s.BattleMons[ctx.BattlerDef].Status1&constants.Status1PsnAny) != 0) {
		crit = state.CriticalHitAlways
	} else {
		v := &s.BattleMons[ctx.BattlerAtk].Volatiles
		if v.FocusEnergy {
			crit += 2
		}
		if v.DragonCheer {
			crit++
		}
		if s.Snap != nil {
			crit += int32(s.Snap.GetMoveCriticalHitStage(ctx.Move))
		}
		crit += e.getHoldEffectCritChanceIncrease(ctx.BattlerAtk, ctx.HoldEffectAtk)
		if ctx.AbilityAtk == constants.AbilitySuperLuck {
			crit++
		}
		crit += int32(v.BonusCritStages)
		if int(crit) >= len(criticalHitOdds) {
			crit = int32(len(criticalHitOdds) - 1)
		}
	}

	if crit != state.CriticalHitBlocked && (ctx.AbilityDef == constants.AbilityBattleArmor || ctx.AbilityDef == constants.AbilityShellArmor) {
		if ctx.UpdateFlags {
			if crit == state.CriticalHitAlways || e.getCriticalHitOdds(crit) == 1 {
				s.RecordAbilityBattle(ctx.BattlerDef, ctx.AbilityDef)
			}
		}
		crit = state.CriticalHitBlocked
	}
	return crit
}

// CalcCritChanceStageGen1 calcula el umbral de crítico de Generación 1 (PBH: CalcCritChanceStageGen1 en src/battle_util.c:8002-8052).
func (e *Engine) CalcCritChanceStageGen1(ctx *state.BattleContext) int32 {
	s := e.S
	var baseSpeed int32
	var moveCritStage int32
	if s.Snap != nil {
		baseSpeed = int32(s.Snap.Species[s.BattleMons[ctx.BattlerAtk].Species].BaseSpeed)
		moveCritStage = int32(s.Snap.GetMoveCriticalHitStage(ctx.Move))
	}
	v := &s.BattleMons[ctx.BattlerAtk].Volatiles
	crit := baseSpeed / 2
	if moveCritStage > 0 {
		crit *= 8 * moveCritStage
	}
	if v.BonusCritStages > 0 {
		crit *= int32(v.BonusCritStages)
	}
	if v.FocusEnergy {
		crit *= 4
	} else if v.DragonCheer {
		crit *= 2
	}
	if holdCrit := e.getHoldEffectCritChanceIncrease(ctx.BattlerAtk, ctx.HoldEffectAtk); holdCrit > 0 {
		crit *= 4 * holdCrit
	}
	if ctx.AbilityAtk == constants.AbilitySuperLuck {
		crit *= 4
	}
	if crit > 255 {
		crit = 255
	}
	if ctx.AbilityDef == constants.AbilityBattleArmor || ctx.AbilityDef == constants.AbilityShellArmor {
		if ctx.UpdateFlags {
			s.RecordAbilityBattle(ctx.BattlerDef, ctx.AbilityDef)
		}
		return state.CriticalHitBlocked
	}
	if v.LaserFocus ||
		(s.Snap != nil && s.Snap.MoveAlwaysCrits(ctx.Move)) ||
		(ctx.AbilityAtk == constants.AbilityMerciless && (s.BattleMons[ctx.BattlerDef].Status1&constants.Status1PsnAny) != 0) {
		return state.CriticalHitAlways
	}
	return crit
}

func (e *Engine) isCriticalHit(ctx *state.BattleContext) bool {
	s := e.S
	if (s.BattleTypeFlags&(constants.BattleTypeCatchTutorial|constants.BattleTypeFirstBattle)) != 0 || ctx.IsSelfInflicted {
		return false
	}
	if (s.SideStatuses[s.GetBattlerSide(ctx.BattlerDef)] & constants.SideStatusLuckyChant) != 0 {
		return false
	}

	var critChance int32
	if s.BattleCfg.CritChance == constants.Gen1 {
		critChance = e.CalcCritChanceStageGen1(ctx)
	} else {
		critChance = e.CalcCritChanceStage(ctx)
	}

	var isCrit bool
	switch {
	case critChance == state.CriticalHitBlocked:
		isCrit = false
	case critChance == state.CriticalHitAlways:
		isCrit = true
	case s.BattleCfg.CritChance == constants.Gen1:
		isCrit = s.RNG.RandomChance(rng.RNGCriticalHit, uint16(critChance), 256)
	case s.BattleCfg.CritChance == constants.Gen2:
		isCrit = s.RNG.RandomChance(rng.RNGCriticalHit, uint16(e.getCriticalHitOdds(critChance)), 256)
	default:
		isCrit = s.RNG.RandomChance(rng.RNGCriticalHit, 1, uint16(e.getCriticalHitOdds(critChance)))
	}

	if isCrit && s.IsOnPlayerSide(ctx.BattlerAtk) &&
		!((s.BattleTypeFlags&constants.BattleTypeMulti) != 0 && s.GetBattlerPosition(ctx.BattlerAtk) == constants.BPositionPlayerLeft) {
		if idx := s.BattlerPartyIndexes[ctx.BattlerAtk]; idx < constants.PartySize {
			s.PartyCriticalHits[idx]++
		}
	}
	s.SpecialStatuses[ctx.BattlerDef].CriticalHit = isCrit
	return isCrit
}

// GetAdjustedDamage aplica False Swipe, Aguante, Banda Focus, Robustez (Gen 5+) y Cinta Focus
// (PBH: GetAdjustedDamage en src/battle_util.c:8090-8150).
func (e *Engine) GetAdjustedDamage(ctx *state.BattleContext, damage int32) int32 {
	s := e.S
	if e.DoesSubstituteBlockMove(ctx.BattlerAtk, ctx.BattlerDef, ctx.Move) ||
		e.DoesDisguiseBlockMove(ctx.BattlerDef, ctx.Move) ||
		e.DoesIceFaceBlockMove(ctx.BattlerDef, ctx.Move) {
		return damage
	}
	if int32(s.BattleMons[ctx.BattlerDef].HP) > damage {
		return damage
	}

	enduredHit := false
	randPct := uint8(s.RNG.Random() % 100)

	switch {
	case s.Snap != nil && s.Snap.GetMoveEffect(ctx.Move) == constants.EffectFalseSwipe:
		enduredHit = true
	case s.BattleMons[ctx.BattlerDef].Volatiles.Endured:
		enduredHit = true
		s.Struct.MoveResultFlags[ctx.BattlerDef] |= constants.MoveResultFoeEndured
	case ctx.HoldEffectDef == constants.HoldEffectFocusBand && randPct < e.GetBattlerHoldEffectParam(ctx.BattlerDef):
		enduredHit = true
		s.RecordItemEffectBattle(ctx.BattlerDef, ctx.HoldEffectDef)
		s.LastUsedItem = s.BattleMons[ctx.BattlerDef].Item
		s.Struct.MoveResultFlags[ctx.BattlerDef] |= constants.MoveResultFoeHungOn
	case s.BattleCfg.Sturdy >= constants.Gen5 && ctx.AbilityDef == constants.AbilitySturdy && s.IsBattlerAtMaxHP(ctx.BattlerDef):
		enduredHit = true
		s.RecordAbilityBattle(ctx.BattlerDef, constants.AbilitySturdy)
		s.LastUsedAbility = constants.AbilitySturdy
		s.Struct.MoveResultFlags[ctx.BattlerDef] |= constants.MoveResultSturdied
	case ctx.HoldEffectDef == constants.HoldEffectFocusSash && s.IsBattlerAtMaxHP(ctx.BattlerDef):
		enduredHit = true
		s.RecordItemEffectBattle(ctx.BattlerDef, ctx.HoldEffectDef)
		s.LastUsedItem = s.BattleMons[ctx.BattlerDef].Item
		s.Struct.MoveResultFlags[ctx.BattlerDef] |= constants.MoveResultFoeHungOn
	}

	if enduredHit {
		damage = int32(s.BattleMons[ctx.BattlerDef].HP) - 1
		s.ProtectStructs[ctx.BattlerDef].AssuranceDoubled = true
	}
	return damage
}

// CalculateMoveDamage ejecuta el cálculo completo de daño de combate incluyendo habilidades, efectividad, crítico y aguante
// (PBH: CalculateMoveDamage en src/battle_util.c:8152-8170).
func (e *Engine) CalculateMoveDamage(ctx *state.BattleContext) int32 {
	ctx.AbilityAtk = e.GetBattlerAbility(ctx.BattlerAtk)
	ctx.AbilityDef = e.GetBattlerAbility(ctx.BattlerDef)
	ctx.HoldEffectAtk = e.GetBattlerHoldEffect(ctx.BattlerAtk)
	ctx.HoldEffectDef = e.GetBattlerHoldEffect(ctx.BattlerDef)

	ctx.TypeEffectivenessModifier = e.CalcTypeEffectivenessMultiplier(ctx)
	ctx.IsCrit = e.isCriticalHit(ctx)

	var dmg int32
	if e.IsFutureSightAttackerInParty(ctx.BattlerAtk, ctx.BattlerDef, ctx.Move) {
		dmg = e.doFutureSightAttackDamageCalc(ctx)
	} else if ctx.TypeEffectivenessModifier != eff0 {
		fixed := e.DoFixedDamageMoveCalc(ctx)
		if fixed != math.MaxInt32 {
			dmg = fixed
		} else {
			dmg = e.doMoveDamageCalcVars(ctx)
		}
	}
	return e.GetAdjustedDamage(ctx, dmg)
}

// CalculateMoveDamageVars ejecuta solo la parte variable del cálculo de daño (usado por la IA con ctx.AICalc = true)
// (PBH: CalculateMoveDamageVars en src/battle_util.c:8173-8176).
func (e *Engine) CalculateMoveDamageVars(ctx *state.BattleContext) int32 {
	return e.doMoveDamageCalcVars(ctx)
}

// --- Tipo y categoría dinámicos de movimiento ---

// GetCategoryBasedOnStats compara Ataque y Ataque Especial con sus etapas para Photon Geyser / Tera Blast
// (PBH: GetCategoryBasedOnStats en src/battle_util.c:9152-9167).
func (e *Engine) GetCategoryBasedOnStats(battler constants.BattlerID) constants.DamageCategory {
	bm := &e.S.BattleMons[battler]
	an, ad := StatStageRatio(bm.StatStages[constants.StatAtk])
	sn, sd := StatStageRatio(bm.StatStages[constants.StatSpAtk])
	atk := uint32(bm.Attack) * an / ad
	spAtk := uint32(bm.SpAttack) * sn / sd
	if spAtk >= atk {
		return constants.DamageCategorySpecial
	}
	return constants.DamageCategoryPhysical
}

// SetDynamicMoveCategory ajusta Struct.SwapDamageCategory para Photon Geyser, Shell Side Arm, Tera Blast y Tera Starstorm
// (PBH: SetDynamicMoveCategory en src/battle_util.c:9103-9126).
func (e *Engine) SetDynamicMoveCategory(battlerAtk, battlerDef constants.BattlerID, move constants.Move) {
	s := e.S
	s.Struct.SwapDamageCategory = false
	if s.Snap == nil {
		return
	}
	switch s.Snap.GetMoveEffect(move) {
	case constants.EffectPhotonGeyser:
		s.Struct.SwapDamageCategory = e.GetCategoryBasedOnStats(battlerAtk) == constants.DamageCategoryPhysical
	case constants.EffectShellSideArm:
		if s.Struct.ShellSideArmCategory[battlerAtk][battlerDef] == constants.DamageCategoryPhysical {
			s.Struct.SwapDamageCategory = true
		}
	case constants.EffectTeraBlast:
		if e.GetActiveGimmick(battlerAtk) == state.GimmickTera {
			s.Struct.SwapDamageCategory = e.GetCategoryBasedOnStats(battlerAtk) == constants.DamageCategoryPhysical
		}
	case constants.EffectTeraStarstorm:
		if mon := s.GetBattlerMon(battlerAtk); mon != nil &&
			e.GetActiveGimmick(battlerAtk) == state.GimmickTera &&
			entity.GetBaseSpeciesID(s.Snap, mon.Box.Species) == constants.SpeciesTerapagos {
			s.Struct.SwapDamageCategory = e.GetCategoryBasedOnStats(battlerAtk) == constants.DamageCategoryPhysical
		}
	}
}

func trySetAteType(ability constants.Ability) constants.Type {
	switch ability {
	case constants.AbilityAerilate:
		return constants.TypeFlying
	case constants.AbilityPixilate:
		return constants.TypeFairy
	case constants.AbilityRefrigerate:
		return constants.TypeIce
	case constants.AbilityGalvanize:
		return constants.TypeElectric
	default:
		return constants.TypeNone
	}
}

// GetDynamicMoveType resuelve el tipo dinámico de un movimiento en combate o fuera de él
// (PBH: GetDynamicMoveType en src/battle_main.c:5792-6033).
func (e *Engine) GetDynamicMoveType(mon *entity.Pokemon, move constants.Move, battler constants.BattlerID, monState constants.MonState) constants.Type {
	s := e.S
	if s.Snap == nil {
		return constants.TypeNone
	}
	moveType := s.Snap.GetMoveType(move)
	moveEffect := s.Snap.GetMoveEffect(move)
	gimmick := e.GetActiveGimmick(battler)

	var species constants.SpeciesID
	var heldItem constants.Item
	var holdEffect constants.HoldEffect
	var ability constants.Ability
	var type1, type2, type3 constants.Type

	if monState == constants.MonInBattle {
		if moveEffect == constants.EffectStruggle {
			return constants.TypeMystery
		}
		bm := &s.BattleMons[battler]
		species = bm.Species
		heldItem = bm.Item
		holdEffect = e.GetBattlerHoldEffect(battler)
		ability = e.GetBattlerAbility(battler)
		type1, type2, type3 = bm.Types[0], bm.Types[1], bm.Types[2]
	} else if mon != nil {
		species = mon.Box.Species
		heldItem = mon.Box.HeldItem
		holdEffect = bag.GetItemHoldEffect(s.Snap, heldItem)
		ability = entity.GetAbilityBySpecies(s.Snap, species, mon.Box.AbilityNum)
		if sp, ok := s.Snap.Species[species]; ok {
			type1, type2 = sp.Types[0], sp.Types[1]
		}
		type3 = constants.TypeMystery
	}

	switch moveEffect {
	case constants.EffectWeatherBall:
		if monState == constants.MonInBattle {
			if e.HasWeatherEffect() {
				switch {
				case (s.BattleWeather&constants.BWeatherRain) != 0 && holdEffect != constants.HoldEffectUtilityUmbrella:
					return constants.TypeWater
				case (s.BattleWeather & constants.BWeatherSandstorm) != 0:
					return constants.TypeRock
				case (s.BattleWeather&constants.BWeatherSun) != 0 && holdEffect != constants.HoldEffectUtilityUmbrella:
					return constants.TypeFire
				case (s.BattleWeather & constants.BWeatherIcyAny) != 0:
					return constants.TypeIce
				default:
					return moveType
				}
			}
		} else if s.World != nil {
			switch s.World.GetSavedWeather() {
			case constants.WeatherDrought:
				if holdEffect != constants.HoldEffectUtilityUmbrella {
					return constants.TypeFire
				}
			case constants.WeatherRain, constants.WeatherRainThunderstorm, constants.WeatherDownpour:
				if holdEffect != constants.HoldEffectUtilityUmbrella {
					return constants.TypeWater
				}
			case constants.WeatherSnow:
				return constants.TypeIce
			case constants.WeatherSandstorm:
				return constants.TypeRock
			}
			return moveType
		}

	case constants.EffectHiddenPower:
		var bits uint32
		if monState == constants.MonInBattle {
			bm := &s.BattleMons[battler]
			bits = uint32(bm.HPIV&1) | uint32(bm.AttackIV&1)<<1 | uint32(bm.DefenseIV&1)<<2 |
				uint32(bm.SpeedIV&1)<<3 | uint32(bm.SpAttackIV&1)<<4 | uint32(bm.SpDefenseIV&1)<<5
		} else if mon != nil {
			ivs := mon.Box.IVs
			bits = uint32(ivs[constants.StatHP]&1) | uint32(ivs[constants.StatAtk]&1)<<1 | uint32(ivs[constants.StatDef]&1)<<2 |
				uint32(ivs[constants.StatSpeed]&1)<<3 | uint32(ivs[constants.StatSpAtk]&1)<<4 | uint32(ivs[constants.StatSpDef]&1)<<5
		}
		var hpTypes [constants.NumberOfMonTypes]constants.Type
		hpCount := uint32(0)
		for t := constants.Type(0); t < constants.NumberOfMonTypes; t++ {
			if ti, ok := s.Snap.Types[t]; ok && ti.IsHiddenPowerType {
				hpTypes[hpCount] = t
				hpCount++
			}
		}
		if hpCount > 1 {
			idx := ((hpCount - 1) * bits) / 63
			return hpTypes[idx]
		}

	case constants.EffectChangeTypeOnItem:
		if holdEffect == s.Snap.GetMoveEffectArgHoldEffect(move) {
			return constants.Type(bag.GetItemSecondaryID(s.Snap, heldItem))
		}

	case constants.EffectRevelationDance:
		if gimmick != state.GimmickZMove {
			if gimmick == state.GimmickTera && mon != nil && mon.Box.TeraType != constants.TypeStellar {
				return mon.Box.TeraType
			}
			roost := s.BattleMons[battler].Volatiles.RoostActive
			if type1 != constants.TypeMystery && !(roost && type1 == constants.TypeFlying) {
				return type1
			}
			if type2 != constants.TypeMystery && !(roost && type2 == constants.TypeFlying) {
				return type2
			}
			if roost {
				if s.BattleCfg.RoostPureFlying >= constants.Gen5 {
					return constants.TypeNormal
				}
				return constants.TypeMystery
			}
			if type3 != constants.TypeMystery {
				return type3
			}
			return constants.TypeMystery
		}

	case constants.EffectRagingBull:
		switch species {
		case constants.SpeciesTaurosPaldeaCombat, constants.SpeciesTaurosPaldeaBlaze, constants.SpeciesTaurosPaldeaAqua:
			return s.Snap.Species[species].Types[1]
		}

	case constants.EffectIvyCudgel:
		switch species {
		case constants.SpeciesOgerponWellspring, constants.SpeciesOgerponWellspringTera,
			constants.SpeciesOgerponHearthflame, constants.SpeciesOgerponHearthflameTera,
			constants.SpeciesOgerponCornerstone, constants.SpeciesOgerponCornerstoneTera:
			return s.Snap.Species[species].Types[1]
		}

	case constants.EffectNaturalGift:
		if bag.GetItemPocket(s.Snap, heldItem) == constants.PocketBerries {
			if tp, ok := GetNaturalGiftData(heldItem); ok {
				return tp.Type
			}
		}
		return moveType

	case constants.EffectTerrainPulse:
		if monState == constants.MonInBattle {
			if e.IsAnyTerrainAffected(battler, e.GetBattlerAbility(battler), e.GetBattlerHoldEffect(battler), s.FieldStatuses) {
				switch {
				case (s.FieldStatuses & constants.StatusFieldElectricTerrain) != 0:
					return constants.TypeElectric
				case (s.FieldStatuses & constants.StatusFieldGrassyTerrain) != 0:
					return constants.TypeGrass
				case (s.FieldStatuses & constants.StatusFieldMistyTerrain) != 0:
					return constants.TypeFairy
				case (s.FieldStatuses & constants.StatusFieldPsychicTerrain) != 0:
					return constants.TypePsychic
				default:
					return moveType
				}
			}
		} else if s.World != nil {
			switch s.World.GetSavedWeather() {
			case constants.WeatherRainThunderstorm:
				if s.BattleCfg.ThunderstormTerrain {
					return constants.TypeElectric
				}
			case constants.WeatherFogHorizontal, constants.WeatherFogDiagonal:
				if s.BattleCfg.OverworldFog >= constants.Gen8 {
					return constants.TypeFairy
				}
			}
			return moveType
		}

	case constants.EffectTeraBlast:
		if gimmick == state.GimmickTera && mon != nil {
			return mon.Box.TeraType
		}
	case constants.EffectTeraStarstorm:
		if species == constants.SpeciesTerapagosStellar {
			return constants.TypeStellar
		}
	case constants.EffectNaturePower:
		if monState == constants.MonInBattle {
			return s.Snap.GetMoveType(e.GetNaturePowerMove())
		}
	}

	if s.Snap.IsSoundMove(move) && ability == constants.AbilityLiquidVoice {
		return constants.TypeWater
	}
	if moveEffect == constants.EffectAuraWheel && species == constants.SpeciesMorpekoHangry && ability != constants.AbilityNormalize {
		return constants.TypeDark
	}
	if moveType == constants.TypeNormal && ability != constants.AbilityNormalize &&
		gimmick != state.GimmickDynamax && gimmick != state.GimmickZMove {
		if ate := trySetAteType(ability); ate != constants.TypeNone {
			if monState == constants.MonInBattle {
				s.Struct.BattlerState[battler].AteBoost = true
			}
			return ate
		}
	}
	if moveEffect != constants.EffectChangeTypeOnItem &&
		moveEffect != constants.EffectTerrainPulse &&
		moveEffect != constants.EffectNaturalGift &&
		moveEffect != constants.EffectHiddenPower &&
		moveEffect != constants.EffectWeatherBall &&
		ability == constants.AbilityNormalize &&
		gimmick != state.GimmickZMove {
		if monState == constants.MonInBattle && gimmick != state.GimmickDynamax {
			s.Struct.BattlerState[battler].AteBoost = true
		}
		return constants.TypeNormal
	}

	return constants.TypeNone
}

// SetTypeBeforeUsingMove fija Struct.DynamicMoveType, AteBoost y GemBoost antes de ejecutar move
// (PBH: SetTypeBeforeUsingMove en src/battle_main.c:6035-6066).
func (e *Engine) SetTypeBeforeUsingMove(move constants.Move, battler constants.BattlerID) {
	s := e.S
	heldItem := s.BattleMons[battler].Item
	holdEffect := e.GetBattlerHoldEffect(battler)

	s.Struct.DynamicMoveType = 0
	s.Struct.BattlerState[battler].AteBoost = false
	s.SpecialStatuses[battler].GemBoost = false

	dynType := e.GetDynamicMoveType(s.GetBattlerMon(battler), move, battler, constants.MonInBattle)
	if dynType != constants.TypeNone {
		s.Struct.DynamicMoveType = uint8(dynType) | state.FDynamicTypeSet
	}

	effType := e.GetBattleMoveType(move)
	if ((s.FieldStatuses&constants.StatusFieldIonDeluge) != 0 && effType == constants.TypeNormal) ||
		s.BattleMons[battler].Volatiles.Electrified {
		s.Struct.DynamicMoveType = uint8(constants.TypeElectric) | state.FDynamicTypeSet
	}

	if s.Snap != nil {
		effect := s.Snap.GetMoveEffect(move)
		if holdEffect == constants.HoldEffectGems &&
			uint16(e.GetBattleMoveType(move)) == bag.GetItemSecondaryID(s.Snap, heldItem) &&
			effect != constants.EffectPledge &&
			effect != constants.EffectOHKO {
			s.SpecialStatuses[battler].GemParam = e.GetBattlerHoldEffectParam(battler)
			s.SpecialStatuses[battler].GemBoost = true
		}
	}
}
