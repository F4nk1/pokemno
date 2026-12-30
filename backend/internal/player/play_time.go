// PBH Ref: include/play_time.h, src/play_time.c
// Contador autoritativo de tiempo de juego (horas, minutos, segundos y ticks 60 Hz)
// con tope 999:59:59.59 e integración con UpdateSpinData y FakeRtc_TickTimeForward.
// --- cuidado revisar por ser implementacion de IA
package player

import (
	"github.com/F4nk1/pokemno/backend/internal/world/clock"
	"github.com/F4nk1/pokemno/backend/internal/world/movement"
	wstate "github.com/F4nk1/pokemno/backend/internal/world/state"
)

// PlayTimeState representa el estado del contador de tiempo de juego (PBH: enum en src/play_time.c:6-11).
type PlayTimeState uint8

const (
	PlayTimeStopped PlayTimeState = iota
	PlayTimeRunning
	PlayTimeMaxedOut
)

const (
	// PlayTimeMaxHours es el máximo de horas antes de saturar en 999:59:59.59 (PBH: src/play_time.c:27,63).
	PlayTimeMaxHours uint16 = 999
	// PlayTimeVBlanksPerSecond equivale a los 60 frames/VBlanks por segundo de GBA.
	PlayTimeVBlanksPerSecond uint8 = 60
)

// PlayTime almacena el contador de tiempo jugado y su estado sin globales mutables
// (PBH: sPlayTimeCounterState + SaveBlock2.playTime*).
type PlayTime struct {
	Hours   uint16
	Minutes uint8
	Seconds uint8
	VBlanks uint8
	State   PlayTimeState
}

// Reset detiene el contador y reinicia todos los campos a cero (PBH: PlayTimeCounter_Reset).
func (pt *PlayTime) Reset() {
	if pt == nil {
		return
	}
	pt.State = PlayTimeStopped
	pt.Hours = 0
	pt.Minutes = 0
	pt.Seconds = 0
	pt.VBlanks = 0
}

// Start inicia el contador; si las horas superan 999, satura al máximo (PBH: PlayTimeCounter_Start).
func (pt *PlayTime) Start() {
	if pt == nil {
		return
	}
	pt.State = PlayTimeRunning
	if pt.Hours > PlayTimeMaxHours {
		pt.SetToMax()
	}
}

// Stop detiene el contador conservando el tiempo acumulado (PBH: PlayTimeCounter_Stop).
func (pt *PlayTime) Stop() {
	if pt == nil {
		return
	}
	pt.State = PlayTimeStopped
}

// SetToMax satura el contador en 999:59:59.59 y cambia el estado a MaxedOut (PBH: PlayTimeCounter_SetToMax).
func (pt *PlayTime) SetToMax() {
	if pt == nil {
		return
	}
	pt.State = PlayTimeMaxedOut
	pt.Hours = PlayTimeMaxHours
	pt.Minutes = 59
	pt.Seconds = 59
	pt.VBlanks = 59
}

// Update avanza un tick (1/60 s) cuando el contador está en ejecución (PBH: PlayTimeCounter_Update).
// Invoca onTickSpin en cada tick (PBH: UpdateSpinData) y onTickSecond cada 60 ticks (PBH: FakeRtc_TickTimeForward).
func (pt *PlayTime) Update(onTickSpin func(), onTickSecond func()) {
	if pt == nil || pt.State != PlayTimeRunning {
		return
	}

	pt.VBlanks++
	if onTickSpin != nil {
		onTickSpin()
	}

	if pt.VBlanks < PlayTimeVBlanksPerSecond {
		return
	}

	pt.VBlanks = 0
	pt.Seconds++
	if onTickSecond != nil {
		onTickSecond()
	}

	if pt.Seconds < 60 {
		return
	}

	pt.Seconds = 0
	pt.Minutes++

	if pt.Minutes < 60 {
		return
	}

	pt.Minutes = 0
	pt.Hours++

	if pt.Hours > PlayTimeMaxHours {
		pt.SetToMax()
	}
}

// UpdateWithWorld ejecuta PlayTimeCounter_Update conectado directamente con WorldMovement.UpdateSpinData
// y ClockState.FakeRtcTickTimeForward (PBH: src/play_time.c:43,50).
func (pt *PlayTime) UpdateWithWorld(wm *movement.WorldMovement, clk *clock.ClockState, ws *wstate.WorldState) {
	var spinFn func()
	if wm != nil {
		spinFn = wm.UpdateSpinData
	}
	var secFn func()
	if clk != nil {
		secFn = func() {
			clk.FakeRtcTickTimeForward(ws)
		}
	}
	pt.Update(spinFn, secFn)
}

// PackFirstHOFPlayTime empaqueta horas, minutos y segundos en el formato de GAME_STAT_FIRST_HOF_PLAY_TIME
// (PBH: (playTimeHours << 16) | (playTimeMinutes << 8) | playTimeSeconds en src/post_battle_event_funcs.c:35).
func (pt PlayTime) PackFirstHOFPlayTime() uint32 {
	return (uint32(pt.Hours) << 16) | (uint32(pt.Minutes) << 8) | uint32(pt.Seconds)
}
