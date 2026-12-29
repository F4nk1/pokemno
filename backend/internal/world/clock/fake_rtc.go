// PBH Ref: src/fake_rtc.c, include/fake_rtc.h
package clock

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

// FakeRtcReset reinicia el reloj simulado a Gen3Epoch cuando UseFakeRTC está habilitado (PBH: FakeRtc_Reset).
func (c *ClockState) FakeRtcReset() {
	if !c.OwCfg.UseFakeRTC {
		return
	}
	c.FakeRTC = RTCInfo{
		Year:      0, // offset respecto a Gen3Epoch.Year (2000)
		Month:     uint8(gen3Epoch.Month),
		Day:       gen3Epoch.Day,
		DayOfWeek: uint8(gen3Epoch.DayOfWeek),
	}
}

// FakeRtcGetCurrentTime devuelve un puntero al reloj simulado si UseFakeRTC está activo, o nil en caso contrario
// (PBH: FakeRtc_GetCurrentTime).
func (c *ClockState) FakeRtcGetCurrentTime() *RTCInfo {
	if !c.OwCfg.UseFakeRTC {
		return nil
	}
	return &c.FakeRTC
}

// FakeRtcGetRawInfo copia la lectura actual de FakeRTC si está habilitado (PBH: FakeRtc_GetRawInfo).
func (c *ClockState) FakeRtcGetRawInfo() (RTCInfo, bool) {
	fake := c.FakeRtcGetCurrentTime()
	if fake == nil {
		return RTCInfo{}, false
	}
	return *fake, true
}

// FakeRtcTickTimeForward avanza un tick del reloj simulado según AlteredTimeRatio, salvo que FlagPauseTime esté activo
// (PBH: FakeRtc_TickTimeForward).
func (c *ClockState) FakeRtcTickTimeForward(ws *state.WorldState) {
	if !c.OwCfg.UseFakeRTC {
		return
	}
	if c.OwCfg.FlagPauseTime != 0 && ws != nil && ws.FlagGet(c.OwCfg.FlagPauseTime) {
		return
	}
	c.FakeRtcAdvanceTimeBy(0, 0, 0, c.FakeRtcGetSecondsRatio())
}

// FakeRtcAdvanceTimeBy avanza FakeRTC en (days, hours, minutes, seconds) (PBH: FakeRtc_AdvanceTimeBy).
func (c *ClockState) FakeRtcAdvanceTimeBy(days, hours, minutes, seconds uint32) {
	if !c.OwCfg.UseFakeRTC {
		return
	}
	rtc := c.FakeRtcGetCurrentTime()
	if rtc == nil {
		return
	}
	dt := ConvertRTCToDateTime(*rtc)
	DateTimeAddSeconds(&dt, seconds)
	DateTimeAddMinutes(&dt, minutes)
	DateTimeAddHours(&dt, hours)
	DateTimeAddDays(&dt, days)
	*rtc = ConvertDateTimeToRTC(dt)
}

func fakeRtcCalcTimeDifference(t1 RTCInfo, t2 TimeSpan) TimeSpan {
	res := TimeSpan{
		Seconds: t2.Seconds - int8(t1.Second),
		Minutes: t2.Minutes - int8(t1.Minute),
		Hours:   t2.Hours - int8(t1.Hour),
		Days:    t2.Days - int16(t1.Day),
	}
	if res.Seconds < 0 {
		res.Seconds += constants.SecondsPerMinute
		res.Minutes--
	}
	if res.Minutes < 0 {
		res.Minutes += constants.MinutesPerHour
		res.Hours--
	}
	if res.Hours < 0 {
		res.Hours += constants.HoursPerDay
		res.Days--
	}
	return res
}

// FakeRtcForwardTimeTo adelanta el reloj simulado hasta la próxima ocurrencia de (hour, minute, second)
// pausando y reanudando el flag de pausa durante la operación (PBH: FakeRtc_ForwardTimeTo).
func (c *ClockState) FakeRtcForwardTimeTo(ws *state.WorldState, hour, minute, second uint32) {
	if !c.OwCfg.UseFakeRTC {
		return
	}
	c.ScriptPauseFakeRtc(ws)
	fakeRtc := c.FakeRtcGetCurrentTime()
	if fakeRtc != nil {
		target := TimeSpan{
			Hours:   int8(hour),
			Minutes: int8(minute),
			Seconds: int8(second),
		}
		diff := fakeRtcCalcTimeDifference(*fakeRtc, target)
		c.FakeRtcAdvanceTimeBy(0, uint32(diff.Hours), uint32(diff.Minutes), uint32(diff.Seconds))
	}
	c.ScriptResumeFakeRtc(ws)
}

// FakeRtcManuallySetTime reinicia FakeRTC y avanza hasta el desplazamiento indicado (PBH: FakeRtc_ManuallySetTime).
func (c *ClockState) FakeRtcManuallySetTime(day, hour, minute, second uint32) {
	c.FakeRtcReset()
	c.FakeRtcAdvanceTimeBy(day, hour, minute, second)
}

// FakeRtcGetSecondsRatio devuelve cuántos segundos simulados transcurren por tick (PBH: FakeRtc_GetSecondsRatio).
func (c *ClockState) FakeRtcGetSecondsRatio() uint32 {
	switch c.OwCfg.AlteredTimeRatio {
	case config.Gen8PLA:
		return 60
	case constants.Gen9:
		return 20
	case config.TimeDebug:
		return 1
	default:
		return 1
	}
}

// ScriptPauseFakeRtc activa FlagPauseTime para pausar el avance de FakeRTC (PBH: Script_PauseFakeRtc).
func (c *ClockState) ScriptPauseFakeRtc(ws *state.WorldState) {
	if ws != nil && c.OwCfg.FlagPauseTime != 0 {
		ws.FlagSet(c.OwCfg.FlagPauseTime)
	}
}

// ScriptResumeFakeRtc limpia FlagPauseTime para reanudar FakeRTC (PBH: Script_ResumeFakeRtc).
func (c *ClockState) ScriptResumeFakeRtc(ws *state.WorldState) {
	if ws != nil && c.OwCfg.FlagPauseTime != 0 {
		ws.FlagClear(c.OwCfg.FlagPauseTime)
	}
}

// ScriptToggleFakeRtc alterna FlagPauseTime (PBH: Script_ToggleFakeRtc).
func (c *ClockState) ScriptToggleFakeRtc(ws *state.WorldState) {
	if ws != nil && c.OwCfg.FlagPauseTime != 0 {
		ws.FlagToggle(c.OwCfg.FlagPauseTime)
	}
}
