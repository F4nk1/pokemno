// PBH Ref: include/battle_scripts.h, asm/macros/battle_script.inc
// Tipos base de la representación IR simbólica sin punteros crudos para la VM de scripts de batalla.
// Las constantes completas de ScriptID (1,387 etiquetas) y NativeFuncID (179+ BS_*) se generan
// deterministamente en script_ids_gen.go mediante tools/pbh-battle-scripts.
package state

import "github.com/F4nk1/pokemno/backend/internal/constants"

// ScriptID identifica simbólicamente cada etiqueta BattleScript_* de data/battle_scripts_{1,2}.s
// (PBH: include/battle_scripts.h).
type ScriptID uint16

// ScriptNone representa un script nulo / inexistente (equivalente a NULL en PBH).
const ScriptNone ScriptID = 0

// InvalidPC marca un destino de salto ausente (NULL) en ScriptInstr.TargetPC / Target2PC.
const InvalidPC uint32 = 0xFFFFFFFF

// NativeFuncID identifica simbólicamente cada función BS_* invocada por B_SCR_OP_CALLNATIVE.
type NativeFuncID uint16

// NativeNone indica que la instrucción no invoca una función callnative.
const NativeNone NativeFuncID = 0

// ScriptVarID identifica simbólicamente cada variable de memoria accedida por opcodes de
// lectura/escritura (setbyte/addbyte/subbyte/copybyte/copyarray/orword/bicword/jumpifbyte/etc.)
// sin usar punteros de memoria crudos de GBA.
type ScriptVarID uint8

const (
	VarNone               ScriptVarID = iota
	VarNoop                           // Registros gráficos GBA descartados en servidor (p. ej. gBattle_BG2_X)
	VarZero                           // sZero: constante de solo lectura 0 (battle_scripts_1.s)
	VarBattleComm0                    // gBattleCommunication[0]
	VarBattleComm1                    // gBattleCommunication[1] (gBattleCommunication + 1)
	VarBattleComm2                    // gBattleCommunication[2]
	VarBattleComm3                    // gBattleCommunication[3]
	VarBattleComm4                    // gBattleCommunication[4]
	VarMultistringChooser             // cMULTISTRING_CHOOSER (gBattleCommunication[5])
	VarMissType                       // cMISS_TYPE (gBattleCommunication[6])
	VarMsgDisplay                     // gBattleCommunication[7]
	VarBattleOutcome
	VarBattleTypeFlags
	VarBattleWeather
	VarBattlerAbility
	VarBattlerAttacker
	VarBattlerFainted
	VarBattlerTarget
	VarBattlersCount
	VarBattlersBySpeed
	VarChosenMove
	VarCurrentMove
	VarEffectBattler
	VarFieldStatuses
	VarHitMarker
	VarLastUsedAbility
	VarNumSafariBalls
	VarBattleTextBuff1
	VarTrainerBattleParamOpponentA // gTrainerBattleParameter + 2 (opponentA)
	VarSAbilityOverwrite
	VarSAbilityOverwriteHi
	VarSBattler
	VarSBattleStyle
	VarSBerryOverride
	VarSBAnimArg1
	VarSBAnimArg2
	VarSBAnimTargetsHit
	VarSBAnimTurn
	VarSExpCatch
	VarSFixedAbilityPopup
	VarSGiveExpState
	VarSIllusionNickHack
	VarSLearnMoveState
	VarSLvlBoxState
	VarSMonCaught
	VarSMoveEffect
	VarSMoveEffectHi
	VarSMoveEndState
	VarSMultihitString
	VarSSavedBattler
	VarSSavedStatChanger
	VarSShiftSwitched
	VarSStatChanger
	VarSStatAnimPlayed
	VarSStickyWebStatDrop
	VarSSwitchCase
)

// ScriptConfigCond identifica las condiciones .if configurables en tiempo de ejecución
// presentes en data/battle_scripts_1.s (evaluadas contra BattleState.BattleCfg).
type ScriptConfigCond uint8

const (
	CfgCondNone                ScriptConfigCond = iota
	CfgCondDreamEaterSubLtGen5                  // B_DREAM_EATER_SUBSTITUTE < GEN_5
	CfgCondStockpileDefsLtGen4                  // B_STOCKPILE_RAISES_DEFS < GEN_4
	CfgCondDarkVoidFailGeGen7                   // B_DARK_VOID_FAIL >= GEN_7
	CfgCondChargeSpDefGeGen5                    // B_CHARGE_SPDEF_RAISE >= GEN_5
	CfgCondSkillSwapGeGen4                      // B_SKILL_SWAP >= GEN_4
	CfgCondWhiteoutMoneyGeGen4                  // B_WHITEOUT_MONEY >= GEN_4
	CfgCondAskMoveConfirmation                  // P_ASK_MOVE_CONFIRMATION == TRUE
)

// ScriptCursor es el Program Counter simbólico de la VM de scripts de batalla (PBH: gBattlescriptCurrInstr).
// Cuando AbsPC != InvalidPC apunta directamente al índice absoluto en el programa compilado;
// en caso contrario se resuelve al primer paso a partir de Script + PC.
type ScriptCursor struct {
	Script ScriptID
	PC     uint32
	AbsPC  uint32
}

// IsValid indica si el cursor apunta a un script o PC válido.
func (c ScriptCursor) IsValid() bool {
	return c.Script != ScriptNone || (c.AbsPC != 0 && c.AbsPC != InvalidPC)
}

// ScriptInstr representa una instrucción compilada deterministamente desde data/battle_scripts_{1,2}.s.
type ScriptInstr struct {
	Op        constants.BattleScriptOpcode
	NativeID  NativeFuncID
	Target    ScriptID
	TargetPC  uint32
	Target2   ScriptID
	Target2PC uint32
	TableID   StringTableID
	Var1      ScriptVarID
	Var2      ScriptVarID
	Var3      ScriptVarID
	Args      [6]int64
}
