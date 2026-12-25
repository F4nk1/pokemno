package com.pokemno.client.feature.world

import pokemno.v1.Pokemno

internal data class NpcVisualPose(
    val renderX: Float,
    val renderY: Float,
    val facing: String,
    val walkPhase: Int,
    val visible: Boolean = true,
)

/**
 * Deterministic NPC patrol, wandering, rotation, and walk-in-place evaluator.
 * Mirrors backend/internal/gamedata/npc_motion.go so NPC positions, facings, collisions,
 * interactions, and trainer sightlines stay synced between Go server and LibGDX client.
 */
internal object NpcMotion {
    private fun seedFor(id: String, x: Int, y: Int): Long {
        var h = 2166136261L
        for (i in id.indices) {
            h = h xor id[i].code.toLong()
            h = (h * 16777619L) and 0x7FFFFFFFL
        }
        h = (h + x.toLong() * 31L + y.toLong() * 17L) and 0x7FFFFFFFL
        return h
    }

    private fun stepDirection(fx: Int, fy: Int, tx: Int, ty: Int, fallback: String): String = when {
        tx > fx -> "right"
        tx < fx -> "left"
        ty > fy -> "down"
        ty < fy -> "up"
        else -> fallback.ifBlank { "down" }
    }

    private fun dirToString(dir: Pokemno.Direction): String = when (dir) {
        Pokemno.Direction.DIRECTION_UP -> "up"
        Pokemno.Direction.DIRECTION_LEFT -> "left"
        Pokemno.Direction.DIRECTION_RIGHT -> "right"
        else -> "down"
    }

    private fun rotateCw(f: String): String = when (f) {
        "down" -> "left"
        "left" -> "up"
        "up" -> "right"
        else -> "down"
    }

    private fun rotateCcw(f: String): String = when (f) {
        "down" -> "right"
        "right" -> "up"
        "up" -> "left"
        else -> "down"
    }

    private fun opposite(f: String): String = when (f) {
        "down" -> "up"
        "up" -> "down"
        "left" -> "right"
        else -> "left"
    }

    private fun stationaryFacing(mov: String, baseFacing: String, seed: Long, nowMs: Long, playerFacing: String): String {
        val fb = baseFacing.ifBlank { "down" }
        return when (mov) {
            "MOVEMENT_TYPE_ROTATE_CLOCKWISE" -> {
                val dirs = arrayOf("down", "left", "up", "right")
                dirs[(((nowMs / 800L) + seed) % 4L).toInt()]
            }
            "MOVEMENT_TYPE_ROTATE_COUNTERCLOCKWISE" -> {
                val dirs = arrayOf("down", "right", "up", "left")
                dirs[(((nowMs / 800L) + seed) % 4L).toInt()]
            }
            "MOVEMENT_TYPE_LOOK_AROUND",
            "MOVEMENT_TYPE_WANDER_AROUND",
            "MOVEMENT_TYPE_WANDER_UP_AND_DOWN",
            "MOVEMENT_TYPE_WANDER_LEFT_AND_RIGHT",
            -> {
                val period = 2200L + (seed % 19L) * 120L
                when (mov) {
                    "MOVEMENT_TYPE_WANDER_UP_AND_DOWN" ->
                        arrayOf("up", "down")[(((nowMs + seed * 137L) / period) % 2L).toInt()]
                    "MOVEMENT_TYPE_WANDER_LEFT_AND_RIGHT" ->
                        arrayOf("left", "right")[(((nowMs + seed * 137L) / period) % 2L).toInt()]
                    else -> {
                        val dirs = arrayOf("down", "left", "up", "right")
                        val step = (nowMs + seed * 137L) / period
                        dirs[((step * 3L + seed) % 4L).toInt()]
                    }
                }
            }
            "MOVEMENT_TYPE_FACE_DOWN_AND_UP" -> {
                val period = 2200L + (seed % 11L) * 140L
                arrayOf("down", "up")[(((nowMs + seed * 97L) / period) % 2L).toInt()]
            }
            "MOVEMENT_TYPE_FACE_LEFT_AND_RIGHT" -> {
                val period = 2200L + (seed % 11L) * 140L
                arrayOf("left", "right")[(((nowMs + seed * 97L) / period) % 2L).toInt()]
            }
            "MOVEMENT_TYPE_FACE_UP_AND_LEFT" -> {
                val period = 2200L + (seed % 11L) * 140L
                arrayOf("up", "left")[(((nowMs + seed * 97L) / period) % 2L).toInt()]
            }
            "MOVEMENT_TYPE_FACE_UP_AND_RIGHT" -> {
                val period = 2200L + (seed % 11L) * 140L
                arrayOf("up", "right")[(((nowMs + seed * 97L) / period) % 2L).toInt()]
            }
            "MOVEMENT_TYPE_FACE_DOWN_AND_LEFT" -> {
                val period = 2200L + (seed % 11L) * 140L
                arrayOf("down", "left")[(((nowMs + seed * 97L) / period) % 2L).toInt()]
            }
            "MOVEMENT_TYPE_FACE_DOWN_AND_RIGHT" -> {
                val period = 2200L + (seed % 11L) * 140L
                arrayOf("down", "right")[(((nowMs + seed * 97L) / period) % 2L).toInt()]
            }
            "MOVEMENT_TYPE_FACE_UP_LEFT_AND_RIGHT" -> {
                val period = 2000L + (seed % 11L) * 130L
                arrayOf("up", "left", "right")[(((nowMs + seed * 97L) / period) % 3L).toInt()]
            }
            "MOVEMENT_TYPE_FACE_DOWN_LEFT_AND_RIGHT" -> {
                val period = 2000L + (seed % 11L) * 130L
                arrayOf("down", "left", "right")[(((nowMs + seed * 97L) / period) % 3L).toInt()]
            }
            "MOVEMENT_TYPE_FACE_DOWN_UP_AND_RIGHT" -> {
                val period = 2000L + (seed % 11L) * 130L
                arrayOf("down", "up", "right")[(((nowMs + seed * 97L) / period) % 3L).toInt()]
            }
            "MOVEMENT_TYPE_COPY_PLAYER",
            "MOVEMENT_TYPE_COPY_PLAYER_IN_GRASS",
            -> playerFacing
            "MOVEMENT_TYPE_COPY_PLAYER_OPPOSITE",
            "MOVEMENT_TYPE_COPY_PLAYER_OPPOSITE_IN_GRASS",
            -> opposite(playerFacing)
            "MOVEMENT_TYPE_COPY_PLAYER_CLOCKWISE",
            "MOVEMENT_TYPE_COPY_PLAYER_CLOCKWISE_IN_GRASS",
            -> rotateCw(playerFacing)
            "MOVEMENT_TYPE_COPY_PLAYER_COUNTERCLOCKWISE",
            "MOVEMENT_TYPE_COPY_PLAYER_COUNTERCLOCKWISE_IN_GRASS",
            -> rotateCcw(playerFacing)
            else -> fb
        }
    }

    private fun inPlaceWalkPhase(mov: String, nowMs: Long): Int {
        val periodMs = when {
            mov.startsWith("MOVEMENT_TYPE_JOG_IN_PLACE_") || mov.startsWith("MOVEMENT_TYPE_RUN_IN_PLACE_") -> 133L
            mov.startsWith("MOVEMENT_TYPE_WALK_SLOWLY_IN_PLACE_") -> 380L
            mov.startsWith("MOVEMENT_TYPE_WALK_IN_PLACE_") -> 240L
            else -> return 0
        }
        return when (((nowMs / periodMs) % 4L).toInt()) {
            1 -> 1
            3 -> 2
            else -> 0
        }
    }

    fun evaluate(
        npc: NpcInfo,
        nowMs: Long,
        playerFacingDir: Pokemno.Direction,
        isTalking: Boolean,
        talkingFacing: String,
        talkingAnchorX: Float? = null,
        talkingAnchorY: Float? = null,
    ): NpcVisualPose {
        if (npc.movementType == "MOVEMENT_TYPE_INVISIBLE") {
            return NpcVisualPose(npc.x.toFloat(), npc.y.toFloat(), npc.facing, 0, visible = false)
        }
        val safeNow = nowMs.coerceAtLeast(0L)
        val playerFacing = dirToString(playerFacingDir)

        if (isTalking && talkingAnchorX != null && talkingAnchorY != null) {
            return NpcVisualPose(talkingAnchorX, talkingAnchorY, talkingFacing.ifBlank { npc.facing }, 0, visible = true)
        }

        if (npc.patrolPath.size >= 2) {
            val stepMs = npc.patrolStepMs.coerceAtLeast(80).toLong()
            val pauseMs = npc.patrolPauseMs.coerceAtLeast(0).toLong()
            val slotMs = stepMs + pauseMs
            val n = npc.patrolPath.size.toLong()
            val cycleMs = n * slotMs
            val t = ((safeNow + npc.patrolPhaseMs.toLong()) % cycleMs + cycleMs) % cycleMs
            val idx = (t / slotMs).toInt()
            val inSlot = t % slotMs
            val from = npc.patrolPath[idx]
            val to = npc.patrolPath[(idx + 1) % npc.patrolPath.size]
            val dir = stepDirection(from.x, from.y, to.x, to.y, npc.facing)

            if (isTalking) {
                val tx = if (inSlot < stepMs) to.x.toFloat() else to.x.toFloat()
                val ty = if (inSlot < stepMs) to.y.toFloat() else to.y.toFloat()
                return NpcVisualPose(tx, ty, talkingFacing.ifBlank { dir }, 0, visible = true)
            }

            if (inSlot < stepMs) {
                val prog = (inSlot.toFloat() / stepMs.toFloat()).coerceIn(0f, 1f)
                val rx = from.x + (to.x - from.x) * prog
                val ry = from.y + (to.y - from.y) * prog
                val phase = if (prog < 0.55f) 1 + (idx and 1) else 0
                return NpcVisualPose(rx, ry, dir, phase, visible = true)
            }

            var facing = dir
            if (npc.movementType.startsWith("MOVEMENT_TYPE_WANDER_") && pauseMs >= 1200L && inSlot >= stepMs + pauseMs / 2L) {
                val seed = seedFor(npc.id, npc.x, npc.y)
                facing = stationaryFacing(npc.movementType, dir, seed + idx.toLong(), safeNow, playerFacing)
            }
            return NpcVisualPose(to.x.toFloat(), to.y.toFloat(), facing, 0, visible = true)
        }

        if (isTalking) {
            return NpcVisualPose(npc.x.toFloat(), npc.y.toFloat(), talkingFacing.ifBlank { npc.facing }, 0, visible = true)
        }

        val seed = seedFor(npc.id, npc.x, npc.y)
        val facing = stationaryFacing(npc.movementType, npc.facing, seed, safeNow, playerFacing)
        val phase = inPlaceWalkPhase(npc.movementType, safeNow)
        return NpcVisualPose(npc.x.toFloat(), npc.y.toFloat(), facing, phase, visible = true)
    }
}
