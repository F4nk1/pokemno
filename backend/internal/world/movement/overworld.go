// PBH Ref: src/overworld.c, include/overworld.h (máquina de warps, plantillas de objetos, nivel Flash, reglas de mapa y resets)
package movement

import (
	"fmt"

	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/world/mapgrid"
)

func setWarpData(dst *WarpData, mapGroup, mapNum int8, warpID constants.WarpID, x, y int16) {
	dst.MapGroup = mapGroup
	dst.MapNum = mapNum
	dst.WarpID = warpID
	dst.X = x
	dst.Y = y
}

// ApplyCurrentWarp mueve Location -> LastUsedWarp, WarpDestination -> Location y limpia FixedDive/Hole (PBH: ApplyCurrentWarp).
func (wm *WorldMovement) ApplyCurrentWarp() {
	wm.LastUsedWarp = wm.Location
	wm.Location = wm.WarpDestination
	wm.FixedDiveWarp = DummyWarpData()
	wm.FixedHoleWarp = DummyWarpData()
}

// ClearDiveAndHoleWarps reinicia los warps fijos de Buceo y Agujero (PBH: ClearDiveAndHoleWarps).
func (wm *WorldMovement) ClearDiveAndHoleWarps() {
	wm.FixedDiveWarp = DummyWarpData()
	wm.FixedHoleWarp = DummyWarpData()
}

// SetWarpDestination establece el próximo destino de warp (PBH: SetWarpDestination).
func (wm *WorldMovement) SetWarpDestination(mapGroup, mapNum int8, warpID constants.WarpID, x, y int16) {
	setWarpData(&wm.WarpDestination, mapGroup, mapNum, warpID, x, y)
}

// SetWarpDestinationByMapID establece el próximo destino usando constants.MapID.
func (wm *WorldMovement) SetWarpDestinationByMapID(mapID constants.MapID, warpID constants.WarpID, x, y int16) {
	wm.SetWarpDestination(int8(constants.MapGroup(mapID)), int8(constants.MapNum(mapID)), warpID, x, y)
}

// SetWarpDestinationToMapWarp fija un destino apuntando a un warpID del mapa objetivo (PBH: SetWarpDestinationToMapWarp).
func (wm *WorldMovement) SetWarpDestinationToMapWarp(mapGroup, mapNum int8, warpID constants.WarpID) {
	wm.SetWarpDestination(mapGroup, mapNum, warpID, -1, -1)
}

// SetDynamicWarp guarda el warp dinámico con la posición actual de cámara (PBH: SetDynamicWarp).
func (wm *WorldMovement) SetDynamicWarp(mapGroup, mapNum int8, warpID constants.WarpID) {
	var cx, cy int16
	if wm.MapView != nil {
		cx = int16(wm.MapView.CameraX)
		cy = int16(wm.MapView.CameraY)
	}
	setWarpData(&wm.DynamicWarp, mapGroup, mapNum, warpID, cx, cy)
}

// SetDynamicWarpWithCoords guarda el warp dinámico con coordenadas explícitas (PBH: SetDynamicWarpWithCoords).
func (wm *WorldMovement) SetDynamicWarpWithCoords(mapGroup, mapNum int8, warpID constants.WarpID, x, y int16) {
	setWarpData(&wm.DynamicWarp, mapGroup, mapNum, warpID, x, y)
}

// SetWarpDestinationToDynamicWarp apunta el destino al DynamicWarp guardado (PBH: SetWarpDestinationToDynamicWarp).
func (wm *WorldMovement) SetWarpDestinationToDynamicWarp() {
	wm.WarpDestination = wm.DynamicWarp
}

func findHealLocation(snap *catalog.CatalogSnapshot, healLocationID constants.HealLocationID) (model.HealLocation, bool) {
	if snap == nil || healLocationID == constants.HealLocationNone {
		return model.HealLocation{}, false
	}
	idx := int(healLocationID) - 1
	if idx < 0 || idx >= len(snap.HealLocations) {
		return model.HealLocation{}, false
	}
	hl := snap.HealLocations[idx]
	if hl.MapGroup == 0 && hl.MapNum == 0 && hl.Map != "" {
		if hdr, ok := mapgrid.GetMapHeaderByName(snap, hl.Map); ok {
			hl.MapGroup = int8(hdr.Group)
			hl.MapNum = int8(hdr.Num)
		}
	}
	return hl, true
}

// SetWarpDestinationToHealLocation apunta el destino al HealLocationID del catálogo (PBH: SetWarpDestinationToHealLocation).
func (wm *WorldMovement) SetWarpDestinationToHealLocation(snap *catalog.CatalogSnapshot, healLocationID constants.HealLocationID) bool {
	hl, ok := findHealLocation(snap, healLocationID)
	if !ok {
		return false
	}
	wm.SetWarpDestination(hl.MapGroup, hl.MapNum, constants.WarpIDNone, int16(hl.X), int16(hl.Y))
	return true
}

// SetWarpDestinationToLastHealLocation apunta el destino al último Centro Pokémon/punto de curación (PBH: SetWarpDestinationToLastHealLocation).
func (wm *WorldMovement) SetWarpDestinationToLastHealLocation() {
	wm.WarpDestination = wm.LastHealLocation
}

// SetWarpDestinationForTeleport apunta el destino para Teletransporte (PBH: SetWarpDestinationForTeleport).
func (wm *WorldMovement) SetWarpDestinationForTeleport() {
	wm.WarpDestination = wm.LastHealLocation
}

// SetLastHealLocationWarp registra el último punto de curación/respawn (PBH: SetLastHealLocationWarp).
func (wm *WorldMovement) SetLastHealLocationWarp(snap *catalog.CatalogSnapshot, healLocationID constants.HealLocationID) bool {
	hl, ok := findHealLocation(snap, healLocationID)
	if !ok {
		return false
	}
	setWarpData(&wm.LastHealLocation, hl.MapGroup, hl.MapNum, constants.WarpIDNone, int16(hl.X), int16(hl.Y))
	return true
}

// UpdateEscapeWarp registra la posición de salida al entrar desde exteriores a interiores/cuevas (PBH: UpdateEscapeWarp).
func (wm *WorldMovement) UpdateEscapeWarp(snap *catalog.CatalogSnapshot, x, y int16) {
	currMapType := wm.GetCurrentMapType()
	destMapType := mapgrid.GetMapTypeByID(snap, wm.WarpDestination.MapID())
	if IsMapTypeOutdoors(currMapType) && !IsMapTypeOutdoors(destMapType) {
		wm.SetEscapeWarp(wm.Location.MapGroup, wm.Location.MapNum, constants.WarpIDNone, x-mapgrid.MapOffset, y-mapgrid.MapOffset+1)
	}
}

// SetEscapeWarp fija el punto de escape para Cuerda Huida / Excavar (PBH: SetEscapeWarp).
func (wm *WorldMovement) SetEscapeWarp(mapGroup, mapNum int8, warpID constants.WarpID, x, y int16) {
	setWarpData(&wm.EscapeWarp, mapGroup, mapNum, warpID, x, y)
}

// SetWarpDestinationToEscapeWarp apunta el destino al EscapeWarp (PBH: SetWarpDestinationToEscapeWarp).
func (wm *WorldMovement) SetWarpDestinationToEscapeWarp() {
	wm.WarpDestination = wm.EscapeWarp
}

// SetFixedDiveWarp establece un destino fijo para Buceo en mapas sin conexión directa (PBH: SetFixedDiveWarp).
func (wm *WorldMovement) SetFixedDiveWarp(mapGroup, mapNum int8, warpID constants.WarpID, x, y int16) {
	setWarpData(&wm.FixedDiveWarp, mapGroup, mapNum, warpID, x, y)
}

// SetFixedHoleWarp establece el destino fijo al caer por un agujero (PBH: SetFixedHoleWarp).
func (wm *WorldMovement) SetFixedHoleWarp(mapGroup, mapNum int8, warpID constants.WarpID, x, y int16) {
	setWarpData(&wm.FixedHoleWarp, mapGroup, mapNum, warpID, x, y)
}

// SetWarpDestinationToFixedHoleWarp prepara el destino de caída por agujero (PBH: SetWarpDestinationToFixedHoleWarp).
func (wm *WorldMovement) SetWarpDestinationToFixedHoleWarp(x, y int16) {
	if IsDummyWarp(wm.FixedHoleWarp) {
		wm.WarpDestination = wm.LastUsedWarp
	} else {
		wm.SetWarpDestination(wm.FixedHoleWarp.MapGroup, wm.FixedHoleWarp.MapNum, constants.WarpIDNone, x, y)
	}
}

// SetContinueGameWarp guarda el warp al recargar partida (PBH: SetContinueGameWarp).
func (wm *WorldMovement) SetContinueGameWarp(mapGroup, mapNum int8, warpID constants.WarpID, x, y int16) {
	setWarpData(&wm.ContinueGameWarp, mapGroup, mapNum, warpID, x, y)
}

// SetContinueGameWarpToHealLocation fija ContinueGameWarp en un HealLocationID (PBH: SetContinueGameWarpToHealLocation).
func (wm *WorldMovement) SetContinueGameWarpToHealLocation(snap *catalog.CatalogSnapshot, healLocationID constants.HealLocationID) bool {
	hl, ok := findHealLocation(snap, healLocationID)
	if !ok {
		return false
	}
	setWarpData(&wm.ContinueGameWarp, hl.MapGroup, hl.MapNum, constants.WarpIDNone, int16(hl.X), int16(hl.Y))
	return true
}

// SetContinueGameWarpToDynamicWarp copia DynamicWarp a ContinueGameWarp (PBH: SetContinueGameWarpToDynamicWarp).
func (wm *WorldMovement) SetContinueGameWarpToDynamicWarp() {
	wm.ContinueGameWarp = wm.DynamicWarp
}

// GetMapConnection busca una conexión del mapa actual en la dirección indicada (PBH: GetMapConnection).
func (wm *WorldMovement) GetMapConnection(dir constants.Connection) *model.MapConnection {
	if wm.MapView == nil {
		return nil
	}
	for i := range wm.MapView.Header.Connections {
		if mapgrid.ParseConnectionDirection(wm.MapView.Header.Connections[i].Direction) == dir {
			return &wm.MapView.Header.Connections[i]
		}
	}
	return nil
}

func (wm *WorldMovement) setDiveWarp(snap *catalog.CatalogSnapshot, dir constants.Connection, x, y int16) bool {
	conn := wm.GetMapConnection(dir)
	if conn != nil {
		destHeader, ok := mapgrid.GetMapHeaderFromConnection(snap, *conn)
		if !ok {
			return false
		}
		wm.SetWarpDestinationByMapID(destHeader.MapID, constants.WarpIDNone, x, y)
		return true
	}
	if IsDummyWarp(wm.FixedDiveWarp) {
		return false
	}
	wm.WarpDestination = wm.FixedDiveWarp
	return true
}

// SetDiveWarpEmerge configura el warp para emerger desde el fondo marino (PBH: SetDiveWarpEmerge).
func (wm *WorldMovement) SetDiveWarpEmerge(snap *catalog.CatalogSnapshot, x, y int16) bool {
	return wm.setDiveWarp(snap, constants.ConnectionEmerge, x, y)
}

// SetDiveWarpDive configura el warp para sumergirse con Buceo (PBH: SetDiveWarpDive).
func (wm *WorldMovement) SetDiveWarpDive(snap *catalog.CatalogSnapshot, x, y int16) bool {
	return wm.setDiveWarp(snap, constants.ConnectionDive, x, y)
}

// WarpIntoMap ejecuta la transición completa de warp: aplica WarpDestination, carga el mapa,
// posiciona al jugador, limpia flags temporales, carga plantillas y ajusta estado inicial (PBH: WarpIntoMap + LoadMapFromWarp).
func (wm *WorldMovement) WarpIntoMap(snap *catalog.CatalogSnapshot) error {
	if wm.MapView == nil {
		return fmt.Errorf("movement: nil MapView")
	}
	wm.LastMapSectionID = wm.MapView.Header.MapSecID
	wm.ApplyCurrentWarp()

	if err := wm.MapView.LoadMap(snap, wm.Location.MapID()); err != nil {
		return err
	}

	// SetPlayerCoordsFromWarp (PBH: src/overworld.c:663-684)
	var px, py int16
	warps := wm.MapView.Header.WarpEvents
	if wm.Location.WarpID >= 0 && int(wm.Location.WarpID) < len(warps) {
		px = warps[wm.Location.WarpID].X
		py = warps[wm.Location.WarpID].Y
	} else if wm.Location.X >= 0 && wm.Location.Y >= 0 {
		px = wm.Location.X
		py = wm.Location.Y
	} else {
		px = int16(wm.MapView.Layout.Width / 2)
		py = int16(wm.MapView.Layout.Height / 2)
	}
	wm.MapView.CameraX = int(px)
	wm.MapView.CameraY = int(py)

	if (wm.ObjectEventLoadFlag & SkipObjectEventLoad) == 0 {
		wm.LoadObjEventTemplatesFromHeader()
	}
	wm.ObjectEventLoadFlag = 0

	if wm.World != nil {
		wm.World.ClearTempFieldEventData()
		wm.World.SetSavedWeatherFromMapWeather(mapgrid.ParseWeather(wm.MapView.Header.Weather))
		if IsMapTypeOutdoors(wm.GetCurrentMapType()) {
			wm.World.FlagClear(constants.FlagSysUseFlash)
		}
	}

	wm.BikeCyclingChallenge = false
	wm.BikeCollisions = 0
	wm.RestartWildEncounterImmunitySteps()
	wm.SetDefaultFlashLevel()
	wm.OverworldClearSavedMusic()

	// Inicializa el avatar del jugador en la nueva rejilla con coordenadas con padding MAP_OFFSET.
	initState := wm.GetInitialPlayerAvatarState()
	wm.ClearObjectEvents()
	wm.InitPlayerAvatar(px+mapgrid.MapOffset, py+mapgrid.MapOffset, initState.Direction, wm.PlayerAvatar.Gender)
	wm.SetPlayerAvatarTransitionFlags(initState.TransitionFlags)
	wm.SpawnMapObjectEvents()

	// Inicializa puzzle de puertas giratorias si corresponde.
	wm.RotatingGateInitPuzzle()

	if wm.PlayerHasFollowerNPC() {
		wm.FollowerNPCWarpSetEnd()
	}

	wm.emitEvent(MovementEvent{
		Kind: MovementEventWarpTriggered,
		Warp: wm.Location,
		X:    px,
		Y:    py,
	})
	return nil
}

// LoadObjEventTemplatesFromHeader copia las plantillas del encabezado del mapa actual al buffer mutable (PBH: LoadObjEventTemplatesFromHeader).
func (wm *WorldMovement) LoadObjEventTemplatesFromHeader() {
	wm.Templates = [ObjectEventTemplatesCount]ObjectEventTemplateRuntime{}
	wm.TemplateCount = 0
	if wm.MapView == nil {
		return
	}
	for i, tmpl := range wm.MapView.Header.ObjectEvents {
		if i >= ObjectEventTemplatesCount {
			break
		}
		localID := constants.LocalID(i + 1)
		if parsed := ParseUint8OrZero(tmpl.LocalID); parsed != 0 {
			localID = constants.LocalID(parsed)
		}
		wm.Templates[i] = ObjectEventTemplateRuntime{
			LocalID:                   localID,
			GraphicsID:                ParseObjEventGfx(tmpl.GraphicsID),
			X:                         tmpl.X,
			Y:                         tmpl.Y,
			Elevation:                 tmpl.Elevation,
			MovementType:              ParseMovementType(tmpl.MovementType),
			MovementRangeX:            tmpl.MovementRangeX,
			MovementRangeY:            tmpl.MovementRangeY,
			TrainerType:               ParseTrainerType(tmpl.TrainerType),
			TrainerRangeOrBerryTreeID: ParseUint8OrZero(tmpl.TrainerSightBerry),
			ScriptID:                  tmpl.Script,
			Active:                    true,
		}
		wm.TemplateCount++
	}
}

// SpawnMapObjectEvents instancia los ObjectEvents desde Templates omitiendo aquellos cuya FlagID esté activa.
func (wm *WorldMovement) SpawnMapObjectEvents() {
	if wm.MapView == nil {
		return
	}
	for i := 0; i < wm.TemplateCount; i++ {
		t := wm.Templates[i]
		if !t.Active {
			continue
		}
		if t.FlagID != 0 && wm.World != nil && wm.World.FlagGet(t.FlagID) {
			continue
		}
		coords := Coords16{X: t.X + mapgrid.MapOffset, Y: t.Y + mapgrid.MapOffset}
		wm.SpawnObjectEvent(ObjectEvent{
			GraphicsID:                t.GraphicsID,
			MovementType:              t.MovementType,
			TrainerType:               t.TrainerType,
			LocalID:                   t.LocalID,
			MapNum:                    wm.MapView.Header.Num,
			MapGroup:                  wm.MapView.Header.Group,
			CurrentElevation:          t.Elevation,
			PreviousElevation:         t.Elevation,
			InitialCoords:             coords,
			CurrentCoords:             coords,
			PreviousCoords:            coords,
			RangeX:                    t.MovementRangeX,
			RangeY:                    t.MovementRangeY,
			TrainerRangeOrBerryTreeID: t.TrainerRangeOrBerryTreeID,
			ScriptID:                  t.ScriptID,
			FlagID:                    t.FlagID,
		})
	}
}

// SetObjEventTemplateCoords modifica las coordenadas de una plantilla de NPC en el mapa actual (PBH: SetObjEventTemplateCoords).
func (wm *WorldMovement) SetObjEventTemplateCoords(localID constants.LocalID, x, y int16) {
	for i := 0; i < wm.TemplateCount; i++ {
		if wm.Templates[i].LocalID == localID {
			wm.Templates[i].X = x
			wm.Templates[i].Y = y
			return
		}
	}
}

// SetObjEventTemplateMovementType modifica el MovementType de una plantilla (PBH: SetObjEventTemplateMovementType).
func (wm *WorldMovement) SetObjEventTemplateMovementType(localID constants.LocalID, mt constants.MovementType) {
	for i := 0; i < wm.TemplateCount; i++ {
		if wm.Templates[i].LocalID == localID {
			wm.Templates[i].MovementType = mt
			return
		}
	}
}

// ResetInitialPlayerAvatarState reinicia el estado inicial a pie mirando al sur (PBH: ResetInitialPlayerAvatarState).
func (wm *WorldMovement) ResetInitialPlayerAvatarState() {
	wm.InitialAvatarState = InitialPlayerAvatarState{
		Direction:       constants.DirSouth,
		TransitionFlags: PlayerAvatarFlagOnFoot,
	}
}

// StoreInitialPlayerAvatarState captura la dirección y estado de locomoción actual antes de un warp (PBH: StoreInitialPlayerAvatarState).
func (wm *WorldMovement) StoreInitialPlayerAvatarState() {
	wm.InitialAvatarState.Direction = wm.GetPlayerFacingDirection()
	switch {
	case wm.TestPlayerAvatarFlags(PlayerAvatarFlagMachBike):
		wm.InitialAvatarState.TransitionFlags = PlayerAvatarFlagMachBike
	case wm.TestPlayerAvatarFlags(PlayerAvatarFlagAcroBike):
		wm.InitialAvatarState.TransitionFlags = PlayerAvatarFlagAcroBike
	case wm.TestPlayerAvatarFlags(PlayerAvatarFlagSurfing):
		wm.InitialAvatarState.TransitionFlags = PlayerAvatarFlagSurfing
	case wm.TestPlayerAvatarFlags(PlayerAvatarFlagUnderwater):
		wm.InitialAvatarState.TransitionFlags = PlayerAvatarFlagUnderwater
	default:
		wm.InitialAvatarState.TransitionFlags = PlayerAvatarFlagOnFoot
	}
}

func (wm *WorldMovement) getAdjustedInitialTransitionFlags(mb constants.MetatileBehavior, mapType constants.MapType) uint8 {
	switch {
	case mapType != constants.MapTypeIndoor && wm.World != nil && wm.World.FlagGet(constants.FlagSysCruiseMode):
		return PlayerAvatarFlagOnFoot
	case mapType == constants.MapTypeUnderwater:
		return PlayerAvatarFlagUnderwater
	case mapgrid.MetatileBehaviorIsSurfableWaterOrUnderwater(mb):
		return PlayerAvatarFlagSurfing
	case !wm.OverworldIsBikingAllowed():
		return PlayerAvatarFlagOnFoot
	case wm.InitialAvatarState.TransitionFlags == PlayerAvatarFlagMachBike:
		return PlayerAvatarFlagMachBike
	case wm.InitialAvatarState.TransitionFlags == PlayerAvatarFlagAcroBike:
		return PlayerAvatarFlagAcroBike
	default:
		return PlayerAvatarFlagOnFoot
	}
}

func (wm *WorldMovement) getAdjustedInitialDirection(transitionFlags uint8, mb constants.MetatileBehavior, mapType constants.MapType) constants.Direction {
	switch {
	case wm.World != nil && wm.World.FlagGet(constants.FlagSysCruiseMode) && mapType == constants.MapTypeOceanRoute:
		return constants.DirEast
	case mapgrid.MetatileBehaviorIsDeepSouthWarp(mb):
		return constants.DirNorth
	case mapgrid.MetatileBehaviorIsNonAnimDoor(mb) || mapgrid.MetatileBehaviorIsDoor(mb):
		return constants.DirSouth
	case mapgrid.MetatileBehaviorIsSouthArrowWarp(mb):
		return constants.DirNorth
	case mapgrid.MetatileBehaviorIsNorthArrowWarp(mb):
		return constants.DirSouth
	case mapgrid.MetatileBehaviorIsWestArrowWarp(mb):
		return constants.DirEast
	case mapgrid.MetatileBehaviorIsEastArrowWarp(mb):
		return constants.DirWest
	case mapgrid.MetatileBehaviorIsDirectionalUpRightStairWarp(mb) || mapgrid.MetatileBehaviorIsDirectionalDownRightStairWarp(mb):
		return constants.DirWest
	case mapgrid.MetatileBehaviorIsDirectionalUpLeftStairWarp(mb) || mapgrid.MetatileBehaviorIsDirectionalDownLeftStairWarp(mb):
		return constants.DirEast
	case (wm.InitialAvatarState.TransitionFlags == PlayerAvatarFlagUnderwater && transitionFlags == PlayerAvatarFlagSurfing) ||
		(wm.InitialAvatarState.TransitionFlags == PlayerAvatarFlagSurfing && transitionFlags == PlayerAvatarFlagUnderwater):
		return wm.InitialAvatarState.Direction
	case mapgrid.MetatileBehaviorIsLadder(mb):
		return wm.InitialAvatarState.Direction
	default:
		return constants.DirSouth
	}
}

// GetInitialPlayerAvatarState calcula el estado y dirección ajustados al llegar a un mapa (PBH: GetInitialPlayerAvatarState).
func (wm *WorldMovement) GetInitialPlayerAvatarState() InitialPlayerAvatarState {
	mapType := wm.GetCurrentMapType()
	var mb constants.MetatileBehavior
	if wm.MapView != nil {
		mb = wm.MapView.GetMetatileBehaviorAt(wm.MapView.CameraX+mapgrid.MapOffset, wm.MapView.CameraY+mapgrid.MapOffset)
	}
	flags := wm.getAdjustedInitialTransitionFlags(mb, mapType)
	dir := wm.getAdjustedInitialDirection(flags, mb, mapType)
	wm.InitialAvatarState = InitialPlayerAvatarState{
		TransitionFlags: flags,
		Direction:       dir,
	}
	return wm.InitialAvatarState
}

// OverworldResetStateAfterFly reinicia banderas de campo tras usar Vuelo (PBH: Overworld_ResetStateAfterFly).
func (wm *WorldMovement) OverworldResetStateAfterFly() {
	wm.ResetInitialPlayerAvatarState()
	if wm.World != nil {
		wm.World.FlagClear(constants.FlagSysCyclingRoad)
		wm.World.FlagClear(constants.FlagSysSafariMode)
		wm.World.FlagClear(constants.FlagSysUseStrength)
		wm.World.FlagClear(constants.FlagSysUseFlash)
	}
	wm.BikeCyclingChallenge = false
	wm.BikeCollisions = 0
}

// OverworldResetStateAfterTeleport reinicia banderas de campo tras usar Teletransporte (PBH: Overworld_ResetStateAfterTeleport).
func (wm *WorldMovement) OverworldResetStateAfterTeleport() {
	wm.OverworldResetStateAfterFly()
}

// OverworldResetStateAfterDigEscRope reinicia banderas de campo tras Excavar o Cuerda Huida (PBH: Overworld_ResetStateAfterDigEscRope).
func (wm *WorldMovement) OverworldResetStateAfterDigEscRope() {
	wm.OverworldResetStateAfterFly()
}

// DoWhiteOut ejecuta los resets de overworld al perder todos los Pokémon y prepara el warp de respawn (PBH: DoWhiteOut).
func (wm *WorldMovement) DoWhiteOut(snap *catalog.CatalogSnapshot) error {
	wm.OverworldResetStateAfterFly()
	wm.FollowerNPCTryRemoveFollowerOnWhiteOut()
	wm.SetWarpDestinationToLastHealLocation()
	if IsDummyWarp(wm.WarpDestination) {
		return nil
	}
	return wm.WarpIntoMap(snap)
}

// OverworldIsBikingAllowed consulta si el mapa actual permite bicicleta (PBH: Overworld_IsBikingAllowed).
func (wm *WorldMovement) OverworldIsBikingAllowed() bool {
	return wm.MapView != nil && wm.MapView.Header.AllowCycling
}

// SetDefaultFlashLevel ajusta el nivel de oscuridad según RequiresFlash y FLAG_SYS_USE_FLASH (PBH: SetDefaultFlashLevel).
func (wm *WorldMovement) SetDefaultFlashLevel() {
	if wm.MapView == nil || !wm.MapView.Header.RequiresFlash {
		wm.FlashLevel = 0
	} else if wm.World != nil && wm.World.FlagGet(constants.FlagSysUseFlash) {
		wm.FlashLevel = 1
	} else {
		wm.FlashLevel = MaxFlashLevel - 1
	}
}

// SetFlashLevel asigna el nivel de iluminación Flash (0..MaxFlashLevel) (PBH: SetFlashLevel).
func (wm *WorldMovement) SetFlashLevel(level int) {
	if level < 0 || level > MaxFlashLevel {
		level = 0
	}
	wm.FlashLevel = uint8(level)
}

// GetFlashLevel devuelve el nivel de iluminación Flash actual (PBH: GetFlashLevel).
func (wm *WorldMovement) GetFlashLevel() uint8 {
	return wm.FlashLevel
}

// GetCurrentMapType devuelve el MapType del mapa cargado (PBH: GetCurrentMapType).
func (wm *WorldMovement) GetCurrentMapType() constants.MapType {
	if wm.MapView == nil {
		return constants.MapTypeNone
	}
	return mapgrid.ParseMapType(wm.MapView.Header.MapType)
}

// GetLastUsedWarpMapType devuelve el MapType del último mapa de warp (PBH: GetLastUsedWarpMapType).
func (wm *WorldMovement) GetLastUsedWarpMapType(snap *catalog.CatalogSnapshot) constants.MapType {
	return mapgrid.GetMapTypeByID(snap, wm.LastUsedWarp.MapID())
}

// IsMapTypeOutdoors indica si mapType corresponde a exteriores (PBH: IsMapTypeOutdoors).
func IsMapTypeOutdoors(mapType constants.MapType) bool {
	switch mapType {
	case constants.MapTypeRoute,
		constants.MapTypeTown,
		constants.MapTypeUnderwater,
		constants.MapTypeCity,
		constants.MapTypeOceanRoute:
		return true
	default:
		return false
	}
}

// OverworldMapTypeAllowsTeleportAndFly indica si mapType permite Vuelo y Teletransporte (PBH: Overworld_MapTypeAllowsTeleportAndFly).
func OverworldMapTypeAllowsTeleportAndFly(mapType constants.MapType) bool {
	switch mapType {
	case constants.MapTypeRoute,
		constants.MapTypeTown,
		constants.MapTypeOceanRoute,
		constants.MapTypeCity:
		return true
	default:
		return false
	}
}

// IsMapTypeIndoors indica si mapType es interior (PBH: IsMapTypeIndoors).
func IsMapTypeIndoors(mapType constants.MapType) bool {
	return mapType == constants.MapTypeIndoor || mapType == constants.MapTypeSecretBase
}

// GetCurrentRegionMapSectionID devuelve la sección de mapa regional actual (PBH: GetCurrentRegionMapSectionId).
func (wm *WorldMovement) GetCurrentRegionMapSectionID() constants.MapSection {
	if wm.MapView == nil {
		return constants.MapSecNone
	}
	return wm.MapView.Header.MapSecID
}

// GetCurrentMapBattleScene devuelve el escenario de combate del mapa actual (PBH: GetCurrentMapBattleScene).
func (wm *WorldMovement) GetCurrentMapBattleScene() constants.MapBattleScene {
	if wm.MapView == nil {
		return constants.MapBattleSceneNormal
	}
	return mapgrid.ParseMapBattleScene(wm.MapView.Header.BattleScene)
}

// OverworldSetSavedMusic / OverworldClearSavedMusic gestionan la música sobreescrita (p. ej. bici).
func (wm *WorldMovement) OverworldSetSavedMusic(song uint16) { wm.SavedMusic = song }
func (wm *WorldMovement) OverworldClearSavedMusic()          { wm.SavedMusic = 0 }
func (wm *WorldMovement) OverworldChangeMusicTo(song uint16) { wm.CurrentMusic = song }
