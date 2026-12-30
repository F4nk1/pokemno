// PBH Ref: include/mining_game.h, src/mining_game.c, include/global.h:613, src/field_tasks.c:183-185
package minigames

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/economy/bag"
)

// Constantes del minijuego subterráneo custom de PBH (PBH: src/mining_game.c:62-84).
const (
	MiningGridRows         = 8
	MiningGridCols         = 12
	MiningMaxItems         = 6
	MiningNumCrackSegments = 6
	MiningCrackMaxState    = 5
	MiningPlacesAllActive  = uint32(0xFFFFFFFF)
)

// MiningTool identifica las 3 herramientas de minería (PBH: enum HerramientasMineria en src/mining_game.c:297-303).
type MiningTool uint8

const (
	MiningToolPickaxe MiningTool = iota // PICO: cruz +1, +1 grieta
	MiningToolHammer                    // MARTILLO: cruz +2 / esquinas +1, +2 grieta
	MiningToolBomb                      // BOMBA: 3x3 despeje instantáneo, grieta -> 5 y siguiente -> 4
)

// MiningPlacesState gestiona la máscara de 32 bits de vetas minables y su reinicio horario
// (PBH: SaveBlock2.miningPlaces en include/global.h:613, src/field_tasks.c:183-185).
type MiningPlacesState struct {
	Mask            uint32
	LastResetHourID int64 // identificador de hora (days*24 + hour) para reinicio limpio en servidor
}

// NewMiningPlacesState inicializa las 32 vetas como activas (0xFFFFFFFF) (PBH: src/new_game.c:230).
func NewMiningPlacesState() *MiningPlacesState {
	return &MiningPlacesState{
		Mask:            MiningPlacesAllActive,
		LastResetHourID: -1,
	}
}

// IsPlaceActive comprueba si la veta idx [0..31] está activa (PBH: IsMiningPlaceActive).
func (mp *MiningPlacesState) IsPlaceActive(idx uint8) bool {
	if mp == nil || idx >= 32 {
		return false
	}
	return (mp.Mask & (1 << idx)) != 0
}

// DepletePlace desactiva la veta idx [0..31] al entrar a minar (PBH: DesactiveMiningPlace).
func (mp *MiningPlacesState) DepletePlace(idx uint8) {
	if mp != nil && idx < 32 {
		mp.Mask &^= 1 << idx
	}
}

// ResetIfNewHour restablece las 32 vetas al cambiar de hora (PBH: src/field_tasks.c:183-185).
func (mp *MiningPlacesState) ResetIfNewHour(days int32, hour int8) bool {
	if mp == nil {
		return false
	}
	hourID := int64(days)*24 + int64(hour)
	if mp.LastResetHourID != hourID {
		mp.LastResetHourID = hourID
		mp.Mask = MiningPlacesAllActive
		return true
	}
	return false
}

// MiningHiddenItem describe un objeto enterrado con huella 2×2 en posiciones pares (row ∈ {0,2,4,6}, col ∈ {0,2,4,6,8,10}).
type MiningHiddenItem struct {
	ItemID    constants.Item
	Row       int
	Col       int
	Unearthed bool
}

// MiningCrackSegment modela un segmento de la barra superior de 6 grietas de derrumbe.
type MiningCrackSegment struct {
	Visible bool
	State   uint8 // 0..5
}

// MiningSession encapsula el estado autoritativo completo de una partida de minería subterránea PBH.
type MiningSession struct {
	Tiles     [MiningGridRows][MiningGridCols]uint8 // 0 = despejado, 3..7 = dureza
	Items     []MiningHiddenItem
	Cracks    [MiningNumCrackSegments]MiningCrackSegment
	Tool      MiningTool
	Collapsed bool
	Collected bool
}

// Pool exacto de 13 entradas de PBH: 9 objetos + 4 ITEM_NONE (src/mining_game.c:737-749).
var miningItemPool = [13]constants.Item{
	constants.ItemFireStone,
	constants.ItemWaterStone,
	constants.ItemAerodactylite,
	constants.ItemSkullFossil,
	constants.ItemClawFossil,
	constants.ItemLeafStone,
	constants.ItemIceStone,
	constants.ItemMaxRevive,
	constants.ItemOldAmber,
	constants.ItemNone,
	constants.ItemNone,
	constants.ItemNone,
	constants.ItemNone,
}

// NewMiningSession genera una pared 8×12 con dureza [3..7] y coloca 2..4 intentos del pool de 13 objetos
// en bloques 2×2 alineados sin solapamiento (PBH: LoadRandomTilesStones & LoadRandomItems en src/mining_game.c:730-805).
func NewMiningSession(r *rng.RNG) *MiningSession {
	ms := &MiningSession{
		Tool: MiningToolPickaxe,
	}
	if r == nil {
		return ms
	}

	// 1. Dureza aleatoria [3..7] en cada celda (8×12).
	for row := 0; row < MiningGridRows; row++ {
		for col := 0; col < MiningGridCols; col++ {
			ms.Tiles[row][col] = r.RandomMinMax(3, 7)
		}
	}

	// 2. Barajar los 13 elementos del pool (9 reales + 4 vacíos) y coordenadas pares sin solapamiento.
	numAttempts := int(r.RandomMinMax(2, 4))
	pool := make([]uint16, len(miningItemPool))
	for i, it := range miningItemPool {
		pool[i] = uint16(it)
	}
	r.ShuffleList(pool)

	cols := []uint16{0, 2, 4, 6, 8, 10}
	rows := []uint16{0, 2, 4, 6}
	r.ShuffleList(cols)
	r.ShuffleList(rows)

	for i := 0; i < numAttempts; i++ {
		itemID := constants.Item(pool[i])
		if itemID == constants.ItemNone {
			continue
		}
		ms.Items = append(ms.Items, MiningHiddenItem{
			ItemID: itemID,
			Row:    int(rows[i]),
			Col:    int(cols[i]),
		})
	}
	return ms
}

// SelectTool cambia la herramienta activa (PICO / MARTILLO / BOMBA).
func (ms *MiningSession) SelectTool(tool MiningTool) {
	if ms != nil && tool <= MiningToolBomb {
		ms.Tool = tool
	}
}

// Strike golpea en (row, col) con la herramienta activa (o tool), aplica el patrón 3×3 exacto,
// actualiza el desenterrado de objetos 2×2 y avanza las 6 grietas de derrumbe
// (PBH: UpdateTileStone, SpriteCallbackItemIconSprite, UpdateGrietas, CheckStateGrietas).
func (ms *MiningSession) Strike(row, col int, tool MiningTool) bool {
	if ms == nil || ms.Collapsed || row < 0 || row >= MiningGridRows || col < 0 || col >= MiningGridCols {
		return false
	}
	ms.Tool = tool

	// 1. Aplicar daño 3×3 centrado en (row, col).
	for dr := -1; dr <= 1; dr++ {
		for dc := -1; dc <= 1; dc++ {
			nr := row + dr
			nc := col + dc
			if nr < 0 || nr >= MiningGridRows || nc < 0 || nc >= MiningGridCols {
				continue
			}
			isCorner := dr != 0 && dc != 0
			switch tool {
			case MiningToolPickaxe:
				if !isCorner {
					applyMiningTileDamage(&ms.Tiles[nr][nc], 1)
				}
			case MiningToolHammer:
				if isCorner {
					applyMiningTileDamage(&ms.Tiles[nr][nc], 1)
				} else {
					applyMiningTileDamage(&ms.Tiles[nr][nc], 2)
				}
			case MiningToolBomb:
				ms.Tiles[nr][nc] = 0
			}
		}
	}

	// 2. Comprobar objetos 2×2 completamente desenterrados.
	for i := range ms.Items {
		it := &ms.Items[i]
		if it.Unearthed {
			continue
		}
		if ms.Tiles[it.Row][it.Col] == 0 &&
			ms.Tiles[it.Row][it.Col+1] == 0 &&
			ms.Tiles[it.Row+1][it.Col] == 0 &&
			ms.Tiles[it.Row+1][it.Col+1] == 0 {
			it.Unearthed = true
		}
	}

	// 3. Avanzar la máquina de estados exacta de las 6 grietas (PBH: UpdateGrietas en src/mining_game.c:559-597).
	ms.updateCracks(tool)
	ms.Collapsed = ms.checkCollapsed()
	return true
}

func applyMiningTileDamage(tile *uint8, dmg uint8) {
	if *tile == 0 {
		return
	}
	if *tile < dmg+3 {
		*tile = 0
	} else {
		*tile -= dmg
	}
}

func (ms *MiningSession) updateCracks(tool MiningTool) {
	allInvisible := true
	for i := 0; i < MiningNumCrackSegments; i++ {
		seg := &ms.Cracks[i]
		if !seg.Visible || seg.State == MiningCrackMaxState {
			continue
		}
		switch tool {
		case MiningToolPickaxe:
			seg.State++
		case MiningToolHammer:
			if seg.State+2 > MiningCrackMaxState {
				seg.State = MiningCrackMaxState
			} else {
				seg.State += 2
			}
		case MiningToolBomb:
			seg.State = MiningCrackMaxState
		}
		if i > 0 && seg.State == MiningCrackMaxState {
			ms.Cracks[i-1].Visible = true
			if tool == MiningToolBomb {
				ms.Cracks[i-1].State = 4
			}
		}
		allInvisible = false
	}
	if allInvisible {
		ms.Cracks[MiningNumCrackSegments-1].Visible = true
	}
}

func (ms *MiningSession) checkCollapsed() bool {
	for i := 0; i < MiningNumCrackSegments; i++ {
		if ms.Cracks[i].State != MiningCrackMaxState {
			return false
		}
	}
	return true
}

// CollectRewards entrega todos los objetos desenterrados a la mochila tras el derrumbe
// (PBH: Task_GetItems en src/mining_game.c:1003-1024).
func (ms *MiningSession) CollectRewards(playerBag *bag.Bag, bagCtx bag.BagContext) []constants.Item {
	if ms == nil || ms.Collected {
		return nil
	}
	ms.Collected = true
	var awarded []constants.Item
	for _, it := range ms.Items {
		if it.Unearthed && it.ItemID != constants.ItemNone {
			if playerBag == nil || playerBag.AddItem(it.ItemID, 1, bagCtx) {
				awarded = append(awarded, it.ItemID)
			}
		}
	}
	return awarded
}
