// PBH Ref: src/trainer_pools.c, include/trainer_pools.h, src/data/battle_pool_rules.h
package ai

import (
	"hash/fnv"

	"github.com/F4nk1/pokemno/backend/internal/battle/state"
	"github.com/F4nk1/pokemno/backend/internal/config"
	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/core/rng"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
)

const (
	PoolSlotDisabled         uint8 = 0xFF
	PoolMemberCountUnlimited uint8 = 0
	PoolMemberCountNone      uint8 = 0xFF
)

// PoolRuleset enumera los conjuntos de reglas predefinidos de trainer_pools (PBH: enum PoolRulesets).
type PoolRuleset uint8

const (
	PoolRulesetBasic PoolRuleset = iota
	PoolRulesetDoubles
	PoolRulesetWeatherSingles
	PoolRulesetWeatherDoubles
	PoolRulesetSupportDoubles
)

// PoolPickFunction enumera la estrategia de selección de candidatos del pool (PBH: enum PoolPickFunctions).
type PoolPickFunction uint8

const (
	PoolPickDefault PoolPickFunction = iota
	PoolPickLowest
)

// PoolPruneOption enumera la poda previa de candidatos del pool (PBH: enum PoolPruneOptions).
type PoolPruneOption uint8

const (
	PoolPruneNone PoolPruneOption = iota
	PoolPruneTest
	PoolPruneRandomTag
)

// PoolTag enumera las etiquetas de rol de un Pokémon dentro de un pool (PBH: enum PoolTags).
type PoolTag uint8

const (
	PoolTagLead          PoolTag = 0
	PoolTagAce           PoolTag = 1
	PoolTagWeatherSetter PoolTag = 2
	PoolTagWeatherAbuser PoolTag = 3
	PoolTagSupport       PoolTag = 4
	PoolTagTag6          PoolTag = 5
	PoolTagTag7          PoolTag = 6
	PoolTagTag8          PoolTag = 7
	PoolNumTags          PoolTag = 8
)

// Máscaras de bits de etiquetas (PBH: MON_POOL_TAG_*).
const (
	MonPoolTagLead          uint32 = 1 << PoolTagLead
	MonPoolTagAce           uint32 = 1 << PoolTagAce
	MonPoolTagWeatherSetter uint32 = 1 << PoolTagWeatherSetter
	MonPoolTagWeatherAbuser uint32 = 1 << PoolTagWeatherAbuser
	MonPoolTagSupport       uint32 = 1 << PoolTagSupport
	MonPoolTagTag6          uint32 = 1 << PoolTagTag6
	MonPoolTagTag7          uint32 = 1 << PoolTagTag7
	MonPoolTagTag8          uint32 = 1 << PoolTagTag8
)

// PoolRules replica struct PoolRules de include/trainer_pools.h.
type PoolRules struct {
	SpeciesClause        bool
	ExcludeForms         bool
	ItemClause           bool
	ItemClauseExclusions bool
	MegaStoneClause      bool
	ZCrystalClause       bool
	TagMaxMembers        [PoolNumTags]uint8
	TagRequired          [PoolNumTags]bool
}

type poolPickFn func(trainer *model.Trainer, poolIndexArray []uint8, partyIndex, monsCount int, battleTypeFlags constants.BattleType, rules *PoolRules) uint8

type pickFunctions struct {
	lead  poolPickFn
	ace   poolPickFn
	other poolPickFn
}

func isPoolItemClauseExcluded(item constants.Item) bool {
	// PBH: poolItemClauseExclusions[] en src/data/battle_pool_rules.h
	return item == constants.ItemOranBerry || item == constants.ItemSitrusBerry
}

func defaultPoolRulesFromConfig(cfg config.BattleConfig) PoolRules {
	return PoolRules{
		SpeciesClause:        cfg.PoolRuleSpeciesClause,
		ExcludeForms:         cfg.PoolRuleExcludeForms,
		ItemClause:           cfg.PoolRuleItemClause,
		ItemClauseExclusions: cfg.PoolRulesUseItemExclusions,
		MegaStoneClause:      cfg.PoolRuleMegaStoneClause,
		ZCrystalClause:       cfg.PoolRuleZCrystalClause,
	}
}

func getPoolRuleset(cfg config.BattleConfig, idx uint8) PoolRules {
	r := defaultPoolRulesFromConfig(cfg)
	switch PoolRuleset(idx) {
	case PoolRulesetBasic:
		r.TagMaxMembers[PoolTagLead] = 1
		r.TagMaxMembers[PoolTagAce] = 1
	case PoolRulesetDoubles:
		r.TagMaxMembers[PoolTagLead] = 2
		r.TagMaxMembers[PoolTagAce] = 2
	case PoolRulesetWeatherSingles:
		r.TagMaxMembers[PoolTagLead] = 1
		r.TagMaxMembers[PoolTagAce] = 1
		r.TagMaxMembers[PoolTagWeatherSetter] = 1
		r.TagRequired[PoolTagWeatherSetter] = true
		r.TagMaxMembers[PoolTagWeatherAbuser] = PoolMemberCountUnlimited
		r.TagRequired[PoolTagWeatherAbuser] = true
	case PoolRulesetWeatherDoubles:
		r.TagMaxMembers[PoolTagLead] = 2
		r.TagMaxMembers[PoolTagAce] = 2
		r.TagMaxMembers[PoolTagWeatherSetter] = 1
		r.TagRequired[PoolTagWeatherSetter] = true
		r.TagMaxMembers[PoolTagWeatherAbuser] = PoolMemberCountUnlimited
		r.TagRequired[PoolTagWeatherAbuser] = true
	case PoolRulesetSupportDoubles:
		r.TagMaxMembers[PoolTagLead] = 2
		r.TagMaxMembers[PoolTagAce] = 2
		r.TagMaxMembers[PoolTagSupport] = 1
		r.TagRequired[PoolTagSupport] = true
	}
	return r
}

func hasRequiredTag(trainer *model.Trainer, poolIndexArray []uint8, rules *PoolRules, currIndex int) bool {
	monIdx := poolIndexArray[currIndex]
	if int(monIdx) >= len(trainer.Party) {
		return false
	}
	tags := trainer.Party[monIdx].Tags
	for currTag := PoolTag(2); currTag < PoolNumTags; currTag++ {
		if rules.TagRequired[currTag] && tags&(1<<uint(currTag)) != 0 {
			return true
		}
	}
	return false
}

func defaultLeadPick(trainer *model.Trainer, poolIndexArray []uint8, partyIndex, _ int, battleTypeFlags constants.BattleType, rules *PoolRules) uint8 {
	if partyIndex != 0 && !(partyIndex == 1 && battleTypeFlags&constants.BattleTypeDouble != 0) {
		return PoolSlotDisabled
	}
	firstLead := -1
	reqIdx := -1
	for i := 0; i < int(trainer.PoolSize) && i < len(poolIndexArray); i++ {
		idx := poolIndexArray[i]
		if idx == PoolSlotDisabled || int(idx) >= len(trainer.Party) {
			continue
		}
		if trainer.Party[idx].Tags&MonPoolTagLead != 0 {
			if firstLead < 0 {
				firstLead = i
			}
			if hasRequiredTag(trainer, poolIndexArray, rules, i) {
				reqIdx = i
				break
			}
		}
	}
	if reqIdx >= 0 {
		chosen := poolIndexArray[reqIdx]
		poolIndexArray[reqIdx] = PoolSlotDisabled
		return chosen
	}
	if firstLead >= 0 {
		chosen := poolIndexArray[firstLead]
		poolIndexArray[firstLead] = PoolSlotDisabled
		return chosen
	}
	return PoolSlotDisabled
}

func defaultAcePick(trainer *model.Trainer, poolIndexArray []uint8, partyIndex, monsCount int, battleTypeFlags constants.BattleType, rules *PoolRules) uint8 {
	isAceSlot := partyIndex == monsCount-1 || (partyIndex == monsCount-2 && battleTypeFlags&constants.BattleTypeDouble != 0)
	if !isAceSlot || (rules.TagMaxMembers[PoolTagAce] != PoolMemberCountUnlimited && rules.TagMaxMembers[PoolTagAce] == PoolMemberCountNone) {
		return PoolSlotDisabled
	}
	firstAce := -1
	reqIdx := -1
	for i := 0; i < int(trainer.PoolSize) && i < len(poolIndexArray); i++ {
		idx := poolIndexArray[i]
		if idx == PoolSlotDisabled || int(idx) >= len(trainer.Party) {
			continue
		}
		if trainer.Party[idx].Tags&MonPoolTagAce != 0 {
			if firstAce < 0 {
				firstAce = i
			}
			if hasRequiredTag(trainer, poolIndexArray, rules, i) {
				reqIdx = i
				break
			}
		}
	}
	if reqIdx >= 0 {
		chosen := poolIndexArray[reqIdx]
		poolIndexArray[reqIdx] = PoolSlotDisabled
		return chosen
	}
	if firstAce >= 0 {
		chosen := poolIndexArray[firstAce]
		poolIndexArray[firstAce] = PoolSlotDisabled
		return chosen
	}
	return PoolSlotDisabled
}

func defaultOtherPick(trainer *model.Trainer, poolIndexArray []uint8, _, _ int, _ constants.BattleType, rules *PoolRules) uint8 {
	firstUnpicked := -1
	reqIdx := -1
	for i := 0; i < int(trainer.PoolSize) && i < len(poolIndexArray); i++ {
		idx := poolIndexArray[i]
		if idx == PoolSlotDisabled || int(idx) >= len(trainer.Party) {
			continue
		}
		tags := trainer.Party[idx].Tags
		if tags&MonPoolTagLead == 0 && tags&MonPoolTagAce == 0 {
			if firstUnpicked < 0 {
				firstUnpicked = i
			}
			if hasRequiredTag(trainer, poolIndexArray, rules, i) {
				reqIdx = i
				break
			}
		}
	}
	if reqIdx >= 0 {
		chosen := poolIndexArray[reqIdx]
		poolIndexArray[reqIdx] = PoolSlotDisabled
		return chosen
	}
	if firstUnpicked >= 0 {
		chosen := poolIndexArray[firstUnpicked]
		poolIndexArray[firstUnpicked] = PoolSlotDisabled
		return chosen
	}
	return PoolSlotDisabled
}

func pickLowest(trainer *model.Trainer, poolIndexArray []uint8, _, _ int, _ constants.BattleType, _ *PoolRules) uint8 {
	monIndex := PoolSlotDisabled
	lowestPos := -1
	for i := 0; i < int(trainer.PoolSize) && i < len(poolIndexArray); i++ {
		if poolIndexArray[i] < monIndex {
			monIndex = poolIndexArray[i]
			lowestPos = i
		}
	}
	if lowestPos < 0 {
		return PoolSlotDisabled
	}
	poolIndexArray[lowestPos] = PoolSlotDisabled
	return monIndex
}

func getPickFunctions(trainer *model.Trainer) pickFunctions {
	if PoolPickFunction(trainer.PoolPickIndex) == PoolPickLowest {
		return pickFunctions{lead: pickLowest, ace: pickLowest, other: pickLowest}
	}
	return pickFunctions{lead: defaultLeadPick, ace: defaultAcePick, other: defaultOtherPick}
}

func prunePool(trainer *model.Trainer, poolIndexArray []uint8) {
	switch PoolPruneOption(trainer.PoolPruneIndex) {
	case PoolPruneTest:
		for i := 0; i < int(trainer.PoolSize) && i < len(poolIndexArray); i++ {
			idx := poolIndexArray[i]
			if idx != PoolSlotDisabled && int(idx) < len(trainer.Party) && trainer.Party[idx].Species == constants.SpeciesWobbuffet {
				poolIndexArray[i] = PoolSlotDisabled
			}
		}
	case PoolPruneRandomTag:
		if len(poolIndexArray) == 0 || int(poolIndexArray[0]) >= len(trainer.Party) {
			return
		}
		tagToUse := trainer.Party[poolIndexArray[0]].Tags
		for i := 0; i < int(trainer.PoolSize) && i < len(poolIndexArray); i++ {
			idx := poolIndexArray[i]
			if idx != PoolSlotDisabled && int(idx) < len(trainer.Party) && trainer.Party[idx].Tags&tagToUse == 0 {
				poolIndexArray[i] = PoolSlotDisabled
			}
		}
	}
}

// getPoolSeed calcula la semilla determinista del pool usando TrainerID / nombre estable
// en lugar de la dirección de puntero en ROM GBA (PBH: GetPoolSeed en src/trainer_pools.c:236-245).
func getPoolSeed(s *state.BattleState, trainer *model.Trainer) uint32 {
	var seed uint32
	if s.BattleCfg.PoolSettingUseFixedSeed {
		seed = s.BattleCfg.PoolSettingFixedSeed
	} else if s.PlayerParty != nil {
		seed = s.PlayerParty[0].Box.OTID
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(trainer.TrainerName))
	trainerKey := uint32(s.Trainer.OpponentA) ^ (uint32(trainer.TrainerClass) << 16) ^ h.Sum32()
	return seed ^ trainerKey
}

func randomizePoolIndices(s *state.BattleState, trainer *model.Trainer, poolIndexArray []uint8) {
	poolSize := int(trainer.PoolSize)
	for i := 0; i < poolSize; i++ {
		poolIndexArray[i] = uint8(i)
	}
	if poolSize <= 1 {
		return
	}
	var rnd uint32
	var localState rng.Sfc32State
	consistent := s.BattleCfg.PoolSettingConsistentRNG
	if consistent {
		localState = rng.LocalRandomSeed(getPoolSeed(s, trainer))
		rnd = localState.LocalRandom32()
	} else {
		rnd = s.RNG.Random32()
	}
	usedBits := uint32(0)
	for i := 0; i < poolSize-1; i++ {
		rem := poolSize - i
		var numBits uint32 = 1
		switch {
		case rem > 127:
			numBits = 8
		case rem > 63:
			numBits = 7
		case rem > 31:
			numBits = 6
		case rem > 15:
			numBits = 5
		case rem > 7:
			numBits = 4
		case rem > 3:
			numBits = 3
		case rem > 1:
			numBits = 2
		}
		if usedBits+numBits > 32 {
			if consistent {
				rnd = localState.LocalRandom32()
			} else {
				rnd = s.RNG.Random32()
			}
			usedBits = 0
		}
		currIndex := int((rnd & ((uint32(1) << numBits) - 1)) % uint32(rem))
		rnd >>= numBits
		usedBits += numBits
		poolIndexArray[poolSize-1-i], poolIndexArray[currIndex] = poolIndexArray[currIndex], poolIndexArray[poolSize-1-i]
	}
}

func pickMonFromPool(s *state.BattleState, trainer *model.Trainer, poolIndexArray []uint8, partyIndex, monsCount int, rules *PoolRules, pf pickFunctions) uint8 {
	monIndex := pf.lead(trainer, poolIndexArray, partyIndex, monsCount, s.BattleTypeFlags, rules)
	if monIndex == PoolSlotDisabled {
		monIndex = pf.ace(trainer, poolIndexArray, partyIndex, monsCount, s.BattleTypeFlags, rules)
	}
	if monIndex == PoolSlotDisabled {
		monIndex = pf.other(trainer, poolIndexArray, partyIndex, monsCount, s.BattleTypeFlags, rules)
	}
	if monIndex == PoolSlotDisabled || int(monIndex) >= len(trainer.Party) {
		return PoolSlotDisabled
	}

	chosen := trainer.Party[monIndex]
	var chosenNatDex constants.NationalDexOrder
	var chosenSort model.ItemSortType
	if s.Snap != nil {
		chosenNatDex = s.Snap.Species[chosen.Species].NatDexNum
		chosenSort = s.Snap.Items[chosen.HeldItem].SortType
	}

	var tagsToEliminate uint32
	for currTag := PoolTag(0); currTag < PoolNumTags; currTag++ {
		bit := uint32(1) << uint(currTag)
		if chosen.Tags&bit != 0 && rules.TagMaxMembers[currTag] != PoolMemberCountUnlimited {
			if rules.TagMaxMembers[currTag] == 1 {
				rules.TagMaxMembers[currTag] = PoolMemberCountNone
			} else if rules.TagMaxMembers[currTag] != PoolMemberCountNone {
				rules.TagMaxMembers[currTag]--
			}
		}
		if chosen.Tags&bit != 0 {
			rules.TagRequired[currTag] = false
		}
		if rules.TagMaxMembers[currTag] == PoolMemberCountNone {
			tagsToEliminate |= bit
		}
	}

	for i := 0; i < int(trainer.PoolSize) && i < len(poolIndexArray); i++ {
		idx := poolIndexArray[i]
		if idx == PoolSlotDisabled || int(idx) >= len(trainer.Party) {
			continue
		}
		cand := trainer.Party[idx]
		var candNatDex constants.NationalDexOrder
		var candSort model.ItemSortType
		if s.Snap != nil {
			candNatDex = s.Snap.Species[cand.Species].NatDexNum
			candSort = s.Snap.Items[cand.HeldItem].SortType
		}
		if cand.Tags&tagsToEliminate != 0 {
			poolIndexArray[i] = PoolSlotDisabled
			continue
		}
		if rules.SpeciesClause && chosen.Species == cand.Species {
			poolIndexArray[i] = PoolSlotDisabled
			continue
		}
		if rules.SpeciesClause && !rules.ExcludeForms && chosenNatDex != 0 && chosenNatDex == candNatDex {
			poolIndexArray[i] = PoolSlotDisabled
			continue
		}
		if rules.ItemClause && cand.HeldItem != constants.ItemNone && chosen.HeldItem == cand.HeldItem {
			if !rules.ItemClauseExclusions || !isPoolItemClauseExcluded(chosen.HeldItem) {
				poolIndexArray[i] = PoolSlotDisabled
				continue
			}
		}
		if rules.MegaStoneClause && candSort == model.ItemTypeMegaStone && chosenSort == model.ItemTypeMegaStone {
			poolIndexArray[i] = PoolSlotDisabled
			continue
		}
		if rules.ZCrystalClause && candSort == model.ItemTypeZCrystal && chosenSort == model.ItemTypeZCrystal {
			poolIndexArray[i] = PoolSlotDisabled
			continue
		}
	}
	return monIndex
}

// DoTrainerPartyPool selecciona monsCount índices del pool de trainer aplicando reglas, cláusulas, poda y barajado determinista
// (PBH: DoTrainerPartyPool en src/trainer_pools.c:365-409).
func DoTrainerPartyPool(s *state.BattleState, trainer *model.Trainer, monIndices []uint8, monsCount int) {
	if trainer == nil || monsCount <= 0 || len(monIndices) < monsCount {
		return
	}
	tr := *trainer
	if tr.PoolSize == 0 && tr.AIFlags&constants.AIFlagRandomizePartyIndices != 0 {
		tr.PoolSize = tr.PartySize
		if tr.PoolSize == 0 {
			tr.PoolSize = uint8(len(tr.Party))
		}
	}
	if int(tr.PoolSize) > len(tr.Party) {
		tr.PoolSize = uint8(len(tr.Party))
	}

	usingPool := false
	if tr.PoolSize != 0 {
		usingPool = true
		rules := getPoolRuleset(s.BattleCfg, tr.PoolRuleIndex)
		poolArray := make([]uint8, tr.PoolSize)
		randomizePoolIndices(s, &tr, poolArray)
		pf := getPickFunctions(&tr)
		prunePool(&tr, poolArray)

		for i := 0; i < monsCount; i++ {
			monIndices[i] = pickMonFromPool(s, &tr, poolArray, i, monsCount, &rules, pf)
			if monIndices[i] == PoolSlotDisabled {
				usingPool = false
				break
			}
		}
	}
	if !usingPool {
		for i := 0; i < monsCount; i++ {
			monIndices[i] = uint8(i)
		}
	}
}

// DoTrainerPartyPool implementa state.AIHooks.DoTrainerPartyPool delegando en la función canónica del paquete.
func (c *Controller) DoTrainerPartyPool(s *state.BattleState, trainer *model.Trainer, monIndices []uint8, monsCount int) {
	DoTrainerPartyPool(s, trainer, monIndices, monsCount)
}
