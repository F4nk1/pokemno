// PBH Ref: include/item_use.h, src/item_use.c
// Nota de portado: los callbacks de menú, efectos de sonido y ventanas de diálogo GBA se omiten;
// aquí se portan todas las reglas autoritativas de uso de objetos en campo y combate
// (Repelente, Atrayente, Flautas Negra/Blanca, Repartir Exp Gen6+, Cuerda Huida, Buscaobjetos,
// clasificación MT/MO/Piedra, CanThrowBall y CannotUseItemsInBattle).
package bag

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

// BallThrowState representa el resultado de validar si se puede lanzar una Poké Ball en combate
// (PBH: enum BALL_THROW_* en include/item_use.h:57-63).
type BallThrowState uint8

const (
	BallThrowUnableTwoMons BallThrowState = iota
	BallThrowUnableNoRoom
	BallThrowUnableSemiInvulnerable
	BallThrowAble
	BallThrowUnableDisabledFlag
)

// ItemTMHMOrEvolutionStone clasifica un objeto para consultas de menú de equipo
// (PBH: enum ItemTMHMOrEvolutionStone en include/item_use.h:68-73).
type ItemTMHMOrEvolutionStone uint8

const (
	ItemIsOther ItemTMHMOrEvolutionStone = iota
	ItemIsTMHM
	ItemIsEvolutionStone
)

// CheckIfItemIsTMHMOrEvolutionStone clasifica itemID según su FieldUseFunc (PBH: CheckIfItemIsTMHMOrEvolutionStone).
func CheckIfItemIsTMHMOrEvolutionStone(snap *catalog.CatalogSnapshot, itemID constants.Item) ItemTMHMOrEvolutionStone {
	switch GetItemFieldFunc(snap, itemID) {
	case "ItemUseOutOfBattle_TMHM":
		return ItemIsTMHM
	case "ItemUseOutOfBattle_EvolutionStone":
		return ItemIsEvolutionStone
	default:
		if constants.GetItemTMHMIndex(itemID) != 0 {
			return ItemIsTMHM
		}
		return ItemIsOther
	}
}

// UseRepel aplica un Repelente si no hay ya uno activo (REPEL_STEP_COUNT == 0), actualiza VarRepelStepCount
// y VarLastRepelLureUsed y consume el objeto (PBH: ItemUseOutOfBattle_Repel / Task_UseRepel en src/item_use.c).
func UseRepel(b *Bag, itemID constants.Item, ctx BagContext) bool {
	if b == nil || ctx.VarGet == nil || ctx.VarSet == nil {
		return false
	}
	if constants.RepelStepCount(ctx.VarGet(constants.VarRepelStepCount)) != 0 {
		return false
	}
	steps := uint16(GetItemHoldEffectParam(ctx.Snap, itemID))
	if steps == 0 || !b.RemoveItem(itemID, 1, ctx) {
		return false
	}
	ctx.VarSet(constants.VarRepelStepCount, steps)
	if ctx.ItemCfg.VarLastRepelLureUsed != 0 {
		ctx.VarSet(ctx.ItemCfg.VarLastRepelLureUsed, uint16(itemID))
	}
	return true
}

// HandleUseExpiredRepel reaplica el último Repelente usado desde VarLastRepelLureUsed (PBH: HandleUseExpiredRepel).
func HandleUseExpiredRepel(snap *catalog.CatalogSnapshot, itemCfg config.ItemConfig, varGet func(constants.VarID) uint16, varSet func(constants.VarID, uint16)) bool {
	if itemCfg.VarLastRepelLureUsed == 0 || varGet == nil || varSet == nil {
		return false
	}
	last := constants.Item(varGet(itemCfg.VarLastRepelLureUsed))
	if last == constants.ItemNone {
		return false
	}
	varSet(constants.VarRepelStepCount, uint16(GetItemHoldEffectParam(snap, last)))
	return true
}

// UseLure aplica un Atrayente si no hay ya uno activo (LURE_STEP_COUNT == 0), marca RepelLureMask,
// actualiza VarLastRepelLureUsed y consume el objeto (PBH: ItemUseOutOfBattle_Lure / Task_UseLure).
func UseLure(b *Bag, itemID constants.Item, ctx BagContext) bool {
	if b == nil || ctx.VarGet == nil || ctx.VarSet == nil {
		return false
	}
	if constants.LureStepCount(ctx.VarGet(constants.VarRepelStepCount)) != 0 {
		return false
	}
	steps := uint16(GetItemHoldEffectParam(ctx.Snap, itemID))
	if steps == 0 || !b.RemoveItem(itemID, 1, ctx) {
		return false
	}
	ctx.VarSet(constants.VarRepelStepCount, steps|constants.RepelLureMask)
	if ctx.ItemCfg.VarLastRepelLureUsed != 0 {
		ctx.VarSet(ctx.ItemCfg.VarLastRepelLureUsed, uint16(itemID))
	}
	return true
}

// HandleUseExpiredLure reaplica el último Atrayente usado manteniendo RepelLureMask (PBH: HandleUseExpiredLure).
func HandleUseExpiredLure(snap *catalog.CatalogSnapshot, itemCfg config.ItemConfig, varGet func(constants.VarID) uint16, varSet func(constants.VarID, uint16)) bool {
	if itemCfg.VarLastRepelLureUsed == 0 || varGet == nil || varSet == nil {
		return false
	}
	last := constants.Item(varGet(itemCfg.VarLastRepelLureUsed))
	if last == constants.ItemNone {
		return false
	}
	varSet(constants.VarRepelStepCount, uint16(GetItemHoldEffectParam(snap, last))|constants.RepelLureMask)
	return true
}

// UseBlackWhiteFlute activa el efecto mutuamente excluyente de Flauta Blanca (más encuentros) o Flauta Negra
// (menos encuentros) mediante FlagSysEncUpItem y FlagSysEncDownItem (PBH: ItemUseOutOfBattle_BlackWhiteFlute).
func UseBlackWhiteFlute(itemID constants.Item, flagSet, flagClear func(constants.FlagID)) bool {
	if flagSet == nil || flagClear == nil {
		return false
	}
	switch itemID {
	case constants.ItemWhiteFlute:
		flagSet(constants.FlagSysEncUpItem)
		flagClear(constants.FlagSysEncDownItem)
		return true
	case constants.ItemBlackFlute:
		flagSet(constants.FlagSysEncDownItem)
		flagClear(constants.FlagSysEncUpItem)
		return true
	default:
		return false
	}
}

// ToggleGen6ExpShare alterna la flag de Repartir Experiencia cuando I_EXP_SHARE_ITEM >= Gen6
// (PBH: ItemUseOutOfBattle_ExpShare en src/item_use.c:250-276). Devuelve (ok, nowEnabled).
func ToggleGen6ExpShare(
	itemCfg config.ItemConfig,
	flagGet func(constants.FlagID) bool,
	flagSet func(constants.FlagID),
	flagClear func(constants.FlagID),
) (bool, bool) {
	if itemCfg.ExpShareItem < constants.Gen6 || itemCfg.ExpShareFlag == 0 || flagGet == nil || flagSet == nil || flagClear == nil {
		return false, false
	}
	if flagGet(itemCfg.ExpShareFlag) {
		flagClear(itemCfg.ExpShareFlag)
		return true, false
	}
	flagSet(itemCfg.ExpShareFlag)
	return true, true
}

// CanUseDigOrEscapeRope evalúa si el jugador puede escapar del mapa actual con Excavar o Cuerda Huida
// (PBH: CanUseDigOrEscapeRopeOnCurMap en src/item_use.c:1113-1122).
func CanUseDigOrEscapeRope(allowEscaping bool, followerCanLeaveRoute bool) bool {
	if !followerCanLeaveRoute {
		return false
	}
	return allowEscaping
}

// UseEscapeRope valida el uso de Cuerda Huida y la consume solo si I_KEY_ESCAPE_ROPE < Gen8
// (PBH: ItemUseOnFieldCB_EscapeRope / ItemUseOutOfBattle_EscapeRope en src/item_use.c:1100-1134).
func UseEscapeRope(b *Bag, itemID constants.Item, allowEscaping bool, followerCanLeaveRoute bool, ctx BagContext) bool {
	if !CanUseDigOrEscapeRope(allowEscaping, followerCanLeaveRoute) {
		return false
	}
	if ctx.ItemCfg.KeyEscapeRope < constants.Gen8 {
		if b == nil || !b.RemoveItem(itemID, 1, ctx) {
			return false
		}
	}
	return true
}

// GetDirectionToHiddenItem calcula la dirección cardinal hacia el objeto oculto más cercano
// dada la diferencia (dx, dy) exactamente igual a src/item_use.c:626-666.
func GetDirectionToHiddenItem(itemDistanceX, itemDistanceY int16) constants.Direction {
	if itemDistanceX == 0 && itemDistanceY == 0 {
		return constants.DirNone
	}
	absX := itemDistanceX
	if absX < 0 {
		absX = -absX
	}
	absY := itemDistanceY
	if absY < 0 {
		absY = -absY
	}
	if absX > absY {
		if itemDistanceX < 0 {
			return constants.DirEast
		}
		return constants.DirNorth
	}
	if itemDistanceY < 0 {
		return constants.DirSouth
	}
	return constants.DirWest
}

// --- Validaciones de objetos en combate (contrato limpio para P07 sin ciclos DAG) ---

// BallThrowContext aporta el estado de combate necesario para GetBallThrowableState sin depender de P07.
type BallThrowContext struct {
	BothOpponentsAlive      bool
	PartyAndStorageFull     bool
	TargetSemiInvulnerable  bool
	NoCatchingFlagSet       bool
	AllowedToUseBag         bool
	SemiInvulnerableCatchGn constants.Gen // PBH: B_SEMI_INVULNERABLE_CATCH
}

// GetBallThrowableState determina si se puede lanzar una Poké Ball en el turno actual
// (PBH: GetBallThrowableState en src/item_use.c:1142-1157).
func GetBallThrowableState(ctx BallThrowContext) BallThrowState {
	if ctx.BothOpponentsAlive {
		return BallThrowUnableTwoMons
	}
	if ctx.PartyAndStorageFull {
		return BallThrowUnableNoRoom
	}
	if ctx.SemiInvulnerableCatchGn >= constants.Gen4 && ctx.TargetSemiInvulnerable {
		return BallThrowUnableSemiInvulnerable
	}
	if ctx.NoCatchingFlagSet || !ctx.AllowedToUseBag {
		return BallThrowUnableDisabledFlag
	}
	return BallThrowAble
}

// CanThrowBall devuelve true si GetBallThrowableState(ctx) == BallThrowAble (PBH: CanThrowBall).
func CanThrowBall(ctx BallThrowContext) bool {
	return GetBallThrowableState(ctx) == BallThrowAble
}

// BattleItemCheckContext aporta el estado mínimo de combate para evaluar CannotUseItemsInBattle sin depender de P07.
type BattleItemCheckContext struct {
	Snap               *catalog.CatalogSnapshot
	ItemEffect         []uint8
	EnigmaBerryEffect  []uint8
	PartySlot          uint8
	MoveSlot           uint8
	BattleTypeFlags    constants.BattleType
	TargetEmbargo      bool
	TargetDragonCheer  bool
	TargetFocusEnergy  bool
	TargetHasConfusion bool
	TargetHasInfatuate bool
	SideHasMist        bool
	StatAtMax          func(stat constants.Stat) bool // true si la stat ya está en MaxStatStage
	BallThrow          BallThrowContext
}

// CannotUseItemsInBattle evalúa todas las condiciones de bloqueo para usar un objeto en combate
// replicando exactamente CannotUseItemsInBattle en src/item_use.c:1255-1375.
// Devuelve true si NO se puede usar el objeto.
func CannotUseItemsInBattle(itemID constants.Item, mon *entity.Pokemon, ctx BattleItemCheckContext) bool {
	battleUsage := GetItemBattleUsage(ctx.Snap, itemID, ctx.EnigmaBerryEffect)
	isActiveSlot := ctx.PartySlot <= 1

	// Embargo check
	if isActiveSlot && GetItemType(ctx.Snap, itemID) != constants.ItemUseBagMenu && ctx.TargetEmbargo {
		return true
	}

	var hp, maxHP uint16
	if mon != nil {
		hp = mon.HP
		maxHP = mon.MaxHP
	}

	hasCurableVolatile := func() bool {
		if !isActiveSlot {
			return false
		}
		if ctx.PartySlot == 1 && (ctx.BattleTypeFlags&(constants.BattleTypeDouble|constants.BattleTypeMulti)) == 0 {
			return false
		}
		if len(ctx.ItemEffect) < 4 {
			return false
		}
		f0 := constants.ItemEffectField0(ctx.ItemEffect[0])
		f3 := constants.ItemEffectField3(ctx.ItemEffect[3])
		if f3&constants.Item3StatusAll != 0 {
			return ctx.TargetHasInfatuate || ctx.TargetHasConfusion
		}
		if f0&constants.Item0Infatuation != 0 {
			return ctx.TargetHasInfatuate
		}
		if f3&constants.Item3Confusion != 0 {
			return ctx.TargetHasConfusion
		}
		return false
	}

	switch battleUsage {
	case constants.EffectItemIncreaseStat:
		if hp == 0 || !isActiveSlot {
			return true
		}
		if len(ctx.ItemEffect) > 1 && ctx.StatAtMax != nil && ctx.StatAtMax(constants.Stat(ctx.ItemEffect[1])) {
			return true
		}
		return false

	case constants.EffectItemSetFocusEnergy:
		if hp == 0 || !isActiveSlot {
			return true
		}
		return ctx.TargetDragonCheer || ctx.TargetFocusEnergy

	case constants.EffectItemSetMist:
		return ctx.SideHasMist

	case constants.EffectItemEscape:
		return (ctx.BattleTypeFlags & constants.BattleTypeTrainer) != 0

	case constants.EffectItemThrowBall:
		return GetBallThrowableState(ctx.BallThrow) != BallThrowAble

	case constants.EffectItemIncreaseAllStats:
		if hp == 0 || !isActiveSlot {
			return true
		}
		if ctx.StatAtMax != nil {
			for st := constants.StatAtk; st < constants.NumStats; st++ {
				if !ctx.StatAtMax(st) {
					return false
				}
			}
			return true
		}
		return false

	case constants.EffectItemRestoreHP:
		return hp == 0 || hp == maxHP

	case constants.EffectItemCureStatus:
		if mon == nil {
			return true
		}
		return !((mon.Status&GetItemStatus1Mask(ctx.ItemEffect)) != 0 || hasCurableVolatile())

	case constants.EffectItemHealAndCureStatus:
		if mon == nil {
			return true
		}
		cannotHealHP := hp == 0 || hp == maxHP
		cannotCureStatus := !((mon.Status&GetItemStatus1Mask(ctx.ItemEffect)) != 0 || hasCurableVolatile())
		return cannotHealHP && cannotCureStatus

	case constants.EffectItemRevive:
		return hp != 0

	case constants.EffectItemRestorePP:
		if mon == nil || len(ctx.ItemEffect) < 5 {
			return true
		}
		if constants.ItemEffectField4(ctx.ItemEffect[4]) == constants.Item4HealPP {
			for i := uint8(0); i < constants.MaxMonMoves; i++ {
				if mon.Box.Moves[i] == constants.MoveNone {
					continue
				}
				if mon.Box.PP[i] < entity.CalculatePPWithBonus(ctx.Snap, mon.Box.Moves[i], mon.Box.PPBonuses, i) {
					return false
				}
			}
			return true
		}
		if ctx.MoveSlot >= constants.MaxMonMoves || mon.Box.Moves[ctx.MoveSlot] == constants.MoveNone {
			return true
		}
		return mon.Box.PP[ctx.MoveSlot] >= entity.CalculatePPWithBonus(ctx.Snap, mon.Box.Moves[ctx.MoveSlot], mon.Box.PPBonuses, ctx.MoveSlot)
	}

	return false
}
