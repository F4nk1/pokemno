// PBH Ref: include/match_call.h, src/match_call.c, src/pokenav_match_call_list.c, src/pokenav_match_call_data.c, include/pokenav.h, src/pokenav.c:419-445 (AnyMonHasRibbon)
package lobby

import (
	"fmt"

	"github.com/F4nk1/pokemno/backend/internal/battle/setup"
	bstate "github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/mon/pokedex"
	"github.com/F4nk1/pokemno/backend/internal/mon/storage"
	"github.com/F4nk1/pokemno/backend/internal/world/clock"
	"github.com/F4nk1/pokemno/backend/internal/world/movement"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

// Constantes de tópicos y disparos de Match Call (PBH: src/match_call.c).
const (
	MatchCallStepThreshold    uint8  = 10
	MatchCallMinutesThreshold uint32 = 10

	// Tópicos de mensaje de batalla (PBH: B_TOPIC_* en src/match_call.c:66-70).
	MatchCallBattleTopicWild     uint8 = 0
	MatchCallBattleTopicNegative uint8 = 1
	MatchCallBattleTopicPositive uint8 = 2

	// Tópicos de mensaje general (PBH: GEN_TOPIC_* en src/match_call.c:55-64).
	MatchCallGenTopicPersonal     uint8 = 0
	MatchCallGenTopicStreakRecord uint8 = 1
	MatchCallGenTopicBattleDome   uint8 = 2
	MatchCallGenTopicBattlePike   uint8 = 3
	MatchCallGenTopicBattlePyram  uint8 = 4

	// Tópicos de petición de revancha (PBH: REQ_TOPIC_* en src/match_call.c:72-75).
	MatchCallReqTopicSameRoute      uint8 = 0
	MatchCallReqTopicDifferentRoute uint8 = 1

	// Constantes de disponibilidad de textos de contactos especiales (PBH: src/pokenav_match_call_data.c).
	MatchCallFlagAlwaysAvailable uint16 = 0xFFFF
	MatchCallFlagRematchSentinel uint16 = 0xFFFE
)

// MatchCallState mantiene los contadores en tiempo de ejecución de llamadas entrantes del PokéNav
// (PBH: struct MatchCallState en src/match_call.c:92-98).
type MatchCallState struct {
	Minutes             uint32
	TrainerID           constants.TrainerID
	StepCounter         uint8
	TriggeredFromScript bool
}

// PokenavMatchCallEntry representa una entrada en el directorio registrado del PokéNav
// (PBH: struct PokenavMatchCallEntry en include/pokenav.h:17-22).
type PokenavMatchCallEntry struct {
	IsSpecialTrainer bool
	MapSec           constants.MapSection
	HeaderID         uint16
}

// MatchCallMessage describe el mensaje seleccionado para una llamada entrante o saliente.
type MatchCallMessage struct {
	RematchTableID    int
	TrainerID         constants.TrainerID
	NewRematchRequest bool
	TopicKind         string // "same_route", "diff_route", "battle", "general", "frontier_streak", "special"
	TopicIndex        uint8
	FrontierFacility  uint8
	FrontierStreak    uint16
	Text              string
}

// FrontierStreakProvider desacopla la lectura de récords de racha de Battle Frontier (P10)
// (PBH: GetFrontierStreakInfo en src/match_call.c:1633).
type FrontierStreakProvider func(facility uint8) uint16

// SpecialCallerTextRule modela una regla de texto dependiente de flags de historia para un contacto especial
// (PBH: match_call_text_data_t en src/pokenav_match_call_data.c).
type SpecialCallerTextRule struct {
	TextID              string
	AvailabilityFlag    uint16 // 0xFFFF = siempre disponible, 0xFFFE = pivote de revancha post-Liga
	FlagToSetOnComplete uint16 // 0xFFFF = ninguna
}

// specialHeaderMeta describe los 21 contactos especiales de PokéNav Match Call (PBH: sMatchCallHeaders[21]).
type specialHeaderMeta struct {
	HeaderID       constants.MatchCallHeaderID
	CallType       constants.MatchCallType
	MapSec         constants.MapSection
	Flag           uint16 // 0xFFFF = siempre habilitado (Mr. Stone)
	RequiredGender constants.TrainerGender
	CheckGender    bool
	RematchID      int // -1 si no tiene revancha en gRematchTable
}

var specialHeaders = [constants.MCHeaderCount]specialHeaderMeta{
	{constants.MCHeaderMrStone, constants.MatchCallTypeNonTrainer, constants.MapSecRustboroCity, MatchCallFlagAlwaysAvailable, 0, false, -1},
	{constants.MCHeaderProfBirch, constants.MatchCallTypeBirch, constants.MapSecLittlerootTown, uint16(constants.FlagEnableProfBirchMatchCall), 0, false, -1},
	{constants.MCHeaderBrendan, constants.MatchCallTypeMayBrendan, constants.MapSecLittlerootTown, uint16(constants.FlagEnableRivalMatchCall), constants.TrainerGenderFemale, true, -1},
	{constants.MCHeaderMay, constants.MatchCallTypeMayBrendan, constants.MapSecLittlerootTown, uint16(constants.FlagEnableRivalMatchCall), constants.TrainerGenderMale, true, -1},
	{constants.MCHeaderWally, constants.MatchCallTypeWally, constants.MapSecVerdanturfTown, uint16(constants.FlagEnableWallyMatchCall), 0, false, int(constants.RematchWallyVR)},
	{constants.MCHeaderNorman, constants.MatchCallTypeGymLeaderEliteFour, constants.MapSecPetalburgCity, uint16(constants.FlagEnableNormanMatchCall), 0, false, -1},
	{constants.MCHeaderMom, constants.MatchCallTypeNonTrainer, constants.MapSecLittlerootTown, uint16(constants.FlagEnableMomMatchCall), 0, false, -1},
	{constants.MCHeaderSteven, constants.MatchCallTypeNonTrainer, constants.MapSecNone, uint16(constants.FlagRegisteredStevenPokenav), 0, false, -1},
	{constants.MCHeaderScott, constants.MatchCallTypeNonTrainer, constants.MapSecNone, uint16(constants.FlagEnableScottMatchCall), 0, false, -1},
	{constants.MCHeaderRoxanne, constants.MatchCallTypeGymLeaderEliteFour, constants.MapSecRustboroCity, uint16(constants.FlagEnableRoxanneMatchCall), 0, false, int(constants.RematchRoxanne)},
	{constants.MCHeaderBrawly, constants.MatchCallTypeGymLeaderEliteFour, constants.MapSecDewfordTown, uint16(constants.FlagEnableBrawlyMatchCall), 0, false, int(constants.RematchBrawly)},
	{constants.MCHeaderWattson, constants.MatchCallTypeGymLeaderEliteFour, constants.MapSecMauvilleCity, uint16(constants.FlagEnableWattsonMatchCall), 0, false, int(constants.RematchWattson)},
	{constants.MCHeaderFlannery, constants.MatchCallTypeGymLeaderEliteFour, constants.MapSecLavaridgeTown, uint16(constants.FlagEnableFlanneryMatchCall), 0, false, int(constants.RematchFlannery)},
	{constants.MCHeaderWinona, constants.MatchCallTypeGymLeaderEliteFour, constants.MapSecFortreeCity, uint16(constants.FlagEnableWinonaMatchCall), 0, false, int(constants.RematchWinona)},
	{constants.MCHeaderTateLiza, constants.MatchCallTypeGymLeaderEliteFour, constants.MapSecMossdeepCity, uint16(constants.FlagEnableTateAndLizaMatchCall), 0, false, int(constants.RematchTateAndLiza)},
	{constants.MCHeaderJuan, constants.MatchCallTypeGymLeaderEliteFour, constants.MapSecSootopolisCity, uint16(constants.FlagEnableJuanMatchCall), 0, false, int(constants.RematchJuan)},
	{constants.MCHeaderSidney, constants.MatchCallTypeGymLeaderEliteFour, constants.MapSecEverGrandeCity, uint16(constants.FlagRegisteredSidney), 0, false, int(constants.RematchSidney)},
	{constants.MCHeaderPhoebe, constants.MatchCallTypeGymLeaderEliteFour, constants.MapSecEverGrandeCity, uint16(constants.FlagRegisteredPhoebe), 0, false, int(constants.RematchPhoebe)},
	{constants.MCHeaderGlacia, constants.MatchCallTypeGymLeaderEliteFour, constants.MapSecEverGrandeCity, uint16(constants.FlagRegisteredGlacia), 0, false, int(constants.RematchGlacia)},
	{constants.MCHeaderDrake, constants.MatchCallTypeGymLeaderEliteFour, constants.MapSecEverGrandeCity, uint16(constants.FlagRegisteredDrake), 0, false, int(constants.RematchDrake)},
	{constants.MCHeaderWallace, constants.MatchCallTypeGymLeaderEliteFour, constants.MapSecEverGrandeCity, uint16(constants.FlagRegisteredWallace), 0, false, -1},
}

// GetCurrentTotalMinutes calcula minutos absolutos desde epoch RTC (PBH: GetCurrentTotalMinutes).
func GetCurrentTotalMinutes(t clock.TimeSpan) uint32 {
	if t.Days < 0 {
		return 0
	}
	return uint32(t.Days)*1440 + uint32(t.Hours)*60 + uint32(t.Minutes)
}

// InitMatchCallCounters inicializa el contador de minutos en curMinutes + 10 y pasos en 0
// para que el primer cruce de 10 pasos pueda pasar la compuerta de tiempo inmediatamente
// (PBH: InitMatchCallCounters en src/match_call.c:1029-1034).
func (mc *MatchCallState) InitMatchCallCounters(localTime clock.TimeSpan) {
	if mc == nil {
		return
	}
	mc.Minutes = GetCurrentTotalMinutes(localTime) + MatchCallMinutesThreshold
	mc.StepCounter = 0
}

// UpdateMatchCallStepCounter incrementa el contador de pasos y devuelve true cada 10 pasos
// (PBH: UpdateMatchCallStepCounter en src/match_call.c:1036-1044).
func (mc *MatchCallState) UpdateMatchCallStepCounter() bool {
	if mc == nil {
		return false
	}
	mc.StepCounter++
	if mc.StepCounter >= MatchCallStepThreshold {
		mc.StepCounter = 0
		return true
	}
	return false
}

// UpdateMatchCallMinutesCounter comprueba si pasaron al menos 10 minutos (o el reloj retrocedió / init +10)
// (PBH: UpdateMatchCallMinutesCounter en src/match_call.c:1046-1052).
func (mc *MatchCallState) UpdateMatchCallMinutesCounter(localTime clock.TimeSpan) bool {
	if mc == nil {
		return false
	}
	curMinutes := GetCurrentTotalMinutes(localTime)
	if mc.Minutes > curMinutes || curMinutes-mc.Minutes > MatchCallMinutesThreshold-1 {
		mc.Minutes = curMinutes
		return true
	}
	return false
}

// CheckMatchCallChance evalúa la probabilidad de llamada: 30% normal (<3/10) o 60% con Pararrayos (<6/10)
// (PBH: CheckMatchCallChance en src/match_call.c:1054-1064).
func CheckMatchCallChance(snap *catalog.CatalogSnapshot, party *storage.Party, r *rng.RNG) bool {
	if r == nil {
		return false
	}
	callChance := uint16(1)
	if party != nil && party.Count > 0 {
		lead := &party.Mons[0]
		if !lead.Box.IsEgg && lead.Box.Species != constants.SpeciesNone {
			if entity.GetMonAbility(snap, lead) == constants.AbilityLightningRod {
				callChance = 2
			}
		}
	}
	return (r.Random() % 10) < (callChance * 3)
}

// MapAllowsMatchCall comprueba si el mapa actual admite llamadas entrantes del PokéNav
// (PBH: MapAllowsMatchCall en src/match_call.c:1066-1083).
func MapAllowsMatchCall(ws *state.WorldState, mapType constants.MapType, mapSec constants.MapSection) bool {
	if !movement.OverworldMapTypeAllowsTeleportAndFly(mapType) {
		return false
	}
	if mapSec == constants.MapSecSafariZone {
		return false
	}
	if ws != nil {
		if mapSec == constants.MapSecSootopolisCity &&
			ws.FlagGet(constants.FlagHideSootopolisCityRayquaza) &&
			!ws.FlagGet(constants.FlagNeverSet0x0DC) {
			return false
		}
		if mapSec == constants.MapSecMtChimney &&
			ws.FlagGet(constants.FlagMetArchieMeteorFalls) &&
			!ws.FlagGet(constants.FlagDefeatedEvilTeamMtChimney) {
			return false
		}
	}
	return true
}

// IsRematchEntryRegistered comprueba si el entrenador normal i [0..63] está registrado en Match Call.
func IsRematchEntryRegistered(ws *state.WorldState, rematchIdx int) bool {
	if ws == nil || rematchIdx < 0 || rematchIdx >= int(constants.RematchTableEntries) {
		return false
	}
	return ws.FlagGet(constants.FlagID(uint16(constants.TrainerRegisteredFlagsStart) + uint16(rematchIdx)))
}

// SetMatchCallRegisteredFlag marca como registrado al entrenador correspondiente a trainerID
// (PBH: SetMatchCallRegisteredFlag en src/match_call.c).
func SetMatchCallRegisteredFlag(ws *state.WorldState, trainerID constants.TrainerID) bool {
	if ws == nil {
		return false
	}
	idx := setup.TrainerIDToRematchTableID(trainerID)
	if idx < 0 {
		return false
	}
	ws.FlagSet(constants.FlagID(uint16(constants.TrainerRegisteredFlagsStart) + uint16(idx)))
	return true
}

// SelectMatchCallTrainer elige un entrenador normal registrado (0..RematchSpecialTrainerStart-1)
// rechazándolo si está en el mismo MapSec sin revancha disponible
// (PBH: SelectMatchCallTrainer en src/match_call.c:1099-1119).
func (mc *MatchCallState) SelectMatchCallTrainer(
	ws *state.WorldState,
	rematches *setup.RematchState,
	r *rng.RNG,
	playerMapSec constants.MapSection,
	resolveTrainerMapSec func(rematchIdx int) constants.MapSection,
) bool {
	if mc == nil || ws == nil || r == nil {
		return false
	}
	limit := int(constants.RematchSpecialTrainerStart)
	var registered []int
	for i := 0; i < limit; i++ {
		if IsRematchEntryRegistered(ws, i) {
			registered = append(registered, i)
		}
	}
	if len(registered) == 0 {
		return false
	}
	chosenIdx := registered[int(r.Random())%len(registered)]
	entry, ok := setup.GetRematchEntry(constants.RematchID(chosenIdx))
	if !ok {
		return false
	}
	trainerMapSec := constants.MapSecNone
	if resolveTrainerMapSec != nil {
		trainerMapSec = resolveTrainerMapSec(chosenIdx)
	}
	rematchReady := rematches != nil && chosenIdx < len(rematches.TrainerRematches) && rematches.TrainerRematches[chosenIdx] != 0
	if trainerMapSec == playerMapSec && !rematchReady {
		return false
	}
	mc.TrainerID = entry.TrainerIDs[0]
	mc.TriggeredFromScript = false
	return true
}

// TryStartMatchCall ejecuta las 6 compuertas en orden estricto de cortocircuito
// (PBH: TryStartMatchCall en src/match_call.c:1161-1175).
func (mc *MatchCallState) TryStartMatchCall(
	snap *catalog.CatalogSnapshot,
	ws *state.WorldState,
	party *storage.Party,
	rematches *setup.RematchState,
	r *rng.RNG,
	localTime clock.TimeSpan,
	mapType constants.MapType,
	playerMapSec constants.MapSection,
	resolveTrainerMapSec func(rematchIdx int) constants.MapSection,
) bool {
	if mc == nil || ws == nil {
		return false
	}
	if !ws.FlagGet(constants.FlagHasMatchCall) {
		return false
	}
	if !mc.UpdateMatchCallStepCounter() {
		return false
	}
	if !mc.UpdateMatchCallMinutesCounter(localTime) {
		return false
	}
	if !CheckMatchCallChance(snap, party, r) {
		return false
	}
	if !MapAllowsMatchCall(ws, mapType, playerMapSec) {
		return false
	}
	return mc.SelectMatchCallTrainer(ws, rematches, r, playerMapSec, resolveTrainerMapSec)
}

// getContiguousBadgeCount cuenta medallas contiguas desde FLAG_BADGE01_GET hasta la primera sin obtener
// (PBH: GetNumOwnedBadges en src/match_call.c:1876-1886).
func getContiguousBadgeCount(ws *state.WorldState) int {
	if ws == nil {
		return 0
	}
	badgeFlags := [8]constants.FlagID{
		constants.FlagBadge01Get, constants.FlagBadge02Get, constants.FlagBadge03Get, constants.FlagBadge04Get,
		constants.FlagBadge05Get, constants.FlagBadge06Get, constants.FlagBadge07Get, constants.FlagBadge08Get,
	}
	count := 0
	for _, f := range badgeFlags {
		if !ws.FlagGet(f) {
			break
		}
		count++
	}
	return count
}

// ShouldTrainerRequestBattle evalúa la fórmula determinista exacta de PBH para solicitar revancha
// (PBH: ShouldTrainerRequestBattle en src/match_call.c:1889-1913).
func ShouldTrainerRequestBattle(
	ws *state.WorldState,
	matchCallID int,
	dayCount int32,
	playerTrainerID uint32,
	dewfordTrendRand uint16,
) bool {
	if ws == nil || getContiguousBadgeCount(ws) < 5 {
		return false
	}
	limit := int(constants.RematchSpecialTrainerStart)
	var fought []int
	for i := 0; i < limit; i++ {
		if entry, ok := setup.GetRematchEntry(constants.RematchID(i)); ok {
			if ws.TrainerFlagGet(entry.TrainerIDs[0]) {
				fought = append(fought, i)
			}
		}
	}
	numFought := len(fought)
	maxVal := (numFought * 13) / 10
	if maxVal <= 0 {
		return false
	}
	otID := int32(uint16(playerTrainerID))
	dewfordRand := int32(dewfordTrendRand)
	battles := int32(ws.GetGameStat(constants.GameStatTrainerBattles))
	randVal := ((dayCount ^ dewfordRand) + (dewfordRand ^ battles)) ^ otID
	n := int(randVal) % maxVal
	if n < 0 {
		n = -n
	}
	if n >= numFought {
		return false
	}
	return fought[n] == matchCallID
}

// SelectMatchCallMessage selecciona el mensaje de llamada para trainerID y actualiza la revancha si procede
// (PBH: SelectMatchCallMessage en src/match_call.c:1539-1576).
func SelectMatchCallMessage(
	ws *state.WorldState,
	worldPort bstate.WorldPort,
	rematches *setup.RematchState,
	r *rng.RNG,
	trainerID constants.TrainerID,
	playerMapSec constants.MapSection,
	trainerMapSec constants.MapSection,
	dayCount int32,
	playerTrainerID uint32,
	dewfordTrendRand uint16,
	frontierStreaks FrontierStreakProvider,
) MatchCallMessage {
	matchCallID := setup.TrainerIDToRematchTableID(trainerID)
	msg := MatchCallMessage{
		RematchTableID: matchCallID,
		TrainerID:      trainerID,
	}
	if matchCallID < 0 {
		msg.TopicKind = "general"
		return msg
	}

	// 1. Misma ruta y revancha ya pendiente.
	if rematches != nil && matchCallID < len(rematches.TrainerRematches) &&
		rematches.TrainerRematches[matchCallID] > 0 && trainerMapSec == playerMapSec {
		msg.TopicKind = "same_route"
		msg.TopicIndex = MatchCallReqTopicSameRoute
		return msg
	}

	// 2. Nueva solicitud determinista de revancha.
	if ShouldTrainerRequestBattle(ws, matchCallID, dayCount, playerTrainerID, dewfordTrendRand) {
		msg.TopicKind = "diff_route"
		msg.TopicIndex = MatchCallReqTopicDifferentRoute
		msg.NewRematchRequest = true
		if rematches != nil && worldPort != nil {
			setup.UpdateRematchIfDefeated(rematches, worldPort, matchCallID)
		} else if rematches != nil && matchCallID < len(rematches.TrainerRematches) {
			rematches.TrainerRematches[matchCallID] = 1
		}
		return msg
	}

	// 3. 2/3 probabilidad: tópico de batalla (Wild / Negative / Positive).
	if r != nil && (r.Random()%3) != 0 {
		msg.TopicKind = "battle"
		msg.TopicIndex = uint8(r.Random() % 3)
		return msg
	}

	// 4. 1/3 probabilidad: tópico general o racha de Frente de Batalla (50% si hay instalaciones con racha > 1).
	if r != nil && (r.Random()&1) == 0 && frontierStreaks != nil {
		type facStreak struct {
			facility uint8
			streak   uint16
		}
		var qualified []facStreak
		for fac := uint8(0); fac < uint8(constants.NumFrontierFacilities); fac++ {
			if st := frontierStreaks(fac); st > 1 {
				qualified = append(qualified, facStreak{facility: fac, streak: st})
			}
		}
		if len(qualified) > 0 {
			pick := qualified[int(r.Random())%len(qualified)]
			msg.TopicKind = "frontier_streak"
			msg.FrontierFacility = pick.facility
			msg.FrontierStreak = pick.streak
			switch constants.FrontierFacility(pick.facility) {
			case constants.FrontierFacilityDome:
				msg.TopicIndex = MatchCallGenTopicBattleDome
			case constants.FrontierFacilityPike:
				msg.TopicIndex = MatchCallGenTopicBattlePike
			case constants.FrontierFacilityPyramid:
				msg.TopicIndex = MatchCallGenTopicBattlePyram
			default:
				msg.TopicIndex = MatchCallGenTopicStreakRecord
			}
			return msg
		}
	}

	msg.TopicKind = "general"
	msg.TopicIndex = MatchCallGenTopicPersonal
	return msg
}

// --- Directorio registrado y contactos especiales (PBH: src/pokenav_match_call_list.c, pokenav_match_call_data.c) ---

// MatchCallGetSpecialEnabled comprueba si el contacto especial headerID [0..20] aparece en el PokéNav.
func MatchCallGetSpecialEnabled(ws *state.WorldState, playerGender constants.TrainerGender, headerID constants.MatchCallHeaderID) bool {
	if int(headerID) >= len(specialHeaders) {
		return false
	}
	meta := specialHeaders[headerID]
	if meta.CheckGender && playerGender != meta.RequiredGender {
		return false
	}
	if meta.Flag == MatchCallFlagAlwaysAvailable {
		return true
	}
	return ws != nil && ws.FlagGet(constants.FlagID(meta.Flag))
}

// MatchCallGetSpecialRematchID devuelve el índice en gRematchTable para un contacto especial o -1 si no tiene.
func MatchCallGetSpecialRematchID(headerID constants.MatchCallHeaderID) int {
	if int(headerID) >= len(specialHeaders) {
		return -1
	}
	return specialHeaders[headerID].RematchID
}

// MatchCallHasRematchID indica si un índice de gRematchTable pertenece ya a uno de los 21 contactos especiales.
func MatchCallHasRematchID(rematchIdx int) bool {
	for _, meta := range specialHeaders {
		if meta.RematchID == rematchIdx {
			return true
		}
	}
	return false
}

// GetWallyMatchCallMapSec calcula la ubicación dinámica de Blasco según flags de historia
// (PBH: MatchCall_GetMapSec_Wally en src/pokenav_match_call_data.c).
func GetWallyMatchCallMapSec(ws *state.WorldState) constants.MapSection {
	if ws == nil {
		return constants.MapSecVerdanturfTown
	}
	if !ws.FlagGet(constants.FlagHideMauvilleCityWally) {
		return constants.MapSecVerdanturfTown
	}
	if !ws.FlagGet(constants.FlagGroudonAwakenedMagmaHideout) {
		return constants.MapSecNone
	}
	if !ws.FlagGet(constants.FlagHideVictoryRoadEntranceWally) {
		return constants.MapSecVictoryRoad
	}
	return constants.MapSecNone
}

// BuildMatchCallList construye la lista completa de contactos registrados (especiales + normales)
// (PBH: LoopedTask_BuildMatchCallList en src/pokenav_match_call_list.c:211-261).
func BuildMatchCallList(
	ws *state.WorldState,
	playerGender constants.TrainerGender,
	resolveNormalMapSec func(rematchIdx int) constants.MapSection,
) []PokenavMatchCallEntry {
	var list []PokenavMatchCallEntry
	for i := constants.MatchCallHeaderID(0); i < constants.MCHeaderCount; i++ {
		if !MatchCallGetSpecialEnabled(ws, playerGender, i) {
			continue
		}
		ms := specialHeaders[i].MapSec
		if i == constants.MCHeaderWally {
			ms = GetWallyMatchCallMapSec(ws)
		}
		list = append(list, PokenavMatchCallEntry{
			IsSpecialTrainer: true,
			MapSec:           ms,
			HeaderID:         uint16(i),
		})
	}
	for i := 0; i < int(constants.RematchTableEntries); i++ {
		if MatchCallHasRematchID(i) || !IsRematchEntryRegistered(ws, i) {
			continue
		}
		ms := constants.MapSecNone
		if resolveNormalMapSec != nil {
			ms = resolveNormalMapSec(i)
		}
		list = append(list, PokenavMatchCallEntry{
			IsSpecialTrainer: false,
			MapSec:           ms,
			HeaderID:         uint16(i),
		})
	}
	return list
}

// ShouldDrawRematchPokeballIcon indica si una entrada del directorio debe mostrar icono de revancha
// (PBH: ShouldDrawRematchPokeballIcon en src/pokenav_match_call_list.c:316-332).
func ShouldDrawRematchPokeballIcon(rematches *setup.RematchState, entry PokenavMatchCallEntry) bool {
	if rematches == nil {
		return false
	}
	rematchIdx := int(entry.HeaderID)
	if entry.IsSpecialTrainer {
		rematchIdx = MatchCallGetSpecialRematchID(constants.MatchCallHeaderID(entry.HeaderID))
		if rematchIdx < 0 {
			return false
		}
	}
	if rematchIdx < 0 || rematchIdx >= len(rematches.TrainerRematches) {
		return false
	}
	return rematches.TrainerRematches[rematchIdx] != 0
}

// ShouldDoNearbyMessage determina si al llamar a entry el contacto responde con mensaje de cercanía
// (PBH: ShouldDoNearbyMessage en src/pokenav_match_call_list.c:462-495).
func ShouldDoNearbyMessage(ws *state.WorldState, rematches *setup.RematchState, entry PokenavMatchCallEntry, playerMapSec constants.MapSection) bool {
	if !entry.IsSpecialTrainer {
		rematchReady := rematches != nil && int(entry.HeaderID) < len(rematches.TrainerRematches) && rematches.TrainerRematches[entry.HeaderID] != 0
		return entry.MapSec == playerMapSec && !rematchReady
	}
	// Contactos especiales: únicamente Erico (Wattson) en Ciudad Malvalona tras Medalla 5 sin revancha disponible.
	if constants.MatchCallHeaderID(entry.HeaderID) == constants.MCHeaderWattson && ws != nil {
		return entry.MapSec == playerMapSec &&
			ws.FlagGet(constants.FlagBadge05Get) &&
			!ws.FlagGet(constants.FlagWattsonRematchAvailable)
	}
	return false
}

// SelectSpecialCallerMessageBackward evalúa una tabla de textos de contacto NPC/Wally/Rival de atrás hacia adelante
// y activa FlagToSetOnComplete si corresponde (PBH: MatchCall_BufferCallMessageText en pokenav_match_call_data.c:975-1002).
func SelectSpecialCallerMessageBackward(ws *state.WorldState, rules []SpecialCallerTextRule) string {
	if len(rules) == 0 {
		return ""
	}
	chosen := 0
	for i := len(rules) - 1; i >= 0; i-- {
		if rules[i].AvailabilityFlag != MatchCallFlagAlwaysAvailable && ws != nil && ws.FlagGet(constants.FlagID(rules[i].AvailabilityFlag)) {
			chosen = i
			break
		}
	}
	if rules[chosen].FlagToSetOnComplete != MatchCallFlagAlwaysAvailable && ws != nil {
		ws.FlagSet(constants.FlagID(rules[chosen].FlagToSetOnComplete))
	}
	return rules[chosen].TextID
}

// SelectGymLeaderMessage evalúa la tabla progresiva de un Líder de Gimnasio / Alto Mando con pivote 0xFFFE
// (PBH: MatchCall_BufferCallMessageTextByRematchTeam en pokenav_match_call_data.c:1004-1055).
func SelectGymLeaderMessage(
	ws *state.WorldState,
	worldPort bstate.WorldPort,
	rematches *setup.RematchState,
	rematchIdx int,
	rules []SpecialCallerTextRule,
) string {
	if len(rules) == 0 {
		return ""
	}
	idx := 0
	for i := 0; i < len(rules); i++ {
		f := rules[i].AvailabilityFlag
		if f == MatchCallFlagRematchSentinel {
			idx = i
			if ws != nil && ws.FlagGet(constants.FlagSysGameClear) {
				rematchReady := rematches != nil && rematchIdx >= 0 && rematchIdx < len(rematches.TrainerRematches) && rematches.TrainerRematches[rematchIdx] != 0
				if rematchReady {
					idx += 2
				} else if worldPort != nil && setup.CountBattledRematchTeams(worldPort, rematchIdx) >= 2 {
					idx += 3
				} else {
					idx++
				}
			}
			break
		}
		if f != MatchCallFlagAlwaysAvailable && (ws == nil || !ws.FlagGet(constants.FlagID(f))) {
			break
		}
		idx = i
	}
	if idx >= len(rules) {
		idx = len(rules) - 1
	}
	return rules[idx].TextID
}

// BufferPokedexRatingForMatchCall formatea la valoración de la Pokédex de Hoenn (y Nacional si está activa)
// para llamadas al Prof. Abedul (PBH: BufferPokedexRatingForMatchCall en src/match_call.c:1988-2023).
func BufferPokedexRatingForMatchCall(ws *state.WorldState, dex *pokedex.State) string {
	if dex == nil {
		return ""
	}
	hoennSeen := dex.GetHoennCount(constants.FlagGetSeen)
	hoennCaught := dex.GetHoennCount(constants.FlagGetCaught)
	if ws != nil && ws.IsNationalPokedexEnabled() {
		natSeen := dex.GetNationalCount(constants.FlagGetSeen)
		natCaught := dex.GetNationalCount(constants.FlagGetCaught)
		return fmt.Sprintf("Hoenn:%d/%d National:%d/%d", hoennSeen, hoennCaught, natSeen, natCaught)
	}
	return fmt.Sprintf("Hoenn:%d/%d", hoennSeen, hoennCaught)
}

// --- Rescate de src/pokenav.c:419-445 ---

// AnyMonHasRibbon devuelve true si algún Pokémon no-Huevo del equipo o de las 14 cajas PC tiene al menos una cinta
// (PBH: AnyMonHasRibbon en src/pokenav.c:419-445, rescatado de pokenav.c [descartar] [grafico]).
func AnyMonHasRibbon(party *storage.Party, pc *storage.PokemonStorage) bool {
	if party != nil {
		for i := 0; i < constants.PartySize; i++ {
			mon := &party.Mons[i]
			if mon.Box.HasSpecies && !mon.Box.IsEgg && mon.Box.RibbonCount() != 0 {
				return true
			}
		}
	}
	if pc != nil {
		for b := 0; b < storage.TotalBoxesCount; b++ {
			for s := 0; s < storage.InBoxCount; s++ {
				boxMon := &pc.Boxes[b][s]
				if boxMon.HasSpecies && !boxMon.IsEgg && boxMon.RibbonCount() != 0 {
					return true
				}
			}
		}
	}
	return false
}
