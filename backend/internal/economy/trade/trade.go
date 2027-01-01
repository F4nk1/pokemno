// PBH Ref: include/trade.h, src/trade.c, src/data/trade.h (sIngameTrades, sIngameTradeMail)
// Nota de portado ([mixto-grafico]): toda la animación de intercambio, sprites, cámara, música,
// protocolos RFU/Link Cable de GBA y menús visuales pertenecen al cliente y se descartan; aquí se
// porta toda la lógica autoritativa de intercambios (validación, elegibilidad, intercambios NPC,
// cartas adjuntas, reinicio de amistad a 70, actualización de Pokédex y disparo de EvoModeTrade).
package trade

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/text"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/mon/pokedex"
	"github.com/F4nk1/pokemno/backend/internal/mon/storage"
)

// TradeMonFromPC es el índice auxiliar usado en gEnemyParty cuando el jugador intercambia desde el PC
// (PBH: #define TRADEMON_FROM_PC 1 en include/trade.h:7).
const TradeMonFromPC = 1

// InGameTrade define un intercambio con un NPC dentro del juego (PBH: struct InGameTrade en src/trade.c:149-163).
// Cargado desde data/social/ingame_trades.json vía CatalogSnapshot.InGameTrades.
type InGameTrade = model.InGameTrade

// NumInGameTrades es el total de intercambios in-game definidos en src/data/trade.h (4 Hoenn + 9 FRLG).
const NumInGameTrades = 13

// InGameTrades devuelve una copia de solo lectura de la tabla sIngameTrades cargada en snap.
func InGameTrades(snap *catalog.CatalogSnapshot) []InGameTrade {
	if snap == nil || len(snap.InGameTrades.Trades) == 0 {
		return nil
	}
	out := make([]InGameTrade, len(snap.InGameTrades.Trades))
	copy(out, snap.InGameTrades.Trades)
	return out
}

// GetInGameTrade devuelve la definición del intercambio NPC indicado desde CatalogSnapshot
// (PBH: sIngameTrades[id]).
func GetInGameTrade(snap *catalog.CatalogSnapshot, id constants.InGameTradeID) (InGameTrade, bool) {
	if snap == nil || int(id) >= len(snap.InGameTrades.Trades) {
		return InGameTrade{}, false
	}
	return snap.InGameTrades.Trades[id], true
}

// GetInGameTradeSpeciesInfo devuelve (especieSolicitada, especieOfrecida) del intercambio NPC
// (PBH: GetInGameTradeSpeciesInfo en src/trade.c:4499-4505).
func GetInGameTradeSpeciesInfo(snap *catalog.CatalogSnapshot, id constants.InGameTradeID) (requested, offered constants.SpeciesID, ok bool) {
	tr, found := GetInGameTrade(snap, id)
	if !found {
		return constants.SpeciesNone, constants.SpeciesNone, false
	}
	return tr.RequestedSpecies, tr.Species, true
}

// GetTradeSpecies devuelve la especie del BoxPokemon o SpeciesNone si es un Huevo (PBH: GetTradeSpecies en src/trade.c:4584-4591).
func GetTradeSpecies(boxMon *entity.BoxPokemon) constants.SpeciesID {
	if boxMon == nil || boxMon.IsEgg {
		return constants.SpeciesNone
	}
	return boxMon.EffectiveSpecies()
}

// GetInGameTradeMail construye la Carta adjunta a un Pokémon de intercambio NPC
// usando las plantillas cargadas en snap.InGameTrades.Mail (PBH: GetInGameTradeMail en src/trade.c:4566-4582).
func GetInGameTradeMail(snap *catalog.CatalogSnapshot, tr InGameTrade) entity.Mail {
	var mail entity.Mail
	entity.ClearMail(&mail)
	if snap != nil && int(tr.MailNum) < len(snap.InGameTrades.Mail) {
		mail.Words = snap.InGameTrades.Mail[tr.MailNum]
	}
	mail.PlayerName = text.PadNameString(tr.OTName, ' ')
	mail.TrainerID = [constants.TrainerIDLength]uint8{
		uint8(tr.OTID >> 24),
		uint8(tr.OTID >> 16),
		uint8(tr.OTID >> 8),
		uint8(tr.OTID),
	}
	mail.Species = uint16(tr.Species)
	mail.ItemID = tr.HeldItem
	return mail
}

// CreateInGameTradePokemon genera el Pokémon ofrecido por el NPC al mismo nivel que playerBoxMon,
// configurando IVs, mote, OT, género, habilidad, atributos de concurso, brillo, MetlocInGameTrade y Carta si aplica
// (PBH: CreateInGameTradePokemonInternal en src/trade.c:4516-4564).
func CreateInGameTradePokemon(
	r *rng.RNG,
	snap *catalog.CatalogSnapshot,
	createCtx entity.CreateContext,
	playerBoxMon *entity.BoxPokemon,
	tradeID constants.InGameTradeID,
) (mon entity.Pokemon, tradeMail *entity.Mail, ok bool) {
	tr, found := GetInGameTrade(snap, tradeID)
	if !found || playerBoxMon == nil {
		return mon, nil, false
	}

	level := entity.GetLevelFromBoxMonExp(snap, playerBoxMon)
	entity.CreateMon(r, snap, createCtx, &mon, tr.Species, level, tr.Personality, entity.OTIDPreset(tr.OTID))
	entity.GiveMonInitialMoveset(&mon, snap)

	mon.Box.IVs = tr.IVs
	mon.Box.Nickname = tr.Nickname
	mon.Box.OTName = tr.OTName
	mon.Box.OTGender = tr.OTGender
	mon.Box.AbilityNum = tr.AbilityNum
	mon.Box.Cool = tr.Conditions[0]
	mon.Box.Beauty = tr.Conditions[1]
	mon.Box.Cute = tr.Conditions[2]
	mon.Box.Smart = tr.Conditions[3]
	mon.Box.Tough = tr.Conditions[4]
	mon.Box.Sheen = tr.Sheen
	mon.Box.MetLocation = constants.MetlocInGameTrade

	if tr.HeldItem != constants.ItemNone {
		if entity.ItemIsMail(tr.HeldItem) {
			m := GetInGameTradeMail(snap, tr)
			tradeMail = &m
			mon.Mail = 0
			mon.Box.HeldItem = tr.HeldItem
		} else {
			mon.Box.HeldItem = tr.HeldItem
		}
	}

	entity.CalculateMonStats(&mon, snap, createCtx.BattleCfg)
	return mon, tradeMail, true
}

// --- Reglas autoritativas de elegibilidad y compatibilidad de intercambios (PBH: src/trade.c:1527-2600) ---

// LinkPlayerCompat encapsula la versión y banderas de progreso de un participante en intercambio
// (PBH: struct RfuGameCompatibilityData / struct LinkPlayer).
type LinkPlayerCompat struct {
	Version           constants.GameVersion
	HasNationalDex    bool  // progressFlags & 0xF != 0
	CanLinkNationally bool  // progressFlags & 0xF0 != 0 (Campeón en RSE / Islas Sete en FRLG)
	ProgressFlags     uint8 // byte completo para compatibilidad literal en SpinTrade
}

func isSpeciesCannotBeTraded(snap *catalog.CatalogSnapshot, species constants.SpeciesID) bool {
	if snap == nil {
		return false
	}
	return snap.Species[entity.SanitizeSpeciesID(snap, species)].CannotBeTraded
}

func isSpeciesInRegionalDex(snap *catalog.CatalogSnapshot, species constants.SpeciesID, isFRLG bool) bool {
	if isFRLG {
		return entity.IsSpeciesInKantoDex(snap, species)
	}
	return entity.IsSpeciesInHoennDex(snap, species)
}

// CanTradeSelectedMon verifica si party[monIdx] puede seleccionarse para intercambio
// (PBH: CanTradeSelectedMon en src/trade.c:2349-2409).
func CanTradeSelectedMon(
	party []entity.Pokemon,
	partyCount int,
	monIdx int,
	playerHasNationalDex bool,
	partner LinkPlayerCompat,
	snap *catalog.CatalogSnapshot,
	isFRLG bool,
) constants.TradeEligibility {
	if monIdx < 0 || monIdx >= partyCount || partyCount > len(party) || partyCount > constants.PartySize {
		return constants.CantTradeInvalidMon
	}

	var species [constants.PartySize]constants.SpeciesID
	var speciesOrEgg [constants.PartySize]constants.SpeciesID
	for i := 0; i < partyCount; i++ {
		speciesOrEgg[i] = party[i].Box.SpeciesOrEgg()
		species[i] = party[i].Box.EffectiveSpecies()
	}

	if !playerHasNationalDex {
		if speciesOrEgg[monIdx] == constants.SpeciesEgg {
			return constants.CantTradeEggYet
		}
		if !isSpeciesInRegionalDex(snap, speciesOrEgg[monIdx], isFRLG) {
			return constants.CantTradeNational
		}
	}

	if partner.Version != constants.VersionRuby && partner.Version != constants.VersionSapphire {
		if !partner.HasNationalDex {
			if speciesOrEgg[monIdx] == constants.SpeciesEgg {
				return constants.CantTradePartnerEggYet
			}
			if !isSpeciesInRegionalDex(snap, speciesOrEgg[monIdx], isFRLG) {
				return constants.CantTradeInvalidMon
			}
		}
	}

	if isSpeciesCannotBeTraded(snap, species[monIdx]) {
		return constants.CantTradeInvalidMon
	}

	for i := 0; i < partyCount; i++ {
		if speciesOrEgg[i] == constants.SpeciesEgg {
			speciesOrEgg[i] = constants.SpeciesNone
		}
	}

	var numMonsLeft uint32
	for i := 0; i < partyCount; i++ {
		if i != monIdx {
			numMonsLeft += uint32(speciesOrEgg[i])
		}
	}
	if numMonsLeft != 0 {
		return constants.CanTradeMon
	}
	return constants.CantTradeLastMon
}

// CheckValidityOfTradeMons comprueba antes de confirmar el intercambio que el jugador conserve al menos
// un Pokémon vivo no-huevo y que el Pokémon del compañero sea legal para el jugador
// (PBH: CheckValidityOfTradeMons en src/trade.c:1527-1560).
func CheckValidityOfTradeMons(
	party []entity.Pokemon,
	partyCount int,
	playerMonIdx int,
	partnerMon *entity.Pokemon,
	playerHasNationalDex bool,
	snap *catalog.CatalogSnapshot,
	isFRLG bool,
) constants.TradeMonValidity {
	if partnerMon == nil {
		return constants.PartnerMonInvalid
	}

	hasLiveMon := false
	limit := min(partyCount, len(party))
	for i := 0; i < limit; i++ {
		if i != playerMonIdx && party[i].HP > 0 && !party[i].Box.IsEggOrBadEgg() {
			hasLiveMon = true
		}
	}

	partnerSpecies := partnerMon.Box.EffectiveSpecies()
	if isSpeciesCannotBeTraded(snap, partnerSpecies) {
		return constants.PartnerMonInvalid
	}
	if !playerHasNationalDex {
		if partnerMon.Box.IsEggOrBadEgg() || !isSpeciesInRegionalDex(snap, partnerSpecies, isFRLG) {
			return constants.PartnerMonInvalid
		}
	}

	if hasLiveMon {
		return constants.BothMonsValid
	}
	return constants.PlayerMonInvalid
}

// GetGameProgressForLinkTrade valida el progreso de historia al intercambiar entre RSE y FRLG
// (PBH: GetGameProgressForLinkTrade en src/trade.c:2411-2450).
func GetGameProgressForLinkTrade(player, partner LinkPlayerCompat) constants.TradeReadiness {
	isPartnerFRLG := partner.Version == constants.VersionFireRed || partner.Version == constants.VersionLeafGreen
	if !isPartnerFRLG {
		return constants.TradeBothPlayersReady
	}
	if !player.CanLinkNationally {
		return constants.TradePlayerNotReady
	}
	if !partner.CanLinkNationally {
		return constants.TradePartnerNotReady
	}
	return constants.TradeBothPlayersReady
}

// GetUnionRoomTradeMessageID evalúa las reglas de intercambio de Sala Unión devolviendo URTradeMsgNone si es válido
// (PBH: GetUnionRoomTradeMessageId en src/trade.c:2452-2512).
func GetUnionRoomTradeMessageID(
	player, partner LinkPlayerCompat,
	playerSpeciesOrEgg, partnerSpecies, playerSpecies constants.SpeciesID,
	requestedType constants.Type,
	snap *catalog.CatalogSnapshot,
	isFRLG bool,
) constants.URTradeMsg {
	if partner.Version != constants.VersionEmerald {
		if !player.CanLinkNationally {
			return constants.URTradeMsgCantTradeWithPartner1
		}
		if !partner.CanLinkNationally {
			return constants.URTradeMsgCantTradeWithPartner2
		}
	}

	if isSpeciesCannotBeTraded(snap, playerSpecies) {
		return constants.URTradeMsgMonCantBeTraded
	}

	if partnerSpecies == constants.SpeciesEgg {
		if playerSpeciesOrEgg != partnerSpecies {
			return constants.URTradeMsgNotEgg
		}
	} else {
		if entity.GetSpeciesType(snap, playerSpeciesOrEgg, 0) != requestedType &&
			entity.GetSpeciesType(snap, playerSpeciesOrEgg, 1) != requestedType {
			return constants.URTradeMsgNotMonPartnerWants
		}
	}

	if playerSpeciesOrEgg == constants.SpeciesEgg && playerSpeciesOrEgg != partnerSpecies {
		return constants.URTradeMsgMonCantBeTradedNow
	}

	if !player.HasNationalDex {
		if playerSpeciesOrEgg == constants.SpeciesEgg {
			return constants.URTradeMsgEggCantBeTraded
		}
		if !isSpeciesInRegionalDex(snap, playerSpeciesOrEgg, isFRLG) {
			return constants.URTradeMsgMonCantBeTradedNow
		}
		if !isSpeciesInRegionalDex(snap, partnerSpecies, isFRLG) {
			return constants.URTradeMsgPartnersMonCantBeTraded
		}
	}

	if !partner.HasNationalDex && !isSpeciesInRegionalDex(snap, playerSpeciesOrEgg, isFRLG) {
		return constants.URTradeMsgPartnerCantAcceptMon
	}

	return constants.URTradeMsgNone
}

// CanRegisterMonForTradingBoard determina si un Pokémon puede registrarse en el tablero de intercambio
// (PBH: CanRegisterMonForTradingBoard en src/trade.c:2514-2533).
func CanRegisterMonForTradingBoard(
	player LinkPlayerCompat,
	speciesOrEgg, species constants.SpeciesID,
	snap *catalog.CatalogSnapshot,
	isFRLG bool,
) constants.TradeBoardRegisterResult {
	if isSpeciesCannotBeTraded(snap, species) {
		return constants.CantRegisterMon
	}
	if player.HasNationalDex {
		return constants.CanRegisterMon
	}
	if speciesOrEgg == constants.SpeciesEgg {
		return constants.CantRegisterEgg
	}
	if isSpeciesInRegionalDex(snap, speciesOrEgg, isFRLG) {
		return constants.CanRegisterMon
	}
	return constants.CantRegisterMonNow
}

// CanSpinTradeMon evalúa la elegibilidad de un Pokémon para Spin Trade (PBH: CanSpinTradeMon en src/trade.c:2537-2598).
func CanSpinTradeMon(
	party []entity.Pokemon,
	partyCount int,
	monIdx int,
	players []LinkPlayerCompat,
	snap *catalog.CatalogSnapshot,
	isFRLG bool,
) constants.TradeEligibility {
	if monIdx < 0 || monIdx >= partyCount || partyCount > len(party) || partyCount > constants.PartySize {
		return constants.CantTradeInvalidMon
	}

	var speciesArr [constants.PartySize]constants.SpeciesID
	for i := 0; i < partyCount; i++ {
		sp := party[i].Box.SpeciesOrEgg()
		if sp == constants.SpeciesEgg {
			sp = constants.SpeciesNone
		}
		speciesArr[i] = sp
	}

	versions := 0
	for _, pl := range players {
		if pl.Version == constants.VersionFireRed || pl.Version == constants.VersionLeafGreen {
			versions = 0
		} else {
			versions |= 1
		}
	}

	canTradeAnyMon := true
	for _, pl := range players {
		if !pl.HasNationalDex && (pl.ProgressFlags&0xF) == 0 {
			canTradeAnyMon = false
		}
		if versions != 0 && (pl.ProgressFlags/16) != 0 {
			canTradeAnyMon = false
		}
	}

	if !canTradeAnyMon {
		if !isSpeciesInRegionalDex(snap, speciesArr[monIdx], isFRLG) {
			return constants.CantTradeNational
		}
		if speciesArr[monIdx] == constants.SpeciesNone {
			return constants.CantTradeEggYet
		}
	}

	var numMonsLeft uint32
	for i := 0; i < partyCount; i++ {
		if i != monIdx {
			numMonsLeft += uint32(speciesArr[i])
		}
	}
	if numMonsLeft == 0 {
		return constants.CantTradeLastMon
	}
	return constants.CanTradeMon
}

// --- Ejecución atómica del intercambio (PBH: TradeMons + UpdatePokedexForReceivedMon + EVO_MODE_TRADE) ---

// TradeExecutionContext agrupa las dependencias autoritativas para ejecutar TradeMons.
type TradeExecutionContext struct {
	Snap            *catalog.CatalogSnapshot
	EvoCtx          entity.EvolutionContext
	BattleCfg       config.BattleConfig
	PlayerName      string
	PlayerTrainerID [constants.TrainerIDLength]uint8
	MailStorage     *entity.MailStorage
	Pokedex         *pokedex.State
	Storage         *storage.PokemonStorage // requerido si FromPC == true
}

// TradeResult resume el resultado autoritativo de ExecuteTradeSwap.
type TradeResult struct {
	Swapped          bool
	SentToPC         bool
	PCBoxID          uint8
	PCBoxPos         uint8
	EvoTargetSpecies constants.SpeciesID // distinto de SpeciesNone si disparó EVO_MODE_TRADE
}

// ExecuteTradeSwap realiza el intercambio atómico entre playerMon y partnerMon replicando TradeMons
// (src/trade.c:3036-3081, 3829-3835):
//   - Limpia la carta del Pokémon enviado en el almacén del jugador.
//   - Intercambia ambos Pokémon.
//   - Reinicia la amistad del Pokémon recibido a 70 (salvo si es Huevo).
//   - Entrega la carta recibida (al Pokémon si está en equipo, o al PC si fromPC).
//   - Registra visto y capturado en la Pokédex si no es Huevo.
//   - Si fromPC, copia el Pokémon recibido al PC.
//   - Evalúa EVO_MODE_TRADE (incluyendo evoluciones cruzadas como Karrablast/Shelmet pasando partnerMon como TradePartner).
func ExecuteTradeSwap(
	playerMon *entity.Pokemon,
	partnerMon *entity.Pokemon,
	partnerMail *entity.Mail,
	fromPC bool,
	ctx TradeExecutionContext,
) TradeResult {
	if playerMon == nil || partnerMon == nil {
		return TradeResult{}
	}

	playerMailIdx := playerMon.Mail
	if playerMailIdx != constants.MailNone && ctx.MailStorage != nil && int(playerMailIdx) < len(ctx.MailStorage) {
		entity.ClearMail(&ctx.MailStorage[playerMailIdx])
	}

	*playerMon, *partnerMon = *partnerMon, *playerMon

	// Amistad por defecto al recibir por intercambio = 70 (no tocar Huevos, que usan Friendship para ciclos).
	if !playerMon.Box.IsEgg {
		playerMon.Box.Friendship = 70
	}

	if partnerMail != nil && partnerMail.ItemID != constants.ItemNone && ctx.MailStorage != nil {
		if fromPC {
			entity.SaveMailToPC(ctx.MailStorage, *partnerMail)
			entity.TakeMailFromMon(ctx.MailStorage, playerMon)
		} else {
			entity.GiveMailToMon(ctx.MailStorage, playerMon, *partnerMail, ctx.PlayerName, ctx.PlayerTrainerID)
		}
	}

	// UpdatePokedexForReceivedMon
	if ctx.Pokedex != nil && !playerMon.Box.IsEgg {
		dexNum := entity.SpeciesToNationalPokedexNum(ctx.Snap, playerMon.Box.EffectiveSpecies())
		ctx.Pokedex.GetSetFlag(dexNum, constants.FlagSetSeen)
		ctx.Pokedex.HandleSetFlag(ctx.Snap, dexNum, constants.FlagSetCaught, playerMon.Box.Personality)
	}

	res := TradeResult{Swapped: true}
	if fromPC && ctx.Storage != nil {
		giveRes, boxID, boxPos := ctx.Storage.CopyMonToPCFromCurrentBox(playerMon, ctx.Snap)
		if giveRes == constants.MonGivenToPC {
			res.SentToPC = true
			res.PCBoxID = boxID
			res.PCBoxPos = boxPos
		}
	}

	// Evaluar evolución por intercambio (EVO_MODE_TRADE; partnerMon contiene el Pokémon que enviamos)
	if ctx.Snap != nil {
		evoCtx := ctx.EvoCtx
		evoCtx.Snap = ctx.Snap
		evoCtx.TradePartner = partnerMon
		target := entity.GetEvolutionTargetSpecies(playerMon, constants.EvoModeTrade, uint16(constants.ItemNone), nil, constants.CheckEvo, evoCtx)
		if target != constants.SpeciesNone {
			entity.GetEvolutionTargetSpecies(playerMon, constants.EvoModeTrade, uint16(constants.ItemNone), nil, constants.DoEvo, evoCtx)
			res.EvoTargetSpecies = target
		}
	}

	return res
}
