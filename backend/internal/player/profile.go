// PBH Ref: include/global.h (SaveBlock1/SaveBlock2/SaveBlock3 identidad y opciones de jugador),
//
//	src/link_rfu_3.c:844-853 (WipeTrainerNameRecords rescatado desde [descartar])
//
// Nota de portado: en el servidor autoritativo Go se descarta la encriptación XOR en memoria
// (gSaveBlock2Ptr->encryptionKey); EncryptionKey() devuelve 0.
// --- cuidado revisar por ser implementacion de IA
package player

import (
	bstate "github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/constants"
)

const (
	// TrainerNameRecordsCount es el máximo de nombres recientes de entrenadores (PBH: global.h:1170).
	TrainerNameRecordsCount = 20

	// ItemFlagsByteCount es el tamaño del bitset de descripciones vistas por objeto
	// (PBH: ITEM_FLAGS_COUNT en include/global.h:261).
	ItemFlagsByteCount = (int(constants.ItemsCount) + 7) / 8

	// MaxTrainerCardLinkStat es el tope 9999 en victorias/derrotas de Trainer Card.
	MaxTrainerCardLinkStat uint16 = 9999
)

// PlayerOptions encapsula las opciones configurables del jugador (PBH: struct SaveBlock2 options*).
type PlayerOptions struct {
	ButtonMode      constants.OptionsButtonMode
	TextSpeed       constants.OptionsTextSpeed
	WindowFrameType uint8 // 0..19
	Sound           constants.OptionsSound
	BattleStyle     constants.OptionsBattleStyle
	BattleSceneOff  bool
	RegionMapZoom   bool
}

// DefaultPlayerOptions devuelve las opciones por defecto de PBH (src/new_game.c:98-107).
// Nota: al igual que en PBH, ButtonMode queda en OptionsButtonModeNormal (0).
func DefaultPlayerOptions() PlayerOptions {
	return PlayerOptions{
		ButtonMode:      constants.OptionsButtonModeNormal,
		TextSpeed:       constants.OptionsTextSpeedMid,
		WindowFrameType: 0,
		Sound:           constants.OptionsSoundMono,
		BattleStyle:     constants.OptionsBattleStyleShift,
		BattleSceneOff:  false,
		RegionMapZoom:   false,
	}
}

// ExternalEventData modela los datos de eventos externos GCN/Colosseum/XD (PBH: struct ExternalEventData en global.h:1013).
type ExternalEventData struct {
	UnknownExternalDataFields1     [7]uint8
	UnknownExternalDataFields2     uint8
	CurrentPokeCoupons             uint32 // 24 bits (0..16777215)
	GotGoldPokeCouponTitleReward   bool
	GotSilverPokeCouponTitleReward bool
	GotBronzePokeCouponTitleReward bool
	ReceivedAgetoCelebi            bool
	UnknownExternalDataFields3     uint8  // 4 bits
	TotalEarnedPokeCoupons         uint32 // 24 bits
	UnknownExternalDataFields4     [5]uint8
}

// ExternalEventFlags modela las flags de eventos externos Box RS/Jirachi (PBH: struct ExternalEventFlags en global.h:1032).
type ExternalEventFlags struct {
	UsedBoxRS          bool
	BoxRSEggsUnlocked  uint8 // 2 bits (0..3)
	UnknownFlag1       uint8
	ReceivedGCNJirachi uint8
	UnknownFlags3To20  [18]uint8
}

// TrainerNameRecord guarda el nombre e ID de un entrenador encontrado vía multijugador
// (PBH: struct TrainerNameRecord en include/global.h:930).
type TrainerNameRecord struct {
	TrainerID   uint32
	TrainerName string
}

// Profile encapsula la identidad, opciones, tiempo de juego, estado de save-warp,
// registros de combate link, tarjetas de entrenador y metadatos persistibles del jugador
// sin variables globales mutables.
type Profile struct {
	Name                   string
	Gender                 constants.TrainerGender
	TrainerIDBytes         [constants.TrainerIDLength]uint8
	Money                  uint32
	RegisteredItem         constants.Item
	Options                PlayerOptions
	PlayTime               PlayTime
	SpecialSaveWarpFlags   SaveWarpFlag
	GCNLinkFlags           uint32
	HasHallOfFameRecords   bool
	DifferentSaveFile      bool
	EnableContestDebugging bool
	CurrentMapSection      constants.MapSection

	// Registros multijugador y Tarjetas de Entrenador (PBH: gSaveBlock1Ptr->linkBattleRecords, gTrainerCards[4]).
	LinkBattleRecords bstate.LinkBattleRecords
	TrainerCards      [4]TrainerCard

	// Metadatos adicionales de SaveBlock1/SaveBlock3 (PBH: include/global.h).
	GiftRibbons              [constants.GiftRibbonsCount]uint8
	ExternalEventData        ExternalEventData
	ExternalEventFlags       ExternalEventFlags
	TrainerNameRecords       [TrainerNameRecordsCount]TrainerNameRecord
	UnionRoomRegisteredTexts [constants.UnionRoomKBRowCount]string
	ItemFlags                [ItemFlagsByteCount]uint8

	// Señales lógicas de transición post-combate / Hall of Fame (sustituyen SetMainCallback2 GBA).
	WhiteOutPending   bool
	HallOfFamePending bool
}

// NewProfile crea un perfil de jugador inicializado con opciones por defecto.
func NewProfile(name string, gender constants.TrainerGender) *Profile {
	return &Profile{
		Name:    name,
		Gender:  gender,
		Options: DefaultPlayerOptions(),
	}
}

// =========================================================================
// Implementación de world/state.PlayerProfilePort
// =========================================================================

func (p *Profile) PlayerName() string {
	if p == nil {
		return ""
	}
	return p.Name
}

func (p *Profile) PlayerGender() constants.TrainerGender {
	if p == nil {
		return constants.TrainerGenderMale
	}
	return p.Gender
}

func (p *Profile) TrainerID() uint32 {
	if p == nil {
		return 0
	}
	return GetTrainerID(p.TrainerIDBytes)
}

// EncryptionKey devuelve siempre 0 porque la encriptación XOR en RAM de GBA
// se descarta en el servidor Go autoritativo.
func (p *Profile) EncryptionKey() uint32 {
	return 0
}

func (p *Profile) PlayTimeHours() uint16 {
	if p == nil {
		return 0
	}
	return p.PlayTime.Hours
}

func (p *Profile) PlayTimeMinutes() uint8 {
	if p == nil {
		return 0
	}
	return p.PlayTime.Minutes
}

func (p *Profile) PlayTimeSeconds() uint8 {
	if p == nil {
		return 0
	}
	return p.PlayTime.Seconds
}

func (p *Profile) CurrentMapSec() constants.MapSection {
	if p == nil {
		return 0
	}
	return p.CurrentMapSection
}

// =========================================================================
// Implementación de battle/state.SavePort
// =========================================================================

func (p *Profile) GetLinkBattleRecords() *bstate.LinkBattleRecords {
	if p == nil {
		return nil
	}
	return &p.LinkBattleRecords
}

func (p *Profile) IncrementTrainerCardWins(isUnionRoom bool) {
	if p == nil || isUnionRoom {
		return
	}
	if p.TrainerCards[0].LinkBattleWins < MaxTrainerCardLinkStat {
		p.TrainerCards[0].LinkBattleWins++
	}
}

func (p *Profile) IncrementTrainerCardLosses(isUnionRoom bool) {
	if p == nil || isUnionRoom {
		return
	}
	if p.TrainerCards[0].LinkBattleLosses < MaxTrainerCardLinkStat {
		p.TrainerCards[0].LinkBattleLosses++
	}
}

// =========================================================================
// Helpers de identidad y metadatos (PBH: link_rfu_3.c, new_game.c)
// =========================================================================

// WipeTrainerNameRecords limpia la tabla de 20 nombres de entrenadores registrados
// (PBH: WipeTrainerNameRecords en src/link_rfu_3.c:844-853, rescatado desde [descartar]).
func (p *Profile) WipeTrainerNameRecords() {
	if p == nil {
		return
	}
	p.TrainerNameRecords = [TrainerNameRecordsCount]TrainerNameRecord{}
}

// ClearItemFlags limpia el bitset de descripciones vistas por objeto
// (PBH: ResetItemFlags en src/new_game.c:242-247).
func (p *Profile) ClearItemFlags() {
	if p == nil {
		return
	}
	p.ItemFlags = [ItemFlagsByteCount]uint8{}
}

// GetItemFlag devuelve true si la descripción del objeto ya fue mostrada.
func (p *Profile) GetItemFlag(item constants.Item) bool {
	if p == nil || item >= constants.ItemsCount {
		return false
	}
	return (p.ItemFlags[int(item)/8] & (1 << (uint(item) % 8))) != 0
}

// SetItemFlag marca la descripción del objeto como vista.
func (p *Profile) SetItemFlag(item constants.Item) {
	if p == nil || item >= constants.ItemsCount {
		return
	}
	p.ItemFlags[int(item)/8] |= 1 << (uint(item) % 8)
}

// InitUnionRoomChatRegisteredTexts limpia los textos registrados de chat de Sala Unión
// (PBH: InitUnionRoomChatRegisteredTexts invocado en src/new_game.c:220).
func (p *Profile) InitUnionRoomChatRegisteredTexts() {
	if p == nil {
		return
	}
	p.UnionRoomRegisteredTexts = [constants.UnionRoomKBRowCount]string{}
}
