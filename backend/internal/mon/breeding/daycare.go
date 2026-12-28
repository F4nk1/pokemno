// PBH Ref: include/daycare.h, src/daycare.c
// Nota de portado: los menús/ventanas de lista de GBA (ShowDaycareLevelMenu, DaycarePrintMon*)
// y la guardería exclusiva de FRLG (Route 5 Daycare) se omiten; toda la lógica autoritativa de
// crianza, herencia, compatibilidad, pasos y transferencia de movimientos huevo se porta al 100%.
package breeding

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/text"
	"github.com/F4nk1/pokemno/backend/internal/mon/entity"
	"github.com/F4nk1/pokemno/backend/internal/mon/growth"
)

const japaneseEggNickname = "タマゴ"

// IncenseBabyEntry asocia una especie padre, el incienso requerido y su cría bebé (PBH: sIncenseBabyTable).
type IncenseBabyEntry struct {
	CurrSpecies constants.SpeciesID
	Item        constants.Item
	BabySpecies constants.SpeciesID
}

var incenseBabyTable = [9]IncenseBabyEntry{
	{CurrSpecies: constants.SpeciesWobbuffet, Item: constants.ItemLaxIncense, BabySpecies: constants.SpeciesWynaut},
	{CurrSpecies: constants.SpeciesMarill, Item: constants.ItemSeaIncense, BabySpecies: constants.SpeciesAzurill},
	{CurrSpecies: constants.SpeciesSnorlax, Item: constants.ItemFullIncense, BabySpecies: constants.SpeciesMunchlax},
	{CurrSpecies: constants.SpeciesChansey, Item: constants.ItemLuckIncense, BabySpecies: constants.SpeciesHappiny},
	{CurrSpecies: constants.SpeciesMrMime, Item: constants.ItemOddIncense, BabySpecies: constants.SpeciesMimeJr},
	{CurrSpecies: constants.SpeciesChimecho, Item: constants.ItemPureIncense, BabySpecies: constants.SpeciesChingling},
	{CurrSpecies: constants.SpeciesSudowoodo, Item: constants.ItemRockIncense, BabySpecies: constants.SpeciesBonsly},
	{CurrSpecies: constants.SpeciesRoselia, Item: constants.ItemRoseIncense, BabySpecies: constants.SpeciesBudew},
	{CurrSpecies: constants.SpeciesMantine, Item: constants.ItemWaveIncense, BabySpecies: constants.SpeciesMantyke},
}

// IncenseBabyTable devuelve una copia de solo lectura de las 9 líneas evolutivas de cría con incienso (PBH: sIncenseBabyTable).
func IncenseBabyTable() [9]IncenseBabyEntry {
	return incenseBabyTable
}

// BreedingSpecialMoveEntry define movimientos especiales de cría por objeto equipado (PBH: sBreedingSpecialMoveItemTable).
type BreedingSpecialMoveEntry struct {
	Offspring constants.SpeciesID
	Item      constants.Item
	Move      constants.Move
}

var breedingSpecialMoveItemTable = [1]BreedingSpecialMoveEntry{
	{Offspring: constants.SpeciesPichu, Item: constants.ItemLightBall, Move: constants.MoveVoltTackle},
}

// BreedingSpecialMoveItemTable devuelve una copia de solo lectura de sBreedingSpecialMoveItemTable.
func BreedingSpecialMoveItemTable() [1]BreedingSpecialMoveEntry {
	return breedingSpecialMoveItemTable
}

// DaycareMail almacena la carta temporal de un Pokémon depositado en la Guardería (PBH: struct DaycareMail en include/global.h:849-856).
type DaycareMail struct {
	Message      entity.Mail
	OTName       string
	MonName      string
	GameLanguage constants.Language
	MonLanguage  constants.Language
}

// DaycareMon representa un slot ocupado en la Guardería (PBH: struct DaycareMon).
type DaycareMon struct {
	Mon   entity.BoxPokemon
	Mail  DaycareMail
	Steps uint32
}

// DayCare almacena el estado completo de la Guardería (PBH: struct DayCare en include/global.h:865-870).
type DayCare struct {
	Mons                 [constants.DaycareMonCount]DaycareMon
	OffspringPersonality uint32
	StepCounter          uint32
}

// RecordMixingDaycareMail resume los Pokémon de guardería para mezcla de récords (PBH: struct RecordMixingDaycareMail).
type RecordMixingDaycareMail struct {
	Mail           [constants.DaycareMonCount]DaycareMail
	NumDaycareMons uint32
	CantHoldItem   [constants.DaycareMonCount]bool
}

// DaycareContext aporta el catálogo, configuraciones y callbacks del jugador sin globales mutables.
type DaycareContext struct {
	Snap            *catalog.CatalogSnapshot
	CreateCtx       entity.CreateContext
	CapsCfg         config.CapsConfig
	FormEnv         entity.FormChangeEnv
	CurrentRegion   constants.Region
	PersonalitySeed uint32 // Sustituye a gMain.vblankCounter2 en _TriggerPendingDaycareEgg
	MailStorage     *entity.MailStorage
	PlayerTrainerID [constants.TrainerIDLength]uint8
	FlagGet         func(constants.FlagID) bool
	FlagSet         func(constants.FlagID)
	VarGet          func(constants.VarID) uint16
	HasBagItem      func(item constants.Item, count uint16) bool
}

// GetMonNicknameVanilla devuelve el mote efectivo truncado a VanillaPokemonNameLength (10 caracteres)
// (PBH: GetMonNicknameVanilla en src/daycare.c:117-122).
func GetMonNicknameVanilla(mon *entity.Pokemon) string {
	if mon == nil {
		return ""
	}
	return text.StringCopyN(mon.Box.EffectiveNickname(), constants.VanillaPokemonNameLength)
}

// GetBoxMonNickname devuelve el mote efectivo truncado a PokemonNameLength (PBH: GetBoxMonNickname en src/daycare.c:124-129).
func GetBoxMonNickname(boxMon *entity.BoxPokemon) string {
	if boxMon == nil {
		return ""
	}
	return text.StringCopyNickname(boxMon.EffectiveNickname())
}

// ClearDaycareMonMail limpia los campos de nombre y reinicia la carta incrustada (PBH: ClearDaycareMonMail en src/daycare.c:455-465).
func ClearDaycareMonMail(mail *DaycareMail) {
	if mail == nil {
		return
	}
	mail.OTName = ""
	mail.MonName = ""
	entity.ClearMail(&mail.Message)
}

func isDitto(snap *catalog.CatalogSnapshot, species constants.SpeciesID) bool {
	if snap == nil {
		return false
	}
	sp := snap.Species[species]
	return sp.EggGroups[0] == constants.EggGroupDitto || sp.EggGroups[1] == constants.EggGroupDitto
}

func getItemHoldEffect(snap *catalog.CatalogSnapshot, item constants.Item) constants.HoldEffect {
	if snap == nil {
		return constants.HoldEffectNone
	}
	return snap.Items[item].HoldEffect
}

func getItemSecondaryID(snap *catalog.CatalogSnapshot, item constants.Item) uint16 {
	if snap == nil {
		return 0
	}
	return snap.Items[item].SecondaryID
}

// CountPokemonInDaycare devuelve cuántos Pokémon hay depositados en la Guardería (PBH: CountPokemonInDaycare).
func CountPokemonInDaycare(daycare *DayCare) uint8 {
	if daycare == nil {
		return 0
	}
	var count uint8
	for i := 0; i < constants.DaycareMonCount; i++ {
		if daycare.Mons[i].Mon.EffectiveSpecies() != constants.SpeciesNone {
			count++
		}
	}
	return count
}

// InitDaycareMailRecordMixing prepara la estructura de mezcla de récords para cartas de Guardería (PBH: InitDaycareMailRecordMixing).
func InitDaycareMailRecordMixing(daycare *DayCare, mixMail *RecordMixingDaycareMail) {
	if daycare == nil || mixMail == nil {
		return
	}
	var numMons uint32
	for i := 0; i < constants.DaycareMonCount; i++ {
		if daycare.Mons[i].Mon.EffectiveSpecies() != constants.SpeciesNone {
			numMons++
			mixMail.CantHoldItem[i] = daycare.Mons[i].Mon.HeldItem != constants.ItemNone
		} else {
			mixMail.CantHoldItem[i] = true
		}
	}
	mixMail.NumDaycareMons = numMons
}

// FindEmptySpot devuelve el primer índice libre (0..1) o -1 si la Guardería está llena (PBH: Daycare_FindEmptySpot).
func FindEmptySpot(daycare *DayCare) int8 {
	if daycare == nil {
		return -1
	}
	for i := 0; i < constants.DaycareMonCount; i++ {
		if daycare.Mons[i].Mon.EffectiveSpecies() == constants.SpeciesNone {
			return int8(i)
		}
	}
	return -1
}

// IsEggPending indica si hay un Huevo esperando ser recogido en la Guardería (PBH: IsEggPending).
func IsEggPending(daycare *DayCare) bool {
	return daycare != nil && daycare.OffspringPersonality != 0
}

// GetDaycareState devuelve el estado actual de la Guardería (PBH: GetDaycareState).
func GetDaycareState(daycare *DayCare) constants.DaycareState {
	if IsEggPending(daycare) {
		return constants.DaycareEggWaiting
	}
	numMons := CountPokemonInDaycare(daycare)
	if numMons != 0 {
		return constants.DaycareState(numMons + 1) // DaycareOneMon o DaycareTwoMons
	}
	return constants.DaycareNoMons
}

// GetEggSpecies retrocede por la cadena evolutiva hasta encontrar la especie base del huevo (PBH: GetEggSpecies).
func GetEggSpecies(snap *catalog.CatalogSnapshot, species constants.SpeciesID) constants.SpeciesID {
	if snap == nil {
		return species
	}
	for step := 0; step < 5; step++ {
		found := false
		for candidate := constants.SpeciesID(1); candidate < constants.NumSpecies; candidate++ {
			if !entity.IsSpeciesEnabled(snap, candidate) {
				continue
			}
			for _, evo := range snap.Species[candidate].Evolutions {
				if uint16(evo.Method) == constants.EvolutionsEnd {
					break
				}
				if entity.SanitizeSpeciesID(snap, evo.TargetSpecies) == species {
					species = candidate
					found = true
					break
				}
			}
			if found {
				break
			}
		}
		if !found {
			break
		}
	}
	return species
}

// GetEggMovesBySpecies devuelve los movimientos huevo de species (PBH: GetEggMovesBySpecies).
func GetEggMovesBySpecies(snap *catalog.CatalogSnapshot, species constants.SpeciesID) []constants.Move {
	if snap == nil {
		return nil
	}
	s := entity.SanitizeSpeciesID(snap, species)
	raw := snap.Species[s].EggMoveLearnset
	out := make([]constants.Move, 0, len(raw))
	for _, m := range raw {
		if m == constants.MoveUnavailable {
			break
		}
		out = append(out, m)
	}
	return out
}

// GetEggMoves devuelve los movimientos huevo de la especie de pokemon (PBH: GetEggMoves).
func GetEggMoves(snap *catalog.CatalogSnapshot, pokemon *entity.Pokemon) []constants.Move {
	if pokemon == nil {
		return nil
	}
	return GetEggMovesBySpecies(snap, pokemon.Box.EffectiveSpecies())
}

// SpeciesCanLearnEggMove comprueba si species tiene move en su lista de movimientos huevo (PBH: SpeciesCanLearnEggMove).
func SpeciesCanLearnEggMove(snap *catalog.CatalogSnapshot, species constants.SpeciesID, move constants.Move) bool {
	for _, m := range GetEggMovesBySpecies(snap, species) {
		if m == move {
			return true
		}
	}
	return false
}

// TransferEggMoves transfiere movimientos huevo entre los Pokémon de la Guardería según Gen 8 (misma especie)
// y Gen 9+ (Hierba Espejo equipada; PBH: TransferEggMoves).
func TransferEggMoves(daycare *DayCare, ctx DaycareContext) {
	if daycare == nil || ctx.Snap == nil {
		return
	}
	for i := 0; i < constants.DaycareMonCount; i++ {
		learner := &daycare.Mons[i].Mon
		if !learner.HasSpecies {
			continue
		}
		learnerSpecies := learner.EffectiveSpecies()
		eggSpecies := GetEggSpecies(ctx.Snap, learnerSpecies)

		if ctx.CreateCtx.PokemonCfg.IncenseBreeding < constants.Gen9 && eggSpecies != learnerSpecies {
			for _, inc := range incenseBabyTable {
				if inc.BabySpecies == eggSpecies {
					eggSpecies = inc.CurrSpecies
					break
				}
			}
		}

		eggMoves := GetEggMovesBySpecies(ctx.Snap, eggSpecies)
		for _, eggMove := range eggMoves {
			for k := 0; k < constants.DaycareMonCount; k++ {
				if k == i {
					continue
				}
				teacher := &daycare.Mons[k].Mon
				if !teacher.HasSpecies {
					continue
				}
				teacherSpecies := teacher.EffectiveSpecies()

				sameBase := entity.GetBaseSpeciesID(ctx.Snap, teacherSpecies) == entity.GetBaseSpeciesID(ctx.Snap, learnerSpecies)
				mirrorHerbAllowed := ctx.CreateCtx.PokemonCfg.EggMoveTransfer >= constants.Gen9 && learner.HeldItem == constants.ItemMirrorHerb
				if !sameBase && !mirrorHerbAllowed {
					continue
				}

				for slot := 0; slot < constants.MaxMonMoves; slot++ {
					if teacher.Moves[slot] != eggMove {
						continue
					}
					if entity.GiveMoveToBoxMon(learner, ctx.Snap, eggMove) == constants.MonHasMaxMoves {
						break
					}
				}
			}
		}
	}
}

// StorePokemonInDaycare deposita mon en el slot de Guardería especificado, resguarda su Carta si lleva una,
// dispara FormChangeDeposit y ejecuta TransferEggMoves si P_EGG_MOVE_TRANSFER >= Gen8
// (PBH: StorePokemonInDaycare en src/daycare.c:248-274).
func StorePokemonInDaycare(daycare *DayCare, slot int, mon *entity.Pokemon, ctx DaycareContext) bool {
	if daycare == nil || mon == nil || slot < 0 || slot >= constants.DaycareMonCount {
		return false
	}

	dm := &daycare.Mons[slot]
	if entity.MonHasMail(mon) {
		dm.Mail.OTName = ctx.CreateCtx.PlayerName
		dm.Mail.MonName = GetMonNicknameVanilla(mon)
		dm.Mail.GameLanguage = ctx.CreateCtx.GameLanguage
		dm.Mail.MonLanguage = mon.Box.Language
		if ctx.MailStorage != nil && int(mon.Mail) < len(ctx.MailStorage) {
			dm.Mail.Message = ctx.MailStorage[mon.Mail]
		}
		entity.TakeMailFromMon(ctx.MailStorage, mon)
	}

	entity.TryFormChange(mon, ctx.Snap, ctx.CreateCtx.BattleCfg, constants.FormChangeDeposit, constants.ItemNone, 0, constants.SpeciesNone, ctx.FormEnv)

	dm.Mon = mon.Box
	dm.Steps = 0
	entity.ZeroMonData(mon)

	if ctx.CreateCtx.PokemonCfg.EggMoveTransfer >= constants.Gen8 {
		TransferEggMoves(daycare, ctx)
	}
	return true
}

// StorePokemonInEmptyDaycareSlot busca el primer hueco libre en daycare y deposita mon
// (PBH: StorePokemonInEmptyDaycareSlot en src/daycare.c:276-280). Devuelve el slot usado o -1 si está llena.
func StorePokemonInEmptyDaycareSlot(mon *entity.Pokemon, daycare *DayCare, ctx DaycareContext) int8 {
	slot := FindEmptySpot(daycare)
	if slot < 0 {
		return -1
	}
	if !StorePokemonInDaycare(daycare, int(slot), mon, ctx) {
		return -1
	}
	return slot
}

func compactPartySlice(party []entity.Pokemon, partyCount *uint8) {
	limit := min(len(party), constants.PartySize)
	for i := 0; i < limit-1; i++ {
		if party[i].Box.EffectiveSpecies() != constants.SpeciesNone {
			continue
		}
		for j := i + 1; j < limit; j++ {
			if party[j].Box.EffectiveSpecies() != constants.SpeciesNone {
				party[i] = party[j]
				entity.ZeroMonData(&party[j])
				break
			}
		}
	}
	if partyCount != nil {
		var count uint8
		for int(count) < limit && party[count].Box.EffectiveSpecies() != constants.SpeciesNone {
			count++
		}
		*partyCount = count
	}
}

// StorePartyMonInDaycare deposita party[partySlot] en el primer hueco libre de la Guardería,
// compacta el equipo y recalcula partyCount (PBH: StoreSelectedPokemonInDaycare en src/daycare.c:282-298).
func StorePartyMonInDaycare(
	party []entity.Pokemon,
	partyCount *uint8,
	partySlot int,
	daycare *DayCare,
	ctx DaycareContext,
) int8 {
	if partySlot < 0 || partySlot >= len(party) || partySlot >= constants.PartySize {
		return -1
	}
	slot := StorePokemonInEmptyDaycareSlot(&party[partySlot], daycare, ctx)
	if slot >= 0 {
		compactPartySlice(party, partyCount)
	}
	return slot
}

// ShiftDaycareSlots mueve el Pokémon del slot 1 al slot 0 si el slot 0 quedó vacío (PBH: ShiftDaycareSlots).
func ShiftDaycareSlots(daycare *DayCare) {
	if daycare == nil {
		return
	}
	if daycare.Mons[1].Mon.EffectiveSpecies() != constants.SpeciesNone &&
		daycare.Mons[0].Mon.EffectiveSpecies() == constants.SpeciesNone {
		daycare.Mons[0] = daycare.Mons[1]
		entity.ZeroBoxMonData(&daycare.Mons[1].Mon)
		daycare.Mons[1].Steps = 0
		ClearDaycareMonMail(&daycare.Mons[1].Mail)
	}
}

// ApplyDaycareExperience aplica subidas de nivel sucesivas y aprendizaje automático de movimientos
// reemplazando el primer movimiento si ya conoce 4 (PBH: ApplyDaycareExperience).
func ApplyDaycareExperience(mon *entity.Pokemon, ctx DaycareContext) {
	if mon == nil {
		return
	}
	levelCap := growth.GetCurrentLevelCap(ctx.CapsCfg, ctx.FlagGet, ctx.VarGet)
	var iter entity.MoveLearnIterator

	for i := 0; i < constants.MaxLevel; i++ {
		if entity.TryIncrementMonLevel(mon, ctx.Snap, levelCap) {
			firstMove := true
			for {
				learnedMove, moveToLearn := iter.TryLearningNewMove(mon, ctx.Snap, firstMove)
				if learnedMove == 0 {
					break
				}
				firstMove = false
				if learnedMove == constants.MonHasMaxMoves {
					entity.DeleteFirstMoveAndGiveMoveToMon(mon, ctx.Snap, moveToLearn)
				}
			}
		} else {
			break
		}
	}
	entity.CalculateMonStats(mon, ctx.Snap, ctx.CreateCtx.BattleCfg)
}

func expAtLevelCap(snap *catalog.CatalogSnapshot, species constants.SpeciesID, levelCap uint32) uint32 {
	if levelCap > constants.MaxLevel {
		levelCap = constants.MaxLevel
	}
	if snap == nil {
		return 0
	}
	rate := snap.Species[species].GrowthRate
	if tbl, ok := snap.ExperienceTables[rate]; ok {
		return tbl[levelCap]
	}
	return model.CalcExperienceForLevel(rate, uint8(levelCap))
}

// TakeSelectedPokemonFromDaycare retira el Pokémon del DaycareMon indicado (sin compactar slots de Guardería),
// aplica experiencia acumulada respetando levelCap, dispara FormChangeWithdraw y restaura la Carta si tenía
// (PBH: TakeSelectedPokemonFromDaycare en src/daycare.c:351-383).
func TakeSelectedPokemonFromDaycare(dm *DaycareMon, ctx DaycareContext) (entity.Pokemon, constants.SpeciesID) {
	var pokemon entity.Pokemon
	entity.ZeroMonData(&pokemon)
	if dm == nil || dm.Mon.EffectiveSpecies() == constants.SpeciesNone {
		return pokemon, constants.SpeciesNone
	}

	entity.BoxMonToMon(&dm.Mon, &pokemon, ctx.Snap, ctx.CreateCtx.BattleCfg)
	entity.TryFormChange(&pokemon, ctx.Snap, ctx.CreateCtx.BattleCfg, constants.FormChangeWithdraw, constants.ItemNone, 0, constants.SpeciesNone, ctx.FormEnv)

	levelCap := growth.GetCurrentLevelCap(ctx.CapsCfg, ctx.FlagGet, ctx.VarGet)
	if uint32(pokemon.Level) < levelCap {
		exp := pokemon.Box.Experience + dm.Steps
		maxExp := expAtLevelCap(ctx.Snap, pokemon.Box.EffectiveSpecies(), levelCap)
		if maxExp > 0 && exp > maxExp {
			exp = maxExp
		}
		pokemon.Box.Experience = exp
		ApplyDaycareExperience(&pokemon, ctx)
	}

	if dm.Mail.Message.ItemID != constants.ItemNone {
		entity.GiveMailToMon(ctx.MailStorage, &pokemon, dm.Mail.Message, ctx.CreateCtx.PlayerName, ctx.PlayerTrainerID)
		ClearDaycareMonMail(&dm.Mail)
	}

	entity.ZeroBoxMonData(&dm.Mon)
	dm.Steps = 0

	return pokemon, pokemon.Box.EffectiveSpecies()
}

// TakePokemonFromDaycare retira el Pokémon del slot indicado, restaura su Carta y compacta los slots de Guardería
// (PBH: TakeSelectedPokemonMonFromDaycareShiftSlots en src/daycare.c:385-390).
func TakePokemonFromDaycare(daycare *DayCare, slot int, ctx DaycareContext) (entity.Pokemon, constants.SpeciesID) {
	var pokemon entity.Pokemon
	entity.ZeroMonData(&pokemon)
	if daycare == nil || slot < 0 || slot >= constants.DaycareMonCount {
		return pokemon, constants.SpeciesNone
	}
	pokemon, species := TakeSelectedPokemonFromDaycare(&daycare.Mons[slot], ctx)
	ShiftDaycareSlots(daycare)
	return pokemon, species
}

// TakePokemonFromDaycareToParty retira el Pokémon del slot indicado, lo coloca en el equipo activo
// (compactando slots y recalculando partyCount) y compacta la Guardería
// (PBH: TakePokemonFromDaycare en src/daycare.c:351-395).
func TakePokemonFromDaycareToParty(
	daycare *DayCare,
	slot int,
	party []entity.Pokemon,
	partyCount *uint8,
	ctx DaycareContext,
) constants.SpeciesID {
	if len(party) < constants.PartySize {
		return constants.SpeciesNone
	}
	pokemon, species := TakePokemonFromDaycare(daycare, slot, ctx)
	if species == constants.SpeciesNone {
		return constants.SpeciesNone
	}
	party[constants.PartySize-1] = pokemon
	compactPartySlice(party, partyCount)
	return species
}

// GetDaycareMonNicknames devuelve los motes de ambos slots de Guardería y el OT del primer Pokémon
// (PBH: GetDaycareMonNicknames / _GetDaycareMonNicknames en src/daycare.c:1195-1221).
func GetDaycareMonNicknames(daycare *DayCare) (mon0Nick, mon1Nick, mon0OT string) {
	if daycare == nil {
		return "", "", ""
	}
	if daycare.Mons[0].Mon.EffectiveSpecies() != constants.SpeciesNone {
		mon0Nick = GetBoxMonNickname(&daycare.Mons[0].Mon)
		mon0OT = daycare.Mons[0].Mon.OTName
	}
	if daycare.Mons[1].Mon.EffectiveSpecies() != constants.SpeciesNone {
		mon1Nick = GetBoxMonNickname(&daycare.Mons[1].Mon)
	}
	return mon0Nick, mon1Nick, mon0OT
}

// GetSelectedMonNicknameAndSpecies devuelve el mote y la especie del BoxPokemon seleccionado
// (PBH: GetSelectedMonNicknameAndSpecies en src/daycare.c:1211-1216).
func GetSelectedMonNicknameAndSpecies(boxMon *entity.BoxPokemon) (string, constants.SpeciesID) {
	if boxMon == nil {
		return "", constants.SpeciesNone
	}
	return GetBoxMonNickname(boxMon), boxMon.EffectiveSpecies()
}

// GetDaycareCompatibilityMessageIndex devuelve el índice 0..3 del mensaje de compatibilidad de Guardería
// (0=máxima, 1=media, 2=baja, 3=incompatible; PBH: SetDaycareCompatibilityString en src/daycare.c:1327-1345).
func GetDaycareCompatibilityMessageIndex(daycare *DayCare, snap *catalog.CatalogSnapshot) uint8 {
	score := GetDaycareCompatibilityScore(daycare, snap)
	switch score {
	case constants.ParentsIncompatible:
		return 3
	case constants.ParentsLowCompatibility:
		return 2
	case constants.ParentsMedCompatibility:
		return 1
	case constants.ParentsMaxCompatibility:
		return 0
	default:
		return 0
	}
}

// GetLevelAfterDaycareSteps calcula el nivel proyectado tras añadir steps puntos de experiencia (PBH: GetLevelAfterDaycareSteps).
func GetLevelAfterDaycareSteps(snap *catalog.CatalogSnapshot, mon *entity.BoxPokemon, steps uint32) uint8 {
	if mon == nil {
		return 0
	}
	temp := *mon
	temp.Experience += steps
	return entity.GetLevelFromBoxMonExp(snap, &temp)
}

// GetNumLevelsGainedFromSteps devuelve los niveles ganados en la Guardería acotados al levelCap (PBH: GetNumLevelsGainedFromSteps).
func GetNumLevelsGainedFromSteps(dm *DaycareMon, ctx DaycareContext) uint8 {
	if dm == nil || dm.Mon.EffectiveSpecies() == constants.SpeciesNone {
		return 0
	}
	levelBefore := entity.GetLevelFromBoxMonExp(ctx.Snap, &dm.Mon)
	levelAfter := GetLevelAfterDaycareSteps(ctx.Snap, &dm.Mon, dm.Steps)
	levelCap := growth.GetCurrentLevelCap(ctx.CapsCfg, ctx.FlagGet, ctx.VarGet)
	if uint32(levelAfter) > levelCap {
		levelAfter = uint8(levelCap)
	}
	if levelAfter < levelBefore {
		return 0
	}
	return levelAfter - levelBefore
}

// GetDaycareCost devuelve el costo en Pokéyenes de retirar el Pokémon de la Guardería (100 + 100 * niveles; PBH: GetDaycareCostForSelectedMon).
func GetDaycareCost(dm *DaycareMon, ctx DaycareContext) uint32 {
	levelsGained := uint32(GetNumLevelsGainedFromSteps(dm, ctx))
	return 100 + 100*levelsGained
}

func eggGroupsOverlap(g1, g2 [constants.EggGroupsPerMon]constants.EggGroup) bool {
	for i := 0; i < constants.EggGroupsPerMon; i++ {
		for j := 0; j < constants.EggGroupsPerMon; j++ {
			if g1[i] == g2[j] {
				return true
			}
		}
	}
	return false
}

// GetDaycareCompatibilityScore calcula la puntuación de compatibilidad (0, 20, 50 o 70; PBH: GetDaycareCompatibilityScore).
func GetDaycareCompatibilityScore(daycare *DayCare, snap *catalog.CatalogSnapshot) constants.ParentCompatibility {
	if daycare == nil || snap == nil {
		return constants.ParentsIncompatible
	}

	var eggGroups [constants.DaycareMonCount][constants.EggGroupsPerMon]constants.EggGroup
	var species [constants.DaycareMonCount]constants.SpeciesID
	var trainerIDs [constants.DaycareMonCount]uint32
	var genders [constants.DaycareMonCount]constants.MonGender

	for i := 0; i < constants.DaycareMonCount; i++ {
		species[i] = daycare.Mons[i].Mon.EffectiveSpecies()
		trainerIDs[i] = daycare.Mons[i].Mon.OTID
		genders[i] = entity.GetGenderFromSpeciesAndPersonality(snap, species[i], daycare.Mons[i].Mon.Personality)
		eggGroups[i] = snap.Species[species[i]].EggGroups
	}

	if eggGroups[0][0] == constants.EggGroupNoEggsDiscovered || eggGroups[1][0] == constants.EggGroupNoEggsDiscovered {
		return constants.ParentsIncompatible
	}
	if eggGroups[0][0] == constants.EggGroupDitto && eggGroups[1][0] == constants.EggGroupDitto {
		return constants.ParentsIncompatible
	}

	if eggGroups[0][0] == constants.EggGroupDitto || eggGroups[1][0] == constants.EggGroupDitto {
		if trainerIDs[0] == trainerIDs[1] {
			return constants.ParentsLowCompatibility
		}
		return constants.ParentsMedCompatibility
	}

	if genders[0] == genders[1] {
		return constants.ParentsIncompatible
	}
	if genders[0] == constants.MonGenderless || genders[1] == constants.MonGenderless {
		return constants.ParentsIncompatible
	}
	if !eggGroupsOverlap(eggGroups[0], eggGroups[1]) {
		return constants.ParentsIncompatible
	}

	if species[0] == species[1] {
		if trainerIDs[0] == trainerIDs[1] {
			return constants.ParentsMedCompatibility
		}
		return constants.ParentsMaxCompatibility
	}
	if trainerIDs[0] != trainerIDs[1] {
		return constants.ParentsMedCompatibility
	}
	return constants.ParentsLowCompatibility
}

// ModifyBreedingScoreForOvalCharm aplica el bono de Amuleto Oval (20->40, 50->80, 70->88; PBH: ModifyBreedingScoreForOvalCharm).
func ModifyBreedingScoreForOvalCharm(score constants.ParentCompatibility, hasOvalCharm bool) uint8 {
	if hasOvalCharm {
		switch score {
		case constants.ParentsLowCompatibility:
			return 40
		case constants.ParentsMedCompatibility:
			return 80
		case constants.ParentsMaxCompatibility:
			return 88
		}
	}
	return uint8(score)
}

// GetParentToInheritNature determina qué slot (0 o 1) hereda su naturaleza por Piedraeterna, o -1 si no hereda (PBH: GetParentToInheritNature).
func GetParentToInheritNature(r *rng.RNG, daycare *DayCare, ctx DaycareContext) int {
	if daycare == nil {
		return -1
	}
	numWithEverstone := 0
	slot := -1

	for i := 0; i < constants.DaycareMonCount; i++ {
		mon := &daycare.Mons[i].Mon
		if getItemHoldEffect(ctx.Snap, mon.HeldItem) == constants.HoldEffectPreventEvolve &&
			(ctx.CreateCtx.PokemonCfg.NatureInheritance != constants.Gen3 ||
				entity.GetBoxMonGender(ctx.Snap, mon) == constants.MonFemale ||
				isDitto(ctx.Snap, mon.EffectiveSpecies())) {
			slot = i
			numWithEverstone++
		}
	}

	if numWithEverstone >= constants.DaycareMonCount {
		return int(r.Random() & 1)
	}
	if ctx.CreateCtx.PokemonCfg.NatureInheritance > constants.Gen4 {
		return slot
	}
	if r.Random()&1 != 0 {
		return slot
	}
	return -1
}

// TriggerPendingDaycareEgg genera la personalidad del huevo pendiente (con herencia de naturaleza)
// y activa FlagPendingDaycareEgg (PBH: _TriggerPendingDaycareEgg).
func TriggerPendingDaycareEgg(r *rng.RNG, daycare *DayCare, ctx DaycareContext) {
	if daycare == nil {
		return
	}
	personalityRand := rng.LocalRandomSeed(ctx.PersonalitySeed)
	parent := GetParentToInheritNature(r, daycare, ctx)

	if parent < 0 {
		daycare.OffspringPersonality = (uint32(personalityRand.LocalRandom()) << 16) | (uint32(r.Random()%0xFFFE) + 1)
	} else {
		wantedNature := entity.GetNatureFromPersonality(daycare.Mons[parent].Mon.Personality)
		var personality uint32
		for natureTries := 0; natureTries <= 2400; natureTries++ {
			personality = (uint32(personalityRand.LocalRandom()) << 16) | uint32(r.Random())
			if wantedNature == entity.GetNatureFromPersonality(personality) && personality != 0 {
				break
			}
		}
		daycare.OffspringPersonality = personality
	}

	if ctx.FlagSet != nil {
		ctx.FlagSet(constants.FlagPendingDaycareEgg)
	}
}

// RejectEggFromDayCare descarta el huevo pendiente (PBH: RemoveEggFromDayCare).
func RejectEggFromDayCare(daycare *DayCare) {
	if daycare == nil {
		return
	}
	daycare.OffspringPersonality = 0
	daycare.StepCounter = 0
}

// InheritIVs hereda 3 IVs (o 5 con Lazo Destino) respetando Objetos Recios (PBH: InheritIVs con BUGFIX).
func InheritIVs(r *rng.RNG, egg *entity.Pokemon, daycare *DayCare, snap *catalog.CatalogSnapshot) {
	if egg == nil || daycare == nil {
		return
	}
	motherItem := daycare.Mons[0].Mon.HeldItem
	fatherItem := daycare.Mons[1].Mon.HeldItem

	howManyIVs := 3
	if motherItem == constants.ItemDestinyKnot || fatherItem == constants.ItemDestinyKnot {
		howManyIVs = 5
	}

	availableIVs := [constants.NumStats]constants.Stat{
		constants.StatHP,
		constants.StatAtk,
		constants.StatDef,
		constants.StatSpeed,
		constants.StatSpAtk,
		constants.StatSpDef,
	}
	var selectedIVs [5]constants.Stat
	var whichParents [5]int

	start := 0
	motherPower := getItemHoldEffect(snap, motherItem) == constants.HoldEffectPowerItem
	fatherPower := getItemHoldEffect(snap, fatherItem) == constants.HoldEffectPowerItem

	if motherPower && fatherPower {
		whichParents[0] = int(r.Random() % constants.DaycareMonCount)
		selectedIVs[0] = constants.Stat(getItemSecondaryID(snap, daycare.Mons[whichParents[0]].Mon.HeldItem))
		entity.RemoveIVIndexFromList(availableIVs[:], int(selectedIVs[0]))
		start++
	} else if motherPower {
		whichParents[0] = 0
		selectedIVs[0] = constants.Stat(getItemSecondaryID(snap, motherItem))
		entity.RemoveIVIndexFromList(availableIVs[:], int(selectedIVs[0]))
		start++
	} else if fatherPower {
		whichParents[0] = 1
		selectedIVs[0] = constants.Stat(getItemSecondaryID(snap, fatherItem))
		entity.RemoveIVIndexFromList(availableIVs[:], int(selectedIVs[0]))
		start++
	}

	for i := start; i < howManyIVs; i++ {
		idx := int(r.Random() % uint16(int(constants.NumStats)-i))
		selectedIVs[i] = availableIVs[idx]
		entity.RemoveIVIndexFromList(availableIVs[:], idx)
	}

	for i := start; i < howManyIVs; i++ {
		whichParents[i] = int(r.Random() % constants.DaycareMonCount)
	}

	for i := 0; i < howManyIVs; i++ {
		stat := selectedIVs[i]
		if stat < constants.NumStats {
			egg.Box.IVs[stat] = daycare.Mons[whichParents[i]].Mon.IVs[stat]
		}
	}
}

// InheritPokeball hereda la Poké Ball según P_BALL_INHERITING (PBH: InheritPokeball).
func InheritPokeball(r *rng.RNG, egg *entity.Pokemon, father, mother *entity.BoxPokemon, ctx DaycareContext) {
	if egg == nil || father == nil || mother == nil {
		return
	}
	inheritBall := constants.BallPoke
	fatherBall := father.Pokeball
	motherBall := mother.Pokeball
	fatherSpecies := father.EffectiveSpecies()
	motherSpecies := mother.EffectiveSpecies()

	if fatherBall == constants.BallMaster || fatherBall == constants.BallCherish || fatherBall == constants.BallStrange {
		fatherBall = constants.BallPoke
	}
	if motherBall == constants.BallMaster || motherBall == constants.BallCherish || motherBall == constants.BallStrange {
		motherBall = constants.BallPoke
	}

	if ctx.CreateCtx.PokemonCfg.BallInheriting >= constants.Gen7 {
		if entity.GetBaseSpeciesID(ctx.Snap, fatherSpecies) == entity.GetBaseSpeciesID(ctx.Snap, motherSpecies) {
			if r.Random()%2 == 0 {
				inheritBall = motherBall
			} else {
				inheritBall = fatherBall
			}
		} else if motherSpecies != constants.SpeciesDitto {
			inheritBall = motherBall
		} else {
			inheritBall = fatherBall
		}
	} else if ctx.CreateCtx.PokemonCfg.BallInheriting == constants.Gen6 {
		inheritBall = motherBall
	}

	egg.Box.Pokeball = inheritBall
}

// InheritAbility hereda el slot de habilidad (80% normal, 60% oculta en Gen6+; PBH: InheritAbility).
func InheritAbility(r *rng.RNG, egg *entity.Pokemon, father, mother *entity.BoxPokemon, pokeCfg config.PokemonConfig) {
	if egg == nil || father == nil || mother == nil {
		return
	}
	fatherAbility := father.AbilityNum
	motherAbility := mother.AbilityNum
	inheritAbility := motherAbility

	if mother.EffectiveSpecies() == constants.SpeciesDitto {
		if pokeCfg.AbilityInheritance >= constants.Gen6 {
			inheritAbility = fatherAbility
		} else {
			return
		}
	}

	if inheritAbility < 2 && (r.Random()%10 < 8) {
		egg.Box.AbilityNum = inheritAbility
	} else {
		threshold := uint16(8)
		if pokeCfg.AbilityInheritance >= constants.Gen6 {
			threshold = 6
		}
		if r.Random()%10 < threshold {
			egg.Box.AbilityNum = inheritAbility
		}
	}
}

// BuildEggMoveset construye el conjunto de movimientos heredados del huevo (PBH: BuildEggMoveset).
func BuildEggMoveset(egg *entity.Pokemon, father, mother *entity.BoxPokemon, ctx DaycareContext) {
	if egg == nil || father == nil || mother == nil {
		return
	}
	eggSpecies := egg.Box.EffectiveSpecies()
	levelUpMoves := entity.GetLevelUpMovesBySpecies(ctx.Snap, eggSpecies)
	eggMoves := GetEggMoves(ctx.Snap, egg)

	giveOrShift := func(move constants.Move) {
		if entity.GiveMoveToMon(egg, ctx.Snap, move) == constants.MonHasMaxMoves {
			entity.DeleteFirstMoveAndGiveMoveToMon(egg, ctx.Snap, move)
		}
	}

	// Movimientos huevo heredados de la madre (Gen 6+)
	if ctx.CreateCtx.PokemonCfg.MotherEggMoveInheritance >= constants.Gen6 {
		for i := 0; i < constants.MaxMonMoves; i++ {
			m := mother.Moves[i]
			if m == constants.MoveNone {
				break
			}
			for _, em := range eggMoves {
				if m == em {
					giveOrShift(m)
					break
				}
			}
		}
	}

	// Movimientos huevo heredados del padre
	for i := 0; i < constants.MaxMonMoves; i++ {
		m := father.Moves[i]
		if m == constants.MoveNone {
			break
		}
		for _, em := range eggMoves {
			if m == em {
				giveOrShift(m)
				break
			}
		}
	}

	// Herencia de MTs del padre (antes de Gen 6)
	if ctx.CreateCtx.PokemonCfg.TMInheritance < constants.Gen6 {
		for i := 0; i < constants.MaxMonMoves; i++ {
			fm := father.Moves[i]
			if fm == constants.MoveNone {
				continue
			}
			for j := uint32(0); j < uint32(constants.NumTMHMs); j++ {
				_, moveID := growth.GetTMHMItemAndMove(j + 1)
				if fm == moveID && entity.CanLearnTeachableMove(ctx.Snap, egg.Box.SpeciesOrEgg(), moveID) {
					giveOrShift(fm)
				}
			}
		}
	}

	// Movimientos por nivel compartidos por ambos padres
	var shared [constants.MaxMonMoves]constants.Move
	sharedCount := 0
	for i := 0; i < constants.MaxMonMoves; i++ {
		fm := father.Moves[i]
		if fm == constants.MoveNone {
			break
		}
		for j := 0; j < constants.MaxMonMoves; j++ {
			if fm == mother.Moves[j] && fm != constants.MoveNone {
				if sharedCount < constants.MaxMonMoves {
					shared[sharedCount] = fm
					sharedCount++
				}
			}
		}
	}

	for i := 0; i < sharedCount; i++ {
		for _, lum := range levelUpMoves {
			if lum != constants.MoveNone && shared[i] == lum {
				giveOrShift(shared[i])
				break
			}
		}
	}
}

// AlterEggSpeciesWithIncenseItem sustituye la especie bebé por la evolución regular si ningún padre lleva su incienso (PBH: AlterEggSpeciesWithIncenseItem).
func AlterEggSpeciesWithIncenseItem(species *constants.SpeciesID, daycare *DayCare) {
	if species == nil || daycare == nil {
		return
	}
	motherItem := daycare.Mons[0].Mon.HeldItem
	fatherItem := daycare.Mons[1].Mon.HeldItem
	for _, entry := range incenseBabyTable {
		if entry.BabySpecies == *species && motherItem != entry.Item && fatherItem != entry.Item {
			*species = entry.CurrSpecies
			break
		}
	}
}

// GiveMoveIfItem otorga movimientos especiales de cría por objeto equipado (ej. Placaje Eléctrico con Bolaluminosa; PBH: GiveMoveIfItem).
func GiveMoveIfItem(mon *entity.Pokemon, daycare *DayCare, snap *catalog.CatalogSnapshot) {
	if mon == nil || daycare == nil {
		return
	}
	species := mon.Box.EffectiveSpecies()
	motherItem := daycare.Mons[0].Mon.HeldItem
	fatherItem := daycare.Mons[1].Mon.HeldItem

	for _, entry := range breedingSpecialMoveItemTable {
		if entry.Offspring == species && (motherItem == entry.Item || fatherItem == entry.Item) {
			if entity.GiveMoveToMon(mon, snap, entry.Move) == constants.MonHasMaxMoves {
				entity.DeleteFirstMoveAndGiveMoveToMon(mon, snap, entry.Move)
			}
		}
	}
}

// DetermineEggSpeciesAndParentSlots resuelve la especie del huevo y los índices [madre, padre] (PBH: DetermineEggSpeciesAndParentSlots).
func DetermineEggSpeciesAndParentSlots(daycare *DayCare, ctx DaycareContext) (constants.SpeciesID, [constants.DaycareMonCount]uint8) {
	var parentSlots [constants.DaycareMonCount]uint8
	if daycare == nil {
		return constants.SpeciesNone, parentSlots
	}

	var species [constants.DaycareMonCount]constants.SpeciesID
	for i := uint8(0); i < constants.DaycareMonCount; i++ {
		species[i] = daycare.Mons[i].Mon.EffectiveSpecies()
		if species[i] == constants.SpeciesDitto {
			parentSlots[0] = i ^ 1
			parentSlots[1] = i
		} else if entity.GetBoxMonGender(ctx.Snap, &daycare.Mons[i].Mon) == constants.MonFemale {
			parentSlots[0] = i
			parentSlots[1] = i ^ 1
		}
	}

	motherEggSpecies := GetEggSpecies(ctx.Snap, species[parentSlots[0]])
	fatherEggSpecies := GetEggSpecies(ctx.Snap, species[parentSlots[1]])
	hasMotherEverstone := getItemHoldEffect(ctx.Snap, daycare.Mons[parentSlots[0]].Mon.HeldItem) == constants.HoldEffectPreventEvolve
	hasFatherEverstone := getItemHoldEffect(ctx.Snap, daycare.Mons[parentSlots[1]].Mon.HeldItem) == constants.HoldEffectPreventEvolve
	motherIsForeign := entity.IsSpeciesForeignRegionalForm(ctx.Snap, motherEggSpecies, ctx.CurrentRegion)
	fatherIsForeign := entity.IsSpeciesForeignRegionalForm(ctx.Snap, fatherEggSpecies, ctx.CurrentRegion)

	var parentSpecies constants.SpeciesID
	if hasMotherEverstone {
		parentSpecies = motherEggSpecies
	} else if fatherIsForeign && hasFatherEverstone {
		parentSpecies = fatherEggSpecies
	} else if motherIsForeign {
		parentSpecies = entity.GetRegionalFormByRegion(ctx.Snap, motherEggSpecies, ctx.CurrentRegion)
	} else {
		parentSpecies = motherEggSpecies
	}

	eggSpecies := GetEggSpecies(ctx.Snap, parentSpecies)
	maleFlag := (daycare.OffspringPersonality & uint32(constants.EggGenderMale)) != 0

	switch {
	case eggSpecies == constants.SpeciesNidoranF && maleFlag:
		eggSpecies = constants.SpeciesNidoranM
	case eggSpecies == constants.SpeciesIllumise && maleFlag:
		eggSpecies = constants.SpeciesVolbeat
	case ctx.CreateCtx.PokemonCfg.NidoranMDittoBreed >= constants.Gen5 && eggSpecies == constants.SpeciesNidoranM && !maleFlag:
		eggSpecies = constants.SpeciesNidoranF
	case ctx.CreateCtx.PokemonCfg.NidoranMDittoBreed >= constants.Gen5 && eggSpecies == constants.SpeciesVolbeat && !maleFlag:
		eggSpecies = constants.SpeciesIllumise
	case eggSpecies == constants.SpeciesManaphy:
		eggSpecies = constants.SpeciesPhione
	case entity.GetBaseSpeciesID(ctx.Snap, eggSpecies) == constants.SpeciesRotom:
		eggSpecies = constants.SpeciesRotom
	case entity.GetBaseSpeciesID(ctx.Snap, eggSpecies) == constants.SpeciesScatterbug:
		eggSpecies = ctx.CreateCtx.PokemonCfg.ScatterbugLineFormBreed
	case entity.GetBaseSpeciesID(ctx.Snap, eggSpecies) == constants.SpeciesFurfrou:
		eggSpecies = constants.SpeciesFurfrou
	case eggSpecies == constants.SpeciesSinisteaAntique:
		eggSpecies = constants.SpeciesSinisteaPhony
	case eggSpecies == constants.SpeciesPoltchageistArtisan:
		eggSpecies = constants.SpeciesPoltchageistCounterfeit
	case eggSpecies == constants.SpeciesMimikyuTotemDisguised:
		eggSpecies = constants.SpeciesMimikyuDisguised
	case eggSpecies == constants.SpeciesTogedemaruTotem:
		eggSpecies = constants.SpeciesTogedemaru
	}

	// Si el otro padre es macho/sin género y parentSlots[1] es Ditto, Ditto actúa como slot madre (0).
	if species[parentSlots[1]] == constants.SpeciesDitto &&
		entity.GetBoxMonGender(ctx.Snap, &daycare.Mons[parentSlots[0]].Mon) != constants.MonFemale {
		parentSlots[0], parentSlots[1] = parentSlots[1], parentSlots[0]
	}

	return eggSpecies, parentSlots
}

func setInitialEggData(r *rng.RNG, mon *entity.Pokemon, species constants.SpeciesID, personality uint32, ctx DaycareContext) {
	hatchLevel := constants.EggHatchLevel(ctx.CreateCtx.PokemonCfg.EggHatchLevel)
	entity.CreateMonWithIVs(r, ctx.Snap, ctx.CreateCtx, mon, species, hatchLevel, personality, entity.OTIDPlayerID(), constants.UseRandomIVs)
	mon.Box.Pokeball = constants.BallPoke
	mon.Box.Nickname = japaneseEggNickname
	if ctx.Snap != nil {
		mon.Box.Friendship = ctx.Snap.Species[species].EggCycles
	}
	mon.Box.MetLevel = 0
	mon.Box.Language = constants.LanguageJapanese
}

// CreateEgg crea un Huevo independiente (p. ej. el huevo de Lavacalda; PBH: CreateEgg).
func CreateEgg(r *rng.RNG, mon *entity.Pokemon, species constants.SpeciesID, setHotSpringsLocation bool, ctx DaycareContext) {
	if mon == nil {
		return
	}
	hatchLevel := constants.EggHatchLevel(ctx.CreateCtx.PokemonCfg.EggHatchLevel)
	entity.CreateRandomMonWithIVs(r, ctx.Snap, ctx.CreateCtx, mon, species, hatchLevel, constants.UseRandomIVs)
	mon.Box.Pokeball = constants.BallPoke
	mon.Box.Nickname = japaneseEggNickname
	if ctx.Snap != nil {
		mon.Box.Friendship = ctx.Snap.Species[species].EggCycles
	}
	mon.Box.MetLevel = 0
	mon.Box.Language = constants.LanguageJapanese
	if setHotSpringsLocation {
		mon.Box.MetLocation = constants.MetlocSpecialEgg
	}
	mon.Box.IsEgg = true
}

// GiveEggFromDaycare genera el Huevo listo para entregarse al equipo del jugador y limpia el estado pendiente
// (PBH: _GiveEggFromDaycare). Devuelve (egg, ok).
func GiveEggFromDaycare(r *rng.RNG, daycare *DayCare, ctx DaycareContext) (entity.Pokemon, bool) {
	var egg entity.Pokemon
	entity.ZeroMonData(&egg)
	if daycare == nil {
		return egg, false
	}
	if GetDaycareCompatibilityScore(daycare, ctx.Snap) == constants.ParentsIncompatible {
		return egg, false
	}

	species, parentSlots := DetermineEggSpeciesAndParentSlots(daycare, ctx)
	if ctx.CreateCtx.PokemonCfg.IncenseBreeding < constants.Gen9 {
		AlterEggSpeciesWithIncenseItem(&species, daycare)
	}

	setInitialEggData(r, &egg, species, daycare.OffspringPersonality, ctx)
	InheritIVs(r, &egg, daycare, ctx.Snap)
	InheritPokeball(r, &egg, &daycare.Mons[parentSlots[1]].Mon, &daycare.Mons[parentSlots[0]].Mon, ctx)
	BuildEggMoveset(&egg, &daycare.Mons[parentSlots[1]].Mon, &daycare.Mons[parentSlots[0]].Mon, ctx)
	if ctx.CreateCtx.PokemonCfg.AbilityInheritance >= constants.Gen6 {
		InheritAbility(r, &egg, &daycare.Mons[parentSlots[1]].Mon, &daycare.Mons[parentSlots[0]].Mon, ctx.CreateCtx.PokemonCfg)
	}
	GiveMoveIfItem(&egg, daycare, ctx.Snap)

	egg.Box.IsEgg = true
	RejectEggFromDayCare(daycare)
	return egg, true
}

func eggCycleStepThreshold(gen constants.Gen) uint32 {
	switch {
	case gen >= constants.Gen8:
		return 128
	case gen == constants.Gen5 || gen == constants.Gen6:
		return 257
	case gen == constants.Gen4:
		return 255
	default: // <= Gen3 o Gen7
		return 256
	}
}

// TryProduceOrHatchEgg procesa un paso del jugador: suma pasos en Guardería, comprueba generación de huevo
// y descuenta ciclos de eclosión de los huevos en el equipo (PBH: TryProduceOrHatchEgg / ShouldEggHatch).
// Devuelve (true, partyIndex) si un huevo está listo para eclosionar.
func TryProduceOrHatchEgg(r *rng.RNG, daycare *DayCare, party []entity.Pokemon, partyCount int, ctx DaycareContext) (bool, int) {
	if daycare == nil {
		return false, -1
	}

	validMons := 0
	for i := 0; i < constants.DaycareMonCount; i++ {
		if daycare.Mons[i].Mon.HasSpecies {
			daycare.Mons[i].Steps++
			validMons++
		}
	}

	// Comprobar si se produce un Huevo cada 256 pasos (steps & 0xFF == 0xFF)
	if daycare.OffspringPersonality == 0 && validMons == constants.DaycareMonCount && (daycare.Mons[1].Steps&0xFF) == 0xFF {
		hasOvalCharm := ctx.HasBagItem != nil && ctx.HasBagItem(constants.ItemOvalCharm, 1)
		compat := ModifyBreedingScoreForOvalCharm(GetDaycareCompatibilityScore(daycare, ctx.Snap), hasOvalCharm)
		if uint32(compat) > (uint32(r.Random())*100)/0xFFFF {
			TriggerPendingDaycareEgg(r, daycare, ctx)
		}
	}

	// Comprobar ciclo de eclosión de huevos en el equipo
	daycare.StepCounter++
	if daycare.StepCounter >= eggCycleStepThreshold(ctx.CreateCtx.PokemonCfg.EggCycleLength) {
		daycare.StepCounter = 0
		toSub := GetEggCyclesToSubtract(party, partyCount, ctx.Snap)

		limit := min(partyCount, len(party))
		for i := 0; i < limit; i++ {
			mon := &party[i]
			if !mon.Box.IsEggOrBadEgg() || mon.Box.IsBadEgg {
				continue
			}
			eggCycles := mon.Box.Friendship
			if eggCycles != 0 {
				if eggCycles >= toSub {
					eggCycles -= toSub
				} else {
					eggCycles--
				}
				mon.Box.Friendship = eggCycles
			} else {
				return true, i
			}
		}
	}

	return false, -1
}

// NameHasGenderSymbol indica si el nombre contiene exclusivamente el símbolo del género dado (PBH: NameHasGenderSymbol).
func NameHasGenderSymbol(name string, gender constants.MonGender) bool {
	maleCount := 0
	femaleCount := 0
	for _, ch := range name {
		switch ch {
		case '♂':
			maleCount++
		case '♀':
			femaleCount++
		}
	}
	if gender == constants.MonMale && maleCount != 0 && femaleCount == 0 {
		return true
	}
	if gender == constants.MonFemale && femaleCount != 0 && maleCount == 0 {
		return true
	}
	return false
}
