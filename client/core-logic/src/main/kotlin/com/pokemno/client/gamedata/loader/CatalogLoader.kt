package com.pokemno.client.gamedata.loader

import com.pokemno.client.constants.DifficultyLevel
import com.pokemno.client.gamedata.catalog.CatalogOverride
import com.pokemno.client.gamedata.catalog.CatalogSnapshot
import com.pokemno.client.gamedata.catalog.CatalogValidationException
import com.pokemno.client.gamedata.catalog.JsonMergePatch
import com.pokemno.client.gamedata.model.AbilityInfo
import com.pokemno.client.gamedata.model.ApricornTree
import com.pokemno.client.gamedata.model.ApprenticeTrainer
import com.pokemno.client.gamedata.model.BattleEnvironmentInfo
import com.pokemno.client.gamedata.model.BattleFrontierTrainer
import com.pokemno.client.gamedata.model.BattleMoveEffect
import com.pokemno.client.gamedata.model.BattleTentCatalog
import com.pokemno.client.gamedata.model.BerryInfo
import com.pokemno.client.gamedata.model.ContestEffectInfo
import com.pokemno.client.gamedata.model.ContestOpponent
import com.pokemno.client.gamedata.model.ContestWinnerDefault
import com.pokemno.client.gamedata.model.Decoration
import com.pokemno.client.gamedata.model.EasyChatGroupData
import com.pokemno.client.gamedata.model.FollowerMessagePool
import com.pokemno.client.gamedata.model.FormChange
import com.pokemno.client.gamedata.model.FrontierExchangeCornerCatalog
import com.pokemno.client.gamedata.model.Fusion
import com.pokemno.client.gamedata.model.HealLocation
import com.pokemno.client.gamedata.model.HoldEffectInfo
import com.pokemno.client.gamedata.model.InGameTradesCatalog
import com.pokemno.client.gamedata.model.ItemInfo
import com.pokemno.client.gamedata.model.LevelUpMove
import com.pokemno.client.gamedata.model.LilycoveLadyData
import com.pokemno.client.gamedata.model.Manifest
import com.pokemno.client.gamedata.model.MapHeader
import com.pokemno.client.gamedata.model.MapLayout
import com.pokemno.client.gamedata.model.MatchCallDirectoryEntry
import com.pokemno.client.gamedata.model.MoveInfo
import com.pokemno.client.gamedata.model.MultichoiceList
import com.pokemno.client.gamedata.model.NatureInfo
import com.pokemno.client.gamedata.model.PokedexOrders
import com.pokemno.client.gamedata.model.PoolRules
import com.pokemno.client.gamedata.model.PyramidWildCatalog
import com.pokemno.client.gamedata.model.RegionMapData
import com.pokemno.client.gamedata.model.ScriptStringsBundle
import com.pokemno.client.gamedata.model.SpeciesInfo
import com.pokemno.client.gamedata.model.Tileset
import com.pokemno.client.gamedata.model.Trainer
import com.pokemno.client.gamedata.model.TrainerClass
import com.pokemno.client.gamedata.model.TrainerHillModeData
import com.pokemno.client.gamedata.model.TrainerMon
import com.pokemno.client.gamedata.model.TypeInfo
import com.pokemno.client.gamedata.model.WildPokemonHeader
import com.pokemno.client.i18n.TextCatalog
import kotlinx.serialization.KSerializer
import kotlinx.serialization.builtins.ListSerializer
import kotlinx.serialization.builtins.MapSerializer
import kotlinx.serialization.builtins.serializer
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonNull
import java.nio.charset.StandardCharsets
import java.nio.file.Path
import java.security.MessageDigest

data class CatalogLoadOptions(
    val verifyChecksums: Boolean = true,
    val overrides: List<CatalogOverride> = emptyList(),
    val versionOverride: String = "",
    val language: String = "es",
)

/**
 * Strict, deterministic loader for the modular data/ tree matching
 * backend/internal/gamedata/loader/loader.go (ignoreUnknownKeys = false + SHA-256 verification + RFC 7396 overrides).
 */
class CatalogLoader(
    private val json: Json = StrictJson,
) {

    fun loadFromDirectory(rootDir: Path, options: CatalogLoadOptions = CatalogLoadOptions()): CatalogSnapshot =
        load(FileSystemDataSource(rootDir), options)

    fun load(source: DataSource, options: CatalogLoadOptions = CatalogLoadOptions()): CatalogSnapshot {
        // 1. manifest.json
        var manifest = Manifest()
        var version = ""
        if (source.exists("manifest.json")) {
            manifest = decodeFile(source, "manifest.json", Manifest.serializer())
            version = manifest.catalogVersion
            if (options.verifyChecksums) {
                verifyManifestChecksums(source, manifest)
            }
        } else if (options.verifyChecksums) {
            error("CatalogLoader: verifyChecksums requested but manifest.json does not exist")
        }
        if (options.versionOverride.isNotEmpty()) {
            version = options.versionOverride
        }

        // 2. Load modular domains
        val species = mutableMapOf<Int, SpeciesInfo>()
        val fusions = mutableMapOf<Int, List<Fusion>>()
        var pokedexOrders = PokedexOrders()
        loadSpecies(source, species, fusions) { pokedexOrders = it }

        val tutorMoves = mutableListOf<Int>()
        loadLearnsets(source, species, tutorMoves)

        val moves = mutableMapOf<Int, MoveInfo>()
        val moveEffects = mutableMapOf<Int, BattleMoveEffect>()
        loadMoves(source, moves, moveEffects)

        val abilities = loadIntMapDir(source, "abilities", AbilityInfo.serializer())
        val natures = loadIntMapDir(source, "natures", NatureInfo.serializer())
        val types = loadIntMapDir(source, "types", TypeInfo.serializer())

        val items = mutableMapOf<Int, ItemInfo>()
        val itemEffects = mutableMapOf<String, List<Int>>()
        val holdEffects = mutableMapOf<Int, HoldEffectInfo>()
        val berries = mutableMapOf<Int, BerryInfo>()
        val apricornTrees = mutableMapOf<Int, ApricornTree>()
        loadItems(source, items, itemEffects, holdEffects, berries, apricornTrees)

        val trainers = mutableMapOf<Int, MutableMap<Int, Trainer>>()
        val battlePartners = mutableMapOf<Int, MutableMap<Int, Trainer>>()
        val trainerClasses = mutableMapOf<Int, TrainerClass>()
        val poolRules = mutableMapOf<Int, PoolRules>()
        loadTrainers(source, trainers, battlePartners, trainerClasses, poolRules)

        val wildEncounters = mutableListOf<WildPokemonHeader>()
        for (path in source.listJsonFiles("wild_encounters", recursive = true)) {
            wildEncounters += decodeFile(source, path, ListSerializer(WildPokemonHeader.serializer()))
        }

        val healLocations = mutableListOf<HealLocation>()
        if (source.exists("heal_locations.json")) {
            healLocations += decodeFile(source, "heal_locations.json", ListSerializer(HealLocation.serializer()))
        }
        for (path in source.listJsonFiles("heal_locations", recursive = false)) {
            healLocations += decodeFile(source, path, ListSerializer(HealLocation.serializer()))
        }

        val decorations = loadIntMapDir(source, "decorations", Decoration.serializer())
        val battleEnvironments = loadIntMapDir(source, "battle_environments", BattleEnvironmentInfo.serializer())

        val contestEffects = mutableMapOf<Int, ContestEffectInfo>()
        val contestOpponents = mutableListOf<ContestOpponent>()
        val defaultContestWinners = mutableListOf<ContestWinnerDefault>()
        if (source.exists("contest/effects.json")) {
            contestEffects += decodeFile(
                source,
                "contest/effects.json",
                MapSerializer(Int.serializer(), ContestEffectInfo.serializer()),
            )
        }
        if (source.exists("contest/opponents.json")) {
            contestOpponents += decodeFile(
                source,
                "contest/opponents.json",
                ListSerializer(ContestOpponent.serializer()),
            )
        }
        if (source.exists("contest/default_winners.json")) {
            defaultContestWinners += decodeFile(
                source,
                "contest/default_winners.json",
                ListSerializer(ContestWinnerDefault.serializer()),
            )
        }

        val frontierMons = mutableMapOf<Int, TrainerMon>()
        val frontierTrainers = mutableMapOf<Int, BattleFrontierTrainer>()
        var apprentices = emptyList<ApprenticeTrainer>()
        var battleTents = BattleTentCatalog()
        var pyramidWildMons = PyramidWildCatalog()
        var trainerHill = emptyList<TrainerHillModeData>()
        var frontierExchangeCorner = FrontierExchangeCornerCatalog()
        if (source.exists("frontier/mons.json")) {
            frontierMons += decodeFile(source, "frontier/mons.json", MapSerializer(Int.serializer(), TrainerMon.serializer()))
        }
        if (source.exists("frontier/trainers.json")) {
            frontierTrainers += decodeFile(
                source,
                "frontier/trainers.json",
                MapSerializer(Int.serializer(), BattleFrontierTrainer.serializer()),
            )
        }
        if (source.exists("frontier/apprentices.json")) {
            apprentices = decodeFile(source, "frontier/apprentices.json", ListSerializer(ApprenticeTrainer.serializer()))
        }
        if (source.exists("frontier/battle_tents.json")) {
            battleTents = decodeFile(source, "frontier/battle_tents.json", BattleTentCatalog.serializer())
        }
        if (source.exists("frontier/pyramid_wild_mons.json")) {
            pyramidWildMons = decodeFile(source, "frontier/pyramid_wild_mons.json", PyramidWildCatalog.serializer())
        }
        if (source.exists("frontier/trainer_hill.json")) {
            trainerHill = decodeFile(source, "frontier/trainer_hill.json", ListSerializer(TrainerHillModeData.serializer()))
        }
        if (source.exists("frontier/exchange_corner.json")) {
            frontierExchangeCorner = decodeFile(
                source,
                "frontier/exchange_corner.json",
                FrontierExchangeCornerCatalog.serializer(),
            )
        }

        val followerMessages = mutableMapOf<String, FollowerMessagePool>()
        for (path in source.listJsonFiles("follower_messages", recursive = false)) {
            followerMessages += decodeFile(
                source,
                path,
                MapSerializer(String.serializer(), FollowerMessagePool.serializer()),
            )
        }

        val maps = mutableMapOf<Int, MapHeader>()
        val mapsById = mutableMapOf<String, Int>()
        val mapLayouts = mutableMapOf<Int, MapLayout>()
        val tilesets = mutableMapOf<String, Tileset>()
        var regionMap = RegionMapData()
        val multichoiceLists = mutableMapOf<String, MultichoiceList>()
        if (source.exists("world/maps.json")) {
            for (mh in decodeFile(source, "world/maps.json", ListSerializer(MapHeader.serializer()))) {
                maps[mh.mapId] = mh
                if (mh.id.isNotEmpty()) {
                    mapsById[mh.id] = mh.mapId
                }
            }
        }
        if (source.exists("world/layouts.json")) {
            for (ml in decodeFile(source, "world/layouts.json", ListSerializer(MapLayout.serializer()))) {
                mapLayouts[ml.layoutId] = ml
            }
        }
        if (source.exists("world/tilesets.json")) {
            for (ts in decodeFile(source, "world/tilesets.json", ListSerializer(Tileset.serializer()))) {
                tilesets[ts.name] = ts
            }
        }
        if (source.exists("world/region_map.json")) {
            regionMap = decodeFile(source, "world/region_map.json", RegionMapData.serializer())
        }
        if (source.exists("world/multichoice.json")) {
            for (mc in decodeFile(source, "world/multichoice.json", ListSerializer(MultichoiceList.serializer()))) {
                multichoiceLists[mc.id] = mc
            }
        }

        var easyChatGroups = emptyList<EasyChatGroupData>()
        var lilycoveLady = LilycoveLadyData()
        var matchCallDirectory = emptyList<MatchCallDirectoryEntry>()
        var inGameTrades = InGameTradesCatalog()
        if (source.exists("social/easy_chat.json")) {
            easyChatGroups = decodeFile(source, "social/easy_chat.json", ListSerializer(EasyChatGroupData.serializer()))
        }
        if (source.exists("social/lilycove_lady.json")) {
            lilycoveLady = decodeFile(source, "social/lilycove_lady.json", LilycoveLadyData.serializer())
        }
        if (source.exists("social/match_call.json")) {
            matchCallDirectory = decodeFile(
                source,
                "social/match_call.json",
                ListSerializer(MatchCallDirectoryEntry.serializer()),
            )
        }
        if (source.exists("social/ingame_trades.json")) {
            inGameTrades = decodeFile(source, "social/ingame_trades.json", InGameTradesCatalog.serializer())
        }

        val scriptStringsBundle = if (source.exists("scripts/strings.json")) {
            decodeFile(source, "scripts/strings.json", ScriptStringsBundle.serializer())
        } else {
            ScriptStringsBundle()
        }

        val i18nEntries = mutableMapOf<String, String>()
        for (path in source.listJsonFiles("i18n/${options.language}", recursive = true)) {
            i18nEntries += decodeFile(source, path, MapSerializer(String.serializer(), String.serializer()))
        }

        // 3. Apply RFC 7396 overrides in deterministic version order
        val appliedOverrides = mutableListOf<CatalogOverride>()
        if (options.overrides.isNotEmpty()) {
            val sorted = options.overrides.filter { it.active }.sortedBy { it.version }
            for (ov in sorted) {
                applyOverride(
                    ov = ov,
                    species = species,
                    moves = moves,
                    abilities = abilities,
                    natures = natures,
                    types = types,
                    items = items,
                    berries = berries,
                    trainers = trainers,
                    trainerClasses = trainerClasses,
                    decorations = decorations,
                    battleEnvironments = battleEnvironments,
                    i18nEntries = i18nEntries,
                )
                appliedOverrides += ov
            }
        }

        // 4. Construct immutable snapshot and fail-fast validate
        val snapshot = CatalogSnapshot(
            version = version,
            manifest = manifest,
            species = species.toMap(),
            moves = moves.toMap(),
            moveEffects = moveEffects.toMap(),
            abilities = abilities.toMap(),
            natures = natures.toMap(),
            items = items.toMap(),
            itemEffects = itemEffects.toMap(),
            holdEffects = holdEffects.toMap(),
            berries = berries.toMap(),
            apricornTrees = apricornTrees.toMap(),
            types = types.toMap(),
            trainers = trainers.mapValues { it.value.toMap() },
            battlePartners = battlePartners.mapValues { it.value.toMap() },
            trainerClasses = trainerClasses.toMap(),
            wildEncounters = wildEncounters.toList(),
            healLocations = healLocations.toList(),
            decorations = decorations.toMap(),
            battleEnvironments = battleEnvironments.toMap(),
            poolRules = poolRules.toMap(),
            contestEffects = contestEffects.toMap(),
            contestOpponents = contestOpponents.toList(),
            defaultContestWinners = defaultContestWinners.toList(),
            frontierMons = frontierMons.toMap(),
            frontierTrainers = frontierTrainers.toMap(),
            apprentices = apprentices,
            battleTents = battleTents,
            pyramidWildMons = pyramidWildMons,
            trainerHill = trainerHill,
            frontierExchangeCorner = frontierExchangeCorner,
            fusions = fusions.toMap(),
            tutorMoves = tutorMoves.toList(),
            pokedexOrderAlphabetical = pokedexOrders.alphabetical,
            pokedexOrderWeight = pokedexOrders.weight,
            pokedexOrderHeight = pokedexOrders.height,
            followerMessages = followerMessages.toMap(),
            maps = maps.toMap(),
            mapsById = mapsById.toMap(),
            mapLayouts = mapLayouts.toMap(),
            tilesets = tilesets.toMap(),
            regionMap = regionMap,
            multichoiceLists = multichoiceLists.toMap(),
            easyChatGroups = easyChatGroups,
            lilycoveLady = lilycoveLady,
            matchCallDirectory = matchCallDirectory,
            inGameTrades = inGameTrades,
            strings = TextCatalog(i18nEntries),
            scriptStrings = scriptStringsBundle.strings,
            scriptStringLabels = scriptStringsBundle.labels,
            activeOverrides = appliedOverrides.toList(),
        )

        val violations = snapshot.validate()
        if (violations.isNotEmpty()) {
            throw CatalogValidationException(violations)
        }
        return snapshot
    }

    private fun verifyManifestChecksums(source: DataSource, manifest: Manifest) {
        for (relPath in manifest.files.keys.sorted()) {
            val expected = manifest.files.getValue(relPath).trim().lowercase()
            require(source.exists(relPath)) {
                "CatalogLoader: manifest references missing file '$relPath'"
            }
            val actual = sha256Hex(source.readBytes(relPath))
            if (actual != expected) {
                error("CatalogLoader: checksum mismatch for '$relPath': expected $expected, got $actual")
            }
        }
    }

    private fun loadSpecies(
        source: DataSource,
        species: MutableMap<Int, SpeciesInfo>,
        fusions: MutableMap<Int, List<Fusion>>,
        onOrders: (PokedexOrders) -> Unit,
    ) {
        val formChangeFiles = mutableListOf<String>()
        val fusionFiles = mutableListOf<String>()
        val orderFiles = mutableListOf<String>()

        for (path in source.listJsonFiles("species", recursive = false)) {
            when (path.substringAfterLast('/')) {
                "form_changes.json" -> formChangeFiles += path
                "fusions.json" -> fusionFiles += path
                "pokedex_orders.json" -> orderFiles += path
                else -> {
                    species += decodeFile(source, path, MapSerializer(Int.serializer(), SpeciesInfo.serializer()))
                }
            }
        }

        for (path in formChangeFiles) {
            val fcMap = decodeFile(source, path, MapSerializer(Int.serializer(), ListSerializer(FormChange.serializer())))
            for ((id, fcs) in fcMap) {
                val existing = species[id] ?: error("CatalogLoader: '$path' references unknown species $id")
                species[id] = existing.copy(formChangeTable = fcs)
            }
        }

        for (path in fusionFiles) {
            fusions += decodeFile(source, path, MapSerializer(Int.serializer(), ListSerializer(Fusion.serializer())))
        }

        for (path in orderFiles) {
            onOrders(decodeFile(source, path, PokedexOrders.serializer()))
        }
    }

    private fun loadLearnsets(
        source: DataSource,
        species: MutableMap<Int, SpeciesInfo>,
        tutorMoves: MutableList<Int>,
    ) {
        for (path in source.listJsonFiles("learnsets/level_up", recursive = false)) {
            val chunk = decodeFile(source, path, MapSerializer(Int.serializer(), ListSerializer(LevelUpMove.serializer())))
            for ((id, moves) in chunk) {
                val existing = species[id] ?: error("CatalogLoader: '$path' references unknown species $id")
                species[id] = existing.copy(levelUpLearnset = moves)
            }
        }
        if (source.exists("learnsets/egg_moves.json")) {
            val eggMap = decodeFile(
                source,
                "learnsets/egg_moves.json",
                MapSerializer(Int.serializer(), ListSerializer(Int.serializer())),
            )
            for ((id, moves) in eggMap) {
                val existing = species[id] ?: error("CatalogLoader: egg_moves.json references unknown species $id")
                species[id] = existing.copy(eggMoveLearnset = moves)
            }
        }
        if (source.exists("learnsets/teachable_learnsets.json")) {
            val teachMap = decodeFile(
                source,
                "learnsets/teachable_learnsets.json",
                MapSerializer(Int.serializer(), ListSerializer(Int.serializer())),
            )
            for ((id, moves) in teachMap) {
                val existing = species[id] ?: error("CatalogLoader: teachable_learnsets.json references unknown species $id")
                species[id] = existing.copy(teachableLearnset = moves)
            }
        }
        if (source.exists("learnsets/tutor_moves.json")) {
            tutorMoves += decodeFile(source, "learnsets/tutor_moves.json", ListSerializer(Int.serializer()))
        }
    }

    private fun loadMoves(
        source: DataSource,
        moves: MutableMap<Int, MoveInfo>,
        moveEffects: MutableMap<Int, BattleMoveEffect>,
    ) {
        for (path in source.listJsonFiles("moves", recursive = false)) {
            if (path.substringAfterLast('/') == "move_effects.json") {
                moveEffects += decodeFile(source, path, MapSerializer(Int.serializer(), BattleMoveEffect.serializer()))
            } else {
                moves += decodeFile(source, path, MapSerializer(Int.serializer(), MoveInfo.serializer()))
            }
        }
    }

    private fun loadItems(
        source: DataSource,
        items: MutableMap<Int, ItemInfo>,
        itemEffects: MutableMap<String, List<Int>>,
        holdEffects: MutableMap<Int, HoldEffectInfo>,
        berries: MutableMap<Int, BerryInfo>,
        apricornTrees: MutableMap<Int, ApricornTree>,
    ) {
        for (path in source.listJsonFiles("items", recursive = false)) {
            when (path.substringAfterLast('/')) {
                "berries.json" -> {
                    berries += decodeFile(source, path, MapSerializer(Int.serializer(), BerryInfo.serializer()))
                }
                "hold_effects.json" -> {
                    holdEffects += decodeFile(source, path, MapSerializer(Int.serializer(), HoldEffectInfo.serializer()))
                }
                "apricorn_trees.json" -> {
                    apricornTrees += decodeFile(source, path, MapSerializer(Int.serializer(), ApricornTree.serializer()))
                }
                "item_effects.json" -> {
                    val raw = decodeFile(source, path, MapSerializer(String.serializer(), ListSerializer(Int.serializer())))
                    for ((name, values) in raw) {
                        values.forEachIndexed { idx, v ->
                            require(v in 0..255) {
                                "CatalogLoader: '$path' effect '$name'[$idx] = $v exceeds uint8 range"
                            }
                        }
                        itemEffects[name] = values
                    }
                }
                else -> {
                    items += decodeFile(source, path, MapSerializer(Int.serializer(), ItemInfo.serializer()))
                }
            }
        }
    }

    private fun loadTrainers(
        source: DataSource,
        trainers: MutableMap<Int, MutableMap<Int, Trainer>>,
        battlePartners: MutableMap<Int, MutableMap<Int, Trainer>>,
        trainerClasses: MutableMap<Int, TrainerClass>,
        poolRules: MutableMap<Int, PoolRules>,
    ) {
        val nestedTrainerSerializer = MapSerializer(
            Int.serializer(),
            MapSerializer(Int.serializer(), Trainer.serializer()),
        )
        for (path in source.listJsonFiles("trainers", recursive = true)) {
            when (path.substringAfterLast('/')) {
                "trainer_classes.json" -> {
                    trainerClasses += decodeFile(source, path, MapSerializer(Int.serializer(), TrainerClass.serializer()))
                }
                "battle_partners.json" -> {
                    val parsed = decodeFile(source, path, nestedTrainerSerializer)
                    for ((diff, byId) in parsed) {
                        battlePartners.getOrPut(diff) { mutableMapOf() }.putAll(byId)
                    }
                }
                "pool_rules.json" -> {
                    poolRules += decodeFile(source, path, MapSerializer(Int.serializer(), PoolRules.serializer()))
                }
                else -> {
                    val parsed = decodeFile(source, path, nestedTrainerSerializer)
                    for ((diff, byId) in parsed) {
                        trainers.getOrPut(diff) { mutableMapOf() }.putAll(byId)
                    }
                }
            }
        }
    }

    private fun <T> loadIntMapDir(
        source: DataSource,
        dir: String,
        valueSerializer: KSerializer<T>,
    ): MutableMap<Int, T> {
        val result = mutableMapOf<Int, T>()
        val serializer = MapSerializer(Int.serializer(), valueSerializer)
        for (path in source.listJsonFiles(dir, recursive = false)) {
            result += decodeFile(source, path, serializer)
        }
        return result
    }

    private fun <T> decodeFile(source: DataSource, relativePath: String, serializer: KSerializer<T>): T {
        val text = source.readBytes(relativePath).toString(StandardCharsets.UTF_8)
        return try {
            json.decodeFromString(serializer, text)
        } catch (e: Exception) {
            throw IllegalStateException("CatalogLoader: failed to decode '$relativePath': ${e.message}", e)
        }
    }

    private fun <T> patchEntity(existing: T, patch: JsonElement, serializer: KSerializer<T>): T {
        val baseElement = json.encodeToJsonElement(serializer, existing)
        val mergedElement = JsonMergePatch.apply(baseElement, patch)
        return json.decodeFromJsonElement(serializer, mergedElement)
    }

    @Suppress("LongParameterList")
    private fun applyOverride(
        ov: CatalogOverride,
        species: MutableMap<Int, SpeciesInfo>,
        moves: MutableMap<Int, MoveInfo>,
        abilities: MutableMap<Int, AbilityInfo>,
        natures: MutableMap<Int, NatureInfo>,
        types: MutableMap<Int, TypeInfo>,
        items: MutableMap<Int, ItemInfo>,
        berries: MutableMap<Int, BerryInfo>,
        trainers: MutableMap<Int, MutableMap<Int, Trainer>>,
        trainerClasses: MutableMap<Int, TrainerClass>,
        decorations: MutableMap<Int, Decoration>,
        battleEnvironments: MutableMap<Int, BattleEnvironmentInfo>,
        i18nEntries: MutableMap<String, String>,
    ) {
        when (ov.entityType) {
            "species" -> {
                val id = ov.entityId.toInt()
                species[id] = patchEntity(species[id] ?: SpeciesInfo(), ov.patchJson, SpeciesInfo.serializer())
            }
            "move" -> {
                val id = ov.entityId.toInt()
                moves[id] = patchEntity(moves[id] ?: MoveInfo(), ov.patchJson, MoveInfo.serializer())
            }
            "ability" -> {
                val id = ov.entityId.toInt()
                abilities[id] = patchEntity(abilities[id] ?: AbilityInfo(), ov.patchJson, AbilityInfo.serializer())
            }
            "nature" -> {
                val id = ov.entityId.toInt()
                natures[id] = patchEntity(natures[id] ?: NatureInfo(), ov.patchJson, NatureInfo.serializer())
            }
            "type" -> {
                val id = ov.entityId.toInt()
                types[id] = patchEntity(types[id] ?: TypeInfo(), ov.patchJson, TypeInfo.serializer())
            }
            "item" -> {
                val id = ov.entityId.toInt()
                items[id] = patchEntity(items[id] ?: ItemInfo(), ov.patchJson, ItemInfo.serializer())
            }
            "berry" -> {
                val id = ov.entityId.toInt()
                berries[id] = patchEntity(berries[id] ?: BerryInfo(), ov.patchJson, BerryInfo.serializer())
            }
            "trainer" -> {
                val parts = ov.entityId.split(":", limit = 2)
                val diff = if (parts.size == 2) parts[0].toInt() else DifficultyLevel.NORMAL.id
                val id = if (parts.size == 2) parts[1].toInt() else ov.entityId.toInt()
                val byId = trainers.getOrPut(diff) { mutableMapOf() }
                byId[id] = patchEntity(byId[id] ?: Trainer(), ov.patchJson, Trainer.serializer())
            }
            "trainer_class" -> {
                val id = ov.entityId.toInt()
                trainerClasses[id] = patchEntity(trainerClasses[id] ?: TrainerClass(), ov.patchJson, TrainerClass.serializer())
            }
            "decoration" -> {
                val id = ov.entityId.toInt()
                decorations[id] = patchEntity(decorations[id] ?: Decoration(), ov.patchJson, Decoration.serializer())
            }
            "battle_environment" -> {
                val id = ov.entityId.toInt()
                battleEnvironments[id] = patchEntity(
                    battleEnvironments[id] ?: BattleEnvironmentInfo(),
                    ov.patchJson,
                    BattleEnvironmentInfo.serializer(),
                )
            }
            "i18n" -> {
                if (ov.patchJson is JsonNull) {
                    i18nEntries.remove(ov.entityId)
                } else {
                    i18nEntries[ov.entityId] = json.decodeFromJsonElement(String.serializer(), ov.patchJson)
                }
            }
            else -> error("CatalogLoader: unsupported override entity_type '${ov.entityType}'")
        }
    }

    companion object {
        val StrictJson: Json = Json {
            ignoreUnknownKeys = false
            coerceInputValues = true
            encodeDefaults = true
        }

        fun sha256Hex(bytes: ByteArray): String {
            val digest = MessageDigest.getInstance("SHA-256").digest(bytes)
            val chars = CharArray(digest.size * 2)
            val hex = "0123456789abcdef"
            for (i in digest.indices) {
                val v = digest[i].toInt() and 0xFF
                chars[i * 2] = hex[v ushr 4]
                chars[i * 2 + 1] = hex[v and 0x0F]
            }
            return String(chars)
        }
    }
}
