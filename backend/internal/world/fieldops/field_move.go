// PBH Ref: src/field_move.c, include/field_move.h, src/fldeff_cut.c, src/fldeff_defog.c, src/fldeff_dig.c,
// src/fldeff_flash.c, src/fldeff_misc.c, src/fldeff_rocksmash.c, src/fldeff_softboiled.c,
// src/fldeff_strength.c, src/fldeff_sweetscent.c, src/fldeff_teleport.c, src/party_menu.c
// --- cuidado revisar por ser implementacion de IA
package fieldops

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/world/mapgrid"
	"github.com/F4nk1/pokemno/backend/internal/world/movement"
	"github.com/F4nk1/pokemno/backend/internal/world/secretbase"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

// FieldMoveAction describe la acción de campo preparada por un validador SetUpFieldMove_*.
type FieldMoveAction uint8

const (
	FieldMoveActionNone FieldMoveAction = iota
	FieldMoveActionCutTree
	FieldMoveActionCutGrass
	FieldMoveActionCutDottedHole
	FieldMoveActionFlash
	FieldMoveActionFlashRegisteel
	FieldMoveActionRockSmash
	FieldMoveActionRockSmashRegirock
	FieldMoveActionStrength
	FieldMoveActionSurf
	FieldMoveActionFly
	FieldMoveActionDive
	FieldMoveActionWaterfall
	FieldMoveActionTeleport
	FieldMoveActionDig
	FieldMoveActionSecretPowerCave
	FieldMoveActionSecretPowerTree
	FieldMoveActionSecretPowerShrub
	FieldMoveActionSoftBoiled
	FieldMoveActionSweetScent
	FieldMoveActionHeadbutt
	FieldMoveActionRockClimb
	FieldMoveActionDefog
)

// FieldMoveInfo replica struct FieldMoveInfo de include/field_move.h.
type FieldMoveInfo struct {
	Move       constants.FieldMove
	MoveID     constants.Move
	PartyMsgID constants.PartyMessage
}

// FieldMoveContext provee el estado necesario para validar si un movimiento de campo puede usarse.
type FieldMoveContext struct {
	WorldMovement *movement.WorldMovement
	World         *state.WorldState
	Snapshot      *catalog.CatalogSnapshot
	OwCfg         config.OverworldConfig
	Party         []entity.Pokemon
	SelectedSlot  int
	CurrWeather   constants.Weather
	SecretBases   *secretbase.SecretBaseManager
	// Hooks opcionales de puzles Braille / Ruin Valley (en PBH: braille_puzzles.c).
	ShouldDoBrailleRegisteelEffect func() bool
	ShouldDoBrailleRegirockEffect  func() bool
	ShouldDoBrailleDigEffect       func() bool
	CutMoveRuinValleyCheck         func() bool
	// IsFRLG refleja IS_FRLG en PBH (false en Emerald).
	IsFRLG bool
}

// FieldMoveCheckResult devuelve el resultado de evaluar un FieldMove en el campo actual.
type FieldMoveCheckResult struct {
	Allowed    bool
	Action     FieldMoveAction
	PartyMsgID constants.PartyMessage
	DiveWarp   uint8
	CutArea    uint8 // 3 (normal) o 5 (Hyper Cutter) cuando Action == FieldMoveActionCutGrass
}

var fieldMoveTable = [constants.FieldMovesCount]FieldMoveInfo{
	constants.FieldMoveCut: {
		Move:       constants.FieldMoveCut,
		MoveID:     constants.MoveCut,
		PartyMsgID: constants.PartyMsgNothingToCut,
	},
	constants.FieldMoveFlash: {
		Move:       constants.FieldMoveFlash,
		MoveID:     constants.MoveFlash,
		PartyMsgID: constants.PartyMsgCantUseHere,
	},
	constants.FieldMoveRockSmash: {
		Move:       constants.FieldMoveRockSmash,
		MoveID:     constants.MoveRockSmash,
		PartyMsgID: constants.PartyMsgCantUseHere,
	},
	constants.FieldMoveStrength: {
		Move:       constants.FieldMoveStrength,
		MoveID:     constants.MoveStrength,
		PartyMsgID: constants.PartyMsgCantUseHere,
	},
	constants.FieldMoveSurf: {
		Move:       constants.FieldMoveSurf,
		MoveID:     constants.MoveSurf,
		PartyMsgID: constants.PartyMsgCantSurfHere,
	},
	constants.FieldMoveFly: {
		Move:       constants.FieldMoveFly,
		MoveID:     constants.MoveFly,
		PartyMsgID: constants.PartyMsgCantUseHere,
	},
	constants.FieldMoveDive: {
		Move:       constants.FieldMoveDive,
		MoveID:     constants.MoveDive,
		PartyMsgID: constants.PartyMsgCantUseHere,
	},
	constants.FieldMoveWaterfall: {
		Move:       constants.FieldMoveWaterfall,
		MoveID:     constants.MoveWaterfall,
		PartyMsgID: constants.PartyMsgCantUseHere,
	},
	constants.FieldMoveTeleport: {
		Move:       constants.FieldMoveTeleport,
		MoveID:     constants.MoveTeleport,
		PartyMsgID: constants.PartyMsgCantUseHere,
	},
	constants.FieldMoveDig: {
		Move:       constants.FieldMoveDig,
		MoveID:     constants.MoveDig,
		PartyMsgID: constants.PartyMsgCantUseHere,
	},
	constants.FieldMoveSecretPower: {
		Move:       constants.FieldMoveSecretPower,
		MoveID:     constants.MoveSecretPower,
		PartyMsgID: constants.PartyMsgCantUseHere,
	},
	constants.FieldMoveMilkDrink: {
		Move:       constants.FieldMoveMilkDrink,
		MoveID:     constants.MoveMilkDrink,
		PartyMsgID: constants.PartyMsgNotEnoughHP,
	},
	constants.FieldMoveSoftBoiled: {
		Move:       constants.FieldMoveSoftBoiled,
		MoveID:     constants.MoveSoftBoiled,
		PartyMsgID: constants.PartyMsgNotEnoughHP,
	},
	constants.FieldMoveSweetScent: {
		Move:       constants.FieldMoveSweetScent,
		MoveID:     constants.MoveSweetScent,
		PartyMsgID: constants.PartyMsgCantUseHere,
	},
	constants.FieldMoveHeadbutt: {
		Move:       constants.FieldMoveHeadbutt,
		MoveID:     constants.MoveHeadbutt,
		PartyMsgID: constants.PartyMsgCantUseHere,
	},
	constants.FieldMoveRockClimb: {
		Move:       constants.FieldMoveRockClimb,
		MoveID:     constants.MoveRockClimb,
		PartyMsgID: constants.PartyMsgCantUseHere,
	},
	constants.FieldMoveDefog: {
		Move:       constants.FieldMoveDefog,
		MoveID:     constants.MoveDefog,
		PartyMsgID: constants.PartyMsgCantUseHere,
	},
}

// GetFieldMoveInfo devuelve la ficha de gFieldMoveInfo para el movimiento de campo indicado.
func GetFieldMoveInfo(move constants.FieldMove) (FieldMoveInfo, bool) {
	if move >= constants.FieldMovesCount {
		return FieldMoveInfo{}, false
	}
	return fieldMoveTable[move], true
}

// FieldMoveFromMoveID busca el FieldMove asociado a un constants.Move (o false si no es movimiento de campo).
func FieldMoveFromMoveID(moveID constants.Move, owCfg config.OverworldConfig) (constants.FieldMove, bool) {
	for i := constants.FieldMove(0); i < constants.FieldMovesCount; i++ {
		if fieldMoveTable[i].MoveID == moveID &&
			constants.IsFieldMoveEnabled(i, owCfg.RockClimbFieldMove, owCfg.DefogFieldMove) {
			return i, true
		}
	}
	return constants.FieldMovesCount, false
}

// IsFieldMoveUnlocked comprueba si el jugador tiene la medalla necesaria para usar move fuera de combate
// (PBH: IsFieldMoveUnlocked_* en src/field_move.c).
func IsFieldMoveUnlocked(move constants.FieldMove, ws *state.WorldState, owCfg config.OverworldConfig, isFRLG bool) bool {
	if !constants.IsFieldMoveEnabled(move, owCfg.RockClimbFieldMove, owCfg.DefogFieldMove) {
		return false
	}
	flagGet := func(f constants.FlagID) bool {
		return ws != nil && ws.FlagGet(f)
	}
	switch move {
	case constants.FieldMoveCut:
		if isFRLG {
			return flagGet(constants.FlagBadge02Get)
		}
		return flagGet(constants.FlagBadge01Get)
	case constants.FieldMoveFlash:
		if isFRLG {
			return flagGet(constants.FlagBadge01Get)
		}
		return flagGet(constants.FlagBadge02Get)
	case constants.FieldMoveRockSmash:
		if isFRLG {
			return flagGet(constants.FlagBadge06Get)
		}
		return flagGet(constants.FlagBadge03Get)
	case constants.FieldMoveStrength:
		return flagGet(constants.FlagBadge04Get)
	case constants.FieldMoveSurf:
		return flagGet(constants.FlagBadge05Get)
	case constants.FieldMoveFly:
		if isFRLG {
			return flagGet(constants.FlagBadge03Get)
		}
		return flagGet(constants.FlagBadge06Get)
	case constants.FieldMoveDive:
		return flagGet(constants.FlagBadge07Get)
	case constants.FieldMoveWaterfall:
		if isFRLG {
			return flagGet(constants.FlagBadge07Get)
		}
		return flagGet(constants.FlagBadge08Get)
	case constants.FieldMoveTeleport,
		constants.FieldMoveDig,
		constants.FieldMoveSecretPower,
		constants.FieldMoveMilkDrink,
		constants.FieldMoveSoftBoiled,
		constants.FieldMoveSweetScent,
		constants.FieldMoveHeadbutt,
		constants.FieldMoveRockClimb,
		constants.FieldMoveDefog:
		return true
	default:
		return false
	}
}

// CheckObjectGraphicsInFrontOfPlayer comprueba si existe un ObjectEvent activo frente al jugador
// con el gráfico gfxID (PBH: CheckObjectGraphicsInFrontOfPlayer en src/event_object_movement.c).
func CheckObjectGraphicsInFrontOfPlayer(wm *movement.WorldMovement, gfxID constants.ObjEventGfx) bool {
	if wm == nil {
		return false
	}
	x, y := wm.GetXYCoordsOneStepInFrontOfPlayer()
	for i := range wm.ObjectEvents {
		obj := &wm.ObjectEvents[i]
		if !obj.Active || obj.IsPlayer {
			continue
		}
		if obj.CurrentCoords.X == x && obj.CurrentCoords.Y == y && obj.GraphicsID == gfxID {
			return true
		}
	}
	return false
}

// CanUseDigOrEscapeRopeOnCurMap indica si el mapa actual permite Escapar/Excavar
// y no hay un Follower NPC que impida abandonar la ruta (PBH: CanUseDigOrEscapeRopeOnCurMap).
func CanUseDigOrEscapeRopeOnCurMap(wm *movement.WorldMovement) bool {
	if wm == nil || wm.MapView == nil {
		return false
	}
	if !wm.CheckFollowerNPCFlag(constants.FollowerNPCFlagCanLeaveRoute) {
		return false
	}
	return wm.MapView.Header.AllowEscaping
}

// PartyHasMonWithSurf comprueba si algún Pokémon no-huevo del equipo conoce Surf (PBH: PartyHasMonWithSurf).
func PartyHasMonWithSurf(party []entity.Pokemon) bool {
	for i := range party {
		mon := &party[i]
		if !isMonValidSpecies(mon) {
			continue
		}
		for _, m := range mon.Box.Moves {
			if m == constants.MoveSurf {
				return true
			}
		}
	}
	return false
}

// SetUpFieldMove evalúa las precondiciones de campo del movimiento solicitado (PBH: SetUpFieldMove_*).
func SetUpFieldMove(move constants.FieldMove, ctx FieldMoveContext) FieldMoveCheckResult {
	info, ok := GetFieldMoveInfo(move)
	if !ok || !constants.IsFieldMoveEnabled(move, ctx.OwCfg.RockClimbFieldMove, ctx.OwCfg.DefogFieldMove) {
		return FieldMoveCheckResult{Allowed: false, PartyMsgID: constants.PartyMsgCantUseHere}
	}

	switch move {
	case constants.FieldMoveCut:
		return setUpFieldMoveCut(ctx, info)
	case constants.FieldMoveFlash:
		return setUpFieldMoveFlash(ctx, info)
	case constants.FieldMoveRockSmash:
		return setUpFieldMoveRockSmash(ctx, info)
	case constants.FieldMoveStrength:
		return setUpFieldMoveStrength(ctx, info)
	case constants.FieldMoveSurf:
		return setUpFieldMoveSurf(ctx, info)
	case constants.FieldMoveFly:
		return setUpFieldMoveFly(ctx, info)
	case constants.FieldMoveDive:
		return setUpFieldMoveDive(ctx, info)
	case constants.FieldMoveWaterfall:
		return setUpFieldMoveWaterfall(ctx, info)
	case constants.FieldMoveTeleport:
		return setUpFieldMoveTeleport(ctx, info)
	case constants.FieldMoveDig:
		return setUpFieldMoveDig(ctx, info)
	case constants.FieldMoveSecretPower:
		return setUpFieldMoveSecretPower(ctx, info)
	case constants.FieldMoveMilkDrink, constants.FieldMoveSoftBoiled:
		return setUpFieldMoveSoftBoiled(ctx, info)
	case constants.FieldMoveSweetScent:
		return FieldMoveCheckResult{Allowed: true, Action: FieldMoveActionSweetScent, PartyMsgID: info.PartyMsgID}
	case constants.FieldMoveHeadbutt:
		return setUpFieldMoveHeadbutt(ctx, info)
	case constants.FieldMoveRockClimb:
		return setUpFieldMoveRockClimb(ctx, info)
	case constants.FieldMoveDefog:
		return setUpFieldMoveDefog(ctx, info)
	default:
		return FieldMoveCheckResult{Allowed: false, PartyMsgID: info.PartyMsgID}
	}
}

func setUpFieldMoveCut(ctx FieldMoveContext, info FieldMoveInfo) FieldMoveCheckResult {
	if ctx.CutMoveRuinValleyCheck != nil && ctx.CutMoveRuinValleyCheck() {
		return FieldMoveCheckResult{Allowed: true, Action: FieldMoveActionCutDottedHole, PartyMsgID: info.PartyMsgID}
	}
	wm := ctx.WorldMovement
	if wm == nil || wm.MapView == nil {
		return FieldMoveCheckResult{Allowed: false, PartyMsgID: info.PartyMsgID}
	}
	if CheckObjectGraphicsInFrontOfPlayer(wm, constants.ObjEventGfxCuttableTree) ||
		CheckObjectGraphicsInFrontOfPlayer(wm, constants.ObjEventGfxCuttableTreeFRLG) {
		return FieldMoveCheckResult{Allowed: true, Action: FieldMoveActionCutTree, PartyMsgID: info.PartyMsgID}
	}

	px, py := wm.PlayerGetDestCoords()
	radius := int16(1)
	areaSide := uint8(3)
	if ctx.SelectedSlot >= 0 && ctx.SelectedSlot < len(ctx.Party) && ctx.Snapshot != nil {
		if entity.GetMonAbility(ctx.Snapshot, &ctx.Party[ctx.SelectedSlot]) == constants.AbilityHyperCutter {
			radius = 2
			areaSide = 5
		}
	}
	for dy := -radius; dy <= radius; dy++ {
		for dx := -radius; dx <= radius; dx++ {
			mb := wm.MapView.GetMetatileBehaviorAt(int(px+dx), int(py+dy))
			if mapgrid.MetatileBehaviorIsPokeGrass(mb) || mapgrid.MetatileBehaviorIsAshGrass(mb) {
				return FieldMoveCheckResult{
					Allowed:    true,
					Action:     FieldMoveActionCutGrass,
					PartyMsgID: info.PartyMsgID,
					CutArea:    areaSide,
				}
			}
		}
	}
	return FieldMoveCheckResult{Allowed: false, PartyMsgID: info.PartyMsgID}
}

func setUpFieldMoveFlash(ctx FieldMoveContext, info FieldMoveInfo) FieldMoveCheckResult {
	if ctx.ShouldDoBrailleRegisteelEffect != nil && ctx.ShouldDoBrailleRegisteelEffect() {
		return FieldMoveCheckResult{Allowed: true, Action: FieldMoveActionFlashRegisteel, PartyMsgID: info.PartyMsgID}
	}
	if ctx.WorldMovement != nil && ctx.WorldMovement.MapView != nil &&
		ctx.WorldMovement.MapView.Header.RequiresFlash &&
		(ctx.World == nil || !ctx.World.FlagGet(constants.FlagSysUseFlash)) {
		return FieldMoveCheckResult{Allowed: true, Action: FieldMoveActionFlash, PartyMsgID: info.PartyMsgID}
	}
	return FieldMoveCheckResult{Allowed: false, PartyMsgID: info.PartyMsgID}
}

func setUpFieldMoveRockSmash(ctx FieldMoveContext, info FieldMoveInfo) FieldMoveCheckResult {
	if ctx.ShouldDoBrailleRegirockEffect != nil && ctx.ShouldDoBrailleRegirockEffect() {
		return FieldMoveCheckResult{Allowed: true, Action: FieldMoveActionRockSmashRegirock, PartyMsgID: info.PartyMsgID}
	}
	if CheckObjectGraphicsInFrontOfPlayer(ctx.WorldMovement, constants.ObjEventGfxBreakableRock) ||
		CheckObjectGraphicsInFrontOfPlayer(ctx.WorldMovement, constants.ObjEventGfxBreakableRockFRLG) {
		return FieldMoveCheckResult{Allowed: true, Action: FieldMoveActionRockSmash, PartyMsgID: info.PartyMsgID}
	}
	return FieldMoveCheckResult{Allowed: false, PartyMsgID: info.PartyMsgID}
}

func setUpFieldMoveStrength(ctx FieldMoveContext, info FieldMoveInfo) FieldMoveCheckResult {
	if CheckObjectGraphicsInFrontOfPlayer(ctx.WorldMovement, constants.ObjEventGfxPushableBoulder) ||
		CheckObjectGraphicsInFrontOfPlayer(ctx.WorldMovement, constants.ObjEventGfxPushableBoulderFRLG) {
		return FieldMoveCheckResult{Allowed: true, Action: FieldMoveActionStrength, PartyMsgID: info.PartyMsgID}
	}
	return FieldMoveCheckResult{Allowed: false, PartyMsgID: info.PartyMsgID}
}

func setUpFieldMoveSurf(ctx FieldMoveContext, info FieldMoveInfo) FieldMoveCheckResult {
	wm := ctx.WorldMovement
	if wm == nil {
		return FieldMoveCheckResult{Allowed: false, PartyMsgID: info.PartyMsgID}
	}
	if !wm.CheckFollowerNPCFlag(constants.FollowerNPCFlagCanSurf) {
		return FieldMoveCheckResult{Allowed: false, PartyMsgID: info.PartyMsgID}
	}
	if (wm.PlayerAvatar.Flags & movement.PlayerAvatarFlagSurfing) != 0 {
		return FieldMoveCheckResult{Allowed: false, PartyMsgID: constants.PartyMsgAlreadySurfing}
	}
	if PartyHasMonWithSurf(ctx.Party) && wm.IsPlayerFacingSurfableFishableWater() {
		return FieldMoveCheckResult{Allowed: true, Action: FieldMoveActionSurf, PartyMsgID: info.PartyMsgID}
	}
	return FieldMoveCheckResult{Allowed: false, PartyMsgID: info.PartyMsgID}
}

func setUpFieldMoveFly(ctx FieldMoveContext, info FieldMoveInfo) FieldMoveCheckResult {
	wm := ctx.WorldMovement
	if wm == nil || !wm.CheckFollowerNPCFlag(constants.FollowerNPCFlagCanLeaveRoute) {
		return FieldMoveCheckResult{Allowed: false, PartyMsgID: info.PartyMsgID}
	}
	if movement.OverworldMapTypeAllowsTeleportAndFly(wm.GetCurrentMapType()) {
		return FieldMoveCheckResult{Allowed: true, Action: FieldMoveActionFly, PartyMsgID: info.PartyMsgID}
	}
	return FieldMoveCheckResult{Allowed: false, PartyMsgID: info.PartyMsgID}
}

func setUpFieldMoveDive(ctx FieldMoveContext, info FieldMoveInfo) FieldMoveCheckResult {
	wm := ctx.WorldMovement
	if wm == nil || !wm.CheckFollowerNPCFlag(constants.FollowerNPCFlagCanDive) {
		return FieldMoveCheckResult{Allowed: false, PartyMsgID: info.PartyMsgID}
	}
	diveWarp := wm.TrySetDiveWarp(ctx.Snapshot)
	if diveWarp != 0 {
		return FieldMoveCheckResult{
			Allowed:    true,
			Action:     FieldMoveActionDive,
			PartyMsgID: info.PartyMsgID,
			DiveWarp:   diveWarp,
		}
	}
	return FieldMoveCheckResult{Allowed: false, PartyMsgID: info.PartyMsgID}
}

func setUpFieldMoveWaterfall(ctx FieldMoveContext, info FieldMoveInfo) FieldMoveCheckResult {
	wm := ctx.WorldMovement
	if wm == nil || wm.MapView == nil || !wm.CheckFollowerNPCFlag(constants.FollowerNPCFlagCanWaterfall) {
		return FieldMoveCheckResult{Allowed: false, PartyMsgID: info.PartyMsgID}
	}
	x, y := wm.GetXYCoordsOneStepInFrontOfPlayer()
	mb := wm.MapView.GetMetatileBehaviorAt(int(x), int(y))
	if mapgrid.MetatileBehaviorIsWaterfall(mb) && wm.IsPlayerSurfingNorth() {
		return FieldMoveCheckResult{Allowed: true, Action: FieldMoveActionWaterfall, PartyMsgID: info.PartyMsgID}
	}
	return FieldMoveCheckResult{Allowed: false, PartyMsgID: info.PartyMsgID}
}

func setUpFieldMoveTeleport(ctx FieldMoveContext, info FieldMoveInfo) FieldMoveCheckResult {
	wm := ctx.WorldMovement
	if wm == nil || !wm.CheckFollowerNPCFlag(constants.FollowerNPCFlagCanLeaveRoute) {
		return FieldMoveCheckResult{Allowed: false, PartyMsgID: info.PartyMsgID}
	}
	if movement.OverworldMapTypeAllowsTeleportAndFly(wm.GetCurrentMapType()) {
		return FieldMoveCheckResult{Allowed: true, Action: FieldMoveActionTeleport, PartyMsgID: info.PartyMsgID}
	}
	return FieldMoveCheckResult{Allowed: false, PartyMsgID: info.PartyMsgID}
}

func setUpFieldMoveDig(ctx FieldMoveContext, info FieldMoveInfo) FieldMoveCheckResult {
	if ctx.ShouldDoBrailleDigEffect != nil && ctx.ShouldDoBrailleDigEffect() {
		return FieldMoveCheckResult{Allowed: true, Action: FieldMoveActionDig, PartyMsgID: info.PartyMsgID}
	}
	if CanUseDigOrEscapeRopeOnCurMap(ctx.WorldMovement) {
		return FieldMoveCheckResult{Allowed: true, Action: FieldMoveActionDig, PartyMsgID: info.PartyMsgID}
	}
	return FieldMoveCheckResult{Allowed: false, PartyMsgID: info.PartyMsgID}
}

func setUpFieldMoveSecretPower(ctx FieldMoveContext, info FieldMoveInfo) FieldMoveCheckResult {
	wm := ctx.WorldMovement
	if wm == nil || wm.MapView == nil {
		return FieldMoveCheckResult{Allowed: false, PartyMsgID: info.PartyMsgID}
	}
	if ctx.SecretBases != nil && ctx.SecretBases.CheckPlayerHasSecretBase() {
		return FieldMoveCheckResult{Allowed: false, PartyMsgID: info.PartyMsgID}
	}
	if wm.GetPlayerFacingDirection() != constants.DirNorth {
		return FieldMoveCheckResult{Allowed: false, PartyMsgID: info.PartyMsgID}
	}
	x, y := wm.GetXYCoordsOneStepInFrontOfPlayer()
	mb := wm.MapView.GetMetatileBehaviorAt(int(x), int(y))
	if mapgrid.MetatileBehaviorIsSecretBaseCave(mb) {
		return FieldMoveCheckResult{Allowed: true, Action: FieldMoveActionSecretPowerCave, PartyMsgID: info.PartyMsgID}
	}
	if mapgrid.MetatileBehaviorIsSecretBaseTree(mb) {
		return FieldMoveCheckResult{Allowed: true, Action: FieldMoveActionSecretPowerTree, PartyMsgID: info.PartyMsgID}
	}
	if mapgrid.MetatileBehaviorIsSecretBaseShrub(mb) {
		return FieldMoveCheckResult{Allowed: true, Action: FieldMoveActionSecretPowerShrub, PartyMsgID: info.PartyMsgID}
	}
	return FieldMoveCheckResult{Allowed: false, PartyMsgID: info.PartyMsgID}
}

func setUpFieldMoveSoftBoiled(ctx FieldMoveContext, info FieldMoveInfo) FieldMoveCheckResult {
	if ctx.SelectedSlot < 0 || ctx.SelectedSlot >= len(ctx.Party) {
		return FieldMoveCheckResult{Allowed: false, PartyMsgID: info.PartyMsgID}
	}
	mon := &ctx.Party[ctx.SelectedSlot]
	minHP := mon.MaxHP / 5
	if mon.HP > minHP {
		return FieldMoveCheckResult{Allowed: true, Action: FieldMoveActionSoftBoiled, PartyMsgID: info.PartyMsgID}
	}
	return FieldMoveCheckResult{Allowed: false, PartyMsgID: info.PartyMsgID}
}

func setUpFieldMoveHeadbutt(ctx FieldMoveContext, info FieldMoveInfo) FieldMoveCheckResult {
	wm := ctx.WorldMovement
	if wm == nil || wm.MapView == nil {
		return FieldMoveCheckResult{Allowed: false, PartyMsgID: info.PartyMsgID}
	}
	x, y := wm.GetXYCoordsOneStepInFrontOfPlayer()
	if wm.MapView.GetMetatileBehaviorAt(int(x), int(y)) == constants.MBHeadbutt {
		return FieldMoveCheckResult{Allowed: true, Action: FieldMoveActionHeadbutt, PartyMsgID: info.PartyMsgID}
	}
	return FieldMoveCheckResult{Allowed: false, PartyMsgID: info.PartyMsgID}
}

func setUpFieldMoveRockClimb(ctx FieldMoveContext, info FieldMoveInfo) FieldMoveCheckResult {
	wm := ctx.WorldMovement
	if wm == nil || wm.MapView == nil {
		return FieldMoveCheckResult{Allowed: false, PartyMsgID: info.PartyMsgID}
	}
	x, y := wm.GetXYCoordsOneStepInFrontOfPlayer()
	if mapgrid.MetatileBehaviorIsRockClimbable(wm.MapView.GetMetatileBehaviorAt(int(x), int(y))) {
		return FieldMoveCheckResult{Allowed: true, Action: FieldMoveActionRockClimb, PartyMsgID: info.PartyMsgID}
	}
	return FieldMoveCheckResult{Allowed: false, PartyMsgID: info.PartyMsgID}
}

func setUpFieldMoveDefog(ctx FieldMoveContext, info FieldMoveInfo) FieldMoveCheckResult {
	if ctx.CurrWeather != constants.WeatherFogHorizontal && ctx.CurrWeather != constants.WeatherFogDiagonal {
		return FieldMoveCheckResult{Allowed: false, PartyMsgID: info.PartyMsgID}
	}
	return FieldMoveCheckResult{Allowed: true, Action: FieldMoveActionDefog, PartyMsgID: info.PartyMsgID}
}
