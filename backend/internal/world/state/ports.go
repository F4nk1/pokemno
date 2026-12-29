// PBH Ref: include/clock.h, include/field_tasks.h, include/field_control_avatar.h, include/tv.h, include/contest.h, include/battle_frontier.h (puertos desacoplados del DAG P08)
package state

import "github.com/F4nk1/pokemno/backend/internal/constants"

// TimeEventHooks desacopla los disparadores diarios y por minuto de world/clock
// respecto a los subsistemas superiores (farming, social/events, social/tv, frontier, entity).
// Corresponde exactamente a las llamadas dentro de UpdatePerDay y UpdatePerMinute en src/clock.c.
type TimeEventHooks struct {
	OnDailyDewfordTrend    func(days uint16)
	OnDailyTVShows         func(days uint16)
	OnDailyPartyPokerus    func(days uint16)
	OnDailyFrontierManiac  func(days uint16)
	OnDailyFrontierGambler func(days uint16)
	OnDailyShoalItemFlag   func(days uint16)
	OnDailyLotteryNumber   func(days uint16)
	OnDailyFormChangeDays  func(days uint16)
	OnDailyApricornTrees   func()
	OnMinuteBerryTrees     func(minutes int32)
}

// FrontierWorldPort desacopla consultas de Battle Frontier (P09) desde world/* y scriptvm.
type FrontierWorldPort interface {
	InBattlePyramid() bool
	InBattlePike() bool
	InBattleFrontierFacility() bool
	IsTrainerHillActive() bool
	FrontierTrainerSightRange(localID uint8) (uint8, bool)
}

// ContestWorldPort desacopla consultas de Concursos (P09) desde world/* y social/*.
type ContestWorldPort interface {
	InContestHall() bool
	GetContestLinkWins() uint16
}

// TVSocialPort desacopla ganchos hacia social/tv desde world/*, minigames/* y battle/*.
type TVSocialPort interface {
	TryPutTreasureInvestigatorsOnAir(item constants.Item, amount uint16)
	PutNameRaterShowOnTheAir()
	TryPutLotteryWinnerReportOnAir()
	UpdateTVShowsPerDay(days uint16)
	OnWildEncounter(species constants.SpeciesID)
	OnBerryPlanted(berryID uint8)
	OnBerryHarvested(berryID uint8, yield uint8)
}

// PlayerProfilePort expone metadatos inmutables/de perfil del jugador para world/* y social/*.
type PlayerProfilePort interface {
	PlayerName() string
	PlayerGender() constants.TrainerGender
	TrainerID() uint32
	EncryptionKey() uint32
	PlayTimeHours() uint16
	PlayTimeMinutes() uint8
	PlayTimeSeconds() uint8
	CurrentMapSec() constants.MapSection
}

// ScriptTriggerPort permite a los subsistemas de overworld disparar scripts sin importar scriptvm.
type ScriptTriggerPort interface {
	EnqueueScript(scriptID string) bool
	RunImmediate(scriptID string) bool
	IsScriptRunning() bool
}

// PerStepCallback representa un manejador ejecutado en cada paso del jugador (PBH: sPerStepCallbackFuncs).
// Devuelve true si el callback produjo un evento que debe interrumpir el paso normal.
type PerStepCallback func() bool

// PerStepRegistry almacena los callbacks por paso registrados por ID (desacopla field_tasks y secret_base).
type PerStepRegistry struct {
	callbacks map[uint8]PerStepCallback
	activeID  uint8
	hasActive bool
}

// NewPerStepRegistry crea un registro vacío de callbacks por paso.
func NewPerStepRegistry() *PerStepRegistry {
	return &PerStepRegistry{
		callbacks: make(map[uint8]PerStepCallback),
	}
}

// Register asocia un callback a un identificador de tarea por paso (PBH: STEP_CB_*).
func (r *PerStepRegistry) Register(id uint8, fn PerStepCallback) {
	if r == nil {
		return
	}
	if r.callbacks == nil {
		r.callbacks = make(map[uint8]PerStepCallback)
	}
	if fn == nil {
		delete(r.callbacks, id)
		return
	}
	r.callbacks[id] = fn
}

// Activate selecciona el callback activo actual (PBH: ActivatePerStepCallback).
func (r *PerStepRegistry) Activate(id uint8) {
	if r == nil {
		return
	}
	r.activeID = id
	r.hasActive = id != 0
}

// ActiveID devuelve el ID de callback activo y si hay alguno activo.
func (r *PerStepRegistry) ActiveID() (uint8, bool) {
	if r == nil || !r.hasActive {
		return 0, false
	}
	return r.activeID, true
}

// Reset desactiva el callback por paso activo.
func (r *PerStepRegistry) Reset() {
	if r == nil {
		return
	}
	r.activeID = 0
	r.hasActive = false
}

// Run ejecuta el callback activo si existe y devuelve true si disparó un evento.
func (r *PerStepRegistry) Run() bool {
	if r == nil || !r.hasActive {
		return false
	}
	fn := r.callbacks[r.activeID]
	if fn == nil {
		return false
	}
	return fn()
}

// PokeblockData representa los datos puros de un Pokécubo (PBH: struct Pokeblock en include/global.h)
// para evitar dependencias hacia el futuro paquete contest (P09) desde Safari Zone u overworld.
type PokeblockData struct {
	Color  uint8
	Spicy  uint8
	Dry    uint8
	Sweet  uint8
	Bitter uint8
	Sour   uint8
	Feel   uint8
}

// StepHooks agrupa los ganchos por paso invocados desde world/movement sin crear ciclos de importación.
type StepHooks struct {
	OnStepCount          func() bool
	OnWildEncounterCheck func() bool
	OnTrainerSightCheck  func() bool
	OnPoisonStep         func() bool
	OnSafariStep         func() bool
	OnPerStepCallback    func() bool
}

// InteractionHooks agrupa los ganchos de interacción en campo invocados desde world/movement.
type InteractionHooks struct {
	OnBerryTreeInteract  func(localID uint8) bool
	OnSecretBaseInteract func(x, y int16) bool
	OnFieldMoveTrigger   func(metatileBehavior uint16) bool
}
