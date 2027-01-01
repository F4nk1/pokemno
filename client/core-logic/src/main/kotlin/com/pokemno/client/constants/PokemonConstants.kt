package com.pokemno.client.constants

/**
 * Core PBH / backend constant values mirrored strictly from backend/internal/constants/.
 */
object GameConstants {
    const val SPECIES_NONE: Int = 0
    const val MOVE_NONE: Int = 0
    const val MOVE_UNAVAILABLE: Int = 0xFFFF
    const val ABILITY_NONE: Int = 0
    const val ITEM_NONE: Int = 0
    const val LAYOUT_NONE: Int = 0

    const val PARTY_SIZE: Int = 6
    const val MAX_MON_MOVES: Int = 4
    const val NUM_STATS: Int = 6
    const val NUM_ABILITY_SLOTS: Int = 3
    const val MAX_LEVEL: Int = 100
    const val MIN_LEVEL: Int = 1

    const val TIMES_OF_DAY_COUNT: Int = 4
    const val MAX_COMBO_MOVES: Int = 17
    const val MAX_TRAINER_ITEMS: Int = 4
    const val POOL_NUM_TAGS: Int = 8
    const val CONTEST_CATEGORIES_COUNT: Int = 5
    const val MAIL_WORDS_COUNT: Int = 9
    const val EASY_CHAT_BATTLE_WORDS_COUNT: Int = 6

    const val POKEMON_NAME_LENGTH: Int = 12
    const val PLAYER_NAME_LENGTH: Int = 7
    const val WINDOW_FRAME_COUNT: Int = 20

    const val SWAP_EXTRA_MOVES_KYUREM_WHITE: Int = 1
    const val SWAP_EXTRA_MOVES_KYUREM_BLACK: Int = 2
}

enum class PokemonType(val id: Int) {
    NONE(0),
    NORMAL(1),
    FIGHTING(2),
    FLYING(3),
    POISON(4),
    GROUND(5),
    ROCK(6),
    BUG(7),
    GHOST(8),
    STEEL(9),
    MYSTERY(10),
    FIRE(11),
    WATER(12),
    GRASS(13),
    ELECTRIC(14),
    PSYCHIC(15),
    ICE(16),
    DRAGON(17),
    DARK(18),
    FAIRY(19),
    STELLAR(20);

    companion object {
        private val byId = entries.associateBy { it.id }
        fun fromId(id: Int): PokemonType? = byId[id]
    }
}

enum class StatId(val id: Int) {
    HP(0),
    ATK(1),
    DEF(2),
    SPEED(3),
    SP_ATK(4),
    SP_DEF(5),
    ACC(6),
    EVASION(7);

    companion object {
        private val byId = entries.associateBy { it.id }
        fun fromId(id: Int): StatId? = byId[id]
    }
}

enum class NatureId(val id: Int) {
    HARDY(0),
    LONELY(1),
    BRAVE(2),
    ADAMANT(3),
    NAUGHTY(4),
    BOLD(5),
    DOCILE(6),
    RELAXED(7),
    IMPISH(8),
    LAX(9),
    TIMID(10),
    HASTY(11),
    SERIOUS(12),
    JOLLY(13),
    NAIVE(14),
    MODEST(15),
    MILD(16),
    QUIET(17),
    BASHFUL(18),
    RASH(19),
    CALM(20),
    GENTLE(21),
    SASSY(22),
    CAREFUL(23),
    QUIRKY(24);

    companion object {
        private val byId = entries.associateBy { it.id }
        fun fromId(id: Int): NatureId? = byId[id]
    }
}

enum class GrowthRate(val id: Int) {
    MEDIUM_FAST(0),
    ERRATIC(1),
    FLUCTUATING(2),
    MEDIUM_SLOW(3),
    FAST(4),
    SLOW(5);

    companion object {
        private val byId = entries.associateBy { it.id }
        fun fromId(id: Int): GrowthRate? = byId[id]
    }
}

enum class DamageCategory(val id: Int) {
    PHYSICAL(0),
    SPECIAL(1),
    STATUS(2);

    companion object {
        private val byId = entries.associateBy { it.id }
        fun fromId(id: Int): DamageCategory? = byId[id]
    }
}

enum class MoveTarget(val id: Int) {
    NONE(0),
    SELECTED(1),
    SMART(2),
    DEPENDS(3),
    OPPONENT(4),
    RANDOM(5),
    BOTH(6),
    USER(7),
    ALLY(8),
    USER_AND_ALLY(9),
    USER_OR_ALLY(10),
    FOES_AND_ALLY(11),
    FIELD(12),
    OPPONENTS_FIELD(13),
    ALL_BATTLERS(14);

    companion object {
        private val byId = entries.associateBy { it.id }
        fun fromId(id: Int): MoveTarget? = byId[id]
    }
}

enum class Pocket(val id: Int) {
    ITEMS(0),
    POKE_BALLS(1),
    TM_HM(2),
    BERRIES(3),
    KEY_ITEMS(4);

    companion object {
        private val byId = entries.associateBy { it.id }
        fun fromId(id: Int): Pocket? = byId[id]
    }
}

enum class Gender(val id: Int) {
    MALE(0),
    FEMALE(1);

    companion object {
        private val byId = entries.associateBy { it.id }
        fun fromId(id: Int): Gender? = byId[id]
    }
}

enum class DifficultyLevel(val id: Int) {
    EASY(0),
    NORMAL(1),
    HARD(2);

    companion object {
        private val byId = entries.associateBy { it.id }
        fun fromId(id: Int): DifficultyLevel? = byId[id]
    }
}

enum class TimeOfDay(val id: Int) {
    MORNING(0),
    DAY(1),
    EVENING(2),
    NIGHT(3);

    companion object {
        private val byId = entries.associateBy { it.id }
        fun fromId(id: Int): TimeOfDay? = byId[id]
    }
}

enum class Direction(val id: Int) {
    NONE(0),
    SOUTH(1),
    NORTH(2),
    WEST(3),
    EAST(4),
    SOUTHWEST(5),
    SOUTHEAST(6),
    NORTHWEST(7),
    NORTHEAST(8);

    companion object {
        private val byId = entries.associateBy { it.id }
        fun fromId(id: Int): Direction? = byId[id]
    }
}

/** PBH Ref: include/global.h (OPTIONS_TEXT_SPEED_*) */
enum class OptionsTextSpeed(val id: Int) {
    SLOW(0),
    MID(1),
    FAST(2),
    INSTANT(3);

    companion object {
        private val byId = entries.associateBy { it.id }
        fun fromId(id: Int): OptionsTextSpeed? = byId[id]
    }
}

/** PBH Ref: include/global.h (OPTIONS_SOUND_*) */
enum class OptionsSound(val id: Int) {
    MONO(0),
    STEREO(1);

    companion object {
        private val byId = entries.associateBy { it.id }
        fun fromId(id: Int): OptionsSound? = byId[id]
    }
}

/** PBH Ref: include/global.h (OPTIONS_BATTLE_STYLE_*) */
enum class OptionsBattleStyle(val id: Int) {
    SHIFT(0),
    SET(1);

    companion object {
        private val byId = entries.associateBy { it.id }
        fun fromId(id: Int): OptionsBattleStyle? = byId[id]
    }
}

/** PBH Ref: include/global.h (OPTIONS_BUTTON_MODE_*) */
enum class OptionsButtonMode(val id: Int) {
    NORMAL(0),
    LR(1),
    L_EQUALS_A(2);

    companion object {
        private val byId = entries.associateBy { it.id }
        fun fromId(id: Int): OptionsButtonMode? = byId[id]
    }
}
