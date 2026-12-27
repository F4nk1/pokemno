// PBH Ref: include/constants/move_relearner.h
package constants

// MaxRelearnerMoves is the max number of moves shown by the move relearner.
// Increased from 25 to 60 so Mew can display all TMs/HMs.
// If you plan on adding more TMs, increase this number too.
const MaxRelearnerMoves = 60

// MoveRelearnerState identifica la fuente/categoría de movimientos del recordador de movimientos.
type MoveRelearnerState uint8

const (
	MoveRelearnerLevelUpMoves MoveRelearnerState = iota
	MoveRelearnerEggMoves
	MoveRelearnerTMMoves
	MoveRelearnerTutorMoves
	MoveRelearnerCount
)

// RelearnMode identifica el modo/contexto desde el que se invoca el recordador de movimientos.
type RelearnMode uint8

const (
	RelearnModeNone   RelearnMode = iota
	RelearnModeScript             // Relearning moves through an event script
	// These two must stay 2 and 3, they are tied to the summary screen pages.
	RelearnModePSSPageBattleMoves  // Relearning moves through the summary screen's battle moves page
	RelearnModePSSPageContestMoves // Relearning moves through the summary screen's contest moves page (defaults to contest page on relearner screen)
	RelearnModePartyMenu           // Relearning moves through the party menu's moves submenu
	RelearnModeBoxPSSPageBattleMoves
	RelearnModeBoxPSSPageContestMoves
)