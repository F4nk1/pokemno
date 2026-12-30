// PBH Ref: include/save.h (almacén en memoria determinista y thread-safe para pruebas ACID de P09)
// Implementación en memoria de PlayerSaveRepository, HallOfFameRepository y SpecialSaveRepository
// con clonación profunda para garantizar aislamiento total entre el estado vivo y el persistido.
// --- cuidado revisar por ser implementacion de IA
package persistence

import (
	"context"
	"errors"
	"sync"

	"github.com/F4nk1/pokemno/backend/internal/player"
)

// MemorySaveStore implementa todos los contratos de repositorio de P09 en memoria con aislamiento
// thread-safe (sync.RWMutex) y banderas opcionales de inyección de fallos para pruebas.
type MemorySaveStore struct {
	mu       sync.RWMutex
	saves    map[string]PlayerSaveSnapshot
	hof      map[string]player.HallOfFameRecords
	specials map[string]map[SpecialSectorID][]byte

	// Ganchos deterministas para pruebas de corrupción/fallo de almacenamiento.
	ForceCorruptSave map[string]bool
	ForceCorruptHoF  map[string]bool
	ForceSaveError   error
}

var (
	_ PlayerSaveRepository  = (*MemorySaveStore)(nil)
	_ HallOfFameRepository  = (*MemorySaveStore)(nil)
	_ SpecialSaveRepository = (*MemorySaveStore)(nil)
)

// NewMemorySaveStore crea un almacén en memoria vacío.
func NewMemorySaveStore() *MemorySaveStore {
	return &MemorySaveStore{
		saves:            make(map[string]PlayerSaveSnapshot),
		hof:              make(map[string]player.HallOfFameRecords),
		specials:         make(map[string]map[SpecialSectorID][]byte),
		ForceCorruptSave: make(map[string]bool),
		ForceCorruptHoF:  make(map[string]bool),
	}
}

func (s *MemorySaveStore) Load(ctx context.Context, playerID string) (PlayerSaveSnapshot, error) {
	if err := ctx.Err(); err != nil {
		return PlayerSaveSnapshot{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.ForceCorruptSave[playerID] {
		return PlayerSaveSnapshot{}, ErrSaveCorrupt
	}
	snap, ok := s.saves[playerID]
	if !ok {
		return PlayerSaveSnapshot{}, ErrSaveNotFound
	}
	return snap.Clone(), nil
}

func (s *MemorySaveStore) Save(ctx context.Context, snap PlayerSaveSnapshot) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.ForceSaveError != nil {
		return s.ForceSaveError
	}
	if snap.PlayerID == "" {
		return errors.New("persistence: empty playerID")
	}
	if snap.SchemaVersion == 0 {
		snap.SchemaVersion = SnapshotSchemaVersion
	}
	delete(s.ForceCorruptSave, snap.PlayerID)
	s.saves[snap.PlayerID] = snap.Clone()
	return nil
}

func (s *MemorySaveStore) Delete(ctx context.Context, playerID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.saves, playerID)
	delete(s.ForceCorruptSave, playerID)
	return nil
}

func (s *MemorySaveStore) Exists(ctx context.Context, playerID string) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()

	_, ok := s.saves[playerID]
	return ok, nil
}

func (s *MemorySaveStore) LoadTeams(ctx context.Context, playerID string) (player.HallOfFameRecords, error) {
	if err := ctx.Err(); err != nil {
		return player.HallOfFameRecords{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.ForceCorruptHoF[playerID] {
		return player.HallOfFameRecords{}, ErrSaveCorrupt
	}
	rec, ok := s.hof[playerID]
	if !ok {
		return player.HallOfFameRecords{}, ErrSaveNotFound
	}
	return rec, nil
}

func (s *MemorySaveStore) SaveTeams(ctx context.Context, playerID string, records player.HallOfFameRecords) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.ForceSaveError != nil {
		return s.ForceSaveError
	}
	delete(s.ForceCorruptHoF, playerID)
	s.hof[playerID] = records
	return nil
}

func (s *MemorySaveStore) ClearTeams(ctx context.Context, playerID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.hof, playerID)
	delete(s.ForceCorruptHoF, playerID)
	return nil
}

func (s *MemorySaveStore) ReadSpecialSector(ctx context.Context, playerID string, sector SpecialSectorID) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if sector != SpecialSectorTrainerHill && sector != SpecialSectorRecordedBattle {
		return nil, ErrInvalidSpecialSector
	}
	s.mu.RLock()
	defer s.mu.RUnlock()

	perPlayer, ok := s.specials[playerID]
	if !ok {
		return nil, ErrSaveNotFound
	}
	raw, ok := perPlayer[sector]
	if !ok {
		return nil, ErrSaveNotFound
	}
	copied := make([]byte, len(raw))
	copy(copied, raw)
	return copied, nil
}

func (s *MemorySaveStore) WriteSpecialSector(ctx context.Context, playerID string, sector SpecialSectorID, data []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if sector != SpecialSectorTrainerHill && sector != SpecialSectorRecordedBattle {
		return ErrInvalidSpecialSector
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.ForceSaveError != nil {
		return s.ForceSaveError
	}
	perPlayer, ok := s.specials[playerID]
	if !ok {
		perPlayer = make(map[SpecialSectorID][]byte)
		s.specials[playerID] = perPlayer
	}
	copied := make([]byte, len(data))
	copy(copied, data)
	perPlayer[sector] = copied
	return nil
}

func (s *MemorySaveStore) ClearSpecialSectors(ctx context.Context, playerID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.specials, playerID)
	return nil
}
