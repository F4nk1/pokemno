// Arquitectura MMO: Cargador modular del árbol data/ + aplicación de overrides RFC 7396
// y validación fail-fast hacia CatalogSnapshot
// (docs/06_fase2_arquitectura_y_mapa_modulos_MODIFICADO_propuesta_A.md, Capas 2 y 3).

package loader

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/F4nk1/pokemno/backend/internal/constants"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/catalog"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/model"
	"github.com/F4nk1/pokemno/backend/internal/gamedata/text"
)

// Options controla la carga del catálogo desde un directorio modular data/.
type Options struct {
	// VerifyChecksums valida los hashes SHA-256 declarados en manifest.json.
	VerifyChecksums bool
	// Overrides contiene parches RFC 7396 (p. ej. leídos de PostgreSQL catalog_overrides)
	// que se aplican tras cargar los JSON base y antes de ejecutar Validate().
	Overrides []catalog.Override
	// VersionOverride sustituye la versión del snapshot si no está vacío.
	VersionOverride string
	// NotDoneYetDescription establece el texto devuelto para movimientos con EffectPlaceholder.
	NotDoneYetDescription string
}

// LoadFromDir carga de forma determinista y estricta (DisallowUnknownFields) el árbol modular data/,
// aplica los overrides activos, valida referencias cruzadas (fail-fast) y devuelve un CatalogSnapshot inmutable.
func LoadFromDir(rootDir string, opts Options) (*catalog.CatalogSnapshot, error) {
	info, err := os.Stat(rootDir)
	if err != nil {
		return nil, fmt.Errorf("loader: stat %q: %w", rootDir, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("loader: %q is not a directory", rootDir)
	}

	snap := catalog.NewEmptySnapshot("")
	snap.NotDoneYetDescription = opts.NotDoneYetDescription

	// 1. manifest.json (opcional si aún no se generó, obligatorio si VerifyChecksums está activo)
	manifestPath := filepath.Join(rootDir, "manifest.json")
	if exists(manifestPath) {
		if err := decodeStrictFile(manifestPath, &snap.Manifest); err != nil {
			return nil, err
		}
		snap.Version = snap.Manifest.CatalogVersion
		if opts.VerifyChecksums {
			if err := verifyManifestChecksums(rootDir, snap.Manifest); err != nil {
				return nil, err
			}
		}
	} else if opts.VerifyChecksums {
		return nil, fmt.Errorf("loader: VerifyChecksums requested but %q does not exist", manifestPath)
	}

	if opts.VersionOverride != "" {
		snap.Version = opts.VersionOverride
	}

	// 2. Dominios modulares (espejo de docs/06_fase2_arquitectura_y_mapa_modulos_MODIFICADO_propuesta_A.md)
	if err := loadSpeciesDir(filepath.Join(rootDir, "species"), snap); err != nil {
		return nil, err
	}
	if err := loadLearnsetsDir(filepath.Join(rootDir, "learnsets"), snap); err != nil {
		return nil, err
	}
	if err := loadMovesDir(filepath.Join(rootDir, "moves"), snap); err != nil {
		return nil, err
	}
	if err := loadAbilitiesDir(filepath.Join(rootDir, "abilities"), snap); err != nil {
		return nil, err
	}
	if err := loadNaturesDir(filepath.Join(rootDir, "natures"), snap); err != nil {
		return nil, err
	}
	if err := loadTypesDir(filepath.Join(rootDir, "types"), snap); err != nil {
		return nil, err
	}
	if err := loadItemsDir(filepath.Join(rootDir, "items"), snap); err != nil {
		return nil, err
	}
	if err := loadTrainersDir(filepath.Join(rootDir, "trainers"), snap); err != nil {
		return nil, err
	}
	if err := loadWildEncountersDir(filepath.Join(rootDir, "wild_encounters"), snap); err != nil {
		return nil, err
	}
	if err := loadHealLocations(rootDir, snap); err != nil {
		return nil, err
	}
	if err := loadDecorationsDir(filepath.Join(rootDir, "decorations"), snap); err != nil {
		return nil, err
	}
	if err := loadBattleEnvironmentsDir(filepath.Join(rootDir, "battle_environments"), snap); err != nil {
		return nil, err
	}
	if err := loadContestDir(filepath.Join(rootDir, "contest"), snap); err != nil {
		return nil, err
	}
	if err := loadFrontierDir(filepath.Join(rootDir, "frontier"), snap); err != nil {
		return nil, err
	}
	if err := loadFollowerMessagesDir(filepath.Join(rootDir, "follower_messages"), snap); err != nil {
		return nil, err
	}
	if err := loadWorldDir(filepath.Join(rootDir, "world"), snap); err != nil {
		return nil, err
	}
	if err := loadSocialDir(filepath.Join(rootDir, "social"), snap); err != nil {
		return nil, err
	}

	i18nMap := make(map[string]string)
	if err := loadI18nDir(filepath.Join(rootDir, "i18n", "es"), i18nMap); err != nil {
		return nil, err
	}

	// 3. Aplicar overrides RFC 7396 activos (en orden ascendente por Version para determinismo)
	if len(opts.Overrides) > 0 {
		sorted := make([]catalog.Override, len(opts.Overrides))
		copy(sorted, opts.Overrides)
		sort.SliceStable(sorted, func(i, j int) bool {
			return sorted[i].Version < sorted[j].Version
		})
		for _, ov := range sorted {
			if !ov.Active {
				continue
			}
			if err := applyOverride(snap, i18nMap, ov); err != nil {
				return nil, fmt.Errorf("loader: apply override %s/%s (v%d): %w", ov.EntityType, ov.EntityID, ov.Version, err)
			}
			snap.ActiveOverrides = append(snap.ActiveOverrides, ov)
		}
	}

	snap.Strings = text.NewStringTable(i18nMap)

	// 4. Validación fail-fast de invariantes y referencias cruzadas
	if err := snap.Validate(); err != nil {
		return nil, fmt.Errorf("loader: catalog validation failed: %w", err)
	}

	return snap, nil
}

// --- Helpers de lectura estricta y recorrido determinista ---

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func decodeStrictBytes(data []byte, dst any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	// Asegurar que no haya tokens basura tras el documento JSON raíz.
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		if err == nil {
			return errors.New("unexpected trailing JSON data")
		}
		return err
	}
	return nil
}

func decodeStrictFile(path string, dst any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("loader: read %q: %w", path, err)
	}
	if err := decodeStrictBytes(raw, dst); err != nil {
		return fmt.Errorf("loader: decode %q: %w", path, err)
	}
	return nil
}

func listJSONFiles(dir string, recursive bool) ([]string, error) {
	if !exists(dir) {
		return nil, nil
	}
	var files []string
	if recursive {
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() && strings.HasSuffix(strings.ToLower(d.Name()), ".json") {
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	} else {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".json") {
				files = append(files, filepath.Join(dir, e.Name()))
			}
		}
	}
	sort.Strings(files)
	return files, nil
}

func verifyManifestChecksums(rootDir string, manifest model.Manifest) error {
	relPaths := make([]string, 0, len(manifest.Files))
	for rel := range manifest.Files {
		relPaths = append(relPaths, rel)
	}
	sort.Strings(relPaths)

	for _, rel := range relPaths {
		expected := strings.ToLower(strings.TrimSpace(manifest.Files[rel]))
		fullPath := filepath.Join(rootDir, filepath.FromSlash(rel))
		data, err := os.ReadFile(fullPath)
		if err != nil {
			return fmt.Errorf("loader: checksum read %q: %w", rel, err)
		}
		sum := sha256.Sum256(data)
		actual := hex.EncodeToString(sum[:])
		if actual != expected {
			return fmt.Errorf("loader: checksum mismatch for %q: expected %s, got %s", rel, expected, actual)
		}
	}
	return nil
}

// --- Cargadores por dominio ---

func loadSpeciesDir(dir string, snap *catalog.CatalogSnapshot) error {
	files, err := listJSONFiles(dir, false)
	if err != nil {
		return err
	}
	var formChangeFiles []string
	var fusionFiles []string
	var pokedexOrderFiles []string

	for _, f := range files {
		base := filepath.Base(f)
		switch base {
		case "form_changes.json":
			formChangeFiles = append(formChangeFiles, f)
		case "fusions.json":
			fusionFiles = append(fusionFiles, f)
		case "pokedex_orders.json":
			pokedexOrderFiles = append(pokedexOrderFiles, f)
		default:
			var chunk map[constants.SpeciesID]model.SpeciesInfo
			if err := decodeStrictFile(f, &chunk); err != nil {
				return err
			}
			for id, sp := range chunk {
				snap.Species[id] = sp
			}
		}
	}

	for _, f := range formChangeFiles {
		var fcMap map[constants.SpeciesID][]model.FormChange
		if err := decodeStrictFile(f, &fcMap); err != nil {
			return err
		}
		for id, fcs := range fcMap {
			sp, ok := snap.Species[id]
			if !ok {
				return fmt.Errorf("loader: %q references unknown species %d", f, id)
			}
			sp.FormChangeTable = fcs
			snap.Species[id] = sp
		}
	}

	for _, f := range fusionFiles {
		var fusionMap map[constants.SpeciesID][]model.Fusion
		if err := decodeStrictFile(f, &fusionMap); err != nil {
			return err
		}
		for id, list := range fusionMap {
			snap.Fusions[id] = list
		}
	}

	for _, f := range pokedexOrderFiles {
		var orders struct {
			Alphabetical []constants.NationalDexOrder `json:"alphabetical"`
			Weight       []constants.NationalDexOrder `json:"weight"`
			Height       []constants.NationalDexOrder `json:"height"`
		}
		if err := decodeStrictFile(f, &orders); err != nil {
			return err
		}
		snap.PokedexOrderAlphabetical = orders.Alphabetical
		snap.PokedexOrderWeight = orders.Weight
		snap.PokedexOrderHeight = orders.Height
	}
	return nil
}

func loadLearnsetsDir(dir string, snap *catalog.CatalogSnapshot) error {
	if !exists(dir) {
		return nil
	}
	levelUpFiles, err := listJSONFiles(filepath.Join(dir, "level_up"), false)
	if err != nil {
		return err
	}
	for _, f := range levelUpFiles {
		var chunk map[constants.SpeciesID][]model.LevelUpMove
		if err := decodeStrictFile(f, &chunk); err != nil {
			return err
		}
		for id, moves := range chunk {
			sp, ok := snap.Species[id]
			if !ok {
				return fmt.Errorf("loader: %q references unknown species %d", f, id)
			}
			sp.LevelUpLearnset = moves
			snap.Species[id] = sp
		}
	}

	eggPath := filepath.Join(dir, "egg_moves.json")
	if exists(eggPath) {
		var eggMap map[constants.SpeciesID][]constants.Move
		if err := decodeStrictFile(eggPath, &eggMap); err != nil {
			return err
		}
		for id, moves := range eggMap {
			sp, ok := snap.Species[id]
			if !ok {
				return fmt.Errorf("loader: %q references unknown species %d", eggPath, id)
			}
			sp.EggMoveLearnset = moves
			snap.Species[id] = sp
		}
	}

	teachablePath := filepath.Join(dir, "teachable_learnsets.json")
	if exists(teachablePath) {
		var teachMap map[constants.SpeciesID][]constants.Move
		if err := decodeStrictFile(teachablePath, &teachMap); err != nil {
			return err
		}
		for id, moves := range teachMap {
			sp, ok := snap.Species[id]
			if !ok {
				return fmt.Errorf("loader: %q references unknown species %d", teachablePath, id)
			}
			sp.TeachableLearnset = moves
			snap.Species[id] = sp
		}
	}

	tutorPath := filepath.Join(dir, "tutor_moves.json")
	if exists(tutorPath) {
		var tutors []constants.Move
		if err := decodeStrictFile(tutorPath, &tutors); err != nil {
			return err
		}
		snap.TutorMoves = tutors
	}
	return nil
}

func loadMovesDir(dir string, snap *catalog.CatalogSnapshot) error {
	files, err := listJSONFiles(dir, false)
	if err != nil {
		return err
	}
	for _, f := range files {
		if filepath.Base(f) == "move_effects.json" {
			var effs map[constants.BattleMoveEffects]model.BattleMoveEffect
			if err := decodeStrictFile(f, &effs); err != nil {
				return err
			}
			for id, eff := range effs {
				snap.MoveEffects[id] = eff
			}
			continue
		}
		var chunk map[constants.Move]model.MoveInfo
		if err := decodeStrictFile(f, &chunk); err != nil {
			return err
		}
		for id, mv := range chunk {
			snap.Moves[id] = mv
		}
	}
	return nil
}

func loadAbilitiesDir(dir string, snap *catalog.CatalogSnapshot) error {
	files, err := listJSONFiles(dir, false)
	if err != nil {
		return err
	}
	for _, f := range files {
		var chunk map[constants.Ability]model.AbilityInfo
		if err := decodeStrictFile(f, &chunk); err != nil {
			return err
		}
		for id, ab := range chunk {
			snap.Abilities[id] = ab
		}
	}
	return nil
}

func loadNaturesDir(dir string, snap *catalog.CatalogSnapshot) error {
	files, err := listJSONFiles(dir, false)
	if err != nil {
		return err
	}
	for _, f := range files {
		var chunk map[constants.Nature]model.NatureInfo
		if err := decodeStrictFile(f, &chunk); err != nil {
			return err
		}
		for id, nat := range chunk {
			snap.Natures[id] = nat
		}
	}
	return nil
}

func loadTypesDir(dir string, snap *catalog.CatalogSnapshot) error {
	files, err := listJSONFiles(dir, false)
	if err != nil {
		return err
	}
	for _, f := range files {
		var chunk map[constants.Type]model.TypeInfo
		if err := decodeStrictFile(f, &chunk); err != nil {
			return err
		}
		for id, ti := range chunk {
			snap.Types[id] = ti
		}
	}
	return nil
}

func loadItemsDir(dir string, snap *catalog.CatalogSnapshot) error {
	files, err := listJSONFiles(dir, false)
	if err != nil {
		return err
	}
	for _, f := range files {
		switch filepath.Base(f) {
		case "berries.json":
			var berries map[uint8]model.BerryInfo
			if err := decodeStrictFile(f, &berries); err != nil {
				return err
			}
			for id, b := range berries {
				snap.Berries[id] = b
			}
		case "hold_effects.json":
			var effects map[constants.HoldEffect]model.HoldEffectInfo
			if err := decodeStrictFile(f, &effects); err != nil {
				return err
			}
			for id, he := range effects {
				snap.HoldEffects[id] = he
			}
		case "apricorn_trees.json":
			var trees map[uint16]model.ApricornTree
			if err := decodeStrictFile(f, &trees); err != nil {
				return err
			}
			for id, tree := range trees {
				snap.ApricornTrees[id] = tree
			}
		case "item_effects.json":
			var rawEffects map[string][]uint16
			if err := decodeStrictFile(f, &rawEffects); err != nil {
				return err
			}
			for name, arr := range rawEffects {
				bytesArr := make([]uint8, len(arr))
				for i, v := range arr {
					if v > 255 {
						return fmt.Errorf("loader: %q effect %q[%d] = %d exceeds uint8", f, name, i, v)
					}
					bytesArr[i] = uint8(v)
				}
				snap.ItemEffects[name] = bytesArr
			}
		default:
			var chunk map[constants.Item]model.ItemInfo
			if err := decodeStrictFile(f, &chunk); err != nil {
				return err
			}
			for id, item := range chunk {
				snap.Items[id] = item
			}
		}
	}
	return nil
}

func loadTrainersDir(dir string, snap *catalog.CatalogSnapshot) error {
	files, err := listJSONFiles(dir, true)
	if err != nil {
		return err
	}
	for _, f := range files {
		switch filepath.Base(f) {
		case "trainer_classes.json":
			var classes map[constants.TrainerClassID]model.TrainerClass
			if err := decodeStrictFile(f, &classes); err != nil {
				return err
			}
			for id, tc := range classes {
				snap.TrainerClasses[id] = tc
			}
		case "battle_partners.json":
			var partners map[constants.DifficultyLevel]map[constants.BattlePartnerID]model.Trainer
			if err := decodeStrictFile(f, &partners); err != nil {
				return err
			}
			for diff, byID := range partners {
				if snap.BattlePartners[diff] == nil {
					snap.BattlePartners[diff] = make(map[constants.BattlePartnerID]model.Trainer)
				}
				for id, tr := range byID {
					snap.BattlePartners[diff][id] = tr
				}
			}
		case "pool_rules.json":
			var rules map[model.PoolRuleset]model.PoolRules
			if err := decodeStrictFile(f, &rules); err != nil {
				return err
			}
			for id, r := range rules {
				snap.PoolRules[id] = r
			}
		default:
			var trainers map[constants.DifficultyLevel]map[constants.TrainerID]model.Trainer
			if err := decodeStrictFile(f, &trainers); err != nil {
				return err
			}
			for diff, byID := range trainers {
				if snap.Trainers[diff] == nil {
					snap.Trainers[diff] = make(map[constants.TrainerID]model.Trainer)
				}
				for id, tr := range byID {
					snap.Trainers[diff][id] = tr
				}
			}
		}
	}
	return nil
}

func loadWildEncountersDir(dir string, snap *catalog.CatalogSnapshot) error {
	files, err := listJSONFiles(dir, true)
	if err != nil {
		return err
	}
	for _, f := range files {
		var headers []model.WildPokemonHeader
		if err := decodeStrictFile(f, &headers); err != nil {
			return err
		}
		snap.WildEncounters = append(snap.WildEncounters, headers...)
	}
	return nil
}

func loadHealLocations(rootDir string, snap *catalog.CatalogSnapshot) error {
	singleFile := filepath.Join(rootDir, "heal_locations.json")
	if exists(singleFile) {
		var locs []model.HealLocation
		if err := decodeStrictFile(singleFile, &locs); err != nil {
			return err
		}
		snap.HealLocations = append(snap.HealLocations, locs...)
	}
	files, err := listJSONFiles(filepath.Join(rootDir, "heal_locations"), false)
	if err != nil {
		return err
	}
	for _, f := range files {
		var locs []model.HealLocation
		if err := decodeStrictFile(f, &locs); err != nil {
			return err
		}
		snap.HealLocations = append(snap.HealLocations, locs...)
	}
	return nil
}

func loadDecorationsDir(dir string, snap *catalog.CatalogSnapshot) error {
	files, err := listJSONFiles(dir, false)
	if err != nil {
		return err
	}
	for _, f := range files {
		var chunk map[constants.DecorationID]model.Decoration
		if err := decodeStrictFile(f, &chunk); err != nil {
			return err
		}
		for id, dec := range chunk {
			snap.Decorations[id] = dec
		}
	}
	return nil
}

func loadBattleEnvironmentsDir(dir string, snap *catalog.CatalogSnapshot) error {
	files, err := listJSONFiles(dir, false)
	if err != nil {
		return err
	}
	for _, f := range files {
		var chunk map[constants.BattleEnvironments]model.BattleEnvironmentInfo
		if err := decodeStrictFile(f, &chunk); err != nil {
			return err
		}
		for id, env := range chunk {
			snap.BattleEnvironments[id] = env
		}
	}
	return nil
}

func loadContestDir(dir string, snap *catalog.CatalogSnapshot) error {
	if !exists(dir) {
		return nil
	}
	effPath := filepath.Join(dir, "effects.json")
	if exists(effPath) {
		var effs map[constants.ContestEffectID]model.ContestEffectInfo
		if err := decodeStrictFile(effPath, &effs); err != nil {
			return err
		}
		for id, eff := range effs {
			snap.ContestEffects[id] = eff
		}
	}
	oppPath := filepath.Join(dir, "opponents.json")
	if exists(oppPath) {
		var opps []model.ContestOpponent
		if err := decodeStrictFile(oppPath, &opps); err != nil {
			return err
		}
		snap.ContestOpponents = append(snap.ContestOpponents, opps...)
	}
	winnersPath := filepath.Join(dir, "default_winners.json")
	if exists(winnersPath) {
		var winners []model.ContestWinnerDefault
		if err := decodeStrictFile(winnersPath, &winners); err != nil {
			return err
		}
		snap.DefaultContestWinners = append(snap.DefaultContestWinners, winners...)
	}
	return nil
}

func loadFrontierDir(dir string, snap *catalog.CatalogSnapshot) error {
	if !exists(dir) {
		return nil
	}
	monsPath := filepath.Join(dir, "mons.json")
	if exists(monsPath) {
		var mons map[constants.FrontierMonID]model.TrainerMon
		if err := decodeStrictFile(monsPath, &mons); err != nil {
			return err
		}
		for id, m := range mons {
			snap.FrontierMons[id] = m
		}
	}
	trainersPath := filepath.Join(dir, "trainers.json")
	if exists(trainersPath) {
		var trainers map[constants.FrontierTrainerID]model.BattleFrontierTrainer
		if err := decodeStrictFile(trainersPath, &trainers); err != nil {
			return err
		}
		for id, tr := range trainers {
			snap.FrontierTrainers[id] = tr
		}
	}
	apprenticesPath := filepath.Join(dir, "apprentices.json")
	if exists(apprenticesPath) {
		if err := decodeStrictFile(apprenticesPath, &snap.Apprentices); err != nil {
			return err
		}
	}
	tentsPath := filepath.Join(dir, "battle_tents.json")
	if exists(tentsPath) {
		if err := decodeStrictFile(tentsPath, &snap.BattleTents); err != nil {
			return err
		}
	}
	pyramidPath := filepath.Join(dir, "pyramid_wild_mons.json")
	if exists(pyramidPath) {
		if err := decodeStrictFile(pyramidPath, &snap.PyramidWildMons); err != nil {
			return err
		}
	}
	hillPath := filepath.Join(dir, "trainer_hill.json")
	if exists(hillPath) {
		if err := decodeStrictFile(hillPath, &snap.TrainerHill); err != nil {
			return err
		}
	}
	exchangePath := filepath.Join(dir, "exchange_corner.json")
	if exists(exchangePath) {
		if err := decodeStrictFile(exchangePath, &snap.FrontierExchangeCorner); err != nil {
			return err
		}
	}
	return nil
}

func loadFollowerMessagesDir(dir string, snap *catalog.CatalogSnapshot) error {
	files, err := listJSONFiles(dir, false)
	if err != nil {
		return err
	}
	for _, f := range files {
		var chunk map[string]model.FollowerMessagePool
		if err := decodeStrictFile(f, &chunk); err != nil {
			return err
		}
		for key, pool := range chunk {
			snap.FollowerMessages[key] = pool
		}
	}
	return nil
}

func loadWorldDir(dir string, snap *catalog.CatalogSnapshot) error {
	if !exists(dir) {
		return nil
	}
	if p := filepath.Join(dir, "maps.json"); exists(p) {
		var maps []model.MapHeader
		if err := decodeStrictFile(p, &maps); err != nil {
			return err
		}
		for _, m := range maps {
			snap.Maps[m.MapID] = m
			if m.ID != "" {
				snap.MapsByID[m.ID] = m.MapID
			}
		}
	}
	if p := filepath.Join(dir, "layouts.json"); exists(p) {
		var layouts []model.MapLayout
		if err := decodeStrictFile(p, &layouts); err != nil {
			return err
		}
		for _, l := range layouts {
			snap.MapLayouts[l.LayoutID] = l
		}
	}
	if p := filepath.Join(dir, "tilesets.json"); exists(p) {
		var tilesets []model.Tileset
		if err := decodeStrictFile(p, &tilesets); err != nil {
			return err
		}
		for _, ts := range tilesets {
			snap.Tilesets[ts.Name] = ts
		}
	}
	if p := filepath.Join(dir, "region_map.json"); exists(p) {
		if err := decodeStrictFile(p, &snap.RegionMap); err != nil {
			return err
		}
	}
	if p := filepath.Join(dir, "multichoice.json"); exists(p) {
		var lists []model.MultichoiceList
		if err := decodeStrictFile(p, &lists); err != nil {
			return err
		}
		for _, mc := range lists {
			snap.MultichoiceLists[mc.ID] = mc
		}
	}
	return nil
}

func loadSocialDir(dir string, snap *catalog.CatalogSnapshot) error {
	if !exists(dir) {
		return nil
	}
	if p := filepath.Join(dir, "easy_chat.json"); exists(p) {
		if err := decodeStrictFile(p, &snap.EasyChatGroups); err != nil {
			return err
		}
	}
	if p := filepath.Join(dir, "lilycove_lady.json"); exists(p) {
		if err := decodeStrictFile(p, &snap.LilycoveLady); err != nil {
			return err
		}
	}
	if p := filepath.Join(dir, "match_call.json"); exists(p) {
		if err := decodeStrictFile(p, &snap.MatchCallDirectory); err != nil {
			return err
		}
	}
	if p := filepath.Join(dir, "ingame_trades.json"); exists(p) {
		if err := decodeStrictFile(p, &snap.InGameTrades); err != nil {
			return err
		}
	}
	return nil
}

func loadI18nDir(dir string, dst map[string]string) error {
	files, err := listJSONFiles(dir, true)
	if err != nil {
		return err
	}
	for _, f := range files {
		var chunk map[string]string
		if err := decodeStrictFile(f, &chunk); err != nil {
			return err
		}
		for k, v := range chunk {
			dst[k] = v
		}
	}
	return nil
}

// --- Aplicación estricta de overrides RFC 7396 ---

func patchEntity[T any](existing T, patchJSON json.RawMessage) (T, error) {
	var zero T
	baseBytes, err := json.Marshal(existing)
	if err != nil {
		return zero, err
	}
	mergedBytes, err := catalog.ApplyJSONMergePatch(baseBytes, patchJSON)
	if err != nil {
		return zero, err
	}
	var updated T
	if err := decodeStrictBytes(mergedBytes, &updated); err != nil {
		return zero, err
	}
	return updated, nil
}

func applyOverride(snap *catalog.CatalogSnapshot, i18nMap map[string]string, ov catalog.Override) error {
	switch ov.EntityType {
	case "species":
		idNum, err := strconv.ParseUint(ov.EntityID, 10, 16)
		if err != nil {
			return fmt.Errorf("invalid species id %q: %w", ov.EntityID, err)
		}
		id := constants.SpeciesID(idNum)
		updated, err := patchEntity(snap.Species[id], ov.PatchJSON)
		if err != nil {
			return err
		}
		snap.Species[id] = updated
		return nil

	case "move":
		idNum, err := strconv.ParseUint(ov.EntityID, 10, 16)
		if err != nil {
			return fmt.Errorf("invalid move id %q: %w", ov.EntityID, err)
		}
		id := constants.Move(idNum)
		updated, err := patchEntity(snap.Moves[id], ov.PatchJSON)
		if err != nil {
			return err
		}
		snap.Moves[id] = updated
		return nil

	case "ability":
		idNum, err := strconv.ParseUint(ov.EntityID, 10, 16)
		if err != nil {
			return fmt.Errorf("invalid ability id %q: %w", ov.EntityID, err)
		}
		id := constants.Ability(idNum)
		updated, err := patchEntity(snap.Abilities[id], ov.PatchJSON)
		if err != nil {
			return err
		}
		snap.Abilities[id] = updated
		return nil

	case "nature":
		idNum, err := strconv.ParseUint(ov.EntityID, 10, 8)
		if err != nil {
			return fmt.Errorf("invalid nature id %q: %w", ov.EntityID, err)
		}
		id := constants.Nature(idNum)
		updated, err := patchEntity(snap.Natures[id], ov.PatchJSON)
		if err != nil {
			return err
		}
		snap.Natures[id] = updated
		return nil

	case "type":
		idNum, err := strconv.ParseUint(ov.EntityID, 10, 8)
		if err != nil {
			return fmt.Errorf("invalid type id %q: %w", ov.EntityID, err)
		}
		id := constants.Type(idNum)
		updated, err := patchEntity(snap.Types[id], ov.PatchJSON)
		if err != nil {
			return err
		}
		snap.Types[id] = updated
		return nil

	case "item":
		idNum, err := strconv.ParseUint(ov.EntityID, 10, 16)
		if err != nil {
			return fmt.Errorf("invalid item id %q: %w", ov.EntityID, err)
		}
		id := constants.Item(idNum)
		updated, err := patchEntity(snap.Items[id], ov.PatchJSON)
		if err != nil {
			return err
		}
		snap.Items[id] = updated
		return nil

	case "berry":
		idNum, err := strconv.ParseUint(ov.EntityID, 10, 8)
		if err != nil {
			return fmt.Errorf("invalid berry id %q: %w", ov.EntityID, err)
		}
		id := uint8(idNum)
		updated, err := patchEntity(snap.Berries[id], ov.PatchJSON)
		if err != nil {
			return err
		}
		snap.Berries[id] = updated
		return nil

	case "trainer":
		// Soporta "<difficulty>:<trainerID>" o "<trainerID>" (por defecto DifficultyNormal).
		diff := constants.DifficultyNormal
		idStr := ov.EntityID
		if parts := strings.SplitN(ov.EntityID, ":", 2); len(parts) == 2 {
			dNum, err := strconv.ParseUint(parts[0], 10, 8)
			if err != nil {
				return fmt.Errorf("invalid trainer difficulty %q: %w", parts[0], err)
			}
			diff = constants.DifficultyLevel(dNum)
			idStr = parts[1]
		}
		idNum, err := strconv.ParseUint(idStr, 10, 16)
		if err != nil {
			return fmt.Errorf("invalid trainer id %q: %w", idStr, err)
		}
		id := constants.TrainerID(idNum)
		if snap.Trainers[diff] == nil {
			snap.Trainers[diff] = make(map[constants.TrainerID]model.Trainer)
		}
		updated, err := patchEntity(snap.Trainers[diff][id], ov.PatchJSON)
		if err != nil {
			return err
		}
		snap.Trainers[diff][id] = updated
		return nil

	case "trainer_class":
		idNum, err := strconv.ParseUint(ov.EntityID, 10, 8)
		if err != nil {
			return fmt.Errorf("invalid trainer_class id %q: %w", ov.EntityID, err)
		}
		id := constants.TrainerClassID(idNum)
		updated, err := patchEntity(snap.TrainerClasses[id], ov.PatchJSON)
		if err != nil {
			return err
		}
		snap.TrainerClasses[id] = updated
		return nil

	case "decoration":
		idNum, err := strconv.ParseUint(ov.EntityID, 10, 8)
		if err != nil {
			return fmt.Errorf("invalid decoration id %q: %w", ov.EntityID, err)
		}
		id := constants.DecorationID(idNum)
		updated, err := patchEntity(snap.Decorations[id], ov.PatchJSON)
		if err != nil {
			return err
		}
		snap.Decorations[id] = updated
		return nil

	case "battle_environment":
		idNum, err := strconv.ParseUint(ov.EntityID, 10, 8)
		if err != nil {
			return fmt.Errorf("invalid battle_environment id %q: %w", ov.EntityID, err)
		}
		id := constants.BattleEnvironments(idNum)
		updated, err := patchEntity(snap.BattleEnvironments[id], ov.PatchJSON)
		if err != nil {
			return err
		}
		snap.BattleEnvironments[id] = updated
		return nil

	case "i18n":
		var val *string
		if err := decodeStrictBytes(ov.PatchJSON, &val); err != nil {
			return fmt.Errorf("invalid i18n patch for %q: %w", ov.EntityID, err)
		}
		if val == nil {
			delete(i18nMap, ov.EntityID)
		} else {
			i18nMap[ov.EntityID] = *val
		}
		return nil

	default:
		return fmt.Errorf("unsupported override entity_type %q", ov.EntityType)
	}
}
