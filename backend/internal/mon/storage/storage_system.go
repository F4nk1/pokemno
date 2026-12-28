// PBH Ref: include/pokemon_storage_system.h, src/pokemon_storage_system.c
// Nota de portado ([mixto-grafico]): las pantallas del PC de Almacenamiento, cursores,
// iconos, wallpapers gráficos, multimovimiento visual y animaciones de liberación de GBA
// pertenecen al cliente y se descartan; aquí se porta el estado autoritativo de cajas y operaciones de PC.
package storage

import (
	"fmt"

	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
)

// Constantes del sistema de almacenamiento PC (PBH: include/pokemon_storage_system.h, src/data/wallpapers.h).
const (
	TotalBoxesCount  = 14
	InBoxRows        = 5 // 5 filas, 6 Pokémon por fila
	InBoxColumns     = 6 // 6 columnas, 5 Pokémon por columna
	InBoxCount       = InBoxRows * InBoxColumns
	BoxNameLength    = 8
	MaxFusionStorage = 4

	DefaultWallpaperCount = uint8(constants.MaxDefaultWallpaper) + 1 // PBH: MAX_DEFAULT_WALLPAPER + 1 = 4
)

// WaldaWallpaper almacena la configuración desbloqueable del fondo especial de Walda (PBH: SaveBlock1.waldaPhrase).
type WaldaWallpaper struct {
	IconID          uint8
	PatternID       uint8
	PatternUnlocked bool
	Colors          [2]uint16
	Phrase          string
}

// PokemonStorage almacena todas las cajas del PC, nombres, fondos, caja actual y fusiones (PBH: struct PokemonStorage).
type PokemonStorage struct {
	CurrentBox    uint8
	Boxes         [TotalBoxesCount][InBoxCount]entity.BoxPokemon
	BoxNames      [TotalBoxesCount]string
	BoxWallpapers [TotalBoxesCount]constants.WallpaperID
	Fusions       [MaxFusionStorage]entity.Pokemon
	Walda         WaldaWallpaper
}

// Reset inicializa todas las cajas vacías, nombres por defecto ("BOX1".."BOX14"), fondos iniciales (mod 4) y Walda
// (PBH: ResetPokemonStorageSystem en src/pokemon_storage_system.c:1615-1632).
func (ps *PokemonStorage) Reset() {
	if ps == nil {
		return
	}
	ps.CurrentBox = 0
	for boxID := 0; boxID < TotalBoxesCount; boxID++ {
		for pos := 0; pos < InBoxCount; pos++ {
			entity.ZeroBoxMonData(&ps.Boxes[boxID][pos])
		}
		ps.BoxNames[boxID] = fmt.Sprintf("BOX%d", boxID+1)
		ps.BoxWallpapers[boxID] = constants.WallpaperID(uint8(boxID) % DefaultWallpaperCount)
	}
	for i := 0; i < MaxFusionStorage; i++ {
		entity.ZeroMonData(&ps.Fusions[i])
	}
	ps.ResetWaldaWallpaper()
}

// GetCurrentBox devuelve el índice de la caja activa (PBH: StorageGetCurrentBox).
func (ps *PokemonStorage) GetCurrentBox() uint8 {
	if ps == nil {
		return 0
	}
	return ps.CurrentBox
}

// SetCurrentBox actualiza la caja activa si está dentro de rango (PBH: SetCurrentBox).
func (ps *PokemonStorage) SetCurrentBox(boxID uint8) {
	if ps != nil && boxID < TotalBoxesCount {
		ps.CurrentBox = boxID
	}
}

// CountMonsInBox cuenta los Pokémon almacenados en la caja boxID (PBH: CountMonsInBox).
func (ps *PokemonStorage) CountMonsInBox(boxID uint8) uint8 {
	if ps == nil || boxID >= TotalBoxesCount {
		return 0
	}
	var count uint8
	for i := 0; i < InBoxCount; i++ {
		if ps.Boxes[boxID][i].EffectiveSpecies() != constants.SpeciesNone {
			count++
		}
	}
	return count
}

// GetFirstFreeBoxSpot devuelve el primer índice vacío (0..29) en boxID o -1 si está llena (PBH: GetFirstFreeBoxSpot).
func (ps *PokemonStorage) GetFirstFreeBoxSpot(boxID uint8) int16 {
	if ps == nil || boxID >= TotalBoxesCount {
		return -1
	}
	for i := 0; i < InBoxCount; i++ {
		if ps.Boxes[boxID][i].EffectiveSpecies() == constants.SpeciesNone {
			return int16(i)
		}
	}
	return -1
}

// SetBoxMonAt escribe una copia de src en (boxID, boxPosition) (PBH: SetBoxMonAt).
func (ps *PokemonStorage) SetBoxMonAt(boxID, boxPosition uint8, src *entity.BoxPokemon) bool {
	if ps == nil || src == nil || boxID >= TotalBoxesCount || boxPosition >= InBoxCount {
		return false
	}
	ps.Boxes[boxID][boxPosition] = *src
	return true
}

// CopyBoxMonAt copia el BoxPokemon de (boxID, boxPosition) en dst (PBH: CopyBoxMonAt).
func (ps *PokemonStorage) CopyBoxMonAt(boxID, boxPosition uint8, dst *entity.BoxPokemon) bool {
	if ps == nil || dst == nil || boxID >= TotalBoxesCount || boxPosition >= InBoxCount {
		return false
	}
	*dst = ps.Boxes[boxID][boxPosition]
	return true
}

// ZeroBoxMonAt vacía el slot (boxID, boxPosition) (PBH: ZeroBoxMonAt).
func (ps *PokemonStorage) ZeroBoxMonAt(boxID, boxPosition uint8) {
	if ps != nil && boxID < TotalBoxesCount && boxPosition < InBoxCount {
		entity.ZeroBoxMonData(&ps.Boxes[boxID][boxPosition])
	}
}

// BoxMonAtToMon expande el BoxPokemon almacenado en (boxID, boxPosition) en dst (PBH: BoxMonAtToMon).
func (ps *PokemonStorage) BoxMonAtToMon(boxID, boxPosition uint8, dst *entity.Pokemon, snap *catalog.CatalogSnapshot, battleCfg config.BattleConfig) bool {
	if ps == nil || dst == nil || boxID >= TotalBoxesCount || boxPosition >= InBoxCount {
		return false
	}
	entity.BoxMonToMon(&ps.Boxes[boxID][boxPosition], dst, snap, battleCfg)
	return true
}

// GetBoxedMonPtr devuelve el puntero al BoxPokemon almacenado en (boxID, boxPosition), o nil si está fuera de rango (PBH: GetBoxedMonPtr).
func (ps *PokemonStorage) GetBoxedMonPtr(boxID, boxPosition uint8) *entity.BoxPokemon {
	if ps == nil || boxID >= TotalBoxesCount || boxPosition >= InBoxCount {
		return nil
	}
	return &ps.Boxes[boxID][boxPosition]
}

// CheckFreeSpace indica si existe al menos un espacio libre en alguna de las 14 cajas (PBH: CheckFreePokemonStorageSpace).
func (ps *PokemonStorage) CheckFreeSpace() bool {
	if ps == nil {
		return false
	}
	for i := 0; i < TotalBoxesCount; i++ {
		for j := 0; j < InBoxCount; j++ {
			if !ps.Boxes[i][j].HasSpecies {
				return true
			}
		}
	}
	return false
}

// IsFull indica si todas las cajas del PC están llenas (PBH: IsPokemonStorageFull).
func (ps *PokemonStorage) IsFull() bool {
	if ps == nil {
		return true
	}
	for i := 0; i < TotalBoxesCount; i++ {
		for j := 0; j < InBoxCount; j++ {
			if ps.Boxes[i][j].EffectiveSpecies() == constants.SpeciesNone {
				return false
			}
		}
	}
	return true
}

// CheckBoxMonSanityAt verifica que el slot contiene un Pokémon válido (tiene especie y no es huevo ni bad egg; PBH: CheckBoxMonSanityAt).
func (ps *PokemonStorage) CheckBoxMonSanityAt(boxID, boxPosition uint32) bool {
	if ps == nil || boxID >= TotalBoxesCount || boxPosition >= InBoxCount {
		return false
	}
	mon := &ps.Boxes[boxID][boxPosition]
	return mon.HasSpecies && !mon.IsEgg && !mon.IsBadEgg
}

// CountStorageNonEggMons cuenta todos los Pokémon no-huevo almacenados en el PC (PBH: CountStorageNonEggMons).
func (ps *PokemonStorage) CountStorageNonEggMons() uint32 {
	if ps == nil {
		return 0
	}
	var count uint32
	for i := 0; i < TotalBoxesCount; i++ {
		for j := 0; j < InBoxCount; j++ {
			mon := &ps.Boxes[i][j]
			if mon.HasSpecies && !mon.IsEgg {
				count++
			}
		}
	}
	return count
}

// CountAllStorageMons cuenta todos los Pokémon y huevos almacenados en el PC (PBH: CountAllStorageMons).
func (ps *PokemonStorage) CountAllStorageMons() uint32 {
	if ps == nil {
		return 0
	}
	var count uint32
	for i := 0; i < TotalBoxesCount; i++ {
		for j := 0; j < InBoxCount; j++ {
			mon := &ps.Boxes[i][j]
			if mon.HasSpecies || mon.IsEgg {
				count++
			}
		}
	}
	return count
}

// AnyStorageMonWithMove indica si algún Pokémon no-huevo del PC conoce move (PBH: AnyStorageMonWithMove).
func (ps *PokemonStorage) AnyStorageMonWithMove(move constants.Move) bool {
	if ps == nil || move == constants.MoveNone {
		return false
	}
	for i := 0; i < TotalBoxesCount; i++ {
		for j := 0; j < InBoxCount; j++ {
			mon := &ps.Boxes[i][j]
			if mon.HasSpecies && !mon.IsEgg && entity.BoxMonKnowsMove(mon, move) {
				return true
			}
		}
	}
	return false
}

// CopyMonToPC busca el primer slot libre empezando en startBox (con wrap-around), restaura los PP del Pokémon,
// copia mon.Box al PC y devuelve (MonGivenToPC, boxID, boxPos) o (MonCantGive, 0, 0) si el PC está lleno
// (PBH: CopyMonToPC en src/pokemon.c).
func (ps *PokemonStorage) CopyMonToPC(mon *entity.Pokemon, startBox uint8, snap *catalog.CatalogSnapshot) (constants.MonGiveResult, uint8, uint8) {
	if ps == nil || mon == nil {
		return constants.MonCantGive, 0, 0
	}
	if startBox >= TotalBoxesCount {
		startBox = ps.CurrentBox
	}
	boxNo := startBox
	for {
		for boxPos := uint8(0); boxPos < InBoxCount; boxPos++ {
			if ps.Boxes[boxNo][boxPos].EffectiveSpecies() == constants.SpeciesNone {
				entity.MonRestorePP(mon, snap)
				ps.Boxes[boxNo][boxPos] = mon.Box
				return constants.MonGivenToPC, boxNo, boxPos
			}
		}
		boxNo++
		if boxNo >= TotalBoxesCount {
			boxNo = 0
		}
		if boxNo == startBox {
			break
		}
	}
	return constants.MonCantGive, 0, 0
}

// AdvanceStorageMonIndex busca el siguiente/anterior índice ocupado en boxMons según mode
// (mode 0/1: adelante, 2/3: atrás; mode 1/3 incluye huevos, 0/2 excluye huevos; PBH: AdvanceStorageMonIndex).
func AdvanceStorageMonIndex(boxMons []entity.BoxPokemon, currIndex, maxIndex, mode uint8) int16 {
	direction := -1
	if mode == 0 || mode == 1 {
		direction = 1
	}
	includeEggs := mode == 1 || mode == 3

	limit := int(maxIndex)
	if limit >= len(boxMons) {
		limit = len(boxMons) - 1
	}

	for i := int(int8(currIndex)) + direction; i >= 0 && i <= limit; i += direction {
		if boxMons[i].EffectiveSpecies() != constants.SpeciesNone {
			if includeEggs || !boxMons[i].IsEggOrBadEgg() {
				return int16(i)
			}
		}
	}
	return -1
}

// --- Walda Wallpaper (PBH: SECTION Walda en src/pokemon_storage_system.c) ---

// ResetWaldaWallpaper restablece el estado del fondo especial de Walda (PBH: ResetWaldaWallpaper).
func (ps *PokemonStorage) ResetWaldaWallpaper() {
	if ps == nil {
		return
	}
	// RGB(21, 25, 30) = 0x7B35, RGB(6, 12, 24) = 0x6186
	ps.Walda = WaldaWallpaper{
		Colors: [2]uint16{(30 << 10) | (25 << 5) | 21, (24 << 10) | (12 << 5) | 6},
	}
}

func (ps *PokemonStorage) GetWaldaWallpaperPatternID() uint8 {
	if ps == nil {
		return 0
	}
	return ps.Walda.PatternID
}

func (ps *PokemonStorage) SetWaldaWallpaperPatternID(id uint8) {
	if ps != nil && id < constants.WaldaPatternCount {
		ps.Walda.PatternID = id
	}
}

func (ps *PokemonStorage) GetWaldaWallpaperIconID() uint8 {
	if ps == nil {
		return 0
	}
	return ps.Walda.IconID
}

func (ps *PokemonStorage) SetWaldaWallpaperIconID(id uint8) {
	if ps != nil && id < constants.WaldaIconCount {
		ps.Walda.IconID = id
	}
}

func (ps *PokemonStorage) SetWaldaWallpaperLockedOrUnlocked(unlocked bool) {
	if ps != nil {
		ps.Walda.PatternUnlocked = unlocked
	}
}

func (ps *PokemonStorage) IsWaldaWallpaperUnlocked() bool {
	return ps != nil && ps.Walda.PatternUnlocked
}

func (ps *PokemonStorage) SetWaldaWallpaperColors(bgColor, fgColor uint16) {
	if ps != nil {
		ps.Walda.Colors[0] = bgColor
		ps.Walda.Colors[1] = fgColor
	}
}

func (ps *PokemonStorage) GetWaldaWallpaperColors() (bgColor, fgColor uint16) {
	if ps == nil {
		return 0, 0
	}
	return ps.Walda.Colors[0], ps.Walda.Colors[1]
}

func (ps *PokemonStorage) SetWaldaPhrase(phrase string) {
	if ps != nil {
		ps.Walda.Phrase = phrase
	}
}

func (ps *PokemonStorage) GetWaldaPhrase() string {
	if ps == nil {
		return ""
	}
	return ps.Walda.Phrase
}

func (ps *PokemonStorage) IsWaldaPhraseEmpty() bool {
	return ps == nil || ps.Walda.Phrase == ""
}

// --- Nombres, fondos, marcas y operaciones autoritativas del PC (PBH: src/pokemon_storage_system.c) ---

// GetBoxName devuelve el nombre asignado a boxID (PBH: GetBoxNamePtr).
func (ps *PokemonStorage) GetBoxName(boxID uint8) string {
	if ps == nil || boxID >= TotalBoxesCount {
		return ""
	}
	return ps.BoxNames[boxID]
}

// SetBoxName cambia el nombre de boxID truncado a BoxNameLength runas.
func (ps *PokemonStorage) SetBoxName(boxID uint8, name string) bool {
	if ps == nil || boxID >= TotalBoxesCount {
		return false
	}
	runes := []rune(name)
	if len(runes) > BoxNameLength {
		runes = runes[:BoxNameLength]
	}
	ps.BoxNames[boxID] = string(runes)
	return true
}

// GetBoxWallpaper devuelve el fondo de caja de boxID (PBH: GetBoxWallpaper).
func (ps *PokemonStorage) GetBoxWallpaper(boxID uint8) constants.WallpaperID {
	if ps == nil || boxID >= TotalBoxesCount {
		return constants.WallpaperForest
	}
	return ps.BoxWallpapers[boxID]
}

// SetBoxWallpaper cambia el fondo de caja de boxID si es válido (PBH: SetBoxWallpaper).
func (ps *PokemonStorage) SetBoxWallpaper(boxID uint8, wallpaper constants.WallpaperID) bool {
	if ps == nil || boxID >= TotalBoxesCount || wallpaper >= constants.WallpaperCount {
		return false
	}
	ps.BoxWallpapers[boxID] = wallpaper
	return true
}

// SetBoxMonMarkings actualiza la máscara de 4 marcas de un BoxPokemon en PC (PBH: SetCurrentBoxMonData MON_DATA_MARKINGS).
func (ps *PokemonStorage) SetBoxMonMarkings(boxID, boxPos, markings uint8) bool {
	boxMon := ps.GetBoxedMonPtr(boxID, boxPos)
	if boxMon == nil || boxMon.EffectiveSpecies() == constants.SpeciesNone {
		return false
	}
	boxMon.Markings = markings & entity.MarkingsMask
	return true
}

// StorageContext agrupa configuración y callbacks para las operaciones autoritativas del Sistema de Almacenamiento.
type StorageContext struct {
	Snap               *catalog.CatalogSnapshot
	BattleCfg          config.BattleConfig
	OverworldCfg       config.OverworldConfig
	FormEnv            entity.FormChangeEnv
	AddBagItem         func(item constants.Item, count uint16) bool
	IsPokemonLeagueMap bool // true en MAP_EVER_GRANDE_CITY_POKEMON_LEAGUE_1F/2F (sRestrictedReleaseMoves)
}

// CopyMonToPCFromCurrentBox inserta mon en el primer slot libre empezando por ps.CurrentBox
// (PBH: CopyMonToPC en src/pokemon.c:3431-3460).
func (ps *PokemonStorage) CopyMonToPCFromCurrentBox(mon *entity.Pokemon, snap *catalog.CatalogSnapshot) (constants.MonGiveResult, uint8, uint8) {
	if ps == nil {
		return constants.MonCantGive, 0, 0
	}
	return ps.CopyMonToPC(mon, ps.CurrentBox, snap)
}

// SetMonFormPSS aplica un cambio de forma por depósito/retiro sobre un BoxPokemon del PC (PBH: SetMonFormPSS).
func SetMonFormPSS(boxMon *entity.BoxPokemon, method constants.FormChange, ctx StorageContext) bool {
	if boxMon == nil {
		return false
	}
	return entity.TryBoxMonFormChange(boxMon, ctx.Snap, method, constants.ItemNone, 0, ctx.FormEnv)
}

// SetMonFormPSSItemHold aplica FORM_CHANGE_ITEM_HOLD sobre un BoxPokemon del PC (PBH: SetMonFormPSS_ItemHold).
func SetMonFormPSSItemHold(boxMon *entity.BoxPokemon, ctx StorageContext) bool {
	if boxMon == nil {
		return false
	}
	return entity.TryBoxMonFormChange(boxMon, ctx.Snap, constants.FormChangeItemHold, constants.ItemNone, 0, ctx.FormEnv)
}

// IsRemovingLastPartyMon indica si retirar/mover partySlot dejaría al jugador sin Pokémon vivos no-huevo en el equipo
// (PBH: IsRemovingLastPartyMon en src/pokemon_storage_system.c:6896-6902).
func IsRemovingLastPartyMon(party *Party, partySlot uint8) bool {
	if party == nil || partySlot >= constants.PartySize {
		return true
	}
	return party.CountAliveNonEggMonsExcept(partySlot) == 0
}

// CanPlaceMon comprueba si el destino (equipo o caja) está vacío para depositar/colocar un Pokémon
// (PBH: CanPlaceMon en src/pokemon_storage_system.c:6904-6915).
func (ps *PokemonStorage) CanPlaceMon(party *Party, inParty bool, boxID, pos uint8) bool {
	if inParty {
		return party != nil && pos < constants.PartySize && party.Mons[pos].Box.EffectiveSpecies() == constants.SpeciesNone
	}
	if ps == nil || boxID >= TotalBoxesCount || pos >= InBoxCount {
		return false
	}
	return ps.Boxes[boxID][pos].SpeciesOrEgg() == constants.SpeciesNone
}

// CanShiftMon comprueba si se puede intercambiar movingMon con el slot destino sin dejar al equipo sin Pokémon vivos
// (PBH: CanShiftMon en src/pokemon_storage_system.c:6917-6929).
func CanShiftMon(party *Party, movingMon *entity.Pokemon, inParty bool, pos uint8) bool {
	if movingMon == nil {
		return false
	}
	if inParty {
		if party == nil || pos >= constants.PartySize {
			return false
		}
		if party.CountAliveNonEggMonsExcept(pos) == 0 {
			if movingMon.Box.IsEggOrBadEgg() || movingMon.HP == 0 {
				return false
			}
		}
	}
	return true
}

// DepositPartyMonToBox deposita party.Mons[partySlot] en el primer hueco libre de boxID,
// respetando la guarda de último Pokémon vivo, rechazo de Carta equipada, curación OW_PC_HEAL <= Gen7
// y FormChangeDeposit (PBH: TryStorePartyMonInBox / SetPlacedMonData en src/pokemon_storage_system.c:6468-6528).
func (ps *PokemonStorage) DepositPartyMonToBox(party *Party, partySlot uint8, boxID uint8, ctx StorageContext) (bool, uint8) {
	if ps == nil || party == nil || partySlot >= constants.PartySize || boxID >= TotalBoxesCount {
		return false, 0
	}
	mon := &party.Mons[partySlot]
	if mon.Box.EffectiveSpecies() == constants.SpeciesNone {
		return false, 0
	}
	if IsRemovingLastPartyMon(party, partySlot) || entity.MonHasMail(mon) {
		return false, 0
	}
	freeSpot := ps.GetFirstFreeBoxSpot(boxID)
	if freeSpot < 0 {
		return false, 0
	}

	moving := *mon
	if ctx.OverworldCfg.PCHeal <= constants.Gen7 {
		entity.HealPokemon(&moving, ctx.Snap)
	}
	ps.Boxes[boxID][freeSpot] = moving.Box
	SetMonFormPSS(&ps.Boxes[boxID][freeSpot], constants.FormChangeDeposit, ctx)

	entity.ZeroMonData(mon)
	party.CompactSlots()
	party.CalculateCount()
	return true, uint8(freeSpot)
}

// WithdrawBoxMonToParty extrae el BoxPokemon de (boxID, boxPos) al primer slot libre del equipo,
// aplicando curación OW_PC_HEAL <= Gen7 y FormChangeWithdraw (PBH: SetPlacedMonData en src/pokemon_storage_system.c:6468-6489).
func (ps *PokemonStorage) WithdrawBoxMonToParty(party *Party, boxID, boxPos uint8, ctx StorageContext) (bool, uint8) {
	if ps == nil || party == nil || boxID >= TotalBoxesCount || boxPos >= InBoxCount {
		return false, 0
	}
	boxMon := &ps.Boxes[boxID][boxPos]
	if boxMon.EffectiveSpecies() == constants.SpeciesNone {
		return false, 0
	}
	partyCount := party.CalculateCount()
	if partyCount >= constants.PartySize {
		return false, 0
	}

	var expanded entity.Pokemon
	entity.BoxMonToMon(boxMon, &expanded, ctx.Snap, ctx.BattleCfg)
	if ctx.OverworldCfg.PCHeal <= constants.Gen7 {
		entity.HealPokemon(&expanded, ctx.Snap)
	}
	party.Mons[partyCount] = expanded
	SetMonFormPSS(&party.Mons[partyCount].Box, constants.FormChangeWithdraw, ctx)
	entity.CalculateMonStats(&party.Mons[partyCount], ctx.Snap, ctx.BattleCfg)
	ps.ZeroBoxMonAt(boxID, boxPos)
	party.CalculateCount()
	return true, partyCount
}

// MoveOrSwapBoxSlot mueve o intercambia un Pokémon entre (srcBox, srcPos) y (dstBox, dstPos) dentro del PC
// (PBH: SetMovingMonData / SetPlacedMonData / SetShiftedMonData).
func (ps *PokemonStorage) MoveOrSwapBoxSlot(srcBox, srcPos, dstBox, dstPos uint8, ctx StorageContext) bool {
	if ps == nil || srcBox >= TotalBoxesCount || srcPos >= InBoxCount || dstBox >= TotalBoxesCount || dstPos >= InBoxCount {
		return false
	}
	if srcBox == dstBox && srcPos == dstPos {
		return true
	}
	src := ps.Boxes[srcBox][srcPos]
	if src.EffectiveSpecies() == constants.SpeciesNone {
		return false
	}
	if ctx.OverworldCfg.PCHeal <= constants.Gen7 {
		entity.HealBoxPokemon(&src, ctx.Snap)
	}
	dst := ps.Boxes[dstBox][dstPos]
	ps.Boxes[dstBox][dstPos] = src
	SetMonFormPSS(&ps.Boxes[dstBox][dstPos], constants.FormChangeDeposit, ctx)
	ps.Boxes[srcBox][srcPos] = dst
	return true
}

// SwapPartyAndBoxMon intercambia party.Mons[partySlot] con ps.Boxes[boxID][boxPos] verificando CanShiftMon,
// Carta equipada, OW_PC_HEAL <= Gen7 y cambios de forma de depósito/retiro.
func (ps *PokemonStorage) SwapPartyAndBoxMon(party *Party, partySlot, boxID, boxPos uint8, ctx StorageContext) bool {
	if ps == nil || party == nil || partySlot >= constants.PartySize || boxID >= TotalBoxesCount || boxPos >= InBoxCount {
		return false
	}
	partyMon := &party.Mons[partySlot]
	boxMon := &ps.Boxes[boxID][boxPos]
	if partyMon.Box.EffectiveSpecies() == constants.SpeciesNone || boxMon.EffectiveSpecies() == constants.SpeciesNone {
		return false
	}
	if entity.MonHasMail(partyMon) {
		return false
	}

	var incoming entity.Pokemon
	entity.BoxMonToMon(boxMon, &incoming, ctx.Snap, ctx.BattleCfg)
	if ctx.OverworldCfg.PCHeal <= constants.Gen7 {
		entity.HealPokemon(&incoming, ctx.Snap)
	}
	if !CanShiftMon(party, &incoming, true, partySlot) {
		return false
	}

	outgoing := *partyMon
	if ctx.OverworldCfg.PCHeal <= constants.Gen7 {
		entity.HealPokemon(&outgoing, ctx.Snap)
	}

	ps.Boxes[boxID][boxPos] = outgoing.Box
	SetMonFormPSS(&ps.Boxes[boxID][boxPos], constants.FormChangeDeposit, ctx)

	party.Mons[partySlot] = incoming
	SetMonFormPSS(&party.Mons[partySlot].Box, constants.FormChangeWithdraw, ctx)
	entity.CalculateMonStats(&party.Mons[partySlot], ctx.Snap, ctx.BattleCfg)
	return true
}

// MultiMoveBoxMons mueve en bloque un conjunto de posiciones de srcBox a las posiciones equivalentes en dstBox
// si todas las posiciones destino están vacías (PBH: PlaceSelectedMons en src/pokemon_storage_system.c:8725-8750).
func (ps *PokemonStorage) MultiMoveBoxMons(srcBox uint8, srcPositions []uint8, dstBox uint8, dstPositions []uint8, ctx StorageContext) bool {
	if ps == nil || srcBox >= TotalBoxesCount || dstBox >= TotalBoxesCount || len(srcPositions) == 0 || len(srcPositions) != len(dstPositions) {
		return false
	}
	// Validar destinos sin solapar posiciones ocupadas ajenas a la selección.
	srcSet := make(map[uint8]bool, len(srcPositions))
	for _, sp := range srcPositions {
		if sp >= InBoxCount {
			return false
		}
		srcSet[sp] = true
	}
	for _, dp := range dstPositions {
		if dp >= InBoxCount {
			return false
		}
		if ps.Boxes[dstBox][dp].EffectiveSpecies() != constants.SpeciesNone && !(srcBox == dstBox && srcSet[dp]) {
			return false
		}
	}

	snapshot := make([]entity.BoxPokemon, len(srcPositions))
	for i, sp := range srcPositions {
		snapshot[i] = ps.Boxes[srcBox][sp]
		entity.ZeroBoxMonData(&ps.Boxes[srcBox][sp])
	}
	for i, dp := range dstPositions {
		mon := snapshot[i]
		if mon.EffectiveSpecies() != constants.SpeciesNone && ctx.OverworldCfg.PCHeal <= constants.Gen7 {
			entity.HealBoxPokemon(&mon, ctx.Snap)
		}
		ps.Boxes[dstBox][dp] = mon
	}
	return true
}

// AtLeastThreeUsableMons devuelve true si el jugador posee al menos 3 Pokémon utilizables
// sumando equipo, PC y un eventual Pokémon en movimiento (PBH: AtLeastThreeUsableMons en src/pokemon_storage_system.c:6692-6723).
func (ps *PokemonStorage) AtLeastThreeUsableMons(party *Party, hasMovingMon bool) bool {
	count := 0
	if hasMovingMon {
		count = 1
	}
	if party != nil {
		for j := 0; j < constants.PartySize; j++ {
			if party.Mons[j].Box.HasSpecies {
				count++
			}
		}
		if count >= 3 {
			return true
		}
	}
	if ps != nil {
		for i := uint32(0); i < TotalBoxesCount; i++ {
			for j := uint32(0); j < InBoxCount; j++ {
				if ps.CheckBoxMonSanityAt(i, j) {
					count++
					if count >= 3 {
						return true
					}
				}
			}
		}
	}
	return false
}

func restrictedReleaseMoves(isPokemonLeagueMap bool) []constants.Move {
	if isPokemonLeagueMap {
		return []constants.Move{
			constants.MoveSurf,
			constants.MoveDive,
			constants.MoveStrength,
			constants.MoveRockSmash,
			constants.MovesCount,
		}
	}
	return []constants.Move{
		constants.MoveSurf,
		constants.MoveDive,
		constants.MovesCount,
	}
}

// CanReleaseMon evalúa la protección anti-softlock de liberación del PC: exige >= 3 Pokémon utilizables,
// rechaza Carta equipada y comprueba que ningún movimiento restringido (Surf/Buceo siempre;
// Fuerza/Golpe Roca en Liga Pokémon 1F/2F) quede sin otro portador en equipo o PC
// (PBH: InitCanReleaseMonVars + RunCanReleaseMon en src/pokemon_storage_system.c:6643-6795).
func (ps *PokemonStorage) CanReleaseMon(party *Party, inParty bool, boxID, pos uint8, isPokemonLeagueMap bool) bool {
	if !ps.AtLeastThreeUsableMons(party, false) {
		return false
	}

	var targetBox *entity.BoxPokemon
	if inParty {
		if party == nil || pos >= constants.PartySize {
			return false
		}
		if entity.MonHasMail(&party.Mons[pos]) || IsRemovingLastPartyMon(party, pos) {
			return false
		}
		targetBox = &party.Mons[pos].Box
	} else {
		targetBox = ps.GetBoxedMonPtr(boxID, pos)
		if targetBox == nil {
			return false
		}
	}
	if targetBox.EffectiveSpecies() == constants.SpeciesNone || targetBox.IsEggOrBadEgg() {
		return false
	}

	moves := restrictedReleaseMoves(isPokemonLeagueMap)
	restrictedMask := targetBox.KnownMovesMask(moves)
	if restrictedMask == 0 {
		return true
	}

	if party != nil {
		for i := uint8(0); i < constants.PartySize; i++ {
			if inParty && i == pos {
				continue
			}
			restrictedMask &^= party.Mons[i].KnownMovesMask(moves)
			if restrictedMask == 0 {
				return true
			}
		}
	}
	if ps != nil {
		for b := uint8(0); b < TotalBoxesCount; b++ {
			for p := uint8(0); p < InBoxCount; p++ {
				if !inParty && b == boxID && p == pos {
					continue
				}
				restrictedMask &^= ps.Boxes[b][p].KnownMovesMask(moves)
				if restrictedMask == 0 {
					return true
				}
			}
		}
	}
	return restrictedMask == 0
}

// ReleaseMon libera el Pokémon seleccionado tras verificar CanReleaseMon, devolviendo su objeto equipado
// a la bolsa si OW_PC_RELEASE_ITEM >= Gen8 (PBH: ReleaseMon en src/pokemon_storage_system.c:6569-6604).
func (ps *PokemonStorage) ReleaseMon(party *Party, inParty bool, boxID, pos uint8, ctx StorageContext) bool {
	if !ps.CanReleaseMon(party, inParty, boxID, pos, ctx.IsPokemonLeagueMap) {
		return false
	}

	heldItem := constants.ItemNone
	if inParty {
		if ctx.OverworldCfg.PCReleaseItem >= constants.Gen8 {
			heldItem = party.Mons[pos].Box.HeldItem
		}
		entity.ZeroMonData(&party.Mons[pos])
		party.CompactSlots()
		party.CalculateCount()
	} else {
		if ctx.OverworldCfg.PCReleaseItem >= constants.Gen8 {
			heldItem = ps.Boxes[boxID][pos].HeldItem
		}
		ps.ZeroBoxMonAt(boxID, pos)
	}

	if heldItem != constants.ItemNone && ctx.AddBagItem != nil {
		ctx.AddBagItem(heldItem, 1)
	}
	return true
}

// MoveItemInPC mueve o intercambia objetos equipados entre dos Pokémon de equipo o PC,
// rechazando Huevos y Cartas y disparando SetMonFormPSSItemHold en ambos extremos
// (PBH: MoveItem / SetMonFormPSS_ItemHold en src/pokemon_storage_system.c:8975-9090).
func (ps *PokemonStorage) MoveItemInPC(
	party *Party,
	fromInParty bool, fromBox, fromPos uint8,
	toInParty bool, toBox, toPos uint8,
	ctx StorageContext,
) bool {
	if fromInParty == toInParty && fromBox == toBox && fromPos == toPos {
		return false
	}
	getBox := func(inParty bool, b, p uint8) (*entity.BoxPokemon, *entity.Pokemon) {
		if inParty {
			if party == nil || p >= constants.PartySize {
				return nil, nil
			}
			return &party.Mons[p].Box, &party.Mons[p]
		}
		return ps.GetBoxedMonPtr(b, p), nil
	}
	srcBox, srcMon := getBox(fromInParty, fromBox, fromPos)
	dstBox, dstMon := getBox(toInParty, toBox, toPos)
	if srcBox == nil || dstBox == nil {
		return false
	}
	if srcBox.EffectiveSpecies() == constants.SpeciesNone || dstBox.EffectiveSpecies() == constants.SpeciesNone {
		return false
	}
	if srcBox.IsEggOrBadEgg() || dstBox.IsEggOrBadEgg() {
		return false
	}
	if entity.ItemIsMail(srcBox.HeldItem) || entity.ItemIsMail(dstBox.HeldItem) {
		return false
	}
	if srcMon != nil && entity.MonHasMail(srcMon) {
		return false
	}
	if dstMon != nil && entity.MonHasMail(dstMon) {
		return false
	}

	srcBox.HeldItem, dstBox.HeldItem = dstBox.HeldItem, srcBox.HeldItem
	SetMonFormPSSItemHold(srcBox, ctx)
	SetMonFormPSSItemHold(dstBox, ctx)
	if srcMon != nil {
		entity.CalculateMonStats(srcMon, ctx.Snap, ctx.BattleCfg)
	}
	if dstMon != nil {
		entity.CalculateMonStats(dstMon, ctx.Snap, ctx.BattleCfg)
	}
	return true
}

// RemoveSelectedPcMon extrae el Pokémon de (boxID, boxPos) hacia dst y limpia el slot del PC
// (PBH: RemoveSelectedPcMon en src/pokemon_storage_system.c:10065-10070).
func (ps *PokemonStorage) RemoveSelectedPcMon(boxID, boxPos uint8, dst *entity.Pokemon, snap *catalog.CatalogSnapshot, battleCfg config.BattleConfig) bool {
	boxMon := ps.GetBoxedMonPtr(boxID, boxPos)
	if boxMon == nil || dst == nil || boxMon.EffectiveSpecies() == constants.SpeciesNone {
		return false
	}
	entity.BoxMonToMon(boxMon, dst, snap, battleCfg)
	entity.ZeroBoxMonData(boxMon)
	return true
}
