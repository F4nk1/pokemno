// PBH Ref: include/mystery_gift.h, src/mystery_gift.c, include/global.h:813-825, 969-1024,
//
//	src/mystery_event_script.c:100-169 (rescate de RecordMixingGift)
package events

import (
	"bytes"
	"encoding/binary"

	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/mathutil"
	"github.com/F4nk1/pokemno/backend/internal/social/lobby"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

// Constantes de validación de datos link de Regalo Misterioso (PBH: src/mystery_gift.c:405-445).
const (
	GameDataValidVar       uint32 = 0x101
	GameDataValidGiftType1 uint16 = 1 << 2
	GameDataValidGiftType2 uint32 = 1 << 9
	GameDataValidGiftMask2 uint32 = (1 << 9) | 0x180 // 0x380

	// Códigos de retorno de MysteryGiftCheckStamps (PBH: src/mystery_gift.c:493-511).
	StampCheckFull      uint8 = 1
	StampCheckNew       uint8 = 2
	StampCheckDuplicate uint8 = 3
	StampCheckLastSlot  uint8 = 4
)

// sReceivedGiftFlags[20]: flags de los 20 eventos de Tarjeta Misteriosa (offset 1000..1019)
// (PBH: sReceivedGiftFlags en src/mystery_gift.c:280-303).
var receivedGiftFlags = [20]constants.FlagID{
	constants.FlagReceivedAuroraTicket,
	constants.FlagReceivedMysticTicket,
	constants.FlagReceivedOldSeaMap,
	constants.FlagWonderCardUnused1,
	constants.FlagWonderCardUnused2,
	constants.FlagWonderCardUnused3,
	constants.FlagWonderCardUnused4,
	constants.FlagWonderCardUnused5,
	constants.FlagWonderCardUnused6,
	constants.FlagWonderCardUnused7,
	constants.FlagWonderCardUnused8,
	constants.FlagWonderCardUnused9,
	constants.FlagWonderCardUnused10,
	constants.FlagWonderCardUnused11,
	constants.FlagWonderCardUnused12,
	constants.FlagWonderCardUnused13,
	constants.FlagWonderCardUnused14,
	constants.FlagWonderCardUnused15,
	constants.FlagWonderCardUnused16,
	constants.FlagWonderCardUnused17,
}

// WonderNewsMetadata rastrea el estado de recompensas de bayas de Noticias Misteriosas
// (PBH: struct WonderNewsMetadata en include/global.h:969-976).
type WonderNewsMetadata struct {
	NewsType          uint8 // 0..3 (WonderNews*)
	SentRewardCounter uint8 // 0..4
	RewardCounter     uint8 // 0..5
	Berry             uint8 // ID de baya 1-based (0 = ninguna)
}

// WonderNews almacena una Noticia Misteriosa (PBH: struct WonderNews en include/global.h:978-985, 444 bytes en GBA).
type WonderNews struct {
	ID       uint16
	SendType constants.MysteryGiftSendType
	BGType   uint8
	Title    [constants.WonderNewsTextLength]byte
	Body     [constants.WonderNewsBodyTextLines][constants.WonderNewsTextLength]byte
}

// MarshalGBABytes serializa WonderNews en el layout binario exacto de 444 bytes de GBA para CalcCRC16WithTable.
func (n *WonderNews) MarshalGBABytes() []byte {
	buf := make([]byte, 0, 444)
	var hdr [4]byte
	binary.LittleEndian.PutUint16(hdr[0:2], n.ID)
	hdr[2] = byte(n.SendType)
	hdr[3] = n.BGType
	buf = append(buf, hdr[:]...)
	buf = append(buf, n.Title[:]...)
	for i := 0; i < constants.WonderNewsBodyTextLines; i++ {
		buf = append(buf, n.Body[i][:]...)
	}
	return buf
}

// WonderCard almacena una Tarjeta Misteriosa (PBH: struct WonderCard en include/global.h:987-1002, 332 bytes en GBA).
type WonderCard struct {
	FlagID      uint16
	IconSpecies constants.SpeciesID
	IDNumber    uint32
	Type        constants.WonderCardType
	BGType      uint8
	SendType    constants.MysteryGiftSendType
	MaxStamps   uint8
	Title       [constants.WonderCardTextLength]byte
	Subtitle    [constants.WonderCardTextLength]byte
	Body        [constants.WonderCardBodyTextLines][constants.WonderCardTextLength]byte
	FooterLine1 [constants.WonderCardTextLength]byte
	FooterLine2 [constants.WonderCardTextLength]byte
}

// MarshalGBABytes serializa WonderCard en el layout binario exacto de 332 bytes (con bitfield y padding GBA) para CalcCRC16WithTable.
func (c *WonderCard) MarshalGBABytes() []byte {
	buf := make([]byte, 0, 332)
	var hdr [10]byte
	binary.LittleEndian.PutUint16(hdr[0:2], c.FlagID)
	binary.LittleEndian.PutUint16(hdr[2:4], uint16(c.IconSpecies))
	binary.LittleEndian.PutUint32(hdr[4:8], c.IDNumber)
	// bitfield: type:2 | bgType:4 << 2 | sendType:2 << 6
	hdr[8] = (byte(c.Type) & 0x03) | ((c.BGType & 0x0F) << 2) | ((byte(c.SendType) & 0x03) << 6)
	hdr[9] = c.MaxStamps
	buf = append(buf, hdr[:]...)
	buf = append(buf, c.Title[:]...)
	buf = append(buf, c.Subtitle[:]...)
	for i := 0; i < constants.WonderCardBodyTextLines; i++ {
		buf = append(buf, c.Body[i][:]...)
	}
	buf = append(buf, c.FooterLine1[:]...)
	buf = append(buf, c.FooterLine2[:]...)
	buf = append(buf, 0, 0) // u8 padding[2] al final de struct WonderCard en GBA
	return buf
}

// WonderCardMetadata almacena estadísticas y sellos de la Tarjeta Misteriosa
// (PBH: struct WonderCardMetadata en include/global.h:1004-1011).
type WonderCardMetadata struct {
	BattlesWon  uint16
	BattlesLost uint16
	NumTrades   uint16
	IconSpecies constants.SpeciesID
	StampData   [2][constants.MaxStampCardStamps]uint16 // [0]=species, [1]=id
}

// MysteryGiftLinkGameData modela el paquete de validación link de Regalo Misterioso
// (PBH: struct MysteryGiftLinkGameData en include/mystery_gift.h:6-24).
type MysteryGiftLinkGameData struct {
	ValidationVar            uint32
	ValidationFlag1          uint16
	ValidationFlag2          uint32
	ValidationGiftType1      uint16
	ValidationGiftType2      uint32
	FlagID                   uint16
	QuestionnaireWords       [constants.NumQuestionnaireWords]constants.ECWord
	CardMetadata             WonderCardMetadata
	MaxStamps                uint8
	PlayerName               string
	PlayerTrainerID          uint32
	EasyChatProfile          [constants.EasyChatBattleWordsCount]constants.ECWord
	RomHeaderGameCode        [4]byte
	RomHeaderSoftwareVersion uint8
}

// MysteryGiftSave encapsula SaveBlock1.mysteryGift y el flag de sesión StatsEnabled (PBH: struct MysteryGiftSave).
type MysteryGiftSave struct {
	NewsCRC            uint32
	News               WonderNews
	CardCRC            uint32
	Card               WonderCard
	CardMetadataCRC    uint32
	CardMetadata       WonderCardMetadata
	QuestionnaireWords [constants.NumQuestionnaireWords]constants.ECWord
	NewsMetadata       WonderNewsMetadata
	TrainerIDs         [2][5]uint32 // [0]: últimos 5 rivales de combate, [1]: últimos 5 socios de intercambio

	// Estado de sesión (PBH: static bool32 sStatsEnabled en src/mystery_gift.c:525).
	StatsEnabled bool
}

// ClearMysteryGift limpia por completo el estado de Regalo Misterioso e inicializa el cuestionario a ECEmptyWord
// (PBH: ClearMysteryGift en src/mystery_gift.c:31-38).
func (mg *MysteryGiftSave) ClearMysteryGift(ws *state.WorldState) {
	if mg == nil {
		return
	}
	*mg = MysteryGiftSave{}
	mg.WonderNewsReset(ws)
	lobby.InitializeEasyChatWordArray(mg.QuestionnaireWords[:])
}

// --- Wonder News (CRC-16 y persistencia, PBH: src/mystery_gift.c:84-169) ---

// ValidateWonderNews comprueba que la noticia tenga ID != 0.
func ValidateWonderNews(news *WonderNews) bool {
	return news != nil && news.ID != 0
}

// SaveWonderNews valida, guarda y firma news con CalcCRC16WithTable.
func (mg *MysteryGiftSave) SaveWonderNews(news *WonderNews) bool {
	if mg == nil || !ValidateWonderNews(news) {
		return false
	}
	mg.ClearSavedWonderNewsAndRelated()
	mg.News = *news
	mg.NewsCRC = uint32(mathutil.CalcCRC16WithTable(mg.News.MarshalGBABytes()))
	return true
}

// ValidateSavedWonderNews verifica CRC-16 y validez de la noticia guardada.
func (mg *MysteryGiftSave) ValidateSavedWonderNews() bool {
	if mg == nil || !ValidateWonderNews(&mg.News) {
		return false
	}
	return uint32(mathutil.CalcCRC16WithTable(mg.News.MarshalGBABytes())) == mg.NewsCRC
}

// IsSendingSavedWonderNewsAllowed indica si la noticia guardada puede compartirse.
func (mg *MysteryGiftSave) IsSendingSavedWonderNewsAllowed() bool {
	return mg != nil && mg.News.SendType != constants.SendTypeDisallowed
}

// IsWonderNewsSameAsSaved compara byte a byte la noticia recibida contra la guardada válida.
func (mg *MysteryGiftSave) IsWonderNewsSameAsSaved(other *WonderNews) bool {
	if mg == nil || other == nil || !mg.ValidateSavedWonderNews() {
		return false
	}
	return bytes.Equal(mg.News.MarshalGBABytes(), other.MarshalGBABytes())
}

// ClearSavedWonderNewsAndRelated borra la noticia y su CRC.
func (mg *MysteryGiftSave) ClearSavedWonderNewsAndRelated() {
	if mg == nil {
		return
	}
	mg.News = WonderNews{}
	mg.NewsCRC = 0
}

// --- Wonder Card (CRC-16, 20 flags, sellos y estadísticas, PBH: src/mystery_gift.c:171-752) ---

// ValidateWonderCard valida los campos de una Tarjeta Misteriosa (PBH: ValidateWonderCard en src/mystery_gift.c:171).
func ValidateWonderCard(card *WonderCard) bool {
	if card == nil || card.FlagID == 0 {
		return false
	}
	if card.Type >= constants.CardTypeCount {
		return false
	}
	if card.SendType > constants.SendTypeAllowedAlways {
		return false
	}
	if card.BGType >= constants.NumWonderBGs {
		return false
	}
	if card.MaxStamps > constants.MaxStampCardStamps {
		return false
	}
	return true
}

// ClearSavedWonderCardAndRelated borra tarjeta, metadatos, trainerIDs, flags/vars de Mystery Gift y RamScript
// (PBH: ClearSavedWonderCardAndRelated en src/mystery_gift.c:197-225).
func (mg *MysteryGiftSave) ClearSavedWonderCardAndRelated(ws *state.WorldState, clearRamScript func()) {
	if mg == nil {
		return
	}
	mg.Card = WonderCard{}
	mg.CardCRC = 0
	mg.CardMetadata = WonderCardMetadata{}
	mg.CardMetadataCRC = 0
	mg.TrainerIDs = [2][5]uint32{}
	if clearRamScript != nil {
		clearRamScript()
	}
	if ws != nil {
		for f := constants.FlagMysteryGiftDone; f <= constants.FlagMysteryGift15; f++ {
			ws.FlagClear(f)
		}
		for v := constants.VarGiftPichuSlot; v <= constants.VarGiftUnused7; v++ {
			ws.VarSet(v, 0)
		}
	}
}

// SaveWonderCard valida, limpia el estado previo, guarda la tarjeta, calcula su CRC-16 y copia IconSpecies
// (PBH: SaveWonderCard en src/mystery_gift.c:227-244).
func (mg *MysteryGiftSave) SaveWonderCard(card *WonderCard, ws *state.WorldState, clearRamScript func()) bool {
	if mg == nil || !ValidateWonderCard(card) {
		return false
	}
	mg.ClearSavedWonderCardAndRelated(ws, clearRamScript)
	mg.Card = *card
	mg.CardCRC = uint32(mathutil.CalcCRC16WithTable(mg.Card.MarshalGBABytes()))
	mg.CardMetadata.IconSpecies = card.IconSpecies
	return true
}

// ValidateSavedWonderCard verifica CRC-16, campos de WonderCard y (si se provee) el RamScript guardado
// (PBH: ValidateSavedWonderCard en src/mystery_gift.c:246-256).
func (mg *MysteryGiftSave) ValidateSavedWonderCard(validateRamScript func() bool) bool {
	if mg == nil || !ValidateWonderCard(&mg.Card) {
		return false
	}
	if uint32(mathutil.CalcCRC16WithTable(mg.Card.MarshalGBABytes())) != mg.CardCRC {
		return false
	}
	if validateRamScript != nil && !validateRamScript() {
		return false
	}
	return true
}

// IsSendingSavedWonderCardAllowed devuelve true si SendType != SendTypeDisallowed.
func (mg *MysteryGiftSave) IsSendingSavedWonderCardAllowed() bool {
	return mg != nil && mg.Card.SendType != constants.SendTypeDisallowed
}

// GetWonderCardFlagID devuelve el FlagID de la tarjeta guardada si es válida, o 0.
func (mg *MysteryGiftSave) GetWonderCardFlagID(validateRamScript func() bool) uint16 {
	if !mg.ValidateSavedWonderCard(validateRamScript) {
		return 0
	}
	return mg.Card.FlagID
}

// DisableWonderCardSending deshabilita reenvío solo cuando SendType == SendTypeAllowed (deja intacto AllowedAlways).
func DisableWonderCardSending(card *WonderCard) {
	if card != nil && card.SendType == constants.SendTypeAllowed {
		card.SendType = constants.SendTypeDisallowed
	}
}

// GetReceivedGiftFlag devuelve el FlagID correspondiente a un flagId de WonderCard [1000..1019].
func GetReceivedGiftFlag(flagID uint16) (constants.FlagID, bool) {
	if flagID < constants.WonderCardFlagOffset || flagID >= constants.WonderCardFlagOffset+uint16(len(receivedGiftFlags)) {
		return 0, false
	}
	return receivedGiftFlags[flagID-constants.WonderCardFlagOffset], true
}

// IsSavedWonderCardGiftNotReceived comprueba si la tarjeta guardada tiene un flagId válido en [1000..1019]
// cuyo evento aún no ha sido recibido (PBH: IsSavedWonderCardGiftNotReceived en src/mystery_gift.c:305-322).
func (mg *MysteryGiftSave) IsSavedWonderCardGiftNotReceived(ws *state.WorldState, validateRamScript func() bool) bool {
	flagID := mg.GetWonderCardFlagID(validateRamScript)
	eventFlag, ok := GetReceivedGiftFlag(flagID)
	if !ok || ws == nil {
		return false
	}
	return !ws.FlagGet(eventFlag)
}

// --- Sellos (PBH: src/mystery_gift.c:324-403, 493-511) ---

// ValidateStamp valida que un sello [species, id] tenga ID != 0 y especie válida en (0, NumSpecies).
func ValidateStamp(stamp [2]uint16) bool {
	sp := stamp[constants.StampSpecies]
	id := stamp[constants.StampID]
	return id != 0 && sp != uint16(constants.SpeciesNone) && sp < uint16(constants.NumSpecies)
}

// GetNumStampsInMetadata cuenta los sellos rellenados hasta size (PBH: GetNumStampsInMetadata).
func GetNumStampsInMetadata(meta *WonderCardMetadata, size uint8) uint8 {
	if meta == nil {
		return 0
	}
	if size > constants.MaxStampCardStamps {
		size = constants.MaxStampCardStamps
	}
	var count uint8
	for i := uint8(0); i < size; i++ {
		if meta.StampData[constants.StampID][i] != 0 && meta.StampData[constants.StampSpecies][i] != 0 {
			count++
		}
	}
	return count
}

// IsStampInMetadata comprueba unicidad independiente tanto por StampID como por StampSpecies
// (PBH: IsStampInMetadata en src/mystery_gift.c:340-355).
func IsStampInMetadata(meta *WonderCardMetadata, stamp [2]uint16, maxStamps uint8) bool {
	if meta == nil {
		return false
	}
	if maxStamps > constants.MaxStampCardStamps {
		maxStamps = constants.MaxStampCardStamps
	}
	for i := uint8(0); i < maxStamps; i++ {
		if meta.StampData[constants.StampID][i] == stamp[constants.StampID] ||
			meta.StampData[constants.StampSpecies][i] == stamp[constants.StampSpecies] {
			return true
		}
	}
	return false
}

// GetNumStampsInSavedCard devuelve el número de sellos si la tarjeta guardada es válida y de tipo Stamp.
func (mg *MysteryGiftSave) GetNumStampsInSavedCard(validateRamScript func() bool) uint8 {
	if !mg.ValidateSavedWonderCard(validateRamScript) || mg.Card.Type != constants.CardTypeStamp {
		return 0
	}
	return GetNumStampsInMetadata(&mg.CardMetadata, mg.Card.MaxStamps)
}

// TrySaveStamp inserta un sello válido y no duplicado en el primer hueco libre de CardMetadata
// (PBH: MysteryGift_TrySaveStamp en src/mystery_gift.c:371-403).
func (mg *MysteryGiftSave) TrySaveStamp(stamp [2]uint16) bool {
	if mg == nil || !ValidateStamp(stamp) {
		return false
	}
	maxS := mg.Card.MaxStamps
	if maxS > constants.MaxStampCardStamps {
		maxS = constants.MaxStampCardStamps
	}
	if IsStampInMetadata(&mg.CardMetadata, stamp, maxS) {
		return false
	}
	for i := uint8(0); i < maxS; i++ {
		if mg.CardMetadata.StampData[constants.StampID][i] == 0 && mg.CardMetadata.StampData[constants.StampSpecies][i] == 0 {
			mg.CardMetadata.StampData[constants.StampSpecies][i] = stamp[constants.StampSpecies]
			mg.CardMetadata.StampData[constants.StampID][i] = stamp[constants.StampID]
			return true
		}
	}
	return false
}

// MysteryGiftCheckStamps evalúa el estado de sellos en linkData (1=llena, 2=nuevo, 3=duplicado, 4=último hueco).
func MysteryGiftCheckStamps(stamp [2]uint16, linkData *MysteryGiftLinkGameData) uint8 {
	if linkData == nil {
		return StampCheckFull
	}
	stampsMissing := int(linkData.MaxStamps) - int(GetNumStampsInMetadata(&linkData.CardMetadata, linkData.MaxStamps))
	if stampsMissing <= 0 {
		return StampCheckFull
	}
	if IsStampInMetadata(&linkData.CardMetadata, stamp, linkData.MaxStamps) {
		return StampCheckDuplicate
	}
	if stampsMissing == 1 {
		return StampCheckLastSlot
	}
	return StampCheckNew
}

// --- LinkGameData y estadísticas LRU-5 (PBH: src/mystery_gift.c:405-752) ---

// LoadLinkGameData rellena MysteryGiftLinkGameData para transferencia link.
func (mg *MysteryGiftSave) LoadLinkGameData(
	isWonderNews bool,
	ec *lobby.EasyChatState,
	playerName string,
	playerTrainerID uint32,
	validateRamScript func() bool,
) MysteryGiftLinkGameData {
	d := MysteryGiftLinkGameData{
		ValidationVar:       GameDataValidVar,
		ValidationFlag1:     1,
		ValidationFlag2:     1,
		ValidationGiftType1: GameDataValidGiftType1,
		ValidationGiftType2: GameDataValidGiftType2,
		PlayerName:          playerName,
		PlayerTrainerID:     playerTrainerID,
	}
	if isWonderNews {
		d.ValidationGiftType1 |= 1
		d.ValidationGiftType2 |= 1
	}
	if mg != nil {
		d.QuestionnaireWords = mg.QuestionnaireWords
		if mg.ValidateSavedWonderCard(validateRamScript) {
			d.FlagID = mg.Card.FlagID
			d.CardMetadata = mg.CardMetadata
			d.MaxStamps = mg.Card.MaxStamps
		}
	}
	if ec != nil {
		d.EasyChatProfile = ec.Profile
	}
	return d
}

// ValidateLinkGameData verifica los campos mágicos de MysteryGiftLinkGameData.
func ValidateLinkGameData(data *MysteryGiftLinkGameData, isWonderNews bool) bool {
	if data == nil {
		return false
	}
	if data.ValidationVar != GameDataValidVar || (data.ValidationFlag1&1) == 0 || (data.ValidationFlag2&1) == 0 {
		return false
	}
	if !isWonderNews {
		if (data.ValidationGiftType1&GameDataValidGiftType1) == 0 || (data.ValidationGiftType2&GameDataValidGiftMask2) == 0 {
			return false
		}
	}
	return true
}

// CompareCardFlags compara flagID contra data.FlagID (PBH: MysteryGift_CompareCardFlags).
func CompareCardFlags(flagID uint16, data *MysteryGiftLinkGameData) constants.MysteryGiftCardCompare {
	if data == nil || data.FlagID == 0 {
		return constants.HasNoCard
	}
	if flagID == data.FlagID {
		return constants.HasSameCard
	}
	return constants.HasDiffCard
}

// DoesQuestionnaireMatch verifica igualdad exacta de las 4 palabras del cuestionario.
func DoesQuestionnaireMatch(data *MysteryGiftLinkGameData, words [constants.NumQuestionnaireWords]constants.ECWord) bool {
	return data != nil && data.QuestionnaireWords == words
}

// DisableStats deshabilita el seguimiento de estadísticas de Battle Card en la sesión actual.
func (mg *MysteryGiftSave) DisableStats() {
	if mg != nil {
		mg.StatsEnabled = false
	}
}

// TryEnableStatsByFlagID habilita estadísticas si existe una tarjeta válida coincidente con flagID.
func (mg *MysteryGiftSave) TryEnableStatsByFlagID(flagID uint16, validateRamScript func() bool) bool {
	if mg == nil {
		return false
	}
	mg.StatsEnabled = false
	if flagID != 0 && mg.ValidateSavedWonderCard(validateRamScript) && mg.Card.FlagID == flagID {
		mg.StatsEnabled = true
		return true
	}
	return false
}

// recordTrainerIDLRU implementa RecordTrainerId (LRU de 5 slots en src/mystery_gift.c:568-595).
// Devuelve true si trainerID NO estaba presente (y lo inserta al frente); false si ya existía (solo lo mueve al frente).
func recordTrainerIDLRU(trainerID uint32, arr *[5]uint32) bool {
	for i := 0; i < 5; i++ {
		if arr[i] == trainerID {
			for j := i; j > 0; j-- {
				arr[j] = arr[j-1]
			}
			arr[0] = trainerID
			return false
		}
	}
	for j := 4; j > 0; j-- {
		arr[j] = arr[j-1]
	}
	arr[0] = trainerID
	return true
}

// TryIncrementStat incrementa BattlesWon/BattlesLost/NumTrades (máx 999) si StatsEnabled está activo,
// la tarjeta es CardTypeLinkStat y trainerID no está en la caché LRU de últimos 5 rivales/socios
// (PBH: MysteryGift_TryIncrementStat en src/mystery_gift.c:597-645).
func (mg *MysteryGiftSave) TryIncrementStat(stat constants.WonderCardStat, trainerID uint32) bool {
	if mg == nil || !mg.StatsEnabled || mg.Card.Type != constants.CardTypeLinkStat {
		return false
	}
	switch stat {
	case constants.CardStatNumTrades:
		if !recordTrainerIDLRU(trainerID, &mg.TrainerIDs[1]) {
			return false
		}
		if mg.CardMetadata.NumTrades < constants.MaxWonderCardStat {
			mg.CardMetadata.NumTrades++
		}
		return true
	case constants.CardStatBattlesWon:
		if !recordTrainerIDLRU(trainerID, &mg.TrainerIDs[0]) {
			return false
		}
		if mg.CardMetadata.BattlesWon < constants.MaxWonderCardStat {
			mg.CardMetadata.BattlesWon++
		}
		return true
	case constants.CardStatBattlesLost:
		if !recordTrainerIDLRU(trainerID, &mg.TrainerIDs[0]) {
			return false
		}
		if mg.CardMetadata.BattlesLost < constants.MaxWonderCardStat {
			mg.CardMetadata.BattlesLost++
		}
		return true
	default:
		return false
	}
}

// GetCardStat consulta cualquiera de las 5 estadísticas de la Tarjeta Misteriosa guardada
// (PBH: MysteryGift_GetCardStat en src/mystery_gift.c:695-730).
func (mg *MysteryGiftSave) GetCardStat(stat constants.WonderCardStat, validateRamScript func() bool) uint16 {
	if mg == nil {
		return 0
	}
	switch stat {
	case constants.CardStatBattlesWon:
		if mg.Card.Type == constants.CardTypeLinkStat {
			return mg.CardMetadata.BattlesWon
		}
	case constants.CardStatBattlesLost:
		if mg.Card.Type == constants.CardTypeLinkStat {
			return mg.CardMetadata.BattlesLost
		}
	case constants.CardStatNumTrades:
		if mg.Card.Type == constants.CardTypeLinkStat {
			return mg.CardMetadata.NumTrades
		}
	case constants.CardStatNumStamps:
		if mg.Card.Type == constants.CardTypeStamp {
			return uint16(mg.GetNumStampsInSavedCard(validateRamScript))
		}
	case constants.CardStatMaxStamps:
		if mg.Card.Type == constants.CardTypeStamp {
			return uint16(mg.Card.MaxStamps)
		}
	}
	return 0
}

// GetCardStatFromLinkData consulta las mismas 5 estadísticas desde MysteryGiftLinkGameData.
func GetCardStatFromLinkData(data *MysteryGiftLinkGameData, stat constants.WonderCardStat) uint16 {
	if data == nil {
		return 0
	}
	switch stat {
	case constants.CardStatBattlesWon:
		return data.CardMetadata.BattlesWon
	case constants.CardStatBattlesLost:
		return data.CardMetadata.BattlesLost
	case constants.CardStatNumTrades:
		return data.CardMetadata.NumTrades
	case constants.CardStatNumStamps:
		return uint16(GetNumStampsInMetadata(&data.CardMetadata, data.MaxStamps))
	case constants.CardStatMaxStamps:
		return uint16(data.MaxStamps)
	default:
		return 0
	}
}

// =========================================================================
// Rescate obligatorio de RecordMixingGift (PBH: src/mystery_event_script.c:100-169)
// =========================================================================

// RecordMixingGiftData modela el payload de 12 bytes de un regalo propagable por Record Mixing (p. ej. Ticket Eón)
// (PBH: struct RecordMixingGiftData en include/global.h:813-819).
type RecordMixingGiftData struct {
	Unk0     uint8
	Quantity uint8
	ItemID   constants.Item
	Filler4  [8]byte
}

// RecordMixingGift encapsula el checksum y los datos del regalo propagable (PBH: struct RecordMixingGift).
type RecordMixingGift struct {
	Checksum int32
	Data     RecordMixingGiftData
}

// CalcRecordMixingGiftChecksum suma byte a byte los 12 bytes de RecordMixingGiftData
// (PBH: CalcRecordMixingGiftChecksum en src/mystery_event_script.c:100-110).
func CalcRecordMixingGiftChecksum(data *RecordMixingGiftData) int32 {
	if data == nil {
		return 0
	}
	var raw [12]byte
	raw[0] = data.Unk0
	raw[1] = data.Quantity
	binary.LittleEndian.PutUint16(raw[2:4], uint16(data.ItemID))
	copy(raw[4:12], data.Filler4[:])
	return int32(mathutil.CalcByteArraySum(raw[:]))
}

// IsValid verifica que Unk0, Quantity, ItemID y Checksum sean distintos de cero y el checksum coincida
// (PBH: IsRecordMixingGiftValid en src/mystery_event_script.c:112-125).
func (g *RecordMixingGift) IsValid() bool {
	if g == nil || g.Data.Unk0 == 0 || g.Data.Quantity == 0 || g.Data.ItemID == constants.ItemNone || g.Checksum == 0 {
		return false
	}
	return g.Checksum == CalcRecordMixingGiftChecksum(&g.Data)
}

// Clear limpia los 16 bytes del regalo (PBH: ClearRecordMixingGift).
func (g *RecordMixingGift) Clear() {
	if g != nil {
		*g = RecordMixingGift{}
	}
}

// Set configura el regalo y recalcula su checksum, o lo limpia si algún parámetro es 0
// (PBH: SetRecordMixingGift en src/mystery_event_script.c:132-145).
func (g *RecordMixingGift) Set(unk0, quantity uint8, itemID constants.Item) {
	if g == nil {
		return
	}
	if unk0 == 0 || quantity == 0 || itemID == constants.ItemNone {
		g.Clear()
		return
	}
	g.Data.Unk0 = unk0
	g.Data.Quantity = quantity
	g.Data.ItemID = itemID
	g.Checksum = CalcRecordMixingGiftChecksum(&g.Data)
}

// Redeem valida y consume 1 carga del regalo devolviendo ItemID (o ItemNone si era inválido)
// (PBH: GetRecordMixingGift en src/mystery_event_script.c:147-166).
func (g *RecordMixingGift) Redeem() constants.Item {
	if g == nil || !g.IsValid() {
		if g != nil {
			g.Clear()
		}
		return constants.ItemNone
	}
	item := g.Data.ItemID
	g.Data.Quantity--
	if g.Data.Quantity == 0 {
		g.Clear()
	} else {
		g.Checksum = CalcRecordMixingGiftChecksum(&g.Data)
	}
	return item
}
