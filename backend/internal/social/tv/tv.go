// PBH Ref: include/tv.h, src/tv.c (lógica completa de servidor: TVShows, PokeNews, Outbreaks, Gabby&Ty, Record Mixing y FSM DoTVShow)
package tv

import (
	"fmt"
	"sort"

	bstate "github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/economy/shop"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/mon/pokedex"
	"github.com/F4nk1/pokemno/backend/internal/mon/storage"
	"github.com/F4nk1/pokemno/backend/internal/social/lobby"
	"github.com/F4nk1/pokemno/backend/internal/world/encounter"
	"github.com/F4nk1/pokemno/backend/internal/world/secretbase"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

// pokeOutbreakTemplate define una entrada de sPokeOutbreakSpeciesList[5] (PBH: src/tv.c:199-231).
type pokeOutbreakTemplate struct {
	Species     constants.SpeciesID
	Moves       [constants.MaxMonMoves]constants.Move
	Level       uint8
	LocationMap constants.MapID
}

type numberOneThreshold struct {
	VarID     constants.VarID
	Threshold uint16
}

var (
	pokeOutbreakSpeciesList = [5]pokeOutbreakTemplate{
		{
			Species:     constants.SpeciesSeedot,
			Moves:       [constants.MaxMonMoves]constants.Move{constants.MoveBide, constants.MoveHarden, constants.MoveLeechSeed, constants.MoveNone},
			Level:       3,
			LocationMap: constants.MapRoute102,
		},
		{
			Species:     constants.SpeciesNuzleaf,
			Moves:       [constants.MaxMonMoves]constants.Move{constants.MoveHarden, constants.MoveGrowth, constants.MoveNaturePower, constants.MoveLeechSeed},
			Level:       15,
			LocationMap: constants.MapRoute114,
		},
		{
			Species:     constants.SpeciesSeedot,
			Moves:       [constants.MaxMonMoves]constants.Move{constants.MoveHarden, constants.MoveGrowth, constants.MoveNaturePower, constants.MoveLeechSeed},
			Level:       13,
			LocationMap: constants.MapRoute117,
		},
		{
			Species:     constants.SpeciesSeedot,
			Moves:       [constants.MaxMonMoves]constants.Move{constants.MoveGigaDrain, constants.MoveFrustration, constants.MoveSolarBeam, constants.MoveLeechSeed},
			Level:       25,
			LocationMap: constants.MapRoute120,
		},
		{
			Species:     constants.SpeciesSkitty,
			Moves:       [constants.MaxMonMoves]constants.Move{constants.MoveGrowl, constants.MoveTackle, constants.MoveTailWhip, constants.MoveAttract},
			Level:       8,
			LocationMap: constants.MapRoute116,
		},
	}

	numberOneVarsAndThresholds = [7]numberOneThreshold{
		{constants.VarDailySlots, 100},
		{constants.VarDailyRoulette, 50},
		{constants.VarDailyWilds, 100},
		{constants.VarDailyBlender, 20},
		{constants.VarDailyPlantedBerries, 20},
		{constants.VarDailyPickedBerries, 20},
		{constants.VarDailyBP, 30},
	}

	silverSymbolFlags = [7]constants.FlagID{
		constants.FlagSysTowerSilver,
		constants.FlagSysDomeSilver,
		constants.FlagSysPalaceSilver,
		constants.FlagSysArenaSilver,
		constants.FlagSysFactorySilver,
		constants.FlagSysPikeSilver,
		constants.FlagSysPyramidSilver,
	}

	goldSymbolFlags = [7]constants.FlagID{
		constants.FlagSysTowerGold,
		constants.FlagSysDomeGold,
		constants.FlagSysPalaceGold,
		constants.FlagSysArenaGold,
		constants.FlagSysFactoryGold,
		constants.FlagSysPikeGold,
		constants.FlagSysPyramidGold,
	}
)

// BernoulliTrial replica exactamente rbernoulli(num, den) en PBH (src/tv.c:44, 3106-3112).
// Nota PBH: devuelve FALSE cuando el ensayo tiene éxito (Random() <= 0xFFFF*num/den) y TRUE cuando falla.
// Siempre consume exactamente 1 tirada de Random().
func BernoulliTrial(r *rng.RNG, num, den uint32) bool {
	if r == nil || den == 0 {
		return true
	}
	ratio := uint16((0xFFFF * num) / den)
	if r.Random() <= ratio {
		return false
	}
	return true
}

// ClearTVShowData limpia todas las ranuras de programas de TV y Pokénoticias (PBH: ClearTVShowData en src/tv.c:772).
func (st *TVState) ClearTVShowData() {
	if st == nil {
		return
	}
	st.Shows = [constants.TVShowsCount]TVShow{}
	st.ClearPokeNews()
	st.CurTVShowSlot = -1
	st.TVShowState = 0
}

// ClearPokeNews borra las 16 ranuras de Pokénoticias (PBH: ClearPokeNews).
func (st *TVState) ClearPokeNews() {
	if st == nil {
		return
	}
	st.PokeNews = [constants.PokeNewsCount]PokeNews{}
}

// GetTVGroupByShowID clasifica kind en TVGroupNone/Normal/RecordMix/Outbreak (PBH: GetTVGroupByShowId en src/tv.c:3288).
func GetTVGroupByShowID(kind constants.TVShowID) uint8 {
	switch {
	case kind == constants.TVShowOffAir:
		return TVGroupNone
	case kind >= constants.TVGroupNormalStart && kind <= constants.TVGroupNormalEnd:
		return TVGroupNormal
	case kind >= constants.TVGroupRecordMixStart && kind <= constants.TVGroupRecordMixEnd:
		return TVGroupRecordMix
	case kind >= constants.TVGroupOutbreakStart && kind <= constants.TVGroupOutbreakEnd:
		return TVGroupOutbreak
	default:
		return TVGroupNone
	}
}

// FindFirstEmptyNormalTVShowSlot busca el primer hueco vacío en 0..4 (PBH: FindFirstEmptyNormalTVShowSlot).
func (st *TVState) FindFirstEmptyNormalTVShowSlot() int {
	if st == nil {
		return -1
	}
	for i := 0; i < int(constants.NumNormalTVShowSlots); i++ {
		if st.Shows[i].Kind == constants.TVShowOffAir {
			return i
		}
	}
	return -1
}

// FindFirstEmptyRecordMixTVShowSlot busca el primer hueco vacío en 5..23 (PBH: FindFirstEmptyRecordMixTVShowSlot).
func (st *TVState) FindFirstEmptyRecordMixTVShowSlot() int {
	if st == nil {
		return -1
	}
	for i := int(constants.NumNormalTVShowSlots); i < LastTVShowIdx; i++ {
		if st.Shows[i].Kind == constants.TVShowOffAir {
			return i
		}
	}
	return -1
}

// DeleteTVShowInArrayByIdx borra la ranura idx y compacta el bloque correspondiente.
func DeleteTVShowInArrayByIdx(shows *[constants.TVShowsCount]TVShow, idx int) {
	if shows == nil || idx < 0 || idx >= int(constants.TVShowsCount) {
		return
	}
	shows[idx] = TVShow{}
	if idx < LastTVShowIdx {
		CompactTVShowArray(shows)
	}
}

// CompactTVShowArray compacta independientemente los bloques normal (0..4) y record-mix (5..23),
// preservando el orden relativo y dejando intacta la ranura 24 (PBH: CompactTVShowArray).
func CompactTVShowArray(shows *[constants.TVShowsCount]TVShow) {
	if shows == nil {
		return
	}
	compactRange := func(start, end int) {
		w := start
		for r := start; r < end; r++ {
			if shows[r].Kind != constants.TVShowOffAir {
				if w != r {
					shows[w] = shows[r]
					shows[r] = TVShow{}
				}
				w++
			}
		}
	}
	compactRange(0, int(constants.NumNormalTVShowSlots))
	compactRange(int(constants.NumNormalTVShowSlots), LastTVShowIdx)
}

// DeactivateAllNormalTVShows desactiva las ranuras 0..4 antes de Record Mixing (PBH: DeactivateAllNormalTVShows).
func (st *TVState) DeactivateAllNormalTVShows() {
	if st == nil {
		return
	}
	for i := 0; i < int(constants.NumNormalTVShowSlots); i++ {
		st.Shows[i].Active = false
	}
}

func storePlayerIDInNormalShow(show *TVShow, trainerID uint32) {
	id16 := uint16(trainerID)
	show.SrcTrainerID = id16
	show.TrainerID = id16
}

func storePlayerIDInRecordMixShow(show *TVShow, trainerID uint32) {
	id16 := uint16(trainerID)
	show.SrcTrainerID2 = id16
	show.SrcTrainerID = id16
	show.TrainerID = id16
}

// GetRandomActiveShowIdx selecciona aleatoriamente un programa activo en 0..23
// (PBH: GetRandomActiveShowIdx en src/tv.c:785-821). Devuelve NoActiveTVShow (0xFF) si no hay ninguno.
func (st *TVState) GetRandomActiveShowIdx(r *rng.RNG) uint8 {
	if st == nil || r == nil {
		return NoActiveTVShow
	}
	i := int(constants.NumNormalTVShowSlots)
	for ; i < LastTVShowIdx; i++ {
		if st.Shows[i].Kind == constants.TVShowOffAir {
			break
		}
	}
	selIdx := int(r.Random()) % i
	j := selIdx
	for {
		show := &st.Shows[j]
		if GetTVGroupByShowID(show.Kind) != TVGroupOutbreak {
			if show.Kind != constants.TVShowOffAir && show.Active {
				return uint8(j)
			}
		} else {
			if show.Active && show.MassOutbreak.DaysLeft == 0 {
				return uint8(j)
			}
		}
		if j == 0 {
			j = LastTVShowIdx - 1
		} else {
			j--
		}
		if j == selIdx {
			break
		}
	}
	return NoActiveTVShow
}

// FindFirstActiveTVShowThatIsNotAMassOutbreak busca el primer programa activo que no sea Mass Outbreak en 0..23.
func (st *TVState) FindFirstActiveTVShowThatIsNotAMassOutbreak() uint8 {
	if st == nil {
		return NoActiveTVShow
	}
	for i := 0; i < LastTVShowIdx; i++ {
		if st.Shows[i].Kind != constants.TVShowOffAir && st.Shows[i].Kind != constants.TVShowMassOutbreak && st.Shows[i].Active {
			return uint8(i)
		}
	}
	return NoActiveTVShow
}

// FindAnyTVShowOnTheAir elige un programa activo evitando Mass Outbreak si ya hay una aparición activa
// (PBH: FindAnyTVShowOnTheAir en src/tv.c:823-834).
func (st *TVState) FindAnyTVShowOnTheAir(r *rng.RNG, outbreak *encounter.MassOutbreakState) uint8 {
	slot := st.GetRandomActiveShowIdx(r)
	if slot == NoActiveTVShow {
		return NoActiveTVShow
	}
	if outbreak != nil && outbreak.Species != constants.SpeciesNone && st.Shows[slot].Kind == constants.TVShowMassOutbreak {
		return st.FindFirstActiveTVShowThatIsNotAMassOutbreak()
	}
	return slot
}

// GetSelectedTVShow devuelve el tipo de programa de la ranura indicada (PBH: GetSelectedTVShow en src/tv.c:888).
func (st *TVState) GetSelectedTVShow(slot uint8) constants.TVShowID {
	if st == nil || int(slot) >= int(constants.TVShowsCount) {
		return constants.TVShowOffAir
	}
	return st.Shows[slot].Kind
}

// GetNextActiveShowIfMassOutbreak reemplaza el índice si es Mass Outbreak y ya hay una aparición activa
// (PBH: GetNextActiveShowIfMassOutbreak en src/tv.c:906).
func (st *TVState) GetNextActiveShowIfMassOutbreak(slot uint8, outbreak *encounter.MassOutbreakState) uint8 {
	if st == nil || int(slot) >= int(constants.TVShowsCount) {
		return NoActiveTVShow
	}
	if st.Shows[slot].Kind == constants.TVShowMassOutbreak && outbreak != nil && outbreak.Species != constants.SpeciesNone {
		return st.FindFirstActiveTVShowThatIsNotAMassOutbreak()
	}
	return slot
}

// CheckForPlayersHouseNews determina el estado especial de la TV de casa del jugador
// (PBH: CheckForPlayersHouseNews en src/tv.c:3310-3328).
func CheckForPlayersHouseNews(ws *state.WorldState, curMap constants.MapID, playerGender constants.TrainerGender) constants.PlayersHouseTVState {
	isPlayersHouse := (playerGender == constants.TrainerGenderMale && curMap == constants.MapLittlerootTownBrendansHouse1F) ||
		(playerGender == constants.TrainerGenderFemale && curMap == constants.MapLittlerootTownMaysHouse1F)
	if !isPlayersHouse {
		return constants.PlayersHouseTVNone
	}
	if ws != nil {
		if ws.FlagGet(constants.FlagSysTVLatiasLatios) {
			return constants.PlayersHouseTVLati
		}
		if ws.FlagGet(constants.FlagSysTVHome) {
			return constants.PlayersHouseTVMovie
		}
	}
	return constants.PlayersHouseTVLati
}

// UpdateTVScreensOnMap evalúa si los televisores del mapa actual deben encenderse y actualiza FlagSysTVWatch
// (PBH: UpdateTVScreensOnMap en src/tv.c:836-885; lógica pura sin mutar VRAM/metatiles GBA).
func (st *TVState) UpdateTVScreensOnMap(
	ws *state.WorldState,
	r *rng.RNG,
	outbreak *encounter.MassOutbreakState,
	curMap constants.MapID,
	playerGender constants.TrainerGender,
) bool {
	if ws != nil {
		ws.FlagSet(constants.FlagSysTVWatch)
	}
	switch CheckForPlayersHouseNews(ws, curMap, playerGender) {
	case constants.PlayersHouseTVLati:
		return true
	case constants.PlayersHouseTVMovie:
		return false
	default:
		if curMap == constants.MapLilycoveCityCoveLilyMotel1F {
			return true
		}
		if ws != nil && ws.FlagGet(constants.FlagSysTVStart) {
			if st.FindAnyTVShowOnTheAir(r, outbreak) != NoActiveTVShow ||
				st.FindAnyPokeNewsOnTheAir() != NoActiveTVShow ||
				st.IsGabbyAndTyShowOnTheAir() {
				ws.FlagClear(constants.FlagSysTVWatch)
				return true
			}
		}
		return false
	}
}

// --- Actualización diaria (PBH: UpdateTVShowsPerDay en src/tv.c:1691-1728) ---

// UpdateTVShowsPerDay ejecuta los 5 pasos diarios en el orden exacto de PBH:
// 1. UpdateMassOutbreakTimeLeft, 2. TryEndMassOutbreak, 3. UpdatePokeNewsCountdown,
// 4. ResolveWorldOfMastersShow, 5. ResolveNumberOneShow.
func (st *TVState) UpdateTVShowsPerDay(
	ws *state.WorldState,
	r *rng.RNG,
	outbreak *encounter.MassOutbreakState,
	days uint16,
	playerName string,
	trainerID uint32,
	gameLanguage constants.Language,
) {
	if st == nil || days == 0 {
		return
	}
	st.UpdateMassOutbreakTimeLeft(outbreak, days)
	TryEndMassOutbreak(outbreak, days)
	st.UpdatePokeNewsCountdown(ws, days)
	st.ResolveWorldOfMastersShow(ws, r, playerName, trainerID, gameLanguage)
	st.ResolveNumberOneShow(ws, playerName, trainerID, gameLanguage)
}

// UpdateMassOutbreakTimeLeft restaura/reduce daysLeft del primer Mass Outbreak activo en 0..23
// cuando aún no hay una aparición masiva en curso (PBH: UpdateMassOutbreakTimeLeft en src/tv.c:1700-1719).
func (st *TVState) UpdateMassOutbreakTimeLeft(outbreak *encounter.MassOutbreakState, days uint16) {
	if st == nil || (outbreak != nil && outbreak.Species != constants.SpeciesNone) {
		return
	}
	for i := 0; i < LastTVShowIdx; i++ {
		if st.Shows[i].Kind == constants.TVShowMassOutbreak && st.Shows[i].Active {
			if st.Shows[i].MassOutbreak.DaysLeft < days {
				st.Shows[i].MassOutbreak.DaysLeft = 0
			} else {
				st.Shows[i].MassOutbreak.DaysLeft -= days
			}
			break
		}
	}
}

// TryEndMassOutbreak finaliza la aparición masiva activa si outbreakDaysLeft <= days (PBH: TryEndMassOutbreak en src/tv.c:1721).
func TryEndMassOutbreak(outbreak *encounter.MassOutbreakState, days uint16) {
	if outbreak == nil || outbreak.Species == constants.SpeciesNone {
		return
	}
	if outbreak.DaysLeft <= days {
		*outbreak = encounter.MassOutbreakState{}
	} else {
		outbreak.DaysLeft -= days
	}
}

// StartMassOutbreak activa en el mundo la aparición masiva anunciada por el programa show (outbreakDaysLeft = 2)
// (PBH: StartMassOutbreak en src/tv.c).
func StartMassOutbreak(show *TVShow, outbreak *encounter.MassOutbreakState) {
	if show == nil || outbreak == nil || show.Kind != constants.TVShowMassOutbreak {
		return
	}
	outbreak.Species = show.MassOutbreak.Species
	outbreak.LocationMapNum = show.MassOutbreak.LocationMapNum
	outbreak.LocationMapGroup = show.MassOutbreak.LocationMapGroup
	outbreak.Level = show.MassOutbreak.Level
	outbreak.Moves = show.MassOutbreak.Moves
	outbreak.Probability = show.MassOutbreak.Probability
	outbreak.DaysLeft = 2
}

// TryStartRandomMassOutbreak intenta generar una aparición masiva en ranura normal (~0.5%, post-Liga)
// (PBH: TryStartRandomMassOutbreak en src/tv.c:1639-1689).
func (st *TVState) TryStartRandomMassOutbreak(ws *state.WorldState, r *rng.RNG, trainerID uint32, gameLanguage constants.Language) bool {
	if st == nil || ws == nil || r == nil || !ws.FlagGet(constants.FlagSysGameClear) {
		return false
	}
	for i := 0; i < LastTVShowIdx; i++ {
		if st.Shows[i].Kind == constants.TVShowMassOutbreak {
			return false
		}
	}
	if BernoulliTrial(r, 1, 200) {
		return false
	}
	slot := st.FindFirstEmptyNormalTVShowSlot()
	if slot < 0 {
		return false
	}
	tpl := pokeOutbreakSpeciesList[r.Random()%uint16(len(pokeOutbreakSpeciesList))]
	show := &st.Shows[slot]
	*show = TVShow{
		Kind:   constants.TVShowMassOutbreak,
		Active: true,
		MassOutbreak: TVShowMassOutbreak{
			Moves:            tpl.Moves,
			Species:          tpl.Species,
			LocationMapNum:   uint8(tpl.LocationMap & 0xFF),
			LocationMapGroup: uint8(tpl.LocationMap >> 8),
			Probability:      50,
			Level:            tpl.Level,
			DaysLeft:         1,
			Language:         gameLanguage,
		},
	}
	storePlayerIDInNormalShow(show, trainerID)
	return true
}

// --- Pokénoticias (PBH: src/tv.c:2507-2689) ---

// CompactPokeNews compacta las 16 ranuras de Pokénoticias preservando orden (PBH: CompactPokeNews).
func (st *TVState) CompactPokeNews() {
	if st == nil {
		return
	}
	w := 0
	for r := 0; r < int(constants.PokeNewsCount); r++ {
		if st.PokeNews[r].Kind != constants.PokeNewsNone {
			if w != r {
				st.PokeNews[w] = st.PokeNews[r]
				st.PokeNews[r] = PokeNews{}
			}
			w++
		}
	}
}

// TryPutRandomPokeNewsOnAir intenta generar una nueva Pokénoticia (1%, post-Liga, sin duplicados)
// (PBH: TryPutRandomPokeNewsOnAir en src/tv.c:2509-2567).
func (st *TVState) TryPutRandomPokeNewsOnAir(ws *state.WorldState, r *rng.RNG) bool {
	if st == nil || ws == nil || r == nil || !ws.FlagGet(constants.FlagSysGameClear) {
		return false
	}
	emptySlot := -1
	for i := 0; i < int(constants.PokeNewsCount); i++ {
		if st.PokeNews[i].Kind == constants.PokeNewsNone {
			emptySlot = i
			break
		}
	}
	if emptySlot < 0 {
		return false
	}
	if BernoulliTrial(r, 1, 100) {
		return false
	}
	newsKind := constants.PokeNewsType((r.Random() % uint16(constants.NumPokeNewsTypes)) + 1)
	for i := 0; i < int(constants.PokeNewsCount); i++ {
		if st.PokeNews[i].Kind == newsKind {
			return false
		}
	}
	st.PokeNews[emptySlot] = PokeNews{
		Kind:         newsKind,
		State:        constants.PokeNewsStateUpcoming,
		DayCountdown: uint16(constants.PokeNewsCountdown),
	}
	return true
}

// FindAnyPokeNewsOnTheAir devuelve el primer índice de Pokénoticia en emisión (UPCOMING y dayCountdown < 3)
// o NoActiveTVShow (0xFF) si no hay ninguna (PBH: FindAnyPokeNewsOnTheAir en src/tv.c:2569).
func (st *TVState) FindAnyPokeNewsOnTheAir() uint8 {
	if st == nil {
		return NoActiveTVShow
	}
	for i := 0; i < int(constants.PokeNewsCount); i++ {
		pn := st.PokeNews[i]
		if pn.Kind != constants.PokeNewsNone &&
			pn.State == constants.PokeNewsStateUpcoming &&
			pn.DayCountdown < uint16(constants.PokeNewsCountdown-1) {
			return uint8(i)
		}
	}
	return NoActiveTVShow
}

// DoPokeNews emite la siguiente Pokénoticia pendiente y transiciona su estado (ACTIVE si día 0, INACTIVE si días 1..2)
// (PBH: DoPokeNews en src/tv.c:2582-2615).
func (st *TVState) DoPokeNews(localHour int8) (TVBroadcastFrame, bool) {
	slot := st.FindAnyPokeNewsOnTheAir()
	if slot == NoActiveTVShow {
		return TVBroadcastFrame{}, false
	}
	pn := &st.PokeNews[slot]
	frame := TVBroadcastFrame{
		PokeNewsKind: pn.Kind,
		Done:         true,
	}
	if pn.DayCountdown == 0 {
		pn.State = constants.PokeNewsStateActive
		if localHour < 20 {
			frame.TextGroupKey = "PokeNewsOngoing"
		} else {
			frame.TextGroupKey = "PokeNewsEnding"
		}
	} else {
		pn.State = constants.PokeNewsStateInactive
		frame.TextGroupKey = "PokeNewsUpcoming"
		frame.Var1 = fmt.Sprintf("%d", pn.DayCountdown)
	}
	return frame, true
}

// UpdatePokeNewsCountdown actualiza la cuenta regresiva diaria de todas las Pokénoticias
// (PBH: UpdatePokeNewsCountdown en src/tv.c:2666-2689).
func (st *TVState) UpdatePokeNewsCountdown(ws *state.WorldState, days uint16) {
	if st == nil || days == 0 {
		return
	}
	gameClear := ws != nil && ws.FlagGet(constants.FlagSysGameClear)
	for i := 0; i < int(constants.PokeNewsCount); i++ {
		pn := &st.PokeNews[i]
		if pn.Kind == constants.PokeNewsNone {
			continue
		}
		if pn.DayCountdown < days {
			*pn = PokeNews{}
			continue
		}
		if pn.State == constants.PokeNewsStateInactive && gameClear {
			pn.State = constants.PokeNewsStateUpcoming
		}
		pn.DayCountdown -= days
	}
	st.CompactPokeNews()
}

// IsPokeNewsActive comprueba si newsKind está activo y cumple ShouldApplyPokeNewsEffect
// (PBH: IsPokeNewsActive en src/tv.c:2617-2664).
func (st *TVState) IsPokeNewsActive(newsKind constants.PokeNewsType, curMap constants.MapID, lastTalked constants.LocalID) bool {
	if st == nil || newsKind == constants.PokeNewsNone {
		return false
	}
	for i := 0; i < int(constants.PokeNewsCount); i++ {
		if st.PokeNews[i].Kind == newsKind {
			return st.PokeNews[i].State == constants.PokeNewsStateActive && shouldApplyPokeNewsEffect(newsKind, curMap, lastTalked)
		}
	}
	return false
}

func shouldApplyPokeNewsEffect(newsKind constants.PokeNewsType, curMap constants.MapID, lastTalked constants.LocalID) bool {
	switch newsKind {
	case constants.PokeNewsSlateport:
		return curMap == constants.MapSlateportCity && lastTalked == constants.LocalIDSlateportEnergyGuru
	case constants.PokeNewsLilycove:
		return curMap == constants.MapLilycoveCityDepartmentStoreRooftop
	case constants.PokeNewsGameCorner, constants.PokeNewsBlendmaster:
		return true
	default:
		return false
	}
}

// --- Gestión de duplicados / ranuras de shows ---

// TryReplaceOldTVShowOfKind intenta asignar ranura normal para kind (0..4) (PBH: TryReplaceOldTVShowOfKind en src/tv.c:2792).
// Devuelve (slot, true) si reservó hueco (o reemplazó uno inactivo); (-1, false) si ya hay uno activo o no hay hueco.
func (st *TVState) TryReplaceOldTVShowOfKind(kind constants.TVShowID) (int, bool) {
	if st == nil {
		return -1, false
	}
	for i := 0; i < int(constants.NumNormalTVShowSlots); i++ {
		if st.Shows[i].Kind == kind {
			if st.Shows[i].Active {
				return -1, false
			}
			DeleteTVShowInArrayByIdx(&st.Shows, i)
			break
		}
	}
	slot := st.FindFirstEmptyNormalTVShowSlot()
	if slot < 0 {
		return -1, false
	}
	st.CurTVShowSlot = int8(slot)
	return slot, true
}

// isRecordMixShowAlreadySpawned busca en 5..23 un programa kind perteneciente al jugador (trainerID16);
// si deleteExisting es true, lo elimina y compacta (PBH: IsRecordMixShowAlreadySpawned en src/tv.c:2747).
func (st *TVState) isRecordMixShowAlreadySpawned(kind constants.TVShowID, trainerID uint32, deleteExisting bool) bool {
	if st == nil {
		return false
	}
	id16 := uint16(trainerID)
	for i := int(constants.NumNormalTVShowSlots); i < LastTVShowIdx; i++ {
		if st.Shows[i].Kind == kind && st.Shows[i].TrainerID == id16 {
			if deleteExisting {
				DeleteTVShowInArrayByIdx(&st.Shows, i)
			}
			return true
		}
	}
	return false
}

// --- Creadores de programas de TV (PBH: src/tv.c:1100-2499) ---

// TryPutPokemonTodayOnAir procesa el post-combate salvaje: intenta Pokénoticias, Mass Outbreak,
// World of Masters, Pokemon Today (Caught) o Pokemon Today (Failed) (PBH: TryPutPokemonTodayOnAir en src/tv.c:1100).
func (st *TVState) TryPutPokemonTodayOnAir(
	ws *state.WorldState,
	r *rng.RNG,
	snap *catalog.CatalogSnapshot,
	results *bstate.BattleResults,
	outcome constants.BattleOutcome,
	curMapSec constants.MapSection,
	playerName string,
	trainerID uint32,
	gameLanguage constants.Language,
) {
	if st == nil || results == nil {
		return
	}
	st.TryPutRandomPokeNewsOnAir(ws, r)
	st.TryStartRandomMassOutbreak(ws, r, trainerID, gameLanguage)

	ballsUsed := uint32(0)
	for _, c := range results.CatchAttempts {
		ballsUsed += uint32(c)
	}
	if ballsUsed > 255 {
		ballsUsed = 255
	}

	if results.CaughtMonSpecies == constants.SpeciesNone {
		// TryPutPokemonTodayFailedOnTheAir
		if !BernoulliTrial(r, 1, 1) && ballsUsed > 2 &&
			(outcome == constants.BOutcomeMonFled || outcome == constants.BOutcomeWon) {
			if !st.isRecordMixShowAlreadySpawned(constants.TVShowPokemonTodayFailed, trainerID, false) {
				if slot := st.FindFirstEmptyRecordMixTVShowSlot(); slot >= 0 {
					show := &st.Shows[slot]
					*show = TVShow{
						Kind:   constants.TVShowPokemonTodayFailed,
						Active: false,
						PokemonTodayFailed: TVShowPokemonTodayFailed{
							Language:   gameLanguage,
							Species:    results.PlayerMon1Species,
							Species2:   results.LastOpponentSpecies,
							NBallsUsed: uint8(ballsUsed),
							Outcome:    outcome,
							Location:   curMapSec,
							PlayerName: playerName,
						},
					}
					storePlayerIDInRecordMixShow(show, trainerID)
				}
			}
		}
		return
	}

	// Acumular en ranura staging 24 para World of Masters (PBH: InitWorldOfMastersShowAttempt).
	st.InitWorldOfMastersShowAttempt(ws, results.CaughtMonSpecies, results.PlayerMon1Species, curMapSec)

	// TryPutPokemonTodayCaught
	speciesName := ""
	if snap != nil {
		if sp, ok := snap.Species[results.CaughtMonSpecies]; ok {
			speciesName = sp.SpeciesName
		}
	}
	if !BernoulliTrial(r, 1, 1) && results.CaughtMonNick != "" && results.CaughtMonNick != speciesName && ballsUsed != 0 {
		if !st.isRecordMixShowAlreadySpawned(constants.TVShowPokemonTodayCaught, trainerID, false) {
			if slot := st.FindFirstEmptyRecordMixTVShowSlot(); slot >= 0 {
				show := &st.Shows[slot]
				*show = TVShow{
					Kind:   constants.TVShowPokemonTodayCaught,
					Active: false,
					PokemonToday: TVShowPokemonTodayCaught{
						Language:   gameLanguage,
						Language2:  gameLanguage,
						Nickname:   results.CaughtMonNick,
						Ball:       results.CaughtMonBall,
						Species:    results.CaughtMonSpecies,
						NBallsUsed: uint8(ballsUsed),
						PlayerName: playerName,
					},
				}
				storePlayerIDInRecordMixShow(show, trainerID)
			}
		}
	}
}

// InitWorldOfMastersShowAttempt acumula capturas diarias en la ranura staging 24 (PBH: InitWorldOfMastersShowAttempt).
func (st *TVState) InitWorldOfMastersShowAttempt(ws *state.WorldState, caughtSpecies, leadSpecies constants.SpeciesID, curMapSec constants.MapSection) {
	if st == nil {
		return
	}
	wom := &st.Shows[LastTVShowIdx]
	if wom.Kind != constants.TVShowWorldOfMasters {
		*wom = TVShow{
			Kind: constants.TVShowWorldOfMasters,
			WorldOfMasters: TVShowWorldOfMasters{
				Steps: uint16(ws.GetGameStat(constants.GameStatSteps)),
			},
		}
	}
	wom.WorldOfMasters.NumPokeCaught++
	wom.WorldOfMasters.CaughtPoke = caughtSpecies
	wom.WorldOfMasters.Species = leadSpecies
	wom.WorldOfMasters.Location = curMapSec
}

// ResolveWorldOfMastersShow evalúa al cambio de día si se capturaron >= 20 Pokémon y limpia la ranura 24
// (PBH: ResolveWorldOfMastersShow en src/tv.c:1778).
func (st *TVState) ResolveWorldOfMastersShow(ws *state.WorldState, r *rng.RNG, playerName string, trainerID uint32, gameLanguage constants.Language) bool {
	if st == nil || st.Shows[LastTVShowIdx].Kind != constants.TVShowWorldOfMasters {
		return false
	}
	staged := st.Shows[LastTVShowIdx].WorldOfMasters
	st.Shows[LastTVShowIdx] = TVShow{}
	if staged.NumPokeCaught < 20 || BernoulliTrial(r, 1, 1) {
		return false
	}
	if st.isRecordMixShowAlreadySpawned(constants.TVShowWorldOfMasters, trainerID, false) {
		return false
	}
	slot := st.FindFirstEmptyRecordMixTVShowSlot()
	if slot < 0 {
		return false
	}
	curSteps := uint16(0)
	if ws != nil {
		curSteps = uint16(ws.GetGameStat(constants.GameStatSteps))
	}
	staged.Steps = curSteps - staged.Steps
	staged.Language = gameLanguage
	staged.PlayerName = playerName
	show := &st.Shows[slot]
	*show = TVShow{
		Kind:           constants.TVShowWorldOfMasters,
		Active:         false,
		WorldOfMasters: staged,
	}
	storePlayerIDInRecordMixShow(show, trainerID)
	return true
}

// ResolveNumberOneShow revisa las 7 variables diarias contra sus umbrales, genera TVSHOW_NUMBER_ONE
// para la primera que cumpla y reinicia las 7 variables a 0 (PBH: ResolveNumberOneShow en src/tv.c:2440).
func (st *TVState) ResolveNumberOneShow(ws *state.WorldState, playerName string, trainerID uint32, gameLanguage constants.Language) bool {
	if st == nil || ws == nil {
		return false
	}
	triggered := false
	for idx, entry := range numberOneVarsAndThresholds {
		val := ws.VarGet(entry.VarID)
		if !triggered && val >= entry.Threshold {
			st.isRecordMixShowAlreadySpawned(constants.TVShowNumberOne, trainerID, true)
			if slot := st.FindFirstEmptyRecordMixTVShowSlot(); slot >= 0 {
				show := &st.Shows[slot]
				*show = TVShow{
					Kind:   constants.TVShowNumberOne,
					Active: false,
					NumberOne: TVShowNumberOne{
						Count:      val,
						ActionIdx:  uint8(idx),
						Language:   gameLanguage,
						PlayerName: playerName,
					},
				}
				storePlayerIDInRecordMixShow(show, trainerID)
				triggered = true
			}
		}
		ws.VarSet(entry.VarID, 0)
	}
	return triggered
}

// IncrementDailyPlantedBerries / IncrementDailyPickedBerries (PBH: specials en src/tv.c).
func IncrementDailyPlantedBerries(ws *state.WorldState) {
	if ws != nil {
		ws.VarSet(constants.VarDailyPlantedBerries, ws.VarGet(constants.VarDailyPlantedBerries)+1)
	}
}

func IncrementDailyPickedBerries(ws *state.WorldState) {
	if ws != nil {
		ws.VarSet(constants.VarDailyPickedBerries, ws.VarGet(constants.VarDailyPickedBerries)+1)
	}
}

// TryPutSmartShopperOnAir genera Smart Shopper (~33.3%) si el producto más comprado tuvo cantidad >= 20
// (PBH: TryPutSmartShopperOnAir en src/tv.c:1503).
func (st *TVState) TryPutSmartShopperOnAir(
	r *rng.RNG,
	history *shop.PurchaseHistory,
	curMap constants.MapID,
	curMapSec constants.MapSection,
	lastTalked constants.LocalID,
	playerName string,
	trainerID uint32,
	gameLanguage constants.Language,
) bool {
	if st == nil || history == nil {
		return false
	}
	if curMap == constants.MapTrainerHillEntrance || curMap == constants.MapBattleFrontierMart {
		return false
	}
	if BernoulliTrial(r, 1, 3) {
		return false
	}
	items := history.Entries
	sort.SliceStable(items[:], func(i, j int) bool {
		return items[i].Quantity > items[j].Quantity
	})
	if items[0].Quantity < 20 {
		return false
	}
	if st.isRecordMixShowAlreadySpawned(constants.TVShowSmartShopper, trainerID, false) {
		return false
	}
	slot := st.FindFirstEmptyRecordMixTVShowSlot()
	if slot < 0 {
		return false
	}
	show := &st.Shows[slot]
	*show = TVShow{
		Kind:   constants.TVShowSmartShopper,
		Active: false,
		SmartShopper: TVShowSmartShopper{
			PriceReduced: st.IsPokeNewsActive(constants.PokeNewsSlateport, curMap, lastTalked),
			Language:     gameLanguage,
			ItemIDs:      [3]constants.Item{items[0].ItemID, items[1].ItemID, items[2].ItemID},
			ItemAmounts:  [3]uint16{items[0].Quantity, items[1].Quantity, items[2].Quantity},
			ShopLocation: curMapSec,
			PlayerName:   playerName,
		},
	}
	storePlayerIDInRecordMixShow(show, trainerID)
	return true
}

// SetPokemonAnglerSpecies establece la especie para el próximo Fishing Advice (PBH: SetPokemonAnglerSpecies).
func (st *TVState) SetPokemonAnglerSpecies(species constants.SpeciesID) {
	if st != nil {
		st.AnglerSpecies = species
	}
}

// RecordFishingAttemptForTV rastrea rachas de picadas/fallos (>4) para emitir Fishing Advice
// (PBH: RecordFishingAttemptForTV en src/tv.c:1730-1767).
func (st *TVState) RecordFishingAttemptForTV(caughtFish bool, playerName string, trainerID uint32, gameLanguage constants.Language) bool {
	if st == nil {
		return false
	}
	created := false
	if caughtFish {
		if st.AnglerFails > 4 {
			created = st.tryPutFishingAdviceOnAir(playerName, trainerID, gameLanguage)
		}
		st.AnglerFails = 0
		if st.AnglerBites < 255 {
			st.AnglerBites++
		}
	} else {
		if st.AnglerBites > 4 {
			created = st.tryPutFishingAdviceOnAir(playerName, trainerID, gameLanguage)
		}
		st.AnglerBites = 0
		if st.AnglerFails < 255 {
			st.AnglerFails++
		}
	}
	return created
}

func (st *TVState) tryPutFishingAdviceOnAir(playerName string, trainerID uint32, gameLanguage constants.Language) bool {
	st.isRecordMixShowAlreadySpawned(constants.TVShowFishingAdvice, trainerID, true)
	slot := st.FindFirstEmptyRecordMixTVShowSlot()
	if slot < 0 {
		return false
	}
	show := &st.Shows[slot]
	*show = TVShow{
		Kind:   constants.TVShowFishingAdvice,
		Active: false,
		PokemonAngler: TVShowFishingAdvice{
			NBites:     st.AnglerBites,
			NFails:     st.AnglerFails,
			Species:    st.AnglerSpecies,
			Language:   gameLanguage,
			PlayerName: playerName,
		},
	}
	storePlayerIDInRecordMixShow(show, trainerID)
	return true
}

// TryPutTodaysRivalTrainerOnAir registra el progreso actual del jugador (medallas, Pokédex, símbolos, PB)
// (PBH: TryPutTodaysRivalTrainerOnAir en src/tv.c:1817).
func (st *TVState) TryPutTodaysRivalTrainerOnAir(
	ws *state.WorldState,
	dex *pokedex.State,
	curMapSec constants.MapSection,
	layoutID constants.LayoutID,
	battlePoints uint16,
	playerName string,
	trainerID uint32,
	gameLanguage constants.Language,
) bool {
	if st == nil || ws == nil {
		return false
	}
	st.isRecordMixShowAlreadySpawned(constants.TVShowTodaysRivalTrainer, trainerID, true)
	slot := st.FindFirstEmptyRecordMixTVShowSlot()
	if slot < 0 {
		return false
	}
	var badges, silver, gold uint8
	for i := uint16(0); i < 8; i++ {
		if ws.FlagGet(constants.FlagBadge01Get + constants.FlagID(i)) {
			badges++
		}
	}
	for _, f := range silverSymbolFlags {
		if ws.FlagGet(f) {
			silver++
		}
	}
	for _, f := range goldSymbolFlags {
		if ws.FlagGet(f) {
			gold++
		}
	}
	var dexCount uint16
	if dex != nil {
		if ws.IsNationalPokedexEnabled() {
			dexCount = dex.GetNationalCount(constants.FlagGetCaught)
		} else {
			dexCount = dex.GetHoennCount(constants.FlagGetCaught)
		}
	}
	show := &st.Shows[slot]
	*show = TVShow{
		Kind:   constants.TVShowTodaysRivalTrainer,
		Active: false,
		RivalTrainer: TVShowTodaysRivalTrainer{
			DexCount:       dexCount,
			BadgeCount:     badges,
			NSilverSymbols: silver,
			NGoldSymbols:   gold,
			Location:       curMapSec,
			BattlePoints:   battlePoints,
			MapLayoutID:    layoutID,
			Language:       gameLanguage,
			PlayerName:     playerName,
		},
	}
	storePlayerIDInRecordMixShow(show, trainerID)
	return true
}

// TryPutTrendWatcherOnAir registra el intento fallido de imponer frase de moda en Azuliza
// (PBH: TryPutTrendWatcherOnAir en src/tv.c:1857).
func (st *TVState) TryPutTrendWatcherOnAir(words [2]constants.ECWord, gender constants.TrainerGender, playerName string, trainerID uint32, gameLanguage constants.Language) bool {
	if st == nil {
		return false
	}
	if st.isRecordMixShowAlreadySpawned(constants.TVShowTrendWatcher, trainerID, false) {
		return false
	}
	slot := st.FindFirstEmptyRecordMixTVShowSlot()
	if slot < 0 {
		return false
	}
	show := &st.Shows[slot]
	*show = TVShow{
		Kind:   constants.TVShowTrendWatcher,
		Active: false,
		TrendWatcher: TVShowTrendWatcher{
			Words:      words,
			Gender:     gender,
			Language:   gameLanguage,
			PlayerName: playerName,
		},
	}
	storePlayerIDInRecordMixShow(show, trainerID)
	return true
}

// TryPutTreasureInvestigatorsOnAir registra el hallazgo de un objeto oculto (PBH: TryPutTreasureInvestigatorsOnAir en src/tv.c:1875).
func (st *TVState) TryPutTreasureInvestigatorsOnAir(item constants.Item, curMapSec constants.MapSection, layoutID constants.LayoutID, playerName string, trainerID uint32, gameLanguage constants.Language) bool {
	if st == nil || item == constants.ItemNone {
		return false
	}
	if st.isRecordMixShowAlreadySpawned(constants.TVShowTreasureInvestigators, trainerID, false) {
		return false
	}
	slot := st.FindFirstEmptyRecordMixTVShowSlot()
	if slot < 0 {
		return false
	}
	show := &st.Shows[slot]
	*show = TVShow{
		Kind:   constants.TVShowTreasureInvestigators,
		Active: false,
		TreasureInvest: TVShowTreasureInvestigators{
			Item:        item,
			Location:    curMapSec,
			Language:    gameLanguage,
			MapLayoutID: layoutID,
			PlayerName:  playerName,
		},
	}
	storePlayerIDInRecordMixShow(show, trainerID)
	return true
}

// AlertTVThatPlayerPlayedSlotMachine / AlertTVThatPlayerPlayedRoulette & TryPutFindThatGamerOnAir
// (PBH: src/tv.c:1893-1953).
func (st *TVState) AlertTVThatPlayerPlayedSlotMachine(coinsSpent uint16) {
	if st != nil {
		st.FindThatGamerGame = TVGameSlotMachine
		st.FindThatGamerCoins = coinsSpent
	}
}

func (st *TVState) AlertTVThatPlayerPlayedRoulette(coinsSpent uint16) {
	if st != nil {
		st.FindThatGamerGame = TVGameRoulette
		st.FindThatGamerCoins = coinsSpent
	}
}

func (st *TVState) TryPutFindThatGamerOnAir(coinsPaidOut uint16, playerName string, trainerID uint32, gameLanguage constants.Language) bool {
	if st == nil {
		return false
	}
	spent := st.FindThatGamerCoins
	var won bool
	var qualifies bool
	if st.FindThatGamerGame == TVGameSlotMachine {
		if coinsPaidOut >= spent+200 {
			won, qualifies = true, true
		} else if spent >= 100 && coinsPaidOut <= spent-100 {
			won, qualifies = false, true
		}
	} else {
		if coinsPaidOut >= spent+50 {
			won, qualifies = true, true
		} else if spent >= 50 && coinsPaidOut <= spent-50 {
			won, qualifies = false, true
		}
	}
	if !qualifies {
		return false
	}
	st.isRecordMixShowAlreadySpawned(constants.TVShowFindThatGamer, trainerID, true)
	slot := st.FindFirstEmptyRecordMixTVShowSlot()
	if slot < 0 {
		return false
	}
	diff := uint16(0)
	if coinsPaidOut >= spent {
		diff = coinsPaidOut - spent
	} else {
		diff = spent - coinsPaidOut
	}
	show := &st.Shows[slot]
	*show = TVShow{
		Kind:   constants.TVShowFindThatGamer,
		Active: false,
		FindThatGamer: TVShowFindThatGamer{
			Won:        won,
			WhichGame:  st.FindThatGamerGame,
			NCoins:     diff,
			Language:   gameLanguage,
			PlayerName: playerName,
		},
	}
	storePlayerIDInRecordMixShow(show, trainerID)
	return true
}

// TryPutSecretBaseVisitOnAir genera el reportaje sobre la Base Secreta propia y el equipo
// (PBH: TryPutSecretBaseVisitOnAir en src/tv.c:2058).
func (st *TVState) TryPutSecretBaseVisitOnAir(sb *secretbase.SecretBaseManager, party *storage.Party, r *rng.RNG, playerName string, trainerID uint32, gameLanguage constants.Language) bool {
	if st == nil {
		return false
	}
	st.isRecordMixShowAlreadySpawned(constants.TVShowSecretBaseVisit, trainerID, true)
	slot := st.FindFirstEmptyRecordMixTVShowSlot()
	if slot < 0 {
		return false
	}
	var payload TVShowSecretBaseVisit
	payload.Language = gameLanguage
	payload.PlayerName = playerName

	// Decoraciones únicas de la base del jugador (hasta 4, barajadas si >1).
	if sb != nil {
		seen := make(map[constants.DecorationID]bool)
		var unique []constants.DecorationID
		decors, _ := sb.DecorationRoomSlots(true)
		for _, d := range decors {
			if d != constants.DecorNone && !seen[d] {
				seen[d] = true
				unique = append(unique, d)
			}
		}
		if len(unique) > 1 && r != nil {
			rng.Shuffle(r, unique)
		}
		n := len(unique)
		if n > 4 {
			n = 4
		}
		payload.NumDecorations = uint8(n)
		for i := 0; i < n; i++ {
			payload.Decorations[i] = unique[i]
		}
	}

	// Nivel medio del equipo y Pokémon + movimiento al azar.
	if party != nil {
		var nonEggs []*entity.Pokemon
		levelSum := 0
		for i := 0; i < int(party.Count) && i < constants.PartySize; i++ {
			m := &party.Mons[i]
			if m.Box.Species != constants.SpeciesNone && !m.Box.IsEgg {
				nonEggs = append(nonEggs, m)
				levelSum += int(m.Level)
			}
		}
		if len(nonEggs) > 0 {
			payload.AvgLevel = uint8(levelSum / len(nonEggs))
			pick := nonEggs[0]
			if r != nil {
				pick = nonEggs[int(r.Random())%len(nonEggs)]
			}
			payload.Species = pick.Box.Species
			var moves []constants.Move
			for _, mv := range pick.Box.Moves {
				if mv != constants.MoveNone {
					moves = append(moves, mv)
				}
			}
			if len(moves) > 0 {
				if r != nil {
					payload.Move = moves[int(r.Random())%len(moves)]
				} else {
					payload.Move = moves[0]
				}
			}
		}
	}

	show := &st.Shows[slot]
	*show = TVShow{
		Kind:            constants.TVShowSecretBaseVisit,
		Active:          false,
		SecretBaseVisit: payload,
	}
	storePlayerIDInRecordMixShow(show, trainerID)
	return true
}

// TryPutBreakingNewsOnAir registra un encuentro con legendario/especial (PBH: TryPutBreakingNewsOnAir en src/tv.c:2076).
func (st *TVState) TryPutBreakingNewsOnAir(results *bstate.BattleResults, outcome constants.BattleOutcome, curMapSec constants.MapSection, playerName string, trainerID uint32, gameLanguage constants.Language) bool {
	if st == nil || results == nil {
		return false
	}
	var mappedOutcome uint8
	switch outcome {
	case constants.BOutcomeCaught:
		mappedOutcome = TVBreakingOutcomeCaught
	case constants.BOutcomeWon:
		mappedOutcome = TVBreakingOutcomeWon
	case constants.BOutcomeRan, constants.BOutcomePlayerTeleported, constants.BOutcomeNoSafariBalls:
		mappedOutcome = TVBreakingOutcomeRanOut
	case constants.BOutcomeMonFled, constants.BOutcomeMonTeleported:
		mappedOutcome = TVBreakingOutcomeMonFled
	default:
		// B_OUTCOME_LOST / B_OUTCOME_DREW -> abortar.
		return false
	}
	if st.isRecordMixShowAlreadySpawned(constants.TVShowBreakingNews, trainerID, false) {
		return false
	}
	slot := st.FindFirstEmptyRecordMixTVShowSlot()
	if slot < 0 {
		return false
	}
	var balls uint16
	for _, c := range results.CatchAttempts {
		balls += uint16(c)
	}
	show := &st.Shows[slot]
	*show = TVShow{
		Kind:   constants.TVShowBreakingNews,
		Active: false,
		BreakingNews: TVShowBreakingNews{
			LastOpponentSpecies: results.LastOpponentSpecies,
			Location:            curMapSec,
			Outcome:             mappedOutcome,
			CaughtMonBall:       constants.Item(results.CaughtMonBall),
			Balls:               balls,
			Poke1Species:        results.PlayerMon1Species,
			LastUsedMove:        results.LastUsedMovePlayer,
			Language:            gameLanguage,
			PlayerName:          playerName,
		},
	}
	storePlayerIDInRecordMixShow(show, trainerID)
	return true
}

// TryPutLotteryWinnerReportOnAir registra al ganador de la Lotería Pokémon (PBH: TryPutLotteryWinnerReportOnAir en src/tv.c:2158).
func (st *TVState) TryPutLotteryWinnerReportOnAir(prizePlace uint16, item constants.Item, playerName string, trainerID uint32, gameLanguage constants.Language) bool {
	if st == nil || prizePlace == 0 || prizePlace > 4 {
		return false
	}
	st.isRecordMixShowAlreadySpawned(constants.TVShowLottoWinner, trainerID, true)
	slot := st.FindFirstEmptyRecordMixTVShowSlot()
	if slot < 0 {
		return false
	}
	show := &st.Shows[slot]
	*show = TVShow{
		Kind:   constants.TVShowLottoWinner,
		Active: false,
		LottoWinner: TVShowLottoWinner{
			Item:       item,
			WhichPrize: uint8(4 - prizePlace), // 0=Jackpot (5 dígitos), 1=1st, 2=2nd, 3=3rd
			Language:   gameLanguage,
			PlayerName: playerName,
		},
	}
	storePlayerIDInRecordMixShow(show, trainerID)
	return true
}

// TryPutBattleSeminarOnAir registra una jugada subóptima detectada por Battle TV (PBH: TryPutBattleSeminarOnAir en src/tv.c:2176).
func (st *TVState) TryPutBattleSeminarOnAir(
	foeSpecies, species constants.SpeciesID,
	moveIndex int,
	moves [constants.MaxMonMoves]constants.Move,
	betterMove constants.Move,
	playerName string,
	trainerID uint32,
	gameLanguage constants.Language,
) bool {
	if st == nil || moveIndex < 0 || moveIndex >= constants.MaxMonMoves {
		return false
	}
	if st.isRecordMixShowAlreadySpawned(constants.TVShowBattleSeminar, trainerID, false) {
		return false
	}
	slot := st.FindFirstEmptyRecordMixTVShowSlot()
	if slot < 0 {
		return false
	}
	var otherMoves [3]constants.Move
	nOther := uint8(0)
	for i := 0; i < constants.MaxMonMoves; i++ {
		if i == moveIndex || moves[i] == constants.MoveNone {
			continue
		}
		if int(nOther) < len(otherMoves) {
			otherMoves[nOther] = moves[i]
			nOther++
		}
	}
	show := &st.Shows[slot]
	*show = TVShow{
		Kind:   constants.TVShowBattleSeminar,
		Active: false,
		BattleSeminar: TVShowBattleSeminar{
			Move:        moves[moveIndex],
			FoeSpecies:  foeSpecies,
			Species:     species,
			OtherMoves:  otherMoves,
			BetterMove:  betterMove,
			NOtherMoves: nOther,
			Language:    gameLanguage,
			PlayerName:  playerName,
		},
	}
	storePlayerIDInRecordMixShow(show, trainerID)
	return true
}

// TryPutSafariFanClubOnAir registra una sesión de Zona Safari (PBH: TryPutSafariFanClubOnAir en src/tv.c:2204).
func (st *TVState) TryPutSafariFanClubOnAir(monsCaught, pokeblocksUsed uint8, playerName string, trainerID uint32, gameLanguage constants.Language) bool {
	if st == nil {
		return false
	}
	st.isRecordMixShowAlreadySpawned(constants.TVShowSafariFanClub, trainerID, true)
	slot := st.FindFirstEmptyRecordMixTVShowSlot()
	if slot < 0 {
		return false
	}
	show := &st.Shows[slot]
	*show = TVShow{
		Kind:   constants.TVShowSafariFanClub,
		Active: false,
		SafariFanClub: TVShowSafariFanClub{
			MonsCaught:     monsCaught,
			PokeblocksUsed: pokeblocksUsed,
			Language:       gameLanguage,
			PlayerName:     playerName,
		},
	}
	storePlayerIDInRecordMixShow(show, trainerID)
	return true
}

// TryPutSpotTheCutiesOnAir registra el programa Spot the Cuties cuando el Pokémon tiene > 4 cintas
// (PBH: TryPutSpotTheCutiesOnAir en src/tv.c:2221).
func (st *TVState) TryPutSpotTheCutiesOnAir(mon *entity.Pokemon, selectedRibbon uint8, playerName string, trainerID uint32, gameLanguage constants.Language) bool {
	if st == nil || mon == nil {
		return false
	}
	nRibbons := mon.Box.RibbonCount()
	if nRibbons <= uint32(constants.NumCutiesRibbons) {
		return false
	}
	st.isRecordMixShowAlreadySpawned(constants.TVShowCuties, trainerID, true)
	slot := st.FindFirstEmptyRecordMixTVShowSlot()
	if slot < 0 {
		return false
	}
	show := &st.Shows[slot]
	*show = TVShow{
		Kind:   constants.TVShowCuties,
		Active: false,
		Cuties: TVShowCuties{
			NRibbons:            uint8(nRibbons),
			SelectedRibbon:      selectedRibbon,
			Nickname:            mon.Box.Nickname,
			Language:            gameLanguage,
			PokemonNameLanguage: mon.Box.Language,
			PlayerName:          playerName,
		},
	}
	storePlayerIDInRecordMixShow(show, trainerID)
	return true
}

// TryPutTrainerFanClubOnAir copia las 2 primeras palabras del perfil Easy Chat (PBH: TryPutTrainerFanClubOnAir en src/tv.c:2299).
func (st *TVState) TryPutTrainerFanClubOnAir(ec *lobby.EasyChatState, playerName string, trainerID uint32, gameLanguage constants.Language) bool {
	if st == nil || ec == nil {
		return false
	}
	st.isRecordMixShowAlreadySpawned(constants.TVShowTrainerFanClub, trainerID, true)
	slot := st.FindFirstEmptyRecordMixTVShowSlot()
	if slot < 0 {
		return false
	}
	show := &st.Shows[slot]
	*show = TVShow{
		Kind:   constants.TVShowTrainerFanClub,
		Active: false,
		TrainerFanClub: TVShowTrainerFanClub{
			Words:      [2]constants.ECWord{ec.Profile[0], ec.Profile[1]},
			Language:   gameLanguage,
			PlayerName: playerName,
		},
	}
	storePlayerIDInRecordMixShow(show, trainerID)
	return true
}

// TryPutFrontierTVShowOnAir registra una racha destacada en el Frente de Batalla (PBH: TryPutFrontierTVShowOnAir en src/tv.c:2362).
func (st *TVState) TryPutFrontierTVShowOnAir(winStreak uint16, facilityAndMode uint8, species [4]constants.SpeciesID, playerName string, trainerID uint32, gameLanguage constants.Language) bool {
	if st == nil {
		return false
	}
	st.isRecordMixShowAlreadySpawned(constants.TVShowFrontier, trainerID, true)
	slot := st.FindFirstEmptyRecordMixTVShowSlot()
	if slot < 0 {
		return false
	}
	show := &st.Shows[slot]
	*show = TVShow{
		Kind:   constants.TVShowFrontier,
		Active: false,
		Frontier: TVShowFrontier{
			WinStreak:       winStreak,
			Species1:        species[0],
			Species2:        species[1],
			Species3:        species[2],
			Species4:        species[3],
			Language:        gameLanguage,
			FacilityAndMode: facilityAndMode,
			PlayerName:      playerName,
		},
	}
	storePlayerIDInRecordMixShow(show, trainerID)
	return true
}

// TryPutSecretBaseSecretsOnAir registra las actividades al salir de la Base Secreta de otro jugador
// (PBH: TryPutSecretBaseSecretsOnAir en src/tv.c:2408).
func (st *TVState) TryPutSecretBaseSecretsOnAir(
	ws *state.WorldState,
	baseOwnerName string,
	baseOwnerLang constants.Language,
	playerName string,
	trainerID uint32,
	gameLanguage constants.Language,
) bool {
	if st == nil || ws == nil {
		return false
	}
	st.isRecordMixShowAlreadySpawned(constants.TVShowSecretBaseSecrets, trainerID, true)
	slot := st.FindFirstEmptyRecordMixTVShowSlot()
	if slot < 0 {
		return false
	}
	lowFlags := uint32(ws.VarGet(constants.VarSecretBaseLowTVFlags))
	highFlags := uint32(ws.VarGet(constants.VarSecretBaseHighTVFlags))
	show := &st.Shows[slot]
	*show = TVShow{
		Kind:   constants.TVShowSecretBaseSecrets,
		Active: false,
		SecretBaseSecrets: TVShowSecretBaseSecrets{
			StepsInBase:            ws.VarGet(constants.VarSecretBaseStepCounter),
			BaseOwnersName:         baseOwnerName,
			Flags:                  lowFlags | (highFlags << 16),
			Item:                   constants.Item(ws.VarGet(constants.VarSecretBaseLastItemUsed)),
			PlayerName:             playerName,
			Language:               gameLanguage,
			BaseOwnersNameLanguage: baseOwnerLang,
		},
	}
	storePlayerIDInRecordMixShow(show, trainerID)
	return true
}

// PutBattleUpdateOnTheAir registra un combate link en ranura normal (0..4) (PBH: PutBattleUpdateOnTheAir en src/tv.c:1244).
func (st *TVState) PutBattleUpdateOnTheAir(
	opponentName string,
	opponentLang constants.Language,
	move constants.Move,
	speciesPlayer constants.SpeciesID,
	speciesOpponent constants.SpeciesID,
	battleType uint8,
	playerName string,
	trainerID uint32,
	gameLanguage constants.Language,
) bool {
	if st == nil {
		return false
	}
	slot, ok := st.TryReplaceOldTVShowOfKind(constants.TVShowBattleUpdate)
	if !ok {
		return false
	}
	show := &st.Shows[slot]
	*show = TVShow{
		Kind:   constants.TVShowBattleUpdate,
		Active: true,
		BattleUpdate: TVShowBattleUpdate{
			SpeciesOpponent:      speciesOpponent,
			PlayerName:           playerName,
			LinkOpponentName:     opponentName,
			Move:                 move,
			SpeciesPlayer:        speciesPlayer,
			BattleType:           battleType,
			Language:             gameLanguage,
			LinkOpponentLanguage: opponentLang,
		},
	}
	storePlayerIDInNormalShow(show, trainerID)
	return true
}

// Put3CheersForPokeblocksOnTheAir registra el programa de licuabayas en ranura normal (0..4).
func (st *TVState) Put3CheersForPokeblocksOnTheAir(
	worstBlenderName string,
	flavor, color, sheen uint8,
	worstBlenderLang constants.Language,
	playerName string,
	trainerID uint32,
	gameLanguage constants.Language,
) bool {
	if st == nil {
		return false
	}
	slot, ok := st.TryReplaceOldTVShowOfKind(constants.TVShow3CheersForPokeblocks)
	if !ok {
		return false
	}
	show := &st.Shows[slot]
	*show = TVShow{
		Kind:   constants.TVShow3CheersForPokeblocks,
		Active: true,
		ThreeCheers: TVShow3CheersForPokeblocks{
			Sheen:                sheen,
			Flavor:               flavor,
			Color:                color,
			WorstBlenderName:     worstBlenderName,
			PlayerName:           playerName,
			Language:             gameLanguage,
			WorstBlenderLanguage: worstBlenderLang,
		},
	}
	storePlayerIDInNormalShow(show, trainerID)
	return true
}

// PutNameRaterShowOnTheAir registra el programa del Inspector de Motes si jugador y mote tienen > 1 carácter
// (PBH: PutNameRaterShowOnTheAir / TryPutNameRaterShowOnTheAir en src/tv.c:1536, 3245).
func (st *TVState) PutNameRaterShowOnTheAir(
	r *rng.RNG,
	dex *pokedex.State,
	mon *entity.Pokemon,
	playerName string,
	trainerID uint32,
	gameLanguage constants.Language,
) bool {
	if st == nil || mon == nil {
		return false
	}
	if len([]rune(playerName)) <= 1 || len([]rune(mon.Box.Nickname)) <= 1 {
		return false
	}
	slot, ok := st.TryReplaceOldTVShowOfKind(constants.TVShowNameRaterShow)
	if !ok {
		return false
	}
	var rnd, rnd2 uint8
	if r != nil {
		rnd = uint8(r.Random() % 3)
		rnd2 = uint8(r.Random() % 2)
	}
	rndSpecies := getRandomDifferentSpeciesSeenByPlayer(r, dex, mon.Box.Species)
	show := &st.Shows[slot]
	*show = TVShow{
		Kind:   constants.TVShowNameRaterShow,
		Active: true,
		NameRaterShow: TVShowNameRaterShow{
			Species:             mon.Box.Species,
			PokemonName:         mon.Box.Nickname,
			TrainerName:         playerName,
			Random:              rnd,
			Random2:             rnd2,
			RandomSpecies:       rndSpecies,
			Language:            gameLanguage,
			PokemonNameLanguage: mon.Box.Language,
		},
	}
	storePlayerIDInNormalShow(show, trainerID)
	return true
}

func getRandomDifferentSpeciesSeenByPlayer(r *rng.RNG, dex *pokedex.State, exclude constants.SpeciesID) constants.SpeciesID {
	if r == nil || dex == nil {
		return exclude
	}
	var seen []constants.SpeciesID
	for sp := constants.SpeciesID(1); sp < constants.NumSpecies && sp < 412; sp++ {
		if sp != exclude && dex.GetSetFlag(constants.NationalDexOrder(sp), constants.FlagGetSeen) {
			seen = append(seen, sp)
		}
	}
	if len(seen) == 0 {
		return exclude
	}
	return seen[int(r.Random())%len(seen)]
}

// PutLilycoveContestLadyShowOnTheAir emite el programa de la Dama de los Concursos en ranura normal (0..4)
// (PBH: PutLilycoveContestLadyShowOnTheAir en src/tv.c:1580).
func (st *TVState) PutLilycoveContestLadyShowOnTheAir(lady *lobby.LilycoveLady, trainerID uint32, gameLanguage constants.Language) bool {
	if st == nil || lady == nil {
		return false
	}
	slot, ok := st.TryReplaceOldTVShowOfKind(constants.TVShowLilycoveContestLady)
	if !ok {
		return false
	}
	info, _ := lobby.GetContestLadyInfo(lady.Contest.Category)
	show := &st.Shows[slot]
	*show = TVShow{
		Kind:   constants.TVShowLilycoveContestLady,
		Active: true,
		ContestLady: TVShowLilycoveContestLady{
			PlayerName:          lady.Contest.PlayerName,
			ContestCategory:     lady.Contest.Category,
			Nickname:            info.MonName,
			PokeblockState:      lobby.GetContestLadyPokeblockState(lady),
			Language:            lady.Contest.Language,
			PokemonNameLanguage: gameLanguage,
		},
	}
	storePlayerIDInNormalShow(show, trainerID)
	return true
}

// --- Entrevistas (PBH: InterviewBefore / InterviewAfter en src/tv.c:1070, 2818) ---

// InterviewBefore prepara la ranura normal para una entrevista de TV (inicializando palabras a ECEmptyWord).
// Devuelve true si la entrevista queda bloqueada (ya existe show activo o sin hueco), igual que gSpecialVar_Result en PBH.
func (st *TVState) InterviewBefore(kind constants.TVShowID) bool {
	if st == nil {
		return true
	}
	if kind == constants.TVShowDummy {
		return true
	}
	slot, ok := st.TryReplaceOldTVShowOfKind(kind)
	if !ok {
		return true
	}
	show := &st.Shows[slot]
	*show = TVShow{Kind: kind, Active: false}
	switch kind {
	case constants.TVShowFanClubLetter:
		lobby.InitializeEasyChatWordArray(show.FanClubLetter.Words[:])
	case constants.TVShowRecentHappenings:
		lobby.InitializeEasyChatWordArray(show.RecentHappenings.Words[:])
	case constants.TVShowPkmnFanClubOpinions:
		lobby.InitializeEasyChatWordArray(show.FanClubOpinions.Words[:])
		lobby.InitializeEasyChatWordArray(show.FanClubOpinions.Words18[:])
	case constants.TVShowBravoTrainerPokemonProfile:
		lobby.InitializeEasyChatWordArray(show.BravoTrainer.Words[:])
	case constants.TVShowBravoTrainerBattleTowerProfile:
		lobby.InitializeEasyChatWordArray(show.BravoTrainerTower.Words[:])
	case constants.TVShowFanClubSpecial:
		lobby.InitializeEasyChatWordArray(show.FanClubSpecial.Words[:])
	}
	return false
}

// InterviewAfter activa el programa preparado en CurTVShowSlot e incrementa GAME_STAT_GOT_INTERVIEWED
// (PBH: InterviewAfter en src/tv.c:1070).
func (st *TVState) InterviewAfter(ws *state.WorldState, playerName string, trainerID uint32, gameLanguage constants.Language) bool {
	if st == nil || st.CurTVShowSlot < 0 || int(st.CurTVShowSlot) >= int(constants.NumNormalTVShowSlots) {
		return false
	}
	show := &st.Shows[st.CurTVShowSlot]
	if show.Kind == constants.TVShowOffAir {
		return false
	}
	show.Active = true
	storePlayerIDInNormalShow(show, trainerID)
	switch show.Kind {
	case constants.TVShowFanClubLetter:
		show.FanClubLetter.PlayerName = playerName
		show.FanClubLetter.Language = gameLanguage
	case constants.TVShowRecentHappenings:
		show.RecentHappenings.Species = constants.SpeciesNone
		show.RecentHappenings.PlayerName = playerName
		show.RecentHappenings.Language = gameLanguage
	case constants.TVShowPkmnFanClubOpinions:
		show.FanClubOpinions.PlayerName = playerName
		show.FanClubOpinions.Language = gameLanguage
	case constants.TVShowBravoTrainerPokemonProfile:
		// Transferir datos preparados desde la ranura staging 24 si existen.
		if st.Shows[LastTVShowIdx].Kind == constants.TVShowBravoTrainerPokemonProfile {
			staged := st.Shows[LastTVShowIdx].BravoTrainer
			staged.Words = show.BravoTrainer.Words
			show.BravoTrainer = staged
			st.Shows[LastTVShowIdx] = TVShow{}
		}
		show.BravoTrainer.PlayerName = playerName
		show.BravoTrainer.Language = gameLanguage
	case constants.TVShowContestLiveUpdates:
		if st.Shows[LastTVShowIdx].Kind == constants.TVShowContestLiveUpdates {
			show.ContestLiveUpdates = st.Shows[LastTVShowIdx].ContestLiveUpdates
			st.Shows[LastTVShowIdx] = TVShow{}
		}
	}
	if ws != nil {
		ws.IncrementGameStat(constants.GameStatGotInterviewed)
	}
	return true
}

// --- Teo y Gabi / Gabby & Ty (PBH: src/tv.c:921-1068) ---

// ResetGabbyAndTy reinicia los datos de entrevistas de Teo y Gabi (Quote = ECEmptyWord).
func (st *TVState) ResetGabbyAndTy() {
	if st == nil {
		return
	}
	st.GabbyAndTy = GabbyAndTyData{
		Quote: constants.ECEmptyWord,
	}
}

// GabbyAndTyBeforeInterview captura métricas de gBattleResults tras combatir contra Teo y Gabi
// (PBH: GabbyAndTyBeforeInterview en src/tv.c:942-983).
func (st *TVState) GabbyAndTyBeforeInterview(ws *state.WorldState, results *bstate.BattleResults) {
	if st == nil || results == nil {
		return
	}
	g := &st.GabbyAndTy
	g.Mon1 = results.PlayerMon1Species
	g.Mon2 = results.PlayerMon2Species
	g.LastMove = results.LastUsedMovePlayer
	if g.BattleNum < 0xFF {
		g.BattleNum++
	}
	g.BattleTookMoreThanOne = results.PlayerMonWasDamaged
	g.PlayerLostAMon = results.PlayerFaintCounter != 0
	g.PlayerUsedHealingItem = results.NumHealingItemsUsed != 0
	g.PlayerThrewABall = false
	for _, c := range results.CatchAttempts {
		if c != 0 {
			g.PlayerThrewABall = true
			break
		}
	}
	g.OnAir = false
	if g.LastMove == constants.MoveNone && ws != nil {
		ws.FlagSet(constants.FlagTempSkipGabbyInterview)
	}
}

// GabbyAndTyAfterInterview archiva las banderas de trivia, pone el programa en emisión e incrementa estadística.
func (st *TVState) GabbyAndTyAfterInterview(ws *state.WorldState, quote constants.ECWord, curMapSec constants.MapSection) {
	if st == nil {
		return
	}
	g := &st.GabbyAndTy
	g.Quote = quote
	g.MapSec = curMapSec
	g.BattleTookMoreThanOne2 = g.BattleTookMoreThanOne
	g.PlayerLostAMon2 = g.PlayerLostAMon
	g.PlayerUsedHealingItem2 = g.PlayerUsedHealingItem
	g.PlayerThrewABall2 = g.PlayerThrewABall
	g.OnAir = true
	if ws != nil {
		ws.IncrementGameStat(constants.GameStatGotInterviewed)
	}
}

// IsGabbyAndTyShowOnTheAir devuelve true si el programa "A la caza de Entrenadores" está en emisión.
func (st *TVState) IsGabbyAndTyShowOnTheAir() bool {
	return st != nil && st.GabbyAndTy.OnAir
}

// GabbyAndTyGetBattleNum devuelve el número de combate mapeado al ciclo 6..8 tras el 5.º combate
// (PBH: GabbyAndTyGetBattleNum en src/tv.c:1010-1017).
func (st *TVState) GabbyAndTyGetBattleNum() uint16 {
	if st == nil {
		return 0
	}
	n := st.GabbyAndTy.BattleNum
	if n > 5 {
		return uint16((n % 3) + 6)
	}
	return uint16(n)
}

// GabbyAndTyGetLastQuote devuelve la cita guardada (o ECEmptyWord) y la consume reiniciándola a ECEmptyWord.
func (st *TVState) GabbyAndTyGetLastQuote() constants.ECWord {
	if st == nil {
		return constants.ECEmptyWord
	}
	q := st.GabbyAndTy.Quote
	st.GabbyAndTy.Quote = constants.ECEmptyWord
	return q
}

// GabbyAndTyGetLastBattleTrivia devuelve la trivia prioritaria (1..4) o 0
// (PBH: GabbyAndTyGetLastBattleTrivia en src/tv.c:1027-1046).
func (st *TVState) GabbyAndTyGetLastBattleTrivia() uint16 {
	if st == nil {
		return 0
	}
	g := &st.GabbyAndTy
	if !g.BattleTookMoreThanOne2 {
		return 1
	}
	if g.PlayerThrewABall2 {
		return 2
	}
	if g.PlayerUsedHealingItem2 {
		return 3
	}
	if g.PlayerLostAMon2 {
		return 4
	}
	return 0
}

// --- FSM de emisión DoTVShow / DoTVShowInSearchOfTrainers (PBH: src/tv.c:4093-6714) ---

// ResetTVShowState reinicia el paso actual de la máquina de estados de TV (PBH: ResetTVShowState).
func (st *TVState) ResetTVShowState() {
	if st != nil {
		st.TVShowState = 0
	}
}

// DoTVShow ejecuta un paso de la FSM de emisión para la ranura slot, produciendo efectos de servidor
// (como StartMassOutbreak o marcar Active=false al terminar) y devolviendo el frame para el cliente.
func (st *TVState) DoTVShow(
	slot uint8,
	snap *catalog.CatalogSnapshot,
	outbreak *encounter.MassOutbreakState,
	r *rng.RNG,
) TVBroadcastFrame {
	if st == nil || int(slot) >= LastTVShowIdx {
		return TVBroadcastFrame{Done: true}
	}
	show := &st.Shows[slot]
	if show.Kind == constants.TVShowOffAir || show.Kind == constants.TVShowDummy {
		show.Active = false
		st.TVShowState = 0
		return TVBroadcastFrame{ShowKind: show.Kind, Done: true}
	}

	curState := st.TVShowState
	frame := TVBroadcastFrame{
		ShowKind: show.Kind,
		State:    curState,
	}

	finish := func(key string) TVBroadcastFrame {
		frame.TextGroupKey = key
		frame.Done = true
		show.Active = false
		st.TVShowState = 0
		return frame
	}

	switch show.Kind {
	case constants.TVShowMassOutbreak:
		// Emisión en 1 paso: activa la aparición masiva en el mundo (outbreakDaysLeft = 2) y finaliza.
		StartMassOutbreak(show, outbreak)
		frame.Var1 = speciesNameOrID(snap, show.MassOutbreak.Species)
		return finish("MassOutbreak")

	case constants.TVShowFanClubLetter:
		frame.Var1 = show.FanClubLetter.PlayerName
		frame.EasyChatWords = show.FanClubLetter.Words[:]
		if curState < 2 {
			st.TVShowState++
			frame.TextGroupKey = fmt.Sprintf("FanClubLetter_%d", curState)
			return frame
		}
		return finish("FanClubLetter_Outro")

	case constants.TVShowRecentHappenings:
		frame.Var1 = show.RecentHappenings.PlayerName
		frame.EasyChatWords = show.RecentHappenings.Words[:]
		if curState < 1 {
			st.TVShowState++
			frame.TextGroupKey = "RecentHappenings_Intro"
			return frame
		}
		return finish("RecentHappenings_Outro")

	case constants.TVShowSecretBaseSecrets:
		frame.Var1 = show.SecretBaseSecrets.PlayerName
		frame.Var2 = show.SecretBaseSecrets.BaseOwnersName
		if curState == 0 {
			// Seleccionar hasta 3 acciones activas en Flags[0..30] (evitando bit 31 SECRET_BASE_UNUSED_FLAG).
			var activeBits []uint8
			for bit := uint8(0); bit < 31; bit++ {
				if (show.SecretBaseSecrets.Flags & (1 << bit)) != 0 {
					activeBits = append(activeBits, bit)
				}
			}
			st.SecretBaseRandActs = [3]uint8{0xFF, 0xFF, 0xFF}
			for i := 0; i < 3 && len(activeBits) > 0; i++ {
				pick := 0
				if r != nil {
					pick = int(r.Random()) % len(activeBits)
				}
				st.SecretBaseRandActs[i] = activeBits[pick]
				activeBits = append(activeBits[:pick], activeBits[pick+1:]...)
			}
			st.TVShowState = 1
			frame.TextGroupKey = "SecretBaseSecrets_Intro"
			return frame
		}
		if curState <= 3 && st.SecretBaseRandActs[curState-1] != 0xFF {
			bit := st.SecretBaseRandActs[curState-1]
			show.SecretBaseSecrets.SavedState = bit
			st.TVShowState++
			frame.TextGroupKey = fmt.Sprintf("SecretBaseSecrets_Act_%d", bit)
			return frame
		}
		return finish("SecretBaseSecrets_Outro")

	case constants.TVShowSmartShopper:
		frame.Var1 = show.SmartShopper.PlayerName
		frame.Var2 = fmt.Sprintf("%d", show.SmartShopper.ItemAmounts[0])
		if curState == 0 {
			if r != nil {
				_ = r.Random() % 4
			}
			st.TVShowState = 1
			frame.TextGroupKey = "SmartShopper_Intro"
			return frame
		}
		return finish("SmartShopper_Outro")

	case constants.TVShowBattleUpdate:
		frame.Var1 = show.BattleUpdate.PlayerName
		frame.Var2 = show.BattleUpdate.LinkOpponentName
		frame.Var3 = speciesNameOrID(snap, show.BattleUpdate.SpeciesPlayer)
		return finish("BattleUpdate")

	case constants.TVShowBattleSeminar:
		frame.Var1 = show.BattleSeminar.PlayerName
		frame.Var2 = speciesNameOrID(snap, show.BattleSeminar.Species)
		frame.Var3 = speciesNameOrID(snap, show.BattleSeminar.FoeSpecies)
		return finish("BattleSeminar")

	case constants.TVShowLottoWinner:
		frame.Var1 = show.LottoWinner.PlayerName
		frame.Var2 = fmt.Sprintf("%d", show.LottoWinner.WhichPrize)
		return finish("LottoWinner")

	default:
		// Resto de programas: transición limpia Intro -> Outro (o directo si 1 paso) marcando Active=false al concluir.
		if curState == 0 {
			st.TVShowState = 1
			frame.TextGroupKey = fmt.Sprintf("TVShow_%d_Intro", show.Kind)
			return frame
		}
		return finish(fmt.Sprintf("TVShow_%d_Outro", show.Kind))
	}
}

// DoTVShowInSearchOfTrainers ejecuta un paso de "A la caza de Entrenadores" (Teo y Gabi)
// apagando OnAir al concluir (PBH: DoTVShowInSearchOfTrainers en src/tv.c:5388-5442).
func (st *TVState) DoTVShowInSearchOfTrainers(snap *catalog.CatalogSnapshot) TVBroadcastFrame {
	if st == nil || !st.GabbyAndTy.OnAir {
		return TVBroadcastFrame{Done: true}
	}
	cur := st.TVShowState
	frame := TVBroadcastFrame{
		State:        cur,
		TextGroupKey: fmt.Sprintf("InSearchOfTrainers_%d", cur),
		Var1:         speciesNameOrID(snap, st.GabbyAndTy.Mon1),
		Var2:         speciesNameOrID(snap, st.GabbyAndTy.Mon2),
	}
	if cur >= 8 {
		st.GabbyAndTy.OnAir = false
		st.TVShowState = 0
		frame.Done = true
		return frame
	}
	st.TVShowState++
	return frame
}

func speciesNameOrID(snap *catalog.CatalogSnapshot, sp constants.SpeciesID) string {
	if snap != nil {
		if info, ok := snap.Species[sp]; ok && info.SpeciesName != "" {
			return info.SpeciesName
		}
	}
	return fmt.Sprintf("SPECIES_%d", sp)
}

// --- Record Mixing de TV Shows y Pokénoticias (PBH: src/tv.c:3401-3890) ---

// ReceiveTVShowsParticipant agrupa los datos de cada participante en la mezcla de programas de TV.
type ReceiveTVShowsParticipant struct {
	Shows     *[constants.TVShowsCount]TVShow
	TrainerID uint32
}

// ReceiveTvShowsData ejecuta la mezcla round-robin de programas inactivos entre 2..4 jugadores,
// compactación, borrado de exceso (dejando al menos 5 huecos en 5..23), desactivación de especies no vistas
// y filtrado post-Liga (PBH: ReceiveTvShowsData en src/tv.c:3401-3728).
func ReceiveTvShowsData(
	participants []ReceiveTVShowsParticipant,
	localIdx int,
	localWS *state.WorldState,
	localDex *pokedex.State,
	snap *catalog.CatalogSnapshot,
) {
	numPlayers := len(participants)
	if numPlayers < 2 || numPlayers > 4 || localIdx < 0 || localIdx >= numPlayers {
		return
	}
	// Trabajar sobre copias para los socios y directamente sobre participants[localIdx].Shows para el local.
	working := make([]*[constants.TVShowsCount]TVShow, numPlayers)
	for i := 0; i < numPlayers; i++ {
		if i == localIdx {
			working[i] = participants[i].Shows
		} else {
			cp := *participants[i].Shows
			working[i] = &cp
		}
	}

	// Round-robin hasta que ningún jugador tenga shows inactivos válidos en 0..23.
	for {
		anyLeft := false
		for i := 0; i < numPlayers; i++ {
			srcSlot := findInactiveShowInArray(working[i])
			if srcSlot < 0 {
				continue
			}
			anyLeft = true
			srcShow := &working[i][srcSlot]
			for j := 0; j < numPlayers-1; j++ {
				partnerIdx := (i + j + 1) % numPlayers
				if tryMixTVShow(srcShow, working[partnerIdx], uint16(participants[partnerIdx].TrainerID)) {
					break
				}
			}
			// En PBH, el show origen se elimina del emisor tanto si se transfirió como si ningún socio pudo aceptarlo.
			DeleteTVShowInArrayByIdx(working[i], srcSlot)
		}
		if !anyLeft {
			break
		}
	}

	localShows := working[localIdx]
	CompactTVShowArray(localShows)
	DeleteExcessMixedShows(localShows)
	CompactTVShowArray(localShows)
	DeactivateShowsWithUnseenSpecies(localShows, localDex, snap)
	DeactivateGameCompleteShowsIfNotUnlocked(localShows, localWS)
}

func findInactiveShowInArray(shows *[constants.TVShowsCount]TVShow) int {
	for i := 0; i < LastTVShowIdx; i++ {
		k := shows[i].Kind
		if k != constants.TVShowOffAir && k <= constants.TVGroupOutbreakEnd && !shows[i].Active {
			return i
		}
	}
	return -1
}

func findFirstEmptyRecordMixInArray(shows *[constants.TVShowsCount]TVShow) int {
	for i := int(constants.NumNormalTVShowSlots); i < LastTVShowIdx; i++ {
		if shows[i].Kind == constants.TVShowOffAir {
			return i
		}
	}
	return -1
}

func tryMixTVShow(src *TVShow, destArr *[constants.TVShowsCount]TVShow, partnerID16 uint16) bool {
	dstSlot := findFirstEmptyRecordMixInArray(destArr)
	if dstSlot < 0 {
		return false
	}
	group := GetTVGroupByShowID(src.Kind)
	switch group {
	case TVGroupNormal:
		if partnerID16 == src.TrainerID {
			return false
		}
		cp := *src
		cp.TrainerID = cp.SrcTrainerID
		cp.SrcTrainerID = partnerID16
		cp.Active = true
		destArr[dstSlot] = cp
		return true

	case TVGroupRecordMix:
		if partnerID16 == src.SrcTrainerID || partnerID16 == src.TrainerID {
			return false
		}
		cp := *src
		cp.SrcTrainerID = cp.SrcTrainerID2
		cp.SrcTrainerID2 = partnerID16
		cp.Active = true
		destArr[dstSlot] = cp
		return true

	case TVGroupOutbreak:
		if partnerID16 == src.TrainerID {
			return false
		}
		cp := *src
		cp.TrainerID = cp.SrcTrainerID
		cp.SrcTrainerID = partnerID16
		cp.MassOutbreak.DaysLeft = 1
		cp.Active = true
		destArr[dstSlot] = cp
		return true

	default:
		return false
	}
}

// DeleteExcessMixedShows garantiza al menos 5 huecos libres en 5..23 borrando los más antiguos desde 5
// (PBH: DeleteExcessMixedShows en src/tv.c:3717).
func DeleteExcessMixedShows(shows *[constants.TVShowsCount]TVShow) {
	if shows == nil {
		return
	}
	empty := 0
	for i := int(constants.NumNormalTVShowSlots); i < LastTVShowIdx; i++ {
		if shows[i].Kind == constants.TVShowOffAir {
			empty++
		}
	}
	for i := int(constants.NumNormalTVShowSlots); i < LastTVShowIdx && empty < int(constants.NumNormalTVShowSlots); i++ {
		if shows[i].Kind != constants.TVShowOffAir {
			shows[i] = TVShow{}
			empty++
		}
	}
}

// DeactivateShowsWithUnseenSpecies desactiva shows cuyos Pokémon aún no fueron vistos en la Pokédex local
// (PBH: DeactivateShowsWithUnseenSpecies en src/tv.c:3566).
func DeactivateShowsWithUnseenSpecies(shows *[constants.TVShowsCount]TVShow, dex *pokedex.State, snap *catalog.CatalogSnapshot) {
	if shows == nil || dex == nil {
		return
	}
	isSeen := func(sp constants.SpeciesID) bool {
		if sp == constants.SpeciesNone {
			return true
		}
		nat := constants.NationalDexOrder(sp)
		if snap != nil {
			if info, ok := snap.Species[sp]; ok && info.NatDexNum != 0 {
				nat = constants.NationalDexOrder(info.NatDexNum)
			}
		}
		return dex.GetSetFlag(nat, constants.FlagGetSeen)
	}
	for i := 0; i < LastTVShowIdx; i++ {
		sh := &shows[i]
		if sh.Kind == constants.TVShowOffAir || !sh.Active {
			continue
		}
		switch sh.Kind {
		case constants.TVShowFanClubLetter:
			if !isSeen(sh.FanClubLetter.Species) {
				sh.Active = false
			}
		case constants.TVShowPkmnFanClubOpinions:
			if !isSeen(sh.FanClubOpinions.Species) {
				sh.Active = false
			}
		case constants.TVShowNameRaterShow:
			if !isSeen(sh.NameRaterShow.Species) || !isSeen(sh.NameRaterShow.RandomSpecies) {
				sh.Active = false
			}
		case constants.TVShowBravoTrainerPokemonProfile:
			if !isSeen(sh.BravoTrainer.Species) {
				sh.Active = false
			}
		case constants.TVShowBravoTrainerBattleTowerProfile:
			if !isSeen(sh.BravoTrainerTower.Species) || !isSeen(sh.BravoTrainerTower.DefeatedSpecies) {
				sh.Active = false
			}
		case constants.TVShowContestLiveUpdates:
			if !isSeen(sh.ContestLiveUpdates.WinningSpecies) || !isSeen(sh.ContestLiveUpdates.LosingSpecies) {
				sh.Active = false
			}
		case constants.TVShowBattleUpdate:
			if !isSeen(sh.BattleUpdate.SpeciesPlayer) || !isSeen(sh.BattleUpdate.SpeciesOpponent) {
				sh.Active = false
			}
		case constants.TVShowPokemonTodayCaught:
			if !isSeen(sh.PokemonToday.Species) {
				sh.Active = false
			}
		case constants.TVShowPokemonTodayFailed:
			if !isSeen(sh.PokemonTodayFailed.Species) || !isSeen(sh.PokemonTodayFailed.Species2) {
				sh.Active = false
			}
		case constants.TVShowFishingAdvice:
			if !isSeen(sh.PokemonAngler.Species) {
				sh.Active = false
			}
		case constants.TVShowWorldOfMasters:
			if !isSeen(sh.WorldOfMasters.Species) || !isSeen(sh.WorldOfMasters.CaughtPoke) {
				sh.Active = false
			}
		case constants.TVShowBreakingNews:
			if !isSeen(sh.BreakingNews.LastOpponentSpecies) || !isSeen(sh.BreakingNews.Poke1Species) {
				sh.Active = false
			}
		case constants.TVShowSecretBaseVisit:
			if !isSeen(sh.SecretBaseVisit.Species) {
				sh.Active = false
			}
		case constants.TVShowBattleSeminar:
			if !isSeen(sh.BattleSeminar.Species) || !isSeen(sh.BattleSeminar.FoeSpecies) {
				sh.Active = false
			}
		case constants.TVShowFrontier:
			if !isSeen(sh.Frontier.Species1) || !isSeen(sh.Frontier.Species2) || !isSeen(sh.Frontier.Species3) || !isSeen(sh.Frontier.Species4) {
				sh.Active = false
			}
		case constants.TVShowMassOutbreak:
			if !isSeen(sh.MassOutbreak.Species) {
				sh.Active = false
			}
		}
	}
}

// DeactivateGameCompleteShowsIfNotUnlocked desactiva Battle Tower Profile y Mass Outbreak si no se pasó la Liga
// (PBH: DeactivateGameCompleteShowsIfNotUnlocked en src/tv.c:3690).
func DeactivateGameCompleteShowsIfNotUnlocked(shows *[constants.TVShowsCount]TVShow, ws *state.WorldState) {
	if shows == nil || (ws != nil && ws.FlagGet(constants.FlagSysGameClear)) {
		return
	}
	for i := 0; i < LastTVShowIdx; i++ {
		if shows[i].Kind == constants.TVShowBravoTrainerBattleTowerProfile || shows[i].Kind == constants.TVShowMassOutbreak {
			shows[i].Active = false
		}
	}
}

// ReceivePokeNewsData mezcla las tablas de Pokénoticias entre los participantes sin duplicados,
// limpia entradas inválidas y desactiva si no se completó la Liga (PBH: ReceivePokeNewsData en src/tv.c:3730).
func ReceivePokeNewsData(allNews []*[constants.PokeNewsCount]PokeNews, localIdx int, localWS *state.WorldState) {
	numPlayers := len(allNews)
	if numPlayers < 2 || localIdx < 0 || localIdx >= numPlayers {
		return
	}
	local := allNews[localIdx]
	hasKind := func(arr *[constants.PokeNewsCount]PokeNews, k constants.PokeNewsType) bool {
		for _, pn := range arr {
			if pn.Kind == k {
				return true
			}
		}
		return false
	}
	for i := 0; i < int(constants.PokeNewsCount); i++ {
		for j := 0; j < numPlayers; j++ {
			if j == localIdx {
				continue
			}
			src := allNews[j][i]
			if src.Kind == constants.PokeNewsNone || src.Kind > constants.PokeNewsBlendmaster {
				continue
			}
			if hasKind(local, src.Kind) {
				continue
			}
			for dst := 0; dst < int(constants.PokeNewsCount); dst++ {
				if local[dst].Kind == constants.PokeNewsNone {
					local[dst] = PokeNews{
						Kind:         src.Kind,
						State:        constants.PokeNewsStateUpcoming,
						DayCountdown: src.DayCountdown,
					}
					break
				}
			}
		}
	}
	// ClearInvalidPokeNews + Compact + ClearPokeNewsIfGameNotComplete.
	gameClear := localWS != nil && localWS.FlagGet(constants.FlagSysGameClear)
	w := 0
	for r := 0; r < int(constants.PokeNewsCount); r++ {
		pn := local[r]
		if pn.Kind == constants.PokeNewsNone || pn.Kind > constants.PokeNewsBlendmaster {
			local[r] = PokeNews{}
			continue
		}
		if !gameClear {
			pn.State = constants.PokeNewsStateInactive
		}
		local[w] = pn
		if w != r {
			local[r] = PokeNews{}
		}
		w++
	}
}

// SanitizeTVShowsForRuby limpia shows incompatibles al mezclar con Rubí/Zafiro (PBH: SanitizeTVShowsForRuby en src/tv.c:3838).
func SanitizeTVShowsForRuby(shows *[constants.TVShowsCount]TVShow) {
	if shows == nil {
		return
	}
	for i := 0; i < LastTVShowIdx; i++ {
		sh := &shows[i]
		switch sh.Kind {
		case constants.TVShowWorldOfMasters:
			if sh.WorldOfMasters.Location >= constants.KantoMapSecStart {
				*sh = TVShow{}
			}
		case constants.TVShowPokemonTodayFailed:
			if sh.PokemonTodayFailed.Location >= constants.KantoMapSecStart {
				*sh = TVShow{}
			}
		case constants.TVShowBravoTrainerBattleTowerProfile:
			jp1 := sh.BravoTrainerTower.PlayerLanguage == constants.LanguageJapanese
			jp2 := sh.BravoTrainerTower.OpponentLanguage == constants.LanguageJapanese
			if jp1 != jp2 {
				*sh = TVShow{}
			}
		}
	}
}
