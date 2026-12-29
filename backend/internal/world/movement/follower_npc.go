// PBH Ref: src/follower_npc.c, include/follower_npc.h, include/follower_npc_alternate_sprites.h
package movement

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/world/mapgrid"
)

// Constantes internas de NPC acompañante (PBH: include/follower_npc.h).
const (
	FollowerNPCFlagHasRunningFrames uint32           = 0x1
	FNPCNone                        constants.FlagID = 0
	FNPCAlways                      constants.FlagID = 2
)

// FollowerNPCDataType indexa los campos de SaveBlock3.NPCfollower (PBH: enum FollowerNPCDataTypes).
type FollowerNPCDataType uint8

const (
	FNPCDataInProgress FollowerNPCDataType = iota
	FNPCDataWarpEnd
	FNPCDataSurfBlob
	FNPCDataComeOutDoor
	FNPCDataForcedMovement
	FNPCDataObjID
	FNPCDataCurrentSprite
	FNPCDataDelayedState
	FNPCDataEventFlag
	FNPCDataGfxID
	FNPCDataFollowerFlags
	FNPCDataBattlePartner
)

// FollowerNPCSpriteType selecciona la variante gráfica del NPC seguidor (PBH: enum FollowerNPCSpriteTypes).
type FollowerNPCSpriteType uint8

const (
	FollowerNPCSpriteIndexNormal FollowerNPCSpriteType = iota
	FollowerNPCSpriteIndexMachBike
	FollowerNPCSpriteIndexAcroBike
	FollowerNPCSpriteIndexSurf
	FollowerNPCSpriteIndexUnderwater
)

// FollowerNPCDoorStairsState describe si el seguidor debe salir por una puerta tras warp (PBH: enum FollowerNPCDoorStairsStates).
type FollowerNPCDoorStairsState uint8

const (
	FNPCDoorNone FollowerNPCDoorStairsState = iota
	FNPCDoorNeedsToExit
	FNPCDoorNoPosSet
)

// FollowerNPCWarpEndState indica si el seguidor debe reaparecer tras warp (PBH: enum FollowerNPCWarpEndStates).
type FollowerNPCWarpEndState uint8

const (
	FNPCWarpNone FollowerNPCWarpEndState = iota
	FNPCWarpReappear
)

// FollowerNPCSurfBlobState controla el ciclo de vida del surf blob del seguidor (PBH: enum FollowerNPCSurfBlobStates).
type FollowerNPCSurfBlobState uint8

const (
	FNPCSurfBlobNone FollowerNPCSurfBlobState = iota
	FNPCSurfBlobNew
	FNPCSurfBlobRecreate
	FNPCSurfBlobDestroy
)

// FollowerNPCForcedMovementState rastrea el seguimiento durante movimientos forzados (PBH: enum FollowerNPCForcedMovementStates).
type FollowerNPCForcedMovementState uint8

const (
	FNPCForcedNone FollowerNPCForcedMovementState = iota
	FNPCForcedFollow
	FNPCForcedStay
)

// FollowerNPCSpriteGraphics mapea sprites alternativos por estado del NPC seguidor
// (PBH: struct FollowerNPCSpriteGraphics en include/follower_npc_alternate_sprites.h).
type FollowerNPCSpriteGraphics struct {
	NormalID         constants.ObjEventGfx
	MachBikeID       constants.ObjEventGfx
	AcroBikeID       constants.ObjEventGfx
	SurfID           constants.ObjEventGfx
	UnderwaterID     constants.ObjEventGfx
	HasRunningFrames bool
}

var followerNPCAlternateSprites = [...]FollowerNPCSpriteGraphics{
	{
		NormalID:         constants.ObjEventGfxRivalMayNormal,
		MachBikeID:       constants.ObjEventGfxRivalMayMachBike,
		AcroBikeID:       constants.ObjEventGfxRivalMayAcroBike,
		SurfID:           constants.ObjEventGfxRivalMaySurfing,
		UnderwaterID:     constants.ObjEventGfxMayUnderwater,
		HasRunningFrames: true,
	},
	{
		NormalID:         constants.ObjEventGfxRivalBrendanNormal,
		MachBikeID:       constants.ObjEventGfxRivalBrendanMachBike,
		AcroBikeID:       constants.ObjEventGfxRivalBrendanAcroBike,
		SurfID:           constants.ObjEventGfxRivalBrendanSurfing,
		UnderwaterID:     constants.ObjEventGfxBrendanUnderwater,
		HasRunningFrames: true,
	},
}

// FollowerNPCState almacena el estado persistente del NPC acompañante (PBH: gSaveBlock3Ptr->NPCfollower).
type FollowerNPCState struct {
	InProgress        bool
	WarpEnd           FollowerNPCWarpEndState
	CreateSurfBlob    FollowerNPCSurfBlobState
	ComeOutDoorStairs FollowerNPCDoorStairsState
	ForcedMovement    FollowerNPCForcedMovementState
	ObjID             uint8
	CurrentSprite     FollowerNPCSpriteType
	DelayedState      constants.MovementAction
	EventFlag         constants.FlagID
	GraphicsID        constants.ObjEventGfx
	Flags             uint32
	BattlePartner     constants.BattlePartnerID
	ScriptID          string
	Log               Coords16
	SurfBlobActive    bool
}

// SetFollowerNPCData escribe un campo de FollowerNPCState (PBH: SetFollowerNPCData).
func (wm *WorldMovement) SetFollowerNPCData(t FollowerNPCDataType, value uint32) {
	if !wm.FollowerNPCCfg.EnableNPCFollowers {
		return
	}
	switch t {
	case FNPCDataInProgress:
		wm.FollowerNPC.InProgress = value != 0
	case FNPCDataWarpEnd:
		wm.FollowerNPC.WarpEnd = FollowerNPCWarpEndState(value)
	case FNPCDataSurfBlob:
		wm.FollowerNPC.CreateSurfBlob = FollowerNPCSurfBlobState(value)
	case FNPCDataComeOutDoor:
		wm.FollowerNPC.ComeOutDoorStairs = FollowerNPCDoorStairsState(value)
	case FNPCDataForcedMovement:
		wm.FollowerNPC.ForcedMovement = FollowerNPCForcedMovementState(value)
	case FNPCDataObjID:
		wm.FollowerNPC.ObjID = uint8(value)
	case FNPCDataCurrentSprite:
		wm.FollowerNPC.CurrentSprite = FollowerNPCSpriteType(value)
	case FNPCDataDelayedState:
		wm.FollowerNPC.DelayedState = constants.MovementAction(value)
	case FNPCDataEventFlag:
		wm.FollowerNPC.EventFlag = constants.FlagID(value)
	case FNPCDataGfxID:
		wm.FollowerNPC.GraphicsID = constants.ObjEventGfx(value)
	case FNPCDataFollowerFlags:
		wm.FollowerNPC.Flags = value
	case FNPCDataBattlePartner:
		wm.FollowerNPC.BattlePartner = constants.BattlePartnerID(value)
	}
}

// GetFollowerNPCData lee un campo de FollowerNPCState (PBH: GetFollowerNPCData).
func (wm *WorldMovement) GetFollowerNPCData(t FollowerNPCDataType) uint32 {
	if !wm.FollowerNPCCfg.EnableNPCFollowers {
		return 0
	}
	switch t {
	case FNPCDataInProgress:
		if wm.FollowerNPC.InProgress {
			return 1
		}
		return 0
	case FNPCDataWarpEnd:
		return uint32(wm.FollowerNPC.WarpEnd)
	case FNPCDataSurfBlob:
		return uint32(wm.FollowerNPC.CreateSurfBlob)
	case FNPCDataComeOutDoor:
		return uint32(wm.FollowerNPC.ComeOutDoorStairs)
	case FNPCDataForcedMovement:
		return uint32(wm.FollowerNPC.ForcedMovement)
	case FNPCDataObjID:
		return uint32(wm.FollowerNPC.ObjID)
	case FNPCDataCurrentSprite:
		return uint32(wm.FollowerNPC.CurrentSprite)
	case FNPCDataDelayedState:
		return uint32(wm.FollowerNPC.DelayedState)
	case FNPCDataEventFlag:
		return uint32(wm.FollowerNPC.EventFlag)
	case FNPCDataGfxID:
		return uint32(wm.FollowerNPC.GraphicsID)
	case FNPCDataFollowerFlags:
		return wm.FollowerNPC.Flags
	case FNPCDataBattlePartner:
		return uint32(wm.FollowerNPC.BattlePartner)
	default:
		return 0
	}
}

// GetFollowerNPCScriptID devuelve el script asociado al NPC acompañante (PBH: GetFollowerNPCScriptPointer).
func (wm *WorldMovement) GetFollowerNPCScriptID() string {
	if wm.PlayerHasFollowerNPC() {
		return wm.FollowerNPC.ScriptID
	}
	return ""
}

// ClearFollowerNPCData reinicia todo el estado de NPC acompañante (PBH: ClearFollowerNPCData).
func (wm *WorldMovement) ClearFollowerNPCData() {
	if !wm.FollowerNPCCfg.EnableNPCFollowers {
		return
	}
	wm.FollowerNPC = FollowerNPCState{}
}

// PlayerHasFollowerNPC indica si hay un NPC acompañante activo (PBH: PlayerHasFollowerNPC).
func (wm *WorldMovement) PlayerHasFollowerNPC() bool {
	return wm.GetFollowerNPCData(FNPCDataInProgress) != 0
}

// GetFollowerNPCObjectID devuelve el índice de ObjectEvents del NPC acompañante o 0 si no existe (PBH: GetFollowerNPCObjectId).
func (wm *WorldMovement) GetFollowerNPCObjectID() uint8 {
	if wm.PlayerHasFollowerNPC() {
		return uint8(wm.GetFollowerNPCData(FNPCDataObjID))
	}
	return 0
}

// CheckFollowerNPCFlag verifica permisos del NPC acompañante; si no hay seguidor activo devuelve true (PBH: CheckFollowerNPCFlag).
func (wm *WorldMovement) CheckFollowerNPCFlag(flag constants.FollowerNPCFlag) bool {
	if !wm.PlayerHasFollowerNPC() {
		return true
	}
	return (wm.GetFollowerNPCData(FNPCDataFollowerFlags) & uint32(flag)) != 0
}

func (wm *WorldMovement) checkFollowerRawFlag(mask uint32) bool {
	if !wm.PlayerHasFollowerNPC() {
		return true
	}
	return (wm.GetFollowerNPCData(FNPCDataFollowerFlags) & mask) != 0
}

func (wm *WorldMovement) getFollowerNPCSprite() constants.ObjEventGfx {
	gfx := constants.ObjEventGfx(wm.GetFollowerNPCData(FNPCDataGfxID))
	switch FollowerNPCSpriteType(wm.GetFollowerNPCData(FNPCDataCurrentSprite)) {
	case FollowerNPCSpriteIndexMachBike:
		for _, alt := range followerNPCAlternateSprites {
			if alt.NormalID == gfx {
				return alt.MachBikeID
			}
		}
	case FollowerNPCSpriteIndexAcroBike:
		for _, alt := range followerNPCAlternateSprites {
			if alt.NormalID == gfx {
				return alt.AcroBikeID
			}
		}
	case FollowerNPCSpriteIndexSurf:
		for _, alt := range followerNPCAlternateSprites {
			if alt.NormalID == gfx {
				return alt.SurfID
			}
		}
	case FollowerNPCSpriteIndexUnderwater:
		for _, alt := range followerNPCAlternateSprites {
			if alt.NormalID == gfx {
				return alt.UnderwaterID
			}
		}
	}
	return gfx
}

func (wm *WorldMovement) followerNPCHasRunningFrames() bool {
	gfx := constants.ObjEventGfx(wm.GetFollowerNPCData(FNPCDataGfxID))
	for _, alt := range followerNPCAlternateSprites {
		if alt.NormalID == gfx && alt.HasRunningFrames {
			return true
		}
	}
	return false
}

// TurnNPCIntoFollower convierte un NPC existente del mapa en acompañante del jugador (PBH: TurnNPCIntoFollower).
func (wm *WorldMovement) TurnNPCIntoFollower(localID constants.LocalID, followerFlags uint32, setScript bool, scriptID string) bool {
	if !wm.FollowerNPCCfg.EnableNPCFollowers || wm.PlayerHasFollowerNPC() {
		return false
	}
	eventObjID := wm.GetObjectEventIDByLocalID(localID)
	if int(eventObjID) >= ObjectEventsCount {
		return false
	}
	orig := wm.ObjectEvents[eventObjID]
	flag := orig.FlagID
	if flag == 0 {
		for i := 0; i < wm.TemplateCount; i++ {
			if wm.Templates[i].Active && wm.Templates[i].LocalID == localID {
				flag = wm.Templates[i].FlagID
				break
			}
		}
	}
	if flag == 0 {
		return false
	}

	chosenScript := orig.ScriptID
	if setScript {
		chosenScript = scriptID
	}

	wm.RemoveObjectEvent(&wm.ObjectEvents[eventObjID])
	if wm.World != nil {
		wm.World.FlagSet(flag)
	}

	spawned := ObjectEvent{
		GraphicsID:        orig.GraphicsID,
		MovementType:      constants.MovementTypeNone,
		LocalID:           constants.ObjEventIDNpcFollower,
		MapNum:            uint8(wm.Location.MapNum),
		MapGroup:          uint8(wm.Location.MapGroup),
		CurrentElevation:  orig.CurrentElevation,
		PreviousElevation: orig.CurrentElevation,
		InitialCoords:     orig.CurrentCoords,
		CurrentCoords:     orig.CurrentCoords,
		PreviousCoords:    orig.CurrentCoords,
		FacingDirection:   orig.FacingDirection,
		MovementDirection: orig.FacingDirection,
		ScriptID:          chosenScript,
	}
	newID := wm.SpawnObjectEvent(spawned)
	if int(newID) >= ObjectEventsCount {
		return false
	}
	follower := &wm.ObjectEvents[newID]
	wm.MoveObjectEventToMapCoords(follower, orig.CurrentCoords.X, orig.CurrentCoords.Y)
	wm.ObjectEventTurn(follower, orig.FacingDirection)
	follower.MovementType = constants.MovementTypeNone

	wm.SetFollowerNPCData(FNPCDataObjID, uint32(newID))
	wm.SetFollowerNPCData(FNPCDataInProgress, 1)
	wm.SetFollowerNPCData(FNPCDataGfxID, uint32(follower.GraphicsID))
	wm.FollowerNPC.ScriptID = chosenScript
	wm.SetFollowerNPCData(FNPCDataEventFlag, uint32(flag))
	wm.SetFollowerNPCData(FNPCDataSurfBlob, uint32(FNPCSurfBlobNone))
	wm.SetFollowerNPCData(FNPCDataComeOutDoor, uint32(FNPCDoorNone))
	if wm.followerNPCHasRunningFrames() {
		followerFlags |= FollowerNPCFlagHasRunningFrames
	}
	wm.SetFollowerNPCData(FNPCDataFollowerFlags, followerFlags)

	if !wm.CheckFollowerNPCFlag(constants.FollowerNPCFlagCanBike) && wm.TestPlayerAvatarFlags(PlayerAvatarFlagBike) {
		wm.SetPlayerAvatarTransitionFlags(PlayerAvatarFlagOnFoot)
	}
	if !wm.TestPlayerAvatarFlags(PlayerAvatarFlagOnFoot) {
		wm.FollowerNPCHandleSprite()
	}
	return true
}

// CreateFollowerNPC crea un NPC acompañante nuevo oculto en la posición del jugador (PBH: CreateFollowerNPC).
func (wm *WorldMovement) CreateFollowerNPC(gfx constants.ObjEventGfx, followerFlags uint32, scriptID string) bool {
	if !wm.FollowerNPCCfg.EnableNPCFollowers || wm.PlayerHasFollowerNPC() {
		return false
	}
	player := wm.PlayerObjectEvent()
	if player == nil {
		return false
	}

	spawned := ObjectEvent{
		GraphicsID:        gfx,
		MovementType:      constants.MovementTypeNone,
		LocalID:           constants.ObjEventIDNpcFollower,
		MapNum:            uint8(wm.Location.MapNum),
		MapGroup:          uint8(wm.Location.MapGroup),
		CurrentElevation:  wm.PlayerGetElevation(),
		PreviousElevation: wm.PlayerGetElevation(),
		InitialCoords:     player.CurrentCoords,
		CurrentCoords:     player.CurrentCoords,
		PreviousCoords:    player.CurrentCoords,
		FacingDirection:   player.FacingDirection,
		MovementDirection: player.FacingDirection,
		ScriptID:          scriptID,
	}
	newID := wm.SpawnObjectEvent(spawned)
	if int(newID) >= ObjectEventsCount {
		return false
	}
	follower := &wm.ObjectEvents[newID]
	follower.MovementType = constants.MovementTypeNone

	wm.SetFollowerNPCData(FNPCDataObjID, uint32(newID))
	wm.SetFollowerNPCData(FNPCDataInProgress, 1)
	wm.SetFollowerNPCData(FNPCDataGfxID, uint32(follower.GraphicsID))
	wm.SetFollowerNPCData(FNPCDataSurfBlob, uint32(FNPCSurfBlobNone))
	wm.SetFollowerNPCData(FNPCDataComeOutDoor, uint32(FNPCDoorNone))
	wm.FollowerNPC.ScriptID = scriptID
	if wm.followerNPCHasRunningFrames() {
		followerFlags |= FollowerNPCFlagHasRunningFrames
	}
	wm.SetFollowerNPCData(FNPCDataFollowerFlags, followerFlags)

	if !wm.CheckFollowerNPCFlag(constants.FollowerNPCFlagCanBike) && wm.TestPlayerAvatarFlags(PlayerAvatarFlagBike) {
		wm.SetPlayerAvatarTransitionFlags(PlayerAvatarFlagOnFoot)
	}
	if !wm.TestPlayerAvatarFlags(PlayerAvatarFlagOnFoot) {
		wm.FollowerNPCHandleSprite()
	}
	wm.HideNPCFollower()
	wm.SetFollowerNPCData(FNPCDataWarpEnd, uint32(FNPCWarpReappear))
	return true
}

// DestroyFollowerNPC elimina al NPC acompañante y limpia su estado (PBH: DestroyFollowerNPC).
func (wm *WorldMovement) DestroyFollowerNPC() {
	if !wm.PlayerHasFollowerNPC() {
		return
	}
	id := wm.GetFollowerNPCObjectID()
	if int(id) < ObjectEventsCount {
		wm.RemoveObjectEvent(&wm.ObjectEvents[id])
	}
	wm.ClearFollowerNPCData()
}

// CreateFollowerNPCAvatar recrea el ObjectEvent del NPC acompañante tras cambiar de mapa (PBH: CreateFollowerNPCAvatar).
func (wm *WorldMovement) CreateFollowerNPCAvatar() {
	if !wm.PlayerHasFollowerNPC() {
		return
	}
	player := wm.PlayerObjectEvent()
	if player == nil {
		return
	}
	mt := constants.MovementTypeFaceDown
	switch wm.GetPlayerFacingDirection() {
	case constants.DirNorth:
		mt = constants.MovementTypeFaceUp
	case constants.DirWest:
		mt = constants.MovementTypeFaceLeft
	case constants.DirEast:
		mt = constants.MovementTypeFaceRight
	}
	spawned := ObjectEvent{
		GraphicsID:        wm.getFollowerNPCSprite(),
		MovementType:      mt,
		LocalID:           constants.ObjEventIDNpcFollower,
		MapNum:            uint8(wm.Location.MapNum),
		MapGroup:          uint8(wm.Location.MapGroup),
		CurrentElevation:  player.CurrentElevation,
		PreviousElevation: player.CurrentElevation,
		InitialCoords:     player.CurrentCoords,
		CurrentCoords:     player.CurrentCoords,
		PreviousCoords:    player.CurrentCoords,
		FacingDirection:   player.FacingDirection,
		MovementDirection: player.FacingDirection,
		ScriptID:          wm.GetFollowerNPCScriptID(),
		Invisible:         true,
	}
	id := wm.SpawnObjectEvent(spawned)
	if int(id) >= ObjectEventsCount {
		wm.ClearFollowerNPCData()
		return
	}
	wm.SetFollowerNPCData(FNPCDataObjID, uint32(id))
	if wm.GetCurrentMapType() == constants.MapTypeUnderwater {
		wm.SetFollowerNPCData(FNPCDataSurfBlob, uint32(FNPCSurfBlobNone))
	}
	wm.ObjectEvents[id].Invisible = true
}

// SetFollowerNPCSprite cambia el índice gráfico del NPC acompañante (PBH: SetFollowerNPCSprite).
func (wm *WorldMovement) SetFollowerNPCSprite(spriteIndex FollowerNPCSpriteType) {
	if !wm.PlayerHasFollowerNPC() {
		return
	}
	if FollowerNPCSpriteType(wm.GetFollowerNPCData(FNPCDataCurrentSprite)) == spriteIndex {
		return
	}
	wm.SetFollowerNPCData(FNPCDataCurrentSprite, uint32(spriteIndex))
	id := wm.GetFollowerNPCObjectID()
	if int(id) < ObjectEventsCount && wm.ObjectEvents[id].Active {
		wm.ObjectEvents[id].GraphicsID = wm.getFollowerNPCSprite()
	}
}

// FollowerNPCHandleSprite sincroniza el sprite del seguidor con bici o a pie (PBH: FollowerNPC_HandleSprite).
func (wm *WorldMovement) FollowerNPCHandleSprite() {
	if wm.TestPlayerAvatarFlags(PlayerAvatarFlagBike) && wm.CheckFollowerNPCFlag(constants.FollowerNPCFlagCanBike) {
		if (wm.PlayerAvatar.Flags & PlayerAvatarFlagMachBike) != 0 {
			wm.SetFollowerNPCSprite(FollowerNPCSpriteIndexMachBike)
		} else if (wm.PlayerAvatar.Flags & PlayerAvatarFlagAcroBike) != 0 {
			wm.SetFollowerNPCSprite(FollowerNPCSpriteIndexAcroBike)
		}
	} else if (wm.PlayerAvatar.Flags & PlayerAvatarFlagOnFoot) != 0 {
		wm.SetFollowerNPCSprite(FollowerNPCSpriteIndexNormal)
	}
}

// DetermineFollowerNPCDirection devuelve la dirección cardinal desde follower hacia player (PBH: DetermineFollowerNPCDirection).
func DetermineFollowerNPCDirection(player, follower *ObjectEvent) constants.Direction {
	if player == nil || follower == nil {
		return constants.DirNone
	}
	dx := follower.CurrentCoords.X - player.CurrentCoords.X
	dy := follower.CurrentCoords.Y - player.CurrentCoords.Y
	if dx < 0 {
		return constants.DirEast
	}
	if dx > 0 {
		return constants.DirWest
	}
	if dy < 0 {
		return constants.DirSouth
	}
	if dy > 0 {
		return constants.DirNorth
	}
	return constants.DirNone
}

// FollowerNPCIsCollisionExempt exime de colisión cuando el jugador choca contra su NPC acompañante (PBH: FollowerNPC_IsCollisionExempt).
func (wm *WorldMovement) FollowerNPCIsCollisionExempt(obstacle, collider *ObjectEvent) bool {
	if !wm.PlayerHasFollowerNPC() || obstacle == nil || collider == nil {
		return false
	}
	id := wm.GetFollowerNPCObjectID()
	if int(id) >= ObjectEventsCount {
		return false
	}
	return obstacle == &wm.ObjectEvents[id] && collider == wm.PlayerObjectEvent()
}

// HideNPCFollower oculta al NPC acompañante y limpia estado de puerta/surf blob (PBH: HideNPCFollower).
func (wm *WorldMovement) HideNPCFollower() {
	if !wm.PlayerHasFollowerNPC() {
		return
	}
	id := wm.GetFollowerNPCObjectID()
	if int(id) >= ObjectEventsCount || wm.ObjectEvents[id].Invisible {
		return
	}
	sb := FollowerNPCSurfBlobState(wm.GetFollowerNPCData(FNPCDataSurfBlob))
	if sb == FNPCSurfBlobRecreate || sb == FNPCSurfBlobDestroy {
		wm.FollowerNPC.SurfBlobActive = false
	}
	wm.SetFollowerNPCData(FNPCDataComeOutDoor, uint32(FNPCDoorNone))
	wm.ObjectEvents[id].Invisible = true
}

// FollowerNPCWarpSetEnd posiciona al NPC acompañante tras un warp (PBH: FollowerNPC_WarpSetEnd).
func (wm *WorldMovement) FollowerNPCWarpSetEnd() {
	if !wm.PlayerHasFollowerNPC() {
		return
	}
	player := wm.PlayerObjectEvent()
	if player == nil {
		return
	}
	id := wm.GetFollowerNPCObjectID()
	if int(id) >= ObjectEventsCount || !wm.ObjectEvents[id].Active {
		wm.CreateFollowerNPCAvatar()
		id = wm.GetFollowerNPCObjectID()
		if int(id) >= ObjectEventsCount {
			return
		}
	}
	follower := &wm.ObjectEvents[id]
	wm.FollowerNPC.Log = player.CurrentCoords

	doorState := FollowerNPCDoorStairsState(wm.GetFollowerNPCData(FNPCDataComeOutDoor))
	if doorState == FNPCDoorNoPosSet {
		wm.SetFollowerNPCData(FNPCDataWarpEnd, uint32(FNPCWarpNone))
		wm.SetFollowerNPCData(FNPCDataComeOutDoor, uint32(FNPCDoorNone))
	} else {
		toY := player.CurrentCoords.Y
		if doorState == FNPCDoorNeedsToExit {
			toY = player.CurrentCoords.Y - 1
		}
		wm.MoveObjectEventToMapCoords(follower, player.CurrentCoords.X, toY)
		wm.SetFollowerNPCData(FNPCDataWarpEnd, uint32(FNPCWarpReappear))
	}

	if (wm.PlayerAvatar.Flags & PlayerAvatarFlagOnFoot) != 0 {
		wm.SetFollowerNPCSprite(FollowerNPCSpriteIndexNormal)
		wm.SetFollowerNPCData(FNPCDataSurfBlob, uint32(FNPCSurfBlobNone))
	} else if (wm.PlayerAvatar.Flags & PlayerAvatarFlagSurfing) != 0 {
		wm.SetFollowerNPCSprite(FollowerNPCSpriteIndexSurf)
		wm.SetFollowerNPCData(FNPCDataSurfBlob, uint32(FNPCSurfBlobRecreate))
	}

	follower.FacingDirection = player.FacingDirection
	follower.MovementDirection = player.MovementDirection
}

// FollowerNPCCanBike indica si el jugador puede usar bicicleta con el seguidor actual (PBH: FollowerNPCCanBike).
func (wm *WorldMovement) FollowerNPCCanBike() bool {
	if !wm.PlayerHasFollowerNPC() {
		return true
	}
	return wm.CheckFollowerNPCFlag(constants.FollowerNPCFlagCanBike)
}

// FollowerNPCHandleBike actualiza el sprite del seguidor al subir/bajar de bici (PBH: FollowerNPC_HandleBike).
func (wm *WorldMovement) FollowerNPCHandleBike() {
	if !wm.PlayerHasFollowerNPC() {
		return
	}
	if FollowerNPCSpriteType(wm.GetFollowerNPCData(FNPCDataCurrentSprite)) == FollowerNPCSpriteIndexSurf {
		return
	}
	doorState := FollowerNPCDoorStairsState(wm.GetFollowerNPCData(FNPCDataComeOutDoor))
	if (wm.PlayerAvatar.Flags&PlayerAvatarFlagMachBike) != 0 && wm.FollowerNPCCanBike() && doorState != FNPCDoorNeedsToExit {
		wm.SetFollowerNPCSprite(FollowerNPCSpriteIndexMachBike)
	} else if (wm.PlayerAvatar.Flags&PlayerAvatarFlagAcroBike) != 0 && wm.FollowerNPCCanBike() && doorState != FNPCDoorNeedsToExit {
		wm.SetFollowerNPCSprite(FollowerNPCSpriteIndexAcroBike)
	} else {
		wm.SetFollowerNPCSprite(FollowerNPCSpriteIndexNormal)
		if constants.MovementAction(wm.GetFollowerNPCData(FNPCDataDelayedState)) == constants.MovementActionJumpDown {
			wm.SetFollowerNPCData(FNPCDataDelayedState, 0)
		}
	}
}

// FollowerNPCFollowerToWater prepara al seguidor para saltar al agua al iniciar Surf (PBH: FollowerNPC_FollowerToWater).
func (wm *WorldMovement) FollowerNPCFollowerToWater() {
	if !wm.PlayerHasFollowerNPC() {
		return
	}
	wm.NPCFollow(wm.PlayerObjectEvent(), constants.MovementActionJumpDown, true)
	wm.SetFollowerNPCData(FNPCDataSurfBlob, uint32(FNPCSurfBlobNew))
}

// FollowerNPCSetIndicatorToRecreateSurfBlob marca que el surf blob debe recrearse al recargar mapa.
func (wm *WorldMovement) FollowerNPCSetIndicatorToRecreateSurfBlob() {
	if wm.PlayerHasFollowerNPC() {
		wm.SetFollowerNPCData(FNPCDataSurfBlob, uint32(FNPCSurfBlobRecreate))
	}
}

// PrepareFollowerNPCDismountSurf prepara al seguidor para bajar del surf blob (PBH: PrepareFollowerNPCDismountSurf).
func (wm *WorldMovement) PrepareFollowerNPCDismountSurf() {
	if !wm.PlayerHasFollowerNPC() {
		return
	}
	wm.NPCFollow(wm.PlayerObjectEvent(), constants.MovementActionWalkNormalDown, true)
	wm.SetFollowerNPCData(FNPCDataSurfBlob, uint32(FNPCSurfBlobDestroy))
}

// SetFollowerNPCSurfSpriteAfterDive fija el sprite de surf al emerger de Buceo (PBH: SetFollowerNPCSurfSpriteAfterDive).
func (wm *WorldMovement) SetFollowerNPCSurfSpriteAfterDive() {
	wm.SetFollowerNPCSprite(FollowerNPCSpriteIndexSurf)
	wm.SetFollowerNPCData(FNPCDataSurfBlob, uint32(FNPCSurfBlobRecreate))
}

// FollowerNPCComingThroughDoor indica si el seguidor está pendiente de salir por puerta (PBH: FollowerNPCComingThroughDoor).
func (wm *WorldMovement) FollowerNPCComingThroughDoor() bool {
	if !wm.PlayerHasFollowerNPC() {
		return false
	}
	return wm.GetFollowerNPCData(FNPCDataComeOutDoor) != 0
}

// FollowerNPCSetIndicatorToComeOutDoor marca la salida de puerta del seguidor (PBH: FollowerNPC_SetIndicatorToComeOutDoor).
func (wm *WorldMovement) FollowerNPCSetIndicatorToComeOutDoor() {
	if wm.PlayerHasFollowerNPC() {
		wm.SetFollowerNPCData(FNPCDataComeOutDoor, uint32(FNPCDoorNeedsToExit))
	}
}

// FollowerNPCWalkIntoPlayerForLeaveMap camina al seguidor hacia la casilla del jugador antes de Vuelo/Teletransporte.
func (wm *WorldMovement) FollowerNPCWalkIntoPlayerForLeaveMap() {
	if !wm.PlayerHasFollowerNPC() {
		return
	}
	id := wm.GetFollowerNPCObjectID()
	if int(id) >= ObjectEventsCount {
		return
	}
	follower := &wm.ObjectEvents[id]
	follower.SingleMovementActive = false
	follower.HeldMovementActive = false
	switch DetermineFollowerNPCDirection(wm.PlayerObjectEvent(), follower) {
	case constants.DirNorth:
		wm.ObjectEventSetHeldMovement(follower, constants.MovementActionWalkNormalUp)
	case constants.DirSouth:
		wm.ObjectEventSetHeldMovement(follower, constants.MovementActionWalkNormalDown)
	case constants.DirEast:
		wm.ObjectEventSetHeldMovement(follower, constants.MovementActionWalkNormalRight)
	case constants.DirWest:
		wm.ObjectEventSetHeldMovement(follower, constants.MovementActionWalkNormalLeft)
	}
}

// FollowerNPCHideForLeaveMap oculta al seguidor al abandonar mapa por Vuelo/Teletransporte/Cuerda Huida.
func (wm *WorldMovement) FollowerNPCHideForLeaveMap(follower *ObjectEvent) {
	if follower == nil {
		return
	}
	wm.SetFollowerNPCSprite(FollowerNPCSpriteIndexNormal)
	follower.Invisible = true
	wm.SetFollowerNPCData(FNPCDataWarpEnd, uint32(FNPCWarpReappear))
	wm.SetFollowerNPCData(FNPCDataComeOutDoor, uint32(FNPCDoorNone))
	wm.SetFollowerNPCData(FNPCDataSurfBlob, uint32(FNPCSurfBlobNone))
	wm.SetFollowerNPCData(FNPCDataDelayedState, 0)
}

// FollowerNPCReappearAfterLeaveMap hace reaparecer al seguidor en un tile adyacente libre (PBH: FollowerNPCReappearAfterLeaveMap).
func (wm *WorldMovement) FollowerNPCReappearAfterLeaveMap(follower, player *ObjectEvent) {
	if !wm.PlayerHasFollowerNPC() || follower == nil || player == nil {
		return
	}
	follower.Invisible = false
	wm.MoveObjectEventToMapCoords(follower, player.CurrentCoords.X, player.CurrentCoords.Y)
	wm.ObjectEventTurn(follower, constants.DirSouth)
	follower.SingleMovementActive = false
	follower.HeldMovementActive = false

	switch {
	case wm.GetCollisionAtCoords(player, player.CurrentCoords.X, player.CurrentCoords.Y+1, constants.DirSouth) == CollisionNone:
		wm.ObjectEventSetHeldMovement(follower, constants.MovementActionWalkNormalDown)
	case wm.GetCollisionAtCoords(player, player.CurrentCoords.X+1, player.CurrentCoords.Y, constants.DirEast) == CollisionNone:
		wm.ObjectEventSetHeldMovement(follower, constants.MovementActionWalkNormalRight)
	case wm.GetCollisionAtCoords(player, player.CurrentCoords.X-1, player.CurrentCoords.Y, constants.DirWest) == CollisionNone:
		wm.ObjectEventSetHeldMovement(follower, constants.MovementActionWalkNormalLeft)
	default:
		wm.HideNPCFollower()
	}
}

// FollowerNPCFaceAfterLeaveMap orienta al seguidor hacia el jugador tras reaparecer (PBH: FollowerNPCFaceAfterLeaveMap).
func (wm *WorldMovement) FollowerNPCFaceAfterLeaveMap() {
	if !wm.PlayerHasFollowerNPC() {
		return
	}
	id := wm.GetFollowerNPCObjectID()
	if int(id) >= ObjectEventsCount || wm.ObjectEvents[id].Invisible {
		return
	}
	follower := &wm.ObjectEvents[id]
	wm.ObjectEventTurn(follower, DetermineFollowerNPCDirection(wm.PlayerObjectEvent(), follower))
	wm.SetFollowerNPCData(FNPCDataWarpEnd, uint32(FNPCWarpNone))
}

// FollowerNPCIsBattlePartner indica si el NPC acompañante participa como compañero de combate (PBH: FollowerNPCIsBattlePartner).
func (wm *WorldMovement) FollowerNPCIsBattlePartner() bool {
	return wm.PlayerHasFollowerNPC() && wm.GetFollowerNPCData(FNPCDataBattlePartner) != 0
}

// GetFollowerNPCBattlePartner devuelve el ID de BattlePartner del seguidor (PBH: GetFollowerNPCBattlePartner).
func (wm *WorldMovement) GetFollowerNPCBattlePartner() constants.BattlePartnerID {
	return constants.BattlePartnerID(wm.GetFollowerNPCData(FNPCDataBattlePartner))
}

// IsNPCFollowerWildBattle indica si el compañero de combate acompaña al jugador en encuentros salvajes
// (PBH: IsNPCFollowerWildBattle).
func (wm *WorldMovement) IsNPCFollowerWildBattle() bool {
	if !wm.FollowerNPCIsBattlePartner() {
		return false
	}
	flag := wm.FollowerNPCCfg.FlagPartnerWildBattles
	if flag == FNPCNone {
		return false
	}
	if flag == FNPCAlways {
		return true
	}
	return wm.World != nil && wm.World.FlagGet(flag)
}

// PrepareForFollowerNPCBattle guarda el equipo completo del jugador, lo reduce a los primeros 3 Pokémon
// elegibles (no debilitados, no Huevo, especie != None) y construye PartnerParty desde el catálogo
// (PBH: PrepareForFollowerNPCBattle + ChooseFirstThreeEligibleMons).
func (wm *WorldMovement) PrepareForFollowerNPCBattle(
	party []entity.Pokemon,
	snap *catalog.CatalogSnapshot,
	r *rng.RNG,
	battleCfg config.BattleConfig,
	lookupCtx catalog.TrainerLookupContext,
) (selectedParty []entity.Pokemon, partnerParty []entity.Pokemon) {
	if !wm.FollowerNPCIsBattlePartner() {
		return party, nil
	}

	wm.SavedParty = make([]entity.Pokemon, len(party))
	copy(wm.SavedParty, party)

	selectedParty = make([]entity.Pokemon, 0, 3)
	limit := min(len(party), constants.PartySize)
	for i := 0; i < limit && len(selectedParty) < 3; i++ {
		mon := party[i]
		if mon.HP != 0 && !mon.Box.IsEgg && mon.Box.EffectiveSpecies() != constants.SpeciesNone {
			selectedParty = append(selectedParty, mon)
		}
	}

	partnerID := wm.GetFollowerNPCBattlePartner()
	partnerParty = buildFollowerPartnerParty(snap, partnerID, r, battleCfg, lookupCtx)
	wm.PartnerParty = partnerParty
	return selectedParty, partnerParty
}

func buildFollowerPartnerParty(
	snap *catalog.CatalogSnapshot,
	partnerID constants.BattlePartnerID,
	r *rng.RNG,
	battleCfg config.BattleConfig,
	lookupCtx catalog.TrainerLookupContext,
) []entity.Pokemon {
	if snap == nil || partnerID == constants.PartnerNone {
		return nil
	}
	trainerID := constants.TrainerPartner(uint16(partnerID), lookupCtx.IsFRLG)
	tr, ok := snap.GetTrainerStructFromID(trainerID, lookupCtx)
	if !ok || len(tr.Party) == 0 {
		return nil
	}
	createCtx := entity.CreateContext{
		BattleCfg: battleCfg,
	}
	out := make([]entity.Pokemon, 0, len(tr.Party))
	for i, tm := range tr.Party {
		if i >= 3 {
			break
		}
		var mon entity.Pokemon
		entity.CreateMon(r, snap, createCtx, &mon, tm.Species, tm.Level, 0, entity.OTIDRandomNoShiny())
		if tm.HeldItem != constants.ItemNone {
			mon.Box.HeldItem = tm.HeldItem
		}
		if tm.Nature != 0 {
			mon.Box.HiddenNatureModifier = uint8(tm.Nature) ^ uint8(mon.Box.Personality%uint32(constants.NumNatures))
		}
		entity.CalculateMonStats(&mon, snap, battleCfg)
		out = append(out, mon)
	}
	return out
}

// RestorePartyAfterFollowerNPCBattle restaura el equipo guardado del jugador tras el combate en pareja
// (PBH: RestorePartyAfterFollowerNPCBattle).
func (wm *WorldMovement) RestorePartyAfterFollowerNPCBattle() []entity.Pokemon {
	if len(wm.SavedParty) == 0 {
		return nil
	}
	restored := make([]entity.Pokemon, len(wm.SavedParty))
	copy(restored, wm.SavedParty)
	wm.SavedParty = nil
	wm.PartnerParty = nil
	return restored
}

// FollowerNPCTryRemoveFollowerOnWhiteOut elimina al seguidor al perder si tiene FollowerNPCFlagClearOnWhiteOut,
// o lo reposiciona con FollowerNPCWarpSetEnd en caso contrario (PBH: FollowerNPC_TryRemoveFollowerOnWhiteOut).
func (wm *WorldMovement) FollowerNPCTryRemoveFollowerOnWhiteOut() {
	if !wm.PlayerHasFollowerNPC() {
		return
	}
	if wm.CheckFollowerNPCFlag(constants.FollowerNPCFlagClearOnWhiteOut) {
		wm.ClearFollowerNPCData()
	} else {
		wm.FollowerNPCWarpSetEnd()
	}
}

func isFollowerNPCStateMovement(action constants.MovementAction) bool {
	switch action {
	case constants.MovementActionFaceDown,
		constants.MovementActionFaceUp,
		constants.MovementActionFaceLeft,
		constants.MovementActionFaceRight,
		constants.MovementActionDelay1,
		constants.MovementActionDelay2,
		constants.MovementActionDelay4,
		constants.MovementActionDelay8,
		constants.MovementActionDelay16,
		constants.MovementActionFacePlayer,
		constants.MovementActionFaceAwayPlayer,
		constants.MovementActionLockFacingDirection,
		constants.MovementActionUnlockFacingDirection,
		constants.MovementActionSetInvisible,
		constants.MovementActionSetVisible,
		constants.MovementActionEmoteExclamationMark,
		constants.MovementActionEmoteQuestionMark,
		constants.MovementActionEmoteHeart,
		constants.MovementActionWalkInPlaceSlowDown,
		constants.MovementActionWalkInPlaceSlowUp,
		constants.MovementActionWalkInPlaceSlowLeft,
		constants.MovementActionWalkInPlaceSlowRight,
		constants.MovementActionWalkInPlaceNormalDown,
		constants.MovementActionWalkInPlaceNormalUp,
		constants.MovementActionWalkInPlaceNormalLeft,
		constants.MovementActionWalkInPlaceNormalRight,
		constants.MovementActionWalkInPlaceFastDown,
		constants.MovementActionWalkInPlaceFastUp,
		constants.MovementActionWalkInPlaceFastLeft,
		constants.MovementActionWalkInPlaceFastRight,
		constants.MovementActionWalkInPlaceFasterDown,
		constants.MovementActionWalkInPlaceFasterUp,
		constants.MovementActionWalkInPlaceFasterLeft,
		constants.MovementActionWalkInPlaceFasterRight,
		constants.MovementActionJumpInPlaceDown,
		constants.MovementActionJumpInPlaceUp,
		constants.MovementActionJumpInPlaceLeft,
		constants.MovementActionJumpInPlaceRight,
		constants.MovementActionJumpInPlaceDownUp,
		constants.MovementActionJumpInPlaceUpDown,
		constants.MovementActionJumpInPlaceLeftRight,
		constants.MovementActionJumpInPlaceRightLeft,
		constants.MovementActionAcroWheelieFaceDown,
		constants.MovementActionAcroWheelieFaceUp,
		constants.MovementActionAcroWheelieFaceRight,
		constants.MovementActionAcroWheelieFaceLeft,
		constants.MovementActionAcroPopWheelieDown,
		constants.MovementActionAcroPopWheelieUp,
		constants.MovementActionAcroPopWheelieRight,
		constants.MovementActionAcroPopWheelieLeft,
		constants.MovementActionAcroEndWheelieFaceDown,
		constants.MovementActionAcroEndWheelieFaceUp,
		constants.MovementActionAcroEndWheelieFaceRight,
		constants.MovementActionAcroEndWheelieFaceLeft,
		constants.MovementActionAcroWheelieHopFaceDown,
		constants.MovementActionAcroWheelieHopFaceUp,
		constants.MovementActionAcroWheelieHopFaceRight,
		constants.MovementActionAcroWheelieHopFaceLeft,
		constants.MovementActionAcroWheelieInPlaceDown,
		constants.MovementActionAcroWheelieInPlaceUp,
		constants.MovementActionAcroWheelieInPlaceRight,
		constants.MovementActionAcroWheelieInPlaceLeft:
		return false
	default:
		return true
	}
}

func getNewPlayerMovementDirection(action constants.MovementAction) constants.Direction {
	switch action {
	case constants.MovementActionWalkSlowDown,
		constants.MovementActionWalkNormalDown,
		constants.MovementActionWalkFastDown,
		constants.MovementActionWalkFasterDown,
		constants.MovementActionPlayerRunDown,
		constants.MovementActionAcroWheelieHopDown,
		constants.MovementActionAcroWheelieJumpDown,
		constants.MovementActionAcroPopWheelieMoveDown,
		constants.MovementActionAcroWheelieMoveDown,
		constants.MovementActionAcroEndWheelieMoveDown,
		constants.MovementActionRideWaterCurrentDown,
		constants.MovementActionJumpDown:
		return constants.DirSouth
	case constants.MovementActionWalkSlowUp,
		constants.MovementActionWalkNormalUp,
		constants.MovementActionWalkFastUp,
		constants.MovementActionWalkFasterUp,
		constants.MovementActionPlayerRunUp,
		constants.MovementActionAcroWheelieHopUp,
		constants.MovementActionAcroWheelieJumpUp,
		constants.MovementActionAcroPopWheelieMoveUp,
		constants.MovementActionAcroWheelieMoveUp,
		constants.MovementActionAcroEndWheelieMoveUp,
		constants.MovementActionRideWaterCurrentUp,
		constants.MovementActionJumpUp:
		return constants.DirNorth
	case constants.MovementActionWalkSlowLeft,
		constants.MovementActionWalkNormalLeft,
		constants.MovementActionWalkFastLeft,
		constants.MovementActionWalkFasterLeft,
		constants.MovementActionPlayerRunLeft,
		constants.MovementActionAcroWheelieHopLeft,
		constants.MovementActionAcroWheelieJumpLeft,
		constants.MovementActionAcroPopWheelieMoveLeft,
		constants.MovementActionAcroWheelieMoveLeft,
		constants.MovementActionAcroEndWheelieMoveLeft,
		constants.MovementActionRideWaterCurrentLeft,
		constants.MovementActionJumpLeft:
		return constants.DirWest
	case constants.MovementActionWalkSlowRight,
		constants.MovementActionWalkNormalRight,
		constants.MovementActionWalkFastRight,
		constants.MovementActionWalkFasterRight,
		constants.MovementActionPlayerRunRight,
		constants.MovementActionAcroWheelieHopRight,
		constants.MovementActionAcroWheelieJumpRight,
		constants.MovementActionAcroPopWheelieMoveRight,
		constants.MovementActionAcroWheelieMoveRight,
		constants.MovementActionAcroEndWheelieMoveRight,
		constants.MovementActionRideWaterCurrentRight,
		constants.MovementActionJumpRight:
		return constants.DirEast
	default:
		return constants.DirNone
	}
}

func isPlayerForcedOntoSameTile(mb constants.MetatileBehavior, dir constants.Direction) bool {
	opp := constants.DirNone
	switch mb {
	case constants.MBWalkEast, constants.MBSlideEast, constants.MBEastwardCurrent:
		opp = constants.DirWest
	case constants.MBWalkWest, constants.MBSlideWest, constants.MBWestwardCurrent:
		opp = constants.DirEast
	case constants.MBWalkNorth, constants.MBSlideNorth, constants.MBNorthwardCurrent:
		opp = constants.DirSouth
	case constants.MBWalkSouth, constants.MBSlideSouth, constants.MBSouthwardCurrent, constants.MBMuddySlope, constants.MBWaterfall:
		opp = constants.DirNorth
	default:
		return false
	}
	return opp == dir
}

func (wm *WorldMovement) returnFollowerNPCDelayedState(dirOffset uint8) constants.MovementAction {
	base := constants.MovementAction(wm.GetFollowerNPCData(FNPCDataDelayedState))
	wm.SetFollowerNPCData(FNPCDataDelayedState, 0)
	return base + constants.MovementAction(dirOffset)
}

// DetermineFollowerNPCState calcula la MovementAction exacta que ejecutará el NPC acompañante
// sincronizada con el movimiento del jugador (PBH: DetermineFollowerNPCState).
func (wm *WorldMovement) DetermineFollowerNPCState(follower *ObjectEvent, action constants.MovementAction, dir constants.Direction) (constants.MovementAction, bool) {
	if follower == nil || dir == constants.DirNone {
		return constants.MovementActionNone, false
	}

	hasNewState := false
	var newState constants.MovementAction
	followerX, followerY := follower.CurrentCoords.X, follower.CurrentCoords.Y
	curBehavior := wm.mapBehaviorAt(followerX, followerY)
	MoveCoords(dir, &followerX, &followerY)
	nextBehavior := wm.mapBehaviorAt(followerX, followerY)

	noSpecialAnimFrames := wm.getFollowerNPCSprite() == constants.ObjEventGfx(wm.GetFollowerNPCData(FNPCDataGfxID))
	delayedState := constants.MovementAction(wm.GetFollowerNPCData(FNPCDataDelayedState))
	playerMoveDir := getNewPlayerMovementDirection(action)

	follower.FacingDirectionLocked = false

	if !isFollowerNPCStateMovement(action) && delayedState != 0 {
		return constants.MovementActionNone, true
	}
	if FollowerNPCForcedMovementState(wm.GetFollowerNPCData(FNPCDataForcedMovement)) == FNPCForcedStay {
		return constants.MovementActionNone, true
	}

	if player := wm.PlayerObjectEvent(); player != nil {
		destX, destY := player.CurrentCoords.X, player.CurrentCoords.Y
		MoveCoords(playerMoveDir, &destX, &destY)
		newPlayerMB := wm.mapBehaviorAt(destX, destY)
		climbsMuddySlope := (wm.PlayerAvatar.Flags&PlayerAvatarFlagMachBike) != 0 &&
			playerMoveDir == constants.DirNorth &&
			newPlayerMB == constants.MBMuddySlope &&
			wm.GetPlayerSpeed() >= PlayerSpeedFast
		if isPlayerForcedOntoSameTile(newPlayerMB, playerMoveDir) && !climbsMuddySlope {
			wm.SetFollowerNPCData(FNPCDataForcedMovement, uint32(FNPCForcedStay))
			wm.SetFollowerNPCData(FNPCDataDelayedState, 0)
			if (wm.PlayerAvatar.Flags & PlayerAvatarFlagOnFoot) != 0 {
				wm.ObjectEventSetHeldMovement(follower, GetFaceDirectionMovementAction(follower.FacingDirection))
			}
			return constants.MovementActionNone, false
		}
	}

	dirOff := uint8(dir - 1)
	if isFollowerNPCStateMovement(action) && delayedState != 0 {
		if delayedState == constants.MovementActionJumpDown && wm.TestPlayerAvatarFlags(PlayerAvatarFlagAcroBike) {
			follower.FacingDirectionLocked = true
		}
		newState = delayedState + constants.MovementAction(dirOff)
		hasNewState = true
	}

	follower.DisableAnim = false
	follower.DirectionOverwrite = constants.DirNone

	col := wm.getSidewaysStairsCollision(dir, curBehavior, nextBehavior, CollisionNone)
	switch col {
	case CollisionSidewaysStairsToLeft:
		follower.DirectionOverwrite = GetLeftSideStairsDirection(dir)
	case CollisionSidewaysStairsToRight:
		follower.DirectionOverwrite = GetRightSideStairsDirection(dir)
	}

	returnState := func(base constants.MovementAction) (constants.MovementAction, bool) {
		if !hasNewState {
			return base + constants.MovementAction(dirOff), true
		}
		return wm.returnFollowerNPCDelayedState(dirOff), true
	}

	switch {
	case action >= constants.MovementActionWalkSlowDown && action <= constants.MovementActionWalkSlowRight:
		return returnState(constants.MovementActionWalkSlowDown)
	case action >= constants.MovementActionWalkNormalDown && action <= constants.MovementActionWalkNormalRight:
		return returnState(constants.MovementActionWalkNormalDown)
	case action >= constants.MovementActionJump2Down && action <= constants.MovementActionJump2Right:
		if delayedState == constants.MovementActionJump2Down {
			return constants.MovementActionJump2Down + constants.MovementAction(dirOff), true
		}
		if delayedState == constants.MovementActionAcroWheelieJumpDown {
			return constants.MovementActionAcroWheelieJumpDown + constants.MovementAction(dirOff), true
		}
		wm.SetFollowerNPCData(FNPCDataDelayedState, uint32(constants.MovementActionJump2Down))
		return returnState(constants.MovementActionWalkNormalDown)
	case action >= constants.MovementActionWalkFastDown && action <= constants.MovementActionWalkFastRight:
		if mapgrid.MetatileBehaviorIsIce(follower.CurrentMetatileBehavior) ||
			mapgrid.MetatileBehaviorIsTrickHouseSlipperyFloor(follower.CurrentMetatileBehavior) {
			follower.DisableAnim = true
		}
		if FollowerNPCSpriteType(wm.GetFollowerNPCData(FNPCDataCurrentSprite)) == FollowerNPCSpriteIndexSurf && noSpecialAnimFrames {
			return returnState(constants.MovementActionSurfStillDown)
		}
		if mapgrid.MetatileBehaviorIsMuddySlope(follower.CurrentMetatileBehavior) {
			follower.FacingDirectionLocked = true
		}
		return returnState(constants.MovementActionWalkFastDown)
	case action >= constants.MovementActionWalkFasterDown && action <= constants.MovementActionWalkFasterRight:
		if mapgrid.MetatileBehaviorIsIce(follower.CurrentMetatileBehavior) ||
			mapgrid.MetatileBehaviorIsTrickHouseSlipperyFloor(follower.CurrentMetatileBehavior) {
			follower.DisableAnim = true
		}
		return returnState(constants.MovementActionWalkFasterDown)
	case action >= constants.MovementActionRideWaterCurrentDown && action <= constants.MovementActionRideWaterCurrentRight:
		return returnState(constants.MovementActionRideWaterCurrentDown)
	case action >= constants.MovementActionAcroWheelieFaceDown && action <= constants.MovementActionAcroWheelieFaceRight:
		if noSpecialAnimFrames {
			return constants.MovementActionNone, true
		}
		return returnState(constants.MovementActionAcroWheelieFaceDown)
	case action >= constants.MovementActionAcroPopWheelieDown && action <= constants.MovementActionAcroPopWheelieRight:
		if noSpecialAnimFrames {
			return constants.MovementActionNone, true
		}
		return returnState(constants.MovementActionAcroPopWheelieDown)
	case action >= constants.MovementActionAcroEndWheelieFaceDown && action <= constants.MovementActionAcroEndWheelieFaceRight:
		if noSpecialAnimFrames {
			return constants.MovementActionNone, true
		}
		return returnState(constants.MovementActionAcroEndWheelieFaceDown)
	case action >= constants.MovementActionAcroWheelieHopFaceDown && action <= constants.MovementActionAcroWheelieHopFaceRight:
		if noSpecialAnimFrames {
			return constants.MovementActionNone, true
		}
		return returnState(constants.MovementActionAcroWheelieHopFaceDown)
	case action >= constants.MovementActionAcroWheelieHopDown && action <= constants.MovementActionAcroWheelieHopRight:
		if noSpecialAnimFrames {
			return returnState(constants.MovementActionJumpDown)
		}
		return returnState(constants.MovementActionAcroWheelieHopDown)
	case action >= constants.MovementActionAcroWheelieJumpDown && action <= constants.MovementActionAcroWheelieJumpRight:
		if noSpecialAnimFrames {
			if delayedState == constants.MovementActionJump2Down {
				return constants.MovementActionJump2Down + constants.MovementAction(dirOff), true
			}
			wm.SetFollowerNPCData(FNPCDataDelayedState, uint32(constants.MovementActionJump2Down))
		} else {
			if delayedState == constants.MovementActionAcroWheelieJumpDown {
				return constants.MovementActionAcroWheelieJumpDown + constants.MovementAction(dirOff), true
			}
			if delayedState == constants.MovementActionJump2Down {
				return constants.MovementActionJump2Down + constants.MovementAction(dirOff), true
			}
			wm.SetFollowerNPCData(FNPCDataDelayedState, uint32(constants.MovementActionAcroWheelieJumpDown))
		}
		return returnState(constants.MovementActionWalkFastDown)
	case action >= constants.MovementActionAcroWheelieInPlaceDown && action <= constants.MovementActionAcroWheelieInPlaceRight:
		if noSpecialAnimFrames {
			return constants.MovementActionNone, true
		}
		return returnState(constants.MovementActionAcroWheelieInPlaceDown)
	case action >= constants.MovementActionAcroPopWheelieMoveDown && action <= constants.MovementActionAcroPopWheelieMoveRight:
		if noSpecialAnimFrames {
			return returnState(constants.MovementActionWalkFastDown)
		}
		return returnState(constants.MovementActionAcroPopWheelieMoveDown)
	case action >= constants.MovementActionAcroWheelieMoveDown && action <= constants.MovementActionAcroWheelieMoveRight:
		if noSpecialAnimFrames {
			return returnState(constants.MovementActionWalkFastDown)
		}
		return returnState(constants.MovementActionAcroWheelieMoveDown)
	case action >= constants.MovementActionAcroEndWheelieMoveDown && action <= constants.MovementActionAcroEndWheelieMoveRight:
		if noSpecialAnimFrames {
			return returnState(constants.MovementActionWalkFastDown)
		}
		return returnState(constants.MovementActionAcroEndWheelieMoveDown)
	case action >= constants.MovementActionSlideDown && action <= constants.MovementActionSlideRight:
		return returnState(constants.MovementActionSlideDown)
	case action >= constants.MovementActionPlayerRunDown && action <= constants.MovementActionPlayerRunRight:
		if wm.checkFollowerRawFlag(FollowerNPCFlagHasRunningFrames) {
			return returnState(constants.MovementActionPlayerRunDown)
		}
		return returnState(constants.MovementActionWalkFastDown)
	case action >= constants.MovementActionJumpSpecialDown && action <= constants.MovementActionJumpSpecialRight:
		wm.SetFollowerNPCData(FNPCDataDelayedState, uint32(constants.MovementActionJumpSpecialDown))
		return returnState(constants.MovementActionWalkNormalDown)
	case action >= constants.MovementActionJumpDown && action <= constants.MovementActionJumpRight:
		if delayedState == constants.MovementActionJumpDown {
			if wm.TestPlayerAvatarFlags(PlayerAvatarFlagAcroBike) {
				follower.FacingDirectionLocked = true
			}
			return newState, true
		}
		wm.SetFollowerNPCData(FNPCDataDelayedState, uint32(constants.MovementActionJumpDown))
		return returnState(constants.MovementActionWalkNormalDown)
	case action >= constants.MovementActionRunDownSlow && action <= constants.MovementActionRunRightSlow:
		if wm.checkFollowerRawFlag(FollowerNPCFlagHasRunningFrames) {
			return returnState(constants.MovementActionRunDownSlow)
		}
		return returnState(constants.MovementActionWalkNormalDown)
	case action >= constants.MovementActionWalkSlowStairsDown && action <= constants.MovementActionWalkSlowStairsRight:
		return returnState(constants.MovementActionWalkSlowStairsDown)
	default:
		return constants.MovementActionNone, false
	}
}

// NPCFollow sincroniza el paso del NPC acompañante cuando el jugador inicia una acción (PBH: NPCFollow).
func (wm *WorldMovement) NPCFollow(npc *ObjectEvent, action constants.MovementAction, ignoreScriptActive bool) {
	player := wm.PlayerObjectEvent()
	if player == nil || player != npc || !wm.PlayerHasFollowerNPC() {
		return
	}
	if wm.ObjectLock.Active && !ignoreScriptActive {
		return
	}

	id := wm.GetFollowerNPCObjectID()
	if int(id) >= ObjectEventsCount || !wm.ObjectEvents[id].Active {
		wm.CreateFollowerNPCAvatar()
		wm.SetFollowerNPCData(FNPCDataWarpEnd, uint32(FNPCWarpReappear))
		id = wm.GetFollowerNPCObjectID()
		if int(id) >= ObjectEventsCount {
			return
		}
	}
	follower := &wm.ObjectEvents[id]

	if FollowerNPCDoorStairsState(wm.GetFollowerNPCData(FNPCDataComeOutDoor)) == FNPCDoorNoPosSet {
		wm.SetFollowerNPCData(FNPCDataComeOutDoor, uint32(FNPCDoorNone))
	}

	if FollowerNPCSpriteType(wm.GetFollowerNPCData(FNPCDataCurrentSprite)) == FollowerNPCSpriteIndexSurf &&
		!wm.TestPlayerAvatarFlags(PlayerAvatarFlagSurfing) && !wm.FollowerNPC.SurfBlobActive {
		wm.SetFollowerNPCSprite(FollowerNPCSpriteIndexNormal)
		wm.SetFollowerNPCData(FNPCDataSurfBlob, uint32(FNPCSurfBlobNone))
	}

	if isFollowerNPCStateMovement(action) &&
		FollowerNPCWarpEndState(wm.GetFollowerNPCData(FNPCDataWarpEnd)) == FNPCWarpReappear {
		wm.SetFollowerNPCData(FNPCDataWarpEnd, uint32(FNPCWarpNone))

		if FollowerNPCDoorStairsState(wm.GetFollowerNPCData(FNPCDataComeOutDoor)) == FNPCDoorNeedsToExit {
			follower.Invisible = false
			if wm.TestPlayerAvatarFlags(PlayerAvatarFlagSurfing) {
				wm.FollowerNPC.SurfBlobActive = true
			}
			if wm.GetCurrentMapType() == constants.MapTypeUnderwater {
				wm.SetFollowerNPCSprite(FollowerNPCSpriteIndexUnderwater)
			}
			wm.ObjectEventTurn(follower, constants.DirSouth)
			wm.ObjectEventClearHeldMovement(follower)
			wm.ObjectEventSetHeldMovement(follower, constants.MovementActionWalkNormalDown)
			wm.SetFollowerNPCData(FNPCDataComeOutDoor, uint32(FNPCDoorNone))
			wm.FollowerNPCHandleSprite()
			return
		}

		follower.Invisible = false
		wm.MoveObjectEventToMapCoords(follower, player.CurrentCoords.X, player.CurrentCoords.Y)
		wm.ObjectEventTurn(follower, player.FacingDirection)
		if FollowerNPCSurfBlobState(wm.GetFollowerNPCData(FNPCDataSurfBlob)) == FNPCSurfBlobRecreate {
			wm.FollowerNPC.SurfBlobActive = true
		} else if wm.GetCurrentMapType() == constants.MapTypeUnderwater {
			wm.SetFollowerNPCSprite(FollowerNPCSpriteIndexUnderwater)
		}
	}

	dir := DetermineFollowerNPCDirection(player, follower)
	if dir == constants.DirNone {
		wm.ObjectEventClearHeldMovementIfFinished(follower)
		return
	}

	newState, ok := wm.DetermineFollowerNPCState(follower, action, dir)
	if !ok {
		wm.ObjectEventClearHeldMovementIfFinished(follower)
		return
	}

	sb := FollowerNPCSurfBlobState(wm.GetFollowerNPCData(FNPCDataSurfBlob))
	if sb == FNPCSurfBlobNew && isFollowerNPCStateMovement(action) {
		wm.SetFollowerNPCData(FNPCDataSurfBlob, uint32(FNPCSurfBlobRecreate))
		wm.SetFollowerNPCSprite(FollowerNPCSpriteIndexSurf)
		wm.FollowerNPC.SurfBlobActive = true
		wm.ObjectEventClearHeldMovement(follower)
		wm.ObjectEventSetHeldMovement(follower, GetJumpMovementAction(dir))
		return
	}
	if sb == FNPCSurfBlobDestroy {
		wm.SetFollowerNPCData(FNPCDataSurfBlob, uint32(FNPCSurfBlobNone))
		wm.FollowerNPC.SurfBlobActive = false
		wm.SetFollowerNPCSprite(FollowerNPCSpriteIndexNormal)
		wm.ObjectEventClearHeldMovement(follower)
		wm.ObjectEventSetHeldMovement(follower, GetJumpMovementAction(dir))
		return
	}

	wm.ObjectEventClearHeldMovementIfActive(follower)
	wm.ObjectEventSetHeldMovement(follower, newState)
	wm.FollowerNPC.Log = player.CurrentCoords
	wm.ObjectEventClearHeldMovementIfFinished(follower)
}

// FinishFollowerNPCAfterForcedMovement concluye la sincronización tras un movimiento forzado
// (PBH: Task_MoveNPCFollowerAfterForcedMovement).
func (wm *WorldMovement) FinishFollowerNPCAfterForcedMovement() {
	if !wm.PlayerHasFollowerNPC() {
		return
	}
	forced := FollowerNPCForcedMovementState(wm.GetFollowerNPCData(FNPCDataForcedMovement))
	id := wm.GetFollowerNPCObjectID()
	if int(id) >= ObjectEventsCount {
		wm.SetFollowerNPCData(FNPCDataForcedMovement, uint32(FNPCForcedNone))
		return
	}
	follower := &wm.ObjectEvents[id]
	player := wm.PlayerObjectEvent()

	switch forced {
	case FNPCForcedFollow:
		if player != nil {
			wm.MoveObjectEventToMapCoords(follower, player.CurrentCoords.X, player.CurrentCoords.Y)
		}
		follower.FacingDirectionLocked = false
		wm.HideNPCFollower()
		wm.SetFollowerNPCData(FNPCDataWarpEnd, uint32(FNPCWarpReappear))
		wm.SetFollowerNPCData(FNPCDataForcedMovement, uint32(FNPCForcedNone))
		wm.PlayerAvatar.PreventStep = false
	case FNPCForcedStay:
		wm.SetFollowerNPCData(FNPCDataForcedMovement, uint32(FNPCForcedNone))
		wm.SetFollowerNPCData(FNPCDataDelayedState, 0)
		wm.PlayerAvatar.PreventStep = false
	}
}
