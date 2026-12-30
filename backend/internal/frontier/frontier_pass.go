// PBH Ref: include/frontier_pass.h, src/frontier_pass.c ([mixto-grafico])
// Modelo de datos autoritativo del Pase del Frente Batalla: símbolos obtenidos por instalación,
// Puntos de Batalla, récords de rachas, disponibilidad de combate grabado y resumen del perfil.
// Nota de portado: se descarta todo el render GBA (mapas afines, zoom, cursores, sprites,
// paletas, ventanas de texto y tareas de transición de src/frontier_pass.c).
// --- cuidado revisar por ser implementacion de IA
package frontier

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
)

// FacilityPassSummary resume el estado visible de una de las 7 instalaciones en el Pase del Frente.
type FacilityPassSummary struct {
	Facility        constants.FrontierFacility
	Symbols         uint8 // 0=ninguno, 1=Plata, 2=Oro
	CurrentStreak50 uint16
	RecordStreak50  uint16
	CurrentStreakOp uint16
	RecordStreakOp  uint16
}

// FrontierPassView representa la fotografía completa de datos que el cliente renderiza
// en el Pase del Frente (PBH: ShowFrontierPass / CB2_ReshowFrontierPass).
type FrontierPassView struct {
	PlayerName        string
	TrainerID         uint16
	BattlePoints      uint16
	CardBattlePoints  uint16
	HasRecordedBattle bool
	Facilities        [constants.NumFrontierFacilities]FacilityPassSummary
}

// BuildFrontierPassView construye la vista de datos pura del Pase del Frente para el jugador actual.
func (m *FrontierManager) BuildFrontierPassView(hasRecordedBattle bool) FrontierPassView {
	var view FrontierPassView
	if m == nil || m.State == nil {
		return view
	}
	if m.Profile != nil {
		view.PlayerName = m.Profile.Name
		view.TrainerID = uint16(m.Profile.TrainerID() & 0xFFFF)
	}
	view.BattlePoints = m.State.BattlePoints
	view.CardBattlePoints = m.State.CardBattlePoints
	view.HasRecordedBattle = hasRecordedBattle

	for f := constants.FrontierFacility(0); f < constants.NumFrontierFacilities; f++ {
		s := FacilityPassSummary{
			Facility: f,
			Symbols:  m.GetPlayerSymbolCountForFacility(f),
		}
		switch f {
		case constants.FrontierFacilityTower:
			s.CurrentStreak50 = m.State.TowerWinStreaks[constants.FrontierModeSingles][constants.FrontierLvl50]
			s.RecordStreak50 = m.State.TowerRecordWinStreaks[constants.FrontierModeSingles][constants.FrontierLvl50]
			s.CurrentStreakOp = m.State.TowerWinStreaks[constants.FrontierModeSingles][constants.FrontierLvlOpen]
			s.RecordStreakOp = m.State.TowerRecordWinStreaks[constants.FrontierModeSingles][constants.FrontierLvlOpen]
		case constants.FrontierFacilityDome:
			s.CurrentStreak50 = m.State.DomeWinStreaks[constants.FrontierModeSingles][constants.FrontierLvl50]
			s.RecordStreak50 = m.State.DomeRecordWinStreaks[constants.FrontierModeSingles][constants.FrontierLvl50]
			s.CurrentStreakOp = m.State.DomeWinStreaks[constants.FrontierModeSingles][constants.FrontierLvlOpen]
			s.RecordStreakOp = m.State.DomeRecordWinStreaks[constants.FrontierModeSingles][constants.FrontierLvlOpen]
		case constants.FrontierFacilityPalace:
			s.CurrentStreak50 = m.State.PalaceWinStreaks[constants.FrontierModeSingles][constants.FrontierLvl50]
			s.RecordStreak50 = m.State.PalaceRecordWinStreaks[constants.FrontierModeSingles][constants.FrontierLvl50]
			s.CurrentStreakOp = m.State.PalaceWinStreaks[constants.FrontierModeSingles][constants.FrontierLvlOpen]
			s.RecordStreakOp = m.State.PalaceRecordWinStreaks[constants.FrontierModeSingles][constants.FrontierLvlOpen]
		case constants.FrontierFacilityArena:
			s.CurrentStreak50 = m.State.ArenaWinStreaks[constants.FrontierLvl50]
			s.RecordStreak50 = m.State.ArenaRecordStreaks[constants.FrontierLvl50]
			s.CurrentStreakOp = m.State.ArenaWinStreaks[constants.FrontierLvlOpen]
			s.RecordStreakOp = m.State.ArenaRecordStreaks[constants.FrontierLvlOpen]
		case constants.FrontierFacilityFactory:
			s.CurrentStreak50 = m.State.FactoryWinStreaks[constants.FrontierModeSingles][constants.FrontierLvl50]
			s.RecordStreak50 = m.State.FactoryRecordWinStreaks[constants.FrontierModeSingles][constants.FrontierLvl50]
			s.CurrentStreakOp = m.State.FactoryWinStreaks[constants.FrontierModeSingles][constants.FrontierLvlOpen]
			s.RecordStreakOp = m.State.FactoryRecordWinStreaks[constants.FrontierModeSingles][constants.FrontierLvlOpen]
		case constants.FrontierFacilityPike:
			s.CurrentStreak50 = m.State.PikeWinStreaks[constants.FrontierLvl50]
			s.RecordStreak50 = m.State.PikeRecordStreaks[constants.FrontierLvl50]
			s.CurrentStreakOp = m.State.PikeWinStreaks[constants.FrontierLvlOpen]
			s.RecordStreakOp = m.State.PikeRecordStreaks[constants.FrontierLvlOpen]
		case constants.FrontierFacilityPyramid:
			s.CurrentStreak50 = m.State.PyramidWinStreaks[constants.FrontierLvl50]
			s.RecordStreak50 = m.State.PyramidRecordStreaks[constants.FrontierLvl50]
			s.CurrentStreakOp = m.State.PyramidWinStreaks[constants.FrontierLvlOpen]
			s.RecordStreakOp = m.State.PyramidRecordStreaks[constants.FrontierLvlOpen]
		}
		view.Facilities[f] = s
	}

	return view
}
