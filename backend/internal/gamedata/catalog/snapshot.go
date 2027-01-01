// PBH Ref: include/data.h, include/move.h, include/pokemon.h, include/item.h
// Arquitectura MMO: Snapshot inmutable con recarga atómica y RFC 7396 JSON Merge Patch
// (docs/06_fase2_arquitectura_y_mapa_modulos_MODIFICADO_propuesta_A.md, Capa 3).

package catalog

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync/atomic"
	"time"

	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/text"
)

// Override representa un parche dinámico auditado almacenado en PostgreSQL (tabla catalog_overrides)
// aplicado sobre el catálogo base mediante RFC 7396 JSON Merge Patch.
type Override struct {
	EntityType string          `json:"entity_type"`
	EntityID   string          `json:"entity_id"`
	PatchJSON  json.RawMessage `json:"patch_jsonb"`
	Reason     string          `json:"reason,omitempty"`
	Active     bool            `json:"active"`
	Version    int64           `json:"version"`
	UpdatedBy  string          `json:"updated_by,omitempty"`
	UpdatedAt  time.Time       `json:"updated_at,omitempty"`
}

// CatalogSnapshot es la vista inmutable de todo el catálogo de datos del juego en un punto en el tiempo.
// Los combates y sesiones en curso retienen un puntero a su snapshot original; las recargas atómicas
// publican un nuevo *CatalogSnapshot sin bloquear lecturas concurrentes.
type CatalogSnapshot struct {
	Version  string
	Manifest model.Manifest

	Species                  map[constants.SpeciesID]model.SpeciesInfo
	Moves                    map[constants.Move]model.MoveInfo
	MoveEffects              map[constants.BattleMoveEffects]model.BattleMoveEffect
	NotDoneYetDescription    string
	Abilities                map[constants.Ability]model.AbilityInfo
	Natures                  map[constants.Nature]model.NatureInfo
	Items                    map[constants.Item]model.ItemInfo
	ItemEffects              map[string][]uint8
	HoldEffects              map[constants.HoldEffect]model.HoldEffectInfo
	Berries                  map[uint8]model.BerryInfo
	ApricornTrees            map[uint16]model.ApricornTree
	Types                    map[constants.Type]model.TypeInfo
	Trainers                 map[constants.DifficultyLevel]map[constants.TrainerID]model.Trainer
	BattlePartners           map[constants.DifficultyLevel]map[constants.BattlePartnerID]model.Trainer
	TrainerClasses           map[constants.TrainerClassID]model.TrainerClass
	WildEncounters           []model.WildPokemonHeader
	HealLocations            []model.HealLocation
	Decorations              map[constants.DecorationID]model.Decoration
	BattleEnvironments       map[constants.BattleEnvironments]model.BattleEnvironmentInfo
	PoolRules                map[model.PoolRuleset]model.PoolRules
	ContestEffects           map[constants.ContestEffectID]model.ContestEffectInfo
	ContestOpponents         []model.ContestOpponent
	DefaultContestWinners    []model.ContestWinnerDefault
	FrontierMons             map[constants.FrontierMonID]model.TrainerMon
	FrontierTrainers         map[constants.FrontierTrainerID]model.BattleFrontierTrainer
	Apprentices              []model.ApprenticeTrainer
	BattleTents              model.BattleTentCatalog
	PyramidWildMons          model.PyramidWildCatalog
	TrainerHill              []model.TrainerHillModeData
	FrontierExchangeCorner   model.FrontierExchangeCornerCatalog
	Fusions                  map[constants.SpeciesID][]model.Fusion
	KyuremWhiteSwapMoveTable []model.MoveSwapPair
	KyuremBlackSwapMoveTable []model.MoveSwapPair
	TutorMoves               []constants.Move // PBH: gTutorMoves (generado en src/data/tutor_moves.h)
	PokedexOrderAlphabetical []constants.NationalDexOrder
	PokedexOrderWeight       []constants.NationalDexOrder
	PokedexOrderHeight       []constants.NationalDexOrder
	ExperienceTables         map[constants.GrowthRate]model.ExperienceTable
	FollowerMessages         map[string]model.FollowerMessagePool
	Maps                     map[constants.MapID]model.MapHeader
	MapsByID                 map[string]constants.MapID
	MapLayouts               map[constants.LayoutID]model.MapLayout
	Tilesets                 map[string]model.Tileset
	RegionMap                model.RegionMapData
	MultichoiceLists         map[string]model.MultichoiceList
	EasyChatGroups           []model.EasyChatGroupData
	LilycoveLady             model.LilycoveLadyData
	MatchCallDirectory       []model.MatchCallDirectoryEntry
	InGameTrades             model.InGameTradesCatalog
	Strings                  text.StringTable
	ActiveOverrides          []Override
}

// NewEmptySnapshot inicializa un CatalogSnapshot con todos los mapas instanciados
// y las tablas de experiencia calculadas de PBH por defecto.
func NewEmptySnapshot(version string) *CatalogSnapshot {
	return &CatalogSnapshot{
		Version:                  version,
		Species:                  make(map[constants.SpeciesID]model.SpeciesInfo),
		Moves:                    make(map[constants.Move]model.MoveInfo),
		MoveEffects:              make(map[constants.BattleMoveEffects]model.BattleMoveEffect),
		Abilities:                make(map[constants.Ability]model.AbilityInfo),
		Natures:                  make(map[constants.Nature]model.NatureInfo),
		Items:                    make(map[constants.Item]model.ItemInfo),
		ItemEffects:              make(map[string][]uint8),
		HoldEffects:              make(map[constants.HoldEffect]model.HoldEffectInfo),
		Berries:                  make(map[uint8]model.BerryInfo),
		ApricornTrees:            make(map[uint16]model.ApricornTree),
		Types:                    make(map[constants.Type]model.TypeInfo),
		Trainers:                 make(map[constants.DifficultyLevel]map[constants.TrainerID]model.Trainer),
		BattlePartners:           make(map[constants.DifficultyLevel]map[constants.BattlePartnerID]model.Trainer),
		TrainerClasses:           make(map[constants.TrainerClassID]model.TrainerClass),
		Decorations:              make(map[constants.DecorationID]model.Decoration),
		BattleEnvironments:       make(map[constants.BattleEnvironments]model.BattleEnvironmentInfo),
		PoolRules:                make(map[model.PoolRuleset]model.PoolRules),
		ContestEffects:           make(map[constants.ContestEffectID]model.ContestEffectInfo),
		FrontierMons:             make(map[constants.FrontierMonID]model.TrainerMon),
		FrontierTrainers:         make(map[constants.FrontierTrainerID]model.BattleFrontierTrainer),
		Fusions:                  make(map[constants.SpeciesID][]model.Fusion),
		KyuremWhiteSwapMoveTable: model.DefaultKyuremWhiteSwapMoveTable(),
		KyuremBlackSwapMoveTable: model.DefaultKyuremBlackSwapMoveTable(),
		ExperienceTables:         model.DefaultExperienceTables(),
		FollowerMessages:         make(map[string]model.FollowerMessagePool),
		Maps:                     make(map[constants.MapID]model.MapHeader),
		MapsByID:                 make(map[string]constants.MapID),
		MapLayouts:               make(map[constants.LayoutID]model.MapLayout),
		Tilesets:                 make(map[string]model.Tileset),
		MultichoiceLists:         make(map[string]model.MultichoiceList),
		Strings:                  text.NewStringTable(nil),
	}
}

// Validate ejecuta la validación fail-fast de invariantes y referencias cruzadas del catálogo.
// Si devuelve un error no nulo, el snapshot debe rechazarse antes de publicarlo en Store.
func (s *CatalogSnapshot) Validate() error {
	if s == nil {
		return errors.New("catalog: snapshot is nil")
	}

	var errs []error

	hasSpecies := len(s.Species) > 0
	hasMoves := len(s.Moves) > 0
	hasMoveEffects := len(s.MoveEffects) > 0
	hasAbilities := len(s.Abilities) > 0
	hasItems := len(s.Items) > 0
	hasTrainerClasses := len(s.TrainerClasses) > 0

	// 1. Validar especies y sus referencias cruzadas
	for speciesID, sp := range s.Species {
		if hasMoves {
			for i, lum := range sp.LevelUpLearnset {
				if lum.Move != constants.MoveNone {
					if _, ok := s.Moves[lum.Move]; !ok {
						errs = append(errs, fmt.Errorf("species %d: level_up_learnset[%d] references unknown move %d", speciesID, i, lum.Move))
					}
				}
			}
			for i, m := range sp.TeachableLearnset {
				if m != constants.MoveNone {
					if _, ok := s.Moves[m]; !ok {
						errs = append(errs, fmt.Errorf("species %d: teachable_learnset[%d] references unknown move %d", speciesID, i, m))
					}
				}
			}
			for i, m := range sp.EggMoveLearnset {
				if m != constants.MoveNone {
					if _, ok := s.Moves[m]; !ok {
						errs = append(errs, fmt.Errorf("species %d: egg_move_learnset[%d] references unknown move %d", speciesID, i, m))
					}
				}
			}
		}

		for i, evo := range sp.Evolutions {
			if evo.TargetSpecies != constants.SpeciesNone {
				if _, ok := s.Species[evo.TargetSpecies]; !ok {
					errs = append(errs, fmt.Errorf("species %d: evolutions[%d] references unknown target_species %d", speciesID, i, evo.TargetSpecies))
				}
			}
		}

		for i, formSp := range sp.FormSpeciesIDs {
			if formSp != constants.SpeciesNone {
				if _, ok := s.Species[formSp]; !ok {
					errs = append(errs, fmt.Errorf("species %d: form_species_ids[%d] references unknown species %d", speciesID, i, formSp))
				}
			}
		}

		for i, fc := range sp.FormChangeTable {
			if fc.TargetSpecies != constants.SpeciesNone {
				if _, ok := s.Species[fc.TargetSpecies]; !ok {
					errs = append(errs, fmt.Errorf("species %d: form_change_table[%d] references unknown target_species %d", speciesID, i, fc.TargetSpecies))
				}
			}
		}

		if hasAbilities {
			for slot, ab := range sp.Abilities {
				if ab != constants.AbilityNone {
					if _, ok := s.Abilities[ab]; !ok {
						errs = append(errs, fmt.Errorf("species %d: abilities[%d] references unknown ability %d", speciesID, slot, ab))
					}
				}
			}
		}

		if hasItems {
			if sp.ItemCommon != constants.ItemNone {
				if _, ok := s.Items[sp.ItemCommon]; !ok {
					errs = append(errs, fmt.Errorf("species %d: item_common references unknown item %d", speciesID, sp.ItemCommon))
				}
			}
			if sp.ItemRare != constants.ItemNone {
				if _, ok := s.Items[sp.ItemRare]; !ok {
					errs = append(errs, fmt.Errorf("species %d: item_rare references unknown item %d", speciesID, sp.ItemRare))
				}
			}
		}
	}

	// 1b. Validar referencias de ItemInfo.Effect hacia ItemEffects cuando están cargados
	if len(s.Items) > 0 && len(s.ItemEffects) > 0 {
		for itemID, it := range s.Items {
			if it.Effect != "" {
				if _, ok := s.ItemEffects[it.Effect]; !ok {
					errs = append(errs, fmt.Errorf("item %d (%s): references unknown item_effect %q", itemID, it.Name, it.Effect))
				}
			}
		}
	}

	// 2. Validar movimientos (incluyendo invariante PBH de include/move.h: TargetSmart requiere StrikeCount > 1)
	for moveID, mv := range s.Moves {
		if mv.Target == constants.TargetSmart && mv.StrikeCount <= 1 {
			errs = append(errs, fmt.Errorf("move %d (%s): TargetSmart requires strike_count > 1 (got %d)", moveID, mv.Name, mv.StrikeCount))
		}
		if hasMoveEffects {
			if _, ok := s.MoveEffects[mv.Effect]; !ok {
				errs = append(errs, fmt.Errorf("move %d (%s): references unknown battle_move_effect %d", moveID, mv.Name, mv.Effect))
			}
		}
		if len(mv.ContestComboMoves) > model.MaxComboMoves {
			errs = append(errs, fmt.Errorf("move %d (%s): contest_combo_moves length %d exceeds MaxComboMoves (%d)", moveID, mv.Name, len(mv.ContestComboMoves), model.MaxComboMoves))
		}
	}

	// 3. Validar entrenadores y compañeros de combate
	validateTrainer := func(scope string, tr model.Trainer) {
		if hasTrainerClasses {
			if _, ok := s.TrainerClasses[tr.TrainerClass]; !ok {
				errs = append(errs, fmt.Errorf("%s: references unknown trainer_class %d", scope, tr.TrainerClass))
			}
		}
		if hasItems {
			for i, item := range tr.Items {
				if item != constants.ItemNone {
					if _, ok := s.Items[item]; !ok {
						errs = append(errs, fmt.Errorf("%s: items[%d] references unknown item %d", scope, i, item))
					}
				}
			}
		}
		for i, mon := range tr.Party {
			if hasSpecies && mon.Species != constants.SpeciesNone {
				if _, ok := s.Species[mon.Species]; !ok {
					errs = append(errs, fmt.Errorf("%s: party[%d] references unknown species %d", scope, i, mon.Species))
				}
			}
			if hasItems && mon.HeldItem != constants.ItemNone {
				if _, ok := s.Items[mon.HeldItem]; !ok {
					errs = append(errs, fmt.Errorf("%s: party[%d] references unknown held_item %d", scope, i, mon.HeldItem))
				}
			}
			if hasAbilities && mon.Ability != constants.AbilityNone {
				if _, ok := s.Abilities[mon.Ability]; !ok {
					errs = append(errs, fmt.Errorf("%s: party[%d] references unknown ability %d", scope, i, mon.Ability))
				}
			}
			if hasMoves {
				for mi, mv := range mon.Moves {
					if mv != constants.MoveNone {
						if _, ok := s.Moves[mv]; !ok {
							errs = append(errs, fmt.Errorf("%s: party[%d].moves[%d] references unknown move %d", scope, i, mi, mv))
						}
					}
				}
			}
		}
	}

	for diff, trainersByID := range s.Trainers {
		for id, tr := range trainersByID {
			validateTrainer(fmt.Sprintf("trainer[diff=%d,id=%d]", diff, id), tr)
		}
	}
	for diff, partnersByID := range s.BattlePartners {
		for id, tr := range partnersByID {
			validateTrainer(fmt.Sprintf("partner[diff=%d,id=%d]", diff, id), tr)
		}
	}

	// 4. Validar encuentros salvajes
	validateWildInfo := func(headerIdx int, tod int, area string, info *model.WildPokemonInfo) {
		if info == nil {
			return
		}
		for i, wp := range info.WildPokemon {
			if wp.MinLevel > wp.MaxLevel {
				errs = append(errs, fmt.Errorf("wild_encounters[%d].tod[%d].%s[%d]: min_level (%d) > max_level (%d)", headerIdx, tod, area, i, wp.MinLevel, wp.MaxLevel))
			}
			if hasSpecies && wp.Species != constants.SpeciesNone {
				if _, ok := s.Species[wp.Species]; !ok {
					errs = append(errs, fmt.Errorf("wild_encounters[%d].tod[%d].%s[%d]: references unknown species %d", headerIdx, tod, area, i, wp.Species))
				}
			}
		}
	}

	for hIdx, hdr := range s.WildEncounters {
		for tod, et := range hdr.EncounterTypes {
			validateWildInfo(hIdx, tod, "land", et.LandMonsInfo)
			validateWildInfo(hIdx, tod, "water", et.WaterMonsInfo)
			validateWildInfo(hIdx, tod, "rock_smash", et.RockSmashMonsInfo)
			validateWildInfo(hIdx, tod, "fishing", et.FishingMonsInfo)
			validateWildInfo(hIdx, tod, "headbutt", et.HeadbuttMonsInfo)
			validateWildInfo(hIdx, tod, "hidden", et.HiddenMonsInfo)
		}
	}

	// 5. Validar fusiones
	usesKyuremWhiteSwap := false
	usesKyuremBlackSwap := false
	for spID, fusionList := range s.Fusions {
		if hasSpecies && spID != constants.SpeciesNone {
			if _, ok := s.Species[spID]; !ok {
				errs = append(errs, fmt.Errorf("fusions[%d]: key references unknown species", spID))
			}
		}
		for i, f := range fusionList {
			if f.ExtraMoveHandling == model.SwapExtraMovesKyuremWhite {
				usesKyuremWhiteSwap = true
			}
			if f.ExtraMoveHandling == model.SwapExtraMovesKyuremBlack {
				usesKyuremBlackSwap = true
			}
			if hasSpecies {
				if f.TargetSpecies1 != constants.SpeciesNone {
					if _, ok := s.Species[f.TargetSpecies1]; !ok {
						errs = append(errs, fmt.Errorf("fusions[%d][%d]: unknown target_species_1 %d", spID, i, f.TargetSpecies1))
					}
				}
				if f.TargetSpecies2 != constants.SpeciesNone {
					if _, ok := s.Species[f.TargetSpecies2]; !ok {
						errs = append(errs, fmt.Errorf("fusions[%d][%d]: unknown target_species_2 %d", spID, i, f.TargetSpecies2))
					}
				}
				if f.FusingIntoMon != constants.SpeciesNone {
					if _, ok := s.Species[f.FusingIntoMon]; !ok {
						errs = append(errs, fmt.Errorf("fusions[%d][%d]: unknown fusing_into_mon %d", spID, i, f.FusingIntoMon))
					}
				}
			}
			if hasItems && f.ItemID != constants.ItemNone {
				if _, ok := s.Items[f.ItemID]; !ok {
					errs = append(errs, fmt.Errorf("fusions[%d][%d]: unknown item_id %d", spID, i, f.ItemID))
				}
			}
			if hasMoves && f.FusionMove != constants.MoveNone {
				if _, ok := s.Moves[f.FusionMove]; !ok {
					errs = append(errs, fmt.Errorf("fusions[%d][%d]: unknown fusion_move %d", spID, i, f.FusionMove))
				}
			}
		}
	}

	// 6. Validar referencias cruzadas de mundo (Maps -> MapLayouts -> Tilesets)
	hasLayouts := len(s.MapLayouts) > 0
	hasTilesets := len(s.Tilesets) > 0
	if hasLayouts {
		for mapID, mh := range s.Maps {
			if mh.LayoutID != constants.LayoutNone {
				if _, ok := s.MapLayouts[mh.LayoutID]; !ok {
					errs = append(errs, fmt.Errorf("map %s (%d): references unknown layout_id %d", mh.ID, mapID, mh.LayoutID))
				}
			}
		}
	}
	if hasTilesets {
		for layoutID, ml := range s.MapLayouts {
			if ml.PrimaryTileset != "" {
				if _, ok := s.Tilesets[ml.PrimaryTileset]; !ok {
					errs = append(errs, fmt.Errorf("layout %s (%d): references unknown primary_tileset %q", ml.ID, layoutID, ml.PrimaryTileset))
				}
			}
			if ml.SecondaryTileset != "" {
				if _, ok := s.Tilesets[ml.SecondaryTileset]; !ok {
					errs = append(errs, fmt.Errorf("layout %s (%d): references unknown secondary_tileset %q", ml.ID, layoutID, ml.SecondaryTileset))
				}
			}
		}
	}

	_ = usesKyuremWhiteSwap
	_ = usesKyuremBlackSwap

	// 6. Validar movimientos de tutor y tablas de intercambio Kyurem (solo si alguna fusión las usa, igual que #if P_FUSION_FORMS/P_FAMILY_KYUREM en PBH)
	if hasMoves {
		for i, mv := range s.TutorMoves {
			if mv != constants.MoveNone && mv != constants.MoveUnavailable {
				if _, ok := s.Moves[mv]; !ok {
					errs = append(errs, fmt.Errorf("tutor_moves[%d]: unknown move %d", i, mv))
				}
			}
		}
		if usesKyuremWhiteSwap {
			for i, pair := range s.KyuremWhiteSwapMoveTable {
				for j, mv := range pair {
					if mv != constants.MoveNone {
						if _, ok := s.Moves[mv]; !ok {
							errs = append(errs, fmt.Errorf("kyurem_white_swap_move_table[%d][%d]: unknown move %d", i, j, mv))
						}
					}
				}
			}
		}
		if usesKyuremBlackSwap {
			for i, pair := range s.KyuremBlackSwapMoveTable {
				for j, mv := range pair {
					if mv != constants.MoveNone {
						if _, ok := s.Moves[mv]; !ok {
							errs = append(errs, fmt.Errorf("kyurem_black_swap_move_table[%d][%d]: unknown move %d", i, j, mv))
						}
					}
				}
			}
		}
	}

	// 8. Validar intercambios NPC y ganadores por defecto de concursos
	for i, tr := range s.InGameTrades.Trades {
		if hasSpecies && tr.Species != constants.SpeciesNone {
			if _, ok := s.Species[tr.Species]; !ok {
				errs = append(errs, fmt.Errorf("ingame_trades[%d]: references unknown species %d", i, tr.Species))
			}
		}
		if hasSpecies && tr.RequestedSpecies != constants.SpeciesNone {
			if _, ok := s.Species[tr.RequestedSpecies]; !ok {
				errs = append(errs, fmt.Errorf("ingame_trades[%d]: references unknown requested_species %d", i, tr.RequestedSpecies))
			}
		}
		if hasItems && tr.HeldItem != constants.ItemNone {
			if _, ok := s.Items[tr.HeldItem]; !ok {
				errs = append(errs, fmt.Errorf("ingame_trades[%d]: references unknown held_item %d", i, tr.HeldItem))
			}
		}
	}
	for i, w := range s.DefaultContestWinners {
		if hasSpecies && w.Species != constants.SpeciesNone {
			if _, ok := s.Species[w.Species]; !ok {
				errs = append(errs, fmt.Errorf("default_contest_winners[%d]: references unknown species %d", i, w.Species))
			}
		}
	}

	return errors.Join(errs...)
}

// Store mantiene el puntero atómico al CatalogSnapshot activo para recargas zero-downtime.
type Store struct {
	current atomic.Pointer[CatalogSnapshot]
}

// NewStore crea un Store validando el snapshot inicial antes de publicarlo.
func NewStore(initial *CatalogSnapshot) (*Store, error) {
	if err := initial.Validate(); err != nil {
		return nil, err
	}
	st := &Store{}
	st.current.Store(initial)
	return st, nil
}

// Current devuelve el CatalogSnapshot activo actual sin contención de locks.
func (st *Store) Current() *CatalogSnapshot {
	if st == nil {
		return nil
	}
	return st.current.Load()
}

// Swap valida next de forma fail-fast y lo publica atómicamente.
// Si la validación falla, el snapshot anterior permanece activo sin interrupción.
func (st *Store) Swap(next *CatalogSnapshot) error {
	if st == nil {
		return errors.New("catalog: store is nil")
	}
	if err := next.Validate(); err != nil {
		return err
	}
	st.current.Store(next)
	return nil
}

// ApplyJSONMergePatch implementa RFC 7396 JSON Merge Patch de forma determinista,
// preservando precisión numérica (json.Number) para enteros de 64 bits como AIFlags.
func ApplyJSONMergePatch(target, patch []byte) ([]byte, error) {
	targetVal, err := decodeJSONPreservingNumbers(target)
	if err != nil {
		return nil, fmt.Errorf("catalog: invalid target json: %w", err)
	}
	patchVal, err := decodeJSONPreservingNumbers(patch)
	if err != nil {
		return nil, fmt.Errorf("catalog: invalid patch json: %w", err)
	}
	merged := mergePatchValue(targetVal, patchVal)
	out, err := json.Marshal(merged)
	if err != nil {
		return nil, fmt.Errorf("catalog: marshal merged json: %w", err)
	}
	return out, nil
}

func decodeJSONPreservingNumbers(raw []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		if err == nil {
			return nil, errors.New("unexpected trailing JSON data")
		}
		return nil, err
	}
	return v, nil
}

func mergePatchValue(target, patch any) any {
	patchObj, isPatchObj := patch.(map[string]any)
	if !isPatchObj {
		return patch
	}
	targetObj, isTargetObj := target.(map[string]any)
	if !isTargetObj {
		targetObj = make(map[string]any, len(patchObj))
	} else {
		// Copia superficial para no mutar el objeto de entrada.
		cloned := make(map[string]any, len(targetObj))
		for k, v := range targetObj {
			cloned[k] = v
		}
		targetObj = cloned
	}

	for k, v := range patchObj {
		if v == nil {
			delete(targetObj, k)
		} else {
			targetObj[k] = mergePatchValue(targetObj[k], v)
		}
	}
	return targetObj
}
