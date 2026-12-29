// PBH Ref: src/field_control_avatar.c, include/field_control_avatar.h
package movement

import (
	"strconv"
	"strings"

	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/world/mapgrid"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

const (
	wildEncounterImmunityStepCount uint8  = 4
	friendshipStepCounterModulo    uint16 = 128
	poisonStepCounterModulo        uint16 = 4
)

// FieldControlContext agrupa las dependencias de ejecución del turno de control del avatar
// sin globales mutables (catálogo, RNG, equipo, puertos y resolvedores opcionales de símbolos).
type FieldControlContext struct {
	Snap            *catalog.CatalogSnapshot
	RNG             *rng.RNG
	Party           []entity.Pokemon
	EvoCtx          entity.EvolutionContext
	ScriptPort      state.ScriptTriggerPort
	FrontierPort    state.FrontierWorldPort
	HeldKeys        uint16
	RockClimbActive bool
	ResolveVar      func(name string) (constants.VarID, bool)
	ResolveFlag     func(name string) (constants.FlagID, bool)
	ResolveItem     func(name string) (constants.Item, bool)
}

// SetFieldMoveUnlocked activa o desactiva un movimiento de campo desbloqueado (PBH: IsFieldMoveUnlocked).
func (wm *WorldMovement) SetFieldMoveUnlocked(move constants.FieldMove, unlocked bool) {
	if move >= constants.FieldMovesCount {
		return
	}
	mask := uint32(1) << uint(move)
	if unlocked {
		wm.FieldMoveFlags |= mask
	} else {
		wm.FieldMoveFlags &^= mask
	}
}

// IsFieldMoveUnlocked indica si un movimiento de campo está desbloqueado para el jugador.
func (wm *WorldMovement) IsFieldMoveUnlocked(move constants.FieldMove) bool {
	if move >= constants.FieldMovesCount {
		return false
	}
	return (wm.FieldMoveFlags & (uint32(1) << uint(move))) != 0
}

// FieldClearPlayerInput reinicia todos los campos de FieldInput (PBH: FieldClearPlayerInput).
func FieldClearPlayerInput(input *FieldInput) {
	if input == nil {
		return
	}
	*input = FieldInput{}
}

// FieldGetPlayerInput traduce botones nuevos y mantenidos a un FieldInput según el estado
// de transición de tile y velocidad del jugador (PBH: FieldGetPlayerInput).
func (wm *WorldMovement) FieldGetPlayerInput(input *FieldInput, newKeys, heldKeys uint16) {
	if input == nil {
		return
	}
	tileTransitionState := wm.PlayerAvatar.TileTransitionState
	runningState := wm.PlayerAvatar.RunningState
	forcedMove := mapgrid.MetatileBehaviorIsForcedMovementTile(wm.getPlayerCurMetatileBehavior())

	if (tileTransitionState == TTileCenter && !forcedMove) || tileTransitionState == TNotMoving {
		if wm.GetPlayerSpeed() != PlayerSpeedFastest {
			if (newKeys & KeyStart) != 0 {
				input.PressedStartButton = true
			}
			if (newKeys & KeySelect) != 0 {
				input.PressedSelectButton = true
			}
			if (newKeys & KeyA) != 0 {
				input.PressedAButton = true
			}
			if (newKeys & KeyB) != 0 {
				input.PressedBButton = true
			}
			if (newKeys & KeyR) != 0 {
				input.PressedRButton = true
			}
		}

		if (heldKeys & KeyDPad) != 0 {
			input.HeldDirection = true
			input.HeldDirection2 = true
		}
	}

	if !forcedMove {
		if tileTransitionState == TTileCenter && runningState == Moving {
			input.TookStep = true
		}
		if tileTransitionState == TTileCenter {
			input.CheckStandardWildEncounter = true
		}
	}

	switch {
	case (heldKeys & KeyUp) != 0:
		input.DPadDirection = constants.DirNorth
	case (heldKeys & KeyDown) != 0:
		input.DPadDirection = constants.DirSouth
	case (heldKeys & KeyLeft) != 0:
		input.DPadDirection = constants.DirWest
	case (heldKeys & KeyRight) != 0:
		input.DPadDirection = constants.DirEast
	}
}

// ProcessPlayerFieldInput evalúa en orden exacto de PBH todos los disparadores de interacción,
// pasos, warps, encuentros salvajes, letreros, buceo y menús (PBH: ProcessPlayerFieldInput).
func (wm *WorldMovement) ProcessPlayerFieldInput(input *FieldInput, ctx FieldControlContext) bool {
	if input == nil {
		return false
	}
	if wm.World != nil {
		wm.World.SpecialVarLastTalked = uint16(constants.LocalIDNone)
	}
	wm.SelectedObjectEvent = 0
	wm.MsgIsSignPost = false

	playerDirection := wm.GetPlayerFacingDirection()
	pos := wm.GetPlayerPosition()
	mb := wm.mapBehaviorAt(pos.X, pos.Y)

	if wm.StepHooks.OnTrainerSightCheck != nil && wm.StepHooks.OnTrainerSightCheck() {
		return true
	}

	if input.PressedBButton && wm.TrySetupDiveEmergeScript(ctx) {
		return true
	}

	if input.TookStep {
		if wm.World != nil {
			wm.World.IncrementGameStat(constants.GameStatSteps)
		}
		if wm.TryStartStepBasedScript(&pos, mb, playerDirection, ctx) {
			return true
		}
	}

	if input.CheckStandardWildEncounter && (input.DPadDirection == constants.DirNone || input.DPadDirection == playerDirection) {
		frontPos := wm.GetInFrontOfPlayerPosition()
		frontMB := wm.mapBehaviorAt(frontPos.X, frontPos.Y)
		if wm.trySetUpWalkIntoSignpostScript(&frontPos, frontMB, playerDirection, ctx) {
			return true
		}
		pos = wm.GetPlayerPosition()
		mb = wm.mapBehaviorAt(pos.X, pos.Y)
	}

	if input.CheckStandardWildEncounter && wm.CheckStandardWildEncounter(mb) {
		return true
	}

	if input.HeldDirection && input.DPadDirection == playerDirection {
		if wm.TryArrowWarp(&pos, mb, playerDirection, ctx) {
			return true
		}
	}

	frontPos := wm.GetInFrontOfPlayerPosition()
	frontMB := wm.mapBehaviorAt(frontPos.X, frontPos.Y)

	if input.HeldDirection && input.DPadDirection == playerDirection &&
		wm.trySetUpWalkIntoSignpostScript(&frontPos, frontMB, playerDirection, ctx) {
		return true
	}

	if input.PressedAButton && wm.TryStartInteractionScript(&frontPos, frontMB, playerDirection, ctx) {
		return true
	}

	if input.HeldDirection2 && input.DPadDirection == playerDirection {
		if wm.TryDoorWarp(&frontPos, frontMB, playerDirection, ctx) {
			return true
		}
	}

	if input.PressedAButton && wm.TrySetupDiveDownScript(ctx) {
		return true
	}

	if input.PressedStartButton {
		if wm.World != nil && constants.FlagOpenedStartMenu != 0 {
			wm.World.FlagSet(constants.FlagOpenedStartMenu)
		}
		wm.emitEvent(MovementEvent{Kind: MovementEventStartMenu})
		return true
	}

	if input.PressedSelectButton {
		wm.emitEvent(MovementEvent{Kind: MovementEventKeyItemUse})
		return true
	}

	if input.PressedRButton {
		wm.emitEvent(MovementEvent{Kind: MovementEventDexNavSearch})
		return true
	}

	if spinDir, ok := wm.CanTriggerSpinEvolution(ctx.Party, ctx.Snap, ctx.EvoCtx); ok {
		wm.ResetSpinTimer()
		if wm.World != nil {
			wm.World.SpecialVar0x8004 = uint16(spinDir)
		}
		wm.emitEvent(MovementEvent{
			Kind:   MovementEventSpinEvolutionReady,
			Detail: uint16(spinDir),
		})
		return true
	}

	return false
}

// GetPlayerPosition devuelve las coordenadas destino y elevación del jugador (PBH: GetPlayerPosition).
func (wm *WorldMovement) GetPlayerPosition() MapPosition {
	x, y := wm.PlayerGetDestCoords()
	return MapPosition{
		X:         x,
		Y:         y,
		Elevation: wm.PlayerGetElevation(),
	}
}

// GetInFrontOfPlayerPosition devuelve la posición un paso delante del jugador con su regla de elevación de transición
// (PBH: GetInFrontOfPlayerPosition).
func (wm *WorldMovement) GetInFrontOfPlayerPosition() MapPosition {
	fx, fy := wm.GetXYCoordsOneStepInFrontOfPlayer()
	px, py := wm.PlayerGetDestCoords()
	elev := wm.PlayerGetElevation()
	if wm.MapView != nil && wm.MapView.GetElevationAt(int(px), int(py)) == mapgrid.ElevationTransition {
		elev = mapgrid.ElevationTransition
	}
	return MapPosition{
		X:         fx,
		Y:         fy,
		Elevation: elev,
	}
}

func (wm *WorldMovement) getPlayerCurMetatileBehavior() constants.MetatileBehavior {
	x, y := wm.PlayerGetDestCoords()
	return wm.mapBehaviorAt(x, y)
}

func (wm *WorldMovement) triggerScript(scriptID string, ctx FieldControlContext) {
	if scriptID == "" {
		return
	}
	if ctx.ScriptPort != nil {
		ctx.ScriptPort.EnqueueScript(scriptID)
	}
	wm.emitEvent(MovementEvent{
		Kind:     MovementEventScriptTriggered,
		ScriptID: scriptID,
	})
}

// TryStartInteractionScript resuelve y dispara el script de interacción en frontPos (PBH: TryStartInteractionScript).
func (wm *WorldMovement) TryStartInteractionScript(pos *MapPosition, mb constants.MetatileBehavior, dir constants.Direction, ctx FieldControlContext) bool {
	script := wm.GetInteractionScript(pos, mb, dir, ctx)
	if script == "" {
		return false
	}
	wm.triggerScript(script, ctx)
	return true
}

// GetInteractionScript consulta en orden PBH: ObjectEvent -> BgEvent -> Metatile -> Water (PBH: GetInteractionScript).
func (wm *WorldMovement) GetInteractionScript(pos *MapPosition, mb constants.MetatileBehavior, dir constants.Direction, ctx FieldControlContext) string {
	if script := wm.GetInteractedObjectEventScript(pos, mb, dir, ctx); script != "" {
		return script
	}
	if script := wm.GetInteractedBackgroundEventScript(pos, mb, dir, ctx); script != "" {
		return script
	}
	if script := wm.GetInteractedMetatileScript(pos, mb, dir, ctx); script != "" {
		return script
	}
	if script := wm.GetInteractedWaterScript(pos, mb, dir, ctx); script != "" {
		return script
	}
	return ""
}

// GetInteractedObjectEventScript busca un ObjectEvent interactuable delante del jugador, contemplando
// escaleras laterales en diagonal y mostradores +1 tile (PBH: GetInteractedObjectEventScript).
func (wm *WorldMovement) GetInteractedObjectEventScript(pos *MapPosition, mb constants.MetatileBehavior, dir constants.Direction, ctx FieldControlContext) string {
	player := wm.PlayerObjectEvent()
	if player == nil || pos == nil {
		return ""
	}
	currX := player.CurrentCoords.X
	currY := player.CurrentCoords.Y
	currBehavior := wm.mapBehaviorAt(currX, currY)

	if wm.World != nil {
		wm.World.SpecialVarFacing = uint16(dir)
	}

	var objID uint8
	switch dir {
	case constants.DirEast:
		if mapgrid.MetatileBehaviorIsSidewaysStairsLeftSideAny(mb) {
			objID = wm.GetObjectEventIDByPosition(currX+1, currY-1, pos.Elevation)
		} else if mapgrid.MetatileBehaviorIsSidewaysStairsRightSideAny(currBehavior) {
			objID = wm.GetObjectEventIDByPosition(currX+1, currY+1, pos.Elevation)
		} else {
			objID = wm.GetObjectEventIDByPosition(pos.X, pos.Y, pos.Elevation)
		}
	case constants.DirWest:
		if mapgrid.MetatileBehaviorIsSidewaysStairsRightSideAny(mb) {
			objID = wm.GetObjectEventIDByPosition(currX-1, currY-1, pos.Elevation)
		} else if mapgrid.MetatileBehaviorIsSidewaysStairsLeftSideAny(currBehavior) {
			objID = wm.GetObjectEventIDByPosition(currX-1, currY+1, pos.Elevation)
		} else {
			objID = wm.GetObjectEventIDByPosition(pos.X, pos.Y, pos.Elevation)
		}
	default:
		objID = wm.GetObjectEventIDByPosition(pos.X, pos.Y, pos.Elevation)
	}

	if objID == ObjectEventsCount || wm.ObjectEvents[objID].LocalID == constants.LocalIDPlayer {
		if !mapgrid.MetatileBehaviorIsCounter(mb) {
			return ""
		}
		dx, dy := mapgrid.DirectionVector(dir)
		objID = wm.GetObjectEventIDByPosition(pos.X+int16(dx), pos.Y+int16(dy), pos.Elevation)
		if objID == ObjectEventsCount || wm.ObjectEvents[objID].LocalID == constants.LocalIDPlayer {
			return ""
		}
	}

	wm.SelectedObjectEvent = objID
	obj := &wm.ObjectEvents[objID]
	if wm.World != nil {
		wm.World.SpecialVarLastTalked = uint16(obj.LocalID)
	}

	if wm.InteractionHooks.OnBerryTreeInteract != nil &&
		obj.GraphicsID == constants.ObjEventGfxBerryTree &&
		wm.InteractionHooks.OnBerryTreeInteract(uint8(obj.LocalID)) {
		return ""
	}

	if wm.PlayerHasFollowerNPC() && objID == wm.GetFollowerNPCObjectID() {
		return wm.GetFollowerNPCScriptID()
	}
	return obj.ScriptID
}

// GetInteractedBackgroundEventScript evalúa letreros, objetos ocultos y entradas de Base Secreta
// en la posición dada (PBH: GetInteractedBackgroundEventScript).
func (wm *WorldMovement) GetInteractedBackgroundEventScript(pos *MapPosition, mb constants.MetatileBehavior, dir constants.Direction, ctx FieldControlContext) string {
	if wm.MapView == nil || pos == nil {
		return ""
	}
	bg := wm.GetBackgroundEventAtPosition(pos.X-mapgrid.MapOffset, pos.Y-mapgrid.MapOffset, pos.Elevation)
	if bg == nil {
		return ""
	}

	if getFacingSignpostType(mb) != 0 {
		wm.setMsgSignPostAndVarFacing(dir)
	}

	kind := ParseBGEventKind(*bg)
	switch kind {
	case constants.BGEventPlayerFacingNorth:
		if dir != constants.DirNorth {
			return ""
		}
	case constants.BGEventPlayerFacingSouth:
		if dir != constants.DirSouth {
			return ""
		}
	case constants.BGEventPlayerFacingEast:
		if dir != constants.DirEast {
			return ""
		}
	case constants.BGEventPlayerFacingWest:
		if dir != constants.DirWest {
			return ""
		}
	case constants.BGEventHiddenItem:
		var flagID constants.FlagID
		if ctx.ResolveFlag != nil {
			if resolved, ok := ctx.ResolveFlag(bg.Flag); ok {
				flagID = resolved
			}
		}
		if flagID == 0 {
			if n, err := strconv.ParseUint(bg.Flag, 0, 16); err == nil {
				flagID = constants.FlagHiddenItemsStart + constants.FlagID(n)
			}
		}
		if wm.World != nil && flagID != 0 {
			if wm.World.FlagGet(flagID) {
				return ""
			}
			wm.World.SpecialVar0x8004 = uint16(flagID)
		}
		if wm.World != nil && ctx.ResolveItem != nil {
			if itemID, ok := ctx.ResolveItem(bg.Item); ok {
				wm.World.SpecialVar0x8005 = uint16(itemID)
			}
		}
		if wm.World != nil {
			wm.World.SpecialVar0x8009 = 1
		}
		return "EventScript_HiddenItemScript"
	case constants.BGEventSecretBase:
		if dir == constants.DirNorth {
			if wm.InteractionHooks.OnSecretBaseInteract != nil &&
				wm.InteractionHooks.OnSecretBaseInteract(pos.X-mapgrid.MapOffset, pos.Y-mapgrid.MapOffset) {
				return "SecretBase_EventScript_CheckEntrance"
			}
			return "SecretBase_EventScript_CheckEntrance"
		}
		return ""
	}

	if bg.Script == "" {
		return "EventScript_TestSignpostMsg"
	}
	return bg.Script
}

// GetInteractedMetatileScript devuelve el identificador de script asociado a un metatile interactuable
// (PBH: GetInteractedMetatileScript — rama Emerald).
func (wm *WorldMovement) GetInteractedMetatileScript(pos *MapPosition, mb constants.MetatileBehavior, dir constants.Direction, ctx FieldControlContext) string {
	if pos == nil {
		return ""
	}
	if mapgrid.MetatileBehaviorIsPlayerFacingTVScreen(mb, dir) {
		return "EventScript_TV"
	}
	if mapgrid.MetatileBehaviorIsPC(mb) {
		return "EventScript_PC"
	}
	if mapgrid.MetatileBehaviorIsClosedSootopolisDoor(mb) {
		return "EventScript_ClosedSootopolisDoor"
	}
	if mapgrid.MetatileBehaviorIsSkyPillarClosedDoor(mb) {
		return "SkyPillar_Outside_EventScript_ClosedDoor"
	}
	if mapgrid.MetatileBehaviorIsCableBoxResults1(mb) {
		return "EventScript_CableBoxResults"
	}
	if mapgrid.MetatileBehaviorIsPokeblockFeeder(mb) {
		return "EventScript_PokeBlockFeeder"
	}
	if mapgrid.MetatileBehaviorIsTrickHousePuzzleDoor(mb) {
		return "Route110_TrickHousePuzzle_EventScript_Door"
	}
	if mapgrid.MetatileBehaviorIsRegionMap(mb) {
		return "EventScript_RegionMap"
	}
	if mapgrid.MetatileBehaviorIsRunningShoesManual(mb) {
		return "EventScript_RunningShoesManual"
	}
	if mapgrid.MetatileBehaviorIsPictureBookShelf(mb) {
		return "EventScript_PictureBookShelf"
	}
	if mapgrid.MetatileBehaviorIsBookShelf(mb) {
		return "EventScript_BookShelf"
	}
	if mapgrid.MetatileBehaviorIsPokeCenterBookShelf(mb) {
		return "EventScript_PokemonCenterBookShelf"
	}
	if mapgrid.MetatileBehaviorIsVase(mb) {
		return "EventScript_Vase"
	}
	if mapgrid.MetatileBehaviorIsTrashCan(mb) {
		return "EventScript_EmptyTrashCan"
	}
	if mapgrid.MetatileBehaviorIsShopShelf(mb) {
		return "EventScript_ShopShelf"
	}
	if mapgrid.MetatileBehaviorIsBlueprint(mb) {
		return "EventScript_Blueprint"
	}
	if mapgrid.MetatileBehaviorIsPlayerFacingWirelessBoxResults(mb, dir) {
		return "EventScript_WirelessBoxResults"
	}
	if mapgrid.MetatileBehaviorIsCableBoxResults2(mb, dir) {
		return "EventScript_CableBoxResults"
	}
	if mapgrid.MetatileBehaviorIsQuestionnaire(mb) {
		return "EventScript_Questionnaire"
	}
	if mapgrid.MetatileBehaviorIsTrainerHillTimer(mb) {
		return "EventScript_TrainerHillTimer"
	}
	if mapgrid.MetatileBehaviorIsPokeMartSign(mb) {
		if dir != constants.DirNorth {
			return ""
		}
		wm.setMsgSignPostAndVarFacing(dir)
		return "Common_EventScript_ShowPokemartSign"
	}
	if mapgrid.MetatileBehaviorIsPokemonCenterSign(mb) {
		if dir != constants.DirNorth {
			return ""
		}
		wm.setMsgSignPostAndVarFacing(dir)
		return "Common_EventScript_ShowPokemonCenterSign"
	}
	if mapgrid.MetatileBehaviorIsHeadbuttTree(mb) {
		return "EventScript_Headbutt"
	}
	if mapgrid.MetatileBehaviorIsRockClimbable(mb) && !ctx.RockClimbActive {
		return "EventScript_UseRockClimb"
	}

	if wm.MapView != nil {
		tileElev := wm.MapView.GetElevationAt(int(pos.X), int(pos.Y))
		if pos.Elevation == tileElev {
			if mapgrid.MetatileBehaviorIsSecretBasePC(mb) {
				return "SecretBase_EventScript_PC"
			}
			if mapgrid.MetatileBehaviorIsRecordMixingSecretBasePC(mb) {
				return "SecretBase_EventScript_RecordMixingPC"
			}
			if mapgrid.MetatileBehaviorIsSecretBaseSandOrnament(mb) {
				return "SecretBase_EventScript_SandOrnament"
			}
			if mapgrid.MetatileBehaviorIsSecretBaseShieldOrToyTV(mb) {
				return "SecretBase_EventScript_ShieldOrToyTV"
			}
		}
	}

	if wm.InteractionHooks.OnFieldMoveTrigger != nil && wm.InteractionHooks.OnFieldMoveTrigger(uint16(mb)) {
		return ""
	}
	return ""
}

// GetInteractedWaterScript evalúa corriente rápida, Surf y Cascada respetando permisos del NPC seguidor
// (PBH: GetInteractedWaterScript).
func (wm *WorldMovement) GetInteractedWaterScript(_ *MapPosition, mb constants.MetatileBehavior, _ constants.Direction, ctx FieldControlContext) string {
	if mapgrid.MetatileBehaviorIsFastWater(mb) && !wm.TestPlayerAvatarFlags(PlayerAvatarFlagSurfing) {
		return "EventScript_CurrentTooFast"
	}
	if wm.IsFieldMoveUnlocked(constants.FieldMoveSurf) &&
		PartyHasMonWithSurf(ctx.Party) &&
		wm.IsPlayerFacingSurfableFishableWater() &&
		wm.CheckFollowerNPCFlag(constants.FollowerNPCFlagCanSurf) {
		return "EventScript_UseSurf"
	}
	if mapgrid.MetatileBehaviorIsWaterfall(mb) && wm.CheckFollowerNPCFlag(constants.FollowerNPCFlagCanWaterfall) {
		if wm.IsFieldMoveUnlocked(constants.FieldMoveWaterfall) && wm.IsPlayerSurfingNorth() {
			return "EventScript_UseWaterfall"
		}
		return "EventScript_CannotUseWaterfall"
	}
	return ""
}

// TrySetupDiveDownScript comprueba y prepara el script de inmersión con Buceo (PBH: TrySetupDiveDownScript).
func (wm *WorldMovement) TrySetupDiveDownScript(ctx FieldControlContext) bool {
	if !wm.CheckFollowerNPCFlag(constants.FollowerNPCFlagCanDive) {
		return false
	}
	if wm.IsFieldMoveUnlocked(constants.FieldMoveDive) && wm.TrySetDiveWarp(ctx.Snap) == 2 {
		wm.triggerScript("EventScript_UseDive", ctx)
		return true
	}
	return false
}

// TrySetupDiveEmergeScript comprueba y prepara el script para emerger con Buceo (PBH: TrySetupDiveEmergeScript).
func (wm *WorldMovement) TrySetupDiveEmergeScript(ctx FieldControlContext) bool {
	if !wm.CheckFollowerNPCFlag(constants.FollowerNPCFlagCanDive) {
		return false
	}
	if wm.IsFieldMoveUnlocked(constants.FieldMoveDive) &&
		wm.GetCurrentMapType() == constants.MapTypeUnderwater &&
		wm.TrySetDiveWarp(ctx.Snap) == 1 {
		wm.triggerScript("EventScript_UseDiveUnderwater", ctx)
		return true
	}
	return false
}

// TryStartStepBasedScript ejecuta los comprobadores por paso en orden PBH (PBH: TryStartStepBasedScript).
func (wm *WorldMovement) TryStartStepBasedScript(pos *MapPosition, mb constants.MetatileBehavior, _ constants.Direction, ctx FieldControlContext) bool {
	if wm.tryStartCoordEventScript(pos, ctx) {
		return true
	}
	if wm.TryStartWarpEventScript(pos, mb, ctx) {
		return true
	}
	if wm.tryStartMiscWalkingScripts(mb, ctx) {
		return true
	}
	if wm.TryStartStepCountScript(mb, ctx) {
		return true
	}
	if wm.StepHooks.OnPerStepCallback != nil && wm.StepHooks.OnPerStepCallback() {
		return true
	}
	return false
}

func (wm *WorldMovement) tryStartCoordEventScript(pos *MapPosition, ctx FieldControlContext) bool {
	script := wm.GetCoordEventScriptAtMapPosition(pos, ctx)
	if script == "" {
		return false
	}
	wm.triggerScript(script, ctx)
	return true
}

func (wm *WorldMovement) tryStartMiscWalkingScripts(mb constants.MetatileBehavior, ctx FieldControlContext) bool {
	if mapgrid.MetatileBehaviorIsCrackedFloorHole(mb) {
		wm.triggerScript("EventScript_FallDownHole", ctx)
		return true
	}
	if mapgrid.MetatileBehaviorIsBattlePyramidWarp(mb) {
		wm.triggerScript("BattlePyramid_WarpToNextFloor", ctx)
		return true
	}
	return false
}

// TryStartStepCountScript actualiza los contadores de pasos (amistad, Isla Suprema, seguidor, veneno,
// puzzle de Regice, Safari y ganchos externos) (PBH: TryStartStepCountScript).
func (wm *WorldMovement) TryStartStepCountScript(mb constants.MetatileBehavior, ctx FieldControlContext) bool {
	if wm.InUnionRoom {
		return false
	}

	wm.UpdateFriendshipStepCounter(ctx.Party, ctx.Snap, ctx.RNG)
	wm.UpdateFarawayIslandStepCounter()
	wm.UpdateFollowerStepCounter(len(ctx.Party))

	if (wm.PlayerAvatar.Flags&PlayerAvatarFlagForcedMove) == 0 && !mapgrid.MetatileBehaviorIsForcedMovementTile(mb) {
		if wm.StepHooks.OnPoisonStep != nil && wm.StepHooks.OnPoisonStep() {
			wm.triggerScript("EventScript_FieldPoison", ctx)
			return true
		}
		if wm.ShouldDoBrailleRegicePuzzle() {
			wm.triggerScript("IslandCave_EventScript_OpenRegiEntrance", ctx)
			return true
		}
		if wm.StepHooks.OnStepCount != nil && wm.StepHooks.OnStepCount() {
			return true
		}
	}

	if wm.StepHooks.OnSafariStep != nil && wm.StepHooks.OnSafariStep() {
		return true
	}
	return false
}

// UpdateFriendshipStepCounter incrementa VAR_FRIENDSHIP_STEP_COUNTER módulo 128 y aplica
// FriendshipEventWalking al equipo al volver a 0 (PBH: UpdateFriendshipStepCounter).
func (wm *WorldMovement) UpdateFriendshipStepCounter(party []entity.Pokemon, snap *catalog.CatalogSnapshot, r *rng.RNG) {
	if wm.World == nil {
		return
	}
	ptr := wm.World.GetVarPointer(constants.VarFriendshipStepCounter)
	if ptr == nil {
		return
	}
	*ptr = (*ptr + 1) % friendshipStepCounterModulo
	if *ptr != 0 {
		return
	}
	var curMapSec uint8
	if wm.MapView != nil {
		curMapSec = uint8(wm.MapView.Header.MapSecID)
	}
	fctx := entity.FriendshipContext{
		CurrentMapSec: curMapSec,
	}
	limit := min(len(party), constants.PartySize)
	for i := 0; i < limit; i++ {
		entity.AdjustFriendship(r, &party[i], constants.FriendshipEventWalking, snap, fctx)
	}
}

// UpdateFollowerStepCounter incrementa el contador de pasos con Pokémon acompañante (PBH: UpdateFollowerStepCounter).
func (wm *WorldMovement) UpdateFollowerStepCounter(partyCount int) {
	if partyCount > 0 && wm.FollowerSteps < 0xFFFF {
		wm.FollowerSteps++
	}
}

// ClearPoisonStepCounter reinicia VAR_POISON_STEP_COUNTER a 0 (PBH: ClearPoisonStepCounter).
func (wm *WorldMovement) ClearPoisonStepCounter() {
	if wm.World != nil {
		wm.World.VarSet(constants.VarPoisonStepCounter, 0)
	}
}

// RestartWildEncounterImmunitySteps reinicia el contador de 4 pasos inmunes a encuentros salvajes
// tras entrar a un mapa o terminar un encuentro (PBH: RestartWildEncounterImmunitySteps).
func (wm *WorldMovement) RestartWildEncounterImmunitySteps() {
	wm.WildEncounterImmunitySteps = 0
}

// CheckStandardWildEncounter aplica la inmunidad de 4 pasos y consulta OnWildEncounterCheck
// (PBH: CheckStandardWildEncounter).
func (wm *WorldMovement) CheckStandardWildEncounter(mb constants.MetatileBehavior) bool {
	if wm.World != nil && wm.OwCfg.FlagNoEncounter != 0 && wm.World.FlagGet(wm.OwCfg.FlagNoEncounter) {
		return false
	}
	if wm.WildEncounterImmunitySteps < wildEncounterImmunityStepCount {
		wm.WildEncounterImmunitySteps++
		wm.PrevMetatileBehavior = mb
		return false
	}
	if wm.StepHooks.OnWildEncounterCheck != nil && wm.StepHooks.OnWildEncounterCheck() {
		wm.WildEncounterImmunitySteps = 0
		wm.PrevMetatileBehavior = mb
		return true
	}
	wm.PrevMetatileBehavior = mb
	return false
}

// TryArrowWarp comprueba warps de flecha y escaleras direccionales (PBH: TryArrowWarp).
func (wm *WorldMovement) TryArrowWarp(pos *MapPosition, mb constants.MetatileBehavior, dir constants.Direction, ctx FieldControlContext) bool {
	if wm.MapView == nil || pos == nil {
		return false
	}
	warpID := wm.GetWarpEventAtMapPosition(pos)
	if warpID == constants.WarpIDNone {
		return false
	}
	if IsArrowWarpMetatileBehavior(mb, dir) {
		wm.StoreInitialPlayerAvatarState()
		wm.SetupWarp(ctx.Snap, warpID, pos)
		wm.emitEvent(MovementEvent{
			Kind:      MovementEventWarpTriggered,
			Warp:      wm.WarpDestination,
			Direction: dir,
			X:         pos.X,
			Y:         pos.Y,
		})
		return true
	}
	if isDirectionalStairWarpMetatileBehavior(mb, dir) {
		var delay uint16
		if (wm.PlayerAvatar.Flags & PlayerAvatarFlagBike) != 0 {
			wm.SetPlayerAvatarTransitionFlags(PlayerAvatarFlagOnFoot)
			delay = 12
		}
		wm.StoreInitialPlayerAvatarState()
		wm.SetupWarp(ctx.Snap, warpID, pos)
		wm.emitEvent(MovementEvent{
			Kind:      MovementEventStairWarp,
			Warp:      wm.WarpDestination,
			Direction: dir,
			X:         pos.X,
			Y:         pos.Y,
			Detail:    delay,
		})
		return true
	}
	return false
}

// TryStartWarpEventScript comprueba warps al pisar (puertas, escaleras, escaladores, agujeros, Gym Lavaridge/Mossdeep)
// (PBH: TryStartWarpEventScript).
func (wm *WorldMovement) TryStartWarpEventScript(pos *MapPosition, mb constants.MetatileBehavior, ctx FieldControlContext) bool {
	if wm.MapView == nil || pos == nil {
		return false
	}
	warpID := wm.GetWarpEventAtMapPosition(pos)
	if warpID == constants.WarpIDNone || !IsWarpMetatileBehavior(mb) {
		return false
	}
	wm.StoreInitialPlayerAvatarState()
	wm.SetupWarp(ctx.Snap, warpID, pos)
	if mapgrid.MetatileBehaviorIsMtPyreHole(mb) {
		wm.triggerScript("EventScript_FallDownHoleMtPyre", ctx)
		return true
	}
	wm.emitEvent(MovementEvent{
		Kind:   MovementEventWarpTriggered,
		Warp:   wm.WarpDestination,
		X:      pos.X,
		Y:      pos.Y,
		Detail: uint16(mb),
	})
	return true
}

// IsWarpMetatileBehavior indica si el comportamiento del metatile dispara un warp al pisar (PBH: IsWarpMetatileBehavior).
func IsWarpMetatileBehavior(mb constants.MetatileBehavior) bool {
	return mapgrid.MetatileBehaviorIsWarpDoor(mb) ||
		mapgrid.MetatileBehaviorIsLadder(mb) ||
		mapgrid.MetatileBehaviorIsEscalator(mb) ||
		mapgrid.MetatileBehaviorIsNonAnimDoor(mb) ||
		mapgrid.MetatileBehaviorIsLavaridgeB1FWarp(mb) ||
		mapgrid.MetatileBehaviorIsLavaridge1FWarp(mb) ||
		mapgrid.MetatileBehaviorIsAquaHideoutWarp(mb) ||
		mapgrid.MetatileBehaviorIsMtPyreHole(mb) ||
		mapgrid.MetatileBehaviorIsMossdeepGymWarp(mb) ||
		mapgrid.MetatileBehaviorIsUnionRoomWarp(mb)
}

// IsArrowWarpMetatileBehavior indica si mb es un warp de flecha en la dirección dir (PBH: IsArrowWarpMetatileBehavior).
func IsArrowWarpMetatileBehavior(mb constants.MetatileBehavior, dir constants.Direction) bool {
	switch dir {
	case constants.DirNorth:
		return mapgrid.MetatileBehaviorIsNorthArrowWarp(mb)
	case constants.DirSouth:
		return mapgrid.MetatileBehaviorIsSouthArrowWarp(mb)
	case constants.DirWest:
		return mapgrid.MetatileBehaviorIsWestArrowWarp(mb)
	case constants.DirEast:
		return mapgrid.MetatileBehaviorIsEastArrowWarp(mb)
	default:
		return false
	}
}

// GetWarpEventAtMapPosition busca un WarpEvent en pos (coordenadas con padding MAP_OFFSET) (PBH: GetWarpEventAtMapPosition).
func (wm *WorldMovement) GetWarpEventAtMapPosition(pos *MapPosition) constants.WarpID {
	if pos == nil {
		return constants.WarpIDNone
	}
	return wm.GetWarpEventAtPosition(pos.X-mapgrid.MapOffset, pos.Y-mapgrid.MapOffset, pos.Elevation)
}

// GetWarpEventAtPosition busca un WarpEvent en coordenadas locales (sin MAP_OFFSET) (PBH: GetWarpEventAtPosition).
func (wm *WorldMovement) GetWarpEventAtPosition(x, y int16, elevation uint8) constants.WarpID {
	if wm.MapView == nil {
		return constants.WarpIDNone
	}
	for i, w := range wm.MapView.Header.WarpEvents {
		if w.X == x && w.Y == y {
			if w.Elevation == elevation || w.Elevation == mapgrid.ElevationTransition {
				return constants.WarpID(i)
			}
		}
	}
	return constants.WarpIDNone
}

// SetupWarp prepara WarpDestination, EscapeWarp y DynamicWarp para warpEventID del mapa actual (PBH: SetupWarp).
func (wm *WorldMovement) SetupWarp(snap *catalog.CatalogSnapshot, warpEventID constants.WarpID, pos *MapPosition) {
	if wm.MapView == nil || warpEventID < 0 || int(warpEventID) >= len(wm.MapView.Header.WarpEvents) {
		return
	}
	warpEvent := wm.MapView.Header.WarpEvents[warpEventID]
	destWarpID := parseWarpID(warpEvent.DestWarpID)

	if warpEvent.DestMap == "MAP_DYNAMIC" {
		wm.SetWarpDestinationToDynamicWarp()
		return
	}

	destHeader, ok := mapgrid.GetMapHeaderByName(snap, warpEvent.DestMap)
	if !ok {
		return
	}
	wm.SetWarpDestinationToMapWarp(int8(destHeader.Group), int8(destHeader.Num), destWarpID)
	if pos != nil {
		wm.UpdateEscapeWarp(snap, pos.X, pos.Y)
	}
	if destWarpID >= 0 && int(destWarpID) < len(destHeader.WarpEvents) &&
		destHeader.WarpEvents[destWarpID].DestMap == "MAP_DYNAMIC" {
		wm.SetDynamicWarp(wm.Location.MapGroup, wm.Location.MapNum, warpEventID)
	}
}

// TryDoorWarp comprueba entrada a puerta mirando hacia el norte (PBH: TryDoorWarp).
func (wm *WorldMovement) TryDoorWarp(pos *MapPosition, mb constants.MetatileBehavior, dir constants.Direction, ctx FieldControlContext) bool {
	if dir != constants.DirNorth || pos == nil {
		return false
	}
	if mapgrid.MetatileBehaviorIsOpenSecretBaseDoor(mb) {
		if wm.InteractionHooks.OnSecretBaseInteract != nil {
			wm.InteractionHooks.OnSecretBaseInteract(pos.X-mapgrid.MapOffset, pos.Y-mapgrid.MapOffset)
		}
		wm.emitEvent(MovementEvent{
			Kind:      MovementEventDoorWarp,
			Direction: dir,
			X:         pos.X,
			Y:         pos.Y,
		})
		return true
	}
	if mapgrid.MetatileBehaviorIsWarpDoor(mb) {
		warpID := wm.GetWarpEventAtMapPosition(pos)
		if warpID != constants.WarpIDNone && IsWarpMetatileBehavior(mb) {
			wm.StoreInitialPlayerAvatarState()
			wm.SetupWarp(ctx.Snap, warpID, pos)
			wm.emitEvent(MovementEvent{
				Kind:      MovementEventDoorWarp,
				Warp:      wm.WarpDestination,
				Direction: dir,
				X:         pos.X,
				Y:         pos.Y,
			})
			return true
		}
	}
	return false
}

// GetCoordEventScriptAtMapPosition evalúa los CoordEvents del mapa en pos (con MAP_OFFSET)
// ejecutando cambios de clima si el CoordEvent es de tipo weather (PBH: GetCoordEventScriptAtMapPosition).
func (wm *WorldMovement) GetCoordEventScriptAtMapPosition(pos *MapPosition, ctx FieldControlContext) string {
	if wm.MapView == nil || pos == nil {
		return ""
	}
	x := pos.X - mapgrid.MapOffset
	y := pos.Y - mapgrid.MapOffset
	for _, ce := range wm.MapView.Header.CoordEvents {
		if ce.X != x || ce.Y != y {
			continue
		}
		if ce.Elevation != pos.Elevation && ce.Elevation != mapgrid.ElevationTransition {
			continue
		}
		if ce.Type == "weather" || ce.Script == "" {
			if wm.World != nil && ce.Weather != "" {
				wm.World.DoCoordEventWeather(ParseCoordEventWeather(ce.Weather))
			}
			continue
		}
		if wm.shouldTriggerCoordEvent(ce, ctx) {
			return ce.Script
		}
	}
	return ""
}

func (wm *WorldMovement) shouldTriggerCoordEvent(ce model.CoordEvent, ctx FieldControlContext) bool {
	expected, err := strconv.ParseUint(ce.VarValue, 0, 16)
	if err != nil {
		expected = 0
	}
	if ce.Var == "" || ce.Var == "VAR_NONE" || ce.Var == "0" {
		return true
	}
	if wm.World == nil {
		return false
	}
	if ctx.ResolveVar != nil {
		if varID, ok := ctx.ResolveVar(ce.Var); ok {
			if varID == constants.TriggerRunImmediately {
				return true
			}
			return wm.World.VarGet(varID) == uint16(expected)
		}
	}
	if ctx.ResolveFlag != nil {
		if flagID, ok := ctx.ResolveFlag(ce.Var); ok {
			flagVal := uint16(0)
			if wm.World.FlagGet(flagID) {
				flagVal = 1
			}
			return flagVal == uint16(expected)
		}
	}
	if raw, err := strconv.ParseUint(ce.Var, 0, 16); err == nil {
		if constants.VarID(raw) == constants.TriggerRunImmediately {
			return true
		}
		if ptr := wm.World.GetVarPointer(constants.VarID(raw)); ptr != nil {
			return *ptr == uint16(expected)
		}
		flagVal := uint16(0)
		if wm.World.FlagGet(constants.FlagID(raw)) {
			flagVal = 1
		}
		return flagVal == uint16(expected)
	}
	return false
}

// GetBackgroundEventAtPosition busca un BgEvent en coordenadas locales (sin MAP_OFFSET) (PBH: GetBackgroundEventAtPosition).
func (wm *WorldMovement) GetBackgroundEventAtPosition(x, y int16, elevation uint8) *model.BgEvent {
	if wm.MapView == nil {
		return nil
	}
	for i := range wm.MapView.Header.BgEvents {
		bg := &wm.MapView.Header.BgEvents[i]
		if bg.X == x && bg.Y == y {
			if bg.Elevation == elevation || bg.Elevation == mapgrid.ElevationTransition {
				return bg
			}
		}
	}
	return nil
}

// TryDoDiveWarp intenta sumergir o emerger directamente desde pos (PBH: TryDoDiveWarp).
func (wm *WorldMovement) TryDoDiveWarp(snap *catalog.CatalogSnapshot, pos *MapPosition, mb constants.MetatileBehavior) bool {
	if pos == nil {
		return false
	}
	if wm.GetCurrentMapType() == constants.MapTypeUnderwater && !mapgrid.MetatileBehaviorIsUnableToEmerge(mb) {
		if wm.SetDiveWarpEmerge(snap, pos.X-mapgrid.MapOffset, pos.Y-mapgrid.MapOffset) {
			wm.StoreInitialPlayerAvatarState()
			wm.emitEvent(MovementEvent{Kind: MovementEventDiveWarp, Warp: wm.WarpDestination, X: pos.X, Y: pos.Y, Detail: 1})
			return true
		}
	} else if mapgrid.MetatileBehaviorIsDiveable(mb) {
		if wm.SetDiveWarpDive(snap, pos.X-mapgrid.MapOffset, pos.Y-mapgrid.MapOffset) {
			wm.StoreInitialPlayerAvatarState()
			wm.emitEvent(MovementEvent{Kind: MovementEventDiveWarp, Warp: wm.WarpDestination, X: pos.X, Y: pos.Y, Detail: 2})
			return true
		}
	}
	return false
}

// TrySetDiveWarp devuelve 1 si puede emerger, 2 si puede sumergirse o 0 en caso contrario (PBH: TrySetDiveWarp).
func (wm *WorldMovement) TrySetDiveWarp(snap *catalog.CatalogSnapshot) uint8 {
	x, y := wm.PlayerGetDestCoords()
	mb := wm.mapBehaviorAt(x, y)
	if wm.GetCurrentMapType() == constants.MapTypeUnderwater && !mapgrid.MetatileBehaviorIsUnableToEmerge(mb) {
		if wm.SetDiveWarpEmerge(snap, x-mapgrid.MapOffset, y-mapgrid.MapOffset) {
			return 1
		}
	} else if mapgrid.MetatileBehaviorIsDiveable(mb) {
		if wm.SetDiveWarpDive(snap, x-mapgrid.MapOffset, y-mapgrid.MapOffset) {
			return 2
		}
	}
	return 0
}

// GetObjectEventScriptPointerPlayerFacing devuelve el script del NPC frente al jugador (PBH: GetObjectEventScriptPointerPlayerFacing).
func (wm *WorldMovement) GetObjectEventScriptPointerPlayerFacing(ctx FieldControlContext) string {
	dir := wm.GetPlayerMovementDirection()
	pos := wm.GetInFrontOfPlayerPosition()
	return wm.GetInteractedObjectEventScript(&pos, wm.mapBehaviorAt(pos.X, pos.Y), dir, ctx)
}

func getFacingSignpostType(mb constants.MetatileBehavior) constants.MetatileBehavior {
	if mapgrid.MetatileBehaviorIsPokemonCenterSign(mb) {
		return constants.MBPokemonCenterSign
	}
	if mapgrid.MetatileBehaviorIsPokeMartSign(mb) {
		return constants.MBPokemartSign
	}
	if mapgrid.MetatileBehaviorIsSignpost(mb) {
		return constants.MBSignpost
	}
	return 0
}

func (wm *WorldMovement) setMsgSignPostAndVarFacing(dir constants.Direction) {
	wm.MsgIsSignPost = true
	if wm.World != nil {
		wm.World.SpecialVarFacing = uint16(dir)
	}
}

func (wm *WorldMovement) trySetUpWalkIntoSignpostScript(pos *MapPosition, mb constants.MetatileBehavior, dir constants.Direction, ctx FieldControlContext) bool {
	if (ctx.HeldKeys&(KeyLeft|KeyRight)) != 0 || dir != constants.DirNorth {
		return false
	}
	switch getFacingSignpostType(mb) {
	case constants.MBPokemonCenterSign:
		wm.setMsgSignPostAndVarFacing(dir)
		wm.triggerScript("Common_EventScript_ShowPokemonCenterSign", ctx)
		return true
	case constants.MBPokemartSign:
		wm.setMsgSignPostAndVarFacing(dir)
		wm.triggerScript("Common_EventScript_ShowPokemartSign", ctx)
		return true
	case constants.MBSignpost:
		bg := wm.GetBackgroundEventAtPosition(pos.X-mapgrid.MapOffset, pos.Y-mapgrid.MapOffset, pos.Elevation)
		if bg == nil {
			return false
		}
		script := bg.Script
		if script == "" {
			script = "EventScript_TestSignpostMsg"
		}
		wm.setMsgSignPostAndVarFacing(dir)
		wm.triggerScript(script, ctx)
		return true
	default:
		return false
	}
}

// IsDpadPushedToTurnOrMovePlayer indica si la cruceta apunta a una dirección distinta de la actual
// (PBH: IsDpadPushedToTurnOrMovePlayer).
func (wm *WorldMovement) IsDpadPushedToTurnOrMovePlayer(input *FieldInput) bool {
	if input == nil {
		return false
	}
	return input.DPadDirection != constants.DirNone && wm.GetPlayerFacingDirection() != input.DPadDirection
}

// HandleBoulderFallThroughHole elimina una roca empujada que cae por un agujero y limpia su flag de revelación
// en el piso inferior (PBH: HandleBoulderFallThroughHole).
func (wm *WorldMovement) HandleBoulderFallThroughHole(obj *ObjectEvent) bool {
	if obj == nil {
		return false
	}
	if wm.mapBehaviorAt(obj.CurrentCoords.X, obj.CurrentCoords.Y) != constants.MBMtPyreHole {
		return false
	}
	revealFlag := constants.FlagID(0)
	for i := 0; i < wm.TemplateCount; i++ {
		if wm.Templates[i].Active && wm.Templates[i].LocalID == obj.LocalID {
			revealFlag = constants.FlagID(wm.Templates[i].TrainerType)
			break
		}
	}
	wm.RemoveObjectEvent(obj)
	if wm.World != nil && revealFlag != 0 {
		wm.World.FlagClear(revealFlag)
	}
	return true
}

// HandleBoulderActivateVictoryRoadSwitch dispara los CoordEvents situados sobre un interruptor de Fuerza
// cuando una roca es empujada encima (PBH: HandleBoulderActivateVictoryRoadSwitch).
func (wm *WorldMovement) HandleBoulderActivateVictoryRoadSwitch(x, y int16, ctx FieldControlContext) bool {
	if wm.MapView == nil || wm.mapBehaviorAt(x, y) != constants.MBStrengthButton {
		return false
	}
	triggered := false
	for _, ce := range wm.MapView.Header.CoordEvents {
		if ce.X+mapgrid.MapOffset == x && ce.Y+mapgrid.MapOffset == y && ce.Script != "" {
			wm.triggerScript(ce.Script, ctx)
			triggered = true
		}
	}
	return triggered
}

func parseWarpID(s string) constants.WarpID {
	if s == "" {
		return 0
	}
	if s == "WARP_ID_DYNAMIC" {
		return constants.WarpIDDynamic
	}
	if s == "WARP_ID_NONE" {
		return constants.WarpIDNone
	}
	v, err := strconv.ParseInt(s, 0, 16)
	if err != nil {
		return 0
	}
	return constants.WarpID(v)
}

// ParseBGEventKind convierte el tipo/orientación JSON de un BgEvent a constants.BGEventKind.
func ParseBGEventKind(bg model.BgEvent) constants.BGEventKind {
	switch bg.Type {
	case "hidden_item":
		return constants.BGEventHiddenItem
	case "secret_base":
		return constants.BGEventSecretBase
	}
	switch bg.PlayerFacingDir {
	case "BG_EVENT_PLAYER_FACING_NORTH":
		return constants.BGEventPlayerFacingNorth
	case "BG_EVENT_PLAYER_FACING_SOUTH":
		return constants.BGEventPlayerFacingSouth
	case "BG_EVENT_PLAYER_FACING_EAST":
		return constants.BGEventPlayerFacingEast
	case "BG_EVENT_PLAYER_FACING_WEST":
		return constants.BGEventPlayerFacingWest
	default:
		return constants.BGEventPlayerFacingAny
	}
}

// ParseCoordEventWeather convierte el nombre de clima de un CoordEvent a constants.CoordEventWeather.
func ParseCoordEventWeather(name string) constants.CoordEventWeather {
	switch strings.TrimSpace(name) {
	case "COORD_EVENT_WEATHER_SUNNY_CLOUDS":
		return constants.CoordEventWeatherSunnyClouds
	case "COORD_EVENT_WEATHER_SUNNY":
		return constants.CoordEventWeatherSunny
	case "COORD_EVENT_WEATHER_RAIN":
		return constants.CoordEventWeatherRain
	case "COORD_EVENT_WEATHER_SNOW":
		return constants.CoordEventWeatherSnow
	case "COORD_EVENT_WEATHER_RAIN_THUNDERSTORM":
		return constants.CoordEventWeatherRainThunderstorm
	case "COORD_EVENT_WEATHER_FOG_HORIZONTAL":
		return constants.CoordEventWeatherFogHorizontal
	case "COORD_EVENT_WEATHER_FOG_DIAGONAL":
		return constants.CoordEventWeatherFogDiagonal
	case "COORD_EVENT_WEATHER_VOLCANIC_ASH":
		return constants.CoordEventWeatherVolcanicAsh
	case "COORD_EVENT_WEATHER_SANDSTORM":
		return constants.CoordEventWeatherSandstorm
	case "COORD_EVENT_WEATHER_SHADE":
		return constants.CoordEventWeatherShade
	case "COORD_EVENT_WEATHER_DROUGHT":
		return constants.CoordEventWeatherDrought
	case "COORD_EVENT_WEATHER_ROUTE119_CYCLE":
		return constants.CoordEventWeatherRoute119Cycle
	case "COORD_EVENT_WEATHER_ROUTE123_CYCLE":
		return constants.CoordEventWeatherRoute123Cycle
	default:
		return 0
	}
}
