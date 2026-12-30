// PBH Ref: src/script.c, include/script.h
// --- cuidado revisar por ser implementacion de IA
package scriptvm

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/F4nk1/pokemno/backend/internal/battle/setup"
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/mathutil"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/economy/bag"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/breeding"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/mon/pokedex"
	"github.com/F4nk1/pokemno/backend/internal/mon/storage"
	"github.com/F4nk1/pokemno/backend/internal/world/clock"
	"github.com/F4nk1/pokemno/backend/internal/world/encounter"
	"github.com/F4nk1/pokemno/backend/internal/world/farming"
	"github.com/F4nk1/pokemno/backend/internal/world/fieldops"
	"github.com/F4nk1/pokemno/backend/internal/world/movement"
	"github.com/F4nk1/pokemno/backend/internal/world/secretbase"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

const (
	// ScriptStackMaxDepth es el tamaño de la pila de llamadas (PBH: stack[20]).
	ScriptStackMaxDepth = 20
	// RamScriptMagic es el byte mágico de validación de RAM scripts (PBH: RAM_SCRIPT_MAGIC = 51).
	RamScriptMagic uint8 = 51
	// RamScriptMaxBytes es la capacidad máxima del buffer de RAM script (PBH: 995 bytes en SaveBlock1).
	RamScriptMaxBytes = 995
	// DefaultMaxStepsPerRun evita bucles infinitos accidentales en tests/servidor.
	DefaultMaxStepsPerRun = 200000
)

// ScriptMode replica los modos de ejecución de ScriptContext (PBH: SCRIPT_MODE_*).
type ScriptMode uint8

const (
	ScriptModeStopped ScriptMode = iota
	ScriptModeBytecode
	ScriptModeNative
)

// ContextStatus replica CONTEXT_RUNNING / CONTEXT_WAITING / CONTEXT_SHUTDOWN.
type ContextStatus uint8

const (
	ContextShutdown ContextStatus = iota
	ContextRunning
	ContextWaiting
)

// ScriptEffectMask replica las banderas SCREFF_* de análisis de efectos (PBH: include/script.h).
type ScriptEffectMask uint32

const (
	ScreffSave          ScriptEffectMask = 1 << 0
	ScreffHardware      ScriptEffectMask = 1 << 1
	ScreffTrainerBattle ScriptEffectMask = 1 << 2
	ScreffAny           ScriptEffectMask = ScreffSave | ScreffHardware | ScreffTrainerBattle
	ScreffV1            ScriptEffectMask = 0xFFFFFFF8
)

// WaitReason indica por qué la VM se suspendió esperando entrada o confirmación del cliente/mundo.
type WaitReason uint8

const (
	WaitNone WaitReason = iota
	WaitMessage
	WaitButtonPress
	WaitYesNo
	WaitMultichoice
	WaitMovement
	WaitDelay
	WaitSE
	WaitFanfare
	WaitMonCry
	WaitFieldEffect
	WaitDoorAnim
	WaitWarp
	WaitBattle
	WaitShop
	WaitState
	WaitChooseMon
)

// ScriptEventKind clasifica cada evento de salida emitido hacia el cliente Godot.
type ScriptEventKind uint8

const (
	EventMessage ScriptEventKind = iota + 1
	EventMessageAutoscroll
	EventMessageInstant
	EventCloseMessage
	EventBrailleMessage
	EventCloseBraille
	EventYesNo
	EventMultichoice
	EventShowMonPic
	EventHideMonPic
	EventPlaySE
	EventPlayFanfare
	EventPlayBGM
	EventSaveBGM
	EventFadeBGM
	EventFadeScreen
	EventPlayMonCry
	EventShowMoneyBox
	EventHideMoneyBox
	EventUpdateMoneyBox
	EventShowCoinsBox
	EventHideCoinsBox
	EventUpdateCoinsBox
	EventOpenDoor
	EventCloseDoor
	EventFieldEffect
	EventWarp
	EventStartBattle
	EventOpenPokemart
	EventShowContestPainting
	EventPokenavCall
	EventSetSpeaker
	EventShowItemDesc
	EventHideItemDesc
	EventApplyMovement
	EventDrawBox
	EventEraseBox
	EventTextColor
	EventAnimateFlash
)

// ScriptOutputEvent describe un evento visual, sonoro o interactivo emitido por un opcode.
type ScriptOutputEvent struct {
	Kind        ScriptEventKind
	Text        string
	TextPtr     uint32
	ID          uint16
	Aux         uint16
	X           int16
	Y           int16
	Flags       uint32
	Choices     []DynamicMultichoiceItem
	Items       []constants.Item
	Decorations []constants.DecorationID
	Movements   []constants.MovementAction
}

// PendingPrompt describe el prompt activo que espera Resume(input).
type PendingPrompt struct {
	Reason        WaitReason
	IgnoreBPress  bool
	DefaultChoice uint16
	Choices       []DynamicMultichoiceItem
	IsGrid        bool
	Columns       uint8
	IsLilycoveSS  bool
	IsSeagallop   bool
	IsElevator    bool
	MultichoiceID constants.MultichoiceID
}

// ResumeInput entrega la respuesta del jugador o subsistema externo para reanudar una VM suspendida.
type ResumeInput struct {
	Choice        uint16
	Cancel        bool
	BattleOutcome uint8
	PartySlot     uint8
	Done          bool
}

// BattleRequest describe un combate disparado por un script (trainerbattle / dowildbattle).
type BattleRequest struct {
	IsTrainer       bool
	IsDouble        bool
	IsRematch       bool
	Mode            uint8
	OpponentA       constants.TrainerID
	OpponentB       constants.TrainerID
	LocalIDA        constants.LocalID
	LocalIDB        constants.LocalID
	IntroTextA      string
	DefeatTextA     string
	RetAddrA        uint32
	IntroTextB      string
	DefeatTextB     string
	RetAddrB        uint32
	VictoryText     string
	CannotBattleTxt string
	RivalFlags      uint8
	PlayMusicA      bool
	PlayMusicB      bool
}

// CompiledMapScript2 replica una entrada map_script_2 (var, compare, scriptPtr).
type CompiledMapScript2 struct {
	VarID   uint16 `json:"var_id"`
	Compare uint16 `json:"compare"`
	Script  uint32 `json:"script"`
}

// CompiledMapScripts agrupa los hooks de mapa compilados desde *_MapScripts.
type CompiledMapScripts struct {
	OnLoad          uint32               `json:"on_load,omitempty"`
	OnTransition    uint32               `json:"on_transition,omitempty"`
	OnResume        uint32               `json:"on_resume,omitempty"`
	OnReturnToField uint32               `json:"on_return_to_field,omitempty"`
	OnDiveWarp      uint32               `json:"on_dive_warp,omitempty"`
	OnFrame         []CompiledMapScript2 `json:"on_frame,omitempty"`
	OnWarpInto      []CompiledMapScript2 `json:"on_warp_into,omitempty"`
}

// ScriptBundle contiene el bytecode, etiquetas, tablas de mapa y textos compilados por tools/pbh-overworld-scripts.
type ScriptBundle struct {
	FormatVersion          int                           `json:"format_version"`
	BytecodeB64            string                        `json:"bytecode_b64"`
	BytecodeLen            int                           `json:"bytecode_len"`
	BytecodeSHA256         string                        `json:"bytecode_sha256"`
	StdScripts             []uint32                      `json:"std_scripts"`
	Labels                 map[string]uint32             `json:"labels"`
	MapScripts             map[string]CompiledMapScripts `json:"map_scripts"`
	SpecialNames           []string                      `json:"special_names"`
	SpecialRequestsEffects []bool                        `json:"special_requests_effects"`
	NativeNames            []string                      `json:"native_names"`

	Bytecode []byte   `json:"-"`
	Strings  []string `json:"-"`
}

type stringsFile struct {
	FormatVersion int               `json:"format_version"`
	Strings       []string          `json:"strings"`
	Labels        map[string]uint32 `json:"labels"`
}

// LoadScriptBundle carga overworld_scripts.json y strings.json desde dir.
func LoadScriptBundle(dir string) (*ScriptBundle, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "overworld_scripts.json"))
	if err != nil {
		return nil, err
	}
	var b ScriptBundle
	if err := json.Unmarshal(raw, &b); err != nil {
		return nil, err
	}
	bc, err := base64.StdEncoding.DecodeString(b.BytecodeB64)
	if err != nil {
		return nil, fmt.Errorf("decodificando bytecode_b64: %w", err)
	}
	b.Bytecode = bc

	sRaw, err := os.ReadFile(filepath.Join(dir, "strings.json"))
	if err != nil {
		return nil, err
	}
	var sf stringsFile
	if err := json.Unmarshal(sRaw, &sf); err != nil {
		return nil, err
	}
	b.Strings = sf.Strings
	return &b, nil
}

// NewSyntheticScriptBundle construye un ScriptBundle mínimo en memoria para pruebas unitarias.
func NewSyntheticScriptBundle(bytecode []byte, labels map[string]uint32, stringsList []string) *ScriptBundle {
	if labels == nil {
		labels = make(map[string]uint32)
	}
	if len(stringsList) == 0 {
		stringsList = []string{""}
	}
	return &ScriptBundle{
		FormatVersion: 1,
		Bytecode:      bytecode,
		BytecodeLen:   len(bytecode),
		Labels:        labels,
		MapScripts:    make(map[string]CompiledMapScripts),
		Strings:       stringsList,
	}
}

// Label devuelve el puntero etiquetado de la etiqueta name.
func (b *ScriptBundle) Label(name string) (uint32, bool) {
	if b == nil || b.Labels == nil {
		return PtrNull, false
	}
	ptr, ok := b.Labels[name]
	return ptr, ok
}

// String resuelve un puntero etiquetado PtrTagString a su cadena de texto.
func (b *ScriptBundle) String(ptr uint32) string {
	if b == nil || (ptr&PtrTagMask) != PtrTagString {
		return ""
	}
	idx := int(ptr & PtrPayloadMask)
	if idx < 0 || idx >= len(b.Strings) {
		return ""
	}
	return b.Strings[idx]
}

// ReadMovementList lee la secuencia de acciones de movimiento terminada en MovementActionStepEnd (0xFE).
func (b *ScriptBundle) ReadMovementList(ptr uint32) []constants.MovementAction {
	if b == nil || (ptr&PtrTagMask) != PtrTagBytecode {
		return nil
	}
	off := int(ptr & PtrPayloadMask)
	var out []constants.MovementAction
	for off < len(b.Bytecode) {
		act := constants.MovementAction(b.Bytecode[off])
		off++
		out = append(out, act)
		if act == constants.MovementActionStepEnd {
			break
		}
		if len(out) > 512 {
			break
		}
	}
	return out
}

// ReadU16List lee una lista terminada en 0 de valores uint16 (p. ej. listas de Poké Mart o decoraciones).
func (b *ScriptBundle) ReadU16List(ptr uint32) []uint16 {
	if b == nil || (ptr&PtrTagMask) != PtrTagBytecode {
		return nil
	}
	off := int(ptr & PtrPayloadMask)
	var out []uint16
	for off+2 <= len(b.Bytecode) {
		v := binary.LittleEndian.Uint16(b.Bytecode[off : off+2])
		off += 2
		if v == 0 {
			break
		}
		out = append(out, v)
		if len(out) > 256 {
			break
		}
	}
	return out
}

// RamScriptData replica struct RamScriptData (PBH: include/global.h).
type RamScriptData struct {
	Magic    uint8
	MapGroup uint8
	MapNum   uint8
	LocalID  uint8
	Script   [RamScriptMaxBytes]byte
}

// RamScript replica struct RamScript con checksum CRC-16 (PBH: src/script.c:371-474).
type RamScript struct {
	Checksum uint32
	Data     RamScriptData
}

// CalculateChecksum calcula el CRC-16 del bloque RamScriptData (PBH: CalculateRamScriptChecksum).
func (rs *RamScript) CalculateChecksum() uint32 {
	if rs == nil {
		return 0
	}
	buf := make([]byte, 4+RamScriptMaxBytes)
	buf[0] = rs.Data.Magic
	buf[1] = rs.Data.MapGroup
	buf[2] = rs.Data.MapNum
	buf[3] = rs.Data.LocalID
	copy(buf[4:], rs.Data.Script[:])
	return uint32(mathutil.CalcCRC16WithTable(buf))
}

// Clear limpia el RAM script y su checksum (PBH: ClearRamScript).
func (rs *RamScript) Clear() {
	if rs == nil {
		return
	}
	*rs = RamScript{}
}

// Init carga un RAM script para (mapGroup, mapNum, localID) y calcula su checksum (PBH: InitRamScript).
func (rs *RamScript) Init(script []byte, mapGroup, mapNum, localID uint8) bool {
	if rs == nil || len(script) > RamScriptMaxBytes {
		return false
	}
	rs.Clear()
	rs.Data.Magic = RamScriptMagic
	rs.Data.MapGroup = mapGroup
	rs.Data.MapNum = mapNum
	rs.Data.LocalID = localID
	copy(rs.Data.Script[:], script)
	rs.Checksum = rs.CalculateChecksum()
	return true
}

// InitNoObjectEvent inicializa un RAM script asociado a MAP_UNDEFINED y LOCALID_PLAYER
// (PBH: InitRamScript_NoObjectEvent).
func (rs *RamScript) InitNoObjectEvent(script []byte) bool {
	if len(script) > RamScriptMaxBytes {
		script = script[:RamScriptMaxBytes]
	}
	return rs.Init(
		script,
		constants.MapGroup(constants.MapUndefined),
		constants.MapNum(constants.MapUndefined),
		uint8(constants.LocalIDPlayer),
	)
}

// ValidateSaved valida integridad y checksum de un RAM script guardado sin objeto (PBH: ValidateSavedRamScript).
func (rs *RamScript) ValidateSaved() bool {
	if rs == nil {
		return false
	}
	if rs.Data.Magic != RamScriptMagic ||
		rs.Data.MapGroup != constants.MapGroup(constants.MapUndefined) ||
		rs.Data.MapNum != constants.MapNum(constants.MapUndefined) ||
		rs.Data.LocalID != uint8(constants.LocalIDPlayer) {
		return false
	}
	return rs.CalculateChecksum() == rs.Checksum
}

// MatchesAndValid comprueba si el RAM script aplica a (mapGroup, mapNum, localID) y su checksum es válido
// (PBH: GetRamScript).
func (rs *RamScript) MatchesAndValid(mapGroup, mapNum, localID uint8) bool {
	if rs == nil || rs.Data.Magic != RamScriptMagic {
		return false
	}
	if rs.Data.MapGroup != mapGroup || rs.Data.MapNum != mapNum || rs.Data.LocalID != localID {
		return false
	}
	if rs.CalculateChecksum() != rs.Checksum {
		rs.Clear()
		return false
	}
	return true
}

// ScriptEnv agrupa todas las referencias a los subsistemas del mundo/juego sin globales mutables.
type ScriptEnv struct {
	Bundle      *ScriptBundle
	World       *state.WorldState
	Movement    *movement.WorldMovement
	Clock       *clock.ClockState
	Farming     *farming.BerryFarmState
	Apricorns   *farming.ApricornFarmState
	SecretBases *secretbase.SecretBaseManager
	Wild        *encounter.WildEncounterEngine
	Roamers     *encounter.RoamerManager
	Safari      *encounter.SafariZoneState
	DexNav      *encounter.DexNavState
	Dowse       *encounter.ORASDowsingState
	FieldTasks  *fieldops.FieldTasksRunner
	TrainerSee  *fieldops.TrainerSightState
	Rematches   *setup.RematchState
	Bag         *bag.Bag
	BagCtx      bag.BagContext
	Money       uint32
	Coins       uint16
	Party       *storage.Party
	Storage     *storage.PokemonStorage
	Pokedex     *pokedex.State
	Daycare     *breeding.DayCare
	Snapshot    *catalog.CatalogSnapshot

	OwCfg      config.OverworldConfig
	BattleCfg  config.BattleConfig
	ItemCfg    config.ItemConfig
	PokemonCfg config.PokemonConfig
	CapsCfg    config.CapsConfig
	RNG        *rng.RNG

	Profile  state.PlayerProfilePort
	Frontier state.FrontierWorldPort
	Contest  state.ContestWorldPort
	TV       state.TVSocialPort
	Registry *HandlerRegistry
	Menus    ScriptMenuState
	Ram      RamScript

	// Buffers y estado auxiliar de scripts (PBH: gStringVar1..3, gEnemyParty, gFieldEffectArguments, etc.)
	StringVars             [3]string
	EnemyParty             [constants.PartySize]entity.Pokemon
	SelectedOrderFromParty [6]uint8
	SavedPlayerParty       [constants.PartySize]entity.Pokemon
	SavedPlayerPartyCount  uint8
	HasSavedParty          bool
	MysteryEventStatus     uint8
	FieldEffectArgs        [8]uint32
	MoveRelearnerState     uint8
	TMRelearnerActive      bool
	DynamicAIFunc          uint32
	DynamicAISwitchFunc    uint32
	LastBattleRequest      *BattleRequest
	PendingPostBattleAddr  uint32
	PendingBeatenText      string
	PendingTrainerID       constants.TrainerID
	SavedBGM               uint16
	CurrentBGM             uint16
	ActiveTextColor        uint8
	TotemBoosts            [constants.PartySize][constants.NumBattleStats]int8
	StartingStatus         uint16
	CyclingRoadStartTicks  uint32
	CyclingRoadCollisions  uint8
	DeoxysRockStepCount    uint8
	DeoxysRockLevel        uint8
	CurrentMapLayoutIndex  uint16

	// Hooks opcionales hacia sistemas externos (combate, guardado, M7/P09)
	OnBattleRequest  func(req BattleRequest)
	OnSaveGame       func() bool
	OnPokeNewsActive func(newsType uint8) bool
}

// CreateContext construye entity.CreateContext desde ScriptEnv para creación de Pokémon/huevos.
func (e *ScriptEnv) CreateContext() entity.CreateContext {
	ctx := entity.CreateContext{
		GameLanguage: constants.LanguageSpanish,
		GameVersion:  constants.VersionEmerald,
		PokemonCfg:   e.PokemonCfg,
		BattleCfg:    e.BattleCfg,
	}
	if e.Profile != nil {
		ctx.PlayerOTID = e.Profile.TrainerID()
		ctx.PlayerName = e.Profile.PlayerName()
		if e.Profile.PlayerGender() == constants.TrainerGenderFemale {
			ctx.PlayerGender = constants.Female
		} else {
			ctx.PlayerGender = constants.Male
		}
		ctx.MetLocation = uint8(e.Profile.CurrentMapSec())
	}
	if e.Bag != nil && e.Bag.CheckHasItem(constants.ItemShinyCharm, 1, e.BagCtx) {
		ctx.HasShinyCharm = true
	}
	return ctx
}

// ScriptContext replica struct ScriptContext de include/script.h con estado de suspensión limpia.
type ScriptContext struct {
	Env *ScriptEnv

	StackDepth           uint8
	Mode                 ScriptMode
	Status               ContextStatus
	ComparisonResult     uint8
	BreakOnTrainerBattle bool
	WaitAfterCallNative  bool
	NativeFunc           func(ctx *ScriptContext) bool

	ScriptPtr        uint32
	Stack            [ScriptStackMaxDepth]uint32
	Data             [4]uint32
	VirtualBase      uint32
	RamScriptRetAddr uint32
	ActiveRamScript  []byte
	RamOffset        int

	Wait                WaitReason
	DelayFrames         uint16
	PendingPrompt       *PendingPrompt
	Events              []ScriptOutputEvent
	FieldControlsLocked bool
	MsgIsSignPost       bool
	MsgBoxIsCancelable  bool
	MovingNPCID         uint16
	StepLimit           int

	// Análisis de efectos (sustituye setjmp/longjmp + gScriptEffectContext global de GBA)
	analyzingEffects bool
	effectBreakOn    ScriptEffectMask
	effectTriggered  bool
	effectNextCmd    uint32
}

// NewScriptContext crea un nuevo ScriptContext asociado a env.
func NewScriptContext(env *ScriptEnv) *ScriptContext {
	return &ScriptContext{
		Env:       env,
		StepLimit: DefaultMaxStepsPerRun,
	}
}

// Init reinicia el ScriptContext (PBH: InitScriptContext).
func (ctx *ScriptContext) Init() {
	ctx.Mode = ScriptModeStopped
	ctx.Status = ContextShutdown
	ctx.ScriptPtr = PtrNull
	ctx.StackDepth = 0
	ctx.NativeFunc = nil
	ctx.Data = [4]uint32{}
	ctx.Stack = [ScriptStackMaxDepth]uint32{}
	ctx.BreakOnTrainerBattle = false
	ctx.WaitAfterCallNative = false
	ctx.Wait = WaitNone
	ctx.DelayFrames = 0
	ctx.PendingPrompt = nil
	ctx.ActiveRamScript = nil
	ctx.RamOffset = 0
	ctx.RamScriptRetAddr = PtrNull
	if ctx.StepLimit <= 0 {
		ctx.StepLimit = DefaultMaxStepsPerRun
	}
}

// SetupBytecodeScript prepara un puntero de bytecode y activa el contexto (PBH: ScriptContext_SetupScript).
func (ctx *ScriptContext) SetupBytecodeScript(ptr uint32) bool {
	ctx.Init()
	if (ptr & PtrTagMask) != PtrTagBytecode {
		return false
	}
	ctx.ScriptPtr = ptr
	ctx.Mode = ScriptModeBytecode
	ctx.Status = ContextRunning
	ctx.LockPlayerFieldControls()
	if ctx.Env != nil && ctx.Env.OwCfg.FollowersScriptMovement && ctx.Env.World != nil {
		ctx.Env.World.FlagSet(constants.FlagSafeFollowerMovement)
	}
	return true
}

// SetupLabel busca la etiqueta en el ScriptBundle y la prepara para ejecución.
func (ctx *ScriptContext) SetupLabel(label string) bool {
	if ctx.Env == nil || ctx.Env.Bundle == nil {
		return false
	}
	ptr, ok := ctx.Env.Bundle.Label(label)
	if !ok {
		return false
	}
	return ctx.SetupBytecodeScript(ptr)
}

// SetupRamScript inicia la ejecución de un RAM script crudo en memoria.
func (ctx *ScriptContext) SetupRamScript(script []byte, retAddr uint32) {
	ctx.Init()
	ctx.ActiveRamScript = append([]byte(nil), script...)
	ctx.RamOffset = 0
	ctx.RamScriptRetAddr = retAddr
	ctx.Mode = ScriptModeBytecode
	ctx.Status = ContextRunning
	ctx.LockPlayerFieldControls()
}

// SetupNativeScript cambia el modo a ejecución nativa hasta que fn devuelva true (PBH: SetupNativeScript).
func (ctx *ScriptContext) SetupNativeScript(fn func(*ScriptContext) bool) {
	ctx.Mode = ScriptModeNative
	ctx.NativeFunc = fn
}

// StopScript detiene por completo el script actual (PBH: StopScript).
func (ctx *ScriptContext) StopScript() {
	ctx.Mode = ScriptModeStopped
	ctx.ScriptPtr = PtrNull
	ctx.ActiveRamScript = nil
}

// Pause pone el contexto en espera (PBH: ScriptContext_Stop).
func (ctx *ScriptContext) Pause(reason WaitReason) {
	ctx.Status = ContextWaiting
	ctx.Wait = reason
}

// Enable reanuda el contexto (PBH: ScriptContext_Enable).
func (ctx *ScriptContext) Enable() {
	ctx.Status = ContextRunning
	ctx.Wait = WaitNone
	ctx.LockPlayerFieldControls()
}

// LockPlayerFieldControls bloquea controles de campo y termina búsqueda DexNav (PBH: LockPlayerFieldControls).
func (ctx *ScriptContext) LockPlayerFieldControls() {
	ctx.FieldControlsLocked = true
	if ctx.Env != nil && ctx.Env.DexNav != nil {
		ctx.Env.DexNav.EndDexNavSearch(ctx.Env.World)
	}
}

// UnlockPlayerFieldControls desbloquea los controles de campo (PBH: UnlockPlayerFieldControls).
func (ctx *ScriptContext) UnlockPlayerFieldControls() {
	ctx.FieldControlsLocked = false
}

// DrainEvents devuelve y limpia los eventos de salida acumulados desde la última consulta.
func (ctx *ScriptContext) DrainEvents() []ScriptOutputEvent {
	out := ctx.Events
	ctx.Events = nil
	return out
}

func (ctx *ScriptContext) emit(ev ScriptOutputEvent) {
	ctx.Events = append(ctx.Events, ev)
}

// --- Lectura de bytecode y pila ---

func (ctx *ScriptContext) currentBytecode() ([]byte, int, bool) {
	if ctx.ActiveRamScript != nil {
		if ctx.RamOffset < 0 || ctx.RamOffset >= len(ctx.ActiveRamScript) {
			return nil, 0, false
		}
		return ctx.ActiveRamScript, ctx.RamOffset, true
	}
	if ctx.Env == nil || ctx.Env.Bundle == nil || (ctx.ScriptPtr&PtrTagMask) != PtrTagBytecode {
		return nil, 0, false
	}
	off := int(ctx.ScriptPtr & PtrPayloadMask)
	if off <= 0 || off >= len(ctx.Env.Bundle.Bytecode) {
		return nil, 0, false
	}
	return ctx.Env.Bundle.Bytecode, off, true
}

func (ctx *ScriptContext) advance(n int) {
	if ctx.ActiveRamScript != nil {
		ctx.RamOffset += n
		return
	}
	off := (ctx.ScriptPtr & PtrPayloadMask) + uint32(n)
	ctx.ScriptPtr = PtrTagBytecode | off
}

// ScriptReadByte lee 1 byte y avanza el puntero (PBH: ScriptReadByte).
func (ctx *ScriptContext) ScriptReadByte() uint8 {
	buf, off, ok := ctx.currentBytecode()
	if !ok || off >= len(buf) {
		return 0
	}
	v := buf[off]
	ctx.advance(1)
	return v
}

// ScriptReadHalfword lee uint16 little-endian y avanza 2 bytes (PBH: ScriptReadHalfword).
func (ctx *ScriptContext) ScriptReadHalfword() uint16 {
	buf, off, ok := ctx.currentBytecode()
	if !ok || off+2 > len(buf) {
		return 0
	}
	v := binary.LittleEndian.Uint16(buf[off : off+2])
	ctx.advance(2)
	return v
}

// ScriptPeekHalfword lee uint16 little-endian sin avanzar (PBH: ScriptPeekHalfword).
func (ctx *ScriptContext) ScriptPeekHalfword() uint16 {
	buf, off, ok := ctx.currentBytecode()
	if !ok || off+2 > len(buf) {
		return 0
	}
	return binary.LittleEndian.Uint16(buf[off : off+2])
}

// ScriptReadWord lee uint32 little-endian y avanza 4 bytes (PBH: ScriptReadWord).
func (ctx *ScriptContext) ScriptReadWord() uint32 {
	buf, off, ok := ctx.currentBytecode()
	if !ok || off+4 > len(buf) {
		return 0
	}
	v := binary.LittleEndian.Uint32(buf[off : off+4])
	ctx.advance(4)
	return v
}

// ScriptPeekWord lee uint32 little-endian sin avanzar (PBH: ScriptPeekWord).
func (ctx *ScriptContext) ScriptPeekWord() uint32 {
	buf, off, ok := ctx.currentBytecode()
	if !ok || off+4 > len(buf) {
		return 0
	}
	return binary.LittleEndian.Uint32(buf[off : off+4])
}

// ScriptJump salta al puntero destino (PBH: ScriptJump).
func (ctx *ScriptContext) ScriptJump(ptr uint32) {
	ctx.ActiveRamScript = nil
	ctx.ScriptPtr = ptr
}

// ScriptCall apila el puntero actual y salta a ptr (PBH: ScriptCall).
func (ctx *ScriptContext) ScriptCall(ptr uint32) bool {
	if int(ctx.StackDepth)+1 >= ScriptStackMaxDepth {
		return false
	}
	ctx.Stack[ctx.StackDepth] = ctx.ScriptPtr
	ctx.StackDepth++
	ctx.ScriptPtr = ptr
	return true
}

// ScriptReturn desapila la dirección de retorno (PBH: ScriptReturn).
func (ctx *ScriptContext) ScriptReturn() {
	if ctx.StackDepth == 0 {
		ctx.ScriptPtr = PtrNull
		return
	}
	ctx.StackDepth--
	ctx.ScriptPtr = ctx.Stack[ctx.StackDepth]
}

// --- Análisis de efectos (sustituye setjmp/longjmp + ROM mirror de GBA) ---

// RequestEffects marca un efecto durante el análisis (PBH: Script_RequestEffects).
func (ctx *ScriptContext) RequestEffects(effects ScriptEffectMask) bool {
	if !ctx.analyzingEffects {
		return false
	}
	if (ctx.effectBreakOn & (effects & ScreffAny)) != 0 {
		ctx.effectTriggered = true
		return true
	}
	return false
}

// RequestWriteVar marca escritura sobre una variable persistente (PBH: Script_RequestWriteVar).
func (ctx *ScriptContext) RequestWriteVar(varID constants.VarID) bool {
	if !ctx.analyzingEffects || varID == 0 {
		return false
	}
	if varID >= constants.SpecialVarsStart && varID <= constants.SpecialVarsEnd {
		return false
	}
	return ctx.RequestEffects(ScreffV1 | ScreffSave)
}

// RunScriptImmediatelyUntilEffect ejecuta un script desde ptr hasta alcanzar un efecto incluido en mask
// o hasta terminar (end/return) sin efectos, preservando RNG (PBH: RunScriptImmediatelyUntilEffect).
func (ctx *ScriptContext) RunScriptImmediatelyUntilEffect(mask ScriptEffectMask, ptr uint32) bool {
	if ctx.Env == nil || (ptr&PtrTagMask) != PtrTagBytecode {
		return false
	}
	var savedMain rng.Sfc32State
	if ctx.Env.RNG != nil {
		savedMain = ctx.Env.RNG.Main
	}

	ctx.Init()
	ctx.ScriptPtr = ptr
	ctx.Mode = ScriptModeBytecode
	ctx.Status = ContextRunning
	if (mask & ScreffTrainerBattle) != 0 {
		ctx.BreakOnTrainerBattle = true
	}
	ctx.analyzingEffects = true
	ctx.effectBreakOn = mask & ScreffAny
	ctx.effectTriggered = false
	ctx.effectNextCmd = ptr

	steps := 0
	for steps < ctx.StepLimit {
		steps++
		ctx.effectNextCmd = ctx.ScriptPtr
		buf, off, ok := ctx.currentBytecode()
		if !ok || off >= len(buf) {
			break
		}
		op := constants.ScriptOpcode(buf[off])
		if op >= constants.ScrOpCount {
			ctx.effectTriggered = true
			break
		}
		if !constants.ScriptOpcodeRequestsEffects(op) {
			ctx.effectTriggered = true
			break
		}
		ctx.advance(1)
		yielded := ctx.execOpcode(op)
		if ctx.effectTriggered {
			break
		}
		if yielded {
			ctx.effectNextCmd = ctx.ScriptPtr
			ctx.effectTriggered = true
			break
		}
		if ctx.Mode == ScriptModeStopped {
			break
		}
	}

	triggered := ctx.effectTriggered
	ctx.analyzingEffects = false
	if ctx.Env.RNG != nil {
		ctx.Env.RNG.Main = savedMain
	}
	if triggered {
		ctx.ScriptPtr = ctx.effectNextCmd
	}
	return triggered
}

// ScriptHasNoEffect devuelve true si el script finaliza sin efectos de guardado ni hardware (PBH: Script_HasNoEffect).
func (ctx *ScriptContext) ScriptHasNoEffect(ptr uint32) bool {
	tmp := NewScriptContext(ctx.Env)
	return !tmp.RunScriptImmediatelyUntilEffect(ScreffV1|ScreffSave|ScreffHardware, ptr)
}

// --- Ejecución principal suspensible ---

// RunUntilWaitOrEnd ejecuta comandos de bytecode hasta finalizar (Mode == ScriptModeStopped)
// o hasta quedar suspendido en un comando wait*/prompt (Status == ContextWaiting).
// Devuelve true si sigue activo/en espera, false si terminó completamente.
func (ctx *ScriptContext) RunUntilWaitOrEnd() bool {
	if ctx.Status == ContextShutdown || ctx.Mode == ScriptModeStopped {
		ctx.Status = ContextShutdown
		ctx.UnlockPlayerFieldControls()
		return false
	}
	if ctx.Status == ContextWaiting {
		return true
	}

	ctx.LockPlayerFieldControls()
	steps := 0
	for steps < ctx.StepLimit {
		steps++
		if ctx.Mode == ScriptModeStopped {
			ctx.Status = ContextShutdown
			ctx.UnlockPlayerFieldControls()
			return false
		}
		if ctx.Mode == ScriptModeNative {
			if ctx.NativeFunc == nil || ctx.NativeFunc(ctx) {
				ctx.Mode = ScriptModeBytecode
				ctx.NativeFunc = nil
			} else {
				ctx.Status = ContextWaiting
				return true
			}
		}

		buf, off, ok := ctx.currentBytecode()
		if !ok || off >= len(buf) {
			ctx.Mode = ScriptModeStopped
			ctx.Status = ContextShutdown
			ctx.UnlockPlayerFieldControls()
			return false
		}

		op := constants.ScriptOpcode(buf[off])
		ctx.advance(1)
		if op >= constants.ScrOpCount {
			ctx.Mode = ScriptModeStopped
			ctx.Status = ContextShutdown
			ctx.UnlockPlayerFieldControls()
			return false
		}

		yielded := ctx.execOpcode(op)
		if ctx.Mode == ScriptModeStopped {
			ctx.Status = ContextShutdown
			ctx.UnlockPlayerFieldControls()
			return false
		}
		if yielded || ctx.Status == ContextWaiting {
			if ctx.Status != ContextWaiting {
				ctx.Status = ContextWaiting
			}
			return true
		}
	}
	// Límite de seguridad alcanzado: detener para evitar bucle infinito.
	ctx.Mode = ScriptModeStopped
	ctx.Status = ContextShutdown
	ctx.UnlockPlayerFieldControls()
	return false
}

// Resume aplica la entrada del jugador/cliente al prompt pendiente y continúa ejecutando el script.
func (ctx *ScriptContext) Resume(input ResumeInput) bool {
	if ctx.Status != ContextWaiting {
		return ctx.RunUntilWaitOrEnd()
	}

	ws := ctx.world()
	if ctx.PendingPrompt != nil {
		p := ctx.PendingPrompt
		switch p.Reason {
		case WaitYesNo:
			if ws != nil {
				if input.Cancel || input.Choice == 0 {
					ws.SpecialVarResult = 0 // NO
				} else {
					ws.SpecialVarResult = 1 // YES
				}
			}
		case WaitMultichoice:
			if ws != nil {
				if input.Cancel {
					if p.IgnoreBPress {
						return true // seguir esperando si B está deshabilitado
					}
					ws.SpecialVarResult = uint16(constants.MultiBPressed)
				} else {
					choice := input.Choice
					if int(choice) < len(p.Choices) {
						ws.SpecialVarResult = p.Choices[choice].ID
					} else {
						ws.SpecialVarResult = choice
					}
				}
			}
		}
		ctx.PendingPrompt = nil
	} else if ctx.Wait == WaitBattle && ws != nil {
		ws.SpecialVarResult = uint16(input.BattleOutcome)
		if input.BattleOutcome == uint8(constants.BOutcomeWon) && ctx.Env != nil && ctx.Env.PendingTrainerID != 0 {
			ws.TrainerFlagSet(ctx.Env.PendingTrainerID)
			if ctx.Env.Rematches != nil {
				setup.ClearTrainerWantRematchState(ctx.Env.Rematches, ctx.Env.PendingTrainerID)
			}
		}
	} else if ctx.Wait == WaitChooseMon && ws != nil {
		ws.SpecialVar0x8004 = uint16(input.PartySlot)
	}

	ctx.Wait = WaitNone
	ctx.DelayFrames = 0
	ctx.Status = ContextRunning
	return ctx.RunUntilWaitOrEnd()
}

// RunScriptImmediately ejecuta un script de principio a fin en un contexto inmediato
// (usado por ON_LOAD, ON_TRANSITION, ON_RESUME, ON_RETURN_TO_FIELD, ON_DIVE_WARP) (PBH: RunScriptImmediately).
func (ctx *ScriptContext) RunScriptImmediately(ptr uint32) {
	if (ptr & PtrTagMask) != PtrTagBytecode {
		return
	}
	imm := NewScriptContext(ctx.Env)
	imm.ScriptPtr = ptr
	imm.Mode = ScriptModeBytecode
	imm.Status = ContextRunning
	for i := 0; i < imm.StepLimit; i++ {
		if !imm.RunUntilWaitOrEnd() {
			break
		}
		if imm.Status == ContextWaiting {
			// Los scripts inmediatos no deben quedar bloqueados; continuar si hubo yield interno.
			imm.Status = ContextRunning
			imm.Wait = WaitNone
		}
	}
}

// --- Hooks de MapScripts (PBH: src/script.c:280-369) ---

func (ctx *ScriptContext) currentMapScripts() (CompiledMapScripts, bool) {
	if ctx.Env == nil || ctx.Env.Bundle == nil || ctx.Env.Movement == nil || ctx.Env.Movement.MapView == nil {
		return CompiledMapScripts{}, false
	}
	name := ctx.Env.Movement.MapView.Header.Name
	if name == "" {
		return CompiledMapScripts{}, false
	}
	ms, ok := ctx.Env.Bundle.MapScripts[name+"_MapScripts"]
	return ms, ok
}

func (ctx *ScriptContext) checkMapScript2Table(entries []CompiledMapScript2) uint32 {
	ws := ctx.world()
	if ws == nil {
		return PtrNull
	}
	for _, entry := range entries {
		v1 := ws.VarGet(constants.VarID(entry.VarID))
		v2 := ws.VarGet(constants.VarID(entry.Compare))
		if v1 == v2 && entry.Script != PtrNull {
			if !ctx.ScriptHasNoEffect(entry.Script) {
				return entry.Script
			}
		}
	}
	return PtrNull
}

// RunOnLoadMapScript ejecuta el script MAP_SCRIPT_ON_LOAD del mapa actual (PBH: RunOnLoadMapScript).
func (ctx *ScriptContext) RunOnLoadMapScript() {
	if ms, ok := ctx.currentMapScripts(); ok && ms.OnLoad != PtrNull {
		ctx.RunScriptImmediately(ms.OnLoad)
	}
}

// RunOnTransitionMapScript ejecuta MAP_SCRIPT_ON_TRANSITION (PBH: RunOnTransitionMapScript).
func (ctx *ScriptContext) RunOnTransitionMapScript() {
	if ms, ok := ctx.currentMapScripts(); ok && ms.OnTransition != PtrNull {
		ctx.RunScriptImmediately(ms.OnTransition)
	}
}

// RunOnResumeMapScript ejecuta MAP_SCRIPT_ON_RESUME (PBH: RunOnResumeMapScript).
func (ctx *ScriptContext) RunOnResumeMapScript() {
	if ms, ok := ctx.currentMapScripts(); ok && ms.OnResume != PtrNull {
		ctx.RunScriptImmediately(ms.OnResume)
	}
}

// RunOnReturnToFieldMapScript ejecuta MAP_SCRIPT_ON_RETURN_TO_FIELD (PBH: RunOnReturnToFieldMapScript).
func (ctx *ScriptContext) RunOnReturnToFieldMapScript() {
	if ms, ok := ctx.currentMapScripts(); ok && ms.OnReturnToField != PtrNull {
		ctx.RunScriptImmediately(ms.OnReturnToField)
	}
}

// RunOnDiveWarpMapScript ejecuta MAP_SCRIPT_ON_DIVE_WARP (PBH: RunOnDiveWarpMapScript).
func (ctx *ScriptContext) RunOnDiveWarpMapScript() {
	if ms, ok := ctx.currentMapScripts(); ok && ms.OnDiveWarp != PtrNull {
		ctx.RunScriptImmediately(ms.OnDiveWarp)
	}
}

// TryRunOnFrameMapScript evalúa MAP_SCRIPT_ON_FRAME_TABLE y prepara el primer script activo (PBH: TryRunOnFrameMapScript).
func (ctx *ScriptContext) TryRunOnFrameMapScript() bool {
	ms, ok := ctx.currentMapScripts()
	if !ok || len(ms.OnFrame) == 0 {
		return false
	}
	ptr := ctx.checkMapScript2Table(ms.OnFrame)
	if ptr == PtrNull {
		return false
	}
	return ctx.SetupBytecodeScript(ptr)
}

// TryRunOnWarpIntoMapScript evalúa MAP_SCRIPT_ON_WARP_INTO_MAP_TABLE y lo ejecuta de inmediato (PBH: TryRunOnWarpIntoMapScript).
func (ctx *ScriptContext) TryRunOnWarpIntoMapScript() {
	ms, ok := ctx.currentMapScripts()
	if !ok || len(ms.OnWarpInto) == 0 {
		return
	}
	ptr := ctx.checkMapScript2Table(ms.OnWarpInto)
	if ptr != PtrNull {
		ctx.RunScriptImmediately(ptr)
	}
}

// --- Helpers internos de ScriptContext ---

func (ctx *ScriptContext) world() *state.WorldState {
	if ctx.Env == nil {
		return nil
	}
	return ctx.Env.World
}

func (ctx *ScriptContext) varGet(id uint16) uint16 {
	if ws := ctx.world(); ws != nil {
		return ws.VarGet(constants.VarID(id))
	}
	return id
}

func (ctx *ScriptContext) varSet(id uint16, val uint16) {
	if ws := ctx.world(); ws != nil {
		ws.VarSet(constants.VarID(id), val)
	}
}

func (ctx *ScriptContext) setResult(v uint16) {
	if ws := ctx.world(); ws != nil {
		ws.SpecialVarResult = v
	}
}

// ScriptTrainerQuery conecta world/fieldops.TrainerSightState con RunScriptImmediatelyUntilEffect
// para evaluar entrenadores directamente desde el bytecode real de Emerald.
type ScriptTrainerQuery struct {
	Env *ScriptEnv
}

// InspectTrainerObject inspecciona el script asignado a objectEventID (PBH: CheckTrainer en src/trainer_see.c).
func (q ScriptTrainerQuery) InspectTrainerObject(objectEventID uint8, obj *movement.ObjectEvent) fieldops.TrainerObjectCheck {
	if q.Env == nil || q.Env.Bundle == nil || q.Env.Movement == nil || obj == nil {
		return fieldops.TrainerObjectCheck{}
	}
	// Buscar el nombre de script del template correspondiente a obj.LocalID
	scriptName := ""
	for i := 0; i < q.Env.Movement.TemplateCount; i++ {
		if q.Env.Movement.Templates[i].LocalID == obj.LocalID {
			scriptName = q.Env.Movement.Templates[i].ScriptID
			break
		}
	}
	if scriptName == "" {
		return fieldops.TrainerObjectCheck{}
	}
	ptr, ok := q.Env.Bundle.Label(scriptName)
	if !ok {
		return fieldops.TrainerObjectCheck{}
	}
	probe := NewScriptContext(q.Env)
	if !probe.RunScriptImmediatelyUntilEffect(ScreffV1|ScreffSave|ScreffHardware|ScreffTrainerBattle, ptr) {
		return fieldops.TrainerObjectCheck{}
	}
	buf, off, ok := probe.currentBytecode()
	if !ok || off >= len(buf) {
		return fieldops.TrainerObjectCheck{}
	}
	if constants.ScriptOpcode(buf[off]) != constants.ScrOpTrainerbattle {
		return fieldops.TrainerObjectCheck{
			CanEngage:    true,
			IsNonTrainer: true,
			ScriptID:     scriptName,
		}
	}
	if off+4 >= len(buf) {
		return fieldops.TrainerObjectCheck{}
	}
	flags := buf[off+1]
	trainerID := constants.TrainerID(binary.LittleEndian.Uint16(buf[off+3 : off+5]))
	if q.Env.World != nil && q.Env.World.TrainerFlagGet(trainerID) {
		return fieldops.TrainerObjectCheck{}
	}
	return fieldops.TrainerObjectCheck{
		CanEngage:      true,
		IsDoubleBattle: (flags & 1) != 0,
		ScriptID:       scriptName,
	}
}
