// PBH Ref: include/record_mixing.h, src/record_mixing.c (orquestación pura de servidor para 2-4 jugadores, sin transporte RFU/Link GBA)
package events

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/economy/bag"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/breeding"
	"github.com/F4nk1/pokemno/backend/internal/mon/pokedex"
	"github.com/F4nk1/pokemno/backend/internal/mon/storage"
	"github.com/F4nk1/pokemno/backend/internal/social/lobby"
	"github.com/F4nk1/pokemno/backend/internal/social/tv"
	"github.com/F4nk1/pokemno/backend/internal/world/secretbase"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

// Tablas exactas de derangements (permutaciones sin puntos fijos) y swaps de cartas de Guardería
// (PBH: src/record_mixing.c:133-168, 597-621).
var (
	playerIdxOrders2 = [2]int{1, 0}

	playerIdxOrders3 = [2][3]int{
		{1, 2, 0},
		{2, 0, 1},
	}

	playerIdxOrders4 = [9][4]int{
		{1, 0, 3, 2},
		{3, 0, 1, 2},
		{2, 0, 3, 1},
		{1, 3, 0, 2},
		{2, 3, 0, 1},
		{3, 2, 0, 1},
		{1, 2, 3, 0},
		{2, 3, 1, 0},
		{3, 2, 1, 0},
	}

	daycareMailSwapIDs3 = [3][2]int{
		{0, 1},
		{1, 2},
		{2, 0},
	}

	daycareMailSwapIDs4 = [3][4]int{
		{0, 1, 2, 3},
		{0, 2, 1, 3},
		{0, 3, 2, 1},
	}
)

// ShufflePlayerIndices devuelve el derangement determinista para 2..4 jugadores basado en el TrainerID del host (jugador 0)
// (PBH: ShufflePlayerIndices en src/record_mixing.c:597-621).
func ShufflePlayerIndices(playerCount int, hostTrainerID uint32) []int {
	switch playerCount {
	case 2:
		out := make([]int, 2)
		copy(out, playerIdxOrders2[:])
		return out
	case 3:
		out := make([]int, 3)
		copy(out, playerIdxOrders3[hostTrainerID%2][:])
		return out
	case 4:
		out := make([]int, 4)
		copy(out, playerIdxOrders4[hostTrainerID%9][:])
		return out
	default:
		return nil
	}
}

// ApprenticeRecord modela un Aprendiz de Torre Batalla almacenado para Record Mixing
// (PBH: struct PlayersApprentice / Apprentice en include/global.h).
type ApprenticeRecord struct {
	PlayerName string
	PlayerID   uint32
	Number     uint8
	Species    [3]constants.SpeciesID
	Language   constants.Language
}

// ApprenticeSaveState modela los 4 slots de aprendices (0 = propio, 1..3 = mezclados) y el puntero circular SaveID.
type ApprenticeSaveState struct {
	Apprentices [constants.ApprenticeCount]ApprenticeRecord
	SaveID      uint8 // 0..2 sobre los 3 slots mezclados [1..3]
}

// RankingHallRecord1P modela un registro 1P de la Sala de Clasificación del Frente de Batalla.
type RankingHallRecord1P struct {
	TrainerID uint32
	WinStreak uint16
	Name      string
	Language  constants.Language
}

// RankingHallRecord2P modela un registro 2P (Multi Link) de la Sala de Clasificación.
type RankingHallRecord2P struct {
	TrainerID1 uint32
	TrainerID2 uint32
	WinStreak  uint16
	Name1      string
	Name2      string
	Language   constants.Language
}

// RankingHallSaveState almacena los top-3 récords de las 9 instalaciones × 2 modos de nivel (Lv50, Abierto)
// y los top-3 récords 2P × 2 modos de nivel (PBH: SaveBlock2.hallRecords1P / hallRecords2P).
type RankingHallSaveState struct {
	OnePlayer [constants.HallFacilitiesCount][2][constants.HallRecordsCount]RankingHallRecord1P
	TwoPlayer [2][constants.HallRecordsCount]RankingHallRecord2P
}

// PlayerHallRecordsPacket empaqueta los mejores récords actuales de un jugador para Record Mixing.
type PlayerHallRecordsPacket struct {
	OnePlayer [constants.HallFacilitiesCount][2]RankingHallRecord1P
	TwoPlayer [2]RankingHallRecord2P
}

// PlayerRecordEmerald representa la instantánea de intercambio de un participante (PBH: struct PlayerRecordEmerald).
type PlayerRecordEmerald struct {
	SecretBases [secretbase.SecretBasesCount]secretbase.SecretBase
	TVShows     [constants.TVShowsCount]tv.TVShow
	PokeNews    [constants.PokeNewsCount]tv.PokeNews
	OldMan      lobby.OldMan
	Trends      [constants.SavedTrendsCount]DewfordTrend
	DaycareMail breeding.RecordMixingDaycareMail
	GiftItem    constants.Item
	Lilycove    lobby.LilycoveLady
	Apprentices [2]ApprenticeRecord
	HallRecords PlayerHallRecordsPacket
}

// RecordMixParticipant reúne las referencias mutables de cada jugador (2..4) en una sesión de mezcla en servidor.
type RecordMixParticipant struct {
	PlayerName    string
	TrainerID     uint32
	GameVersion   constants.GameVersion
	GameLanguage  constants.Language
	Profile       state.PlayerProfilePort
	World         *state.WorldState
	Pokedex       *pokedex.State
	Party         *storage.Party
	Bag           *bag.Bag
	BagCtx        bag.BagContext
	SecretBases   *secretbase.SecretBaseManager
	TV            *tv.TVState
	OldMan        *lobby.OldMan
	Trends        *DewfordTrendState
	Daycare       *breeding.DayCare
	Gift          *RecordMixingGift
	Lilycove      *lobby.LilycoveLady
	Apprentices   *ApprenticeSaveState
	RankingHall   *RankingHallSaveState
	OwnHallPacket PlayerHallRecordsPacket
	RNG           *rng.RNG
}

// PrepareExchangePacket construye la instantánea PlayerRecordEmerald para un participante
// (PBH: PrepareExchangePacket en src/record_mixing.c:207-237).
// Solo el host (playerIdx == 0) consume y emite GiftItem vía RecordMixingGift.Redeem().
func PrepareExchangePacket(p *RecordMixParticipant, playerIdx int) PlayerRecordEmerald {
	var rec PlayerRecordEmerald
	if p == nil {
		return rec
	}
	if p.SecretBases != nil {
		if p.Party != nil {
			p.SecretBases.SetPlayerSecretBaseParty(p.Party.Mons[:p.Party.Count])
		}
		rec.SecretBases = p.SecretBases.Bases
	}
	if p.TV != nil {
		p.TV.DeactivateAllNormalTVShows()
		rec.TVShows = p.TV.Shows
		rec.PokeNews = p.TV.PokeNews
	}
	if p.OldMan != nil {
		rec.OldMan = *p.OldMan
	}
	if p.Trends != nil {
		rec.Trends = p.Trends.Trends
	}
	if p.Daycare != nil {
		breeding.InitDaycareMailRecordMixing(p.Daycare, &rec.DaycareMail)
	}
	if playerIdx == 0 && p.Gift != nil {
		rec.GiftItem = p.Gift.Redeem()
	}
	if p.Lilycove != nil {
		rec.Lilycove = *p.Lilycove
	}
	if p.Apprentices != nil {
		rec.Apprentices = PackSavedApprentices(p.Apprentices, p.TrainerID, p.RNG)
	}
	rec.HallRecords = p.OwnHallPacket
	return rec
}

// CalculateDaycareMailRandSum suma en uint8 (wrap) una huella determinista del buffer TVShows del jugador 0
// antes de que ReceiveTvShowsData lo mute (PBH: CalculateDaycareMailRandSum en src/record_mixing.c:730-738).
func CalculateDaycareMailRandSum(hostShows *[constants.TVShowsCount]tv.TVShow) uint8 {
	if hostShows == nil {
		return 0
	}
	var sum uint8
	for i := 0; i < len(hostShows); i++ {
		sh := &hostShows[i]
		sum += uint8(sh.Kind)
		if sh.Active {
			sum++
		}
		sum += uint8(sh.TrainerID & 0xFF)
		sum += uint8(sh.TrainerID >> 8)
		sum += uint8(sh.SrcTrainerID & 0xFF)
		sum += uint8(sh.SrcTrainerID >> 8)
	}
	return sum
}

// MixRecords ejecuta el pipeline determinista completo de Record Mixing Emerald para 2..4 jugadores
// respetando el orden exacto de ReceiveExchangePacket en src/record_mixing.c:239-271.
func MixRecords(participants []*RecordMixParticipant, snap *catalog.CatalogSnapshot) bool {
	n := len(participants)
	if n < 2 || n > 4 {
		return false
	}

	// Fase 0: Preparar instantáneas (solo jugador 0 consume su RecordMixingGift).
	records := make([]PlayerRecordEmerald, n)
	for i := 0; i < n; i++ {
		records[i] = PrepareExchangePacket(participants[i], i)
	}

	// Paso 1: Semilla determinista para Daycare Mail desde los TVShows originales del host (jugador 0).
	daycareRandSum := CalculateDaycareMailRandSum(&records[0].TVShows)
	hostTrainerID := participants[0].TrainerID
	mixIndices := ShufflePlayerIndices(n, hostTrainerID)

	// Paso 2: Secret Bases (rotación de socios (i+1, i+2, i+3) mod n, solo si FlagReceivedSecretPower).
	for i := 0; i < n; i++ {
		p := participants[i]
		if p.SecretBases == nil {
			continue
		}
		var friends [3]secretbase.SecretBaseRecordMixer
		for f := 0; f < n-1 && f < 3; f++ {
			partnerIdx := (i + f + 1) % n
			friends[f] = secretbase.SecretBaseRecordMixer{
				SecretBases: records[partnerIdx].SecretBases,
				Version:     participants[partnerIdx].GameVersion,
				Language:    participants[partnerIdx].GameLanguage,
			}
		}
		p.SecretBases.ReceiveSecretBasesData(p.World, p.Profile, p.GameLanguage, friends)
	}

	// Paso 3: TV Shows (cada jugador mezcla contra las instantáneas originales de los socios).
	for i := 0; i < n; i++ {
		p := participants[i]
		if p.TV == nil {
			continue
		}
		tvParts := make([]tv.ReceiveTVShowsParticipant, n)
		for k := 0; k < n; k++ {
			if k == i {
				tvParts[k] = tv.ReceiveTVShowsParticipant{Shows: &p.TV.Shows, TrainerID: p.TrainerID}
			} else {
				cp := records[k].TVShows
				tvParts[k] = tv.ReceiveTVShowsParticipant{Shows: &cp, TrainerID: participants[k].TrainerID}
			}
		}
		tv.ReceiveTvShowsData(tvParts, i, p.World, p.Pokedex, snap)
	}

	// Paso 4: Pokénoticias.
	for i := 0; i < n; i++ {
		p := participants[i]
		if p.TV == nil {
			continue
		}
		allNews := make([]*[constants.PokeNewsCount]tv.PokeNews, n)
		for k := 0; k < n; k++ {
			if k == i {
				allNews[k] = &p.TV.PokeNews
			} else {
				cp := records[k].PokeNews
				allNews[k] = &cp
			}
		}
		tv.ReceivePokeNewsData(allNews, i, p.World)
	}

	// Paso 5: Mauville Old Man (derangement + sanitizador + ResetMauvilleOldManFlag).
	for i := 0; i < n; i++ {
		p := participants[i]
		if p.OldMan == nil {
			continue
		}
		partnerIdx := mixIndices[i]
		received := records[partnerIdx].OldMan
		lobby.SanitizeReceivedEmeraldOldMan(&received, participants[partnerIdx].GameVersion, participants[partnerIdx].GameLanguage)
		*p.OldMan = received
		lobby.ResetMauvilleOldManFlag(p.OldMan)
	}

	// Paso 6: Dewford Trends (resultado idéntico SortModeFull top-5 para todos los participantes).
	allTrends := make([][constants.SavedTrendsCount]DewfordTrend, n)
	for i := 0; i < n; i++ {
		allTrends[i] = records[i].Trends
	}
	mergedTrends := ReceiveDewfordTrendData(allTrends)
	for i := 0; i < n; i++ {
		if participants[i].Trends != nil {
			participants[i].Trends.Trends = mergedTrends
		}
	}

	// Paso 7: Intercambio determinista de cartas de Guardería (LocalRandomSeed(hostTrainerID) + daycareRandSum % 3).
	mixDaycareMail(participants, records, hostTrainerID, daycareRandSum)

	// Paso 8: Distribución de RecordMixingGift desde el host (jugador 0) hacia jugadores 1..n-1.
	hostGift := records[0].GiftItem
	for i := 1; i < n; i++ {
		receiveGiftItem(participants[i], hostGift)
	}

	// Paso 9: Lilycove Lady (derangement + respaldo QuizLady + Reset + QuizLadyClearQuestionForRecordMix).
	for i := 0; i < n; i++ {
		p := participants[i]
		if p.Lilycove == nil {
			continue
		}
		var backupQuiz *lobby.LilycoveLady
		if lobby.GetLilycoveLadyID(p.Lilycove) == constants.LilycoveLadyQuiz {
			cp := *p.Lilycove
			backupQuiz = &cp
		}
		partnerIdx := mixIndices[i]
		*p.Lilycove = records[partnerIdx].Lilycove
		lobby.ResetLilycoveLadyForRecordMix(p.Lilycove, p.RNG)
		if backupQuiz != nil {
			lobby.QuizLadyClearQuestionForRecordMix(p.Lilycove, backupQuiz, p.RNG)
		}
	}

	// Paso 10: Apprentices (derangement -> buffer circular en slots 1..3).
	for i := 0; i < n; i++ {
		p := participants[i]
		if p.Apprentices == nil {
			continue
		}
		partnerIdx := mixIndices[i]
		ReceiveApprenticeData(p.Apprentices, records[partnerIdx].Apprentices)
	}

	// Paso 11: Ranking Hall Records 1P y 2P (top 3 estrictamente positivos).
	for i := 0; i < n; i++ {
		p := participants[i]
		if p.RankingHall == nil {
			continue
		}
		var partnerPackets []PlayerHallRecordsPacket
		for k := 0; k < n; k++ {
			if k != i {
				partnerPackets = append(partnerPackets, records[k].HallRecords)
			}
		}
		ReceiveRankingHallRecords(p.RankingHall, partnerPackets)
	}

	// Paso 12: Activar FLAG_SYS_MIX_RECORD en todos los participantes.
	for i := 0; i < n; i++ {
		if participants[i].World != nil {
			participants[i].World.FlagSet(constants.FlagSysMixRecord)
		}
	}

	return true
}

// mixDaycareMail replica ReceiveDaycareMailData (PBH: src/record_mixing.c:744-942).
func mixDaycareMail(participants []*RecordMixParticipant, records []PlayerRecordEmerald, hostTrainerID uint32, randSum uint8) {
	localRng := rng.LocalRandomSeed(hostTrainerID)
	type eligiblePlayer struct {
		playerIdx int
		slot      int
	}
	var eligible []eligiblePlayer
	for i := range records {
		dm := &records[i].DaycareMail
		can0 := dm.NumDaycareMons >= 1 && !dm.CantHoldItem[0]
		can1 := dm.NumDaycareMons >= 2 && !dm.CantHoldItem[1]
		if !can0 && !can1 {
			continue
		}
		chosenSlot := 0
		if can0 && !can1 {
			chosenSlot = 0
		} else if !can0 && can1 {
			chosenSlot = 1
		} else {
			hasMail0 := dm.Mail[0].Message.ItemID != constants.ItemNone
			hasMail1 := dm.Mail[1].Message.ItemID != constants.ItemNone
			if hasMail0 && !hasMail1 {
				chosenSlot = 0
			} else if !hasMail0 && hasMail1 {
				chosenSlot = 1
			} else {
				chosenSlot = int(localRng.LocalRandom32() % 2)
			}
		}
		eligible = append(eligible, eligiblePlayer{playerIdx: i, slot: chosenSlot})
	}

	swapTwo := func(a, b eligiblePlayer) {
		ma := &records[a.playerIdx].DaycareMail.Mail[a.slot]
		mb := &records[b.playerIdx].DaycareMail.Mail[b.slot]
		*ma, *mb = *mb, *ma
	}

	switch len(eligible) {
	case 2:
		swapTwo(eligible[0], eligible[1])
	case 3:
		t := daycareMailSwapIDs3[randSum%3]
		swapTwo(eligible[t[0]], eligible[t[1]])
	case 4:
		t := daycareMailSwapIDs4[randSum%3]
		swapTwo(eligible[t[0]], eligible[t[1]])
		swapTwo(eligible[t[2]], eligible[t[3]])
	}

	for i, p := range participants {
		if p.Daycare != nil {
			p.Daycare.Mons[0].Mail = records[i].DaycareMail.Mail[0]
			p.Daycare.Mons[1].Mail = records[i].DaycareMail.Mail[1]
		}
	}
}

// receiveGiftItem entrega el objeto clave propagado por el host (p. ej. Ticket Eón) si no lo posee en Mochila/PC
// (PBH: ReceiveGiftItem en src/record_mixing.c:945-961).
func receiveGiftItem(p *RecordMixParticipant, giftItem constants.Item) {
	if p == nil || p.World == nil {
		return
	}
	p.World.VarSet(constants.VarTempRecordMixGiftItem, uint16(constants.ItemNone))
	if giftItem == constants.ItemNone || p.Bag == nil {
		return
	}
	if p.BagCtx.Snap != nil {
		if info, ok := p.BagCtx.Snap.Items[giftItem]; ok && info.Pocket != constants.PocketKeyItems {
			return
		}
	}
	if p.Bag.CheckHasItem(giftItem, 1, p.BagCtx) || p.Bag.CheckPCHasItem(giftItem, 1) {
		return
	}
	if p.Bag.AddItem(giftItem, 1, p.BagCtx) {
		p.World.VarSet(constants.VarTempRecordMixGiftItem, uint16(giftItem))
		if giftItem == constants.ItemEonTicket {
			p.World.FlagSet(constants.FlagEnableShipSouthernIsland)
		}
	}
}

// PackSavedApprentices empaqueta los 2 aprendices a compartir: [0]=propio, [1]=mezclado preferido
// (PBH: GetSavedApprentices en src/record_mixing.c:1038-1085).
func PackSavedApprentices(st *ApprenticeSaveState, playerTrainerID uint32, r *rng.RNG) [2]ApprenticeRecord {
	var out [2]ApprenticeRecord
	if st == nil {
		return out
	}
	out[0] = st.Apprentices[0]

	// Evaluar 2 ranuras mezcladas empezando en saveId (respetando el bucle i=0..1 de PBH).
	var nonPlayer []int
	var ownOld []int
	for i := 0; i < 2; i++ {
		slot := int((st.SaveID+uint8(i))%3) + 1
		rec := st.Apprentices[slot]
		if rec.PlayerName == "" {
			continue
		}
		if rec.PlayerID != playerTrainerID {
			nonPlayer = append(nonPlayer, slot)
		} else {
			ownOld = append(ownOld, slot)
		}
	}
	candidates := nonPlayer
	if len(candidates) == 0 {
		candidates = ownOld
	}
	if len(candidates) == 1 {
		out[1] = st.Apprentices[candidates[0]]
	} else if len(candidates) >= 2 {
		if r == nil || r.Random2() > 0x3333 {
			out[1] = st.Apprentices[candidates[0]]
		} else {
			out[1] = st.Apprentices[candidates[1]]
		}
	}
	return out
}

// ReceiveApprenticeData inserta hasta 2 aprendices nuevos en los slots circulares [1..3]
// (PBH: ReceiveApprenticeData en src/record_mixing.c:1145-1179).
func ReceiveApprenticeData(st *ApprenticeSaveState, incoming [2]ApprenticeRecord) {
	if st == nil {
		return
	}
	isAlreadySaved := func(cand ApprenticeRecord) bool {
		for i := 0; i < constants.ApprenticeCount; i++ {
			if st.Apprentices[i].PlayerName != "" &&
				st.Apprentices[i].PlayerID == cand.PlayerID &&
				st.Apprentices[i].Number == cand.Number {
				return true
			}
		}
		return false
	}

	var fresh []ApprenticeRecord
	for _, rec := range incoming {
		if rec.PlayerName != "" && !isAlreadySaved(rec) {
			fresh = append(fresh, rec)
		}
	}
	switch len(fresh) {
	case 1:
		st.Apprentices[int(st.SaveID%3)+1] = fresh[0]
		st.SaveID = (st.SaveID + 1) % 3
	case 2:
		st.Apprentices[int((1+st.SaveID)%3)+1] = fresh[0]
		st.Apprentices[int((0+st.SaveID)%3)+1] = fresh[1]
		st.SaveID = (st.SaveID + 2) % 3
	}
}

// ReceiveRankingHallRecords fusiona los récords 1P y 2P de hasta 3 socios conservando los 3 mejores estrictamente positivos
// (PBH: ReceiveRankingHallRecords en src/record_mixing.c:1181-1345).
func ReceiveRankingHallRecords(hall *RankingHallSaveState, partners []PlayerHallRecordsPacket) {
	if hall == nil || len(partners) == 0 {
		return
	}
	// 1P: 9 instalaciones × 2 modos de nivel.
	for fac := 0; fac < constants.HallFacilitiesCount; fac++ {
		for lvl := 0; lvl < 2; lvl++ {
			var temp [6]RankingHallRecord1P
			copy(temp[:3], hall.OnePlayer[fac][lvl][:])
			for k := 0; k < len(partners) && k < 3; k++ {
				cand := partners[k].OnePlayer[fac][lvl]
				if cand.WinStreak == 0 {
					continue
				}
				repeated := false
				for j := 0; j < 3; j++ {
					if temp[j].WinStreak > 0 && temp[j].TrainerID == cand.TrainerID {
						repeated = true
						if cand.WinStreak > temp[j].WinStreak {
							temp[j] = cand
						}
					}
				}
				if !repeated {
					temp[k+3] = cand
				}
			}
			hall.OnePlayer[fac][lvl] = pickTop3Hall1P(temp)
		}
	}

	// 2P: 2 modos de nivel.
	for lvl := 0; lvl < 2; lvl++ {
		var temp [6]RankingHallRecord2P
		copy(temp[:3], hall.TwoPlayer[lvl][:])
		for k := 0; k < len(partners) && k < 3; k++ {
			cand := partners[k].TwoPlayer[lvl]
			if cand.WinStreak == 0 {
				continue
			}
			repeated := false
			for j := 0; j < 3; j++ {
				if temp[j].WinStreak > 0 && temp[j].TrainerID1 == cand.TrainerID1 && temp[j].TrainerID2 == cand.TrainerID2 {
					repeated = true
					if cand.WinStreak > temp[j].WinStreak {
						temp[j] = cand
					}
				}
			}
			if !repeated {
				temp[k+3] = cand
			}
		}
		hall.TwoPlayer[lvl] = pickTop3Hall2P(temp)
	}
}

func pickTop3Hall1P(temp [6]RankingHallRecord1P) [constants.HallRecordsCount]RankingHallRecord1P {
	var out [constants.HallRecordsCount]RankingHallRecord1P
	var used [6]bool
	for dst := 0; dst < constants.HallRecordsCount; dst++ {
		bestIdx := -1
		bestVal := uint16(0)
		for i := 0; i < 6; i++ {
			if !used[i] && temp[i].WinStreak > bestVal {
				bestVal = temp[i].WinStreak
				bestIdx = i
			}
		}
		if bestIdx < 0 {
			break
		}
		used[bestIdx] = true
		out[dst] = temp[bestIdx]
	}
	return out
}

func pickTop3Hall2P(temp [6]RankingHallRecord2P) [constants.HallRecordsCount]RankingHallRecord2P {
	var out [constants.HallRecordsCount]RankingHallRecord2P
	var used [6]bool
	for dst := 0; dst < constants.HallRecordsCount; dst++ {
		bestIdx := -1
		bestVal := uint16(0)
		for i := 0; i < 6; i++ {
			if !used[i] && temp[i].WinStreak > bestVal {
				bestVal = temp[i].WinStreak
				bestIdx = i
			}
		}
		if bestIdx < 0 {
			break
		}
		used[bestIdx] = true
		out[dst] = temp[bestIdx]
	}
	return out
}
