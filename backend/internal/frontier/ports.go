// PBH Ref: include/battle_frontier.h, include/frontier_util.h, include/battle_tower.h, include/battle_dome.h,
//
//	include/battle_palace.h, include/battle_arena.h, include/battle_factory.h, include/battle_pike.h,
//	include/battle_pyramid.h, include/battle_pyramid_bag.h, include/apprentice.h, include/trainer_hill.h
//
// Adaptadores de los 3 contratos *Port (battle/state.FrontierPort, world/state.FrontierWorldPort,
// player.FrontierPlayerPort) y registro de specials en scriptvm.HandlerRegistry.
// --- cuidado revisar por ser implementacion de IA
package frontier

import (
	bstate "github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/player"
	"github.com/F4nk1/pokemno/backend/internal/scriptvm"
	wstate "github.com/F4nk1/pokemno/backend/internal/world/state"
)

// Verificaciones en tiempo de compilación de todos los puertos hacia P07, P08 y P09.
var (
	_ bstate.FrontierPort       = (*FrontierManager)(nil)
	_ wstate.FrontierWorldPort  = (*FrontierManager)(nil)
	_ player.FrontierPlayerPort = (*FrontierManager)(nil)
)

// --- Implementación de world/state.FrontierWorldPort ---

// InBattleFrontierFacility devuelve true si el jugador se encuentra en cualquiera de las
// instalaciones activas del Frente Batalla, Tiendas Batalla o Colina Desafío.
func (m *FrontierManager) InBattleFrontierFacility() bool {
	if m == nil {
		return false
	}
	if m.InBattlePyramid() || m.InBattlePike() || m.InTrainerHill() || m.InSlateportBattleTent() {
		return true
	}
	if m.State != nil && m.State.ChallengeStatus != 0 {
		return true
	}
	return false
}

// IsTrainerHillActive satisface world/state.FrontierWorldPort.
func (m *FrontierManager) IsTrainerHillActive() bool {
	return m.InTrainerHillChallenge()
}

// FrontierTrainerSightRange devuelve el rango de visión del entrenador en Colina Desafío
// (o false para usar la lógica estándar de overworld).
func (m *FrontierManager) FrontierTrainerSightRange(localID uint8) (uint8, bool) {
	return m.GetTrainerHillSightRange(localID)
}

// --- Implementación de player.FrontierPlayerPort ---

// CardBattlePoints devuelve el total de PB registrados para la Ficha de Entrenador.
func (m *FrontierManager) CardBattlePoints() uint16 {
	if m == nil || m.State == nil {
		return 0
	}
	return m.State.CardBattlePoints
}

// ClearFrontierRecord reinicia el registro del Frente Batalla al iniciar una nueva partida
// (PBH: ClearFrontierRecord en src/new_game.c).
func (m *FrontierManager) ClearFrontierRecord() {
	if m == nil {
		return
	}
	fresh := NewBattleFrontierState()
	if m.State != nil {
		*m.State = *fresh
	} else {
		m.State = fresh
	}
}

// --- Registro de Specials de P10 en scriptvm ---

// RegisterFrontierSpecials conecta todos los specials del Frente Batalla, Tiendas Batalla,
// Aprendiz y Colina Desafío en el registro de ScriptVM del servidor.
func RegisterFrontierSpecials(reg *scriptvm.HandlerRegistry, m *FrontierManager) {
	if reg == nil || m == nil {
		return
	}
	reg.RegisterSpecial(scriptvm.SpecialCallFrontierUtilFunc, func(ctx *scriptvm.ScriptContext) uint16 {
		if ws := m.ws(); ws != nil {
			m.CallFrontierUtilFunc(constants.FrontierUtilFunc(ws.SpecialVar0x8004))
			return ws.SpecialVarResult
		}
		return 0
	})
	reg.RegisterSpecial(scriptvm.SpecialCallBattleTowerFunc, func(ctx *scriptvm.ScriptContext) uint16 {
		if ws := m.ws(); ws != nil {
			m.CallBattleTowerFunc(constants.BattleTowerFunc(ws.SpecialVar0x8004))
			return ws.SpecialVarResult
		}
		return 0
	})
	reg.RegisterSpecial(scriptvm.SpecialCallBattleDomeFunction, func(ctx *scriptvm.ScriptContext) uint16 {
		if ws := m.ws(); ws != nil {
			m.CallBattleDomeFunction(constants.BattleDomeFunc(ws.SpecialVar0x8004))
			return ws.SpecialVarResult
		}
		return 0
	})
	reg.RegisterSpecial(scriptvm.SpecialCallBattlePalaceFunction, func(ctx *scriptvm.ScriptContext) uint16 {
		if ws := m.ws(); ws != nil {
			m.CallBattlePalaceFunction(constants.BattlePalaceFunc(ws.SpecialVar0x8004))
			return ws.SpecialVarResult
		}
		return 0
	})
	reg.RegisterSpecial(scriptvm.SpecialCallBattleArenaFunction, func(ctx *scriptvm.ScriptContext) uint16 {
		if ws := m.ws(); ws != nil {
			m.CallBattleArenaFunction(constants.BattleArenaFunc(ws.SpecialVar0x8004))
			return ws.SpecialVarResult
		}
		return 0
	})
	reg.RegisterSpecial(scriptvm.SpecialCallBattleFactoryFunction, func(ctx *scriptvm.ScriptContext) uint16 {
		if ws := m.ws(); ws != nil {
			m.CallBattleFactoryFunction(constants.BattleFactoryFunc(ws.SpecialVar0x8004))
			return ws.SpecialVarResult
		}
		return 0
	})
	reg.RegisterSpecial(scriptvm.SpecialCallBattlePikeFunction, func(ctx *scriptvm.ScriptContext) uint16 {
		if ws := m.ws(); ws != nil {
			m.CallBattlePikeFunction(constants.BattlePikeFunc(ws.SpecialVar0x8004))
			return ws.SpecialVarResult
		}
		return 0
	})
	reg.RegisterSpecial(scriptvm.SpecialCallBattlePyramidFunction, func(ctx *scriptvm.ScriptContext) uint16 {
		if ws := m.ws(); ws != nil {
			m.CallBattlePyramidFunction(constants.BattlePyramidFunc(ws.SpecialVar0x8004))
			return ws.SpecialVarResult
		}
		return 0
	})
	reg.RegisterSpecial(scriptvm.SpecialCallVerdanturfTentFunction, func(ctx *scriptvm.ScriptContext) uint16 {
		if ws := m.ws(); ws != nil {
			m.CallVerdanturfTentFunction(constants.VerdanturfTentFunc(ws.SpecialVar0x8004))
			return ws.SpecialVarResult
		}
		return 0
	})
	reg.RegisterSpecial(scriptvm.SpecialCallFallarborTentFunction, func(ctx *scriptvm.ScriptContext) uint16 {
		if ws := m.ws(); ws != nil {
			m.CallFallarborTentFunction(constants.FallarborTentFunc(ws.SpecialVar0x8004))
			return ws.SpecialVarResult
		}
		return 0
	})
	reg.RegisterSpecial(scriptvm.SpecialCallSlateportTentFunction, func(ctx *scriptvm.ScriptContext) uint16 {
		if ws := m.ws(); ws != nil {
			m.CallSlateportTentFunction(constants.SlateportTentFunc(ws.SpecialVar0x8004))
			return ws.SpecialVarResult
		}
		return 0
	})
	reg.RegisterSpecial(scriptvm.SpecialCallApprenticeFunction, func(ctx *scriptvm.ScriptContext) uint16 {
		if ws := m.ws(); ws != nil {
			m.CallApprenticeFunction(constants.ApprenticeFunc(ws.SpecialVar0x8004))
			return ws.SpecialVarResult
		}
		return 0
	})
	reg.RegisterSpecial(scriptvm.SpecialCallTrainerHillFunction, func(ctx *scriptvm.ScriptContext) uint16 {
		if ws := m.ws(); ws != nil {
			m.CallTrainerHillFunction(constants.TrainerHillFunc(ws.SpecialVar0x8004))
			return ws.SpecialVarResult
		}
		return 0
	})
	reg.RegisterSpecial(scriptvm.SpecialGiveFrontierBattlePoints, func(ctx *scriptvm.ScriptContext) uint16 {
		if ws := m.ws(); ws != nil {
			m.GiveFrontierBattlePoints(ws.SpecialVar0x8004)
		}
		return 0
	})
	reg.RegisterSpecial(scriptvm.SpecialTakeFrontierBattlePoints, func(ctx *scriptvm.ScriptContext) uint16 {
		if ws := m.ws(); ws != nil {
			m.TakeFrontierBattlePoints(ws.SpecialVar0x8004)
		}
		return 0
	})
	reg.RegisterSpecial(scriptvm.SpecialGetFrontierBattlePoints, func(ctx *scriptvm.ScriptContext) uint16 {
		if m.State != nil {
			if ws := m.ws(); ws != nil {
				ws.SpecialVarResult = m.State.BattlePoints
			}
			return m.State.BattlePoints
		}
		return 0
	})
	reg.RegisterSpecial(scriptvm.SpecialGetBattleTowerSinglesStreak, func(ctx *scriptvm.ScriptContext) uint16 {
		if m.State != nil {
			if ws := m.ws(); ws != nil {
				ws.SpecialVarResult = m.State.TowerSinglesStreak
			}
			return m.State.TowerSinglesStreak
		}
		return 0
	})
	reg.RegisterSpecial(scriptvm.SpecialTryStoreHeldItemsInPyramidBag, func(ctx *scriptvm.ScriptContext) uint16 {
		return m.TryStoreHeldItemsInPyramidBag()
	})
	reg.RegisterSpecial(scriptvm.SpecialGetBattlePyramidHint, func(ctx *scriptvm.ScriptContext) uint16 {
		localID := uint8(1)
		if ws := m.ws(); ws != nil && ws.SpecialVarLastTalked > 0 {
			localID = uint8(ws.SpecialVarLastTalked)
		}
		hintType, val := m.GetPyramidPostBattleHint(localID)
		res := uint16(hintType)<<8 | uint16(val)
		if ws := m.ws(); ws != nil {
			ws.SpecialVarResult = res
		}
		return res
	})
	reg.RegisterSpecial(scriptvm.SpecialPlayerNotAtTrainerHillEntrance, func(ctx *scriptvm.ScriptContext) uint16 {
		notAtEntrance := m.GetCurrentTrainerHillMapID() != constants.TrainerHillEntrance
		res := boolToU16(notAtEntrance)
		if ws := m.ws(); ws != nil {
			ws.SpecialVarResult = res
		}
		return res
	})
	reg.RegisterSpecial(scriptvm.SpecialTryHideBattleTowerReporter, func(ctx *scriptvm.ScriptContext) uint16 {
		return 0
	})
}
