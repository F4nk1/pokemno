// PBH Ref: include/global.fieldmap.h (parte entidades), include/field_player_avatar.h, include/bike.h, include/field_control_avatar.h, include/overworld.h, include/follower_npc.h
package movement

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/world/mapgrid"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

// Límites y constantes de entidades del overworld (PBH: global.fieldmap.h / global.h / overworld.h).
const (
	ObjectEventsCount               = 16
	ObjectEventTemplatesCount       = 64
	MaxFlashLevel                   = 9
	SkipObjectEventLoad       uint8 = 1
	MovementInvalid           uint8 = 0xFE
)

// Máscaras de botones GBA preservadas para las máquinas de estado de avatar y bici (PBH: include/gba/io_reg.h).
const (
	KeyA      uint16 = 1 << 0
	KeyB      uint16 = 1 << 1
	KeySelect uint16 = 1 << 2
	KeyStart  uint16 = 1 << 3
	KeyRight  uint16 = 1 << 4
	KeyLeft   uint16 = 1 << 5
	KeyUp     uint16 = 1 << 6
	KeyDown   uint16 = 1 << 7
	KeyR      uint16 = 1 << 8
	KeyL      uint16 = 1 << 9

	KeyDPad          uint16 = KeyRight | KeyLeft | KeyUp | KeyDown
	KeyABStartSelect uint16 = KeyA | KeyB | KeySelect | KeyStart
)

// Coords16 representa una coordenada de rejilla de 16 bits con signo (PBH: struct Coords16).
type Coords16 struct {
	X int16
	Y int16
}

// WarpData representa un destino o ubicación de teletransporte/mapa (PBH: struct WarpData).
type WarpData struct {
	MapGroup int8
	MapNum   int8
	WarpID   constants.WarpID
	X        int16
	Y        int16
}

// MapID construye el constants.MapID empaquetado de WarpData.
func (w WarpData) MapID() constants.MapID {
	return constants.MapID((uint16(uint8(w.MapGroup)) << 8) | uint16(uint8(w.MapNum)))
}

// DummyWarpData devuelve el centinela de warp no definido (PBH: sDummyWarpData).
func DummyWarpData() WarpData {
	return WarpData{
		MapGroup: int8(constants.MapGroup(constants.MapUndefined)),
		MapNum:   int8(constants.MapNum(constants.MapUndefined)),
		WarpID:   constants.WarpIDNone,
		X:        -1,
		Y:        -1,
	}
}

// IsDummyWarp indica si w equivale al warp centinela no definido (PBH: IsDummyWarp).
func IsDummyWarp(w WarpData) bool {
	return w.MapGroup == int8(constants.MapGroup(constants.MapUndefined)) &&
		w.MapNum == int8(constants.MapNum(constants.MapUndefined)) &&
		w.WarpID == constants.WarpIDNone &&
		w.X == -1 && w.Y == -1
}

// Collision identifica el resultado de colisión en el overworld (PBH: enum Collision en global.fieldmap.h).
type Collision uint8

const (
	CollisionNone Collision = iota
	CollisionOutsideRange
	CollisionImpassable
	CollisionElevationMismatch
	CollisionObjectEvent
	CollisionStopSurfing
	CollisionLedgeJump
	CollisionPushedBoulder
	CollisionRotatingGate
	CollisionWheelieHop
	CollisionIsolatedVerticalRail
	CollisionIsolatedHorizontalRail
	CollisionVerticalRail
	CollisionHorizontalRail
	CollisionStairWarp
	CollisionSidewaysStairsToRight
	CollisionSidewaysStairsToLeft
)

// PlayerAvatarState identifica el estado gráfico/lógico del avatar del jugador.
type PlayerAvatarState uint8

const (
	PlayerAvatarStateNormal PlayerAvatarState = iota
	PlayerAvatarStateMachBike
	PlayerAvatarStateAcroBike
	PlayerAvatarStateSurfing
	PlayerAvatarStateUnderwater
	PlayerAvatarStateFieldMove
	PlayerAvatarStateFishing
	PlayerAvatarStateWatering
	PlayerAvatarStateVsSeeker
)

// Máscaras de estado del avatar del jugador (PBH: PLAYER_AVATAR_FLAG_*).
const (
	PlayerAvatarFlagOnFoot       uint8 = 1 << 0
	PlayerAvatarFlagMachBike     uint8 = 1 << 1
	PlayerAvatarFlagAcroBike     uint8 = 1 << 2
	PlayerAvatarFlagSurfing      uint8 = 1 << 3
	PlayerAvatarFlagUnderwater   uint8 = 1 << 4
	PlayerAvatarFlagControllable uint8 = 1 << 5
	PlayerAvatarFlagForcedMove   uint8 = 1 << 6
	PlayerAvatarFlagDash         uint8 = 1 << 7

	PlayerAvatarFlagBike   uint8 = PlayerAvatarFlagMachBike | PlayerAvatarFlagAcroBike
	FollowerInvisibleFlags uint8 = PlayerAvatarFlagSurfing | PlayerAvatarFlagUnderwater | PlayerAvatarFlagBike | PlayerAvatarFlagForcedMove
)

// RunningState identifica la fase de movimiento del jugador (PBH: NOT_MOVING/TURN_DIRECTION/MOVING).
type RunningState uint8

const (
	NotMoving RunningState = iota
	TurnDirection
	Moving
)

// TileTransitionState identifica el estado de transición entre tiles del jugador (PBH: T_*).
type TileTransitionState uint8

const (
	TNotMoving TileTransitionState = iota
	TTileTransition
	TTileCenter
)

// PlayerSpeed identifica la velocidad lógica del jugador (PBH: enum PlayerSpeed).
type PlayerSpeed uint8

const (
	PlayerSpeedStanding PlayerSpeed = iota
	PlayerSpeedNormal
	PlayerSpeedFast
	PlayerSpeedFaster
	PlayerSpeedFastest
)

// MachTransition enumera las transiciones de Bici Carrera (PBH: enum MachTransition).
type MachTransition uint8

const (
	MachTransFaceDirection MachTransition = iota
	MachTransTurnDirection
	MachTransKeepMoving
	MachTransStartMoving
)

// AcroState enumera los estados de Bici Acrobática (PBH: enum AcroState).
type AcroState uint8

const (
	AcroStateNormal AcroState = iota
	AcroStateTurning
	AcroStateWheelieStanding
	AcroStateBunnyHop
	AcroStateWheelieMoving
	AcroStateSideJump
	AcroStateTurnJump
	AcroStateSlope
)

// AcroTransition enumera las transiciones de Bici Acrobática (PBH: enum AcroTransition).
type AcroTransition uint8

const (
	AcroTransFaceDirection AcroTransition = iota
	AcroTransTurnDirection
	AcroTransMoving
	AcroTransNormalToWheelie
	AcroTransWheelieToNormal
	AcroTransWheelieIdle
	AcroTransWheelieHoppingStanding
	AcroTransWheelieHoppingMoving
	AcroTransSideJump
	AcroTransTurnJump
	AcroTransWheelieMoving
	AcroTransWheelieRisingMoving
	AcroTransWheelieLoweringMoving
	AcroTransDownhill
	AcroTransUphill
)

// StandardBikeState / StandardBikeTransition para el modo bicicleta estándar (ambos flags activos).
type StandardBikeState uint8

const (
	BikeStateNormal StandardBikeState = iota
	BikeStateTurning
	BikeStateSlope
)

type StandardBikeTransition uint8

const (
	BikeTransFaceDirection StandardBikeTransition = iota
	BikeTransTurning
	BikeTransMove
	BikeTransDownhill
	BikeTransUphill
)

// SpinDirection clasifica la dirección de giro en el sitio para evolución de Milcery (PBH: enum SpinDirection).
type SpinDirection uint8

const (
	SpinDirectionNone SpinDirection = iota
	SpinDirectionClockwise
	SpinDirectionCounterClockwise
)

// SpinData rastrea los giros en el sitio del jugador (PBH: struct SpinData en src/field_player_avatar.c).
type SpinData struct {
	TriggerEvo      bool
	SpinDirection   SpinDirection
	SpinTimeout     uint8
	SpinHistory     [4]constants.Direction
	VBlanksSpinning uint16
}

// InitialPlayerAvatarState guarda estado/dirección iniciales antes de un warp (PBH: struct InitialPlayerAvatarState).
type InitialPlayerAvatarState struct {
	TransitionFlags uint8
	Direction       constants.Direction
}

// MapPosition agrupa coordenadas de rejilla (con padding MAP_OFFSET) y elevación (PBH: struct MapPosition).
type MapPosition struct {
	X         int16
	Y         int16
	Elevation uint8
}

// FieldInput representa las entradas procesadas del jugador en el overworld (PBH: struct FieldInput).
type FieldInput struct {
	PressedAButton             bool
	CheckStandardWildEncounter bool
	PressedStartButton         bool
	PressedSelectButton        bool
	HeldDirection              bool
	HeldDirection2             bool
	TookStep                   bool
	PressedBButton             bool
	PressedRButton             bool
	DPadDirection              constants.Direction
}

// ObjectEvent representa una entidad activa en la rejilla del overworld (PBH: struct ObjectEvent).
type ObjectEvent struct {
	Active                    bool
	SingleMovementActive      bool
	HeldMovementActive        bool
	HeldMovementFinished      bool
	Frozen                    bool
	FacingDirectionLocked     bool
	DisableAnim               bool
	EnableAnim                bool
	Inanimate                 bool
	Invisible                 bool
	OffScreen                 bool
	TrackedByCamera           bool
	IsPlayer                  bool
	HasReflection             bool
	InShortGrass              bool
	InShallowFlowingWater     bool
	InSandPile                bool
	InHotSprings              bool
	FixedPriority             bool
	Shiny                     bool
	JumpDone                  bool
	GraphicsID                constants.ObjEventGfx
	MovementType              constants.MovementType
	TrainerType               constants.TrainerType
	LocalID                   constants.LocalID
	MapNum                    uint8
	MapGroup                  uint8
	CurrentElevation          uint8
	PreviousElevation         uint8
	InitialCoords             Coords16
	CurrentCoords             Coords16
	PreviousCoords            Coords16
	FacingDirection           constants.Direction
	MovementDirection         constants.Direction
	RangeX                    uint8
	RangeY                    uint8
	MovementActionID          constants.MovementAction
	TrainerRangeOrBerryTreeID uint8
	CurrentMetatileBehavior   constants.MetatileBehavior
	PreviousMetatileBehavior  constants.MetatileBehavior
	PreviousMovementDirection constants.Direction
	DirectionOverwrite        constants.Direction
	DirectionSequenceIndex    uint8
	PlayerCopyableMovement    constants.CopyMovement
	ActionTimer               uint8
	ScriptID                  string
	FlagID                    constants.FlagID
}

// ObjectEventTemplateRuntime almacena la copia mutable de una plantilla de NPC del mapa actual
// (PBH: gSaveBlock1Ptr->objectEventTemplates[OBJECT_EVENT_TEMPLATES_COUNT]).
type ObjectEventTemplateRuntime struct {
	LocalID                   constants.LocalID
	GraphicsID                constants.ObjEventGfx
	X                         int16
	Y                         int16
	Elevation                 uint8
	MovementType              constants.MovementType
	MovementRangeX            uint8
	MovementRangeY            uint8
	TrainerType               constants.TrainerType
	TrainerRangeOrBerryTreeID uint8
	ScriptID                  string
	FlagID                    constants.FlagID
	Active                    bool
}

// PlayerAvatar almacena el estado de control y bicicleta del jugador (PBH: struct PlayerAvatar).
type PlayerAvatar struct {
	Flags                     uint8
	TransitionFlags           uint8
	RunningState              RunningState
	Creeping                  bool
	TileTransitionState       TileTransitionState
	ObjectEventID             uint8
	PreventStep               bool
	Gender                    constants.TrainerGender
	AcroBikeState             AcroState
	NewDirBackup              constants.Direction
	BikeFrameCounter          uint8
	BikeSpeed                 PlayerSpeed
	DirectionHistory          uint32
	ABStartSelectHistory      uint32
	DirTimerHistory           [8]uint8
	ABStartSelectTimerHistory [8]uint8
	LastSpinTile              constants.MetatileBehavior
	SpinStartFacingDir        constants.Direction
}

// MovementEventKind clasifica los eventos emitidos por la simulación de movimiento al servidor/cliente.
type MovementEventKind uint8

const (
	MovementEventNone MovementEventKind = iota
	MovementEventScriptTriggered
	MovementEventWarpTriggered
	MovementEventDoorWarp
	MovementEventDiveWarp
	MovementEventStairWarp
	MovementEventBoulderPushed
	MovementEventRotatingGateTurned
	MovementEventBump
	MovementEventSpinEvolutionReady
	MovementEventStartMenu
	MovementEventKeyItemUse
	MovementEventDexNavSearch
)

// MovementEvent describe un efecto de alto nivel producido por una acción de movimiento.
type MovementEvent struct {
	Kind      MovementEventKind
	ScriptID  string
	Warp      WarpData
	Direction constants.Direction
	X         int16
	Y         int16
	Detail    uint16
}

// WorldMovement coordina todo el subsistema de movimiento, avatar, NPCs, bici, seguidores y puzzles
// sin globales mutables (PBH: gObjectEvents, gPlayerAvatar, gSaveBlock1Ptr->location/warps/templates).
type WorldMovement struct {
	MapView        *mapgrid.MapView
	World          *state.WorldState
	OwCfg          config.OverworldConfig
	FollowerNPCCfg config.FollowerNPCConfig

	ObjectEvents        [ObjectEventsCount]ObjectEvent
	Templates           [ObjectEventTemplatesCount]ObjectEventTemplateRuntime
	TemplateCount       int
	SelectedObjectEvent uint8

	PlayerAvatar       PlayerAvatar
	SpinData           SpinData
	InitialAvatarState InitialPlayerAvatarState

	Location         WarpData
	LastUsedWarp     WarpData
	WarpDestination  WarpData
	DynamicWarp      WarpData
	EscapeWarp       WarpData
	LastHealLocation WarpData
	ContinueGameWarp WarpData
	FixedDiveWarp    WarpData
	FixedHoleWarp    WarpData

	FlashLevel          uint8
	ObjectEventLoadFlag uint8
	LastMapSectionID    constants.MapSection
	SavedMusic          uint16
	CurrentMusic        uint16
	MsgIsSignPost       bool
	FieldMoveFlags      uint32 // bitmask de FIELD_MOVE_* desbloqueados (para Surf/Waterfall/Dive)

	BikeCyclingChallenge       bool
	BikeCollisions             uint8
	WildEncounterImmunitySteps uint8
	PrevMetatileBehavior       constants.MetatileBehavior
	FollowerSteps              uint16
	InUnionRoom                bool

	FollowerNPC  FollowerNPCState
	SavedParty   []entity.Pokemon
	PartnerParty []entity.Pokemon

	ScriptMovement ScriptMovementRunner
	ObjectLock     ObjectLockState
	RotatingGate   RotatingGateState
	RotatingTile   RotatingTilePuzzleState

	PendingEvents    []MovementEvent
	StepHooks        state.StepHooks
	InteractionHooks state.InteractionHooks
}

// NewWorldMovement crea un WorldMovement inicializado y conectado a MapView y WorldState.
func NewWorldMovement(mv *mapgrid.MapView, ws *state.WorldState, owCfg config.OverworldConfig) *WorldMovement {
	wm := &WorldMovement{
		MapView:          mv,
		World:            ws,
		OwCfg:            owCfg,
		FollowerNPCCfg:   config.DefaultFollowerNPCConfig(),
		Location:         DummyWarpData(),
		LastUsedWarp:     DummyWarpData(),
		WarpDestination:  DummyWarpData(),
		DynamicWarp:      DummyWarpData(),
		EscapeWarp:       DummyWarpData(),
		LastHealLocation: DummyWarpData(),
		ContinueGameWarp: DummyWarpData(),
		FixedDiveWarp:    DummyWarpData(),
		FixedHoleWarp:    DummyWarpData(),
	}
	wm.ResetInitialPlayerAvatarState()
	wm.ScriptMovement.Reset()
	return wm
}

func (wm *WorldMovement) emitEvent(ev MovementEvent) {
	wm.PendingEvents = append(wm.PendingEvents, ev)
}

func (wm *WorldMovement) mapBehaviorAt(x, y int16) constants.MetatileBehavior {
	if wm.MapView == nil {
		return constants.MBNormal
	}
	return wm.MapView.GetMetatileBehaviorAt(int(x), int(y))
}

// DrainEvents devuelve y limpia los eventos de movimiento acumulados.
func (wm *WorldMovement) DrainEvents() []MovementEvent {
	if len(wm.PendingEvents) == 0 {
		return nil
	}
	out := make([]MovementEvent, len(wm.PendingEvents))
	copy(out, wm.PendingEvents)
	wm.PendingEvents = wm.PendingEvents[:0]
	return out
}
