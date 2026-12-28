// PBH Ref: include/pokemon.h, src/pokemon.c (amistad, EVs, subida de nivel, evolución y cambios de forma)
package entity

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
)

var friendshipEventModifiers = [10][3]int8{
	constants.FriendshipEventGrowLevel:     {5, 3, 2},
	constants.FriendshipEventVitamin:       {5, 3, 2},
	constants.FriendshipEventBattleItem:    {1, 1, 0},
	constants.FriendshipEventLeagueBattle:  {3, 2, 1},
	constants.FriendshipEventLearnTMHM:     {1, 1, 0},
	constants.FriendshipEventWalking:       {1, 1, 1},
	constants.FriendshipEventFaintSmall:    {-1, -1, -1},
	constants.FriendshipEventFaintFieldPsn: {-5, -5, -10},
	constants.FriendshipEventFaintLarge:    {-5, -5, -10},
	constants.FriendshipEventMassage:       {3, 3, 3},
}

// FriendshipEventModifiers devuelve una copia de los cambios de amistad para los 3 rangos (PBH: sFriendshipEventModifiers).
func FriendshipEventModifiers() [10][3]int8 {
	return friendshipEventModifiers
}

// FriendshipContext aporta el contexto de batalla/overworld requerido por AdjustFriendship sin globales.
type FriendshipContext struct {
	SkipFriendshipChange bool
	CurrentMapSec        uint8
	BattleTypeFlags      constants.BattleType
	OpponentTrainerClass constants.TrainerClassID
	EnigmaHoldEffect     constants.HoldEffect
}

func resolveHeldItemHoldEffect(snap *catalog.CatalogSnapshot, heldItem constants.Item, enigmaHoldEffect constants.HoldEffect) constants.HoldEffect {
	if heldItem == constants.ItemEnigmaBerryEReader {
		return enigmaHoldEffect
	}
	if snap == nil {
		return constants.HoldEffectNone
	}
	return snap.Items[heldItem].HoldEffect
}

// CalculateFriendshipBonuses calcula el cambio de amistad ajustado por Cascabel Alivio, Lujo Ball y mapa de encuentro
// (PBH: CalculateFriendshipBonuses). Nota: en PBH el parámetro modifier es firmado en llamadas y se convierte a int.
func CalculateFriendshipBonuses(mon *Pokemon, modifier int32, itemHoldEffect constants.HoldEffect, currentMapSec uint8) int32 {
	var bonus int32
	if modifier > 0 && itemHoldEffect == constants.HoldEffectFriendshipUp {
		bonus += (150 * modifier) / 100
	} else {
		bonus += modifier
	}

	if modifier == 0 || mon == nil {
		return bonus
	}

	if mon.Box.Pokeball == constants.BallLuxury {
		bonus += constants.ItemFriendshipLuxuryBonus
	}
	if mon.Box.MetLocation == currentMapSec {
		bonus += constants.ItemFriendshipMapsecBonus
	}
	return bonus
}

// AdjustFriendship actualiza la amistad de un Pokémon ante un evento (PBH: AdjustFriendship).
func AdjustFriendship(r *rng.RNG, mon *Pokemon, event constants.FriendshipEvent, snap *catalog.CatalogSnapshot, ctx FriendshipContext) {
	if mon == nil || ctx.SkipFriendshipChange || int(event) >= len(friendshipEventModifiers) {
		return
	}

	species := mon.Box.SpeciesOrEgg()
	if species == constants.SpeciesNone || species == constants.SpeciesEgg {
		return
	}

	holdEffect := resolveHeldItemHoldEffect(snap, mon.Box.HeldItem, ctx.EnigmaHoldEffect)

	friendship := int32(mon.Box.Friendship)
	friendshipLevel := 0
	if friendship > 99 {
		friendshipLevel++
	}
	if friendship > 199 {
		friendshipLevel++
	}

	if event == constants.FriendshipEventWalking {
		// 50% de probabilidad cada 128 pasos
		if r.Random()&1 != 0 {
			return
		}
	}
	if event == constants.FriendshipEventLeagueBattle {
		if ctx.BattleTypeFlags&constants.BattleTypeTrainer == 0 {
			return
		}
		if ctx.OpponentTrainerClass != constants.TrainerClassLeader &&
			ctx.OpponentTrainerClass != constants.TrainerClassEliteFour &&
			ctx.OpponentTrainerClass != constants.TrainerClassChampion {
			return
		}
	}

	mod := int32(friendshipEventModifiers[event][friendshipLevel])
	friendship += CalculateFriendshipBonuses(mon, mod, holdEffect, ctx.CurrentMapSec)

	if friendship < 0 {
		friendship = 0
	}
	if friendship > constants.MaxFriendship {
		friendship = constants.MaxFriendship
	}
	mon.Box.Friendship = uint8(friendship)
}

// GetMonFriendshipScore clasifica la amistad del Pokémon en su rango (PBH: GetMonFriendshipScore).
func GetMonFriendshipScore(mon *Pokemon) constants.FriendshipTier {
	if mon == nil {
		return constants.FriendshipNone
	}
	score := mon.Box.Friendship
	switch {
	case score == constants.MaxFriendship:
		return constants.FriendshipMax
	case score >= 200:
		return constants.Friendship200To254
	case score >= 150:
		return constants.Friendship150To199
	case score >= 100:
		return constants.Friendship100To149
	case score >= 50:
		return constants.Friendship50To99
	case score >= 1:
		return constants.Friendship1To49
	default:
		return constants.FriendshipNone
	}
}

// GetMonAffectionHearts devuelve el número de corazones de afecto derivados de la amistad (PBH: GetMonAffectionHearts).
func GetMonAffectionHearts(mon *Pokemon) constants.AffectionHearts {
	if mon == nil {
		return constants.AffectionNoHearts
	}
	f := mon.Box.Friendship
	switch {
	case f == constants.MaxFriendship:
		return constants.AffectionFiveHearts
	case f >= 220:
		return constants.AffectionFourHearts
	case f >= 180:
		return constants.AffectionThreeHearts
	case f >= 130:
		return constants.AffectionTwoHearts
	case f >= 80:
		return constants.AffectionOneHeart
	default:
		return constants.AffectionNoHearts
	}
}

// GetFlavorRelationByPersonality devuelve +1 (favorito), 0 (neutro) o -1 (rechazado) para el sabor dado (PBH: GetFlavorRelationByPersonality).
func GetFlavorRelationByPersonality(personality uint32, flavor constants.Flavor) int8 {
	if flavor >= constants.FlavorCount {
		return 0
	}
	nature := GetNatureFromPersonality(personality)
	return pokeblockFlavorCompatibilityTable[int(nature)*int(constants.FlavorCount)+int(flavor)]
}

// GetMonFlavorRelation devuelve la relación de sabor del Pokémon según su naturaleza base (PBH: GetMonFlavorRelation).
func GetMonFlavorRelation(mon *Pokemon, flavor constants.Flavor) int8 {
	if mon == nil {
		return 0
	}
	return GetFlavorRelationByPersonality(mon.Box.Personality, flavor)
}

// IsOtherTrainer compara un OT ID y nombre con los del jugador actual (PBH: IsOtherTrainer).
func IsOtherTrainer(otID uint32, otName string, playerOTID uint32, playerName string) bool {
	if otID == playerOTID {
		return otName != playerName
	}
	return true
}

// IsTradedMon indica si el Pokémon pertenece a un entrenador distinto al jugador actual (PBH: IsTradedMon).
func IsTradedMon(mon *Pokemon, playerOTID uint32, playerName string) bool {
	if mon == nil {
		return false
	}
	return IsOtherTrainer(mon.Box.OTID, mon.Box.OTName, playerOTID, playerName)
}

// --- EVs y subida de nivel ---

// GetBoxMonEVCount devuelve la suma de EVs de las 6 estadísticas de un BoxPokemon.
func GetBoxMonEVCount(boxMon *BoxPokemon) uint16 {
	if boxMon == nil {
		return 0
	}
	var count uint16
	for i := 0; i < int(constants.NumStats); i++ {
		count += uint16(boxMon.EVs[i])
	}
	return count
}

// GetMonEVCount devuelve la suma total de EVs de un Pokemon (PBH: GetMonEVCount).
func GetMonEVCount(mon *Pokemon) uint16 {
	if mon == nil {
		return 0
	}
	return GetBoxMonEVCount(&mon.Box)
}

// MonGainEVs aplica la ganancia de EVs tras derrotar a defeatedSpecies,
// respetando Pokérus (x2), Objetos Recios (+bonus), Vestidura (x2), currentEVCap y MaxPerStatEVs (PBH: MonGainEVs).
func MonGainEVs(
	mon *Pokemon,
	defeatedSpecies constants.SpeciesID,
	snap *catalog.CatalogSnapshot,
	currentEVCap uint32,
	pokeCfg config.PokemonConfig,
	pokerusCfg config.PokerusConfig,
	pokerusOverrides *config.GenChanges,
	enigmaHoldEffect constants.HoldEffect,
) {
	if mon == nil {
		return
	}

	heldItem := mon.Box.HeldItem
	holdEffect := resolveHeldItemHoldEffect(snap, heldItem, enigmaHoldEffect)
	var powerStat uint16
	var powerBonus uint8
	if snap != nil {
		itemInfo := snap.Items[heldItem]
		powerStat = itemInfo.SecondaryID
		powerBonus = itemInfo.HoldEffectParam
	}

	totalEVs := uint32(GetMonEVCount(mon))
	maxPerStat := uint32(constants.MaxPerStatEVs(pokeCfg.EVCap))
	defeated := getSpeciesInfo(snap, defeatedSpecies)

	var evYields = [constants.NumStats]uint8{
		constants.StatHP:    defeated.EVYieldHP,
		constants.StatAtk:   defeated.EVYieldAttack,
		constants.StatDef:   defeated.EVYieldDefense,
		constants.StatSpeed: defeated.EVYieldSpeed,
		constants.StatSpAtk: defeated.EVYieldSpAttack,
		constants.StatSpDef: defeated.EVYieldSpDefense,
	}

	for i := constants.Stat(0); i < constants.NumStats; i++ {
		if totalEVs >= currentEVCap {
			break
		}

		multiplier := uint32(1)
		if CheckMonHasHadPokerus(mon, pokerusCfg, pokerusOverrides) {
			multiplier = 2
		}

		var evIncrease uint32
		if holdEffect == constants.HoldEffectPowerItem && powerStat == uint16(i) {
			evIncrease = (uint32(evYields[i]) + uint32(powerBonus)) * multiplier
		} else {
			evIncrease = uint32(evYields[i]) * multiplier
		}

		if holdEffect == constants.HoldEffectMachoBrace {
			evIncrease *= 2
		}

		if totalEVs+evIncrease > currentEVCap {
			evIncrease = currentEVCap - totalEVs
		}
		if uint32(mon.Box.EVs[i]) >= maxPerStat {
			evIncrease = 0
		} else if uint32(mon.Box.EVs[i])+evIncrease > maxPerStat {
			evIncrease = maxPerStat - uint32(mon.Box.EVs[i])
		}

		mon.Box.EVs[i] += uint8(evIncrease)
		totalEVs += evIncrease
	}
}

// TryIncrementMonLevel sube en 1 el nivel del Pokémon si su experiencia alcanza el siguiente nivel
// sin superar currentLevelCap (PBH: TryIncrementMonLevel).
func TryIncrementMonLevel(mon *Pokemon, snap *catalog.CatalogSnapshot, currentLevelCap uint32) bool {
	if mon == nil {
		return false
	}
	species := mon.Box.EffectiveSpecies()
	nextLevel := uint32(mon.Level) + 1
	expPoints := mon.Box.Experience

	maxExp := expForLevel(snap, species, constants.MaxLevel)
	if expPoints > maxExp {
		expPoints = maxExp
		mon.Box.Experience = expPoints
	}

	if nextLevel > currentLevelCap || nextLevel > constants.MaxLevel || expPoints < expForLevel(snap, species, uint8(nextLevel)) {
		return false
	}
	mon.Level = uint8(nextLevel)
	return true
}

// --- Evolución ---

// EvolutionContext contiene todo el entorno requerido para evaluar las 35 condiciones adicionales de evolución
// sin globales mutables (PBH: DoesMonMeetAdditionalConditions / GetEvolutionTargetSpecies).
type EvolutionContext struct {
	Snap              *catalog.CatalogSnapshot
	PokeCfg           config.PokemonConfig
	Party             []Pokemon
	TradePartner      *Pokemon
	PartyID           uint32 // constants.PartySize si no aplica
	PartyCriticalHits []uint8
	CurrentMapGroup   uint8
	CurrentMapNum     uint8
	CurrentMapSec     uint8
	TimeOfDay         constants.TimeOfDay
	Weather           constants.Weather
	Region            constants.Region
	FollowerSteps     uint16
	FirstLiveMon      *Pokemon
	SpinDirection     constants.EvoSpinDirection
	EnigmaHoldEffect  constants.HoldEffect
	HasBagItem        func(item constants.Item, count uint16) bool
	RemoveBagItem     func(item constants.Item, count uint16) bool
}

func getSpeciesEvolutions(snap *catalog.CatalogSnapshot, species constants.SpeciesID) []model.Evolution {
	if snap == nil {
		return nil
	}
	s := SanitizeSpeciesID(snap, species)
	if evos := snap.Species[s].Evolutions; len(evos) > 0 {
		return evos
	}
	return snap.Species[constants.SpeciesNone].Evolutions
}

// DoesMonMeetAdditionalConditions evalúa todas las condiciones adicionales de una evolución
// y consume el objeto equipado/de bolsa cuando evoState == DoEvo (PBH: DoesMonMeetAdditionalConditions).
func DoesMonMeetAdditionalConditions(
	mon *Pokemon,
	params []model.EvolutionParam,
	canStopEvo *bool,
	evoState constants.EvoState,
	ctx EvolutionContext,
) bool {
	if mon == nil {
		return false
	}

	heldItem := mon.Box.HeldItem
	gender := GetMonGender(ctx.Snap, mon)
	friendship := uint16(mon.Box.Friendship)
	attack := mon.Attack
	defense := mon.Defense
	personality := mon.Box.Personality
	upperPersonality := uint16(personality >> 16)
	nature := GetNature(mon)
	evolutionTracker := mon.Box.EvolutionTracker

	partnerSpecies := constants.SpeciesNone
	partnerHoldEffect := constants.HoldEffectNone
	if ctx.TradePartner != nil {
		partnerSpecies = ctx.TradePartner.Box.EffectiveSpecies()
		partnerHoldEffect = resolveHeldItemHoldEffect(ctx.Snap, ctx.TradePartner.Box.HeldItem, ctx.EnigmaHoldEffect)
	}

	removeHoldItem := false
	removeBagItem := constants.ItemNone
	var removeBagItemCount uint16

	for _, p := range params {
		if p.Condition == constants.ConditionsEnd {
			break
		}
		currentCondition := false

		switch p.Condition {
		// Gen 2
		case constants.IfGender:
			currentCondition = uint16(gender) == p.Arg1
		case constants.IfMinFriendship:
			currentCondition = friendship >= p.Arg1
		case constants.IfAtkGtDef:
			currentCondition = attack > defense
		case constants.IfAtkEqDef:
			currentCondition = attack == defense
		case constants.IfAtkLtDef:
			currentCondition = attack < defense
		case constants.IfTime:
			currentCondition = uint16(ctx.TimeOfDay) == p.Arg1
		case constants.IfNotTime:
			currentCondition = uint16(ctx.TimeOfDay) != p.Arg1
		case constants.IfHoldItem:
			if heldItem == constants.Item(p.Arg1) {
				currentCondition = true
				removeHoldItem = true
			}

		// Gen 3
		case constants.IfPIDUpperModulo10Gt:
			currentCondition = (upperPersonality % 10) > p.Arg1
		case constants.IfPIDUpperModulo10Eq:
			currentCondition = (upperPersonality % 10) == p.Arg1
		case constants.IfPIDUpperModulo10Lt:
			currentCondition = (upperPersonality % 10) < p.Arg1
		case constants.IfMinBeauty:
			currentCondition = uint16(mon.Box.Beauty) >= p.Arg1
		case constants.IfMinCoolness:
			currentCondition = uint16(mon.Box.Cool) >= p.Arg1
		case constants.IfMinSmartness:
			currentCondition = uint16(mon.Box.Smart) >= p.Arg1
		case constants.IfMinToughness:
			currentCondition = uint16(mon.Box.Tough) >= p.Arg1
		case constants.IfMinCuteness:
			currentCondition = uint16(mon.Box.Cute) >= p.Arg1

		// Gen 4
		case constants.IfSpeciesInParty:
			limit := min(len(ctx.Party), constants.PartySize)
			for j := 0; j < limit; j++ {
				if ctx.Party[j].Box.EffectiveSpecies() == constants.SpeciesID(p.Arg1) {
					currentCondition = true
					break
				}
			}
		case constants.IfInMap:
			currentMap := (uint16(ctx.CurrentMapGroup) << 8) | uint16(ctx.CurrentMapNum)
			currentCondition = p.Arg1 == currentMap
		case constants.IfInMapsec:
			currentCondition = uint16(ctx.CurrentMapSec) == p.Arg1
		case constants.IfKnowsMove:
			currentCondition = MonKnowsMove(mon, constants.Move(p.Arg1))

		// Gen 5
		case constants.IfTradePartnerSpecies:
			currentCondition = constants.SpeciesID(p.Arg1) == partnerSpecies && partnerHoldEffect != constants.HoldEffectPreventEvolve

		// Gen 6
		case constants.IfTypeInParty:
			limit := min(len(ctx.Party), constants.PartySize)
			targetType := constants.Type(p.Arg1)
			for j := 0; j < limit; j++ {
				sp := ctx.Party[j].Box.EffectiveSpecies()
				if GetSpeciesType(ctx.Snap, sp, 0) == targetType || GetSpeciesType(ctx.Snap, sp, 1) == targetType {
					currentCondition = true
					break
				}
			}
		case constants.IfWeather:
			targetWeather := constants.Weather(p.Arg1)
			if targetWeather == constants.WeatherRain {
				currentCondition = ctx.Weather == constants.WeatherRain ||
					ctx.Weather == constants.WeatherRainThunderstorm ||
					ctx.Weather == constants.WeatherDownpour
			} else if targetWeather == constants.WeatherFog {
				currentCondition = ctx.Weather == constants.WeatherFogDiagonal ||
					ctx.Weather == constants.WeatherFogHorizontal
			} else {
				currentCondition = ctx.Weather == targetWeather
			}
		case constants.IfKnowsMoveType:
			targetType := constants.Type(p.Arg1)
			for j := 0; j < constants.MaxMonMoves; j++ {
				if ctx.Snap.GetMoveType(mon.Box.Moves[j]) == targetType {
					currentCondition = true
					break
				}
			}

		// Gen 8
		case constants.IfNature:
			currentCondition = nature == constants.Nature(p.Arg1)
		case constants.IfAmpedNature:
			switch nature {
			case constants.NatureHardy, constants.NatureBrave, constants.NatureAdamant,
				constants.NatureNaughty, constants.NatureDocile, constants.NatureImpish,
				constants.NatureLax, constants.NatureHasty, constants.NatureJolly,
				constants.NatureNaive, constants.NatureRash, constants.NatureSassy,
				constants.NatureQuirky:
				currentCondition = true
			}
		case constants.IfLowKeyNature:
			switch nature {
			case constants.NatureLonely, constants.NatureBold, constants.NatureRelaxed,
				constants.NatureTimid, constants.NatureSerious, constants.NatureModest,
				constants.NatureMild, constants.NatureQuiet, constants.NatureBashful,
				constants.NatureCalm, constants.NatureGentle, constants.NatureCareful:
				currentCondition = true
			}
		case constants.IfRecoilDamageGe:
			currentCondition = evolutionTracker >= p.Arg1
		case constants.IfCurrentDamageGe:
			currentCondition = mon.HP != 0 && mon.MaxHP >= mon.HP && (mon.MaxHP-mon.HP) >= p.Arg1
		case constants.IfCriticalHitsGe:
			if ctx.PartyID != constants.PartySize && int(ctx.PartyID) < len(ctx.PartyCriticalHits) {
				currentCondition = uint16(ctx.PartyCriticalHits[ctx.PartyID]) >= p.Arg1
			}
		case constants.IfUsedMoveXTimes:
			currentCondition = evolutionTracker >= p.Arg2

		// Gen 9
		case constants.IfDefeatXWithItems:
			currentCondition = evolutionTracker >= p.Arg3
		case constants.IfPIDModulo100Gt:
			currentCondition = (personality % 100) > uint32(p.Arg1)
		case constants.IfPIDModulo100Eq:
			currentCondition = (personality % 100) == uint32(p.Arg1)
		case constants.IfPIDModulo100Lt:
			currentCondition = (personality % 100) < uint32(p.Arg1)
		case constants.IfMinOverworldSteps:
			currentCondition = mon == ctx.FirstLiveMon && ctx.FollowerSteps >= p.Arg1
		case constants.IfBagItemCount:
			if ctx.HasBagItem != nil && ctx.HasBagItem(constants.Item(p.Arg1), p.Arg2) {
				currentCondition = true
				removeBagItem = constants.Item(p.Arg1)
				removeBagItemCount = p.Arg2
				if canStopEvo != nil {
					*canStopEvo = false
				}
			}
		case constants.IfRegion:
			currentCondition = ctx.Region == constants.Region(p.Arg1)
		case constants.IfNotRegion:
			currentCondition = ctx.Region != constants.Region(p.Arg1)
		}

		// Nota de fidelidad: replica la posición exacta dentro del bucle en src/pokemon.c.
		if evoState == constants.DoEvo {
			if removeHoldItem {
				mon.Box.HeldItem = constants.ItemNone
			}
			if removeBagItem != constants.ItemNone && ctx.RemoveBagItem != nil {
				ctx.RemoveBagItem(removeBagItem, removeBagItemCount)
			}
		}

		if !currentCondition {
			return false
		}
	}

	return true
}

// GetEvolutionTargetSpecies determina la especie objetivo si el Pokémon cumple los requisitos de evolución
// (PBH: GetEvolutionTargetSpecies).
func GetEvolutionTargetSpecies(
	mon *Pokemon,
	mode constants.EvolutionMode,
	evolutionItem uint16,
	canStopEvo *bool,
	evoState constants.EvoState,
	ctx EvolutionContext,
) constants.SpeciesID {
	if mon == nil {
		return constants.SpeciesNone
	}
	species := mon.Box.EffectiveSpecies()
	level := uint16(mon.Level)
	evolutions := getSpeciesEvolutions(ctx.Snap, species)
	if len(evolutions) == 0 {
		return constants.SpeciesNone
	}

	holdEffect := resolveHeldItemHoldEffect(ctx.Snap, mon.Box.HeldItem, ctx.EnigmaHoldEffect)
	if holdEffect == constants.HoldEffectPreventEvolve &&
		mode != constants.EvoModeItemCheck &&
		(ctx.PokeCfg.KadabraEverstone < constants.Gen4 || species != constants.SpeciesKadabra) {
		return constants.SpeciesNone
	}

	targetSpecies := constants.SpeciesNone
	evalCtx := ctx
	evalCtx.PartyID = constants.PartySize

	switch mode {
	case constants.EvoModeNormal, constants.EvoModeBattleOnly:
		evalCtx.TradePartner = nil
		for _, evo := range evolutions {
			if uint16(evo.Method) == constants.EvolutionsEnd {
				break
			}
			if SanitizeSpeciesID(ctx.Snap, evo.TargetSpecies) == constants.SpeciesNone {
				continue
			}
			conditionsMet := false
			switch evo.Method {
			case constants.EvoLevel:
				conditionsMet = evo.Param <= level
			case constants.EvoLevelBattleOnly:
				conditionsMet = mode == constants.EvoModeBattleOnly && evo.Param <= level
			}
			if conditionsMet && DoesMonMeetAdditionalConditions(mon, evo.Params, canStopEvo, evoState, evalCtx) {
				targetSpecies = evo.TargetSpecies
				break
			}
		}

	case constants.EvoModeTrade:
		for _, evo := range evolutions {
			if uint16(evo.Method) == constants.EvolutionsEnd {
				break
			}
			if SanitizeSpeciesID(ctx.Snap, evo.TargetSpecies) == constants.SpeciesNone {
				continue
			}
			if evo.Method == constants.EvoTrade && DoesMonMeetAdditionalConditions(mon, evo.Params, canStopEvo, evoState, evalCtx) {
				targetSpecies = evo.TargetSpecies
				break
			}
		}

	case constants.EvoModeItemUse, constants.EvoModeItemCheck:
		evalCtx.TradePartner = nil
		for _, evo := range evolutions {
			if uint16(evo.Method) == constants.EvolutionsEnd {
				break
			}
			if SanitizeSpeciesID(ctx.Snap, evo.TargetSpecies) == constants.SpeciesNone {
				continue
			}
			if evo.Method == constants.EvoItem && evo.Param == evolutionItem &&
				DoesMonMeetAdditionalConditions(mon, evo.Params, canStopEvo, evoState, evalCtx) {
				targetSpecies = evo.TargetSpecies
				if canStopEvo != nil {
					*canStopEvo = false
				}
				break
			}
		}

	case constants.EvoModeBattleSpecial:
		evalCtx.TradePartner = nil
		evalCtx.PartyID = uint32(evolutionItem)
		for _, evo := range evolutions {
			if uint16(evo.Method) == constants.EvolutionsEnd {
				break
			}
			if SanitizeSpeciesID(ctx.Snap, evo.TargetSpecies) == constants.SpeciesNone {
				continue
			}
			if evo.Method == constants.EvoBattleEnd && DoesMonMeetAdditionalConditions(mon, evo.Params, canStopEvo, evoState, evalCtx) {
				targetSpecies = evo.TargetSpecies
				break
			}
		}

	case constants.EvoModeOverworldSpecial:
		evalCtx.TradePartner = nil
		for _, evo := range evolutions {
			if uint16(evo.Method) == constants.EvolutionsEnd {
				break
			}
			if SanitizeSpeciesID(ctx.Snap, evo.TargetSpecies) == constants.SpeciesNone {
				continue
			}
			if evo.Method == constants.EvoSpin && uint16(ctx.SpinDirection) == evo.Param &&
				DoesMonMeetAdditionalConditions(mon, evo.Params, canStopEvo, evoState, evalCtx) {
				targetSpecies = evo.TargetSpecies
				break
			}
		}

	case constants.EvoModeScriptTrigger:
		evalCtx.TradePartner = nil
		for _, evo := range evolutions {
			if uint16(evo.Method) == constants.EvolutionsEnd {
				break
			}
			if SanitizeSpeciesID(ctx.Snap, evo.TargetSpecies) == constants.SpeciesNone {
				continue
			}
			if evo.Method != constants.EvoScriptTrigger {
				continue
			}
			if DoesMonMeetAdditionalConditions(mon, evo.Params, canStopEvo, evoState, evalCtx) {
				targetSpecies = evo.TargetSpecies
				break
			}
		}
	}

	// Pikachu, Meowth, Eevee y Duraludon con Factor Gigamax no evolucionan si su evolución no tiene forma G-Max.
	if mon.Box.GigantamaxFactor &&
		GetGMaxTargetSpecies(ctx.Snap, species) != species &&
		GetGMaxTargetSpecies(ctx.Snap, targetSpecies) == targetSpecies {
		return constants.SpeciesNone
	}

	return targetSpecies
}

// IsMonPastEvolutionLevel comprueba si el Pokémon ya alcanzó el nivel de alguna evolución EVO_LEVEL (PBH: IsMonPastEvolutionLevel).
func IsMonPastEvolutionLevel(mon *Pokemon, snap *catalog.CatalogSnapshot) bool {
	if mon == nil {
		return false
	}
	species := mon.Box.EffectiveSpecies()
	level := uint16(mon.Level)
	for _, evo := range getSpeciesEvolutions(snap, species) {
		if uint16(evo.Method) == constants.EvolutionsEnd {
			break
		}
		if SanitizeSpeciesID(snap, evo.TargetSpecies) == constants.SpeciesNone {
			continue
		}
		if evo.Method == constants.EvoLevel && evo.Param <= level {
			return true
		}
	}
	return false
}

// EvolutionRenameMon actualiza el apodo al nombre de newSpecies si el Pokémon no tenía apodo personalizado
// y coincide con el idioma del juego (PBH: EvolutionRenameMon).
func EvolutionRenameMon(mon *Pokemon, oldSpecies, newSpecies constants.SpeciesID, snap *catalog.CatalogSnapshot, gameLanguage constants.Language) {
	if mon == nil {
		return
	}
	if mon.Box.Language == gameLanguage && mon.Box.Nickname == GetSpeciesName(snap, oldSpecies) {
		mon.Box.Nickname = GetSpeciesName(snap, newSpecies)
	}
}

// GetSpeciesPreEvolution busca la preevolución directa de species en el catálogo (PBH: GetSpeciesPreEvolution).
func GetSpeciesPreEvolution(snap *catalog.CatalogSnapshot, species constants.SpeciesID) constants.SpeciesID {
	if snap == nil {
		return constants.SpeciesNone
	}
	for candidate := constants.SpeciesBulbasaur; candidate < constants.NumSpecies; candidate++ {
		if !IsSpeciesEnabled(snap, candidate) {
			continue
		}
		for _, evo := range getSpeciesEvolutions(snap, candidate) {
			if uint16(evo.Method) == constants.EvolutionsEnd {
				break
			}
			if SanitizeSpeciesID(snap, evo.TargetSpecies) == species {
				return candidate
			}
		}
	}
	return constants.SpeciesNone
}

// --- Cambios de forma y formas regionales ---

func getSpeciesFormTable(snap *catalog.CatalogSnapshot, species constants.SpeciesID) []constants.SpeciesID {
	if snap == nil {
		return nil
	}
	s := SanitizeSpeciesID(snap, species)
	if tbl := snap.Species[s].FormSpeciesIDs; len(tbl) > 0 {
		return tbl
	}
	return snap.Species[constants.SpeciesNone].FormSpeciesIDs
}

func getSpeciesFormChanges(snap *catalog.CatalogSnapshot, species constants.SpeciesID) []model.FormChange {
	if snap == nil {
		return nil
	}
	s := SanitizeSpeciesID(snap, species)
	if tbl := snap.Species[s].FormChangeTable; len(tbl) > 0 {
		return tbl
	}
	return snap.Species[constants.SpeciesNone].FormChangeTable
}

// GetFormSpeciesID devuelve la SpeciesID de la forma formID en la tabla de formas de speciesID (PBH: GetFormSpeciesId).
func GetFormSpeciesID(snap *catalog.CatalogSnapshot, speciesID constants.SpeciesID, formID uint8) constants.SpeciesID {
	tbl := getSpeciesFormTable(snap, speciesID)
	if int(formID) < len(tbl) && uint16(tbl[formID]) != FormSpeciesEnd {
		return tbl[formID]
	}
	return speciesID
}

// GetBaseSpeciesID devuelve la forma base (índice 0) de speciesID (PBH: GET_BASE_SPECIES_ID).
func GetBaseSpeciesID(snap *catalog.CatalogSnapshot, speciesID constants.SpeciesID) constants.SpeciesID {
	return GetFormSpeciesID(snap, speciesID, 0)
}

// GetFormIDFromFormSpeciesID devuelve el índice de forma correspondiente a formSpeciesID (PBH: GetFormIdFromFormSpeciesId).
func GetFormIDFromFormSpeciesID(snap *catalog.CatalogSnapshot, formSpeciesID constants.SpeciesID) uint8 {
	tbl := getSpeciesFormTable(snap, formSpeciesID)
	for i, sp := range tbl {
		if uint16(sp) == FormSpeciesEnd {
			return uint8(i)
		}
		if sp == formSpeciesID {
			return uint8(i)
		}
	}
	return uint8(len(tbl))
}

// GetGMaxTargetSpecies devuelve la forma Gigamax asociada a species si existe (PBH: GetGMaxTargetSpecies).
func GetGMaxTargetSpecies(snap *catalog.CatalogSnapshot, species constants.SpeciesID) constants.SpeciesID {
	for _, fc := range getSpeciesFormChanges(snap, species) {
		if fc.Method == constants.FormChangeTerminator {
			break
		}
		if fc.Method == constants.FormChangeBattleGigantamax {
			return fc.TargetSpecies
		}
	}
	return species
}

// FormChangeEnv proporciona el contexto externo necesario para GetFormChangeTargetSpeciesInternal sin globales.
type FormChangeEnv struct {
	TimeOfDay          constants.TimeOfDay
	BattleEnvironment  constants.BattleEnvironments
	CurrentMove        constants.Move
	BattleWeather      constants.BattleWeatherFlag
	HasWeatherEffect   bool
	BattleMoveCategory constants.DamageCategory
}

// GetFormChangeTargetSpeciesInternal evalúa la tabla FormChange de ctx.CurrentSpecies (PBH: GetFormChangeTargetSpecies_Internal).
func GetFormChangeTargetSpeciesInternal(snap *catalog.CatalogSnapshot, ctx model.FormChangeContext, env FormChangeEnv) constants.SpeciesID {
	targetSpecies := ctx.CurrentSpecies
	formChanges := getSpeciesFormChanges(snap, ctx.CurrentSpecies)
	if len(formChanges) == 0 {
		return ctx.CurrentSpecies
	}

	for _, fc := range formChanges {
		if fc.Method == constants.FormChangeTerminator {
			break
		}
		if !(ctx.Method == fc.Method && ctx.CurrentSpecies != fc.TargetSpecies) {
			continue
		}

		switch ctx.Method {
		case constants.FormChangeItemHold:
			if (ctx.HeldItem == constants.Item(fc.Param1) || constants.Item(fc.Param1) == constants.ItemNone) &&
				(ctx.Ability == constants.Ability(fc.Param2) || constants.Ability(fc.Param2) == constants.AbilityNone) {
				currentItemForm := false
				for _, other := range formChanges {
					if other.Method == constants.FormChangeTerminator {
						break
					}
					if ctx.CurrentSpecies == other.TargetSpecies &&
						constants.Item(other.Param1) == ctx.HeldItem &&
						constants.Item(other.Param1) != constants.ItemNone {
						currentItemForm = true
						break
					}
				}
				if !currentItemForm {
					targetSpecies = fc.TargetSpecies
				}
			}

		case constants.FormChangeItemUse:
			if ctx.PartyItemUsed == constants.Item(fc.Param1) {
				pass := true
				switch constants.FormChangeItemUseArguments(fc.Param2) {
				case constants.FormChangeDay:
					if env.TimeOfDay == constants.TimeNight {
						pass = false
					}
				case constants.FormChangeNight:
					if env.TimeOfDay != constants.TimeNight {
						pass = false
					}
				}
				if fc.Param3 != uint16(constants.Status1None) && (ctx.Status&uint32(fc.Param3)) != 0 {
					pass = false
				}
				if pass {
					targetSpecies = fc.TargetSpecies
				}
			}

		case constants.FormChangeItemUseMultichoice:
			if ctx.PartyItemUsed == constants.Item(fc.Param1) && ctx.MultichoiceSelection == fc.Param2 {
				targetSpecies = fc.TargetSpecies
			}

		case constants.FormChangeMove:
			if ctx.LearnedMove != constants.Move(fc.Param2) {
				targetSpecies = fc.TargetSpecies
			}

		case constants.FormChangeBeginBattle, constants.FormChangeEndBattle:
			if ctx.HeldItem == constants.Item(fc.Param1) || constants.Item(fc.Param1) == constants.ItemNone {
				targetSpecies = fc.TargetSpecies
			}

		case constants.FormChangeEndBattleEnvironment:
			if env.BattleEnvironment == constants.BattleEnvironments(fc.Param1) {
				targetSpecies = fc.TargetSpecies
			}

		case constants.FormChangeWithdraw,
			constants.FormChangeDeposit,
			constants.FormChangeFaint,
			constants.FormChangeDaysPassed,
			constants.FormChangeBeginWildEncounter:
			targetSpecies = fc.TargetSpecies

		case constants.FormChangeStatus:
			if ctx.Status&uint32(fc.Param1) != 0 {
				targetSpecies = fc.TargetSpecies
			}

		case constants.FormChangeTimeOfDay:
			switch constants.FormChangeItemUseArguments(fc.Param1) {
			case constants.FormChangeDay:
				if env.TimeOfDay != constants.TimeNight {
					targetSpecies = fc.TargetSpecies
				}
			case constants.FormChangeNight:
				if env.TimeOfDay == constants.TimeNight {
					targetSpecies = fc.TargetSpecies
				}
			}

		case constants.FormChangeBattleMegaEvolutionItem,
			constants.FormChangeBattlePrimalReversion,
			constants.FormChangeBattleUltraBurst:
			if ctx.HeldItem == constants.Item(fc.Param1) {
				targetSpecies = fc.TargetSpecies
			}

		case constants.FormChangeBattleMegaEvolutionMove:
			reqMove := constants.Move(fc.Param1)
			if ctx.Moves[0] == reqMove || ctx.Moves[1] == reqMove || ctx.Moves[2] == reqMove || ctx.Moves[3] == reqMove {
				targetSpecies = fc.TargetSpecies
			}

		case constants.FormChangeBattleSwitchOut:
			if constants.Ability(fc.Param1) == ctx.Ability || constants.Ability(fc.Param1) == constants.AbilityNone {
				targetSpecies = fc.TargetSpecies
			}

		case constants.FormChangeBattleHPPercentDuringMove:
			if ctx.Ability == constants.Ability(fc.Param1) && env.CurrentMove == constants.Move(fc.Param4) && ctx.MaxHP > 0 {
				hpCheck := uint32(ctx.HP) * 100 * 100 / uint32(ctx.MaxHP)
				switch constants.FormChangeBattleHPPercentArguments(fc.Param2) {
				case constants.HPHigherThan:
					if hpCheck > uint32(fc.Param3)*100 {
						targetSpecies = fc.TargetSpecies
					}
				case constants.HPLowerEqThan:
					if hpCheck <= uint32(fc.Param3)*100 {
						targetSpecies = fc.TargetSpecies
					}
				}
			}

		case constants.FormChangeBattleHPPercentTurnEnd, constants.FormChangeBattleHPPercentSendOut:
			if ctx.Ability == constants.Ability(fc.Param1) && uint16(ctx.Level) >= fc.Param4 && ctx.MaxHP > 0 {
				hpCheck := uint32(ctx.HP) * 100 * 100 / uint32(ctx.MaxHP)
				switch constants.FormChangeBattleHPPercentArguments(fc.Param2) {
				case constants.HPHigherThan:
					if hpCheck > uint32(fc.Param3)*100 {
						targetSpecies = fc.TargetSpecies
					}
				case constants.HPLowerEqThan:
					if hpCheck <= uint32(fc.Param3)*100 {
						targetSpecies = fc.TargetSpecies
					}
				}
			}

		case constants.FormChangeBattleGigantamax:
			if ctx.GmaxFactor {
				targetSpecies = fc.TargetSpecies
			}

		case constants.FormChangeBattleWeather:
			weatherParam := constants.BattleWeatherFlag(fc.Param1)
			if fc.Param2 != 0 && ctx.Ability != constants.Ability(fc.Param2) && weatherParam == constants.BWeatherNone {
				targetSpecies = fc.TargetSpecies
			} else if !env.HasWeatherEffect && weatherParam == constants.BWeatherNone {
				targetSpecies = fc.TargetSpecies
			} else if ((env.BattleWeather&weatherParam) != 0 && env.HasWeatherEffect) ||
				(env.BattleWeather == constants.BWeatherNone && weatherParam == constants.BWeatherNone) {
				targetSpecies = fc.TargetSpecies
			}

		case constants.FormChangeBattleHitByMoveCategory:
			if ctx.Ability == constants.Ability(fc.Param1) && constants.DamageCategory(fc.Param2) == env.BattleMoveCategory {
				targetSpecies = fc.TargetSpecies
			}

		case constants.FormChangeBattleSwitchIn,
			constants.FormChangeBattleTurnEnd,
			constants.FormChangeBattleHitByConfusionSelfDmg:
			if constants.Ability(fc.Param1) == ctx.Ability {
				targetSpecies = fc.TargetSpecies
			}

		case constants.FormChangeBattleTerastallization:
			if ctx.TeraType == constants.Type(fc.Param1) {
				targetSpecies = fc.TargetSpecies
			}

		case constants.FormChangeBattleBeforeMove, constants.FormChangeBattleAfterMove:
			if constants.Move(fc.Param1) == env.CurrentMove &&
				(constants.Ability(fc.Param2) == constants.AbilityNone || constants.Ability(fc.Param2) == ctx.Ability) {
				targetSpecies = fc.TargetSpecies
			}

		case constants.FormChangeBattleBeforeMoveCategory:
			if constants.DamageCategory(fc.Param1) == env.BattleMoveCategory &&
				(constants.Ability(fc.Param2) == constants.AbilityNone || constants.Ability(fc.Param2) == ctx.Ability) {
				targetSpecies = fc.TargetSpecies
			}
		}
	}

	return targetSpecies
}

// GetFormChangeTargetSpeciesBoxMon evalúa un cambio de forma sobre un BoxPokemon (PBH: GetFormChangeTargetSpeciesBoxMon).
func GetFormChangeTargetSpeciesBoxMon(snap *catalog.CatalogSnapshot, boxMon *BoxPokemon, method constants.FormChange, partyItemUsed constants.Item, multichoiceSelection uint16, env FormChangeEnv) constants.SpeciesID {
	if boxMon == nil {
		return constants.SpeciesNone
	}
	species := boxMon.EffectiveSpecies()
	if len(getSpeciesFormChanges(snap, species)) == 0 {
		return species
	}
	ctx := model.FormChangeContext{
		Method:               method,
		CurrentSpecies:       species,
		HeldItem:             boxMon.HeldItem,
		Ability:              GetAbilityBySpecies(snap, species, boxMon.AbilityNum),
		PartyItemUsed:        partyItemUsed,
		MultichoiceSelection: multichoiceSelection,
		Status:               uint32(UncompressStatus(boxMon.CompressedStatus)),
	}
	return GetFormChangeTargetSpeciesInternal(snap, ctx, env)
}

// GetFormChangeTargetSpecies evalúa un cambio de forma sobre un Pokemon (PBH: GetFormChangeTargetSpecies).
func GetFormChangeTargetSpecies(snap *catalog.CatalogSnapshot, mon *Pokemon, method constants.FormChange, partyItemUsed constants.Item, multichoiceSelection uint16, env FormChangeEnv) constants.SpeciesID {
	if mon == nil {
		return constants.SpeciesNone
	}
	return GetFormChangeTargetSpeciesBoxMon(snap, &mon.Box, method, partyItemUsed, multichoiceSelection, env)
}

// DoesSpeciesHaveFormChangeMethod indica si la especie posee un cambio de forma con el método dado (PBH: DoesSpeciesHaveFormChangeMethod).
func DoesSpeciesHaveFormChangeMethod(snap *catalog.CatalogSnapshot, species constants.SpeciesID, method constants.FormChange) bool {
	for _, fc := range getSpeciesFormChanges(snap, species) {
		if fc.Method == constants.FormChangeTerminator {
			break
		}
		if fc.Method == method && species != fc.TargetSpecies {
			return true
		}
	}
	return false
}

// TrySetDayLimitToFormChange inicia el contador de días para formas temporales como Hoopa Desatado o Furfrou (PBH: TrySetDayLimitToFormChange).
func TrySetDayLimitToFormChange(mon *Pokemon, snap *catalog.CatalogSnapshot) {
	if mon == nil {
		return
	}
	species := mon.Box.EffectiveSpecies()
	for _, fc := range getSpeciesFormChanges(snap, species) {
		if fc.Method == constants.FormChangeTerminator {
			break
		}
		if fc.Method == constants.FormChangeDaysPassed && species != fc.TargetSpecies {
			mon.Box.DaysSinceFormChange = uint8(fc.Param1)
			break
		}
	}
}

// TryToSetBattleFormChangeMoves reemplaza los movimientos asociados a cambios de forma al entrar o salir de combate
// conservando PP (ej. Zacian/Zamazenta; PBH: TryToSetBattleFormChangeMoves).
func TryToSetBattleFormChangeMoves(mon *Pokemon, snap *catalog.CatalogSnapshot, method constants.FormChange) {
	if mon == nil || (method != constants.FormChangeBeginBattle && method != constants.FormChangeEndBattle) {
		return
	}
	species := mon.Box.EffectiveSpecies()
	for _, fc := range getSpeciesFormChanges(snap, species) {
		if fc.Method == constants.FormChangeTerminator {
			break
		}
		if fc.Method == method && fc.Param2 != 0 && fc.Param3 != 0 && fc.TargetSpecies != species {
			originalMove := constants.Move(fc.Param2)
			newMove := constants.Move(fc.Param3)
			for j := uint8(0); j < constants.MaxMonMoves; j++ {
				if mon.Box.Moves[j] == originalMove {
					SetMonMoveSlotKeepPP(mon, snap, newMove, j)
				}
			}
			break
		}
	}
}

// TryFormChange intenta ejecutar un cambio de forma sobre un Pokemon (PBH: TryFormChange).
// battleOriginalSpecies permite restaurar la especie previa al combate en FormChangeEndBattle/FormChangeFaint.
func TryFormChange(
	mon *Pokemon,
	snap *catalog.CatalogSnapshot,
	battleCfg config.BattleConfig,
	method constants.FormChange,
	partyItemUsed constants.Item,
	multichoiceSelection uint16,
	battleOriginalSpecies constants.SpeciesID,
	env FormChangeEnv,
) bool {
	if mon == nil {
		return false
	}
	spOrEgg := mon.Box.SpeciesOrEgg()
	if spOrEgg == constants.SpeciesNone || spOrEgg == constants.SpeciesEgg {
		return false
	}

	currentSpecies := mon.Box.EffectiveSpecies()
	targetSpecies := GetFormChangeTargetSpecies(snap, mon, method, partyItemUsed, multichoiceSelection, env)

	if targetSpecies == constants.SpeciesNone &&
		battleOriginalSpecies != constants.SpeciesNone &&
		(method == constants.FormChangeEndBattle || method == constants.FormChangeFaint) {
		targetSpecies = battleOriginalSpecies
	}

	if targetSpecies == constants.SpeciesNone {
		return false
	}

	if targetSpecies != currentSpecies {
		TryToSetBattleFormChangeMoves(mon, snap, method)
		mon.Box.SetSpecies(targetSpecies)
		TrySetDayLimitToFormChange(mon, snap)
		CalculateMonStats(mon, snap, battleCfg)
		return true
	}
	return false
}

// TryBoxMonFormChange intenta ejecutar un cambio de forma sobre un BoxPokemon (PBH: TryBoxMonFormChange).
func TryBoxMonFormChange(
	boxMon *BoxPokemon,
	snap *catalog.CatalogSnapshot,
	method constants.FormChange,
	partyItemUsed constants.Item,
	multichoiceSelection uint16,
	env FormChangeEnv,
) bool {
	if boxMon == nil {
		return false
	}
	spOrEgg := boxMon.SpeciesOrEgg()
	if spOrEgg == constants.SpeciesNone || spOrEgg == constants.SpeciesEgg {
		return false
	}

	currentSpecies := boxMon.EffectiveSpecies()
	targetSpecies := GetFormChangeTargetSpeciesBoxMon(snap, boxMon, method, partyItemUsed, multichoiceSelection, env)
	if targetSpecies == constants.SpeciesNone {
		return false
	}
	if targetSpecies != currentSpecies {
		boxMon.SetSpecies(targetSpecies)
		return true
	}
	return false
}

// UpdateDaysPassedSinceFormChange descuenta días en los Pokémon del equipo con límite diario de forma (PBH: UpdateDaysPassedSinceFormChange).
func UpdateDaysPassedSinceFormChange(party []Pokemon, days uint16, snap *catalog.CatalogSnapshot, battleCfg config.BattleConfig, env FormChangeEnv) {
	limit := min(len(party), constants.PartySize)
	for i := 0; i < limit; i++ {
		mon := &party[i]
		if mon.Box.EffectiveSpecies() == constants.SpeciesNone {
			continue
		}
		rem := uint16(mon.Box.DaysSinceFormChange)
		if rem == 0 {
			continue
		}
		if rem > days {
			rem -= days
		} else {
			rem = 0
		}
		mon.Box.DaysSinceFormChange = uint8(rem)
		if rem == 0 {
			TryFormChange(mon, snap, battleCfg, constants.FormChangeDaysPassed, constants.ItemNone, 0, constants.SpeciesNone, env)
		}
	}
}

// IsSpeciesRegionalForm indica si una especie es forma regional de Alola, Galar, Hisui o Paldea (PBH: IsSpeciesRegionalForm).
func IsSpeciesRegionalForm(snap *catalog.CatalogSnapshot, species constants.SpeciesID) bool {
	sp := getSpeciesInfo(snap, species)
	return sp.IsAlolanForm || sp.IsGalarianForm || sp.IsHisuianForm || sp.IsPaldeanForm
}

// IsSpeciesRegionalFormFromRegion indica si species es forma regional de la región indicada (PBH: IsSpeciesRegionalFormFromRegion).
func IsSpeciesRegionalFormFromRegion(snap *catalog.CatalogSnapshot, species constants.SpeciesID, region constants.Region) bool {
	sp := getSpeciesInfo(snap, species)
	switch region {
	case constants.RegionAlola:
		return sp.IsAlolanForm
	case constants.RegionGalar:
		return sp.IsGalarianForm
	case constants.RegionHisui:
		return sp.IsHisuianForm
	case constants.RegionPaldea:
		return sp.IsPaldeanForm
	default:
		return false
	}
}

// SpeciesHasRegionalForm indica si la tabla de formas de species incluye alguna forma regional (PBH: SpeciesHasRegionalForm).
func SpeciesHasRegionalForm(snap *catalog.CatalogSnapshot, species constants.SpeciesID) bool {
	for _, formSp := range getSpeciesFormTable(snap, species) {
		if uint16(formSp) == FormSpeciesEnd {
			break
		}
		if IsSpeciesRegionalForm(snap, formSp) {
			return true
		}
	}
	return false
}

// GetRegionalFormByRegion devuelve la forma regional de species correspondiente a region, o la base si no tiene (PBH: GetRegionalFormByRegion).
func GetRegionalFormByRegion(snap *catalog.CatalogSnapshot, species constants.SpeciesID, region constants.Region) constants.SpeciesID {
	tbl := getSpeciesFormTable(snap, species)
	if len(tbl) == 0 {
		return species
	}
	firstFound := constants.SpeciesNone
	for _, formSp := range tbl {
		if uint16(formSp) == FormSpeciesEnd {
			break
		}
		if firstFound == constants.SpeciesNone {
			firstFound = formSp
		}
		if IsSpeciesRegionalFormFromRegion(snap, formSp, region) {
			return formSp
		}
	}
	if firstFound != constants.SpeciesNone {
		return firstFound
	}
	return species
}

// IsSpeciesForeignRegionalForm determina si species es foránea respecto a currentRegion (PBH: IsSpeciesForeignRegionalForm).
func IsSpeciesForeignRegionalForm(snap *catalog.CatalogSnapshot, species constants.SpeciesID, currentRegion constants.Region) bool {
	for r := constants.Region(0); r < constants.RegionsCount; r++ {
		if currentRegion != r && IsSpeciesRegionalFormFromRegion(snap, species, r) {
			return true
		}
		if currentRegion == r && SpeciesHasRegionalForm(snap, species) && !IsSpeciesRegionalFormFromRegion(snap, species, r) {
			return true
		}
	}
	return false
}

// OverworldEvoCandidate describe el siguiente Pokémon del equipo elegible para evolucionar
// mediante script o condición especial de overworld (PBH: TryScriptEvolution / TrySpecialOverworldEvo).
type OverworldEvoCandidate struct {
	Found         bool
	PartyIndex    int
	TargetSpecies constants.SpeciesID
	CanStopEvo    bool
	TriedMask     uint8
}

func findNextOverworldEvolution(
	party []Pokemon,
	mode constants.EvolutionMode,
	canStopEvo bool,
	triedMask uint8,
	ctx EvolutionContext,
) OverworldEvoCandidate {
	limit := len(party)
	if limit > constants.PartySize {
		limit = constants.PartySize
	}
	for i := 0; i < limit; i++ {
		if triedMask&(1<<uint(i)) != 0 {
			continue
		}
		canStop := canStopEvo
		evoCtx := ctx
		evoCtx.PartyID = uint32(i)
		target := GetEvolutionTargetSpecies(&party[i], mode, uint16(constants.ItemNone), &canStop, constants.CheckEvo, evoCtx)
		if target != constants.SpeciesNone {
			GetEvolutionTargetSpecies(&party[i], mode, uint16(constants.ItemNone), &canStop, constants.DoEvo, evoCtx)
			return OverworldEvoCandidate{
				Found:         true,
				PartyIndex:    i,
				TargetSpecies: target,
				CanStopEvo:    canStop,
				TriedMask:     triedMask | (1 << uint(i)),
			}
		}
	}
	return OverworldEvoCandidate{TriedMask: 0}
}

// TryScriptEvolution busca el siguiente Pokémon del equipo elegible para evolución por script
// (EvoModeScriptTrigger), aplicando los efectos DoEvo y actualizando triedMask (PBH: TryScriptEvolution en src/pokemon.c:6817-6846).
func TryScriptEvolution(party []Pokemon, canStopEvo bool, triedMask uint8, ctx EvolutionContext) OverworldEvoCandidate {
	return findNextOverworldEvolution(party, constants.EvoModeScriptTrigger, canStopEvo, triedMask, ctx)
}

// TrySpecialOverworldEvo busca el siguiente Pokémon del equipo elegible para evolución especial de overworld
// (EvoModeOverworldSpecial), aplicando los efectos DoEvo y actualizando triedMask (PBH: TrySpecialOverworldEvo en src/pokemon.c:6848-6875).
func TrySpecialOverworldEvo(party []Pokemon, canStopEvo bool, triedMask uint8, ctx EvolutionContext) OverworldEvoCandidate {
	return findNextOverworldEvolution(party, constants.EvoModeOverworldSpecial, canStopEvo, triedMask, ctx)
}
