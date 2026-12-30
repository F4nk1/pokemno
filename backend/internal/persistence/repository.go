// PBH Ref: include/save.h, docs/06_fase2_arquitectura_y_mapa_modulos_MODIFICADO_propuesta_A.md
// Contratos ACID de repositorios de persistencia (Opción A: contratos preparados para
// PostgreSQL 17 sin acoplar todavía el driver SQL ni migraciones de infraestructura).
// --- cuidado revisar por ser implementacion de IA
package persistence

import (
	"context"
	"errors"

	"github.com/F4nk1/pokemno/backend/internal/player"
)

var (
	// ErrSaveNotFound indica que el jugador aún no tiene partida guardada (SAVE_STATUS_EMPTY).
	ErrSaveNotFound = errors.New("persistence: save not found")

	// ErrSaveCorrupt indica que los datos persistidos están dañados o no pasaron validación (SAVE_STATUS_CORRUPT).
	ErrSaveCorrupt = errors.New("persistence: save data corrupt")

	// ErrInvalidSpecialSector indica un sector especial fuera de TrainerHill / RecordedBattle.
	ErrInvalidSpecialSector = errors.New("persistence: invalid special save sector")
)

// PlayerSaveRepository define las operaciones ACID sobre la partida principal del jugador.
type PlayerSaveRepository interface {
	Load(ctx context.Context, playerID string) (PlayerSaveSnapshot, error)
	Save(ctx context.Context, snap PlayerSaveSnapshot) error
	Delete(ctx context.Context, playerID string) error
	Exists(ctx context.Context, playerID string) (bool, error)
}

// HallOfFameRepository define las operaciones ACID sobre el historial del Hall of Fame (30 equipos).
type HallOfFameRepository interface {
	LoadTeams(ctx context.Context, playerID string) (player.HallOfFameRecords, error)
	SaveTeams(ctx context.Context, playerID string, records player.HallOfFameRecords) error
	ClearTeams(ctx context.Context, playerID string) error
}

// SpecialSaveRepository define las operaciones sobre los sectores especiales independientes
// de PBH (Trainer Hill y Combate Grabado / Recorded Battle).
type SpecialSaveRepository interface {
	ReadSpecialSector(ctx context.Context, playerID string, sector SpecialSectorID) ([]byte, error)
	WriteSpecialSector(ctx context.Context, playerID string, sector SpecialSectorID, data []byte) error
	ClearSpecialSectors(ctx context.Context, playerID string) error
}
