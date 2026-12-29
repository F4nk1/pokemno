// PBH Battle Script Compiler — Compila deterministamente asm/macros/battle_script.inc,
// data/battle_scripts_1.s, data/battle_scripts_2.s y src/data/battle_move_effects.h
// hacia tablas Go IR tipadas (backend/internal/battle/state/script_ids_gen.go y
// backend/internal/battle/engine/scripts_gen.go).
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const invalidPC = uint32(0xFFFFFFFF)

// macroParam describe un parámetro de una macro GAS.
type macroParam struct {
	name       string
	required   bool
	defaultVal string
}

type macroDef struct {
	name   string
	params []macroParam
	body   []string
}

type rawDataKind uint8

const (
	rawByte rawDataKind = iota
	raw2Byte
	raw4Byte
)

type rawDataItem struct {
	kind rawDataKind
	expr string
	src  string
}

type rawInstr struct {
	opExpr string
	items  []rawDataItem
	src    string
	// Para saltos dinámicos de configuración sintetizados desde .if en battle_scripts_1.s
	isSyntheticCfgJump bool
	cfgCondName        string
	cfgJumpIfFalse     bool
	cfgTargetLabel     string
}

type compiledInstr struct {
	opConst    string
	nativeSym  string
	targetLbl  string
	targetPC   uint32
	target2Lb  string
	target2PC  uint32
	tableConst string
	var1Const  string
	var2Const  string
	var3Const  string
	args       [6]int64
	src        string
}

var stringTableMap = map[string]string{
	"gTrainerUsedItemStringIds":             "StrTableTrainerUsedItem",
	"gZEffectStringIds":                     "StrTableZEffect",
	"gMentalHerbCureStringIds":              "StrTableMentalHerbCure",
	"gStartingStatusStringIds":              "StrTableStartingStatus",
	"gTerrainStringIds":                     "StrTableTerrain",
	"gTerrainPreventsStringIds":             "StrTableTerrainPrevents",
	"gHealingWishStringIds":                 "StrTableHealingWish",
	"gDmgHazardsStringIds":                  "StrTableDmgHazards",
	"gSwitchInAbilityStringIds":             "StrTableSwitchInAbility",
	"gMissStringIds":                        "StrTableMiss",
	"gNoEscapeStringIds":                    "StrTableNoEscape",
	"gMoveWeatherChangeStringIds":           "StrTableMoveWeatherChange",
	"gAbilityWeatherChangeStringId":         "StrTableAbilityWeatherChange",
	"gWeatherEndsStringIds":                 "StrTableWeatherEnds",
	"gWeatherTurnStringIds":                 "StrTableWeatherTurn",
	"gSandStormHailDmgStringIds":            "StrTableSandStormHailDmg",
	"gProtectLikeUsedStringIds":             "StrTableProtectLikeUsed",
	"gReflectLightScreenSafeguardStringIds": "StrTableReflectLightScreenSafeguard",
	"gLeechSeedStringIds":                   "StrTableLeechSeed",
	"gRestUsedStringIds":                    "StrTableRestUsed",
	"gUproarOverTurnStringIds":              "StrTableUproarOverTurn",
	"gWokeUpStringIds":                      "StrTableWokeUp",
	"gUproarAwakeStringIds":                 "StrTableUproarAwake",
	"gStatUpStringIds":                      "StrTableStatUp",
	"gStatDownStringIds":                    "StrTableStatDown",
	"gWrappedStringIds":                     "StrTableWrapped",
	"gMistUsedStringIds":                    "StrTableMistUsed",
	"gFocusEnergyUsedStringIds":             "StrTableFocusEnergyUsed",
	"gTransformUsedStringIds":               "StrTableTransformUsed",
	"gSubstituteUsedStringIds":              "StrTableSubstituteUsed",
	"gGotPoisonedStringIds":                 "StrTableGotPoisoned",
	"gGotParalyzedStringIds":                "StrTableGotParalyzed",
	"gFellAsleepStringIds":                  "StrTableFellAsleep",
	"gGotBurnedStringIds":                   "StrTableGotBurned",
	"gGotFrostbiteStringIds":                "StrTableGotFrostbite",
	"gFrostbiteHealedStringIds":             "StrTableFrostbiteHealed",
	"gGotFrozenStringIds":                   "StrTableGotFrozen",
	"gGotDefrostedStringIds":                "StrTableGotDefrosted",
	"gKOFailedStringIds":                    "StrTableKOFailed",
	"gAttractUsedStringIds":                 "StrTableAttractUsed",
	"gAbsorbDrainStringIds":                 "StrTableAbsorbDrain",
	"gSportsUsedStringIds":                  "StrTableSportsUsed",
	"gPartyStatusHealStringIds":             "StrTablePartyStatusHeal",
	"gFutureMoveUsedStringIds":              "StrTableFutureMoveUsed",
	"gBallEscapeStringIds":                  "StrTableBallEscape",
	"gWeatherStartsStringIds":               "StrTableWeatherStarts",
	"gTerrainStartsStringIds":               "StrTableTerrainStarts",
	"gPrimalWeatherBlocksStringIds":         "StrTablePrimalWeatherBlocks",
	"gInobedientStringIds":                  "StrTableInobedient",
	"gSafariReactionStringIds":              "StrTableSafariReaction",
	"gSafariGetNearStringIds":               "StrTableSafariGetNear",
	"gSafariPokeblockResultStringIds":       "StrTableSafariPokeblockResult",
	"CureStatusBerryEffectStringID":         "StrTableCureStatusBerryEffect",
	"gItemSwapStringIds":                    "StrTableItemSwap",
	"gFlashFireStringIds":                   "StrTableFlashFire",
	"gCaughtMonStringIds":                   "StrTableCaughtMon",
	"gRoomsStringIds":                       "StrTableRooms",
	"gStatusConditionsStringIds":            "StrTableStatusConditions",
	"gDamageNonTypesStartStringIds":         "StrTableDamageNonTypesStart",
	"gDamageNonTypesDmgStringIds":           "StrTableDamageNonTypesDmg",
	"gDefogHazardsStringIds":                "StrTableDefogHazards",
	"gSpinHazardsStringIds":                 "StrTableSpinHazards",
	"gZenModeStringIds":                     "StrTableZenMode",
	"gBattlePalaceFlavorTextTable":          "StrTableBattlePalaceFlavor",
}

var scriptVarMap = map[string]string{
	"sZero":                       "VarZero",
	"gBattleCommunication":        "VarBattleComm0",
	"gBattleCommunication + 1":    "VarBattleComm1",
	"gBattleCommunication+1":      "VarBattleComm1",
	"gBattleCommunication + 2":    "VarBattleComm2",
	"gBattleCommunication + 3":    "VarBattleComm3",
	"gBattleCommunication + 4":    "VarBattleComm4",
	"cMULTISTRING_CHOOSER":        "VarMultistringChooser",
	"cMISS_TYPE":                  "VarMissType",
	"gBattleOutcome":              "VarBattleOutcome",
	"gBattleTypeFlags":            "VarBattleTypeFlags",
	"gBattleWeather":              "VarBattleWeather",
	"gBattlerAbility":             "VarBattlerAbility",
	"gBattlerAttacker":            "VarBattlerAttacker",
	"gBattlerFainted":             "VarBattlerFainted",
	"gBattlerTarget":              "VarBattlerTarget",
	"gBattlersCount":              "VarBattlersCount",
	"gBattlersBySpeed":            "VarBattlersBySpeed",
	"gChosenMove":                 "VarChosenMove",
	"gCurrentMove":                "VarCurrentMove",
	"gEffectBattler":              "VarEffectBattler",
	"gFieldStatuses":              "VarFieldStatuses",
	"gHitMarker":                  "VarHitMarker",
	"gLastUsedAbility":            "VarLastUsedAbility",
	"gNumSafariBalls":             "VarNumSafariBalls",
	"gBattleTextBuff1":            "VarBattleTextBuff1",
	"gTrainerBattleParameter + 2": "VarTrainerBattleParamOpponentA",
	"gTrainerBattleParameter+2":   "VarTrainerBattleParamOpponentA",
	"sABILITY_OVERWRITE":          "VarSAbilityOverwrite",
	"sABILITY_OVERWRITE + 1":      "VarSAbilityOverwriteHi",
	"sABILITY_OVERWRITE+1":        "VarSAbilityOverwriteHi",
	"gBattle_BG2_X":               "VarNoop",
	"gBattle_BG2_X + 1":           "VarNoop",
	"gBattle_BG2_X+1":             "VarNoop",
	"sBATTLER":                    "VarSBattler",
	"sBATTLE_STYLE":               "VarSBattleStyle",
	"sBERRY_OVERRIDE":             "VarSBerryOverride",
	"sB_ANIM_ARG1":                "VarSBAnimArg1",
	"sB_ANIM_ARG2":                "VarSBAnimArg2",
	"sB_ANIM_TARGETS_HIT":         "VarSBAnimTargetsHit",
	"sB_ANIM_TURN":                "VarSBAnimTurn",
	"sEXP_CATCH":                  "VarSExpCatch",
	"sFIXED_ABILITY_POPUP":        "VarSFixedAbilityPopup",
	"sGIVEEXP_STATE":              "VarSGiveExpState",
	"sILLUSION_NICK_HACK":         "VarSIllusionNickHack",
	"sLEARNMOVE_STATE":            "VarSLearnMoveState",
	"sLVLBOX_STATE":               "VarSLvlBoxState",
	"sMON_CAUGHT":                 "VarSMonCaught",
	"sMOVE_EFFECT":                "VarSMoveEffect",
	"sMOVE_EFFECT + 1":            "VarSMoveEffectHi",
	"sMOVE_EFFECT+1":              "VarSMoveEffectHi",
	"sMOVEEND_STATE":              "VarSMoveEndState",
	"sMULTIHIT_STRING":            "VarSMultihitString",
	"sSAVED_BATTLER":              "VarSSavedBattler",
	"sSAVED_STAT_CHANGER":         "VarSSavedStatChanger",
	"sSHIFT_SWITCHED":             "VarSShiftSwitched",
	"sSTATCHANGER":                "VarSStatChanger",
	"sSTAT_ANIM_PLAYED":           "VarSStatAnimPlayed",
	"sSTICKY_WEB_STAT_DROP":       "VarSStickyWebStatDrop",
	"sSWITCH_CASE":                "VarSSwitchCase",
}

// Aliases usados por los archivos M2 de backend/internal/battle/engine/ hacia los nombres exactos de PBH.
var m2ScriptAliases = [][2]string{
	{"ScriptDynamaxBegins", "BattleScript_DynamaxBegins"},
	{"ScriptTerastallization", "BattleScript_Terastallization"},
	{"ScriptTeraFormChange", "BattleScript_TeraFormChange"},
	{"ScriptIllusionOffAndTerastallization", "BattleScript_IllusionOffAndTerastallization"},
	{"ScriptZEffectPrintString", "BattleScript_ZEffectPrintString"},
	{"ScriptAllStatsUpZMove", "BattleScript_AllStatsUpZMove"},
	{"ScriptRecoverHPZMove", "BattleScript_RecoverHPZMove"},
	{"ScriptStatUpZMove", "BattleScript_StatUpZMove"},
	{"ScriptMegaEvolution", "BattleScript_MegaEvolution"},
	{"ScriptWishMegaEvolution", "BattleScript_WishMegaEvolution"},
	{"ScriptUltraBurst", "BattleScript_UltraBurst"},
	{"ScriptAbilityRaisesDefenderStat", "BattleScript_AbilityRaisesDefenderStat"},
	{"ScriptAlreadyPoisoned", "BattleScript_AlreadyPoisoned"},
	{"ScriptAlreadyParalyzed", "BattleScript_AlreadyParalyzed"},
	{"ScriptAlreadyBurned", "BattleScript_AlreadyBurned"},
	{"ScriptAlreadyAsleep", "BattleScript_AlreadyAsleep"},
	{"ScriptCantMakeAsleep", "BattleScript_CantMakeAsleep"},
	{"ScriptSleepClauseBlocked", "BattleScript_SleepClauseBlocked"},
	{"ScriptElectricTerrainPrevents", "BattleScript_ElectricTerrainPrevents"},
	{"ScriptMistyTerrainPrevents", "BattleScript_MistyTerrainPrevents"},
	{"ScriptNotAffected", "BattleScript_NotAffected"},
	{"ScriptImmunityProtected", "BattleScript_ImmunityProtected"},
	{"ScriptAbilityProtectsDoesntAffect", "BattleScript_AbilityProtectsDoesntAffect"},
	{"ScriptPrintAbilityMadeIneffective", "BattleScript_PrintAbilityMadeIneffective"},
	{"ScriptFlowerVeilProtects", "BattleScript_FlowerVeilProtects"},
	{"ScriptSafeguardProtected", "BattleScript_SafeguardProtected"},
	{"ScriptButItFailed", "BattleScript_ButItFailed"},
	{"ScriptSoundproofProtected", "BattleScript_SoundproofProtected"},
	{"ScriptGoodAsGoldActivates", "BattleScript_GoodAsGoldActivates"},
	{"ScriptMonMadeMoveUseless", "BattleScript_MonMadeMoveUseless"},
	{"ScriptMoveHPDrain", "BattleScript_MoveHPDrain"},
	{"ScriptMoveStatDrain", "BattleScript_MoveStatDrain"},
	{"ScriptFlashFireBoost", "BattleScript_FlashFireBoost"},
	{"ScriptIllusionOff", "BattleScript_IllusionOff"},
	{"ScriptWeatherFaded", "BattleScript_WeatherFaded"},
	{"ScriptWeatherContinues", "BattleScript_WeatherContinues"},
	{"ScriptMoveUsedWokeUp", "BattleScript_MoveUsedWokeUp"},
	{"ScriptMoveUsedIsAsleep", "BattleScript_MoveUsedIsAsleep"},
	{"ScriptMoveUsedIsFrozen", "BattleScript_MoveUsedIsFrozen"},
	{"ScriptBattlerDefrosted", "BattleScript_BattlerDefrosted"},
	{"ScriptFirstTurnSwitchInEvents", "BattleScript_FirstTurnSwitchInEvents"},
	{"ScriptQuickClawActivation", "BattleScript_QuickClawActivation"},
	{"ScriptQuickDrawActivation", "BattleScript_QuickDrawActivation"},
	{"ScriptCustapBerryActivation", "BattleScript_CustapBerryActivation"},
	{"ScriptFocusPunchSetUp", "BattleScript_FocusPunchSetUp"},
	{"ScriptBeakBlastSetUp", "BattleScript_BeakBlastSetUp"},
	{"ScriptShellTrapSetUp", "BattleScript_ShellTrapSetUp"},
	{"ScriptActionSwitch", "BattleScript_ActionSwitch"},
	{"ScriptRanAwayUsingMonAbility", "BattleScript_RanAwayUsingMonAbility"},
	{"ScriptSmokeBallEscape", "BattleScript_SmokeBallEscape"},
	{"ScriptGotAwaySafely", "BattleScript_GotAwaySafely"},
	{"ScriptPrintFailedToRunString", "BattleScript_PrintFailedToRunString"},
	{"ScriptNoMovesLeft", "BattleScript_NoMovesLeft"},
	{"ScriptBattleWon", "BattleScript_LocalTrainerBattleWon"},
	{"ScriptBattleLost", "BattleScript_LocalBattleLost"},
	{"ScriptLinkBattleWonOrLost", "BattleScript_LinkBattleWonOrLost"},
	{"ScriptPayDayMoneyAndPickUpItems", "BattleScript_PayDayMoneyAndPickUpItems"},
	{"ScriptLocalBattleLost", "BattleScript_LocalBattleLost"},
	{"ScriptBattleUseItem", "BattleScript_ItemRestoreHP"},
	{"ScriptBallThrow", "BattleScript_BallThrow"},
	{"ScriptBallThrowByWally", "BattleScript_BallThrowByWally"},
	{"ScriptSafariBallThrow", "BattleScript_SafariBallThrow"},
	{"ScriptSafariThrowPokeblock", "BattleScript_ActionThrowPokeblock"},
	{"ScriptSafariGoNear", "BattleScript_ActionGetNear"},
	{"ScriptSafariWatchesCarefully", "BattleScript_ActionWatchesCarefully"},
	{"ScriptMoveEnd", "BattleScript_MoveEnd"},
	{"ScriptThrashConfuses", "BattleScript_ThrashConfuses"},
	{"ScriptWildMonFled", "BattleScript_WildMonFled"},
	{"ScriptFrontierTrainerBattleWon", "BattleScript_FrontierTrainerBattleWon"},
	{"ScriptLocalTrainerBattleWon", "BattleScript_LocalTrainerBattleWon"},
	{"ScriptPrintPlayerForfeited", "BattleScript_PrintPlayerForfeited"},
	{"ScriptForfeitBattleGaveMoney", "BattleScript_ForfeitBattleGaveMoney"},
	{"ScriptPrintPlayerForfeitedLinkBattle", "BattleScript_PrintPlayerForfeitedLinkBattle"},
	{"ScriptFrontierLinkBattleLost", "BattleScript_FrontierLinkBattleLost"},
	{"ScriptMoveUsedLoafingAround", "BattleScript_MoveUsedLoafingAround"},
	{"ScriptTotemVar", "BattleScript_TotemVar"},
	{"ScriptArenaTurnBeginning", "BattleScript_ArenaTurnBeginning"},
	{"ScriptPalacePrintFlavorText", "BattleScript_PalacePrintFlavorText"},
}

func main() {
	pbhDir := flag.String("pbh", "/home/f4nk1/Projects/Pokeemerald-Base-Hispana", "Ruta al repositorio local Pokeemerald-Base-Hispana")
	outState := flag.String("out-state", "backend/internal/battle/state/script_ids_gen.go", "Archivo Go generado en battle/state")
	outEngine := flag.String("out-engine", "backend/internal/battle/engine/scripts_gen.go", "Archivo Go generado en battle/engine")
	opcodesGo := flag.String("opcodes-go", "backend/internal/constants/battle_script_commands.go", "Archivo Go de opcodes BattleScriptOpcode")
	checkMode := flag.Bool("check", false, "Verifica que los archivos generados coincidan byte-a-byte sin sobreescribir")
	flag.Parse()

	if err := run(*pbhDir, *outState, *outEngine, *opcodesGo, *checkMode); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(pbhDir, outStatePath, outEnginePath, opcodesGoPath string, checkMode bool) error {
	// 1. Cargar constantes C/ASM desde los headers de PBH y constantes Go de opcodes.
	consts, err := loadPBHConstants(pbhDir)
	if err != nil {
		return fmt.Errorf("cargando constantes PBH: %w", err)
	}

	// Mapa B_SCR_OP_* -> nombre constante Go en backend/internal/constants/battle_script_commands.go
	opGoNames, err := loadGoOpcodeNames(opcodesGoPath, consts)
	if err != nil {
		return fmt.Errorf("cargando nombres Go de opcodes: %w", err)
	}

	// 2. Parsear macros de asm/macros/battle_script.inc
	macros, err := parseMacros(filepath.Join(pbhDir, "asm/macros/battle_script.inc"))
	if err != nil {
		return fmt.Errorf("parseando battle_script.inc: %w", err)
	}

	// 3. Expandir data/battle_scripts_1.s y data/battle_scripts_2.s a flujo plano de instrucciones + etiquetas + tablas
	exp := newExpander(macros, consts)
	if err := exp.expandFile(filepath.Join(pbhDir, "data/battle_scripts_1.s")); err != nil {
		return fmt.Errorf("expandiendo battle_scripts_1.s: %w", err)
	}
	if err := exp.expandFile(filepath.Join(pbhDir, "data/battle_scripts_2.s")); err != nil {
		return fmt.Errorf("expandiendo battle_scripts_2.s: %w", err)
	}

	// 4. Parsear src/data/battle_move_effects.h para el mapa defecto MoveEffect -> ScriptID
	moveEffectScripts, err := parseMoveEffectScripts(filepath.Join(pbhDir, "src/data/battle_move_effects.h"), consts)
	if err != nil {
		return fmt.Errorf("parseando battle_move_effects.h: %w", err)
	}

	// 5. Compilar cada instrucción cruda a compiledInstr validando 100% de símbolos (fail-fast)
	compiled, natives, err := compileProgram(exp, consts, opGoNames)
	if err != nil {
		return fmt.Errorf("compilando programa IR: %w", err)
	}

	// Validar que todos los aliases M2 y las tablas de items/safari/moveEffects existan
	for _, al := range m2ScriptAliases {
		if _, ok := exp.labelPC[al[1]]; !ok {
			return fmt.Errorf("alias M2 %s apunta a etiqueta inexistente %s", al[0], al[1])
		}
	}
	for _, lbl := range exp.itemUsageScripts {
		if _, ok := exp.labelPC[lbl]; !ok {
			return fmt.Errorf("gBattlescriptsForUsingItem apunta a etiqueta inexistente %s", lbl)
		}
	}
	for _, lbl := range exp.safariActionScripts {
		if _, ok := exp.labelPC[lbl]; !ok {
			return fmt.Errorf("gBattlescriptsForSafariActions apunta a etiqueta inexistente %s", lbl)
		}
	}
	for eff, lbl := range moveEffectScripts {
		if _, ok := exp.labelPC[lbl]; !ok {
			return fmt.Errorf("gBattleMoveEffects[%d] apunta a etiqueta inexistente %s", eff, lbl)
		}
	}

	// 6. Construir archivos Go formateados deterministamente
	stateSrc, err := emitStateFile(exp.labelOrder, exp.labelPC, natives)
	if err != nil {
		return fmt.Errorf("emitiendo script_ids_gen.go: %w", err)
	}
	engineSrc, err := emitEngineFile(exp.labelOrder, exp.labelPC, compiled, exp.itemUsageScripts, exp.safariActionScripts, moveEffectScripts, consts)
	if err != nil {
		return fmt.Errorf("emitiendo scripts_gen.go: %w", err)
	}

	if checkMode {
		if err := verifyFile(outStatePath, stateSrc); err != nil {
			return err
		}
		if err := verifyFile(outEnginePath, engineSrc); err != nil {
			return err
		}
		fmt.Printf("OK (--check): %d etiquetas, %d instrucciones, %d nativos BS_*, %d move effects verificados.\n",
			len(exp.labelOrder), len(compiled), len(natives), len(moveEffectScripts))
		return nil
	}

	if err := os.WriteFile(outStatePath, stateSrc, 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(outEnginePath, engineSrc, 0o644); err != nil {
		return err
	}
	fmt.Printf("Generado con éxito: %d etiquetas, %d instrucciones, %d nativos BS_*, %d move effects.\n",
		len(exp.labelOrder), len(compiled), len(natives), len(moveEffectScripts))
	return nil
}

func verifyFile(path string, expected []byte) error {
	actual, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("leyendo %s para --check: %w", path, err)
	}
	hExp := sha256.Sum256(expected)
	hAct := sha256.Sum256(actual)
	if !bytes.Equal(actual, expected) {
		return fmt.Errorf("desajuste en %s (actual=%s, esperado=%s)", path, hex.EncodeToString(hAct[:8]), hex.EncodeToString(hExp[:8]))
	}
	return nil
}

// --- Carga de constantes PBH ---

func loadPBHConstants(pbhDir string) (map[string]int64, error) {
	vals := map[string]int64{
		"TRUE":  1,
		"FALSE": 0,
		"NULL":  0,
	}

	// Lista determinista de headers PBH
	var files []string
	patterns := []string{
		filepath.Join(pbhDir, "include/constants/*.h"),
		filepath.Join(pbhDir, "include/config/*.h"),
	}
	for _, pat := range patterns {
		matches, err := filepath.Glob(pat)
		if err != nil {
			return nil, err
		}
		sort.Strings(matches)
		files = append(files, matches...)
	}
	extra := []string{
		"include/global.h",
		"include/pokemon.h",
		"include/item.h",
		"include/move.h",
		"include/battle.h",
		"include/battle_main.h",
		"include/battle_util.h",
		"include/battle_anim.h",
		"include/battle_script_commands.h",
		"include/battle_ai_main.h",
		"include/battle_setup.h",
		"constants/gba_constants.inc",
		"constants/global.inc",
	}
	for _, rel := range extra {
		p := filepath.Join(pbhDir, rel)
		if _, err := os.Stat(p); err == nil {
			files = append(files, p)
		}
	}

	type pendingDef struct {
		name string
		expr string
	}
	var pending []pendingDef

	reDefine := regexp.MustCompile(`^\s*#define\s+([A-Za-z_][A-Za-z0-9_]*)\s+(.+)$`)
	reEqu := regexp.MustCompile(`^\s*\.equ\s+([A-Za-z_][A-Za-z0-9_]*)\s*,\s*(.+)$`)
	reAssign := regexp.MustCompile(`^\s*([A-Za-z_][A-Za-z0-9_]*)\s*=\s*(.+)$`)

	// Primera pasada: recolectar #define, .equ y enums
	type enumItem struct {
		name      string
		expr      string // vacío si es autoincremental
		prevName  string
		resetZero bool
	}
	var enumItems []enumItem

	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		txt := stripCComments(string(raw))
		// Unir continuaciones de línea con backslash
		txt = strings.ReplaceAll(txt, "\\\n", " ")
		lines := strings.Split(txt, "\n")

		inEnum := false
		enumBraceDepth := 0
		prevEnumName := ""
		firstInEnum := true
		skipFRLG := 0

		for _, line := range lines {
			t := strings.TrimSpace(line)
			if t == "" {
				continue
			}
			// Ignorar bloques exclusivos #if IS_FRLG / #ifdef FIRERED
			if strings.HasPrefix(t, "#if") {
				if strings.Contains(t, "IS_FRLG") && !strings.Contains(t, "!IS_FRLG") && !strings.Contains(t, "IS_FRLG == 0") {
					skipFRLG++
					continue
				}
				if skipFRLG > 0 {
					skipFRLG++
					continue
				}
			} else if strings.HasPrefix(t, "#else") {
				if skipFRLG == 1 {
					skipFRLG = -1 // estamos en la rama else de IS_FRLG (Emerald)
					continue
				}
			} else if strings.HasPrefix(t, "#endif") {
				if skipFRLG > 0 {
					skipFRLG--
					continue
				}
				if skipFRLG == -1 {
					skipFRLG = 0
					continue
				}
			}
			if skipFRLG > 0 {
				continue
			}

			if strings.HasSuffix(f, ".inc") {
				if idx := strings.Index(t, "@"); idx >= 0 {
					t = strings.TrimSpace(t[:idx])
				}
				if m := reEqu.FindStringSubmatch(t); m != nil {
					pending = append(pending, pendingDef{m[1], cleanCExpr(m[2])})
					continue
				}
				if m := reAssign.FindStringSubmatch(t); m != nil {
					pending = append(pending, pendingDef{m[1], cleanCExpr(m[2])})
					continue
				}
				continue
			}

			if m := reDefine.FindStringSubmatch(t); m != nil {
				name := m[1]
				expr := cleanCExpr(m[2])
				if expr != "" && !strings.Contains(expr, "\"") {
					pending = append(pending, pendingDef{name, expr})
				}
				continue
			}

			// Parseo simple de enums C (incluyendo `enum __attribute__((packed))` / `enum PACKED`)
			enumLine := strings.ReplaceAll(t, "__attribute__((packed))", "")
			if !inEnum && (strings.HasPrefix(enumLine, "enum ") || enumLine == "enum" || strings.HasPrefix(enumLine, "enum{") || strings.HasPrefix(enumLine, "typedef enum")) {
				// Evitar declaraciones de prototipos de función que retornan enum
				if !strings.Contains(enumLine, "(") && !strings.Contains(enumLine, ";") {
					inEnum = true
					firstInEnum = true
					prevEnumName = ""
					if strings.Contains(t, "{") {
						enumBraceDepth = 1
						after := t[strings.Index(t, "{")+1:]
						t = after
					} else {
						enumBraceDepth = 0
						continue
					}
				}
			}
			if inEnum {
				if enumBraceDepth == 0 {
					if idx := strings.Index(t, "{"); idx >= 0 {
						enumBraceDepth = 1
						t = t[idx+1:]
					} else {
						if strings.Contains(t, ";") {
							inEnum = false
						}
						continue
					}
				}
				if idx := strings.Index(t, "}"); idx >= 0 {
					t = t[:idx]
					inEnum = false
					enumBraceDepth = 0
				}
				if strings.HasPrefix(strings.TrimSpace(t), "#") {
					continue
				}
				parts := strings.Split(t, ",")
				for _, p := range parts {
					p = strings.TrimSpace(p)
					if p == "" {
						continue
					}
					if eq := strings.Index(p, "="); eq >= 0 {
						nm := strings.TrimSpace(p[:eq])
						ex := cleanCExpr(p[eq+1:])
						if isIdent(nm) {
							enumItems = append(enumItems, enumItem{name: nm, expr: ex})
							prevEnumName = nm
							firstInEnum = false
						}
					} else if isIdent(p) {
						enumItems = append(enumItems, enumItem{name: p, prevName: prevEnumName, resetZero: firstInEnum})
						prevEnumName = p
						firstInEnum = false
					}
				}
			}
		}
	}

	// Constantes de macros con funciones (VOLATILE_DEFINITIONS en include/constants/battle.h, etc.)
	// Extraer VOLATILE_* en orden exacto desde VOLATILE_DEFINITIONS
	if err := extractVolatileEnums(pbhDir, vals); err != nil {
		return nil, err
	}
	// Extraer CONFIG_* desde include/constants/generational_changes.h
	if err := extractConfigTagEnums(pbhDir, vals); err != nil {
		return nil, err
	}

	// Resolución iterativa por punto fijo de enums y #defines
	for pass := 0; pass < 16; pass++ {
		changed := false
		for _, it := range enumItems {
			if _, ok := vals[it.name]; ok {
				continue
			}
			if it.expr != "" {
				if v, ok := evalExpr(it.expr, vals); ok {
					vals[it.name] = v
					changed = true
				}
			} else if it.resetZero {
				vals[it.name] = 0
				changed = true
			} else if pv, ok := vals[it.prevName]; ok {
				vals[it.name] = pv + 1
				changed = true
			}
		}
		for _, d := range pending {
			if _, ok := vals[d.name]; ok {
				continue
			}
			if v, ok := evalExpr(d.expr, vals); ok {
				vals[d.name] = v
				changed = true
			}
		}
		if !changed {
			break
		}
	}

	// Asegurar valores clave de PBH usados en battle_scripts_{1,2}.s
	if _, ok := vals["B_WAIT_TIME_LONG"]; !ok {
		vals["B_WAIT_TIME_LONG"] = 64
	}
	if _, ok := vals["B_WAIT_TIME_MED"]; !ok {
		vals["B_WAIT_TIME_MED"] = 48
	}
	if _, ok := vals["B_WAIT_TIME_SHORT"]; !ok {
		vals["B_WAIT_TIME_SHORT"] = 32
	}
	if _, ok := vals["B_WAIT_TIME_SHORTEST"]; !ok {
		vals["B_WAIT_TIME_SHORTEST"] = 16
	}
	if _, ok := vals["PASSIVE_HP_UPDATE"]; !ok {
		vals["PASSIVE_HP_UPDATE"] = 0
	}
	if _, ok := vals["MOVE_DAMAGE"]; !ok {
		vals["MOVE_DAMAGE"] = 1
	}

	return vals, nil
}

func extractVolatileEnums(pbhDir string, vals map[string]int64) error {
	raw, err := os.ReadFile(filepath.Join(pbhDir, "include/constants/battle.h"))
	if err != nil {
		return err
	}
	re := regexp.MustCompile(`F\(\s*(VOLATILE_[A-Z0-9_]+)\s*,`)
	matches := re.FindAllStringSubmatch(string(raw), -1)
	vals["VOLATILE_NONE"] = 0
	for i, m := range matches {
		vals[m[1]] = int64(i + 1)
	}
	return nil
}

func extractConfigTagEnums(pbhDir string, vals map[string]int64) error {
	raw, err := os.ReadFile(filepath.Join(pbhDir, "include/constants/generational_changes.h"))
	if err != nil {
		return err
	}
	txt := stripCComments(string(raw))
	re := regexp.MustCompile(`F\(\s*([A-Z0-9_]+)\s*,`)
	idx := int64(0)
	seen := map[string]bool{}
	for _, m := range re.FindAllStringSubmatch(txt, -1) {
		nm := "CONFIG_" + m[1]
		if !seen[nm] {
			seen[nm] = true
			vals[nm] = idx
			idx++
		}
	}
	return nil
}

func loadGoOpcodeNames(goPath string, consts map[string]int64) (map[int64]string, error) {
	raw, err := os.ReadFile(goPath)
	if err != nil {
		return nil, err
	}
	re := regexp.MustCompile(`^\s*(BScrOp[A-Za-z0-9_]+)\b`)
	out := map[int64]string{}
	idx := int64(0)
	inConst := false
	for _, line := range strings.Split(string(raw), "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "const (") {
			inConst = true
			continue
		}
		if inConst && t == ")" {
			if idx > 0 {
				break
			}
			inConst = false
			continue
		}
		if inConst {
			if m := re.FindStringSubmatch(t); m != nil {
				out[idx] = m[1]
				idx++
			}
		}
	}
	if len(out) < 200 {
		return nil, fmt.Errorf("solo se encontraron %d opcodes Go en %s", len(out), goPath)
	}
	return out, nil
}

// --- Parseo de macros GAS ---

func parseMacros(path string) (map[string]*macroDef, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	macros := map[string]*macroDef{}
	var cur *macroDef
	for _, line := range strings.Split(string(raw), "\n") {
		clean := stripAsmComment(line)
		t := strings.TrimSpace(clean)
		if t == "" {
			continue
		}
		if strings.HasPrefix(t, ".macro ") || strings.HasPrefix(t, ".macro\t") {
			rest := strings.TrimSpace(t[len(".macro"):])
			fields := splitMacroHeader(rest)
			if len(fields) == 0 {
				return nil, fmt.Errorf("macro sin nombre: %s", line)
			}
			name := strings.TrimRight(fields[0], ",")
			md := &macroDef{name: name}
			for _, p := range fields[1:] {
				p = strings.TrimSpace(strings.TrimRight(p, ","))
				if p == "" {
					continue
				}
				mp := macroParam{}
				if eq := strings.Index(p, "="); eq >= 0 {
					mp.name = strings.TrimSpace(p[:eq])
					mp.defaultVal = strings.TrimSpace(p[eq+1:])
				} else if strings.HasSuffix(p, ":req") {
					mp.name = strings.TrimSuffix(p, ":req")
					mp.required = true
				} else {
					mp.name = p
				}
				md.params = append(md.params, mp)
			}
			cur = md
			continue
		}
		if t == ".endm" {
			if cur != nil {
				macros[cur.name] = cur
				cur = nil
			}
			continue
		}
		if cur != nil {
			cur.body = append(cur.body, t)
		}
	}
	return macros, nil
}

func splitMacroHeader(s string) []string {
	// Separa nombre y parámetros respetando coma o espacios, manteniendo `a=b` junto.
	var res []string
	var buf strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == ',' || c == ' ' || c == '\t' {
			if buf.Len() > 0 {
				res = append(res, buf.String())
				buf.Reset()
			}
		} else {
			buf.WriteByte(c)
		}
	}
	if buf.Len() > 0 {
		res = append(res, buf.String())
	}
	return res
}

// --- Expansión de battle_scripts_{1,2}.s ---

type expander struct {
	macros              map[string]*macroDef
	consts              map[string]int64
	instrs              []rawInstr
	labelPC             map[string]uint32
	labelOrder          []string
	itemUsageScripts    []string
	safariActionScripts []string
	uniqueCounter       int
	pendingDataTable    string
}

func newExpander(macros map[string]*macroDef, consts map[string]int64) *expander {
	return &expander{
		macros:  macros,
		consts:  consts,
		labelPC: map[string]uint32{},
	}
}

func (ex *expander) defineLabel(name string, allowDup bool) {
	if _, exists := ex.labelPC[name]; exists {
		if allowDup {
			return
		}
	}
	ex.labelPC[name] = uint32(len(ex.instrs))
	ex.labelOrder = append(ex.labelOrder, name)
}

func (ex *expander) expandFile(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	lines := strings.Split(string(raw), "\n")
	baseName := filepath.Base(path)

	type ifFrame struct {
		isFRLG       bool
		condName     string
		endLabel     string
		elseLabel    string
		hasElse      bool
		inElse       bool
		isLostEndDup bool
	}
	var ifStack []ifFrame

	for idx := 0; idx < len(lines); idx++ {
		lineNum := idx + 1
		src := fmt.Sprintf("%s:%d", baseName, lineNum)
		clean := stripAsmComment(lines[idx])
		t := strings.TrimSpace(clean)
		if t == "" {
			continue
		}

		// Ignorar directivas C/GAS de cabecera
		if strings.HasPrefix(t, "#include") || strings.HasPrefix(t, ".include") ||
			strings.HasPrefix(t, ".section") || strings.HasPrefix(t, ".align") {
			continue
		}

		// #if IS_FRLG en battle_scripts_2.s
		if strings.HasPrefix(t, "#if ") {
			if strings.Contains(t, "IS_FRLG") {
				ifStack = append(ifStack, ifFrame{isFRLG: true})
				continue
			}
			return fmt.Errorf("%s: directiva #if inesperada: %s", src, t)
		}
		if t == "#endif" {
			if len(ifStack) == 0 {
				return fmt.Errorf("%s: #endif sin #if", src)
			}
			ifStack = ifStack[:len(ifStack)-1]
			continue
		}
		if len(ifStack) > 0 && ifStack[len(ifStack)-1].isFRLG {
			continue
		}

		// .if / .else / .endif dinámicos en battle_scripts_1.s
		if strings.HasPrefix(t, ".if ") {
			condExpr := strings.TrimSpace(t[len(".if "):])
			condName, err := mapTopLevelIfCond(condExpr)
			if err != nil {
				return fmt.Errorf("%s: %w", src, err)
			}
			ex.uniqueCounter++
			uid := ex.uniqueCounter
			elseLbl := fmt.Sprintf("__cfg_else_%d", uid)
			endLbl := fmt.Sprintf("__cfg_end_%d", uid)

			// Caso especial: bloque .if B_WHITEOUT_MONEY >= GEN_4 en battle_scripts_1.s:4179
			// contiene BattleScript_LocalBattleLostEnd:: en ambas ramas.
			isLostEndDup := (condName == "CfgCondWhiteoutMoneyGeGen4" && baseName == "battle_scripts_1.s" && lineNum >= 4175 && lineNum <= 4185)

			ex.instrs = append(ex.instrs, rawInstr{
				isSyntheticCfgJump: true,
				cfgCondName:        condName,
				cfgJumpIfFalse:     true,
				cfgTargetLabel:     elseLbl,
				src:                src,
			})
			ifStack = append(ifStack, ifFrame{
				condName:     condName,
				elseLabel:    elseLbl,
				endLabel:     endLbl,
				isLostEndDup: isLostEndDup,
			})
			continue
		}
		if t == ".else" {
			if len(ifStack) == 0 {
				return fmt.Errorf("%s: .else sin .if", src)
			}
			top := &ifStack[len(ifStack)-1]
			top.hasElse = true
			top.inElse = true
			// Al final de la rama true, saltar al endLabel
			ex.emitLine("goto "+top.endLabel, src, nil)
			ex.defineLabel(top.elseLabel, true)
			continue
		}
		if t == ".endif" {
			if len(ifStack) == 0 {
				return fmt.Errorf("%s: .endif sin .if", src)
			}
			top := ifStack[len(ifStack)-1]
			ifStack = ifStack[:len(ifStack)-1]
			if !top.hasElse {
				ex.defineLabel(top.elseLabel, true)
			}
			ex.defineLabel(top.endLabel, true)
			continue
		}

		// Etiquetas globales / locales
		if strings.HasSuffix(t, "::") || strings.HasSuffix(t, ":") {
			lbl := strings.TrimRight(t, ":")
			// Tablas de punteros en battle_scripts_2.s
			if lbl == "gBattlescriptsForUsingItem" || lbl == "gBattlescriptsForSafariActions" {
				ex.pendingDataTable = lbl
				continue
			}
			// sZero: .byte 0 en battle_scripts_1.s (es dato, no código)
			if lbl == "sZero" {
				ex.pendingDataTable = "sZero"
				continue
			}
			ex.pendingDataTable = ""

			// En la rama .else de B_WHITEOUT_MONEY (línea 4195), BattleScript_LocalBattleLostEnd::
			// ya fue definida en la rama .if (línea 4186). Redirigimos la versión .if si < GEN_4.
			if len(ifStack) > 0 && ifStack[len(ifStack)-1].isLostEndDup && lbl == "BattleScript_LocalBattleLostEnd" {
				top := ifStack[len(ifStack)-1]
				if !top.inElse {
					ex.defineLabel(lbl, false)
					// Al entrar a BattleScript_LocalBattleLostEnd desde fuera, si B_WHITEOUT_MONEY < GEN_4 saltar a end2 (.else)
					ex.instrs = append(ex.instrs, rawInstr{
						isSyntheticCfgJump: true,
						cfgCondName:        "CfgCondWhiteoutMoneyGeGen4",
						cfgJumpIfFalse:     true,
						cfgTargetLabel:     "__local_battle_lost_end_gen3",
						src:                src,
					})
				} else {
					ex.defineLabel("__local_battle_lost_end_gen3", false)
				}
				continue
			}

			ex.defineLabel(lbl, false)
			continue
		}

		// Datos crudos de tablas (gBattlescriptsForUsingItem, gBattlescriptsForSafariActions, sZero)
		if ex.pendingDataTable != "" {
			if ex.pendingDataTable == "sZero" && strings.HasPrefix(t, ".byte") {
				ex.pendingDataTable = ""
				continue
			}
			if strings.HasPrefix(t, ".4byte ") {
				sym := strings.TrimSpace(t[len(".4byte "):])
				if ex.pendingDataTable == "gBattlescriptsForUsingItem" {
					ex.itemUsageScripts = append(ex.itemUsageScripts, sym)
				} else if ex.pendingDataTable == "gBattlescriptsForSafariActions" {
					ex.safariActionScripts = append(ex.safariActionScripts, sym)
				}
				continue
			}
		}

		if err := ex.emitLine(t, src, nil); err != nil {
			return err
		}
	}

	return nil
}

func mapTopLevelIfCond(expr string) (string, error) {
	norm := strings.Join(strings.Fields(expr), " ")
	switch norm {
	case "B_DREAM_EATER_SUBSTITUTE < GEN_5":
		return "CfgCondDreamEaterSubLtGen5", nil
	case "B_STOCKPILE_RAISES_DEFS < GEN_4":
		return "CfgCondStockpileDefsLtGen4", nil
	case "B_DARK_VOID_FAIL >= GEN_7":
		return "CfgCondDarkVoidFailGeGen7", nil
	case "B_CHARGE_SPDEF_RAISE >= GEN_5":
		return "CfgCondChargeSpDefGeGen5", nil
	case "B_SKILL_SWAP >= GEN_4":
		return "CfgCondSkillSwapGeGen4", nil
	case "B_WHITEOUT_MONEY >= GEN_4":
		return "CfgCondWhiteoutMoneyGeGen4", nil
	case "P_ASK_MOVE_CONFIRMATION == TRUE":
		return "CfgCondAskMoveConfirmation", nil
	default:
		return "", fmt.Errorf("condición .if no reconocida: %q", expr)
	}
}

func (ex *expander) emitLine(line, src string, localScope map[string]int64) error {
	t := strings.TrimSpace(line)
	if t == "" || strings.HasPrefix(t, ".warning") {
		return nil
	}

	// Directivas crudas emitidas por macros expandidas
	if strings.HasPrefix(t, ".byte ") || strings.HasPrefix(t, ".byte\t") {
		expr := strings.TrimSpace(t[len(".byte"):])
		if strings.HasPrefix(expr, "B_SCR_OP_") {
			ex.instrs = append(ex.instrs, rawInstr{opExpr: expr, src: src})
			return nil
		}
		if len(ex.instrs) == 0 {
			return fmt.Errorf("%s: .byte fuera de instrucción: %s", src, t)
		}
		ex.instrs[len(ex.instrs)-1].items = append(ex.instrs[len(ex.instrs)-1].items, rawDataItem{kind: rawByte, expr: resolveLocalExpr(expr, localScope), src: src})
		return nil
	}
	if strings.HasPrefix(t, ".2byte ") || strings.HasPrefix(t, ".2byte\t") {
		expr := strings.TrimSpace(t[len(".2byte"):])
		ex.instrs[len(ex.instrs)-1].items = append(ex.instrs[len(ex.instrs)-1].items, rawDataItem{kind: raw2Byte, expr: resolveLocalExpr(expr, localScope), src: src})
		return nil
	}
	if strings.HasPrefix(t, ".4byte ") || strings.HasPrefix(t, ".4byte\t") {
		expr := strings.TrimSpace(t[len(".4byte"):])
		ex.instrs[len(ex.instrs)-1].items = append(ex.instrs[len(ex.instrs)-1].items, rawDataItem{kind: raw4Byte, expr: resolveLocalExpr(expr, localScope), src: src})
		return nil
	}

	// Etiquetas reescritas dentro de una macro expandida
	if strings.HasSuffix(t, ":") {
		lbl := strings.TrimRight(t, ":")
		ex.defineLabel(lbl, true)
		return nil
	}

	// Invocación de macro
	cmd, argStr := splitFirstWord(t)
	md, ok := ex.macros[cmd]
	if !ok {
		return fmt.Errorf("%s: macro o directiva desconocida %q en línea %q", src, cmd, t)
	}
	args := splitMacroArgs(argStr)
	if len(localScope) > 0 {
		for i, a := range args {
			args[i] = resolveLocalExpr(a, localScope)
		}
	}
	return ex.expandMacro(md, args, src)
}

func (ex *expander) expandMacro(md *macroDef, callArgs []string, src string) error {
	// Asignar argumentos posicionales y defaults
	argMap := map[string]string{}
	for i, p := range md.params {
		if i < len(callArgs) && callArgs[i] != "" {
			argMap[p.name] = callArgs[i]
		} else if p.required {
			return fmt.Errorf("%s: macro %s requiere parámetro %s", src, md.name, p.name)
		} else {
			argMap[p.name] = p.defaultVal
		}
	}

	// Reescribir etiquetas numéricas locales (1:, 1f, 1b) de forma única por invocación
	ex.uniqueCounter++
	uid := ex.uniqueCounter
	body := rewriteLocalNumericLabels(md.body, uid)

	localScope := map[string]int64{}
	type mIf struct {
		active bool
		parent bool
	}
	var stack []mIf
	isActive := func() bool {
		if len(stack) == 0 {
			return true
		}
		return stack[len(stack)-1].active
	}

	for _, rawLine := range body {
		line := substituteParams(rawLine, argMap)
		t := strings.TrimSpace(line)
		if t == "" {
			continue
		}
		if strings.HasPrefix(t, ".ifnb") {
			rest := strings.TrimSpace(t[len(".ifnb"):])
			parent := isActive()
			stack = append(stack, mIf{active: parent && rest != "", parent: parent})
			continue
		}
		if strings.HasPrefix(t, ".if ") {
			expr := strings.TrimSpace(t[len(".if "):])
			parent := isActive()
			cond := false
			if parent {
				cond = evalMacroCond(expr, ex.consts, localScope)
			}
			stack = append(stack, mIf{active: parent && cond, parent: parent})
			continue
		}
		if t == ".else" {
			if len(stack) == 0 {
				return fmt.Errorf("%s: .else inesperado en macro %s", src, md.name)
			}
			top := &stack[len(stack)-1]
			top.active = top.parent && !top.active
			continue
		}
		if t == ".endif" {
			if len(stack) == 0 {
				return fmt.Errorf("%s: .endif inesperado en macro %s", src, md.name)
			}
			stack = stack[:len(stack)-1]
			continue
		}
		if !isActive() {
			continue
		}
		// Asignación local dentro de macro (e.g. INCREASE = FALSE)
		if eq := strings.Index(t, "="); eq >= 0 && isIdent(strings.TrimSpace(t[:eq])) {
			nm := strings.TrimSpace(t[:eq])
			rhs := strings.TrimSpace(t[eq+1:])
			if v, ok := evalExprWithLocal(rhs, ex.consts, localScope); ok {
				localScope[nm] = v
				continue
			}
		}
		if err := ex.emitLine(t, src, localScope); err != nil {
			return err
		}
	}
	return nil
}

func rewriteLocalNumericLabels(body []string, uid int) []string {
	hasNumeric := false
	for _, l := range body {
		if regexp.MustCompile(`^\s*[0-9]+:\s*$`).MatchString(l) {
			hasNumeric = true
			break
		}
	}
	if !hasNumeric {
		return body
	}
	out := make([]string, len(body))
	reDef := regexp.MustCompile(`^\s*([0-9]+):\s*$`)
	reRef := regexp.MustCompile(`\b([0-9]+)[fb]\b`)
	for i, l := range body {
		if m := reDef.FindStringSubmatch(l); m != nil {
			out[i] = fmt.Sprintf("__local_%d_%s:", uid, m[1])
		} else {
			out[i] = reRef.ReplaceAllStringFunc(l, func(tok string) string {
				num := tok[:len(tok)-1]
				return fmt.Sprintf("__local_%d_%s", uid, num)
			})
		}
	}
	return out
}

func substituteParams(line string, argMap map[string]string) string {
	// Ordenar por longitud descendente para evitar sustituciones parciales (\a vs \ab)
	keys := make([]string, 0, len(argMap))
	for k := range argMap {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return len(keys[i]) > len(keys[j]) })
	res := line
	for _, k := range keys {
		res = strings.ReplaceAll(res, "\\"+k, argMap[k])
	}
	return res
}

func evalMacroCond(expr string, consts, local map[string]int64) bool {
	for _, op := range []string{"!=", "==", ">=", "<=", ">", "<"} {
		if idx := strings.Index(expr, op); idx >= 0 {
			lhs := strings.TrimSpace(expr[:idx])
			rhs := strings.TrimSpace(expr[idx+len(op):])
			lv, lok := evalExprWithLocal(lhs, consts, local)
			rv, rok := evalExprWithLocal(rhs, consts, local)
			if lok && rok {
				switch op {
				case "!=":
					return lv != rv
				case "==":
					return lv == rv
				case ">=":
					return lv >= rv
				case "<=":
					return lv <= rv
				case ">":
					return lv > rv
				case "<":
					return lv < rv
				}
			}
			// Comparación simbólica si no son números
			if op == "!=" {
				return lhs != rhs
			}
			if op == "==" {
				return lhs == rhs
			}
			return false
		}
	}
	v, ok := evalExprWithLocal(expr, consts, local)
	return ok && v != 0
}

func resolveLocalExpr(expr string, local map[string]int64) string {
	if len(local) == 0 {
		return expr
	}
	reTok := regexp.MustCompile(`\b[A-Za-z_][A-Za-z0-9_]*\b`)
	return reTok.ReplaceAllStringFunc(expr, func(tok string) string {
		if v, ok := local[tok]; ok {
			return strconv.FormatInt(v, 10)
		}
		return tok
	})
}

// --- Compilación a IR tipado ---

func compileProgram(ex *expander, consts map[string]int64, opGoNames map[int64]string) ([]compiledInstr, []string, error) {
	out := make([]compiledInstr, len(ex.instrs))
	nativeSet := map[string]bool{
		"BS_JumpIfScriptConfig": true, // Nativo sintético para las 7 condiciones .if de battle_scripts_1.s
	}

	var unresolved []string
	seenErr := map[string]bool{}
	addErr := func(msg string) {
		if !seenErr[msg] {
			seenErr[msg] = true
			unresolved = append(unresolved, msg)
		}
	}

	for i, ri := range ex.instrs {
		if ri.isSyntheticCfgJump {
			pc, ok := ex.labelPC[ri.cfgTargetLabel]
			if !ok {
				return nil, nil, fmt.Errorf("%s: etiqueta sintética inexistente %s", ri.src, ri.cfgTargetLabel)
			}
			var condVal int64
			switch ri.cfgCondName {
			case "CfgCondDreamEaterSubLtGen5":
				condVal = 1
			case "CfgCondStockpileDefsLtGen4":
				condVal = 2
			case "CfgCondDarkVoidFailGeGen7":
				condVal = 3
			case "CfgCondChargeSpDefGeGen5":
				condVal = 4
			case "CfgCondSkillSwapGeGen4":
				condVal = 5
			case "CfgCondWhiteoutMoneyGeGen4":
				condVal = 6
			case "CfgCondAskMoveConfirmation":
				condVal = 7
			}
			out[i] = compiledInstr{
				opConst:   "BScrOpCallNative",
				nativeSym: "BS_JumpIfScriptConfig",
				targetPC:  pc,
				target2PC: invalidPC,
				args:      [6]int64{condVal},
				src:       ri.src,
			}
			continue
		}

		opVal, ok := consts[ri.opExpr]
		if !ok {
			return nil, nil, fmt.Errorf("%s: opcode desconocido %s", ri.src, ri.opExpr)
		}
		opGo, ok := opGoNames[opVal]
		if !ok {
			return nil, nil, fmt.Errorf("%s: opcode %s (%d) sin constante Go", ri.src, ri.opExpr, opVal)
		}

		ci := compiledInstr{
			opConst:   opGo,
			targetPC:  invalidPC,
			target2PC: invalidPC,
			src:       ri.src,
		}

		startIdx := 0
		if ri.opExpr == "B_SCR_OP_CALLNATIVE" {
			if len(ri.items) == 0 {
				return nil, nil, fmt.Errorf("%s: callnative sin símbolo BS_*", ri.src)
			}
			natSym := strings.TrimSpace(ri.items[0].expr)
			if !strings.HasPrefix(natSym, "BS_") {
				return nil, nil, fmt.Errorf("%s: símbolo callnative inesperado %q", ri.src, natSym)
			}
			ci.nativeSym = natSym
			nativeSet[natSym] = true
			startIdx = 1
		}

		argSlot := 0
		varSlot := 0
		targetSlot := 0

		for _, it := range ri.items[startIdx:] {
			expr := strings.TrimSpace(it.expr)

			// 1. Tabla de strings (printfromtable / printselectionstringfromtable)
			if ri.opExpr == "B_SCR_OP_PRINTFROMTABLE" || ri.opExpr == "B_SCR_OP_PRINTSELECTIONSTRINGFROMTABLE" {
				tbl, ok := stringTableMap[expr]
				if !ok {
					return nil, nil, fmt.Errorf("%s: tabla de strings desconocida %q", it.src, expr)
				}
				ci.tableConst = tbl
				continue
			}

			// 2. Variable de memoria simbólica (gBattle*, s*, c*)
			if vConst, ok := lookupScriptVar(expr); ok {
				switch varSlot {
				case 0:
					ci.var1Const = vConst
				case 1:
					ci.var2Const = vConst
				case 2:
					ci.var3Const = vConst
				default:
					return nil, nil, fmt.Errorf("%s: demasiadas variables en instrucción %s", it.src, ri.opExpr)
				}
				varSlot++
				continue
			}

			// 3. Etiqueta de salto (si existe en labelPC y es .4byte)
			if it.kind == raw4Byte {
				if pc, ok := ex.labelPC[expr]; ok {
					switch targetSlot {
					case 0:
						if !strings.HasPrefix(expr, "__") {
							ci.targetLbl = expr
						}
						ci.targetPC = pc
					case 1:
						if !strings.HasPrefix(expr, "__") {
							ci.target2Lb = expr
						}
						ci.target2PC = pc
					default:
						return nil, nil, fmt.Errorf("%s: más de 2 destinos de salto en %s", it.src, ri.opExpr)
					}
					targetSlot++
					continue
				}
				// NULL como destino de salto opcional (e.g. tryfaintmon, trytidyup, etc.)
				if expr == "NULL" {
					if targetSlot == 0 && isJumpCapableOp(ri.opExpr, ci.nativeSym) {
						targetSlot++
						continue
					}
				}
			}

			// 4. Expresión entera constante
			val, ok := evalExpr(expr, consts)
			if !ok {
				addErr(fmt.Sprintf("%s: símbolo/expresión no resuelta %q (opcode %s, native %s)", it.src, expr, ri.opExpr, ci.nativeSym))
				continue
			}
			if argSlot >= len(ci.args) {
				return nil, nil, fmt.Errorf("%s: más de 6 argumentos escalares en %s", it.src, ri.opExpr)
			}
			ci.args[argSlot] = val
			argSlot++
		}

		out[i] = ci
	}

	if len(unresolved) > 0 {
		limit := len(unresolved)
		if limit > 40 {
			limit = 40
		}
		return nil, nil, fmt.Errorf("%d expresiones sin resolver (mostrando %d):\n  %s", len(unresolved), limit, strings.Join(unresolved[:limit], "\n  "))
	}

	natives := make([]string, 0, len(nativeSet))
	for k := range nativeSet {
		natives = append(natives, k)
	}
	sort.Strings(natives)

	return out, natives, nil
}

func isJumpCapableOp(opExpr, nativeSym string) bool {
	if opExpr == "B_SCR_OP_TRYFAINTMON" || opExpr == "B_SCR_OP_PLAYANIMATION" || opExpr == "B_SCR_OP_PLAYANIMATION_VAR" {
		return true
	}
	return strings.HasPrefix(nativeSym, "BS_")
}

func lookupScriptVar(expr string) (string, bool) {
	if v, ok := scriptVarMap[expr]; ok {
		return v, true
	}
	norm := strings.Join(strings.Fields(expr), " ")
	v, ok := scriptVarMap[norm]
	return v, ok
}

// --- Parseo de src/data/battle_move_effects.h ---

func parseMoveEffectScripts(path string, consts map[string]int64) (map[int64]string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	txt := stripCComments(string(raw))
	reEntry := regexp.MustCompile(`\[\s*(EFFECT_[A-Z0-9_]+)\s*\]\s*=\s*\{([^}]*)\}`)
	reScript := regexp.MustCompile(`\.battleScript\s*=\s*([A-Za-z0-9_]+)`)

	out := map[int64]string{}
	for _, m := range reEntry.FindAllStringSubmatch(txt, -1) {
		effName := m[1]
		body := m[2]
		effVal, ok := consts[effName]
		if !ok {
			return nil, fmt.Errorf("efecto desconocido en battle_move_effects.h: %s", effName)
		}
		sm := reScript.FindStringSubmatch(body)
		if sm == nil {
			return nil, fmt.Errorf("sin .battleScript en %s", effName)
		}
		out[effVal] = sm[1]
	}
	return out, nil
}

// --- Emisión de código Go determinista ---

func labelToGoID(lbl string) string {
	return "Script_" + lbl
}

func nativeToGoID(nat string) string {
	return "Native_" + nat
}

func emitStateFile(labelOrder []string, labelPC map[string]uint32, natives []string) ([]byte, error) {
	// Filtrar solo etiquetas reales (excluir __local_* / __cfg_* / __local_battle_lost_end_gen3)
	var publicLabels []string
	for _, l := range labelOrder {
		if !strings.HasPrefix(l, "__") {
			publicLabels = append(publicLabels, l)
		}
	}
	sort.Strings(publicLabels)

	var b bytes.Buffer
	b.WriteString("// Code generated by tools/pbh-battle-scripts; DO NOT EDIT.\n")
	b.WriteString("// PBH Ref: include/battle_scripts.h, data/battle_scripts_1.s, data/battle_scripts_2.s\n")
	b.WriteString("package state\n\n")

	b.WriteString("// Constantes ScriptID generadas para todas las etiquetas de data/battle_scripts_{1,2}.s.\n")
	b.WriteString("const (\n")
	for i, lbl := range publicLabels {
		fmt.Fprintf(&b, "\t%s ScriptID = %d\n", labelToGoID(lbl), i+1)
	}
	fmt.Fprintf(&b, "\tScriptIDCount ScriptID = %d\n", len(publicLabels)+1)
	b.WriteString(")\n\n")

	b.WriteString("// Aliases de compatibilidad usados por los módulos M2 de battle/engine.\n")
	b.WriteString("const (\n")
	for _, al := range m2ScriptAliases {
		fmt.Fprintf(&b, "\t%s = %s\n", al[0], labelToGoID(al[1]))
	}
	b.WriteString(")\n\n")

	b.WriteString("// Constantes NativeFuncID generadas para todas las funciones callnative BS_*.\n")
	b.WriteString("const (\n")
	for i, nat := range natives {
		fmt.Fprintf(&b, "\t%s NativeFuncID = %d\n", nativeToGoID(nat), i+1)
	}
	fmt.Fprintf(&b, "\tNativeFuncIDCount NativeFuncID = %d\n", len(natives)+1)
	b.WriteString(")\n\n")

	b.WriteString("var scriptNamesByID = [...]string{\n")
	b.WriteString("\tScriptNone: \"\",\n")
	for _, lbl := range publicLabels {
		fmt.Fprintf(&b, "\t%s: %q,\n", labelToGoID(lbl), lbl)
	}
	b.WriteString("}\n\n")

	b.WriteString("var scriptIDsByName = map[string]ScriptID{\n")
	for _, lbl := range publicLabels {
		fmt.Fprintf(&b, "\t%q: %s,\n", lbl, labelToGoID(lbl))
	}
	b.WriteString("}\n\n")

	b.WriteString("var nativeNamesByID = [...]string{\n")
	b.WriteString("\tNativeNone: \"\",\n")
	for _, nat := range natives {
		fmt.Fprintf(&b, "\t%s: %q,\n", nativeToGoID(nat), nat)
	}
	b.WriteString("}\n\n")

	b.WriteString("// ScriptNameByID devuelve el nombre simbólico PBH de un ScriptID.\n")
	b.WriteString("func ScriptNameByID(id ScriptID) string {\n")
	b.WriteString("\tif int(id) >= len(scriptNamesByID) {\n\t\treturn \"\"\n\t}\n")
	b.WriteString("\treturn scriptNamesByID[id]\n}\n\n")

	b.WriteString("// ScriptIDByName resuelve un nombre BattleScript_* (p. ej. desde JSON de MoveEffects) a su ScriptID.\n")
	b.WriteString("func ScriptIDByName(name string) ScriptID {\n")
	b.WriteString("\treturn scriptIDsByName[name]\n}\n\n")

	b.WriteString("// NativeNameByID devuelve el nombre simbólico BS_* de un NativeFuncID.\n")
	b.WriteString("func NativeNameByID(id NativeFuncID) string {\n")
	b.WriteString("\tif int(id) >= len(nativeNamesByID) {\n\t\treturn \"\"\n\t}\n")
	b.WriteString("\treturn nativeNamesByID[id]\n}\n")

	return format.Source(b.Bytes())
}

func emitEngineFile(
	labelOrder []string,
	labelPC map[string]uint32,
	compiled []compiledInstr,
	itemUsage []string,
	safariActions []string,
	moveEffectScripts map[int64]string,
	consts map[string]int64,
) ([]byte, error) {
	var publicLabels []string
	for _, l := range labelOrder {
		if !strings.HasPrefix(l, "__") {
			publicLabels = append(publicLabels, l)
		}
	}
	sort.Strings(publicLabels)

	var b bytes.Buffer
	b.WriteString("// Code generated by tools/pbh-battle-scripts; DO NOT EDIT.\n")
	b.WriteString("// PBH Ref: data/battle_scripts_1.s, data/battle_scripts_2.s, src/data/battle_move_effects.h\n")
	b.WriteString("package engine\n\n")
	b.WriteString("import (\n")
	b.WriteString("\t\"github.com/F4nk1/pokemno/backend/internal/battle/state\"\n")
	b.WriteString("\t\"github.com/F4nk1/pokemno/backend/internal/constants\"\n")
	b.WriteString(")\n\n")

	// Tabla de PC de entrada por ScriptID
	b.WriteString("var battleScriptEntryPC = [state.ScriptIDCount]uint32{\n")
	b.WriteString("\tstate.ScriptNone: state.InvalidPC,\n")
	for _, lbl := range publicLabels {
		fmt.Fprintf(&b, "\tstate.%s: %d,\n", labelToGoID(lbl), labelPC[lbl])
	}
	b.WriteString("}\n\n")

	// Tablas auxiliares de battle_scripts_2.s
	b.WriteString("var itemUsageScripts = [...]state.ScriptID{\n")
	for _, lbl := range itemUsage {
		fmt.Fprintf(&b, "\tstate.%s,\n", labelToGoID(lbl))
	}
	b.WriteString("}\n\n")

	b.WriteString("var safariActionScripts = [...]state.ScriptID{\n")
	for _, lbl := range safariActions {
		fmt.Fprintf(&b, "\tstate.%s,\n", labelToGoID(lbl))
	}
	b.WriteString("}\n\n")

	// Tabla MoveEffect -> ScriptID por defecto desde src/data/battle_move_effects.h
	effKeys := make([]int64, 0, len(moveEffectScripts))
	for k := range moveEffectScripts {
		effKeys = append(effKeys, k)
	}
	sort.Slice(effKeys, func(i, j int) bool { return effKeys[i] < effKeys[j] })
	b.WriteString("var moveEffectDefaultScripts = map[constants.BattleMoveEffects]state.ScriptID{\n")
	for _, k := range effKeys {
		fmt.Fprintf(&b, "\tconstants.BattleMoveEffects(%d): state.%s,\n", k, labelToGoID(moveEffectScripts[k]))
	}
	b.WriteString("}\n\n")

	// Programa plano inmutable de instrucciones
	b.WriteString("var battleScriptProgram = [...]state.ScriptInstr{\n")
	for _, ci := range compiled {
		b.WriteString("\t{Op: constants.")
		b.WriteString(ci.opConst)
		if ci.nativeSym != "" {
			fmt.Fprintf(&b, ", NativeID: state.%s", nativeToGoID(ci.nativeSym))
		}
		if ci.targetLbl != "" {
			fmt.Fprintf(&b, ", Target: state.%s", labelToGoID(ci.targetLbl))
		}
		if ci.targetPC != invalidPC {
			fmt.Fprintf(&b, ", TargetPC: %d", ci.targetPC)
		} else {
			b.WriteString(", TargetPC: state.InvalidPC")
		}
		if ci.target2Lb != "" {
			fmt.Fprintf(&b, ", Target2: state.%s", labelToGoID(ci.target2Lb))
		}
		if ci.target2PC != invalidPC {
			fmt.Fprintf(&b, ", Target2PC: %d", ci.target2PC)
		} else {
			b.WriteString(", Target2PC: state.InvalidPC")
		}
		if ci.tableConst != "" {
			fmt.Fprintf(&b, ", TableID: state.%s", ci.tableConst)
		}
		if ci.var1Const != "" {
			fmt.Fprintf(&b, ", Var1: state.%s", ci.var1Const)
		}
		if ci.var2Const != "" {
			fmt.Fprintf(&b, ", Var2: state.%s", ci.var2Const)
		}
		if ci.var3Const != "" {
			fmt.Fprintf(&b, ", Var3: state.%s", ci.var3Const)
		}
		hasArgs := false
		for _, a := range ci.args {
			if a != 0 {
				hasArgs = true
				break
			}
		}
		if hasArgs {
			fmt.Fprintf(&b, ", Args: [6]int64{%d, %d, %d, %d, %d, %d}",
				ci.args[0], ci.args[1], ci.args[2], ci.args[3], ci.args[4], ci.args[5])
		}
		b.WriteString("},\n")
	}
	b.WriteString("}\n\n")

	b.WriteString("// GetBattleScriptEntryPC devuelve el índice absoluto de inicio de id en el programa compilado.\n")
	b.WriteString("func GetBattleScriptEntryPC(id state.ScriptID) (uint32, bool) {\n")
	b.WriteString("\tif id == state.ScriptNone || int(id) >= len(battleScriptEntryPC) {\n\t\treturn state.InvalidPC, false\n\t}\n")
	b.WriteString("\tpc := battleScriptEntryPC[id]\n\treturn pc, pc != state.InvalidPC\n}\n\n")

	b.WriteString("// GetBattleScriptInstr devuelve la instrucción en el índice absoluto pc.\n")
	b.WriteString("func GetBattleScriptInstr(pc uint32) (state.ScriptInstr, bool) {\n")
	b.WriteString("\tif int(pc) >= len(battleScriptProgram) {\n\t\treturn state.ScriptInstr{}, false\n\t}\n")
	b.WriteString("\treturn battleScriptProgram[pc], true\n}\n\n")

	b.WriteString("// GetBattleScriptProgramLen devuelve el total de instrucciones compiladas.\n")
	b.WriteString("func GetBattleScriptProgramLen() uint32 {\n\treturn uint32(len(battleScriptProgram))\n}\n\n")

	b.WriteString("// GetItemUsageScriptID devuelve el ScriptID de gBattlescriptsForUsingItem (índice 0-based).\n")
	b.WriteString("func GetItemUsageScriptID(idx uint8) state.ScriptID {\n")
	b.WriteString("\tif int(idx) >= len(itemUsageScripts) {\n\t\treturn state.ScriptNone\n\t}\n")
	b.WriteString("\treturn itemUsageScripts[idx]\n}\n\n")

	b.WriteString("// GetSafariActionScriptID devuelve el ScriptID de gBattlescriptsForSafariActions.\n")
	b.WriteString("func GetSafariActionScriptID(idx uint8) state.ScriptID {\n")
	b.WriteString("\tif int(idx) >= len(safariActionScripts) {\n\t\treturn state.ScriptNone\n\t}\n")
	b.WriteString("\treturn safariActionScripts[idx]\n}\n\n")

	b.WriteString("// GetMoveEffectDefaultScriptID devuelve el ScriptID por defecto para effect según gBattleMoveEffects.\n")
	b.WriteString("func GetMoveEffectDefaultScriptID(effect constants.BattleMoveEffects) state.ScriptID {\n")
	b.WriteString("\tif id, ok := moveEffectDefaultScripts[effect]; ok {\n\t\treturn id\n\t}\n")
	b.WriteString("\treturn state.Script_BattleScript_EffectHit\n}\n")

	return format.Source(b.Bytes())
}

// --- Utilidades de léxico y evaluador de expresiones C/ASM ---

func stripCComments(s string) string {
	var out strings.Builder
	out.Grow(len(s))
	for i := 0; i < len(s); {
		if i+1 < len(s) && s[i] == '/' && s[i+1] == '*' {
			i += 2
			for i+1 < len(s) && !(s[i] == '*' && s[i+1] == '/') {
				if s[i] == '\n' {
					out.WriteByte('\n')
				}
				i++
			}
			i += 2
			continue
		}
		if i+1 < len(s) && s[i] == '/' && s[i+1] == '/' {
			for i < len(s) && s[i] != '\n' {
				i++
			}
			continue
		}
		out.WriteByte(s[i])
		i++
	}
	return out.String()
}

func stripAsmComment(line string) string {
	// Quitar @ y // fuera de comillas
	inStr := false
	for i := 0; i < len(line); i++ {
		if line[i] == '"' {
			inStr = !inStr
			continue
		}
		if !inStr {
			if line[i] == '@' {
				return line[:i]
			}
			if i+1 < len(line) && line[i] == '/' && line[i+1] == '/' {
				return line[:i]
			}
		}
	}
	return line
}

func cleanCExpr(s string) string {
	s = strings.TrimSpace(s)
	// Quitar casts simples de C como (u32), (s32), (u8), (u16)
	reCast := regexp.MustCompile(`\(\s*(?:u8|u16|u32|s8|s16|s32|int|unsigned|bool8|bool32)\s*\)`)
	s = reCast.ReplaceAllString(s, "")
	return strings.TrimSpace(s)
}

func isIdent(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if i == 0 && !(c == '_' || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')) {
			return false
		}
		if !(c == '_' || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')) {
			return false
		}
	}
	return true
}

func splitFirstWord(s string) (string, string) {
	for i := 0; i < len(s); i++ {
		if s[i] == ' ' || s[i] == '\t' || s[i] == ',' {
			return s[:i], strings.TrimSpace(strings.TrimLeft(s[i:], ", \t"))
		}
	}
	return s, ""
}

func splitMacroArgs(s string) []string {
	if s == "" {
		return nil
	}
	// En GAS si hay comas, separar por coma respetando paréntesis; si no hay comas y es comando
	// con dos argumentos separados por espacio (e.g. `healthbarupdate BS_TARGET, MOVE_DAMAGE` o `healthbarupdate BS_TARGET MOVE_DAMAGE`),
	// separar por coma y si no hay comas y hay 2 tokens sin operador binario, separar por espacio.
	if strings.Contains(s, ",") {
		var out []string
		depth := 0
		start := 0
		for i := 0; i < len(s); i++ {
			switch s[i] {
			case '(':
				depth++
			case ')':
				depth--
			case ',':
				if depth == 0 {
					out = append(out, strings.TrimSpace(s[start:i]))
					start = i + 1
				}
			}
		}
		out = append(out, strings.TrimSpace(s[start:]))
		return out
	}
	// Sin comas: si contiene operador binario (|, +, -, <<, >>, &, ^, *, /) es un solo argumento expresión.
	if strings.ContainsAny(s, "|+-<>*/&^()") {
		return []string{strings.TrimSpace(s)}
	}
	fields := strings.Fields(s)
	if len(fields) > 1 {
		return fields
	}
	return []string{strings.TrimSpace(s)}
}

// Evaluador recursivo descendente de expresiones enteras C/ASM
type exprParser struct {
	tokens []string
	pos    int
	consts map[string]int64
	local  map[string]int64
	ok     bool
}

func evalExpr(expr string, consts map[string]int64) (int64, bool) {
	return evalExprWithLocal(expr, consts, nil)
}

func evalExprWithLocal(expr string, consts, local map[string]int64) (int64, bool) {
	toks := tokenizeExpr(expr)
	if len(toks) == 0 {
		return 0, false
	}
	p := &exprParser{tokens: toks, consts: consts, local: local, ok: true}
	v := p.parseTernary()
	if !p.ok || p.pos != len(p.tokens) {
		return 0, false
	}
	return v, true
}

func tokenizeExpr(s string) []string {
	var toks []string
	for i := 0; i < len(s); {
		c := s[i]
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' {
			i++
			continue
		}
		if i+1 < len(s) {
			two := s[i : i+2]
			if two == "<<" || two == ">>" || two == "==" || two == "!=" || two == "<=" || two == ">=" || two == "&&" || two == "||" {
				toks = append(toks, two)
				i += 2
				continue
			}
		}
		if strings.ContainsRune("+-*/%&|^~()<>!?:,", rune(c)) {
			toks = append(toks, string(c))
			i++
			continue
		}
		if (c >= '0' && c <= '9') || c == '_' || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') {
			j := i
			for j < len(s) && ((s[j] >= '0' && s[j] <= '9') || s[j] == '_' || (s[j] >= 'A' && s[j] <= 'Z') || (s[j] >= 'a' && s[j] <= 'z')) {
				j++
			}
			toks = append(toks, s[i:j])
			i = j
			continue
		}
		// Carácter no soportado
		return nil
	}
	return toks
}

func (p *exprParser) peek() string {
	if p.pos >= len(p.tokens) {
		return ""
	}
	return p.tokens[p.pos]
}

func (p *exprParser) next() string {
	t := p.peek()
	p.pos++
	return t
}

func (p *exprParser) parseTernary() int64 {
	v := p.parseLogOr()
	if p.peek() == "?" {
		p.next()
		tVal := p.parseTernary()
		if p.peek() != ":" {
			p.ok = false
			return 0
		}
		p.next()
		fVal := p.parseTernary()
		if v != 0 {
			return tVal
		}
		return fVal
	}
	return v
}

func (p *exprParser) parseLogOr() int64 {
	v := p.parseLogAnd()
	for p.peek() == "||" {
		p.next()
		r := p.parseLogAnd()
		if v != 0 || r != 0 {
			v = 1
		} else {
			v = 0
		}
	}
	return v
}

func (p *exprParser) parseLogAnd() int64 {
	v := p.parseBitOr()
	for p.peek() == "&&" {
		p.next()
		r := p.parseBitOr()
		if v != 0 && r != 0 {
			v = 1
		} else {
			v = 0
		}
	}
	return v
}

func (p *exprParser) parseBitOr() int64 {
	v := p.parseBitXor()
	for p.peek() == "|" {
		p.next()
		v |= p.parseBitXor()
	}
	return v
}

func (p *exprParser) parseBitXor() int64 {
	v := p.parseBitAnd()
	for p.peek() == "^" {
		p.next()
		v ^= p.parseBitAnd()
	}
	return v
}

func (p *exprParser) parseBitAnd() int64 {
	v := p.parseEq()
	for p.peek() == "&" {
		p.next()
		v &= p.parseEq()
	}
	return v
}

func (p *exprParser) parseEq() int64 {
	v := p.parseRel()
	for p.peek() == "==" || p.peek() == "!=" {
		op := p.next()
		r := p.parseRel()
		if (op == "==" && v == r) || (op == "!=" && v != r) {
			v = 1
		} else {
			v = 0
		}
	}
	return v
}

func (p *exprParser) parseRel() int64 {
	v := p.parseShift()
	for p.peek() == "<" || p.peek() == ">" || p.peek() == "<=" || p.peek() == ">=" {
		op := p.next()
		r := p.parseShift()
		var b bool
		switch op {
		case "<":
			b = v < r
		case ">":
			b = v > r
		case "<=":
			b = v <= r
		case ">=":
			b = v >= r
		}
		if b {
			v = 1
		} else {
			v = 0
		}
	}
	return v
}

func (p *exprParser) parseShift() int64 {
	v := p.parseAdd()
	for p.peek() == "<<" || p.peek() == ">>" {
		op := p.next()
		r := p.parseAdd()
		if op == "<<" {
			v = int64(uint64(v) << uint(r))
		} else {
			v = int64(uint64(v) >> uint(r))
		}
	}
	return v
}

func (p *exprParser) parseAdd() int64 {
	v := p.parseMul()
	for p.peek() == "+" || p.peek() == "-" {
		op := p.next()
		r := p.parseMul()
		if op == "+" {
			v += r
		} else {
			v -= r
		}
	}
	return v
}

func (p *exprParser) parseMul() int64 {
	v := p.parseUnary()
	for p.peek() == "*" || p.peek() == "/" || p.peek() == "%" {
		op := p.next()
		r := p.parseUnary()
		switch op {
		case "*":
			v *= r
		case "/":
			if r == 0 {
				p.ok = false
				return 0
			}
			v /= r
		case "%":
			if r == 0 {
				p.ok = false
				return 0
			}
			v %= r
		}
	}
	return v
}

func (p *exprParser) parseUnary() int64 {
	switch p.peek() {
	case "+":
		p.next()
		return p.parseUnary()
	case "-":
		p.next()
		return -p.parseUnary()
	case "~":
		p.next()
		return ^p.parseUnary()
	case "!":
		p.next()
		if p.parseUnary() == 0 {
			return 1
		}
		return 0
	}
	return p.parsePrimary()
}

func (p *exprParser) parsePrimary() int64 {
	tok := p.next()
	if tok == "" {
		p.ok = false
		return 0
	}
	if tok == "(" {
		v := p.parseTernary()
		if p.next() != ")" {
			p.ok = false
			return 0
		}
		return v
	}
	// Macro-función común BIT(n)
	if tok == "BIT" && p.peek() == "(" {
		p.next()
		n := p.parseTernary()
		if p.next() != ")" {
			p.ok = false
			return 0
		}
		return int64(uint64(1) << uint(n))
	}
	// Literal numérico (con posible sufijo u/U/l/L)
	if tok[0] >= '0' && tok[0] <= '9' {
		num := strings.TrimRight(tok, "uUlL")
		if strings.HasPrefix(num, "0x") || strings.HasPrefix(num, "0X") {
			u, err := strconv.ParseUint(num[2:], 16, 64)
			if err != nil {
				p.ok = false
				return 0
			}
			return int64(u)
		}
		if strings.HasPrefix(num, "0b") || strings.HasPrefix(num, "0B") {
			u, err := strconv.ParseUint(num[2:], 2, 64)
			if err != nil {
				p.ok = false
				return 0
			}
			return int64(u)
		}
		u, err := strconv.ParseUint(num, 10, 64)
		if err != nil {
			p.ok = false
			return 0
		}
		return int64(u)
	}
	if p.local != nil {
		if v, ok := p.local[tok]; ok {
			return v
		}
	}
	if v, ok := p.consts[tok]; ok {
		return v
	}
	p.ok = false
	return 0
}
