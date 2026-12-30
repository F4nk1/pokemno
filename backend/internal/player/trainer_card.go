// PBH Ref: include/trainer_card.h, src/trainer_card.c ([mixto-grafico]), src/pokemon.c:1021-1041 (gUnionRoomFacilityClasses)
// Lógica pura de servidor para construcción, estrellas, copiado entre versiones y consulta
// de Tarjetas de Entrenador. Se descartan BGs, tilemaps, paletas, scanlines y text printers GBA.
// --- cuidado revisar por ser implementacion de IA
package player

import (
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/mon/pokedex"
	"github.com/F4nk1/pokemno/backend/internal/social/lobby"
	wstate "github.com/F4nk1/pokemno/backend/internal/world/state"
)

// UnionRoomFacilityClasses mapea las 8 clases de entrenador masculinas y 8 femeninas usadas
// en Sala Unión y en TrainerCard.UnionRoomClass (PBH: gUnionRoomFacilityClasses en src/pokemon.c:1021-1041).
var unionRoomFacilityClasses = [constants.NumLinkTrainerCardClasses * int(constants.GenderCount)]constants.FacilityClass{
	// Male classes (0..7)
	constants.FacilityClassCooltrainerM,
	constants.FacilityClassBlackBelt,
	constants.FacilityClassCamper,
	constants.FacilityClassYoungster,
	constants.FacilityClassPsychicM,
	constants.FacilityClassBugCatcher,
	constants.FacilityClassPkmnBreederM,
	constants.FacilityClassGuitarist,
	// Female classes (8..15)
	constants.FacilityClassCooltrainerF,
	constants.FacilityClassHexManiac,
	constants.FacilityClassPicnicker,
	constants.FacilityClassLass,
	constants.FacilityClassPsychicF,
	constants.FacilityClassBattleGirl,
	constants.FacilityClassPkmnBreederF,
	constants.FacilityClassBeauty,
}

// UnionRoomFacilityClassFor devuelve la FacilityClass de Sala Unión según género y trainerID de 16 bits
// (PBH: src/trainer_card.c:771-774, 787-790).
func UnionRoomFacilityClassFor(gender constants.TrainerGender, trainerID uint16) constants.FacilityClass {
	idx := int(trainerID) % constants.NumLinkTrainerCardClasses
	if gender == constants.TrainerGenderFemale {
		idx += constants.NumLinkTrainerCardClasses
	}
	return unionRoomFacilityClasses[idx]
}

// TrainerCard representa los datos completos de la Tarjeta de Entrenador (PBH: struct TrainerCard en include/trainer_card.h:6-46).
type TrainerCard struct {
	Gender                    constants.TrainerGender
	Stars                     uint8
	HasPokedex                bool
	CaughtAllHoenn            bool
	HasAllPaintings           bool
	HofDebutHours             uint16
	HofDebutMinutes           uint16
	HofDebutSeconds           uint16
	CaughtMonsCount           uint16
	TrainerID                 uint16
	PlayTimeHours             uint16
	PlayTimeMinutes           uint16
	LinkBattleWins            uint16
	LinkBattleLosses          uint16
	BattleTowerWins           uint16
	BattleTowerStraightWins   uint16
	ContestsWithFriends       uint16
	PokeblocksWithFriends     uint16
	PokemonTrades             uint16
	Money                     uint32
	EasyChatProfile           [constants.TrainerCardProfileLength]constants.ECWord
	PlayerName                string
	Version                   constants.GameVersion
	LinkHasAllFrontierSymbols bool
	LinkPoints                uint32 // BerryCrush en FRLG / Frontier BP (u16 bajo) en Emerald Link
	UnionRoomNum              uint32
	ShouldDrawStickers        bool // FRLG only
	MonIconTint               constants.MonIconTint
	UnionRoomClass            constants.FacilityClass
	Stickers                  [constants.TrainerCardStickerTypes]uint8
	MonSpecies                [constants.PartySize]constants.SpeciesID
	HasAllFrontierSymbols     bool
	FrontierBP                uint16
}

// GetCappedGameStat devuelve el valor de una GameStat acotado a maxValue
// (PBH: GetCappedGameStat en src/trainer_card.c:646-651).
func GetCappedGameStat(ws *wstate.WorldState, stat constants.GameStat, maxValue uint32) uint32 {
	if ws == nil {
		return 0
	}
	val := ws.GetGameStat(stat)
	if val > maxValue {
		return maxValue
	}
	return val
}

// HasAllFrontierSymbols devuelve true si el jugador tiene los 7 símbolos de Plata y 7 de Oro
// del Frente Batalla (PBH: HasAllFrontierSymbols en src/trainer_card.c:653-662).
func HasAllFrontierSymbols(ws *wstate.WorldState) bool {
	if ws == nil {
		return false
	}
	for i := constants.FrontierFacility(0); i < constants.NumFrontierFacilities; i++ {
		silver := constants.FlagSysTowerSilver + constants.FlagID(2*uint16(i))
		gold := constants.FlagSysTowerGold + constants.FlagID(2*uint16(i))
		if !ws.FlagGet(silver) || !ws.FlagGet(gold) {
			return false
		}
	}
	return true
}

// CountPlayerTrainerStars calcula las estrellas (0..4) de la Tarjeta de Entrenador del jugador
// (PBH: CountPlayerTrainerStars en src/trainer_card.c:664-679).
func CountPlayerTrainerStars(
	ws *wstate.WorldState,
	dex *pokedex.State,
	snap *catalog.CatalogSnapshot,
	contestPort ContestPlayerPort,
) uint32 {
	var stars uint32
	if ws != nil && ws.GetGameStat(constants.GameStatEnteredHOF) != 0 {
		stars++
	}
	if dex != nil && dex.HasAllRegionalMons(snap, constants.IsFRLG) {
		stars++
	}
	if contestPort != nil && contestPort.CountPlayerMuseumPaintings() >= uint8(constants.ContestCategoriesCount) {
		stars++
	}
	if HasAllFrontierSymbols(ws) {
		stars++
	}
	return stars
}

// GetRubyTrainerStars calcula las estrellas según las reglas de Rubí/Zafiro/Esmeralda base
// (PBH: GetRubyTrainerStars en src/trainer_card.c:681-696).
func GetRubyTrainerStars(card *TrainerCard) uint8 {
	if card == nil {
		return 0
	}
	var stars uint8
	if card.HofDebutHours != 0 || card.HofDebutMinutes != 0 || card.HofDebutSeconds != 0 {
		stars++
	}
	if card.CaughtAllHoenn {
		stars++
	}
	if card.BattleTowerStraightWins > 49 {
		stars++
	}
	if card.HasAllPaintings {
		stars++
	}
	return stars
}

// GetCaughtMonsCount devuelve el conteo de especies capturadas en la Pokédex Nacional o Regional
// según esté habilitada la Nacional (PBH: GetCaughtMonsCount en src/trainer_card.c:1064-1070).
func GetCaughtMonsCount(ws *wstate.WorldState, dex *pokedex.State) uint16 {
	if dex == nil {
		return 0
	}
	if ws != nil && ws.IsNationalPokedexEnabled() {
		return dex.GetNationalCount(constants.FlagGetCaught)
	}
	return dex.GetRegionalCount(constants.FlagGetCaught, constants.IsFRLG)
}

// VersionToCardType clasifica una GameVersion en CardTypeFRLG, CardTypeEmerald o CardTypeRS
// (PBH: VersionToCardType en src/trainer_card.c:1874-1882).
func VersionToCardType(version constants.GameVersion) constants.TrainerCardType {
	if version == constants.VersionFireRed || version == constants.VersionLeafGreen {
		return constants.CardTypeFRLG
	}
	if version == constants.VersionEmerald {
		return constants.CardTypeEmerald
	}
	return constants.CardTypeRS
}

// SetPlayerCardData rellena los datos comunes de la Tarjeta de Entrenador del jugador
// replicando exactamente los caps y ramas de PBH (src/trainer_card.c:698-759).
func SetPlayerCardData(
	card *TrainerCard,
	cardType constants.TrainerCardType,
	profile *Profile,
	ws *wstate.WorldState,
	dex *pokedex.State,
	snap *catalog.CatalogSnapshot,
	ec *lobby.EasyChatState,
	contestPort ContestPlayerPort,
) {
	if card == nil {
		return
	}

	if profile != nil {
		card.Gender = profile.Gender
		card.PlayTimeHours = profile.PlayTime.Hours
		card.PlayTimeMinutes = uint16(profile.PlayTime.Minutes)
		card.TrainerID = uint16(profile.TrainerIDBytes[0]) | (uint16(profile.TrainerIDBytes[1]) << 8)
		card.Money = profile.Money
		card.PlayerName = profile.Name
	}

	var playTime uint32
	if ws != nil {
		playTime = ws.GetGameStat(constants.GameStatFirstHOFPlayTime)
		if ws.GetGameStat(constants.GameStatEnteredHOF) == 0 {
			playTime = 0
		}
	}

	card.HofDebutHours = uint16(playTime >> 16)
	card.HofDebutMinutes = uint16((playTime >> 8) & 0xFF)
	card.HofDebutSeconds = uint16(playTime & 0xFF)
	if (playTime >> 16) > uint32(PlayTimeMaxHours) {
		card.HofDebutHours = PlayTimeMaxHours
		card.HofDebutMinutes = 59
		card.HofDebutSeconds = 59
	}

	if ws != nil {
		card.HasPokedex = ws.FlagGet(constants.FlagSysPokedexGet)
	}
	if dex != nil {
		card.CaughtAllHoenn = dex.HasAllRegionalMons(snap, constants.IsFRLG)
		card.CaughtMonsCount = GetCaughtMonsCount(ws, dex)
	}

	card.LinkBattleWins = uint16(GetCappedGameStat(ws, constants.GameStatLinkBattleWins, uint32(MaxTrainerCardLinkStat)))
	card.LinkBattleLosses = uint16(GetCappedGameStat(ws, constants.GameStatLinkBattleLosses, uint32(MaxTrainerCardLinkStat)))
	card.PokemonTrades = uint16(GetCappedGameStat(ws, constants.GameStatPokemonTrades, 0xFFFF))

	if ec != nil {
		for i := 0; i < constants.TrainerCardProfileLength && i < len(ec.Profile); i++ {
			card.EasyChatProfile[i] = ec.Profile[i]
		}
	}

	// Réplica fiel del switch (incluyendo el fallthrough original de PBH CARD_TYPE_EMERALD -> CARD_TYPE_FRLG).
	switch cardType {
	case constants.CardTypeEmerald:
		card.BattleTowerWins = 0
		card.BattleTowerStraightWins = 0
		fallthrough
	case constants.CardTypeFRLG:
		card.ContestsWithFriends = uint16(GetCappedGameStat(ws, constants.GameStatWonLinkContest, 999))
		card.PokeblocksWithFriends = uint16(GetCappedGameStat(ws, constants.GameStatPokeblocksWithFriends, 0xFFFF))
		if contestPort != nil && contestPort.CountPlayerMuseumPaintings() >= uint8(constants.ContestCategoriesCount) {
			card.HasAllPaintings = true
		}
		card.Stars = GetRubyTrainerStars(card)
	case constants.CardTypeRS:
		card.BattleTowerWins = 0
		card.BattleTowerStraightWins = 0
		card.ContestsWithFriends = 0
		card.PokeblocksWithFriends = 0
		card.HasAllPaintings = false
		card.Stars = 0
	}
}

// GenerateCardForPlayer genera la Tarjeta de Entrenador local completa del jugador
// (PBH: TrainerCard_GenerateCardForPlayer en src/trainer_card.c:761-775).
func GenerateCardForPlayer(
	profile *Profile,
	ws *wstate.WorldState,
	dex *pokedex.State,
	snap *catalog.CatalogSnapshot,
	ec *lobby.EasyChatState,
	frontierPort FrontierPlayerPort,
	contestPort ContestPlayerPort,
) TrainerCard {
	var card TrainerCard
	card.Version = constants.DefaultGameVersion
	SetPlayerCardData(&card, constants.CardTypeEmerald, profile, ws, dex, snap, ec, contestPort)
	card.HasAllFrontierSymbols = HasAllFrontierSymbols(ws)
	if frontierPort != nil {
		card.FrontierBP = frontierPort.CardBattlePoints()
	}
	if card.HasAllFrontierSymbols {
		card.Stars++
	}
	card.UnionRoomClass = UnionRoomFacilityClassFor(card.Gender, card.TrainerID)
	return card
}

// GenerateCardForLinkPlayer genera la Tarjeta de Entrenador en formato de intercambio Link
// (PBH: TrainerCard_GenerateCardForLinkPlayer en src/trainer_card.c:777-791).
func GenerateCardForLinkPlayer(
	profile *Profile,
	ws *wstate.WorldState,
	dex *pokedex.State,
	snap *catalog.CatalogSnapshot,
	ec *lobby.EasyChatState,
	frontierPort FrontierPlayerPort,
	contestPort ContestPlayerPort,
) TrainerCard {
	var card TrainerCard
	card.Version = constants.DefaultGameVersion
	SetPlayerCardData(&card, constants.CardTypeEmerald, profile, ws, dex, snap, ec, contestPort)
	card.LinkHasAllFrontierSymbols = HasAllFrontierSymbols(ws)
	if frontierPort != nil {
		card.LinkPoints = uint32(frontierPort.CardBattlePoints())
	}
	if card.LinkHasAllFrontierSymbols {
		card.Stars++
	}
	card.UnionRoomClass = UnionRoomFacilityClassFor(card.Gender, card.TrainerID)
	return card
}

// CopyTrainerCardData copia una Tarjeta de Entrenador adaptándola según gameVersion
// (PBH: CopyTrainerCardData en src/trainer_card.c:793-813).
func CopyTrainerCardData(dst, src *TrainerCard, gameVersion constants.GameVersion) {
	if dst == nil || src == nil {
		return
	}
	*dst = TrainerCard{}
	dst.Version = gameVersion

	switch VersionToCardType(gameVersion) {
	case constants.CardTypeFRLG:
		// En PBH copia los primeros 0x60 bytes (excluyendo hasAllFrontierSymbols y frontierBP).
		*dst = *src
		dst.Version = gameVersion
		dst.HasAllFrontierSymbols = false
		dst.FrontierBP = 0
	case constants.CardTypeRS:
		// En PBH copia solo los primeros 0x38 bytes (hasta playerName inclusive).
		dst.Gender = src.Gender
		dst.Stars = src.Stars
		dst.HasPokedex = src.HasPokedex
		dst.CaughtAllHoenn = src.CaughtAllHoenn
		dst.HasAllPaintings = src.HasAllPaintings
		dst.HofDebutHours = src.HofDebutHours
		dst.HofDebutMinutes = src.HofDebutMinutes
		dst.HofDebutSeconds = src.HofDebutSeconds
		dst.CaughtMonsCount = src.CaughtMonsCount
		dst.TrainerID = src.TrainerID
		dst.PlayTimeHours = src.PlayTimeHours
		dst.PlayTimeMinutes = src.PlayTimeMinutes
		dst.LinkBattleWins = src.LinkBattleWins
		dst.LinkBattleLosses = src.LinkBattleLosses
		dst.BattleTowerWins = src.BattleTowerWins
		dst.BattleTowerStraightWins = src.BattleTowerStraightWins
		dst.ContestsWithFriends = src.ContestsWithFriends
		dst.PokeblocksWithFriends = src.PokeblocksWithFriends
		dst.PokemonTrades = src.PokemonTrades
		dst.Money = src.Money
		dst.EasyChatProfile = src.EasyChatProfile
		dst.PlayerName = src.PlayerName
	case constants.CardTypeEmerald:
		*dst = *src
		dst.Version = gameVersion
		dst.LinkPoints = 0
		dst.HasAllFrontierSymbols = src.LinkHasAllFrontierSymbols
		dst.FrontierBP = uint16(src.LinkPoints & 0xFFFF)
	}
}

// GetTrainerCardStars devuelve el número de estrellas de la tarjeta cardID en Profile.TrainerCards
// (PBH: GetTrainerCardStars en src/trainer_card.c:1580-1584).
func (p *Profile) GetTrainerCardStars(cardID uint8) uint8 {
	if p == nil || int(cardID) >= len(p.TrainerCards) {
		return 0
	}
	return p.TrainerCards[cardID].Stars
}
