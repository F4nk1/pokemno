// PBH Ref: include/hall_of_fame.h, src/hall_of_fame.c ([mixto-grafico]), src/hof_pc.c ([mixto-grafico])
// Lógica pura de servidor para el registro del Hall of Fame (hasta 30 equipos con desplazamiento FIFO)
// y navegación de consulta del PC del Hall of Fame.
// Nota de portado: se descarta todo el render GBA (VRAM/OAM/BG/paletas/sprites/confeti y DoDomeConfetti).
// Los archivos FRLG (src/hall_of_fame_frlg.c, include/hall_of_fame_frlg.h) permanecen excluidos ([frlg-pendiente]).
// --- cuidado revisar por ser implementacion de IA
package player

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/mon/storage"
	wstate "github.com/F4nk1/pokemno/backend/internal/world/state"
)

const (
	// HallOfFameMaxTeams es el máximo de equipos históricos guardados en el Hall of Fame
	// (PBH: HALL_OF_FAME_MAX_TEAMS en src/hall_of_fame.c:36).
	HallOfFameMaxTeams = 30
)

// HallofFameMon almacena la ficha inmutable de un Pokémon registrado en el Hall of Fame
// (PBH: struct HallofFameMon en include/hall_of_fame.h:4-12).
type HallofFameMon struct {
	TID         uint32
	Personality uint32
	IsShiny     bool
	Species     constants.SpeciesID
	Level       uint8
	Nickname    string
}

// HallofFameTeam almacena hasta 6 Pokémon de una entrada del Hall of Fame
// (PBH: struct HallofFameTeam en include/hall_of_fame.h:14-17).
type HallofFameTeam struct {
	Mon [constants.PartySize]HallofFameMon
}

// DummyFameMon devuelve el centinela usado por PBH al abrir/cerrar el PC del Hall of Fame
// (PBH: sDummyFameMon en src/hall_of_fame.c:314-322).
func DummyFameMon() HallofFameMon {
	return HallofFameMon{
		TID:         0x3EA03EA,
		Personality: 0,
		IsShiny:     false,
		Species:     constants.SpeciesNone,
		Level:       0,
		Nickname:    "",
	}
}

// ValidMonCount cuenta los Pokémon con especie válida en el equipo del Hall of Fame.
func (t HallofFameTeam) ValidMonCount() int {
	n := 0
	for i := 0; i < constants.PartySize; i++ {
		if t.Mon[i].Species != constants.SpeciesNone {
			n++
		}
	}
	return n
}

// BuildHallOfFameTeamFromParty construye un HallofFameTeam a partir del equipo actual del jugador
// replicando exactamente Task_Hof_InitMonData (PBH: src/hall_of_fame.c:419-456).
// Devuelve el equipo construido y el número de Pokémon válidos (tMonNumber).
func BuildHallOfFameTeamFromParty(party *storage.Party) (HallofFameTeam, int) {
	var team HallofFameTeam
	if party == nil {
		return team, 0
	}
	validCount := 0
	for i := 0; i < constants.PartySize; i++ {
		mon := &party.Mons[i]
		if mon.Box.Species != constants.SpeciesNone {
			team.Mon[i] = HallofFameMon{
				Species:     mon.Box.EffectiveSpecies(), // MON_DATA_SPECIES_OR_EGG
				TID:         mon.Box.OTID,
				IsShiny:     mon.Box.IsShiny(),
				Personality: mon.Box.Personality,
				Level:       mon.Level,
				Nickname:    mon.Box.Nickname,
			}
			validCount++
		} else {
			team.Mon[i] = HallofFameMon{}
		}
	}
	return team, validCount
}

// HallOfFameRecords almacena los hasta 30 equipos registrados en el Hall of Fame
// (PBH: gHoFSaveBuffer con HALL_OF_FAME_MAX_TEAMS entradas).
type HallOfFameRecords struct {
	Teams [HallOfFameMaxTeams]HallofFameTeam
}

// Clear vacía todos los equipos almacenados en el historial del Hall of Fame.
func (r *HallOfFameRecords) Clear() {
	if r == nil {
		return
	}
	r.Teams = [HallOfFameMaxTeams]HallofFameTeam{}
}

// TeamCount devuelve el número de entradas ocupadas secuencialmente (hasta la primera con Mon[0].Species == SpeciesNone),
// exactamente como el bucle de búsqueda en src/hall_of_fame.c:478-482 y 870-874.
func (r *HallOfFameRecords) TeamCount() int {
	if r == nil {
		return 0
	}
	for i := 0; i < HallOfFameMaxTeams; i++ {
		if r.Teams[i].Mon[0].Species == constants.SpeciesNone {
			return i
		}
	}
	return HallOfFameMaxTeams
}

// AppendTeam inserta un nuevo equipo en el historial del Hall of Fame.
// Si hasExistingRecords es false, limpia primero el buffer (PBH: Task_Hof_InitTeamSaveData en src/hall_of_fame.c:462-495).
// Si ya hay 30 equipos, desplaza [1..29] -> [0..28] y escribe el nuevo equipo en el índice 29.
func (r *HallOfFameRecords) AppendTeam(team HallofFameTeam, hasExistingRecords bool) {
	if r == nil {
		return
	}
	if !hasExistingRecords {
		r.Clear()
	}
	idx := r.TeamCount()
	if idx >= HallOfFameMaxTeams {
		for i := 0; i < HallOfFameMaxTeams-1; i++ {
			r.Teams[i] = r.Teams[i+1]
		}
		idx = HallOfFameMaxTeams - 1
	}
	r.Teams[idx] = team
}

// RecordHallOfFameEntry captura el equipo actual, actualiza el historial (cargando el previo si
// profile.HasHallOfFameRecords es true) y lo persiste opcionalmente vía store.
// Devuelve el equipo registrado y el historial actualizado.
func RecordHallOfFameEntry(
	profile *Profile,
	party *storage.Party,
	store HallOfFameStorePort,
) (HallofFameTeam, HallOfFameRecords, error) {
	team, _ := BuildHallOfFameTeamFromParty(party)
	var records HallOfFameRecords

	hasExisting := profile != nil && profile.HasHallOfFameRecords
	if hasExisting && store != nil {
		loaded, ok, err := store.LoadHallOfFameTeams()
		if err == nil && ok {
			records = loaded
		} else {
			// PBH: si LoadGameSave(SAVE_HALL_OF_FAME) != SAVE_STATUS_OK, memset a 0.
			records.Clear()
			hasExisting = false
		}
	}

	records.AppendTeam(team, hasExisting)
	if store != nil {
		if err := store.SaveHallOfFameTeams(records); err != nil {
			return team, records, err
		}
	}
	return team, records, nil
}

// HallOfFamePCState modela la sesión lógica de navegación del PC del Hall of Fame
// (PBH: src/hof_pc.c y Task_HofPC_* en src/hall_of_fame.c:858-1052).
type HallOfFamePCState struct {
	Active     bool
	Corrupted  bool
	Records    HallOfFameRecords
	CurrTeamNo int    // índice descendente desde el más reciente hasta 0
	CurrPageNo uint32 // número mostrado ("Hall of Fame No. X"), parte de GAME_STAT_ENTERED_HOF
	CurrMonID  int    // índice [0..MonCount-1] dentro del equipo actual
	MonCount   int
	ReturnToPC bool // señal equivalente a ReturnFromHallOfFamePC -> ReshowPCMenuAfterHallOfFamePC
}

// AccessHallOfFamePC abre la sesión lógica de consulta del PC del Hall of Fame
// (PBH: AccessHallOfFamePC en src/hof_pc.c:15-22 + Task_HofPC_CopySaveData en src/hall_of_fame.c:858-887).
func (pc *HallOfFamePCState) AccessHallOfFamePC(records HallOfFameRecords, loadOK bool, ws *wstate.WorldState) {
	if pc == nil {
		return
	}
	pc.Active = true
	pc.ReturnToPC = false
	pc.Corrupted = !loadOK
	pc.Records = records
	pc.CurrMonID = 0
	pc.MonCount = 0

	if !loadOK {
		pc.CurrTeamNo = 0
		pc.CurrPageNo = 0
		return
	}

	count := pc.Records.TeamCount()
	if count == 0 {
		pc.CurrTeamNo = 0
		pc.MonCount = 0
	} else {
		pc.CurrTeamNo = count - 1
		pc.MonCount = pc.Records.Teams[pc.CurrTeamNo].ValidMonCount()
	}

	if ws != nil {
		pc.CurrPageNo = ws.GetGameStat(constants.GameStatEnteredHOF)
	} else {
		pc.CurrPageNo = uint32(count)
	}
}

// CurrentTeam devuelve el equipo actualmente seleccionado en el PC del Hall of Fame.
func (pc *HallOfFamePCState) CurrentTeam() (HallofFameTeam, bool) {
	if pc == nil || !pc.Active || pc.Corrupted || pc.CurrTeamNo < 0 || pc.CurrTeamNo >= HallOfFameMaxTeams {
		return HallofFameTeam{}, false
	}
	team := pc.Records.Teams[pc.CurrTeamNo]
	if team.Mon[0].Species == constants.SpeciesNone {
		return HallofFameTeam{}, false
	}
	return team, true
}

// CurrentMon devuelve la ficha del Pokémon actualmente seleccionado dentro del equipo visible.
func (pc *HallOfFamePCState) CurrentMon() (HallofFameMon, bool) {
	team, ok := pc.CurrentTeam()
	if !ok || pc.CurrMonID < 0 || pc.CurrMonID >= constants.PartySize {
		return HallofFameMon{}, false
	}
	mon := team.Mon[pc.CurrMonID]
	if mon.Species == constants.SpeciesNone {
		return HallofFameMon{}, false
	}
	return mon, true
}

// NextTeam avanza al equipo anterior más antiguo (botón A en PBH Task_HofPC_HandleInput).
// Devuelve false cuando ya no quedan equipos y cierra el PC del Hall of Fame.
func (pc *HallOfFamePCState) NextTeam() bool {
	if pc == nil || !pc.Active {
		return false
	}
	if pc.Corrupted || pc.CurrTeamNo <= 0 {
		pc.ReturnFromHallOfFamePC()
		return false
	}
	pc.CurrTeamNo--
	if pc.CurrPageNo > 0 {
		pc.CurrPageNo--
	}
	pc.CurrMonID = 0
	pc.MonCount = pc.Records.Teams[pc.CurrTeamNo].ValidMonCount()
	return true
}

// PrevMon mueve el selector de Pokémon hacia arriba (DPAD_UP en PBH Task_HofPC_HandleInput).
func (pc *HallOfFamePCState) PrevMon() bool {
	if pc == nil || !pc.Active || pc.Corrupted || pc.CurrMonID <= 0 {
		return false
	}
	pc.CurrMonID--
	return true
}

// NextMon mueve el selector de Pokémon hacia abajo (DPAD_DOWN en PBH Task_HofPC_HandleInput).
func (pc *HallOfFamePCState) NextMon() bool {
	if pc == nil || !pc.Active || pc.Corrupted || pc.CurrMonID >= pc.MonCount-1 {
		return false
	}
	pc.CurrMonID++
	return true
}

// ReturnFromHallOfFamePC cierra la sesión de consulta del PC del Hall of Fame y marca
// el retorno al menú del PC (PBH: ReturnFromHallOfFamePC en src/hof_pc.c:24-28).
func (pc *HallOfFamePCState) ReturnFromHallOfFamePC() {
	if pc == nil {
		return
	}
	pc.Active = false
	pc.ReturnToPC = true
}
