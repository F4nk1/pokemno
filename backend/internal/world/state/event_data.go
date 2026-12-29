// PBH Ref: src/event_data.c, include/event_data.h, data/event_scripts.s (gSpecialVars), src/overworld.c (L482-524 GameStats)
package state

import "github.com/F4nk1/pokemno/backend/internal/constants"

const (
	persistentFlagsBytes = (int(constants.FlagsCount) + 7) / 8
	specialFlagsBytes    = int(constants.NumSpecialFlags) / 8
	tempFlagsBytes       = int(constants.NumTempFlags) / 8
	dailyFlagsBytes      = int(constants.NumDailyFlags) / 8
	trainerFlagsBytes    = (int(constants.TrainersCountEmerald) + 7) / 8
	testFlagsBytes       = 1
	testFlagsCount       = testFlagsBytes * 8
	testVarsCount        = 8

	// Valores mágicos de verificación usados en PBH (src/event_data.c).
	nationalDexMagicValue uint16 = 0x302
	resetRTCMagicValue    uint16 = 0x920
	maxGameStatValue      uint32 = 0xFFFFFF
)

var badgeFlags = [constants.NumBadges]constants.FlagID{
	constants.FlagBadge01Get,
	constants.FlagBadge02Get,
	constants.FlagBadge03Get,
	constants.FlagBadge04Get,
	constants.FlagBadge05Get,
	constants.FlagBadge06Get,
	constants.FlagBadge07Get,
	constants.FlagBadge08Get,
}

// BadgeFlags devuelve una copia de la tabla de flags de medallas de Hoenn (PBH: gBadgeFlags).
func BadgeFlags() [constants.NumBadges]constants.FlagID {
	return badgeFlags
}

// WorldState encapsula el estado base de flags, variables, estadísticas de partida y clima
// del jugador en el overworld (PBH: SaveBlock1 flags/vars/trainerFlags/gameStats/weather,
// sSpecialFlags, gSpecialVar_*, sTestFlags/sTestVars y modo de Pokédex Nacional).
type WorldState struct {
	// Bitsets de flags persistentes (incluye temp y daily), especiales, entrenadores y testing.
	Flags        [persistentFlagsBytes]uint8
	SpecialFlags [specialFlagsBytes]uint8
	TrainerFlags [trainerFlagsBytes]uint8
	TestFlags    [testFlagsBytes]uint8

	// Variables persistentes (0x4000..0x40FF) y de testing (0x9000..0x9007).
	Vars     [constants.VarsCount]uint16
	TestVars [testVarsCount]uint16

	// Variables especiales de script (PBH: gSpecialVar_* en src/event_data.c y data/event_scripts.s).
	SpecialVar0x8000                 uint16
	SpecialVar0x8001                 uint16
	SpecialVar0x8002                 uint16
	SpecialVar0x8003                 uint16
	SpecialVar0x8004                 uint16
	SpecialVar0x8005                 uint16
	SpecialVar0x8006                 uint16
	SpecialVar0x8007                 uint16
	SpecialVar0x8008                 uint16
	SpecialVar0x8009                 uint16
	SpecialVar0x800A                 uint16
	SpecialVar0x800B                 uint16
	SpecialVarFacing                 uint16
	SpecialVarResult                 uint16
	SpecialVarItemID                 uint16
	SpecialVarLastTalked             uint16
	SpecialVarContestRank            uint16
	SpecialVarContestCategory        uint16
	SpecialVarMonBoxID               uint16
	SpecialVarMonBoxPos              uint16
	SpecialVarUnused0x8014           uint16
	SpecialVarTrainerBattleOpponentA uint16

	// Estado de Pokédex Nacional manipulado por Enable/Disable/IsNationalPokedexEnabled.
	NationalModeEnabled bool
	PokedexMode         constants.DexMode
	PokedexOrder        uint8

	// Estadísticas de partida (PBH: src/overworld.c:482-524).
	GameStats     [constants.NumGameStats]uint32
	EncryptionKey uint32

	// Estado de clima del overworld (PBH: gWeatherPtr + SaveBlock1 weather/weatherCycleStage).
	Weather WeatherState
}

// NewWorldState crea un WorldState inicializado en cero con estado de clima listo.
func NewWorldState() *WorldState {
	w := &WorldState{}
	w.InitEventData()
	w.Weather.WeatherChangeComplete = true
	w.Weather.CurrentAbnormalWeather = constants.WeatherDownpour
	return w
}

// InitEventData reinicia todos los bitsets de flags, variables y trainer flags (PBH: InitEventData).
func (w *WorldState) InitEventData() {
	w.Flags = [persistentFlagsBytes]uint8{}
	w.Vars = [constants.VarsCount]uint16{}
	w.SpecialFlags = [specialFlagsBytes]uint8{}
	w.TrainerFlags = [trainerFlagsBytes]uint8{}
	w.TestFlags = [testFlagsBytes]uint8{}
	w.TestVars = [testVarsCount]uint16{}
}

// ClearTempFieldEventData limpia flags y variables temporales al cambiar de mapa (PBH: ClearTempFieldEventData).
func (w *WorldState) ClearTempFieldEventData() {
	startFlagByte := int(constants.TempFlagsStart) / 8
	for i := 0; i < tempFlagsBytes && startFlagByte+i < len(w.Flags); i++ {
		w.Flags[startFlagByte+i] = 0
	}
	startVar := int(constants.TempVarsStart - constants.VarsStart)
	for i := 0; i < constants.NumTempVars && startVar+i < len(w.Vars); i++ {
		w.Vars[startVar+i] = 0
	}
	w.FlagClear(constants.FlagSysEncUpItem)
	w.FlagClear(constants.FlagSysEncDownItem)
	w.FlagClear(constants.FlagSysUseStrength)
	w.FlagClear(constants.FlagSysCtrlObjDelete)
	w.FlagClear(constants.FlagNurseUnionRoomReminder)
}

// ClearDailyFlags limpia el bloque diario de flags alineado a bytes (PBH: ClearDailyFlags).
func (w *WorldState) ClearDailyFlags() {
	startByte := int(constants.DailyFlagsStart) / 8
	for i := 0; i < dailyFlagsBytes && startByte+i < len(w.Flags); i++ {
		w.Flags[startByte+i] = 0
	}
}

// DisableNationalPokedex desactiva el modo Pokédex Nacional (PBH: DisableNationalPokedex).
func (w *WorldState) DisableNationalPokedex() {
	w.NationalModeEnabled = false
	if ptr := w.GetVarPointer(constants.VarNationalDex); ptr != nil {
		*ptr = 0
	}
	w.FlagClear(constants.FlagSysNationalDex)
}

// EnableNationalPokedex activa el modo Pokédex Nacional y ajusta modo/orden (PBH: EnableNationalPokedex).
func (w *WorldState) EnableNationalPokedex() {
	w.NationalModeEnabled = true
	if ptr := w.GetVarPointer(constants.VarNationalDex); ptr != nil {
		*ptr = nationalDexMagicValue
	}
	w.FlagSet(constants.FlagSysNationalDex)
	w.PokedexMode = constants.DexModeNational
	w.PokedexOrder = 0
}

// IsNationalPokedexEnabled devuelve true si la Pokédex Nacional está completamente habilitada (PBH: IsNationalPokedexEnabled).
func (w *WorldState) IsNationalPokedexEnabled() bool {
	return w.NationalModeEnabled &&
		w.VarGet(constants.VarNationalDex) == nationalDexMagicValue &&
		w.FlagGet(constants.FlagSysNationalDex)
}

// DisableMysteryEvent desactiva el sistema Mystery Event (PBH: DisableMysteryEvent).
func (w *WorldState) DisableMysteryEvent() {
	w.FlagClear(constants.FlagSysMysteryEventEnable)
}

// EnableMysteryEvent activa el sistema Mystery Event (PBH: EnableMysteryEvent).
func (w *WorldState) EnableMysteryEvent() {
	w.FlagSet(constants.FlagSysMysteryEventEnable)
}

// IsMysteryEventEnabled consulta si Mystery Event está activo (PBH: IsMysteryEventEnabled).
func (w *WorldState) IsMysteryEventEnabled() bool {
	return w.FlagGet(constants.FlagSysMysteryEventEnable)
}

// DisableMysteryGift desactiva el sistema Mystery Gift (PBH: DisableMysteryGift).
func (w *WorldState) DisableMysteryGift() {
	w.FlagClear(constants.FlagSysMysteryGiftEnable)
}

// EnableMysteryGift activa el sistema Mystery Gift (PBH: EnableMysteryGift).
func (w *WorldState) EnableMysteryGift() {
	w.FlagSet(constants.FlagSysMysteryGiftEnable)
}

// IsMysteryGiftEnabled consulta si Mystery Gift está activo (PBH: IsMysteryGiftEnabled).
func (w *WorldState) IsMysteryGiftEnabled() bool {
	return w.FlagGet(constants.FlagSysMysteryGiftEnable)
}

// ClearMysteryGiftFlags limpia las 16 flags de Mystery Gift (PBH: ClearMysteryGiftFlags).
func (w *WorldState) ClearMysteryGiftFlags() {
	w.FlagClear(constants.FlagMysteryGiftDone)
	w.FlagClear(constants.FlagMysteryGift1)
	w.FlagClear(constants.FlagMysteryGift2)
	w.FlagClear(constants.FlagMysteryGift3)
	w.FlagClear(constants.FlagMysteryGift4)
	w.FlagClear(constants.FlagMysteryGift5)
	w.FlagClear(constants.FlagMysteryGift6)
	w.FlagClear(constants.FlagMysteryGift7)
	w.FlagClear(constants.FlagMysteryGift8)
	w.FlagClear(constants.FlagMysteryGift9)
	w.FlagClear(constants.FlagMysteryGift10)
	w.FlagClear(constants.FlagMysteryGift11)
	w.FlagClear(constants.FlagMysteryGift12)
	w.FlagClear(constants.FlagMysteryGift13)
	w.FlagClear(constants.FlagMysteryGift14)
	w.FlagClear(constants.FlagMysteryGift15)
}

// ClearMysteryGiftVars limpia las 8 variables de Mystery Gift (PBH: ClearMysteryGiftVars).
func (w *WorldState) ClearMysteryGiftVars() {
	w.VarSet(constants.VarGiftPichuSlot, 0)
	w.VarSet(constants.VarGiftUnused1, 0)
	w.VarSet(constants.VarGiftUnused2, 0)
	w.VarSet(constants.VarGiftUnused3, 0)
	w.VarSet(constants.VarGiftUnused4, 0)
	w.VarSet(constants.VarGiftUnused5, 0)
	w.VarSet(constants.VarGiftUnused6, 0)
	w.VarSet(constants.VarGiftUnused7, 0)
}

// DisableResetRTC deshabilita el reinicio de reloj RTC (PBH: DisableResetRTC).
func (w *WorldState) DisableResetRTC() {
	w.VarSet(constants.VarResetRTCEnable, 0)
	w.FlagClear(constants.FlagSysResetRTCEnable)
}

// EnableResetRTC habilita el reinicio de reloj RTC con la marca mágica 0x920 (PBH: EnableResetRTC).
func (w *WorldState) EnableResetRTC() {
	w.VarSet(constants.VarResetRTCEnable, resetRTCMagicValue)
	w.FlagSet(constants.FlagSysResetRTCEnable)
}

// CanResetRTC verifica si el reinicio de reloj RTC está autorizado (PBH: CanResetRTC).
func (w *WorldState) CanResetRTC() bool {
	return w.FlagGet(constants.FlagSysResetRTCEnable) &&
		w.VarGet(constants.VarResetRTCEnable) == resetRTCMagicValue
}

// GetVarPointer devuelve el puntero a la variable solicitada o nil si está fuera de rango (PBH: GetVarPointer).
func (w *WorldState) GetVarPointer(id constants.VarID) *uint16 {
	if id < constants.VarsStart {
		return nil
	}
	if id < constants.SpecialVarsStart {
		idx := int(id - constants.VarsStart)
		if idx < 0 || idx >= len(w.Vars) {
			return nil
		}
		return &w.Vars[idx]
	}
	if id >= constants.TestingVarsStart {
		idx := int(id - constants.TestingVarsStart)
		if idx < 0 || idx >= len(w.TestVars) {
			return nil
		}
		return &w.TestVars[idx]
	}
	switch id {
	case constants.Var0x8000:
		return &w.SpecialVar0x8000
	case constants.Var0x8001:
		return &w.SpecialVar0x8001
	case constants.Var0x8002:
		return &w.SpecialVar0x8002
	case constants.Var0x8003:
		return &w.SpecialVar0x8003
	case constants.Var0x8004:
		return &w.SpecialVar0x8004
	case constants.Var0x8005:
		return &w.SpecialVar0x8005
	case constants.Var0x8006:
		return &w.SpecialVar0x8006
	case constants.Var0x8007:
		return &w.SpecialVar0x8007
	case constants.Var0x8008:
		return &w.SpecialVar0x8008
	case constants.Var0x8009:
		return &w.SpecialVar0x8009
	case constants.Var0x800A:
		return &w.SpecialVar0x800A
	case constants.Var0x800B:
		return &w.SpecialVar0x800B
	case constants.VarFacing:
		return &w.SpecialVarFacing
	case constants.VarResult:
		return &w.SpecialVarResult
	case constants.VarItemID:
		return &w.SpecialVarItemID
	case constants.VarLastTalked:
		return &w.SpecialVarLastTalked
	case constants.VarContestRank:
		return &w.SpecialVarContestRank
	case constants.VarContestCategory:
		return &w.SpecialVarContestCategory
	case constants.VarMonBoxID:
		return &w.SpecialVarMonBoxID
	case constants.VarMonBoxPos:
		return &w.SpecialVarMonBoxPos
	case constants.VarUnused0x8014:
		// Nota PBH: en data/event_scripts.s el slot 0x8014 apunta a opponentA,
		// mientras que include/constants/vars.h reserva 0x8014 como VarUnused0x8014 y 0x8015 como VarTrainerBattleOpponentA.
		return &w.SpecialVarUnused0x8014
	case constants.VarTrainerBattleOpponentA:
		return &w.SpecialVarTrainerBattleOpponentA
	default:
		return nil
	}
}

// VarGet devuelve el valor de la variable, o el propio id como literal si no corresponde a una var válida (PBH: VarGet).
func (w *WorldState) VarGet(id constants.VarID) uint16 {
	ptr := w.GetVarPointer(id)
	if ptr == nil {
		return uint16(id)
	}
	return *ptr
}

// VarGetIfExist devuelve el valor de la variable, o 65535 (0xFFFF) si no existe (PBH: VarGetIfExist).
func (w *WorldState) VarGetIfExist(id constants.VarID) uint16 {
	ptr := w.GetVarPointer(id)
	if ptr == nil {
		return 0xFFFF
	}
	return *ptr
}

// VarSet asigna value a la variable id y devuelve false si el id no es una variable válida (PBH: VarSet).
func (w *WorldState) VarSet(id constants.VarID, value uint16) bool {
	ptr := w.GetVarPointer(id)
	if ptr == nil {
		return false
	}
	*ptr = value
	return true
}

// VarGetObjectEventGraphicsID obtiene el ID gráfico dinámico almacenado en VAR_OBJ_GFX_ID_0 + id (PBH: VarGetObjectEventGraphicsId).
func (w *WorldState) VarGetObjectEventGraphicsID(id uint8) uint16 {
	return w.VarGet(constants.VarObjGFXID0 + constants.VarID(id))
}

// GetFlagPointer devuelve el puntero al byte contenedor y la máscara de bit para id, o (nil, 0) si es inválida (PBH: GetFlagPointer).
func (w *WorldState) GetFlagPointer(id constants.FlagID) (*uint8, uint8) {
	if id == 0 {
		return nil, 0
	}
	mask := uint8(1 << (id & 7))
	if id < constants.SpecialFlagsStart {
		idx := int(id / 8)
		if idx < 0 || idx >= len(w.Flags) {
			return nil, 0
		}
		return &w.Flags[idx], mask
	}
	if id >= constants.TestingFlagsStart {
		rel := int(id - constants.TestingFlagsStart)
		if rel < 0 || rel >= testFlagsCount {
			return nil, 0
		}
		return &w.TestFlags[rel/8], mask
	}
	rel := int(id - constants.SpecialFlagsStart)
	idx := rel / 8
	if rel < 0 || idx >= len(w.SpecialFlags) {
		return nil, 0
	}
	return &w.SpecialFlags[idx], mask
}

// GetTrainerFlagPointer devuelve el puntero al byte contenedor y máscara de bit para un entrenador (PBH: GetTrainerFlagPointer).
func (w *WorldState) GetTrainerFlagPointer(id constants.TrainerID) (*uint8, uint8) {
	if id == 0 || id >= constants.TrainersCount(false) {
		return nil, 0
	}
	idx := int(id / 8)
	if idx < 0 || idx >= len(w.TrainerFlags) {
		return nil, 0
	}
	return &w.TrainerFlags[idx], uint8(1 << (id & 7))
}

// FlagSet activa la flag id (PBH: FlagSet).
func (w *WorldState) FlagSet(id constants.FlagID) {
	if ptr, mask := w.GetFlagPointer(id); ptr != nil {
		*ptr |= mask
	}
}

// FlagClear desactiva la flag id (PBH: FlagClear).
func (w *WorldState) FlagClear(id constants.FlagID) {
	if ptr, mask := w.GetFlagPointer(id); ptr != nil {
		*ptr &^= mask
	}
}

// FlagToggle invierte el estado de la flag id (PBH: FlagToggle).
func (w *WorldState) FlagToggle(id constants.FlagID) {
	if ptr, mask := w.GetFlagPointer(id); ptr != nil {
		*ptr ^= mask
	}
}

// FlagGet devuelve el estado booleano de la flag id (PBH: FlagGet).
func (w *WorldState) FlagGet(id constants.FlagID) bool {
	ptr, mask := w.GetFlagPointer(id)
	if ptr == nil {
		return false
	}
	return (*ptr & mask) != 0
}

// TrainerFlagSet marca como derrotado al entrenador id (PBH: TrainerFlagSet).
func (w *WorldState) TrainerFlagSet(id constants.TrainerID) {
	if ptr, mask := w.GetTrainerFlagPointer(id); ptr != nil {
		*ptr |= mask
	}
}

// TrainerFlagClear desmarca al entrenador id (PBH: TrainerFlagClear).
func (w *WorldState) TrainerFlagClear(id constants.TrainerID) {
	if ptr, mask := w.GetTrainerFlagPointer(id); ptr != nil {
		*ptr &^= mask
	}
}

// TrainerFlagGet consulta si el entrenador id ya fue derrotado (PBH: TrainerFlagGet).
func (w *WorldState) TrainerFlagGet(id constants.TrainerID) bool {
	ptr, mask := w.GetTrainerFlagPointer(id)
	if ptr == nil {
		return false
	}
	return (*ptr & mask) != 0
}

// BadgeCount cuenta cuántas medallas de gimnasio posee el jugador (PBH: gBadgeFlags).
func (w *WorldState) BadgeCount() uint8 {
	var count uint8
	for _, flag := range badgeFlags {
		if w.FlagGet(flag) {
			count++
		}
	}
	return count
}

// ResetGameStats pone a cero todas las estadísticas de partida (PBH: ResetGameStats en src/overworld.c).
func (w *WorldState) ResetGameStats() {
	for i := constants.GameStat(0); i < constants.NumGameStats; i++ {
		w.SetGameStat(i, 0)
	}
}

// IncrementGameStat incrementa en 1 la estadística indicada con tope 0xFFFFFF (PBH: IncrementGameStat).
func (w *WorldState) IncrementGameStat(index constants.GameStat) {
	if index < constants.NumUsedGameStats {
		statVal := w.GetGameStat(index)
		if statVal < maxGameStatValue {
			statVal++
		} else {
			statVal = maxGameStatValue
		}
		w.SetGameStat(index, statVal)
	}
}

// GetGameStat devuelve el valor desencriptado de la estadística indicada (PBH: GetGameStat).
func (w *WorldState) GetGameStat(index constants.GameStat) uint32 {
	if index >= constants.NumUsedGameStats {
		return 0
	}
	return w.GameStats[index] ^ w.EncryptionKey
}

// SetGameStat establece el valor encriptado de la estadística indicada (PBH: SetGameStat).
func (w *WorldState) SetGameStat(index constants.GameStat, value uint32) {
	if index < constants.NumUsedGameStats {
		w.GameStats[index] = value ^ w.EncryptionKey
	}
}

// ApplyNewEncryptionKeyToGameStats re-encripta todas las estadísticas al cambiar la clave (PBH: ApplyNewEncryptionKeyToGameStats).
func (w *WorldState) ApplyNewEncryptionKeyToGameStats(newKey uint32) {
	oldKey := w.EncryptionKey
	for i := constants.GameStat(0); i < constants.NumGameStats; i++ {
		w.GameStats[i] ^= oldKey
		w.GameStats[i] ^= newKey
	}
	w.EncryptionKey = newKey
}
