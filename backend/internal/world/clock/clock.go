// PBH Ref: src/clock.c, include/clock.h, src/wallclock.c (L855 Task_SetClock_Confirmed)
package clock

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

// ClockState encapsula el estado completo de reloj RTC, FakeRTC, hora local, franja horaria
// y marcas temporales de eventos diarios/por minuto (PBH: gLocalTime, sRtc, SaveBlock2 localTimeOffset/lastBerryTreeUpdate,
// SaveBlock3 fakeRTC, sHoursOverride, gTimeOfDay).
type ClockState struct {
	OwCfg               config.OverworldConfig
	LocalTimeOffset     TimeSpan
	LastBerryTreeUpdate TimeSpan
	LocalTime           TimeSpan
	LastRTC             RTCInfo
	FakeRTC             RTCInfo
	HoursOverride       int32
	CurrentTimeOfDay    constants.TimeOfDay

	// NowFunc provee lecturas de reloj real cuando UseFakeRTC es false.
	// Si es nil, se usa rtcDummy (2000-01-01 00:00:00) igual que en PBH ante ausencia de RTC.
	NowFunc func() RTCInfo
}

// NewClockState crea un ClockState con la configuración de overworld y fuente de reloj opcional.
func NewClockState(owCfg config.OverworldConfig, nowFunc func() RTCInfo) *ClockState {
	cs := &ClockState{
		OwCfg:            owCfg,
		CurrentTimeOfDay: constants.TimeOfDayDefault,
		NowFunc:          nowFunc,
	}
	if owCfg.UseFakeRTC {
		cs.FakeRtcReset()
	}
	return cs
}

// InitTimeBasedEvents activa FLAG_SYS_CLOCK_SET y sincroniza el día y última actualización de bayas
// con la hora local actual (PBH: InitTimeBasedEvents en src/clock.c:23-29).
func (c *ClockState) InitTimeBasedEvents(ws *state.WorldState) {
	if ws == nil {
		return
	}
	ws.FlagSet(constants.FlagSysClockSet)
	c.RtcCalcLocalTime()
	c.LastBerryTreeUpdate = c.LocalTime
	ws.VarSet(constants.VarDays, uint16(c.LocalTime.Days))
}

// SetWallClock aplica el único efecto de estado de servidor del reloj de pared de Villa Raíz
// (PBH: Task_SetClock_Confirmed en src/wallclock.c:855 + ReturnFromStartWallClock en src/clock.c:90).
func (c *ClockState) SetWallClock(ws *state.WorldState, hour, minute int32) {
	c.RtcInitLocalTimeOffset(hour, minute)
	c.InitTimeBasedEvents(ws)
}

// DoTimeBasedEvents evalúa y despacha las actualizaciones diarias y por minuto cuando el reloj ya fue configurado
// y el jugador no se encuentra dentro de un Centro Pokémon (PBH: DoTimeBasedEvents en src/clock.c:31-39).
func (c *ClockState) DoTimeBasedEvents(ws *state.WorldState, inPokemonCenter bool, hooks state.TimeEventHooks) {
	if ws == nil {
		return
	}
	if ws.FlagGet(constants.FlagSysClockSet) && !inPokemonCenter {
		c.RtcCalcLocalTime()
		c.updatePerDay(ws, hooks)
		c.updatePerMinute(hooks)
	}
}

func (c *ClockState) updatePerDay(ws *state.WorldState, hooks state.TimeEventHooks) {
	daysPtr := ws.GetVarPointer(constants.VarDays)
	if daysPtr == nil {
		return
	}
	localDays := int32(c.LocalTime.Days)
	storedDays := int32(*daysPtr)
	if storedDays != localDays && storedDays <= localDays {
		daysSince := uint16(localDays - storedDays)
		ws.ClearDailyFlags()
		if hooks.OnDailyDewfordTrend != nil {
			hooks.OnDailyDewfordTrend(daysSince)
		}
		if hooks.OnDailyTVShows != nil {
			hooks.OnDailyTVShows(daysSince)
		}
		ws.UpdateWeatherPerDay(daysSince)
		if hooks.OnDailyPartyPokerus != nil {
			hooks.OnDailyPartyPokerus(daysSince)
		}
		UpdateMirageRnd(ws, daysSince)
		UpdateBirchState(ws, daysSince)
		if hooks.OnDailyFrontierManiac != nil {
			hooks.OnDailyFrontierManiac(daysSince)
		}
		if hooks.OnDailyFrontierGambler != nil {
			hooks.OnDailyFrontierGambler(daysSince)
		}
		if hooks.OnDailyShoalItemFlag != nil {
			hooks.OnDailyShoalItemFlag(daysSince)
		}
		if hooks.OnDailyLotteryNumber != nil {
			hooks.OnDailyLotteryNumber(daysSince)
		}
		if hooks.OnDailyFormChangeDays != nil {
			hooks.OnDailyFormChangeDays(daysSince)
		}
		if hooks.OnDailyApricornTrees != nil {
			hooks.OnDailyApricornTrees()
		}
		*daysPtr = uint16(c.LocalTime.Days)
	}
}

func (c *ClockState) updatePerMinute(hooks state.TimeEventHooks) {
	diff := CalcTimeDifference(c.LastBerryTreeUpdate, c.LocalTime)
	minutes := 24*60*int32(diff.Days) + 60*int32(diff.Hours) + int32(diff.Minutes)
	if minutes > 0 {
		if hooks.OnMinuteBerryTrees != nil {
			hooks.OnMinuteBerryTrees(minutes)
		}
		c.LastBerryTreeUpdate = c.LocalTime
	}
}

// FormChangeTimeUpdate evalúa cambios de forma por franja horaria en el equipo del jugador
// (PBH: FormChangeTimeUpdate en src/clock.c:80-87).
func (c *ClockState) FormChangeTimeUpdate(party []entity.Pokemon, snap *catalog.CatalogSnapshot, battleCfg config.BattleConfig) {
	if snap == nil {
		return
	}
	env := entity.FormChangeEnv{
		TimeOfDay: c.GetTimeOfDay(),
	}
	limit := min(len(party), constants.PartySize)
	for i := 0; i < limit; i++ {
		entity.TryFormChange(
			&party[i],
			snap,
			battleCfg,
			constants.FormChangeTimeOfDay,
			constants.ItemNone,
			0,
			constants.SpeciesNone,
			env,
		)
	}
}
