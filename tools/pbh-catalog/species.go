// Extractor del dominio species, form_changes, fusions y pokedex_orders
// (PBH: src/data/pokemon/species_info.h, gen_1..9_families.h, form_species_tables.h,
//       form_change_tables.h, form_change_table_pointers.h, pokedex_orders.h).
// --- cuidado revisar por ser implementacion de IA
package main

import (
	"fmt"
	"strings"
)

type evolutionParamJSON struct {
	Condition uint16 `json:"condition"`
	Arg1      uint16 `json:"arg1,omitempty"`
	Arg2      uint16 `json:"arg2,omitempty"`
	Arg3      uint16 `json:"arg3,omitempty"`
}

type evolutionJSON struct {
	Method        uint16               `json:"method"`
	Param         uint16               `json:"param,omitempty"`
	TargetSpecies uint16               `json:"target_species"`
	Params        []evolutionParamJSON `json:"params,omitempty"`
}

type formChangeJSON struct {
	Method        uint16 `json:"method"`
	TargetSpecies uint16 `json:"target_species"`
	Param1        uint16 `json:"param1,omitempty"`
	Param2        uint16 `json:"param2,omitempty"`
	Param3        uint16 `json:"param3,omitempty"`
	Param4        uint16 `json:"param4,omitempty"`
}

type fusionJSON struct {
	FusionStorageIndex uint16 `json:"fusion_storage_index"`
	ItemID             uint16 `json:"item_id"`
	TargetSpecies1     uint16 `json:"target_species_1"`
	TargetSpecies2     uint16 `json:"target_species_2"`
	FusingIntoMon      uint16 `json:"fusing_into_mon"`
	FusionMove         uint16 `json:"fusion_move,omitempty"`
	ExtraMoveHandling  uint8  `json:"extra_move_handling,omitempty"`
}

type speciesInfoJSON struct {
	BaseHP             uint8     `json:"base_hp"`
	BaseAttack         uint8     `json:"base_attack"`
	BaseDefense        uint8     `json:"base_defense"`
	BaseSpeed          uint8     `json:"base_speed"`
	BaseSpAttack       uint8     `json:"base_sp_attack"`
	BaseSpDefense      uint8     `json:"base_sp_defense"`
	Types              [2]uint8  `json:"types"`
	CatchRate          uint8     `json:"catch_rate"`
	ForceTeraType      uint8     `json:"force_tera_type,omitempty"`
	ExpYield           uint16    `json:"exp_yield"`
	EVYieldHP          uint8     `json:"ev_yield_hp,omitempty"`
	EVYieldAttack      uint8     `json:"ev_yield_attack,omitempty"`
	EVYieldDefense     uint8     `json:"ev_yield_defense,omitempty"`
	EVYieldSpeed       uint8     `json:"ev_yield_speed,omitempty"`
	EVYieldSpAttack    uint8     `json:"ev_yield_sp_attack,omitempty"`
	EVYieldSpDefense   uint8     `json:"ev_yield_sp_defense,omitempty"`
	ItemCommon         uint16    `json:"item_common,omitempty"`
	ItemRare           uint16    `json:"item_rare,omitempty"`
	GenderRatio        uint8     `json:"gender_ratio"`
	EggCycles          uint8     `json:"egg_cycles"`
	Friendship         uint8     `json:"friendship"`
	GrowthRate         uint8     `json:"growth_rate"`
	EggGroups          [2]uint8  `json:"egg_groups"`
	Abilities          [3]uint16 `json:"abilities"`
	SafariZoneFleeRate uint8     `json:"safari_zone_flee_rate,omitempty"`

	CategoryName string `json:"category_name,omitempty"`
	SpeciesName  string `json:"species_name"`
	NatDexNum    uint16 `json:"nat_dex_num,omitempty"`
	Height       uint16 `json:"height,omitempty"`
	Weight       uint16 `json:"weight,omitempty"`
	Description  string `json:"description,omitempty"`
	BodyColor    uint8  `json:"body_color,omitempty"`

	PokemonJumpType   uint8 `json:"pokemon_jump_type,omitempty"`
	EnemyMonElevation uint8 `json:"enemy_mon_elevation,omitempty"`

	IsRestrictedLegendary bool   `json:"is_restricted_legendary,omitempty"`
	IsSubLegendary        bool   `json:"is_sub_legendary,omitempty"`
	IsMythical            bool   `json:"is_mythical,omitempty"`
	IsUltraBeast          bool   `json:"is_ultra_beast,omitempty"`
	IsParadox             bool   `json:"is_paradox,omitempty"`
	IsTotem               bool   `json:"is_totem,omitempty"`
	IsMegaEvolution       bool   `json:"is_mega_evolution,omitempty"`
	IsPrimalReversion     bool   `json:"is_primal_reversion,omitempty"`
	IsUltraBurst          bool   `json:"is_ultra_burst,omitempty"`
	IsGigantamax          bool   `json:"is_gigantamax,omitempty"`
	IsTeraForm            bool   `json:"is_tera_form,omitempty"`
	IsAlolanForm          bool   `json:"is_alolan_form,omitempty"`
	IsGalarianForm        bool   `json:"is_galarian_form,omitempty"`
	IsHisuianForm         bool   `json:"is_hisuian_form,omitempty"`
	IsPaldeanForm         bool   `json:"is_paldean_form,omitempty"`
	CannotBeTraded        bool   `json:"cannot_be_traded,omitempty"`
	PerfectIVCount        uint8  `json:"perfect_iv_count,omitempty"`
	DexForceRequired      bool   `json:"dex_force_required,omitempty"`
	TeachingType          uint8  `json:"teaching_type,omitempty"`
	IsFrontierBanned      bool   `json:"is_frontier_banned,omitempty"`
	IsSkyBattleBanned     bool   `json:"is_sky_battle_banned,omitempty"`
	EggID                 uint16 `json:"egg_id,omitempty"`

	Evolutions     []evolutionJSON `json:"evolutions,omitempty"`
	FormSpeciesIDs []uint16        `json:"form_species_ids,omitempty"`
}

// speciesRefs guarda los símbolos de tablas enlazadas desde cada entrada de gSpeciesInfo
// para conectar form_changes, level_up, egg_moves y teachable_learnsets sin re-parsear.
type speciesRefs struct {
	Gen               int // 0 para special (SPECIES_NONE/SPECIES_EGG), 1..9 para gen_1..9
	TeachingType      uint8
	LevelUpSymbol     string
	EggMoveSymbol     string
	TeachableSymbol   string
	FormChangeSymbol  string
	FormSpeciesSymbol string
}

type parsedSpeciesCatalog struct {
	ByGen map[int]map[uint16]speciesInfoJSON
	Refs  map[uint16]speciesRefs
	Syms  map[string]int64
}

const speciesMacroPrelude = `
#define MON_COORDS_SIZE(w, h) 0
#define ANIMCMD_FRAME(...)
#define ANIMCMD_JUMP(...)
#define ANIMCMD_END
#define OBJ_EVENT_PAL_TAG_DYNAMIC 0
#define OBJ_EVENT_PAL_TAG_SUBSTITUTE 0
#define TAG_NONE 0
#define SHADOW_SIZE_S 0
#define SHADOW_SIZE_M 0
#define SHADOW_SIZE_L 0
#define SHADOW_SIZE_XL_BATTLE_ONLY 0
#define TRACKS_NONE 0
#define TRACKS_FOOT 0
#define TRACKS_BIKE_TIRE 0
#define TRACKS_SLITHER 0
#define TRACKS_SPOT 0
#define TRACKS_BUG 0
#define CRY_NONE 0
#define EVOLUTION(...) { __VA_ARGS__ }
#define CONDITIONS(...) { __VA_ARGS__ }
#define ANIM_FRAMES(...) 0
#define OVERWORLD(...)
#define OVERWORLD_FEMALE(...)
#define OVERWORLD_PAL(...)
#define OVERWORLD_PAL_FEMALE(...)
#define FOOTPRINT(x)
#define SHADOW(x, y, s)
#define NO_SHADOW
#define PERCENT_FEMALE(percent) min(254, ((percent * 255) / 100))
#define MON_TYPES(type1, ...) { type1, DEFAULT(type1, __VA_ARGS__) }
#define MON_EGG_GROUPS(group1, ...) { group1, DEFAULT(group1, __VA_ARGS__) }
#define FLIP 0
#define NO_FLIP 1
#define FRIENDSHIP_EVO_THRESHOLD ((P_FRIENDSHIP_EVO_THRESHOLD >= GEN_8) ? 160 : 220)
`

func parseAllSpeciesFromPBH(pbhDir string) (*parsedSpeciesCatalog, error) {
	// 1. Preprocesar tablas form_species_tables.h para incrustar form_species_ids en cada especie
	fsUnit, err := preprocessPBH(pbhDir, `#include "src/data/pokemon/form_species_tables.h"`)
	if err != nil {
		return nil, fmt.Errorf("preprocess form_species_tables.h: %w", err)
	}
	fsArrays, err := parseAllArrays(fsUnit.Body)
	if err != nil {
		return nil, fmt.Errorf("parse form_species_tables.h: %w", err)
	}
	formSpeciesMap := make(map[string][]uint16, len(fsArrays))
	for name, node := range fsArrays {
		var list []uint16
		for _, elem := range node.Items {
			v, err := evalIntNode(elem.Value, fsUnit.Syms)
			if err != nil {
				return nil, fmt.Errorf("form_species %s: %w", name, err)
			}
			if v == 0xFFFF {
				break
			}
			list = append(list, uint16(v))
		}
		formSpeciesMap[name] = list
	}

	// 2. Construir un único cuerpo preprocesado con arrays separados por gen + special (NONE/EGG)
	// para mantener 100% de fidelidad con species_info.h y shared_dex_text.h.
	var body strings.Builder
	body.WriteString(speciesMacroPrelude)
	body.WriteString("#include \"src/data/pokemon/species_info/shared_dex_text.h\"\n")
	// SPECIES_NONE y SPECIES_EGG exactos de species_info.h
	body.WriteString(`
const struct SpeciesInfo gSpeciesSpecial[] = {
    [SPECIES_NONE] = {
        .speciesName = _("??????????"),
        .natDexNum = NATIONAL_DEX_NONE,
        .categoryName = _("Unknown"),
        .height = 0,
        .weight = 0,
        .description = gFallbackPokedexText,
        .pokemonJumpType = PKMN_JUMP_TYPE_NONE,
        .levelUpLearnset = sNoneLevelUpLearnset,
        .teachableLearnset = sNoneTeachableLearnset,
        .eggMoveLearnset = sNoneEggMoveLearnset,
    },
    [SPECIES_EGG] = {
        .speciesName = "",
    },
};
`)
	for gen := 1; gen <= 9; gen++ {
		fmt.Fprintf(&body, "const struct SpeciesInfo gSpeciesGen%d[] = {\n#include \"src/data/pokemon/species_info/gen_%d_families.h\"\n};\n", gen, gen)
	}

	unit, err := preprocessPBH(pbhDir, body.String())
	if err != nil {
		return nil, fmt.Errorf("preprocess species_info: %w", err)
	}
	staticStrs := extractStaticStrings(unit.Body)

	cat := &parsedSpeciesCatalog{
		ByGen: make(map[int]map[uint16]speciesInfoJSON, 10),
		Refs:  make(map[uint16]speciesRefs, 1700),
		Syms:  unit.Syms,
	}

	parseBucket := func(gen int, arrName string) error {
		arr, err := parseArrayInitializer(unit.Body, arrName)
		if err != nil {
			return err
		}
		bucket := make(map[uint16]speciesInfoJSON, len(arr.Items))
		for idx, item := range arr.Items {
			id := int64(idx)
			if len(item.IndexTokens) > 0 {
				id, err = evalConstTokens(item.IndexTokens, unit.Syms)
				if err != nil {
					return fmt.Errorf("%s[%d] index: %w", arrName, idx, err)
				}
			}
			if !item.Value.IsBrace {
				return fmt.Errorf("%s[%d] expected brace initializer", arrName, id)
			}
			sp, refs, err := parseSpeciesEntry(id, item.Value, unit.Syms, staticStrs, formSpeciesMap)
			if err != nil {
				return err
			}
			refs.Gen = gen
			refs.TeachingType = sp.TeachingType
			bucket[uint16(id)] = sp
			cat.Refs[uint16(id)] = refs
		}
		cat.ByGen[gen] = bucket
		return nil
	}

	if err := parseBucket(0, "gSpeciesSpecial"); err != nil {
		return nil, err
	}
	for gen := 1; gen <= 9; gen++ {
		if err := parseBucket(gen, fmt.Sprintf("gSpeciesGen%d", gen)); err != nil {
			return nil, err
		}
	}
	return cat, nil
}

func parseSpeciesEntry(
	id int64,
	node initNode,
	syms map[string]int64,
	staticStrs map[string]string,
	formSpeciesMap map[string][]uint16,
) (speciesInfoJSON, speciesRefs, error) {
	var sp speciesInfoJSON
	var refs speciesRefs
	var err error
	for _, field := range node.Items {
		path := strings.Join(field.FieldPath, ".")
		switch path {
		case "baseHP":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			sp.BaseHP = uint8(v)
		case "baseAttack":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			sp.BaseAttack = uint8(v)
		case "baseDefense":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			sp.BaseDefense = uint8(v)
		case "baseSpeed":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			sp.BaseSpeed = uint8(v)
		case "baseSpAttack":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			sp.BaseSpAttack = uint8(v)
		case "baseSpDefense":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			sp.BaseSpDefense = uint8(v)
		case "types":
			sp.Types, err = parsePairUint8(field.Value, syms)
		case "catchRate":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			sp.CatchRate = uint8(v)
		case "forceTeraType":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			sp.ForceTeraType = uint8(v)
		case "expYield":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			sp.ExpYield = uint16(v)
		case "evYield_HP":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			sp.EVYieldHP = uint8(v)
		case "evYield_Attack":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			sp.EVYieldAttack = uint8(v)
		case "evYield_Defense":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			sp.EVYieldDefense = uint8(v)
		case "evYield_Speed":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			sp.EVYieldSpeed = uint8(v)
		case "evYield_SpAttack":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			sp.EVYieldSpAttack = uint8(v)
		case "evYield_SpDefense":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			sp.EVYieldSpDefense = uint8(v)
		case "itemCommon":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			sp.ItemCommon = uint16(v)
		case "itemRare":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			sp.ItemRare = uint16(v)
		case "genderRatio":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			sp.GenderRatio = uint8(v)
		case "eggCycles":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			sp.EggCycles = uint8(v)
		case "friendship":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			sp.Friendship = uint8(v)
		case "growthRate":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			sp.GrowthRate = uint8(v)
		case "eggGroups":
			sp.EggGroups, err = parsePairUint8(field.Value, syms)
		case "abilities":
			sp.Abilities, err = parseAbilitiesTriple(field.Value, syms)
		case "safariZoneFleeRate":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			sp.SafariZoneFleeRate = uint8(v)
		case "categoryName":
			sp.CategoryName, err = evalStringNode(field.Value, syms, staticStrs)
		case "speciesName":
			sp.SpeciesName, err = evalStringNode(field.Value, syms, staticStrs)
		case "natDexNum":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			sp.NatDexNum = uint16(v)
		case "height":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			sp.Height = uint16(v)
		case "weight":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			sp.Weight = uint16(v)
		case "description":
			sp.Description, err = evalStringNode(field.Value, syms, staticStrs)
		case "bodyColor":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			sp.BodyColor = uint8(v)
		case "pokemonJumpType":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			sp.PokemonJumpType = uint8(v)
		case "enemyMonElevation":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			sp.EnemyMonElevation = uint8(v)
		case "isRestrictedLegendary":
			sp.IsRestrictedLegendary, err = evalBoolNode(field.Value, syms)
		case "isSubLegendary":
			sp.IsSubLegendary, err = evalBoolNode(field.Value, syms)
		case "isMythical":
			sp.IsMythical, err = evalBoolNode(field.Value, syms)
		case "isUltraBeast":
			sp.IsUltraBeast, err = evalBoolNode(field.Value, syms)
		case "isParadox":
			sp.IsParadox, err = evalBoolNode(field.Value, syms)
		case "isTotem":
			sp.IsTotem, err = evalBoolNode(field.Value, syms)
		case "isMegaEvolution":
			sp.IsMegaEvolution, err = evalBoolNode(field.Value, syms)
		case "isPrimalReversion":
			sp.IsPrimalReversion, err = evalBoolNode(field.Value, syms)
		case "isUltraBurst":
			sp.IsUltraBurst, err = evalBoolNode(field.Value, syms)
		case "isGigantamax":
			sp.IsGigantamax, err = evalBoolNode(field.Value, syms)
		case "isTeraForm":
			sp.IsTeraForm, err = evalBoolNode(field.Value, syms)
		case "isAlolanForm":
			sp.IsAlolanForm, err = evalBoolNode(field.Value, syms)
		case "isGalarianForm":
			sp.IsGalarianForm, err = evalBoolNode(field.Value, syms)
		case "isHisuianForm":
			sp.IsHisuianForm, err = evalBoolNode(field.Value, syms)
		case "isPaldeanForm":
			sp.IsPaldeanForm, err = evalBoolNode(field.Value, syms)
		case "cannotBeTraded":
			sp.CannotBeTraded, err = evalBoolNode(field.Value, syms)
		case "perfectIVCount":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			sp.PerfectIVCount = uint8(v)
		case "dexForceRequired":
			sp.DexForceRequired, err = evalBoolNode(field.Value, syms)
		case "teachingType":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			sp.TeachingType = uint8(v)
		case "isFrontierBanned":
			sp.IsFrontierBanned, err = evalBoolNode(field.Value, syms)
		case "isSkyBattleBanned":
			sp.IsSkyBattleBanned, err = evalBoolNode(field.Value, syms)
		case "eggId":
			var v int64
			v, err = evalIntNode(field.Value, syms)
			sp.EggID = uint16(v)
		case "evolutions":
			sp.Evolutions, err = parseEvolutions(field.Value, syms)
		case "formSpeciesIdTable":
			sym := evalIdentNode(field.Value)
			refs.FormSpeciesSymbol = sym
			if sym != "" && sym != "NULL" {
				if list, ok := formSpeciesMap[sym]; ok {
					sp.FormSpeciesIDs = list
				} else {
					return sp, refs, fmt.Errorf("species %d: formSpeciesIdTable %q not found", id, sym)
				}
			}
		case "formChangeTable":
			refs.FormChangeSymbol = evalIdentNode(field.Value)
		case "levelUpLearnset":
			refs.LevelUpSymbol = evalIdentNode(field.Value)
		case "teachableLearnset":
			refs.TeachableSymbol = evalIdentNode(field.Value)
		case "eggMoveLearnset":
			refs.EggMoveSymbol = evalIdentNode(field.Value)
		// Campos gráficos/audio de GBA (exclusivos del cliente LibGDX, ver model/species.go)
		case "noFlip", "cryId",
			"pokemonScale", "pokemonOffset", "trainerScale", "trainerOffset",
			"frontPic", "frontPicSize", "frontPicYOffset", "frontAnimFrames", "frontAnimId", "frontAnimDelay",
			"frontPicFemale", "frontPicSizeFemale",
			"backPic", "backPicSize", "backPicYOffset", "backAnimId",
			"backPicFemale", "backPicSizeFemale",
			"palette", "shinyPalette", "paletteFemale", "shinyPaletteFemale",
			"iconSprite", "iconPalIndex", "iconSpriteFemale", "iconPalIndexFemale",
			"footprint", "enemyShadowXOffset", "enemyShadowYOffset", "enemyShadowSize", "suppressEnemyShadow",
			"overworldData", "overworldDataFemale", "overworldPalette", "overworldShinyPalette",
			"overworldPaletteFemale", "overworldShinyPaletteFemale", "tmIlliterate":
			continue
		default:
			return sp, refs, fmt.Errorf("species %d: campo desconocido %q", id, path)
		}
		if err != nil {
			return sp, refs, fmt.Errorf("species %d.%s: %w", id, path, err)
		}
	}
	return sp, refs, nil
}

func parsePairUint8(node initNode, syms map[string]int64) ([2]uint8, error) {
	var out [2]uint8
	if !node.IsBrace || len(node.Items) == 0 || len(node.Items) > 2 {
		return out, fmt.Errorf("expected brace pair of 1..2 uint8, got %d", len(node.Items))
	}
	v0, err := evalIntNode(node.Items[0].Value, syms)
	if err != nil {
		return out, err
	}
	out[0] = uint8(v0)
	if len(node.Items) == 2 {
		v1, err := evalIntNode(node.Items[1].Value, syms)
		if err != nil {
			return out, err
		}
		out[1] = uint8(v1)
	} else {
		out[1] = out[0]
	}
	return out, nil
}

func parseAbilitiesTriple(node initNode, syms map[string]int64) ([3]uint16, error) {
	var out [3]uint16
	if !node.IsBrace || len(node.Items) > 3 {
		return out, fmt.Errorf("expected brace of <=3 abilities, got %d", len(node.Items))
	}
	for i, it := range node.Items {
		v, err := evalIntNode(it.Value, syms)
		if err != nil {
			return out, err
		}
		out[i] = uint16(v)
	}
	return out, nil
}

func parseEvolutions(node initNode, syms map[string]int64) ([]evolutionJSON, error) {
	if !node.IsBrace {
		return nil, fmt.Errorf("evolutions expected brace")
	}
	var out []evolutionJSON
	for _, elem := range node.Items {
		if !elem.Value.IsBrace || len(elem.Value.Items) == 0 {
			continue
		}
		items := elem.Value.Items
		methodVal, err := evalIntNode(items[0].Value, syms)
		if err != nil {
			return nil, fmt.Errorf("evolution method: %w", err)
		}
		if methodVal == 0xFFFF { // EVOLUTIONS_END
			break
		}
		var ev evolutionJSON
		ev.Method = uint16(methodVal)
		if len(items) >= 2 {
			v, err := evalIntNode(items[1].Value, syms)
			if err != nil {
				return nil, fmt.Errorf("evolution param: %w", err)
			}
			ev.Param = uint16(v)
		}
		if len(items) >= 3 {
			v, err := evalIntNode(items[2].Value, syms)
			if err != nil {
				return nil, fmt.Errorf("evolution targetSpecies: %w", err)
			}
			ev.TargetSpecies = uint16(v)
		}
		if len(items) >= 4 && items[3].Value.IsBrace {
			params, err := parseEvolutionParams(items[3].Value, syms)
			if err != nil {
				return nil, err
			}
			ev.Params = params
		}
		out = append(out, ev)
	}
	return out, nil
}

func parseEvolutionParams(node initNode, syms map[string]int64) ([]evolutionParamJSON, error) {
	condEnd := syms["CONDITIONS_END"]
	var out []evolutionParamJSON
	for _, elem := range node.Items {
		if !elem.Value.IsBrace || len(elem.Value.Items) == 0 {
			continue
		}
		items := elem.Value.Items
		cond, err := evalIntNode(items[0].Value, syms)
		if err != nil {
			return nil, fmt.Errorf("evo condition: %w", err)
		}
		if cond == condEnd {
			break
		}
		var ep evolutionParamJSON
		ep.Condition = uint16(cond)
		if len(items) >= 2 {
			v, err := evalIntNode(items[1].Value, syms)
			if err != nil {
				return nil, fmt.Errorf("evo condition arg1: %w", err)
			}
			ep.Arg1 = uint16(v)
		}
		if len(items) >= 3 {
			v, err := evalIntNode(items[2].Value, syms)
			if err != nil {
				return nil, fmt.Errorf("evo condition arg2: %w", err)
			}
			ep.Arg2 = uint16(v)
		}
		if len(items) >= 4 {
			v, err := evalIntNode(items[3].Value, syms)
			if err != nil {
				return nil, fmt.Errorf("evo condition arg3: %w", err)
			}
			ep.Arg3 = uint16(v)
		}
		out = append(out, ep)
	}
	return out, nil
}

func extractSpecies(pbhDir string) ([]outputFile, error) {
	cat, err := parseAllSpeciesFromPBH(pbhDir)
	if err != nil {
		return nil, err
	}

	var outputs []outputFile
	// 1. species/special.json + gen_1..9_families.json
	if len(cat.ByGen[0]) > 0 {
		data, err := marshalDeterministic(cat.ByGen[0])
		if err != nil {
			return nil, err
		}
		outputs = append(outputs, outputFile{RelPath: "species/special.json", Data: data})
	}
	for gen := 1; gen <= 9; gen++ {
		if len(cat.ByGen[gen]) == 0 {
			continue
		}
		data, err := marshalDeterministic(cat.ByGen[gen])
		if err != nil {
			return nil, err
		}
		outputs = append(outputs, outputFile{
			RelPath: fmt.Sprintf("species/gen_%d_families.json", gen),
			Data:    data,
		})
	}

	// 2. species/form_changes.json y species/fusions.json
	fcOut, fusOut, err := extractFormChangesAndFusions(pbhDir, cat)
	if err != nil {
		return nil, err
	}
	outputs = append(outputs, fcOut, fusOut)

	// 3. species/pokedex_orders.json
	poOut, err := extractPokedexOrders(pbhDir)
	if err != nil {
		return nil, err
	}
	outputs = append(outputs, poOut)

	return outputs, nil
}

func extractFormChangesAndFusions(pbhDir string, cat *parsedSpeciesCatalog) (outputFile, outputFile, error) {
	unit, err := preprocessPBH(pbhDir, `
#include "src/data/pokemon/form_change_tables.h"
#include "src/data/pokemon/form_change_table_pointers.h"
`)
	if err != nil {
		return outputFile{}, outputFile{}, fmt.Errorf("preprocess form_change_tables: %w", err)
	}
	allArrs, err := parseAllArrays(unit.Body)
	if err != nil {
		return outputFile{}, outputFile{}, err
	}

	fcTerminator := unit.Syms["FORM_CHANGE_TERMINATOR"]
	const fusionTerminator int64 = 0xFF // #define FUSION_TERMINATOR 0xFF en include/constants/form_change_types.h

	// Parsear tablas s*FormChangeTable
	fcTables := make(map[string][]formChangeJSON)
	fusionTables := make(map[string][]fusionJSON)

	for name, node := range allArrs {
		switch {
		case strings.HasSuffix(name, "FormChangeTable"):
			var list []formChangeJSON
			for _, elem := range node.Items {
				if !elem.Value.IsBrace || len(elem.Value.Items) == 0 {
					continue
				}
				items := elem.Value.Items
				m, err := evalIntNode(items[0].Value, unit.Syms)
				if err != nil {
					return outputFile{}, outputFile{}, fmt.Errorf("%s method: %w", name, err)
				}
				if m == fcTerminator {
					break
				}
				fc := formChangeJSON{Method: uint16(m)}
				if len(items) >= 2 {
					v, err := evalIntNode(items[1].Value, unit.Syms)
					if err != nil {
						return outputFile{}, outputFile{}, fmt.Errorf("%s targetSpecies: %w", name, err)
					}
					fc.TargetSpecies = uint16(v)
				}
				if len(items) >= 3 {
					v, err := evalIntNode(items[2].Value, unit.Syms)
					if err != nil {
						return outputFile{}, outputFile{}, fmt.Errorf("%s param1: %w", name, err)
					}
					fc.Param1 = uint16(v)
				}
				if len(items) >= 4 {
					v, err := evalIntNode(items[3].Value, unit.Syms)
					if err != nil {
						return outputFile{}, outputFile{}, fmt.Errorf("%s param2: %w", name, err)
					}
					fc.Param2 = uint16(v)
				}
				if len(items) >= 5 {
					v, err := evalIntNode(items[4].Value, unit.Syms)
					if err != nil {
						return outputFile{}, outputFile{}, fmt.Errorf("%s param3: %w", name, err)
					}
					fc.Param3 = uint16(v)
				}
				if len(items) >= 6 {
					v, err := evalIntNode(items[5].Value, unit.Syms)
					if err != nil {
						return outputFile{}, outputFile{}, fmt.Errorf("%s param4: %w", name, err)
					}
					fc.Param4 = uint16(v)
				}
				list = append(list, fc)
			}
			fcTables[name] = list

		case strings.HasSuffix(name, "FusionTable"):
			var list []fusionJSON
			for _, elem := range node.Items {
				if !elem.Value.IsBrace || len(elem.Value.Items) == 0 {
					continue
				}
				items := elem.Value.Items
				idxVal, err := evalIntNode(items[0].Value, unit.Syms)
				if err != nil {
					return outputFile{}, outputFile{}, fmt.Errorf("%s fusionStorageIndex: %w", name, err)
				}
				if idxVal == fusionTerminator {
					break
				}
				var fus fusionJSON
				fus.FusionStorageIndex = uint16(idxVal)
				if len(items) >= 2 {
					v, err := evalIntNode(items[1].Value, unit.Syms)
					if err != nil {
						return outputFile{}, outputFile{}, fmt.Errorf("%s itemId: %w", name, err)
					}
					fus.ItemID = uint16(v)
				}
				if len(items) >= 3 {
					v, err := evalIntNode(items[2].Value, unit.Syms)
					if err != nil {
						return outputFile{}, outputFile{}, fmt.Errorf("%s targetSpecies1: %w", name, err)
					}
					fus.TargetSpecies1 = uint16(v)
				}
				if len(items) >= 4 {
					v, err := evalIntNode(items[3].Value, unit.Syms)
					if err != nil {
						return outputFile{}, outputFile{}, fmt.Errorf("%s targetSpecies2: %w", name, err)
					}
					fus.TargetSpecies2 = uint16(v)
				}
				if len(items) >= 5 {
					v, err := evalIntNode(items[4].Value, unit.Syms)
					if err != nil {
						return outputFile{}, outputFile{}, fmt.Errorf("%s fusingIntoMon: %w", name, err)
					}
					fus.FusingIntoMon = uint16(v)
				}
				if len(items) >= 6 {
					v, err := evalIntNode(items[5].Value, unit.Syms)
					if err != nil {
						return outputFile{}, outputFile{}, fmt.Errorf("%s fusionMove: %w", name, err)
					}
					fus.FusionMove = uint16(v)
				}
				if len(items) >= 7 {
					v, err := evalIntNode(items[6].Value, unit.Syms)
					if err != nil {
						return outputFile{}, outputFile{}, fmt.Errorf("%s extraMoveHandling: %w", name, err)
					}
					fus.ExtraMoveHandling = uint8(v)
				}
				list = append(list, fus)
			}
			fusionTables[name] = list
		}
	}

	// Mapear cada SpeciesID -> []formChangeJSON
	fcBySpecies := make(map[uint16][]formChangeJSON)
	for spID, ref := range cat.Refs {
		if ref.FormChangeSymbol == "" || ref.FormChangeSymbol == "NULL" {
			continue
		}
		list, ok := fcTables[ref.FormChangeSymbol]
		if !ok {
			return outputFile{}, outputFile{}, fmt.Errorf("species %d: formChangeTable %q not found", spID, ref.FormChangeSymbol)
		}
		if len(list) > 0 {
			fcBySpecies[spID] = list
		}
	}

	// Mapear gFusionTablePointers[SPECIES_*] -> []fusionJSON
	fusionsBySpecies := make(map[uint16][]fusionJSON)
	if ptrArr, ok := allArrs["gFusionTablePointers"]; ok {
		for idx, item := range ptrArr.Items {
			spID := int64(idx)
			if len(item.IndexTokens) > 0 {
				spID, err = evalConstTokens(item.IndexTokens, unit.Syms)
				if err != nil {
					return outputFile{}, outputFile{}, fmt.Errorf("gFusionTablePointers index: %w", err)
				}
			}
			sym := evalIdentNode(item.Value)
			if sym == "" || sym == "NULL" {
				continue
			}
			list, ok := fusionTables[sym]
			if !ok {
				return outputFile{}, outputFile{}, fmt.Errorf("gFusionTablePointers[%d]: fusion table %q not found", spID, sym)
			}
			fusionsBySpecies[uint16(spID)] = list
		}
	}

	fcData, err := marshalDeterministic(fcBySpecies)
	if err != nil {
		return outputFile{}, outputFile{}, err
	}
	fusData, err := marshalDeterministic(fusionsBySpecies)
	if err != nil {
		return outputFile{}, outputFile{}, err
	}
	return outputFile{RelPath: "species/form_changes.json", Data: fcData},
		outputFile{RelPath: "species/fusions.json", Data: fusData},
		nil
}

func extractPokedexOrders(pbhDir string) (outputFile, error) {
	unit, err := preprocessPBH(pbhDir, `#include "src/data/pokemon/pokedex_orders.h"`)
	if err != nil {
		return outputFile{}, fmt.Errorf("preprocess pokedex_orders.h: %w", err)
	}
	allArrs, err := parseAllArrays(unit.Body)
	if err != nil {
		return outputFile{}, err
	}

	parseOrder := func(name string) ([]uint16, error) {
		node, ok := allArrs[name]
		if !ok {
			return nil, fmt.Errorf("%s not found", name)
		}
		out := make([]uint16, 0, len(node.Items))
		for _, elem := range node.Items {
			v, err := evalIntNode(elem.Value, unit.Syms)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
			out = append(out, uint16(v))
		}
		return out, nil
	}

	alpha, err := parseOrder("gPokedexOrder_Alphabetical")
	if err != nil {
		return outputFile{}, err
	}
	weight, err := parseOrder("gPokedexOrder_Weight")
	if err != nil {
		return outputFile{}, err
	}
	height, err := parseOrder("gPokedexOrder_Height")
	if err != nil {
		return outputFile{}, err
	}

	doc := struct {
		Alphabetical []uint16 `json:"alphabetical"`
		Weight       []uint16 `json:"weight"`
		Height       []uint16 `json:"height"`
	}{
		Alphabetical: alpha,
		Weight:       weight,
		Height:       height,
	}
	data, err := marshalDeterministic(doc)
	if err != nil {
		return outputFile{}, err
	}
	return outputFile{RelPath: "species/pokedex_orders.json", Data: data}, nil
}
