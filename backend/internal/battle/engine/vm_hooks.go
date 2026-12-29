// PBH Ref: src/battle_util.c:1304-1365 (BattleScriptPush/Pop/Call/Execute), src/battle_main.c (Engine runtime)
package engine

import (
	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
)

// Engine ejecuta la máquina de estados autoritativa de combate sobre un *state.BattleState.
type Engine struct {
	S *state.BattleState

	// BypassPlayerBagChecks permite replicar el modo #if TESTING de PBH en pruebas automatizadas
	// (p. ej. activar Mega/Z/Dynamax/Tera sin requerir el objeto clave en mochila ni flag de overworld).
	BypassPlayerBagChecks bool

	// Hooks internos de M3/M4 que se conectarán al añadir la VM completa y los pipelines de resolución.
	// Si son nil (durante M2 aislado), ejecutan transición segura por defecto.
	ScriptStepHook   func(e *Engine)
	SwitchInHook     func(e *Engine) bool
	EndTurnHook      func(e *Engine) bool
	AttackCancelHook func(e *Engine) bool
	MoveEndHook      func(e *Engine) bool

	// Acción confirmada mientras se espera sub-selección (movimiento/objeto/cambio) del actor humano.
	hasPendingAction [constants.MaxBattlersCount]bool
	pendingAction    [constants.MaxBattlersCount]state.BattleAction
}

// NewEngine crea un motor de combate vinculado al BattleState indicado.
func NewEngine(s *state.BattleState) *Engine {
	return &Engine{S: s}
}

// --- Helpers seguros hacia WorldPort ---

func (e *Engine) worldFlagGet(flag constants.FlagID) bool {
	if flag == 0 || e.S.World == nil {
		return false
	}
	return e.S.World.FlagGet(flag)
}

func (e *Engine) worldFlagClear(flag constants.FlagID) {
	if flag != 0 && e.S.World != nil {
		e.S.World.FlagClear(flag)
	}
}

// --- Pilas de scripts y callbacks (PBH: src/battle_util.c:1304-1365) ---

// BattleScriptPush apila un cursor de script en ScriptsStack (PBH: BattleScriptPush).
func (e *Engine) BattleScriptPush(cursor state.ScriptCursor) {
	st := &e.S.ScriptsStack
	if int(st.Size) >= len(st.Ptr) {
		return
	}
	st.Ptr[st.Size] = cursor
	st.Size++
}

// BattleScriptPushCursor apila el cursor actual de ScriptCursor (PBH: BattleScriptPushCursor).
func (e *Engine) BattleScriptPushCursor() {
	e.BattleScriptPush(e.S.ScriptCursor)
}

// BattleScriptCall apila el cursor actual y salta al inicio de scriptID (PBH: BattleScriptCall).
func (e *Engine) BattleScriptCall(scriptID state.ScriptID) {
	e.BattleScriptPushCursor()
	e.setCursorScript(scriptID)
}

// BattleScriptPop desapila el último cursor de script hacia ScriptCursor (PBH: BattleScriptPop).
func (e *Engine) BattleScriptPop() {
	st := &e.S.ScriptsStack
	if st.Size != 0 {
		st.Size--
		e.S.ScriptCursor = st.Ptr[st.Size]
	}
}

// PushCallback apila BattleMainFunc actual en CallbackStack (PBH: BattleScriptPushCursorAndCallback / BattleScriptExecute).
func (e *Engine) PushCallback(fn func()) {
	cb := &e.S.CallbackStack
	if int(cb.Size) >= len(cb.Func) {
		return
	}
	cb.Func[cb.Size] = fn
	cb.Size++
}

// PopCallback restaura el callback superior de CallbackStack hacia BattleMainFunc.
func (e *Engine) PopCallback() {
	cb := &e.S.CallbackStack
	if cb.Size != 0 {
		cb.Size--
		e.S.BattleMainFunc = cb.Func[cb.Size]
	}
}

// BattleScriptExecute guarda BattleMainFunc, carga scriptID y cambia el bucle al ejecutor de scripts
// (terminado por Cmd_end2 -> PopCallback; PBH: BattleScriptExecute en src/battle_util.c:1330-1337).
func (e *Engine) BattleScriptExecute(scriptID state.ScriptID) {
	e.setCursorScript(scriptID)
	e.PushCallback(e.S.BattleMainFunc)
	e.S.BattleMainFunc = e.RunBattleScriptCommandsPopCallbacksStack
}

// BattleScriptPushCursorAndCallback apila tanto el cursor actual como BattleMainFunc y salta a scriptID
// (terminado por Cmd_end3 -> BattleScriptPop + PopCallback; PBH: BattleScriptPushCursorAndCallback).
func (e *Engine) BattleScriptPushCursorAndCallback(scriptID state.ScriptID) {
	e.BattleScriptCall(scriptID)
	e.PushCallback(e.S.BattleMainFunc)
	e.S.BattleMainFunc = e.RunBattleScriptCommands
}

// RunBattleScriptCommands ejecuta una instrucción del script activo cuando no hay entrada pendiente
// (PBH: RunBattleScriptCommands en src/battle_main.c).
func (e *Engine) RunBattleScriptCommands() {
	if e.S.PendingInput != nil || e.S.ControllerExecFlags != 0 {
		return
	}
	if e.ScriptStepHook != nil {
		e.ScriptStepHook(e)
		return
	}
	e.StepScriptInstruction()
}

// RunBattleScriptCommandsPopCallbacksStack ejecuta un script disparado por BattleScriptExecute
// (PBH: RunBattleScriptCommands_PopCallbacksStack en src/battle_main.c).
func (e *Engine) RunBattleScriptCommandsPopCallbacksStack() {
	if e.S.PendingInput != nil || e.S.ControllerExecFlags != 0 {
		return
	}
	if e.ScriptStepHook != nil {
		e.ScriptStepHook(e)
		return
	}
	e.StepScriptInstruction()
}
