// PBH Ref: include/config/summary_screen.h

package config

import "github.com/F4nk1/pokemno/backend/internal/constants"

// SummaryScreenConfig agrupa las reglas de gameplay y permisos autoritativos
// asociados a la pantalla de resumen y al Recordador de Movimientos (Move Relearner).
//
// Notas de port ([mixto-grafico]):
//   - Se descartan las 9 opciones puramente visuales/UI/tileset de GBA:
//     P_SUMMARY_SCREEN_NATURE_COLORS, P_SUMMARY_SCREEN_IV_EV_INFO,
//     P_SUMMARY_SCREEN_IV_EV_BOX_ONLY, P_SUMMARY_SCREEN_IV_HYPERTRAIN,
//     P_SUMMARY_SCREEN_IV_EV_TILESET, P_SUMMARY_SCREEN_IV_EV_VALUES,
//     P_SUMMARY_SCREEN_IV_ONLY, P_SUMMARY_SCREEN_EV_ONLY y
//     P_FLAG_SUMMARY_SCREEN_IV_EV_INFO.
type SummaryScreenConfig struct {
	// Permite cambiar el mote del Pokémon directamente desde la pantalla de resumen.
	SummaryScreenRename bool

	// Recordador de movimientos (reglas generales)
	EnableMoveRelearners bool // Habilita recordadores de movimientos huevo, MT y tutor
	SortMoves            bool // P_SORT_MOVES: ordena alfabéticamente la lista del recordador de movimientos

	// Recordador por nivel
	PreEvoMoves           bool // Permite recordar movimientos de preevoluciones
	EnableAllLevelUpMoves bool // Permite aprender todos los movimientos por nivel sin importar el nivel actual

	// Recordador de MTs
	TMMovesRelearner bool // Habilita el recordador de movimientos de máquina (MT)
	EnableAllTMMoves bool // Permite aprender todas las MTs compatibles aunque no estén en la bolsa

	// Flags de desbloqueo de recordadores (0 = sin asignar; redundantes si EnableMoveRelearners es true)
	FlagEggMoves   constants.FlagID // Flag que habilita el recordador de movimientos huevo
	FlagTutorMoves constants.FlagID // Flag que habilita el recordador de movimientos de tutor

	// Recordador desde resumen y equipo
	SummaryScreenMoveRelearner bool // Permite recordar movimientos desde la pantalla de resumen
	SummaryMoveRelearnerFullPP bool // Recupera los PP al máximo al recordar un movimiento desde el resumen
	PartyMoveRelearner         bool // Permite recordar movimientos desde el menú del equipo
}

// DefaultSummaryScreenConfig devuelve la configuración por defecto de PBH.
func DefaultSummaryScreenConfig() SummaryScreenConfig {
	return SummaryScreenConfig{
		SummaryScreenRename:        true,
		EnableMoveRelearners:       false,
		SortMoves:                  false,
		PreEvoMoves:                false,
		EnableAllLevelUpMoves:      false,
		TMMovesRelearner:           false,
		EnableAllTMMoves:           false,
		FlagEggMoves:               0,
		FlagTutorMoves:             0,
		SummaryScreenMoveRelearner: true,
		SummaryMoveRelearnerFullPP: true,
		PartyMoveRelearner:         false,
	}
}
