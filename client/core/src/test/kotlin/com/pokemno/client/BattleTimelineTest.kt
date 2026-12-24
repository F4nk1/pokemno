package com.pokemno.client

import com.pokemno.client.feature.battle.BattleBeat
import com.pokemno.client.feature.battle.BattleTimeline
import com.pokemno.client.feature.battle.BattleTimelineListener
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import pokemno.v1.Pokemno

class BattleTimelineTest {

    private fun sampleMon(id: String, name: String, hp: Int, maxHp: Int, level: Int = 10, exp: Int = 100, expToNext: Int = 200) =
        Pokemno.PokemonView.newBuilder()
            .setId(id)
            .setSpeciesId(258)
            .setName(name)
            .setHp(hp)
            .setMaxHp(maxHp)
            .setLevel(level)
            .setExp(exp)
            .setExpToNext(expToNext)
            .build()

    @Test
    fun introAndCommitExecuteInOrderAndUpdateSlideProgress() {
        val startedKinds = mutableListOf<String>()
        val committed = mutableListOf<Pokemno.BattleState>()
        var lastSlide = 0f

        val timeline = BattleTimeline(
            animSpeedProvider = { "classic" },
            textSpeedProvider = { "instant" },
            listener = object : BattleTimelineListener {
                override fun onBeatStarted(beat: BattleBeat, currentState: Pokemno.BattleState?, pendingFinal: Pokemno.BattleState?) {
                    startedKinds.add(beat.kind)
                }
                override fun onIntroSlideProgress(progress: Float) {
                    lastSlide = progress
                }
                override fun onCommitFinalState(state: Pokemno.BattleState) {
                    committed.add(state)
                }
            },
        )

        val initial = Pokemno.BattleState.newBuilder()
            .setBattleId("b1")
            .setPlayerMon(sampleMon("p1", "Mudkip", 30, 30))
            .setOpponentMon(sampleMon("o1", "Zigzagoon", 20, 20))
            .addEvents(Pokemno.BattleEvent.newBuilder().setKind("intro").setText("¡Un Zigzagoon salvaje apareció!").build())
            .build()

        timeline.initializeState(initial)
        timeline.enqueueIntro(initial)
        assertTrue(timeline.isAnimating())

        timeline.update(0.30f)
        assertEquals(listOf("intro"), startedKinds)
        assertEquals("¡Un Zigzagoon salvaje apareció!", timeline.displayedLogText)
        assertTrue("Slide should progress during intro", lastSlide > 0.4f)

        timeline.update(0.80f)
        assertFalse(timeline.isAnimating())
        assertEquals(1.0f, lastSlide, 0.001f)
        assertEquals(1, committed.size)
        assertEquals("b1", committed.first().battleId)
    }

    @Test
    fun damageAndExpGainBeatsInterpolateHpAndExpBeforeCommit() {
        val hpSamples = mutableListOf<Int>()
        val expSamples = mutableListOf<Int>()
        val started = mutableListOf<String>()
        var commitCount = 0

        val timeline = BattleTimeline(
            animSpeedProvider = { "classic" },
            textSpeedProvider = { "fast" },
            listener = object : BattleTimelineListener {
                override fun onBeatStarted(beat: BattleBeat, currentState: Pokemno.BattleState?, pendingFinal: Pokemno.BattleState?) {
                    started.add(beat.kind)
                }
                override fun onHpVisualUpdate(side: String, hpInt: Int, maxHp: Int) {
                    if (side == "opponent") hpSamples.add(hpInt)
                }
                override fun onExpVisualUpdate(expInt: Int, expMax: Int) {
                    expSamples.add(expInt)
                }
                override fun onCommitFinalState(state: Pokemno.BattleState) {
                    commitCount += 1
                }
            },
        )

        val before = Pokemno.BattleState.newBuilder()
            .setBattleId("b2")
            .setPlayerMon(sampleMon("p1", "Mudkip", 30, 30, level = 10, exp = 100, expToNext = 200))
            .setOpponentMon(sampleMon("o1", "Poochyena", 20, 20))
            .build()
        timeline.initializeState(before)

        val after = Pokemno.BattleState.newBuilder()
            .setBattleId("b2")
            .setPlayerMon(sampleMon("p1", "Mudkip", 30, 30, level = 10, exp = 160, expToNext = 200))
            .setOpponentMon(sampleMon("o1", "Poochyena", 0, 20))
            .addEvents(
                Pokemno.BattleEvent.newBuilder()
                    .setKind("damage")
                    .setSide("opponent")
                    .setText("¡Mudkip usó Pistola Agua!")
                    .setHpAfter(0)
                    .setMaxHp(20)
                    .setEffectiveness(2)
                    .build(),
            )
            .addEvents(
                Pokemno.BattleEvent.newBuilder()
                    .setKind("faint")
                    .setSide("opponent")
                    .setText("¡Poochyena se debilitó!")
                    .build(),
            )
            .build()

        assertTrue(timeline.enqueueStateUpdate(after))

        repeat(40) { timeline.update(0.10f) }

        assertEquals(listOf("damage", "faint", "exp_gain"), started)
        assertTrue("Expected gradual opponent HP drop samples", hpSamples.size >= 2)
        assertEquals(0, hpSamples.last())
        assertTrue("Expected gradual EXP gain samples", expSamples.isNotEmpty())
        assertEquals(160, expSamples.last())
        assertEquals(1, commitCount)
        assertFalse(timeline.isAnimating())
    }

    @Test
    fun fastForwardCompletesTypewriterAndSkipsNormalBeatsButNotCatchBeats() {
        var wobbles = 0
        var absorbed = false
        var catchResult: Boolean? = null

        val timeline = BattleTimeline(
            animSpeedProvider = { "agile" },
            textSpeedProvider = { "medium" },
            listener = object : BattleTimelineListener {
                override fun onCatchAbsorb() { absorbed = true }
                override fun onCatchWobble(wobbleIndex: Int) { wobbles = wobbleIndex }
                override fun onCatchResult(caught: Boolean) { catchResult = caught }
            },
        )

        assertEquals(0.58f, timeline.speedScale(), 0.001f)

        timeline.enqueueMessage("Mensaje de prueba largo para efecto máquina de escribir.")
        timeline.update(0.05f)
        assertTrue(timeline.displayedLogText.length < timeline.displayedLogFull.length)

        timeline.fastForwardCurrentBeat()
        assertEquals(timeline.displayedLogFull, timeline.displayedLogText)
        timeline.update(0.05f)
        assertNull("Normal beat should finish right after fast-forward", timeline.currentBeat)

        val catchState = Pokemno.BattleState.newBuilder()
            .setBattleId("b3")
            .setPlayerMon(sampleMon("p1", "Mudkip", 30, 30))
            .setOpponentMon(sampleMon("o1", "Ralts", 5, 20))
            .addEvents(
                Pokemno.BattleEvent.newBuilder()
                    .setKind("catch_attempt")
                    .setText("¡Lanzaste una Poké Ball!")
                    .setItemId("ITEM_ULTRA_BALL")
                    .setShakes(2)
                    .setCaught(true)
                    .build(),
            )
            .build()
        timeline.initializeState(catchState)
        assertTrue(timeline.enqueueStateUpdate(catchState))

        timeline.update(0.10f)
        assertEquals("catch", timeline.currentBeat?.kind)
        assertEquals("ITEM_ULTRA_BALL", timeline.currentBeat?.itemId)
        val elapsedBefore = timeline.beatElapsed
        timeline.fastForwardCurrentBeat()
        assertEquals("Catch beat must NOT jump to end on fastForward", elapsedBefore, timeline.beatElapsed, 0.001f)

        repeat(30) { timeline.update(0.10f) }
        assertTrue(absorbed)
        assertEquals(2, wobbles)
        assertEquals(true, catchResult)
        assertFalse(timeline.isAnimating())
    }
}
