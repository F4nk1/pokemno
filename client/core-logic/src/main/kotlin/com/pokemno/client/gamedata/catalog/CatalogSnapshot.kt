package com.pokemno.client.gamedata.catalog

import com.pokemno.client.constants.GameConstants
import com.pokemno.client.constants.MoveTarget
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
import com.pokemno.client.gamedata.model.FrontierExchangeCornerCatalog
import com.pokemno.client.gamedata.model.Fusion
import com.pokemno.client.gamedata.model.HealLocation
import com.pokemno.client.gamedata.model.HoldEffectInfo
import com.pokemno.client.gamedata.model.InGameTradesCatalog
import com.pokemno.client.gamedata.model.ItemInfo
import com.pokemno.client.gamedata.model.LilycoveLadyData
import com.pokemno.client.gamedata.model.Manifest
import com.pokemno.client.gamedata.model.MapHeader
import com.pokemno.client.gamedata.model.MapLayout
import com.pokemno.client.gamedata.model.MatchCallDirectoryEntry
import com.pokemno.client.gamedata.model.MoveInfo
import com.pokemno.client.gamedata.model.MultichoiceList
import com.pokemno.client.gamedata.model.NatureInfo
import com.pokemno.client.gamedata.model.PoolRules
import com.pokemno.client.gamedata.model.PyramidWildCatalog
import com.pokemno.client.gamedata.model.RegionMapData
import com.pokemno.client.gamedata.model.SpeciesInfo
import com.pokemno.client.gamedata.model.Tileset
import com.pokemno.client.gamedata.model.Trainer
import com.pokemno.client.gamedata.model.TrainerClass
import com.pokemno.client.gamedata.model.TrainerHillModeData
import com.pokemno.client.gamedata.model.TrainerMon
import com.pokemno.client.gamedata.model.TypeInfo
import com.pokemno.client.gamedata.model.WildPokemonHeader
import com.pokemno.client.gamedata.model.WildPokemonInfo
import com.pokemno.client.i18n.TextCatalog
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow

/**
 * Immutable client-side mirror of backend/internal/gamedata/catalog.CatalogSnapshot.
 */
data class CatalogSnapshot(
    val version: String = "",
    val manifest: Manifest = Manifest(),
    val species: Map<Int, SpeciesInfo> = emptyMap(),
    val moves: Map<Int, MoveInfo> = emptyMap(),
    val moveEffects: Map<Int, BattleMoveEffect> = emptyMap(),
    val abilities: Map<Int, AbilityInfo> = emptyMap(),
    val natures: Map<Int, NatureInfo> = emptyMap(),
    val items: Map<Int, ItemInfo> = emptyMap(),
    val itemEffects: Map<String, List<Int>> = emptyMap(),
    val holdEffects: Map<Int, HoldEffectInfo> = emptyMap(),
    val berries: Map<Int, BerryInfo> = emptyMap(),
    val apricornTrees: Map<Int, ApricornTree> = emptyMap(),
    val types: Map<Int, TypeInfo> = emptyMap(),
    val trainers: Map<Int, Map<Int, Trainer>> = emptyMap(),
    val battlePartners: Map<Int, Map<Int, Trainer>> = emptyMap(),
    val trainerClasses: Map<Int, TrainerClass> = emptyMap(),
    val wildEncounters: List<WildPokemonHeader> = emptyList(),
    val healLocations: List<HealLocation> = emptyList(),
    val decorations: Map<Int, Decoration> = emptyMap(),
    val battleEnvironments: Map<Int, BattleEnvironmentInfo> = emptyMap(),
    val poolRules: Map<Int, PoolRules> = emptyMap(),
    val contestEffects: Map<Int, ContestEffectInfo> = emptyMap(),
    val contestOpponents: List<ContestOpponent> = emptyList(),
    val defaultContestWinners: List<ContestWinnerDefault> = emptyList(),
    val frontierMons: Map<Int, TrainerMon> = emptyMap(),
    val frontierTrainers: Map<Int, BattleFrontierTrainer> = emptyMap(),
    val apprentices: List<ApprenticeTrainer> = emptyList(),
    val battleTents: BattleTentCatalog = BattleTentCatalog(),
    val pyramidWildMons: PyramidWildCatalog = PyramidWildCatalog(),
    val trainerHill: List<TrainerHillModeData> = emptyList(),
    val frontierExchangeCorner: FrontierExchangeCornerCatalog = FrontierExchangeCornerCatalog(),
    val fusions: Map<Int, List<Fusion>> = emptyMap(),
    val tutorMoves: List<Int> = emptyList(),
    val pokedexOrderAlphabetical: List<Int> = emptyList(),
    val pokedexOrderWeight: List<Int> = emptyList(),
    val pokedexOrderHeight: List<Int> = emptyList(),
    val followerMessages: Map<String, FollowerMessagePool> = emptyMap(),
    val maps: Map<Int, MapHeader> = emptyMap(),
    val mapsById: Map<String, Int> = emptyMap(),
    val mapLayouts: Map<Int, MapLayout> = emptyMap(),
    val tilesets: Map<String, Tileset> = emptyMap(),
    val regionMap: RegionMapData = RegionMapData(),
    val multichoiceLists: Map<String, MultichoiceList> = emptyMap(),
    val easyChatGroups: List<EasyChatGroupData> = emptyList(),
    val lilycoveLady: LilycoveLadyData = LilycoveLadyData(),
    val matchCallDirectory: List<MatchCallDirectoryEntry> = emptyList(),
    val inGameTrades: InGameTradesCatalog = InGameTradesCatalog(),
    val strings: TextCatalog = TextCatalog.EMPTY,
    val scriptStrings: List<String> = emptyList(),
    val scriptStringLabels: Map<String, Int> = emptyMap(),
    val activeOverrides: List<CatalogOverride> = emptyList(),
) {
    /**
     * Fail-fast cross-reference validation mirroring backend/internal/gamedata/catalog/snapshot.go Validate().
     * Returns an empty list when all invariants hold.
     */
    fun validate(): List<String> {
        val errors = mutableListOf<String>()

        val hasSpecies = species.isNotEmpty()
        val hasMoves = moves.isNotEmpty()
        val hasMoveEffects = moveEffects.isNotEmpty()
        val hasAbilities = abilities.isNotEmpty()
        val hasItems = items.isNotEmpty()
        val hasTrainerClasses = trainerClasses.isNotEmpty()

        // 1. Species cross-references
        for ((speciesId, sp) in species) {
            if (hasMoves) {
                sp.levelUpLearnset.forEachIndexed { idx, lum ->
                    if (lum.move != GameConstants.MOVE_NONE && lum.move !in moves) {
                        errors += "species $speciesId: level_up_learnset[$idx] references unknown move ${lum.move}"
                    }
                }
                sp.teachableLearnset.forEachIndexed { idx, moveId ->
                    if (moveId != GameConstants.MOVE_NONE && moveId !in moves) {
                        errors += "species $speciesId: teachable_learnset[$idx] references unknown move $moveId"
                    }
                }
                sp.eggMoveLearnset.forEachIndexed { idx, moveId ->
                    if (moveId != GameConstants.MOVE_NONE && moveId !in moves) {
                        errors += "species $speciesId: egg_move_learnset[$idx] references unknown move $moveId"
                    }
                }
            }
            sp.evolutions.forEachIndexed { idx, evo ->
                if (evo.targetSpecies != GameConstants.SPECIES_NONE && evo.targetSpecies !in species) {
                    errors += "species $speciesId: evolutions[$idx] references unknown target_species ${evo.targetSpecies}"
                }
            }
            sp.formSpeciesIds.forEachIndexed { idx, formId ->
                if (formId != GameConstants.SPECIES_NONE && formId !in species) {
                    errors += "species $speciesId: form_species_ids[$idx] references unknown species $formId"
                }
            }
            sp.formChangeTable.forEachIndexed { idx, fc ->
                if (fc.targetSpecies != GameConstants.SPECIES_NONE && fc.targetSpecies !in species) {
                    errors += "species $speciesId: form_change_table[$idx] references unknown target_species ${fc.targetSpecies}"
                }
            }
            if (hasAbilities) {
                sp.abilities.forEachIndexed { slot, abId ->
                    if (abId != GameConstants.ABILITY_NONE && abId !in abilities) {
                        errors += "species $speciesId: abilities[$slot] references unknown ability $abId"
                    }
                }
            }
            if (hasItems) {
                if (sp.itemCommon != GameConstants.ITEM_NONE && sp.itemCommon !in items) {
                    errors += "species $speciesId: item_common references unknown item ${sp.itemCommon}"
                }
                if (sp.itemRare != GameConstants.ITEM_NONE && sp.itemRare !in items) {
                    errors += "species $speciesId: item_rare references unknown item ${sp.itemRare}"
                }
            }
        }

        // 1b. ItemInfo.effect -> itemEffects
        if (hasItems && itemEffects.isNotEmpty()) {
            for ((itemId, item) in items) {
                if (item.effect.isNotEmpty() && item.effect !in itemEffects) {
                    errors += "item $itemId (${item.name}): references unknown item_effect '${item.effect}'"
                }
            }
        }

        // 2. Moves invariants
        for ((moveId, mv) in moves) {
            if (mv.target == MoveTarget.SMART.id && mv.strikeCount <= 1) {
                errors += "move $moveId (${mv.name}): TargetSmart requires strike_count > 1 (got ${mv.strikeCount})"
            }
            if (hasMoveEffects && mv.effect !in moveEffects) {
                errors += "move $moveId (${mv.name}): references unknown battle_move_effect ${mv.effect}"
            }
            if (mv.contestComboMoves.size > GameConstants.MAX_COMBO_MOVES) {
                errors += "move $moveId (${mv.name}): contest_combo_moves length ${mv.contestComboMoves.size} exceeds ${GameConstants.MAX_COMBO_MOVES}"
            }
        }

        // 3. Trainers & Battle Partners
        fun validateTrainer(scope: String, tr: Trainer) {
            if (hasTrainerClasses && tr.trainerClass !in trainerClasses) {
                errors += "$scope: references unknown trainer_class ${tr.trainerClass}"
            }
            if (hasItems) {
                tr.items.forEachIndexed { idx, itemId ->
                    if (itemId != GameConstants.ITEM_NONE && itemId !in items) {
                        errors += "$scope: items[$idx] references unknown item $itemId"
                    }
                }
            }
            tr.party.forEachIndexed { idx, mon ->
                if (hasSpecies && mon.species != GameConstants.SPECIES_NONE && mon.species !in species) {
                    errors += "$scope: party[$idx] references unknown species ${mon.species}"
                }
                if (hasItems && mon.heldItem != GameConstants.ITEM_NONE && mon.heldItem !in items) {
                    errors += "$scope: party[$idx] references unknown held_item ${mon.heldItem}"
                }
                if (hasAbilities && mon.ability != GameConstants.ABILITY_NONE && mon.ability !in abilities) {
                    errors += "$scope: party[$idx] references unknown ability ${mon.ability}"
                }
                if (hasMoves) {
                    mon.moves.forEachIndexed { mi, mvId ->
                        if (mvId != GameConstants.MOVE_NONE && mvId !in moves) {
                            errors += "$scope: party[$idx].moves[$mi] references unknown move $mvId"
                        }
                    }
                }
            }
        }

        for ((diff, byId) in trainers) {
            for ((id, tr) in byId) {
                validateTrainer("trainer[diff=$diff,id=$id]", tr)
            }
        }
        for ((diff, byId) in battlePartners) {
            for ((id, tr) in byId) {
                validateTrainer("partner[diff=$diff,id=$id]", tr)
            }
        }

        // 4. Wild Encounters
        fun validateWild(headerIdx: Int, tod: Int, area: String, info: WildPokemonInfo?) {
            if (info == null) return
            info.wildPokemon.forEachIndexed { idx, wp ->
                if (wp.minLevel > wp.maxLevel) {
                    errors += "wild_encounters[$headerIdx].tod[$tod].$area[$idx]: min_level (${wp.minLevel}) > max_level (${wp.maxLevel})"
                }
                if (hasSpecies && wp.species != GameConstants.SPECIES_NONE && wp.species !in species) {
                    errors += "wild_encounters[$headerIdx].tod[$tod].$area[$idx]: references unknown species ${wp.species}"
                }
            }
        }

        wildEncounters.forEachIndexed { hIdx, hdr ->
            hdr.encounterTypes.forEachIndexed { tod, et ->
                validateWild(hIdx, tod, "land", et.landMonsInfo)
                validateWild(hIdx, tod, "water", et.waterMonsInfo)
                validateWild(hIdx, tod, "rock_smash", et.rockSmashMonsInfo)
                validateWild(hIdx, tod, "fishing", et.fishingMonsInfo)
                validateWild(hIdx, tod, "headbutt", et.headbuttMonsInfo)
                validateWild(hIdx, tod, "hidden", et.hiddenMonsInfo)
            }
        }

        // 5. Fusions
        for ((spId, fusionList) in fusions) {
            if (hasSpecies && spId != GameConstants.SPECIES_NONE && spId !in species) {
                errors += "fusions[$spId]: key references unknown species"
            }
            fusionList.forEachIndexed { idx, f ->
                if (hasSpecies) {
                    if (f.targetSpecies1 != GameConstants.SPECIES_NONE && f.targetSpecies1 !in species) {
                        errors += "fusions[$spId][$idx]: unknown target_species_1 ${f.targetSpecies1}"
                    }
                    if (f.targetSpecies2 != GameConstants.SPECIES_NONE && f.targetSpecies2 !in species) {
                        errors += "fusions[$spId][$idx]: unknown target_species_2 ${f.targetSpecies2}"
                    }
                    if (f.fusingIntoMon != GameConstants.SPECIES_NONE && f.fusingIntoMon !in species) {
                        errors += "fusions[$spId][$idx]: unknown fusing_into_mon ${f.fusingIntoMon}"
                    }
                }
                if (hasItems && f.itemId != GameConstants.ITEM_NONE && f.itemId !in items) {
                    errors += "fusions[$spId][$idx]: unknown item_id ${f.itemId}"
                }
                if (hasMoves && f.fusionMove != GameConstants.MOVE_NONE && f.fusionMove !in moves) {
                    errors += "fusions[$spId][$idx]: unknown fusion_move ${f.fusionMove}"
                }
            }
        }

        // 6. World references (Maps -> Layouts -> Tilesets)
        if (mapLayouts.isNotEmpty()) {
            for ((mapId, mh) in maps) {
                if (mh.layoutId != GameConstants.LAYOUT_NONE && mh.layoutId !in mapLayouts) {
                    errors += "map ${mh.id} ($mapId): references unknown layout_id ${mh.layoutId}"
                }
            }
        }
        if (tilesets.isNotEmpty()) {
            for ((layoutId, ml) in mapLayouts) {
                if (ml.primaryTileset.isNotEmpty() && ml.primaryTileset !in tilesets) {
                    errors += "layout ${ml.id} ($layoutId): references unknown primary_tileset '${ml.primaryTileset}'"
                }
                if (ml.secondaryTileset.isNotEmpty() && ml.secondaryTileset !in tilesets) {
                    errors += "layout ${ml.id} ($layoutId): references unknown secondary_tileset '${ml.secondaryTileset}'"
                }
            }
        }

        // 7. Tutor moves
        if (hasMoves) {
            tutorMoves.forEachIndexed { idx, mvId ->
                if (mvId != GameConstants.MOVE_NONE && mvId != GameConstants.MOVE_UNAVAILABLE && mvId !in moves) {
                    errors += "tutor_moves[$idx]: unknown move $mvId"
                }
            }
        }

        // 8. In-game trades & default contest winners
        inGameTrades.trades.forEachIndexed { idx, tr ->
            if (hasSpecies && tr.species != GameConstants.SPECIES_NONE && tr.species !in species) {
                errors += "ingame_trades[$idx]: references unknown species ${tr.species}"
            }
            if (hasSpecies && tr.requestedSpecies != GameConstants.SPECIES_NONE && tr.requestedSpecies !in species) {
                errors += "ingame_trades[$idx]: references unknown requested_species ${tr.requestedSpecies}"
            }
            if (hasItems && tr.heldItem != GameConstants.ITEM_NONE && tr.heldItem !in items) {
                errors += "ingame_trades[$idx]: references unknown held_item ${tr.heldItem}"
            }
        }
        defaultContestWinners.forEachIndexed { idx, winner ->
            if (hasSpecies && winner.species != GameConstants.SPECIES_NONE && winner.species !in species) {
                errors += "default_contest_winners[$idx]: references unknown species ${winner.species}"
            }
        }

        return errors
    }
}

class CatalogValidationException(
    val violations: List<String>,
) : IllegalStateException(
    "Catalog validation failed (${violations.size} violation(s)):\n" + violations.joinToString("\n"),
)

/**
 * Atomic, reactive holder for the active CatalogSnapshot (supports live catalog_delta_sync swaps).
 */
class CatalogStore(initial: CatalogSnapshot) {
    init {
        val violations = initial.validate()
        if (violations.isNotEmpty()) {
            throw CatalogValidationException(violations)
        }
    }

    private val _snapshot = MutableStateFlow(initial)
    val snapshot: StateFlow<CatalogSnapshot> = _snapshot.asStateFlow()

    val current: CatalogSnapshot
        get() = _snapshot.value

    fun swap(next: CatalogSnapshot) {
        val violations = next.validate()
        if (violations.isNotEmpty()) {
            throw CatalogValidationException(violations)
        }
        _snapshot.value = next
    }
}
