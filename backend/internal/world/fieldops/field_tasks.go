// PBH Ref: src/field_tasks.c, include/field_tasks.h
// --- cuidado revisar por ser implementacion de IA
package fieldops

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/economy/bag"
	"github.com/F4nk1/pokemno/backend/internal/world/clock"
	"github.com/F4nk1/pokemno/backend/internal/world/mapgrid"
	"github.com/F4nk1/pokemno/backend/internal/world/movement"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

const (
	// TimeUpdateInterval es el intervalo de ticks de reloj para RunTimeBasedEvents (PBH: 1 << 12).
	TimeUpdateInterval uint32 = 1 << 12

	icePuzzleLeft   int16 = 3
	icePuzzleRight  int16 = 13
	icePuzzleTop    int16 = 6
	icePuzzleBottom int16 = 19
	icePuzzleWidth  int16 = icePuzzleRight - icePuzzleLeft + 1
	icePuzzleHeight int16 = icePuzzleBottom - icePuzzleTop + 1

	ashGatherMax       uint16 = 9999
	slopeAnimTime      int16  = 32
	slopeAnimStepTime  int16  = slopeAnimTime / 4
	muddySlopeMaxSlots        = 4
)

type pacifidlogMetatileOffset struct {
	dx         int16
	dy         int16
	metatileID constants.MetatileID
}

var halfSubmergedBridgeMetatileOffsets = [8]pacifidlogMetatileOffset{
	{0, 0, constants.MetatilePacifidlogHalfSubmergedLogsVerticalTop}, {0, 1, constants.MetatilePacifidlogHalfSubmergedLogsVerticalBottom},
	{0, -1, constants.MetatilePacifidlogHalfSubmergedLogsVerticalTop}, {0, 0, constants.MetatilePacifidlogHalfSubmergedLogsVerticalBottom},
	{0, 0, constants.MetatilePacifidlogHalfSubmergedLogsHorizontalLeft}, {1, 0, constants.MetatilePacifidlogHalfSubmergedLogsHorizontalRight},
	{-1, 0, constants.MetatilePacifidlogHalfSubmergedLogsHorizontalLeft}, {0, 0, constants.MetatilePacifidlogHalfSubmergedLogsHorizontalRight},
}

var fullySubmergedBridgeMetatileOffsets = [8]pacifidlogMetatileOffset{
	{0, 0, constants.MetatilePacifidlogSubmergedLogsVerticalTop}, {0, 1, constants.MetatilePacifidlogSubmergedLogsVerticalBottom},
	{0, -1, constants.MetatilePacifidlogSubmergedLogsVerticalTop}, {0, 0, constants.MetatilePacifidlogSubmergedLogsVerticalBottom},
	{0, 0, constants.MetatilePacifidlogSubmergedLogsHorizontalLeft}, {1, 0, constants.MetatilePacifidlogSubmergedLogsHorizontalRight},
	{-1, 0, constants.MetatilePacifidlogSubmergedLogsHorizontalLeft}, {0, 0, constants.MetatilePacifidlogSubmergedLogsHorizontalRight},
}

var floatingBridgeMetatileOffsets = [8]pacifidlogMetatileOffset{
	{0, 0, constants.MetatilePacifidlogFloatingLogsVerticalTop}, {0, 1, constants.MetatilePacifidlogFloatingLogsVerticalBottom},
	{0, -1, constants.MetatilePacifidlogFloatingLogsVerticalTop}, {0, 0, constants.MetatilePacifidlogFloatingLogsVerticalBottom},
	{0, 0, constants.MetatilePacifidlogFloatingLogsHorizontalLeft}, {1, 0, constants.MetatilePacifidlogFloatingLogsHorizontalRight},
	{-1, 0, constants.MetatilePacifidlogFloatingLogsHorizontalLeft}, {0, 0, constants.MetatilePacifidlogFloatingLogsHorizontalRight},
}

var sootopolisGymIceRowVars = [...]constants.VarID{
	0, 0, 0, 0, 0, 0,
	constants.VarTemp1,
	constants.VarTemp2,
	constants.VarTemp3,
	constants.VarTemp4,
	0, 0,
	constants.VarTemp5,
	constants.VarTemp6,
	constants.VarTemp7,
	0, 0,
	constants.VarTemp8,
	constants.VarTemp9,
	constants.VarTempA,
	0, 0, 0, 0, 0, 0,
}

var icefallCaveIceCoords = [...][2]int16{
	{8, 3},
	{10, 5},
	{15, 5},
	{8, 9},
	{9, 9},
	{16, 9},
	{8, 10},
	{9, 10},
	{8, 14},
}

var muddySlopeMetatiles = [4]constants.MetatileID{
	constants.MetatileGeneralMuddySlopeFrame0,
	constants.MetatileGeneralMuddySlopeFrame3,
	constants.MetatileGeneralMuddySlopeFrame2,
	constants.MetatileGeneralMuddySlopeFrame1,
}

type muddySlopeSlot struct {
	animTime int16
	x        int16
	y        int16
}

type crackedFloorSlot struct {
	delay int16
	x     int16
	y     int16
}

// FieldTasksRunner encapsula el estado persistente de las tareas de campo de PBH:
// PerStepCallbacks (Ash, FortreeBridge, PacifidlogBridge, SootopolisIce, CrackedFloor, IcefallCave),
// MuddySlope y RunTimeBasedEvents, sin globales mutables.
type FieldTasksRunner struct {
	WM       *movement.WorldMovement
	WS       *state.WorldState
	Bag      *bag.Bag
	BagCtx   bag.BagContext
	Clock    *clock.ClockState
	Registry *state.PerStepRegistry

	// Estado de AshGrassPerStepCallback
	ashPrevX int16
	ashPrevY int16

	// Estado de FortreeBridgePerStepCallback
	fortreeState      uint8
	fortreePrevX      int16
	fortreePrevY      int16
	fortreeOldBridgeX int16
	fortreeOldBridgeY int16
	fortreeBounceTime int16

	// Estado de PacifidlogBridgePerStepCallback
	pacifidlogState    uint8
	pacifidlogPrevX    int16
	pacifidlogPrevY    int16
	pacifidlogToRaiseX int16
	pacifidlogToRaiseY int16
	pacifidlogDelay    int16

	// Estado de SootopolisGymIcePerStepCallback
	sootopolisState uint8
	sootopolisPrevX int16
	sootopolisPrevY int16
	sootopolisIceX  int16
	sootopolisIceY  int16
	sootopolisDelay int16

	// Estado de CrackedFloorPerStepCallback
	crackedPrevX int16
	crackedPrevY int16
	crackedSlots [2]crackedFloorSlot

	// Estado de IcefallCaveIcePerStepCallback
	icefallState uint8
	icefallPrevX int16
	icefallPrevY int16
	icefallIceX  int16
	icefallIceY  int16
	icefallDelay int16

	// Estado de Task_MuddySlope
	muddyMapID constants.MapID
	muddyState uint8
	muddyPrevX int16
	muddyPrevY int16
	muddySlots [muddySlopeMaxSlots]muddySlopeSlot

	// Estado de RunTimeBasedEvents
	timeEventState uint8
	MiningPlaces   uint32 // PBH: gSaveBlock2Ptr->miningPlaces (reseteado a 0xFFFFFFFF al minuto 0)

	// Contadores de eventos observables (sonido / efectos de campo)
	LastSoundEffect uint16
	LastAshReplaced bool
}

// NewFieldTasksRunner crea un runner de tareas de campo y registra todos los callbacks por paso estándar.
func NewFieldTasksRunner(
	wm *movement.WorldMovement,
	ws *state.WorldState,
	playerBag *bag.Bag,
	bagCtx bag.BagContext,
	clk *clock.ClockState,
	reg *state.PerStepRegistry,
) *FieldTasksRunner {
	if reg == nil {
		reg = state.NewPerStepRegistry()
	}
	r := &FieldTasksRunner{
		WM:           wm,
		WS:           ws,
		Bag:          playerBag,
		BagCtx:       bagCtx,
		Clock:        clk,
		Registry:     reg,
		MiningPlaces: 0xFFFFFFFF,
	}
	r.RegisterAllPerStepCallbacks(reg)
	return r
}

// RegisterAllPerStepCallbacks registra en reg todos los callbacks por paso de field_tasks.c.
// Nota: StepCBSecretBase se registra desde world/secretbase y StepCBTruck desde scriptvm/escenas.
func (r *FieldTasksRunner) RegisterAllPerStepCallbacks(reg *state.PerStepRegistry) {
	if reg == nil {
		return
	}
	reg.Register(uint8(constants.StepCBDummy), func() bool { return false })
	reg.Register(uint8(constants.StepCBAsh), func() bool { r.AshGrassPerStepCallback(); return r.LastAshReplaced })
	reg.Register(uint8(constants.StepCBFortreeBridge), func() bool { r.FortreeBridgePerStepCallback(); return true })
	reg.Register(uint8(constants.StepCBPacifidlogBridge), func() bool { r.PacifidlogBridgePerStepCallback(); return true })
	reg.Register(uint8(constants.StepCBSootopolisIce), func() bool { r.SootopolisGymIcePerStepCallback(); return true })
	reg.Register(uint8(constants.StepCBCrackedFloor), func() bool { r.CrackedFloorPerStepCallback(); return true })
	reg.Register(uint8(constants.StepCBIcefallCave), func() bool { r.IcefallCaveIcePerStepCallback(); return true })
}

// ActivatePerStepCallback reinicia el estado interno de los callbacks y activa callbackID (PBH: ActivatePerStepCallback).
func (r *FieldTasksRunner) ActivatePerStepCallback(callbackID constants.StepCallback) {
	r.ResetPerStepState()
	if r.Registry == nil {
		return
	}
	if callbackID > constants.StepCBIcefallCave {
		r.Registry.Activate(uint8(constants.StepCBDummy))
		return
	}
	r.Registry.Activate(uint8(callbackID))
}

// ResetPerStepState limpia las variables internas de todos los callbacks por paso.
func (r *FieldTasksRunner) ResetPerStepState() {
	r.ashPrevX, r.ashPrevY = 0, 0
	r.fortreeState, r.fortreePrevX, r.fortreePrevY = 0, 0, 0
	r.fortreeOldBridgeX, r.fortreeOldBridgeY, r.fortreeBounceTime = 0, 0, 0
	r.pacifidlogState, r.pacifidlogPrevX, r.pacifidlogPrevY = 0, 0, 0
	r.pacifidlogToRaiseX, r.pacifidlogToRaiseY, r.pacifidlogDelay = 0, 0, 0
	r.sootopolisState, r.sootopolisPrevX, r.sootopolisPrevY = 0, 0, 0
	r.sootopolisIceX, r.sootopolisIceY, r.sootopolisDelay = 0, 0, 0
	r.crackedPrevX, r.crackedPrevY = 0, 0
	r.crackedSlots = [2]crackedFloorSlot{}
	r.icefallState, r.icefallPrevX, r.icefallPrevY = 0, 0, 0
	r.icefallIceX, r.icefallIceY, r.icefallDelay = 0, 0, 0
}

// RunTimeBasedEvents ejecuta la actualización periódica de eventos basados en reloj cada TimeUpdateInterval ticks
// y reinicia MiningPlaces cuando el minuto local es 0 (PBH: RunTimeBasedEvents).
func (r *FieldTasksRunner) RunTimeBasedEvents(vblankCounter uint32, inPokemonCenter bool, hooks state.TimeEventHooks) {
	if r.Clock == nil {
		return
	}
	switch r.timeEventState {
	case 0:
		if (vblankCounter & TimeUpdateInterval) != 0 {
			r.Clock.DoTimeBasedEvents(r.WS, inPokemonCenter, hooks)
			r.timeEventState = 1
		}
	case 1:
		if (vblankCounter & TimeUpdateInterval) == 0 {
			r.timeEventState = 0
		}
	}
	local := r.Clock.RtcCalcLocalTime()
	if local.Minutes == 0 {
		r.MiningPlaces = 0xFFFFFFFF
	}
}

// AshGrassPerStepCallback retira la ceniza de la hierba volcánica pisada y suma 1 a VarAshGatherCount
// (tope 9999) si el jugador lleva el Saco Hollín (PBH: AshGrassPerStepCallback).
func (r *FieldTasksRunner) AshGrassPerStepCallback() {
	r.LastAshReplaced = false
	if r.WM == nil || r.WM.MapView == nil {
		return
	}
	x, y := r.WM.PlayerGetDestCoords()
	if x == r.ashPrevX && y == r.ashPrevY {
		return
	}
	r.ashPrevX = x
	r.ashPrevY = y

	if mapgrid.MetatileBehaviorIsAshGrass(r.WM.MapView.GetMetatileBehaviorAt(int(x), int(y))) {
		if constants.MetatileID(r.WM.MapView.GetMetatileIDAt(int(x), int(y))) == constants.MetatileFallarborAshGrass {
			r.WM.MapView.SetMetatileIDAt(int(x), int(y), uint16(constants.MetatileFallarborNormalGrass))
		} else {
			r.WM.MapView.SetMetatileIDAt(int(x), int(y), uint16(constants.MetatileLavaridgeNormalGrass))
		}
		r.LastAshReplaced = true

		if r.Bag != nil && r.WS != nil && r.Bag.CheckHasItem(constants.ItemSootSack, 1, r.BagCtx) {
			count := r.WS.VarGet(constants.VarAshGatherCount)
			if count < ashGatherMax {
				r.WS.VarSet(constants.VarAshGatherCount, count+1)
			}
		}
	}
}

func (r *FieldTasksRunner) tryLowerFortreeBridge(x, y int16) {
	if (r.WM.PlayerGetElevation() & 1) != 0 {
		return
	}
	switch constants.MetatileID(r.WM.MapView.GetMetatileIDAt(int(x), int(y))) {
	case constants.MetatileFortreeBridgeOverGrassRaised:
		r.WM.MapView.SetMetatileIDAt(int(x), int(y), uint16(constants.MetatileFortreeBridgeOverGrassLowered))
	case constants.MetatileFortreeBridgeOverTreesRaised:
		r.WM.MapView.SetMetatileIDAt(int(x), int(y), uint16(constants.MetatileFortreeBridgeOverTreesLowered))
	}
}

func (r *FieldTasksRunner) tryRaiseFortreeBridge(x, y int16) {
	if (r.WM.PlayerGetElevation() & 1) != 0 {
		return
	}
	switch constants.MetatileID(r.WM.MapView.GetMetatileIDAt(int(x), int(y))) {
	case constants.MetatileFortreeBridgeOverGrassLowered:
		r.WM.MapView.SetMetatileIDAt(int(x), int(y), uint16(constants.MetatileFortreeBridgeOverGrassRaised))
	case constants.MetatileFortreeBridgeOverTreesLowered:
		r.WM.MapView.SetMetatileIDAt(int(x), int(y), uint16(constants.MetatileFortreeBridgeOverTreesRaised))
	}
}

// FortreeBridgePerStepCallback baja y eleva los puentes colgantes de Ciudad Arborada con rebote
// (incluye la corrección BUGFIX de PBH: `isFortreeBridgePrev || isFortreeBridgeCur`) (PBH: FortreeBridgePerStepCallback).
func (r *FieldTasksRunner) FortreeBridgePerStepCallback() {
	if r.WM == nil || r.WM.MapView == nil {
		return
	}
	x, y := r.WM.PlayerGetDestCoords()
	switch r.fortreeState {
	case 0:
		r.fortreePrevX = x
		r.fortreePrevY = y
		if mapgrid.MetatileBehaviorIsFortreeBridge(r.WM.MapView.GetMetatileBehaviorAt(int(x), int(y))) {
			r.tryLowerFortreeBridge(x, y)
		}
		r.fortreeState = 1
	case 1:
		prevX, prevY := r.fortreePrevX, r.fortreePrevY
		if x == prevX && y == prevY {
			return
		}
		isCur := mapgrid.MetatileBehaviorIsFortreeBridge(r.WM.MapView.GetMetatileBehaviorAt(int(x), int(y)))
		isPrev := mapgrid.MetatileBehaviorIsFortreeBridge(r.WM.MapView.GetMetatileBehaviorAt(int(prevX), int(prevY)))
		if isPrev || isCur {
			r.tryRaiseFortreeBridge(prevX, prevY)
			r.tryLowerFortreeBridge(x, y)
		}
		r.fortreeOldBridgeX = prevX
		r.fortreeOldBridgeY = prevY
		r.fortreePrevX = x
		r.fortreePrevY = y
		if !isPrev {
			return
		}
		r.fortreeBounceTime = 16
		r.fortreeState = 2
		r.stepFortreeBridgeBounce()
	case 2:
		r.stepFortreeBridgeBounce()
	}
}

func (r *FieldTasksRunner) stepFortreeBridgeBounce() {
	r.fortreeBounceTime--
	if r.fortreeBounceTime%7 == 4 {
		r.tryLowerFortreeBridge(r.fortreeOldBridgeX, r.fortreeOldBridgeY)
		r.tryRaiseFortreeBridge(r.fortreeOldBridgeX, r.fortreeOldBridgeY)
	}
	if r.fortreeBounceTime <= 0 {
		r.fortreeState = 1
	}
}

func getPacifidlogBridgeMetatileOffsets(offsets *[8]pacifidlogMetatileOffset, mb constants.MetatileBehavior) []pacifidlogMetatileOffset {
	switch {
	case mapgrid.MetatileBehaviorIsPacifidlogVerticalLogTop(mb):
		return offsets[0:2]
	case mapgrid.MetatileBehaviorIsPacifidlogVerticalLogBottom(mb):
		return offsets[2:4]
	case mapgrid.MetatileBehaviorIsPacifidlogHorizontalLogLeft(mb):
		return offsets[4:6]
	case mapgrid.MetatileBehaviorIsPacifidlogHorizontalLogRight(mb):
		return offsets[6:8]
	default:
		return nil
	}
}

func (r *FieldTasksRunner) trySetPacifidlogBridgeMetatiles(offsets *[8]pacifidlogMetatileOffset, x, y int16) {
	pair := getPacifidlogBridgeMetatileOffsets(offsets, r.WM.MapView.GetMetatileBehaviorAt(int(x), int(y)))
	if pair == nil {
		return
	}
	r.WM.MapView.SetMetatileIDAt(int(x+pair[0].dx), int(y+pair[0].dy), uint16(pair[0].metatileID))
	r.WM.MapView.SetMetatileIDAt(int(x+pair[1].dx), int(y+pair[1].dy), uint16(pair[1].metatileID))
}

func (r *FieldTasksRunner) shouldRaisePacifidlogLogs(newX, newY, oldX, oldY int16) bool {
	oldMB := r.WM.MapView.GetMetatileBehaviorAt(int(oldX), int(oldY))
	switch {
	case mapgrid.MetatileBehaviorIsPacifidlogVerticalLogTop(oldMB):
		return !(newY > oldY)
	case mapgrid.MetatileBehaviorIsPacifidlogVerticalLogBottom(oldMB):
		return !(newY < oldY)
	case mapgrid.MetatileBehaviorIsPacifidlogHorizontalLogLeft(oldMB):
		return !(newX > oldX)
	case mapgrid.MetatileBehaviorIsPacifidlogHorizontalLogRight(oldMB):
		return !(newX < oldX)
	default:
		return true
	}
}

func (r *FieldTasksRunner) shouldSinkPacifidlogLogs(newX, newY, oldX, oldY int16) bool {
	newMB := r.WM.MapView.GetMetatileBehaviorAt(int(newX), int(newY))
	switch {
	case mapgrid.MetatileBehaviorIsPacifidlogVerticalLogTop(newMB):
		return !(newY < oldY)
	case mapgrid.MetatileBehaviorIsPacifidlogVerticalLogBottom(newMB):
		return !(newY > oldY)
	case mapgrid.MetatileBehaviorIsPacifidlogHorizontalLogLeft(newMB):
		return !(newX < oldX)
	case mapgrid.MetatileBehaviorIsPacifidlogHorizontalLogRight(newMB):
		return !(newX > oldX)
	default:
		return true
	}
}

// PacifidlogBridgePerStepCallback gestiona la inmersión y reflote en 2 fases de los troncos de Pueblo Oromar
// (PBH: PacifidlogBridgePerStepCallback).
func (r *FieldTasksRunner) PacifidlogBridgePerStepCallback() {
	if r.WM == nil || r.WM.MapView == nil {
		return
	}
	x, y := r.WM.PlayerGetDestCoords()
	switch r.pacifidlogState {
	case 0:
		r.pacifidlogPrevX = x
		r.pacifidlogPrevY = y
		r.trySetPacifidlogBridgeMetatiles(&fullySubmergedBridgeMetatileOffsets, x, y)
		r.pacifidlogState = 1
	case 1:
		if x == r.pacifidlogPrevX && y == r.pacifidlogPrevY {
			return
		}
		if r.shouldRaisePacifidlogLogs(x, y, r.pacifidlogPrevX, r.pacifidlogPrevY) {
			r.trySetPacifidlogBridgeMetatiles(&halfSubmergedBridgeMetatileOffsets, r.pacifidlogPrevX, r.pacifidlogPrevY)
			r.trySetPacifidlogBridgeMetatiles(&floatingBridgeMetatileOffsets, r.pacifidlogPrevX, r.pacifidlogPrevY)
			r.pacifidlogToRaiseX = r.pacifidlogPrevX
			r.pacifidlogToRaiseY = r.pacifidlogPrevY
			r.pacifidlogState = 2
			r.pacifidlogDelay = 8
		} else {
			r.pacifidlogToRaiseX = -1
			r.pacifidlogToRaiseY = -1
		}
		if r.shouldSinkPacifidlogLogs(x, y, r.pacifidlogPrevX, r.pacifidlogPrevY) {
			r.trySetPacifidlogBridgeMetatiles(&halfSubmergedBridgeMetatileOffsets, x, y)
			r.pacifidlogState = 2
			r.pacifidlogDelay = 8
		}
		r.pacifidlogPrevX = x
		r.pacifidlogPrevY = y
	case 2:
		r.pacifidlogDelay--
		if r.pacifidlogDelay <= 0 {
			r.trySetPacifidlogBridgeMetatiles(&fullySubmergedBridgeMetatileOffsets, x, y)
			if r.pacifidlogToRaiseX != -1 && r.pacifidlogToRaiseY != -1 {
				r.trySetPacifidlogBridgeMetatiles(&floatingBridgeMetatileOffsets, r.pacifidlogToRaiseX, r.pacifidlogToRaiseY)
			}
			r.pacifidlogState = 1
		}
	}
}

func coordInIcePuzzleRegion(x, y int16) bool {
	if uint16(x-icePuzzleLeft) < uint16(icePuzzleWidth) &&
		uint16(y-icePuzzleTop) < uint16(icePuzzleHeight) &&
		int(y) >= 0 && int(y) < len(sootopolisGymIceRowVars) &&
		sootopolisGymIceRowVars[y] != 0 {
		return true
	}
	return false
}

func markIcePuzzleCoordVisited(ws *state.WorldState, x, y int16) {
	if ws == nil || !coordInIcePuzzleRegion(x, y) {
		return
	}
	vID := sootopolisGymIceRowVars[y]
	ws.VarSet(vID, ws.VarGet(vID)|(1<<uint(x-icePuzzleLeft)))
}

func isIcePuzzleCoordVisited(ws *state.WorldState, x, y int16) bool {
	if ws == nil || !coordInIcePuzzleRegion(x, y) {
		return false
	}
	return (ws.VarGet(sootopolisGymIceRowVars[y]) & (1 << uint(x-icePuzzleLeft))) != 0
}

// SetSootopolisGymCrackedIceMetatiles restaura todos los bloques de hielo agrietados visitados
// al recargar el mapa del Gimnasio de Arrecípolis (PBH: SetSootopolisGymCrackedIceMetatiles).
func SetSootopolisGymCrackedIceMetatiles(mv *mapgrid.MapView, ws *state.WorldState) {
	if mv == nil || ws == nil {
		return
	}
	width := int16(mv.Layout.Width)
	height := int16(mv.Layout.Height)
	for x := int16(0); x < width; x++ {
		for y := int16(0); y < height; y++ {
			if isIcePuzzleCoordVisited(ws, x, y) {
				mv.SetMetatileIDAt(int(x+mapgrid.MapOffset), int(y+mapgrid.MapOffset), uint16(constants.MetatileSootopolisGymIceCracked))
			}
		}
	}
}

// SootopolisGymIcePerStepCallback agrieta el hielo fino (incrementando VarIceStepCount)
// y rompe el hielo ya agrietado (reiniciando VarIceStepCount a 0) (PBH: SootopolisGymIcePerStepCallback).
func (r *FieldTasksRunner) SootopolisGymIcePerStepCallback() {
	if r.WM == nil || r.WM.MapView == nil || r.WS == nil {
		return
	}
	switch r.sootopolisState {
	case 0:
		r.sootopolisPrevX, r.sootopolisPrevY = r.WM.PlayerGetDestCoords()
		r.sootopolisState = 1
	case 1:
		x, y := r.WM.PlayerGetDestCoords()
		if x == r.sootopolisPrevX && y == r.sootopolisPrevY {
			return
		}
		r.sootopolisPrevX = x
		r.sootopolisPrevY = y
		mb := r.WM.MapView.GetMetatileBehaviorAt(int(x), int(y))
		if mapgrid.MetatileBehaviorIsThinIce(mb) {
			r.WS.VarSet(constants.VarIceStepCount, r.WS.VarGet(constants.VarIceStepCount)+1)
			r.sootopolisDelay = 4
			r.sootopolisState = 2
			r.sootopolisIceX = x
			r.sootopolisIceY = y
		} else if mapgrid.MetatileBehaviorIsCrackedIce(mb) {
			r.WS.VarSet(constants.VarIceStepCount, 0)
			r.sootopolisDelay = 4
			r.sootopolisState = 3
			r.sootopolisIceX = x
			r.sootopolisIceY = y
		}
	case 2:
		if r.sootopolisDelay != 0 {
			r.sootopolisDelay--
			return
		}
		x, y := r.sootopolisIceX, r.sootopolisIceY
		r.WM.MapView.SetMetatileIDAt(int(x), int(y), uint16(constants.MetatileSootopolisGymIceCracked))
		markIcePuzzleCoordVisited(r.WS, x-mapgrid.MapOffset, y-mapgrid.MapOffset)
		r.sootopolisState = 1
	case 3:
		if r.sootopolisDelay != 0 {
			r.sootopolisDelay--
			return
		}
		x, y := r.sootopolisIceX, r.sootopolisIceY
		r.WM.MapView.SetMetatileIDAt(int(x), int(y), uint16(constants.MetatileSootopolisGymIceBroken))
		r.sootopolisState = 1
	}
}

func (r *FieldTasksRunner) setCrackedFloorHoleMetatile(x, y int16) {
	id := constants.MetatilePacifidlogSkyPillarCrackedFloorHole
	if constants.MetatileID(r.WM.MapView.GetMetatileIDAt(int(x), int(y))) == constants.MetatileCaveCrackedFloor {
		id = constants.MetatileCaveCrackedFloorHole
	}
	r.WM.MapView.SetMetatileIDAt(int(x), int(y), uint16(id))
}

// CrackedFloorPerStepCallback rompe el suelo agrietado (Pilar Celeste / Torre Espejismo / Cueva Granito)
// tras 3 ticks y reinicia VarIceStepCount si el jugador no cruza a velocidad máxima (PBH: CrackedFloorPerStepCallback).
func (r *FieldTasksRunner) CrackedFloorPerStepCallback() {
	if r.WM == nil || r.WM.MapView == nil {
		return
	}
	x, y := r.WM.PlayerGetDestCoords()
	mb := r.WM.MapView.GetMetatileBehaviorAt(int(x), int(y))

	for i := range r.crackedSlots {
		if r.crackedSlots[i].delay != 0 {
			r.crackedSlots[i].delay--
			if r.crackedSlots[i].delay == 0 {
				r.setCrackedFloorHoleMetatile(r.crackedSlots[i].x, r.crackedSlots[i].y)
			}
		}
	}

	if mapgrid.MetatileBehaviorIsCrackedFloorHole(mb) && r.WS != nil {
		r.WS.VarSet(constants.VarIceStepCount, 0)
	}

	if x == r.crackedPrevX && y == r.crackedPrevY {
		return
	}
	r.crackedPrevX = x
	r.crackedPrevY = y

	if mapgrid.MetatileBehaviorIsCrackedFloor(mb) {
		if r.WM.GetPlayerSpeed() != movement.PlayerSpeedFastest && r.WS != nil {
			r.WS.VarSet(constants.VarIceStepCount, 0)
		}
		if r.crackedSlots[0].delay == 0 {
			r.crackedSlots[0] = crackedFloorSlot{delay: 3, x: x, y: y}
		} else if r.crackedSlots[1].delay == 0 {
			r.crackedSlots[1] = crackedFloorSlot{delay: 3, x: x, y: y}
		}
	}
}

func markIcefallCavePuzzleCoordVisited(ws *state.WorldState, x, y int16) {
	if ws == nil {
		return
	}
	for i, c := range icefallCaveIceCoords {
		if c[0]+mapgrid.MapOffset == x && c[1]+mapgrid.MapOffset == y {
			ws.FlagSet(constants.FlagID(i + 1))
			return
		}
	}
}

// SetIcefallCaveCrackedIceMetatiles restaura los bloques agrietados de Cueva Glaciada (PBH: SetIcefallCaveCrackedIceMetatiles).
func SetIcefallCaveCrackedIceMetatiles(mv *mapgrid.MapView, ws *state.WorldState) {
	if mv == nil || ws == nil {
		return
	}
	for i, c := range icefallCaveIceCoords {
		if ws.FlagGet(constants.FlagID(i + 1)) {
			mv.SetMetatileIDAt(int(c[0]+mapgrid.MapOffset), int(c[1]+mapgrid.MapOffset), uint16(constants.MetatileSeafoamIslandsCrackedIce))
		}
	}
}

// IcefallCaveIcePerStepCallback agrieta y perfora el hielo de Cueva Glaciada (PBH: IcefallCaveIcePerStepCallback).
func (r *FieldTasksRunner) IcefallCaveIcePerStepCallback() {
	if r.WM == nil || r.WM.MapView == nil {
		return
	}
	switch r.icefallState {
	case 0:
		r.icefallPrevX, r.icefallPrevY = r.WM.PlayerGetDestCoords()
		r.icefallState = 1
	case 1:
		x, y := r.WM.PlayerGetDestCoords()
		if x == r.icefallPrevX && y == r.icefallPrevY {
			return
		}
		r.icefallPrevX = x
		r.icefallPrevY = y
		mb := r.WM.MapView.GetMetatileBehaviorAt(int(x), int(y))
		if mapgrid.MetatileBehaviorIsThinIce(mb) {
			markIcefallCavePuzzleCoordVisited(r.WS, x, y)
			r.icefallDelay = 4
			r.icefallState = 2
			r.icefallIceX = x
			r.icefallIceY = y
		} else if mapgrid.MetatileBehaviorIsCrackedIce(mb) {
			r.icefallDelay = 4
			r.icefallState = 3
			r.icefallIceX = x
			r.icefallIceY = y
		}
	case 2:
		if r.icefallDelay != 0 {
			r.icefallDelay--
			return
		}
		r.WM.MapView.SetMetatileIDAt(int(r.icefallIceX), int(r.icefallIceY), uint16(constants.MetatileSeafoamIslandsCrackedIce))
		r.icefallState = 1
	case 3:
		if r.icefallDelay != 0 {
			r.icefallDelay--
			return
		}
		r.WM.MapView.SetMetatileIDAt(int(r.icefallIceX), int(r.icefallIceY), uint16(constants.MetatileSeafoamIslandsIceHole))
		if r.WS != nil {
			r.WS.VarSet(constants.VarTemp1, 1)
		}
		r.icefallState = 1
	}
}

// StepMuddySlope actualiza la animación lógica de las hasta 4 pendientes embarradas activas (PBH: Task_MuddySlope).
func (r *FieldTasksRunner) StepMuddySlope(cameraOffsetX, cameraOffsetY int16) {
	if r.WM == nil || r.WM.MapView == nil {
		return
	}
	x, y := r.WM.PlayerGetDestCoords()
	mapID := r.WM.Location.MapID()
	switch r.muddyState {
	case 0:
		r.muddyMapID = mapID
		r.muddyPrevX = x
		r.muddyPrevY = y
		r.muddyState = 1
		r.muddySlots = [muddySlopeMaxSlots]muddySlopeSlot{}
	case 1:
		if r.muddyPrevX != x || r.muddyPrevY != y {
			r.muddyPrevX = x
			r.muddyPrevY = y
			if mapgrid.MetatileBehaviorIsMuddySlope(r.WM.MapView.GetMetatileBehaviorAt(int(x), int(y))) {
				for i := range r.muddySlots {
					if r.muddySlots[i].animTime == 0 {
						r.muddySlots[i] = muddySlopeSlot{animTime: slopeAnimTime, x: x, y: y}
						break
					}
				}
			}
		}
	}

	offX, offY := int16(0), int16(0)
	if mapID != r.muddyMapID {
		r.muddyMapID = mapID
		offX, offY = cameraOffsetX, cameraOffsetY
	}

	for i := range r.muddySlots {
		s := &r.muddySlots[i]
		if s.animTime == 0 {
			continue
		}
		s.x -= offX
		s.y -= offY
		s.animTime--
		// PBH restaura Frame0 en la rejilla lógica inmediatamente tras dibujar el frame animado.
		_ = muddySlopeMetatiles[s.animTime/slopeAnimStepTime]
		r.WM.MapView.SetMetatileIDAt(int(s.x), int(s.y), uint16(constants.MetatileGeneralMuddySlopeFrame0))
	}
}
