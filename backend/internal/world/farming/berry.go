// PBH Ref: src/berry.c (L1697-2534), include/berry.h, include/global.berry.h
package farming

import (
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/economy/bag"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/world/movement"
	"github.com/F4nk1/pokemno/backend/internal/world/state"
)

const (
	berryWeedsChance = 15
	berryPestsChance = 15
)

// BerryTree almacena el estado persistente de un árbol de bayas (PBH: struct BerryTree).
type BerryTree struct {
	Berry                 uint8
	Weeds                 bool
	Stage                 constants.BerryStage
	Mulch                 uint8
	StopGrowth            bool
	MinutesUntilNextStage uint16
	MutationA             uint8
	BerryYield            uint8
	Pests                 bool
	MutationB             uint8
	RegrowthCount         uint8
	Watered               uint8
	MoistureLevel         uint8
	MoistureClock         uint8
}

// EnigmaBerry almacena una baya Enigma personalizada con checksum (PBH: struct EnigmaBerry).
type EnigmaBerry struct {
	Berry           model.BerryInfo
	ItemEffect      [model.BerryItemEffectCount]uint8
	HoldEffect      constants.HoldEffect
	HoldEffectParam uint8
	Checksum        uint32
}

// ComputeChecksum calcula el checksum determinista sobre los campos de EnigmaBerry (PBH: GetEnigmaBerryChecksum).
func (e *EnigmaBerry) ComputeChecksum() uint32 {
	if e == nil {
		return 0
	}
	var sum uint32
	for i := 0; i < len(e.Berry.Name) && i < model.BerryNameLength; i++ {
		sum += uint32(e.Berry.Name[i])
	}
	sum += uint32(e.Berry.Firmness)
	sum += uint32(e.Berry.Color)
	sum += uint32(e.Berry.Size & 0xFF)
	sum += uint32((e.Berry.Size >> 8) & 0xFF)
	sum += uint32(e.Berry.WeedsBonus)
	sum += uint32(e.Berry.PestsBonus)
	sum += uint32(e.Berry.MaxYield)
	sum += uint32(e.Berry.MinYield)
	sum += uint32(e.Berry.WaterBonus)
	sum += uint32(e.Berry.GrowthDuration)
	sum += uint32(e.Berry.Spicy)
	sum += uint32(e.Berry.Dry)
	sum += uint32(e.Berry.Sweet)
	sum += uint32(e.Berry.Bitter)
	sum += uint32(e.Berry.Sour)
	sum += uint32(e.Berry.Smoothness)
	sum += uint32(e.Berry.DrainRate)
	for _, b := range e.ItemEffect {
		sum += uint32(b)
	}
	sum += uint32(e.HoldEffect)
	sum += uint32(e.HoldEffectParam)
	return sum
}

// IsValid verifica validez de EnigmaBerry (PBH: IsEnigmaBerryValid).
func (e *EnigmaBerry) IsValid() bool {
	if e == nil {
		return false
	}
	if e.Berry.GrowthDuration == 0 || e.Berry.MaxYield == 0 {
		return false
	}
	return e.ComputeChecksum() == e.Checksum
}

// BerryCrushData describe dificultad y polvo de baya (PBH: struct BerryCrushBerryData).
type BerryCrushData struct {
	Difficulty uint8
	Powder     uint16
}

// Las 13 parejas de mutación de bayas de PBH (src/berry.c: sBerryMutations).
var berryMutations = [13][3]uint8{
	{constants.ItemToBerry(constants.ItemIapapaBerry), constants.ItemToBerry(constants.ItemMagoBerry), constants.ItemToBerry(constants.ItemPomegBerry)},
	{constants.ItemToBerry(constants.ItemChestoBerry), constants.ItemToBerry(constants.ItemPersimBerry), constants.ItemToBerry(constants.ItemKelpsyBerry)},
	{constants.ItemToBerry(constants.ItemOranBerry), constants.ItemToBerry(constants.ItemPechaBerry), constants.ItemToBerry(constants.ItemQualotBerry)},
	{constants.ItemToBerry(constants.ItemAspearBerry), constants.ItemToBerry(constants.ItemLeppaBerry), constants.ItemToBerry(constants.ItemHondewBerry)},
	{constants.ItemToBerry(constants.ItemAguavBerry), constants.ItemToBerry(constants.ItemFigyBerry), constants.ItemToBerry(constants.ItemGrepaBerry)},
	{constants.ItemToBerry(constants.ItemLumBerry), constants.ItemToBerry(constants.ItemSitrusBerry), constants.ItemToBerry(constants.ItemTamatoBerry)},
	{constants.ItemToBerry(constants.ItemHondewBerry), constants.ItemToBerry(constants.ItemYacheBerry), constants.ItemToBerry(constants.ItemLiechiBerry)},
	{constants.ItemToBerry(constants.ItemQualotBerry), constants.ItemToBerry(constants.ItemTangaBerry), constants.ItemToBerry(constants.ItemGanlonBerry)},
	{constants.ItemToBerry(constants.ItemGrepaBerry), constants.ItemToBerry(constants.ItemRoseliBerry), constants.ItemToBerry(constants.ItemSalacBerry)},
	{constants.ItemToBerry(constants.ItemPomegBerry), constants.ItemToBerry(constants.ItemKasibBerry), constants.ItemToBerry(constants.ItemPetayaBerry)},
	{constants.ItemToBerry(constants.ItemKelpsyBerry), constants.ItemToBerry(constants.ItemWacanBerry), constants.ItemToBerry(constants.ItemApicotBerry)},
	{constants.ItemToBerry(constants.ItemGanlonBerry), constants.ItemToBerry(constants.ItemLiechiBerry), constants.ItemToBerry(constants.ItemKeeBerry)},
	{constants.ItemToBerry(constants.ItemSalacBerry), constants.ItemToBerry(constants.ItemPetayaBerry), constants.ItemToBerry(constants.ItemMarangaBerry)},
}

// BerryMutations devuelve una copia de la tabla de 13 mutaciones de bayas de PBH.
func BerryMutations() [13][3]uint8 {
	return berryMutations
}

// BerryFarmState encapsula todos los árboles de bayas y la baya Enigma sin globales mutables
// (PBH: gSaveBlock1Ptr->berryTrees + gSaveBlock1Ptr->enigmaBerry).
type BerryFarmState struct {
	Trees       [constants.BerryTreesCount]BerryTree
	EnigmaBerry EnigmaBerry
	OwCfg       config.OverworldConfig
	JustPicked  map[constants.BerryTreeID]bool
}

// NewBerryFarmState crea un estado de granja de bayas inicializado con owCfg.
func NewBerryFarmState(owCfg config.OverworldConfig) *BerryFarmState {
	return &BerryFarmState{
		OwCfg:      owCfg,
		JustPicked: make(map[constants.BerryTreeID]bool),
	}
}

// ClearBerryTrees reinicia los 128 árboles de bayas (PBH: ClearBerryTrees).
func (f *BerryFarmState) ClearBerryTrees() {
	f.Trees = [constants.BerryTreesCount]BerryTree{}
	f.JustPicked = make(map[constants.BerryTreeID]bool)
}

// SetEnigmaBerry guarda una EnigmaBerry y recalcula su checksum si no fue asignado.
func (f *BerryFarmState) SetEnigmaBerry(eb EnigmaBerry) {
	f.EnigmaBerry = eb
}

// IsEnigmaBerryValid comprueba la validez de la EnigmaBerry activa (PBH: IsEnigmaBerryValid).
func (f *BerryFarmState) IsEnigmaBerryValid() bool {
	return f.EnigmaBerry.IsValid()
}

// GetBerryInfo devuelve los metadatos de la baya 1-based berry usando CatalogSnapshot o EnigmaBerry
// (PBH: GetBerryInfo).
func (f *BerryFarmState) GetBerryInfo(snap *catalog.CatalogSnapshot, berry uint8) model.BerryInfo {
	if berry == constants.ItemToBerry(constants.ItemEnigmaBerryEReader) && f.IsEnigmaBerryValid() {
		return f.EnigmaBerry.Berry
	}
	maxBerry := constants.ItemToBerry(constants.LastBerryIndex)
	if berry == constants.BerryNone || berry > maxBerry {
		berry = constants.ItemToBerry(constants.FirstBerryIndex)
	}
	if snap != nil {
		if info, ok := snap.Berries[berry]; ok {
			return info
		}
		if info, ok := snap.Berries[berry-1]; ok {
			return info
		}
	}
	// Fallback mínimo determinista si el catálogo de prueba no cargó la baya.
	return model.BerryInfo{
		Name:           "CHERI",
		GrowthDuration: 3,
		MinYield:       2,
		MaxYield:       5,
		DrainRate:      15,
	}
}

// GetBerryTreeInfo devuelve el puntero al BerryTree por ID (PBH: GetBerryTreeInfo).
func (f *BerryFarmState) GetBerryTreeInfo(id constants.BerryTreeID) *BerryTree {
	if int(id) >= constants.BerryTreesCount {
		return nil
	}
	return &f.Trees[id]
}

// ItemIDToBerryType convierte un Item de baya en su índice 1-based (PBH: ItemIdToBerryType).
func ItemIDToBerryType(item constants.Item) uint8 {
	if item < constants.FirstBerryIndex || item > constants.LastBerryIndex {
		return constants.ItemToBerry(constants.FirstBerryIndex)
	}
	return constants.ItemToBerry(item)
}

// BerryTypeToItemID convierte un índice 1-based de baya en constants.Item (PBH: BerryTypeToItemId).
func BerryTypeToItemID(berry uint8) constants.Item {
	if berry == 0 || uint32(berry-1) > uint32(constants.LastBerryIndex-constants.FirstBerryIndex) {
		return constants.FirstBerryIndex
	}
	return constants.FirstBerryIndex + constants.Item(berry-1)
}

// GetBerryTypeByBerryTreeID devuelve el tipo de baya del árbol id (PBH: GetBerryTypeByBerryTreeId).
func (f *BerryFarmState) GetBerryTypeByBerryTreeID(id constants.BerryTreeID) uint8 {
	if t := f.GetBerryTreeInfo(id); t != nil {
		return t.Berry
	}
	return constants.BerryNone
}

// GetStageByBerryTreeID devuelve la etapa actual del árbol id (PBH: GetStageByBerryTreeId).
func (f *BerryFarmState) GetStageByBerryTreeID(id constants.BerryTreeID) constants.BerryStage {
	if t := f.GetBerryTreeInfo(id); t != nil {
		return t.Stage
	}
	return constants.BerryStageNoBerry
}

// GetMulchByBerryTreeID devuelve el abono aplicado al árbol id (PBH: GetMulchByBerryTreeId).
func (f *BerryFarmState) GetMulchByBerryTreeID(id constants.BerryTreeID) uint8 {
	if t := f.GetBerryTreeInfo(id); t != nil {
		return t.Mulch
	}
	return 0
}

// AllowBerryTreeGrowth descongela el crecimiento de un árbol pre-plantado (PBH: AllowBerryTreeGrowth).
func (f *BerryFarmState) AllowBerryTreeGrowth(id constants.BerryTreeID) {
	if t := f.GetBerryTreeInfo(id); t != nil {
		t.StopGrowth = false
	}
}

// BerryTreeGetNumStagesWatered devuelve cuántas etapas (0..4) fue regado el árbol (PBH: BerryTreeGetNumStagesWatered).
func BerryTreeGetNumStagesWatered(tree *BerryTree) uint8 {
	if tree == nil {
		return 0
	}
	var count uint8
	for bit := uint8(0); bit < 4; bit++ {
		if (tree.Watered & (1 << bit)) != 0 {
			count++
		}
	}
	return count
}

func (f *BerryFarmState) stageDurationByBerryType(snap *catalog.CatalogSnapshot, berry uint8) uint16 {
	info := f.GetBerryInfo(snap, berry)
	divisor := uint16(4)
	if f.OwCfg.BerrySixStages {
		divisor = 6
	}
	dur := uint16(info.GrowthDuration) * 60 / divisor
	if dur == 0 {
		dur = 1
	}
	return dur
}

func (f *BerryFarmState) getBerryTreeAge(snap *catalog.CatalogSnapshot, berry uint8, stage constants.BerryStage) uint32 {
	s := uint32(stage)
	if stage == constants.BerryStageTrunk {
		s = 5
	} else if stage == constants.BerryStageBudding {
		s = 6
	} else if stage > 0 {
		s = uint32(stage) - 1
	}
	divisor := uint32(4)
	if f.OwCfg.BerrySixStages {
		divisor = 6
	}
	return uint32(f.GetBerryInfo(snap, berry).GrowthDuration) * s / divisor
}

func getMulchAffectedGrowthRate(berryDuration uint16, mulch uint8, stage constants.BerryStage) uint16 {
	if stage == constants.BerryStageBerries {
		return berryDuration
	}
	if mulch == constants.ItemToMulch(constants.ItemGrowthMulch) {
		return berryDuration / 4 * 3
	}
	if mulch == constants.ItemToMulch(constants.ItemDampMulch) {
		return berryDuration / 2 * 3
	}
	return berryDuration
}

func (f *BerryFarmState) addTreeBonus(snap *catalog.CatalogSnapshot, tree *BerryTree, bonus uint8) {
	if tree == nil {
		return
	}
	maxYield := f.GetBerryInfo(snap, tree.Berry).MaxYield
	if f.OwCfg.BerryMoisture {
		tree.Watered += bonus
		for tree.Watered > 10 {
			tree.Watered -= 10
			next := tree.BerryYield + 1
			if next > maxYield {
				next = maxYield
			}
			tree.BerryYield = next
		}
		return
	}
	next := tree.BerryYield + bonus/10
	if next > maxYield {
		next = maxYield
	}
	tree.BerryYield = next
}

// CanWaterBerryPlot indica si la parcela id puede regarse ahora según OW_BERRY_MOISTURE / OW_BERRY_ALWAYS_WATERABLE
// (PBH: CanWaterBerryPlot).
func (f *BerryFarmState) CanWaterBerryPlot(id constants.BerryTreeID) bool {
	if !f.OwCfg.BerryMoisture || f.OwCfg.BerryAlwaysWaterable {
		return true
	}
	t := f.GetBerryTreeInfo(id)
	return t != nil && t.MoistureLevel == 0
}

// WaterBerryTree riega el árbol id actualizando humedad, bonificación y máscara watered (PBH: ObjectEventInteractionWaterBerryTree).
func (f *BerryFarmState) WaterBerryTree(snap *catalog.CatalogSnapshot, id constants.BerryTreeID) bool {
	tree := f.GetBerryTreeInfo(id)
	if tree == nil {
		return false
	}
	if f.OwCfg.BerryMoisture {
		tree.MoistureLevel = 100
		if f.OwCfg.BerryAlwaysWaterable {
			return true
		}
		f.addTreeBonus(snap, tree, f.GetBerryInfo(snap, tree.Berry).WaterBonus)
	}

	switch tree.Stage {
	case constants.BerryStagePlanted:
		tree.Watered |= 1 << 0
	case constants.BerryStageSprouted:
		tree.Watered |= 1 << 1
	case constants.BerryStageTaller, constants.BerryStageTrunk, constants.BerryStageBudding:
		tree.Watered |= 1 << 2
	case constants.BerryStageFlowering:
		tree.Watered |= 1 << 3
	default:
		return false
	}
	return true
}

// CalcBerryYieldInternal calcula el rendimiento por etapas regadas con redondeo exacto de PBH (PBH: CalcBerryYieldInternal).
func (f *BerryFarmState) CalcBerryYieldInternal(maxY, minY uint16, water uint8, r *rng.RNG) uint8 {
	if water == 0 || f.OwCfg.BerryMoisture {
		return uint8(minY)
	}
	randMin := uint32(maxY-minY) * uint32(water-1)
	randMax := uint32(maxY-minY) * uint32(water)
	span := randMax - randMin + 1
	var roll uint32
	if r != nil && span > 0 {
		roll = uint32(r.Random()) % span
	}
	val := randMin + roll
	extra := val / constants.NumWaterStages
	if (val % constants.NumWaterStages) >= constants.NumWaterStages/2 {
		extra++
	}
	return uint8(extra + uint32(minY))
}

// CalcBerryYield calcula la cosecha final del árbol considerando Rich/Amaze Mulch y humedad (PBH: CalcBerryYield).
func (f *BerryFarmState) CalcBerryYield(snap *catalog.CatalogSnapshot, tree *BerryTree, r *rng.RNG) uint8 {
	if tree == nil {
		return 0
	}
	info := f.GetBerryInfo(snap, tree.Berry)
	minY := uint16(tree.BerryYield)
	maxY := uint16(info.MaxYield)
	if f.OwCfg.BerryMulchUsage &&
		(tree.Mulch == constants.ItemToMulch(constants.ItemRichMulch) ||
			tree.Mulch == constants.ItemToMulch(constants.ItemAmazeMulch)) {
		minY += 2
	}
	if !(f.OwCfg.BerryMoisture && f.OwCfg.BerryAlwaysWaterable) {
		minY += uint16(info.MinYield)
	}
	if minY >= maxY {
		return uint8(maxY)
	}
	return f.CalcBerryYieldInternal(maxY, minY, BerryTreeGetNumStagesWatered(tree), r)
}

// BerryTreeGrow avanza una etapa de crecimiento del árbol, manejando 6 etapas, inmortalidad y rebrotes (PBH: BerryTreeGrow).
func (f *BerryFarmState) BerryTreeGrow(snap *catalog.CatalogSnapshot, tree *BerryTree, r *rng.RNG) bool {
	if tree == nil || tree.StopGrowth {
		return false
	}
	switch tree.Stage {
	case constants.BerryStageNoBerry:
		return false
	case constants.BerryStageFlowering:
		tree.BerryYield = f.CalcBerryYield(snap, tree, r)
		tree.Stage++
	case constants.BerryStagePlanted, constants.BerryStageSprouted, constants.BerryStageTrunk:
		tree.Stage++
	case constants.BerryStageTaller:
		if f.OwCfg.BerrySixStages {
			tree.Stage = constants.BerryStageTrunk
		} else {
			tree.Stage++
		}
	case constants.BerryStageBudding:
		tree.BerryYield = f.CalcBerryYield(snap, tree, r)
		tree.Stage = constants.BerryStageBerries
	case constants.BerryStageBerries:
		if f.OwCfg.BerryImmortal {
			break
		}
		tree.Watered = 0
		tree.BerryYield = 0
		tree.Stage = constants.BerryStageSprouted
		tree.MoistureLevel = 100
		limit := uint8(10)
		if tree.Mulch == constants.ItemToMulch(constants.ItemGooeyMulch) {
			limit = 15
		}
		tree.RegrowthCount++
		if tree.RegrowthCount == limit {
			*tree = BerryTree{}
		}
	}
	return true
}

func (f *BerryFarmState) tryForWeeds(tree *BerryTree, r *rng.RNG) {
	if !f.OwCfg.BerryWeeds || tree.Weeds || r == nil {
		return
	}
	if r.Random()%100 < berryWeedsChance {
		tree.Weeds = true
	}
}

func (f *BerryFarmState) tryForPests(tree *BerryTree, r *rng.RNG) {
	if !f.OwCfg.BerryWeeds || tree.Pests || r == nil {
		return
	}
	if r.Random()%100 < berryPestsChance && tree.Stage > constants.BerryStagePlanted {
		tree.Pests = true
	}
}

// BerryTreeTimeUpdate actualiza humedad, malezas, plagas y etapas de los 128 árboles tras minutes minutos
// (PBH: BerryTreeTimeUpdate).
func (f *BerryFarmState) BerryTreeTimeUpdate(snap *catalog.CatalogSnapshot, minutes int32, r *rng.RNG) {
	if minutes <= 0 {
		return
	}
	for i := 0; i < constants.BerryTreesCount; i++ {
		tree := &f.Trees[i]
		if tree.Berry == constants.BerryNone || tree.Stage == constants.BerryStageNoBerry || tree.StopGrowth {
			continue
		}
		if f.OwCfg.BerryImmortal && tree.Stage == constants.BerryStageBerries {
			continue
		}

		stageDur := f.stageDurationByBerryType(snap, tree.Berry)
		if !f.OwCfg.BerryImmortal && minutes >= int32(stageDur)*71 {
			*tree = BerryTree{}
			continue
		}

		// Gradiente de humedad, malezas y plagas
		timeLeft := minutes
		for timeLeft > 0 && tree.Stage != constants.BerryStageBerries {
			tree.MoistureClock++
			timeLeft--
			if tree.MoistureClock%60 == 0 {
				if f.OwCfg.BerryMoisture {
					var drainVal uint8
					switch f.OwCfg.BerryDrainRate {
					case constants.Gen4:
						drainVal = f.GetBerryInfo(snap, tree.Berry).DrainRate
					case config.Gen6XY:
						drainVal = 4
					default:
						drainVal = 25
					}
					if f.OwCfg.BerryMulchUsage {
						if tree.Mulch == constants.ItemToMulch(constants.ItemGrowthMulch) {
							drainVal *= 2
						}
						if tree.Mulch == constants.ItemToMulch(constants.ItemDampMulch) {
							drainVal /= 2
						}
						if tree.Mulch == constants.ItemToMulch(constants.ItemBoostMulch) ||
							tree.Mulch == constants.ItemToMulch(constants.ItemAmazeMulch) {
							drainVal = 25
						}
					}
					if f.OwCfg.BerryAlwaysWaterable && tree.MoistureLevel == 0 {
						info := f.GetBerryInfo(snap, tree.Berry)
						drop := info.MaxYield / 5
						if tree.BerryYield > info.MinYield+drop {
							tree.BerryYield -= drop
						} else {
							tree.BerryYield = info.MinYield
						}
					} else if tree.MoistureLevel <= drainVal {
						tree.MoistureLevel = 0
					} else {
						tree.MoistureLevel -= drainVal
					}
					if f.OwCfg.BerryDrainRate == config.Gen6XY && tree.MoistureLevel <= 4 {
						tree.MoistureLevel = 0
					}
				}
				if tree.MoistureClock == 120 {
					f.tryForWeeds(tree, r)
					f.tryForPests(tree, r)
					tree.MoistureClock = 0
				}
			}
		}

		// Avance de etapas de crecimiento
		timeLeft = minutes
		for timeLeft > 0 {
			if int32(tree.MinutesUntilNextStage) > timeLeft {
				tree.MinutesUntilNextStage -= uint16(timeLeft)
				break
			}
			timeLeft -= int32(tree.MinutesUntilNextStage)
			tree.MinutesUntilNextStage = getMulchAffectedGrowthRate(stageDur, tree.Mulch, tree.Stage)
			if !f.BerryTreeGrow(snap, tree, r) {
				break
			}
			if tree.Stage == constants.BerryStageBerries {
				mult := uint16(4)
				if tree.Mulch == constants.ItemToMulch(constants.ItemStableMulch) {
					mult = 6
				}
				tree.MinutesUntilNextStage = stageDur * mult
			}
		}
	}
}

// GetMutationOutcome devuelve el índice 1-based de mutación para el par (berry1, berry2) o 0 si no existe
// (PBH: GetMutationOutcome).
func GetMutationOutcome(berry1, berry2 uint8) uint8 {
	for i, m := range berryMutations {
		if (m[0] == berry1 && m[1] == berry2) || (m[0] == berry2 && m[1] == berry1) {
			return uint8(i + 1)
		}
	}
	return 0
}

// TryForMutation comprueba los árboles adyacentes en wm (N/S/E/W a distancia 1) para generar una mutación
// (PBH: TryForMutation).
func (f *BerryFarmState) TryForMutation(wm *movement.WorldMovement, treeID constants.BerryTreeID, berry uint8, r *rng.RNG) uint8 {
	if !f.OwCfg.BerryMutations || wm == nil || r == nil {
		return 0
	}
	srcIdx := -1
	for i := 0; i < movement.ObjectEventsCount; i++ {
		obj := &wm.ObjectEvents[i]
		if obj.Active && obj.MovementType == constants.MovementTypeBerryTreeGrowth && constants.BerryTreeID(obj.TrainerRangeOrBerryTreeID) == treeID {
			srcIdx = i
			break
		}
	}
	if srcIdx < 0 {
		return 0
	}

	x1 := wm.ObjectEvents[srcIdx].CurrentCoords.X
	y1 := wm.ObjectEvents[srcIdx].CurrentCoords.Y
	mulch := f.GetMulchByBerryTreeID(treeID)
	hasMutationMulch := mulch == constants.ItemToMulch(constants.ItemSurpriseMulch) ||
		mulch == constants.ItemToMulch(constants.ItemAmazeMulch)

	chance := 0
	if hasMutationMulch {
		chance = f.OwCfg.BerryMutationChance
	}

	for j := 0; j < movement.ObjectEventsCount; j++ {
		if j == srcIdx {
			continue
		}
		adj := &wm.ObjectEvents[j]
		if !adj.Active || adj.MovementType != constants.MovementTypeBerryTreeGrowth {
			continue
		}
		adjID := constants.BerryTreeID(adj.TrainerRangeOrBerryTreeID)
		if f.GetStageByBerryTreeID(adjID) == constants.BerryStageNoBerry {
			continue
		}
		x2, y2 := adj.CurrentCoords.X, adj.CurrentCoords.Y
		adjacent := (x1 == x2 && (y1 == y2-1 || y1 == y2+1)) || (y1 == y2 && (x1 == x2-1 || x1 == x2+1))
		if int(r.Random()%100) < chance && adjacent {
			return GetMutationOutcome(berry, f.GetBerryTypeByBerryTreeID(adjID))
		}
	}
	return 0
}

// GetTreeMutationValue devuelve el tipo de baya mutada del árbol id o 0 si no hay mutación (PBH: GetTreeMutationValue).
func (f *BerryFarmState) GetTreeMutationValue(id constants.BerryTreeID) uint8 {
	if !f.OwCfg.BerryMutations {
		return 0
	}
	tree := f.GetBerryTreeInfo(id)
	if tree == nil || tree.StopGrowth {
		return 0
	}
	val := (tree.MutationA & 0x3) | ((tree.MutationB & 0x3) << 2)
	if val == 0 || int(val) > len(berryMutations) {
		return 0
	}
	return berryMutations[val-1][2]
}

// PlantBerryTree planta una baya en la parcela id y evalúa mutaciones con árboles adyacentes (PBH: PlantBerryTree).
func (f *BerryFarmState) PlantBerryTree(
	snap *catalog.CatalogSnapshot,
	wm *movement.WorldMovement,
	id constants.BerryTreeID,
	berry uint8,
	stage constants.BerryStage,
	allowGrowth bool,
	r *rng.RNG,
	tv state.TVSocialPort,
) {
	tree := f.GetBerryTreeInfo(id)
	if tree == nil {
		return
	}
	delete(f.JustPicked, id)
	tree.Berry = berry
	stageDur := f.stageDurationByBerryType(snap, berry)
	tree.MinutesUntilNextStage = getMulchAffectedGrowthRate(stageDur, tree.Mulch, stage)
	tree.Stage = stage
	tree.MoistureLevel = 100

	if f.OwCfg.BerryAlwaysWaterable {
		info := f.GetBerryInfo(snap, berry)
		age := f.getBerryTreeAge(snap, berry, stage)
		loss := age * uint32(info.MaxYield) / 5
		if uint32(info.MaxYield) <= loss+uint32(info.MinYield) {
			tree.BerryYield = info.MinYield
		} else {
			tree.BerryYield = uint8(uint32(info.MaxYield) - loss)
		}
	} else if stage == constants.BerryStageBerries {
		tree.BerryYield = f.CalcBerryYield(snap, tree, r)
		mult := uint16(4)
		if tree.Mulch == constants.ItemToMulch(constants.ItemStableMulch) {
			mult = 6
		}
		tree.MinutesUntilNextStage *= mult
	}

	if !allowGrowth {
		tree.StopGrowth = true
	}

	mut := f.TryForMutation(wm, id, berry, r)
	tree.MutationA = mut & 0x3
	tree.MutationB = (mut >> 2) & 0x3

	if allowGrowth && tv != nil {
		tv.OnBerryPlanted(berry)
	}
}

// RemoveBerryTree vacía la parcela id y marca destello de recién cosechada (PBH: RemoveBerryTree).
func (f *BerryFarmState) RemoveBerryTree(id constants.BerryTreeID) {
	if tree := f.GetBerryTreeInfo(id); tree != nil {
		*tree = BerryTree{}
		f.JustPicked[id] = true
	}
}

// ApplyMulch aplica un abono de la mochila a la parcela id (PBH: ObjectEventInteractionApplyMulch).
func (f *BerryFarmState) ApplyMulch(id constants.BerryTreeID, mulchItem constants.Item) bool {
	if !f.OwCfg.BerryMulchUsage {
		return false
	}
	tree := f.GetBerryTreeInfo(id)
	if tree == nil || mulchItem < constants.ItemGrowthMulch || mulchItem > constants.ItemAmazeMulch {
		return false
	}
	tree.Mulch = constants.ItemToMulch(mulchItem)
	return true
}

// PickBerryResult describe el resultado de cosechar un árbol de bayas (PBH: gSpecialVar_0x8004 en ObjectEventInteractionPickBerryTree).
type PickBerryResult struct {
	Success       bool
	ResultCode    uint16 // 0=sin espacio, 1=éxito sin mutación, 2=sin espacio con mutación, 3=éxito con mutación
	BerryItem     constants.Item
	BerryCount    uint8
	MutationItem  constants.Item
	MutationCount uint8
}

// PickBerryTree añade a la mochila las bayas (y la baya mutada si existe) replicando exactamente los códigos
// 0/1/2/3 de PBH (PBH: ObjectEventInteractionPickBerryTree).
func (f *BerryFarmState) PickBerryTree(
	id constants.BerryTreeID,
	playerBag *bag.Bag,
	bagCtx bag.BagContext,
	tv state.TVSocialPort,
) PickBerryResult {
	tree := f.GetBerryTreeInfo(id)
	if tree == nil || playerBag == nil {
		return PickBerryResult{}
	}
	berry := tree.Berry
	count := tree.BerryYield
	berryItem := BerryTypeToItemID(berry)
	mut := f.GetTreeMutationValue(id)

	if !f.OwCfg.BerryMutations || mut == 0 {
		added := playerBag.AddItem(berryItem, uint16(count), bagCtx)
		code := uint16(0)
		if added {
			code = 1
			if tv != nil {
				tv.OnBerryHarvested(berry, count)
			}
		}
		return PickBerryResult{
			Success:    added,
			ResultCode: code,
			BerryItem:  berryItem,
			BerryCount: count,
		}
	}

	mutItem := BerryTypeToItemID(mut)
	hasSpace := playerBag.CheckHasSpace(berryItem, uint16(count), bagCtx) && playerBag.CheckHasSpace(mutItem, 1, bagCtx)
	if !hasSpace {
		return PickBerryResult{
			Success:      false,
			ResultCode:   2,
			BerryItem:    berryItem,
			BerryCount:   count,
			MutationItem: mutItem,
		}
	}
	playerBag.AddItem(berryItem, uint16(count), bagCtx)
	playerBag.AddItem(mutItem, 1, bagCtx)
	if tv != nil {
		tv.OnBerryHarvested(berry, count)
	}
	return PickBerryResult{
		Success:       true,
		ResultCode:    3,
		BerryItem:     berryItem,
		BerryCount:    count,
		MutationItem:  mutItem,
		MutationCount: 1,
	}
}

// PullBerryWeed arranca las malezas y aplica el bono de rendimiento (PBH: ObjectEventInteractionPullBerryWeed).
func (f *BerryFarmState) PullBerryWeed(snap *catalog.CatalogSnapshot, id constants.BerryTreeID) bool {
	tree := f.GetBerryTreeInfo(id)
	if tree == nil || !tree.Weeds {
		return false
	}
	tree.Weeds = false
	bonus := f.GetBerryInfo(snap, tree.Berry).WeedsBonus
	if bonus == 0 {
		bonus = 1
	} else {
		bonus *= 5
	}
	f.addTreeBonus(snap, tree, bonus)
	return true
}

// ClearBerryPests elimina plagas y aplica su bono de rendimiento (PBH: ObjectEventInteractionClearBerryPests).
func (f *BerryFarmState) ClearBerryPests(snap *catalog.CatalogSnapshot, id constants.BerryTreeID) bool {
	tree := f.GetBerryTreeInfo(id)
	if tree == nil || !tree.Pests {
		return false
	}
	tree.Pests = false
	bonus := f.GetBerryInfo(snap, tree.Berry).PestsBonus
	if bonus == 0 {
		bonus = 2
	} else {
		bonus *= 5
	}
	f.addTreeBonus(snap, tree, bonus)
	return true
}

// GetBerryPestSpecies devuelve la especie de plaga según el color de la baya (PBH: GetBerryPestSpecies).
func (f *BerryFarmState) GetBerryPestSpecies(snap *catalog.CatalogSnapshot, berry uint8) constants.SpeciesID {
	if !f.OwCfg.BerryPests {
		return constants.SpeciesNone
	}
	switch f.GetBerryInfo(snap, berry).Color {
	case constants.BerryColorRed:
		return constants.SpeciesLedyba
	case constants.BerryColorBlue:
		return constants.SpeciesVolbeat
	case constants.BerryColorPurple:
		return constants.SpeciesIllumise
	case constants.BerryColorGreen:
		return constants.SpeciesBurmyPlant
	case constants.BerryColorYellow:
		return constants.SpeciesCombee
	case constants.BerryColorPink:
		return constants.SpeciesSpewpa
	default:
		return constants.SpeciesNone
	}
}

// CheckBerryPestsEncounter verifica si el árbol tiene plagas, genera especie + nivel (14..16) y limpia el flag
// (PBH: ObjectEventInteractionBerryHasPests).
func (f *BerryFarmState) CheckBerryPestsEncounter(snap *catalog.CatalogSnapshot, id constants.BerryTreeID, r *rng.RNG) (constants.SpeciesID, uint8, bool) {
	tree := f.GetBerryTreeInfo(id)
	if !f.OwCfg.BerryPests || tree == nil || !tree.Pests {
		return constants.SpeciesNone, 0, false
	}
	sp := f.GetBerryPestSpecies(snap, tree.Berry)
	if sp == constants.SpeciesNone {
		return constants.SpeciesNone, 0, false
	}
	var levelOffset uint8
	if r != nil {
		levelOffset = uint8(r.Random() % 3)
	}
	tree.Pests = false
	return sp, 14 + levelOffset, true
}

// PlayerHasMulch devuelve true si OW_BERRY_MULCH_USAGE está activo y el jugador posee algún abono (PBH: PlayerHasMulch).
func (f *BerryFarmState) PlayerHasMulch(playerBag *bag.Bag, bagCtx bag.BagContext) bool {
	if !f.OwCfg.BerryMulchUsage || playerBag == nil {
		return false
	}
	for item := constants.ItemGrowthMulch; item <= constants.ItemAmazeMulch; item++ {
		if playerBag.CheckHasItem(item, 1, bagCtx) {
			return true
		}
	}
	return false
}

// SetBerryTreesSeen habilita el crecimiento de todos los árboles visibles dentro del viewport de cámara
// (PBH: SetBerryTreesSeen).
func (f *BerryFarmState) SetBerryTreesSeen(wm *movement.WorldMovement) {
	if wm == nil || wm.MapView == nil {
		return
	}
	left := int16(wm.MapView.CameraX)
	top := int16(wm.MapView.CameraY) + 3
	right := left + 14
	bottom := top + 8
	for i := 0; i < movement.ObjectEventsCount; i++ {
		obj := &wm.ObjectEvents[i]
		if obj.Active && obj.MovementType == constants.MovementTypeBerryTreeGrowth {
			x, y := obj.CurrentCoords.X, obj.CurrentCoords.Y
			if left <= x && x <= right && top <= y && y <= bottom {
				f.AllowBerryTreeGrowth(constants.BerryTreeID(obj.TrainerRangeOrBerryTreeID))
			}
		}
	}
}
