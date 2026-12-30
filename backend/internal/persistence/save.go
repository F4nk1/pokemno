// PBH Ref: include/save.h, src/save.c
// Semántica de guardado, tipos de guardado (Normal, Link, Hall of Fame, Overwrite),
// estados de archivo, contadores y sectores especiales (Trainer Hill, Recorded Battle).
//
// Nota de portado (Opción A):
//   - Se descarta el driver de Flash 128 KB GBA (sectores de 4 KiB, rotación física,
//     checksum de 16 bits, ProgramFlashByte/EraseFlashSector y Task_LinkFullSave por frames).
//   - Se preservan todas las reglas de negocio de HandleSavingData, TrySavingData,
//     LoadGameSave, ClearSaveData, Save_ResetSaveCounters y TryRead/WriteSpecialSaveSector.
//
// --- cuidado revisar por ser implementacion de IA
package persistence

import (
	"context"
	"errors"

	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/player"
)

// SaveStatus representa el resultado de carga o guardado de partida (PBH: SAVE_STATUS_* en include/save.h:31-35).
type SaveStatus uint8

const (
	SaveStatusEmpty   SaveStatus = 0
	SaveStatusOK      SaveStatus = 1
	SaveStatusCorrupt SaveStatus = 2
	SaveStatusNoFlash SaveStatus = 4
	SaveStatusError   SaveStatus = 0xFF
)

// SaveType clasifica la operación de guardado/carga solicitada (PBH: enum en include/save.h:50-58).
type SaveType uint8

const (
	SaveNormal SaveType = iota
	SaveLink
	SaveEReader // deprecado en Emerald, equivalente a SaveLink
	SaveHallOfFame
	SaveOverwriteDifferentFile
	SaveHallOfFameEraseBefore // borra sectores especiales (HoF, Trainer Hill, Recorded Battle) antes de guardar HoF
)

// SpecialSectorID identifica los sectores especiales independientes del guardado principal
// (PBH: SECTOR_ID_HOF_1..SECTOR_ID_RECORDED_BATTLE en include/save.h:23-26).
type SpecialSectorID uint8

const (
	SpecialSectorHoF1           SpecialSectorID = 28
	SpecialSectorHoF2           SpecialSectorID = 29
	SpecialSectorTrainerHill    SpecialSectorID = 30
	SpecialSectorRecordedBattle SpecialSectorID = 31
)

// MaxEnteredHOFStat es el tope 999 al incrementar GAME_STAT_ENTERED_HOF en SaveHallOfFame
// (PBH: src/save.c:723).
const MaxEnteredHOFStat uint32 = 999

// SaveManager encapsula la coordinación autoritativa de guardado/carga por jugador sin globales mutables
// (PBH: gSaveCounter, gLastSaveCounter, gSaveFileStatus, gSaveAttemptStatus, gHoFSaveBuffer).
type SaveManager struct {
	Saves    PlayerSaveRepository
	HoF      HallOfFameRepository
	Specials SpecialSaveRepository

	SaveCounter       uint32
	LastSaveCounter   uint32
	SaveFileStatus    SaveStatus
	SaveAttemptStatus SaveStatus

	HoFBuffer    *player.HallOfFameRecords
	StorageReady bool // equivalente lógico a gFlashMemoryPresent (true por defecto en NewSaveManager)
}

// NewSaveManager crea un SaveManager conectado a los repositorios dados.
func NewSaveManager(saves PlayerSaveRepository, hof HallOfFameRepository, specials SpecialSaveRepository) *SaveManager {
	return &SaveManager{
		Saves:        saves,
		HoF:          hof,
		Specials:     specials,
		StorageReady: true,
	}
}

// ResetSaveCounters reinicia los contadores de guardado en memoria (PBH: Save_ResetSaveCounters en src/save.c:106-111).
func (m *SaveManager) ResetSaveCounters() {
	if m == nil {
		return
	}
	m.SaveCounter = 0
	m.LastSaveCounter = 0
}

// ClearSaveData elimina la partida principal, el Hall of Fame y los sectores especiales del jugador
// (PBH: ClearSaveData en src/save.c:94-104).
func (m *SaveManager) ClearSaveData(ctx context.Context, playerID string) error {
	if m == nil {
		return nil
	}
	if m.Saves != nil {
		if err := m.Saves.Delete(ctx, playerID); err != nil {
			return err
		}
	}
	if m.HoF != nil {
		if err := m.HoF.ClearTeams(ctx, playerID); err != nil {
			return err
		}
	}
	if m.Specials != nil {
		if err := m.Specials.ClearSpecialSectors(ctx, playerID); err != nil {
			return err
		}
	}
	m.SaveFileStatus = SaveStatusEmpty
	return nil
}

// HandleSavingData ejecuta la lógica específica de cada SaveType
// (PBH: HandleSavingData en src/save.c:707-769).
func (m *SaveManager) HandleSavingData(ctx context.Context, playerID string, saveType SaveType, b *SessionBinding) error {
	if m == nil {
		return errors.New("persistence: nil SaveManager")
	}
	if m.Saves == nil {
		return errors.New("persistence: nil PlayerSaveRepository")
	}

	clearSpecialsAndHoF := func() error {
		if m.HoF != nil {
			if err := m.HoF.ClearTeams(ctx, playerID); err != nil {
				return err
			}
		}
		if m.Specials != nil {
			if err := m.Specials.ClearSpecialSectors(ctx, playerID); err != nil {
				return err
			}
		}
		return nil
	}

	saveFullSlot := func() error {
		prevCounter := m.SaveCounter
		m.LastSaveCounter = prevCounter
		m.SaveCounter++

		snap := CaptureSnapshot(playerID, b)
		snap.SaveCounter = m.SaveCounter
		if err := m.Saves.Save(ctx, snap); err != nil {
			m.SaveCounter = prevCounter
			return err
		}
		return nil
	}

	switch saveType {
	case SaveHallOfFameEraseBefore:
		if err := clearSpecialsAndHoF(); err != nil {
			return err
		}
		fallthrough
	case SaveHallOfFame:
		if b != nil && b.Session != nil && b.Session.State != nil {
			if b.Session.State.GetGameStat(constants.GameStatEnteredHOF) < MaxEnteredHOFStat {
				b.Session.State.IncrementGameStat(constants.GameStatEnteredHOF)
			}
		}
		if err := saveFullSlot(); err != nil {
			return err
		}
		if m.HoFBuffer != nil && m.HoF != nil {
			if err := m.HoF.SaveTeams(ctx, playerID, *m.HoFBuffer); err != nil {
				return err
			}
		}
		return nil

	case SaveLink, SaveEReader:
		// En PBH SAVE_LINK guarda SaveBlock1 y SaveBlock2 sin sobrescribir el PC (PokemonStorage).
		// Si ya existe un snapshot previo en el repositorio, preservamos su PokemonStorage.
		snap := CaptureSnapshot(playerID, b)
		if existing, err := m.Saves.Load(ctx, playerID); err == nil {
			snap.Storage = existing.Storage
		}
		prevCounter := m.SaveCounter
		m.LastSaveCounter = prevCounter
		m.SaveCounter++
		snap.SaveCounter = m.SaveCounter
		if err := m.Saves.Save(ctx, snap); err != nil {
			m.SaveCounter = prevCounter
			return err
		}
		return nil

	case SaveOverwriteDifferentFile:
		if err := clearSpecialsAndHoF(); err != nil {
			return err
		}
		return saveFullSlot()

	case SaveNormal:
		fallthrough
	default:
		return saveFullSlot()
	}
}

// TrySavingData intenta persistir la partida y actualiza SaveAttemptStatus
// (PBH: TrySavingData en src/save.c:771-791).
func (m *SaveManager) TrySavingData(ctx context.Context, playerID string, saveType SaveType, b *SessionBinding) SaveStatus {
	if m == nil || !m.StorageReady {
		if m != nil {
			m.SaveAttemptStatus = SaveStatusError
		}
		return SaveStatusError
	}
	if err := m.HandleSavingData(ctx, playerID, saveType, b); err != nil {
		m.SaveAttemptStatus = SaveStatusError
		return SaveStatusError
	}
	m.SaveAttemptStatus = SaveStatusOK
	return SaveStatusOK
}

// LoadGameSave carga la partida principal o el historial del Hall of Fame y actualiza SaveFileStatus
// (PBH: LoadGameSave en src/save.c:867-901).
func (m *SaveManager) LoadGameSave(ctx context.Context, playerID string, saveType SaveType, b *SessionBinding) SaveStatus {
	if m == nil {
		return SaveStatusError
	}
	if !m.StorageReady {
		m.SaveFileStatus = SaveStatusNoFlash
		return SaveStatusError
	}

	switch saveType {
	case SaveHallOfFame:
		if m.HoFBuffer == nil || m.HoF == nil {
			return SaveStatusError
		}
		teams, err := m.HoF.LoadTeams(ctx, playerID)
		if err != nil {
			if errors.Is(err, ErrSaveNotFound) {
				return SaveStatusEmpty
			}
			if errors.Is(err, ErrSaveCorrupt) {
				return SaveStatusCorrupt
			}
			return SaveStatusError
		}
		*m.HoFBuffer = teams
		return SaveStatusOK

	case SaveNormal:
		fallthrough
	default:
		if m.Saves == nil {
			m.SaveFileStatus = SaveStatusError
			return SaveStatusError
		}
		snap, err := m.Saves.Load(ctx, playerID)
		if err != nil {
			switch {
			case errors.Is(err, ErrSaveNotFound):
				m.SaveCounter = 0
				m.SaveFileStatus = SaveStatusEmpty
				return SaveStatusEmpty
			case errors.Is(err, ErrSaveCorrupt):
				m.SaveCounter = 0
				m.SaveFileStatus = SaveStatusCorrupt
				return SaveStatusCorrupt
			default:
				m.SaveFileStatus = SaveStatusError
				return SaveStatusError
			}
		}
		m.SaveCounter = snap.SaveCounter
		ApplySnapshot(&snap, b)
		m.SaveFileStatus = SaveStatusOK
		return SaveStatusOK
	}
}

// TryReadSpecialSaveSector lee un sector especial válido (Trainer Hill o Recorded Battle)
// (PBH: TryReadSpecialSaveSector en src/save.c:925-947).
func (m *SaveManager) TryReadSpecialSaveSector(ctx context.Context, playerID string, sector SpecialSectorID) ([]byte, SaveStatus) {
	if sector != SpecialSectorTrainerHill && sector != SpecialSectorRecordedBattle {
		return nil, SaveStatusError
	}
	if m == nil || !m.StorageReady || m.Specials == nil {
		return nil, SaveStatusError
	}
	data, err := m.Specials.ReadSpecialSector(ctx, playerID, sector)
	if err != nil {
		return nil, SaveStatusError
	}
	return data, SaveStatusOK
}

// TryWriteSpecialSaveSector escribe un sector especial válido (Trainer Hill o Recorded Battle)
// (PBH: TryWriteSpecialSaveSector en src/save.c:949-971).
func (m *SaveManager) TryWriteSpecialSaveSector(ctx context.Context, playerID string, sector SpecialSectorID, data []byte) SaveStatus {
	if sector != SpecialSectorTrainerHill && sector != SpecialSectorRecordedBattle {
		return SaveStatusError
	}
	if m == nil || !m.StorageReady || m.Specials == nil {
		return SaveStatusError
	}
	if err := m.Specials.WriteSpecialSector(ctx, playerID, sector, data); err != nil {
		return SaveStatusError
	}
	return SaveStatusOK
}

// HallOfFameStoreAdapter adapta SaveManager a player.HallOfFameStorePort sin ciclos de importación.
type HallOfFameStoreAdapter struct {
	Ctx      context.Context
	PlayerID string
	Manager  *SaveManager
	Binding  *SessionBinding
}

var _ player.HallOfFameStorePort = (*HallOfFameStoreAdapter)(nil)

func (a *HallOfFameStoreAdapter) LoadHallOfFameTeams() (player.HallOfFameRecords, bool, error) {
	var records player.HallOfFameRecords
	if a == nil || a.Manager == nil {
		return records, false, nil
	}
	ctx := a.Ctx
	if ctx == nil {
		ctx = context.Background()
	}
	a.Manager.HoFBuffer = &records
	status := a.Manager.LoadGameSave(ctx, a.PlayerID, SaveHallOfFame, a.Binding)
	return records, status == SaveStatusOK, nil
}

func (a *HallOfFameStoreAdapter) SaveHallOfFameTeams(records player.HallOfFameRecords) error {
	if a == nil || a.Manager == nil {
		return nil
	}
	ctx := a.Ctx
	if ctx == nil {
		ctx = context.Background()
	}
	buf := records
	a.Manager.HoFBuffer = &buf
	status := a.Manager.TrySavingData(ctx, a.PlayerID, SaveHallOfFame, a.Binding)
	if status != SaveStatusOK {
		return errors.New("persistence: failed saving Hall of Fame data")
	}
	return nil
}
