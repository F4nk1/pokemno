// PBH Ref: src/safari_zone.c, include/safari_zone.h, src/pokeblock.c (PokeblockGetGain)
package encounter

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/world/movement"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

// Constantes oficiales de la Zona Safari (PBH: src/safari_zone.c).
const (
	NumPokeblockFeeders     = 10
	SafariInitialBalls      = 30
	SafariInitialSteps      = 500
	SafariFeederSteps       = 100
	SafariFeederRange       = 5
	SafariBattleOutcomeNone = 0
)

// PokeblockFeeder almacena un comedero activo de Pokécubo en la Zona Safari (PBH: struct PokeblockFeeder).
type PokeblockFeeder struct {
	X           int16
	Y           int16
	MapNum      int8
	StepCounter uint8
	Pokeblock   state.PokeblockData
}

// SafariZoneState encapsula el estado de la sesión de Zona Safari sin globales
// (PBH: gNumSafariBalls, gSafariZoneStepCounter, sSafariZoneCaughtMons, sSafariZonePkblkUses, sPokeblockFeeders).
type SafariZoneState struct {
	Active         bool
	NumSafariBalls uint8
	StepCounter    uint16
	CaughtMons     uint8
	PokeblockUses  uint8
	Feeders        [NumPokeblockFeeders]PokeblockFeeder
}

// NewSafariZoneState crea un estado de Zona Safari inactivo.
func NewSafariZoneState() *SafariZoneState {
	return &SafariZoneState{}
}

// Tabla de compatibilidad de sabores por naturaleza (25 × 5: Spicy, Dry, Sweet, Bitter, Sour)
// (PBH: gPokeblockFlavorCompatibilityTable en src/pokeblock.c:141-169).
var pokeblockFlavorCompatibilityTable = [constants.NumNatures][constants.FlavorCount]int8{
	{0, 0, 0, 0, 0},  // Hardy
	{1, 0, 0, 0, -1}, // Lonely
	{1, 0, -1, 0, 0}, // Brave
	{1, -1, 0, 0, 0}, // Adamant
	{1, 0, 0, -1, 0}, // Naughty
	{-1, 0, 0, 0, 1}, // Bold
	{0, 0, 0, 0, 0},  // Docile
	{0, 0, -1, 0, 1}, // Relaxed
	{0, -1, 0, 0, 1}, // Impish
	{0, 0, 0, -1, 1}, // Lax
	{-1, 0, 1, 0, 0}, // Timid
	{0, 0, 1, 0, -1}, // Hasty
	{0, 0, 0, 0, 0},  // Serious
	{0, -1, 1, 0, 0}, // Jolly
	{0, 0, 1, -1, 0}, // Naive
	{-1, 1, 0, 0, 0}, // Modest
	{0, 1, 0, 0, -1}, // Mild
	{0, 1, -1, 0, 0}, // Quiet
	{0, 0, 0, 0, 0},  // Bashful
	{0, 1, 0, -1, 0}, // Rash
	{-1, 0, 0, 1, 0}, // Calm
	{0, 0, 0, 1, -1}, // Gentle
	{0, 0, -1, 1, 0}, // Sassy
	{0, -1, 0, 1, 0}, // Careful
	{0, 0, 0, 0, 0},  // Quirky
}

// PokeblockGetGain calcula la afinidad neta de una naturaleza hacia un Pokécubo (PBH: PokeblockGetGain).
func PokeblockGetGain(nature constants.Nature, pb state.PokeblockData) int16 {
	if nature >= constants.NumNatures {
		return 0
	}
	flavors := [constants.FlavorCount]uint8{pb.Spicy, pb.Dry, pb.Sweet, pb.Bitter, pb.Sour}
	var total int16
	for f := 0; f < int(constants.FlavorCount); f++ {
		if flavors[f] > 0 {
			total += int16(flavors[f]) * int16(pokeblockFlavorCompatibilityTable[nature][f])
		}
	}
	return total
}

// EnterSafariMode inicia una sesión en la Zona Safari (30 Safari Balls, 500 pasos) (PBH: EnterSafariMode).
func (s *SafariZoneState) EnterSafariMode(ws *state.WorldState) {
	if ws != nil {
		ws.IncrementGameStat(constants.GameStatEnteredSafariZone)
		ws.FlagSet(constants.FlagSysSafariMode)
	}
	s.Active = true
	s.Feeders = [NumPokeblockFeeders]PokeblockFeeder{}
	s.NumSafariBalls = SafariInitialBalls
	s.StepCounter = SafariInitialSteps
	s.CaughtMons = 0
	s.PokeblockUses = 0
}

// ExitSafariMode finaliza la sesión y limpia los comederos (PBH: ExitSafariMode).
func (s *SafariZoneState) ExitSafariMode(ws *state.WorldState) (caughtMons, pokeblockUses uint8) {
	caughtMons, pokeblockUses = s.CaughtMons, s.PokeblockUses
	if ws != nil {
		ws.FlagClear(constants.FlagSysSafariMode)
	}
	s.Active = false
	s.Feeders = [NumPokeblockFeeders]PokeblockFeeder{}
	s.NumSafariBalls = 0
	s.StepCounter = 0
	return caughtMons, pokeblockUses
}

// SafariZoneTakeStep procesa un paso en Zona Safari: decae comederos (100 pasos) y decrementa el límite de 500 pasos.
// Devuelve true cuando se agotan los pasos (disparando SafariZone_EventScript_TimesUp) (PBH: SafariZoneTakeStep).
func (s *SafariZoneState) SafariZoneTakeStep(ws *state.WorldState) bool {
	if !s.Active || (ws != nil && !ws.FlagGet(constants.FlagSysSafariMode)) {
		return false
	}
	for i := range s.Feeders {
		if s.Feeders[i].StepCounter != 0 {
			s.Feeders[i].StepCounter--
			if s.Feeders[i].StepCounter == 0 {
				s.Feeders[i] = PokeblockFeeder{}
			}
		}
	}
	if s.StepCounter > 0 {
		s.StepCounter--
	}
	return s.StepCounter == 0
}

// ResolveSafariBattleEnd resuelve el estado post-combate Safari y devuelve el script a disparar si se acabaron las balls
// (PBH: CB2_EndSafariBattle).
func (s *SafariZoneState) ResolveSafariBattleEnd(battleOutcome uint8, pokeblockThrows uint8) string {
	s.PokeblockUses += pokeblockThrows
	if battleOutcome == uint8(constants.BOutcomeCaught) {
		s.CaughtMons++
	}
	if s.NumSafariBalls != 0 {
		return ""
	}
	if battleOutcome == uint8(constants.BOutcomeNoSafariBalls) {
		return "SafariZone_EventScript_OutOfBallsMidBattle"
	}
	if battleOutcome == uint8(constants.BOutcomeCaught) {
		return "SafariZone_EventScript_OutOfBalls"
	}
	return ""
}

// ActivatePokeblockFeeder coloca un Pokécubo en el comedero frente al jugador por 100 pasos
// (PBH: SafariZoneActivatePokeblockFeeder).
func (s *SafariZoneState) ActivatePokeblockFeeder(wm *movement.WorldMovement, pb state.PokeblockData) bool {
	if wm == nil {
		return false
	}
	fx, fy := wm.GetXYCoordsOneStepInFrontOfPlayer()
	for i := range s.Feeders {
		if s.Feeders[i].MapNum == 0 && s.Feeders[i].X == 0 && s.Feeders[i].Y == 0 {
			s.Feeders[i] = PokeblockFeeder{
				X:           fx,
				Y:           fy,
				MapNum:      wm.Location.MapNum,
				StepCounter: SafariFeederSteps,
				Pokeblock:   pb,
			}
			return true
		}
	}
	return false
}

// GetPokeblockFeederInFront busca un comedero activo exactamente delante del jugador (PBH: GetPokeblockFeederInFront).
func (s *SafariZoneState) GetPokeblockFeederInFront(wm *movement.WorldMovement) int {
	if wm == nil {
		return -1
	}
	fx, fy := wm.GetXYCoordsOneStepInFrontOfPlayer()
	for i := range s.Feeders {
		if s.Feeders[i].StepCounter != 0 &&
			s.Feeders[i].MapNum == wm.Location.MapNum &&
			s.Feeders[i].X == fx && s.Feeders[i].Y == fy {
			return i
		}
	}
	return -1
}

// GetPokeblockFeederWithinRange busca un comedero activo a distancia Manhattan <= 5 en el mapa actual
// (PBH: GetPokeblockFeederWithinRange).
func (s *SafariZoneState) GetPokeblockFeederWithinRange(wm *movement.WorldMovement) int {
	if wm == nil {
		return -1
	}
	px, py := wm.PlayerGetDestCoords()
	for i := range s.Feeders {
		if s.Feeders[i].StepCounter == 0 || s.Feeders[i].MapNum != wm.Location.MapNum {
			continue
		}
		dx := px - s.Feeders[i].X
		if dx < 0 {
			dx = -dx
		}
		dy := py - s.Feeders[i].Y
		if dy < 0 {
			dy = -dy
		}
		if dx+dy <= SafariFeederRange {
			return i
		}
	}
	return -1
}

// GetActivePokeblock devuelve el Pokécubo del comedero cercano o nil si no hay ninguno en rango 5
// (PBH: SafariZoneGetActivePokeblock).
func (s *SafariZoneState) GetActivePokeblock(wm *movement.WorldMovement) *state.PokeblockData {
	idx := s.GetPokeblockFeederWithinRange(wm)
	if idx < 0 {
		return nil
	}
	return &s.Feeders[idx].Pokeblock
}
