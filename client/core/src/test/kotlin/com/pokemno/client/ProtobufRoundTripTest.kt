package com.pokemno.client

import com.pokemno.client.domain.GameState
import com.pokemno.client.net.WsProtobufClient
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test
import pokemno.v1.Pokemno

class ProtobufRoundTripTest {
    @Test
    fun clientEnvelopeRoundTripAndReorderParty() {
        val original = Pokemno.ClientEnvelope.newBuilder()
            .setMoveStep(
                Pokemno.MoveStep.newBuilder()
                    .setSeq(42)
                    .setDirection(Pokemno.Direction.DIRECTION_UP)
                    .setRunning(true)
                    .build(),
            )
            .build()

        val decoded = Pokemno.ClientEnvelope.parseFrom(original.toByteArray())
        assertEquals(Pokemno.ClientEnvelope.PayloadCase.MOVE_STEP, decoded.payloadCase)
        assertEquals(42, decoded.moveStep.seq)
        assertEquals(Pokemno.Direction.DIRECTION_UP, decoded.moveStep.direction)
        assertTrue(decoded.moveStep.running)

        val reorder = Pokemno.ClientEnvelope.newBuilder()
            .setReorderParty(
                Pokemno.ReorderParty.newBuilder().setFromSlot(2).setToSlot(0).build(),
            )
            .build()
        val decodedReorder = Pokemno.ClientEnvelope.parseFrom(reorder.toByteArray())
        assertEquals(Pokemno.ClientEnvelope.PayloadCase.REORDER_PARTY, decodedReorder.payloadCase)
        assertEquals(2, decodedReorder.reorderParty.fromSlot)
        assertEquals(0, decodedReorder.reorderParty.toSlot)
    }

    @Test
    fun serverWelcomeAndMoveAckUpdateGameStateDynamically() {
        val state = GameState("http://127.0.0.1:8080")
        val welcome = Pokemno.Welcome.newBuilder()
            .setRoomId("room-1")
            .setRoomName("Hoenn Test")
            .setSeed("SEMILLA-123")
            .setOnlineCount(2)
            .setMapName("Villa Raíz")
            .setMusicId("MUS_LITTLEROOT")
            .setMapWidth(20)
            .setMapHeight(20)
            .setRouteLocked(false)
            .addHiddenFlags("FLAG_ITEM_R102_POTION")
            .setSelf(
                Pokemno.CharacterView.newBuilder()
                    .setId("char-1")
                    .setUserId("user-1")
                    .setUsername("Ash")
                    .setMapId("MAP_LITTLEROOT_TOWN")
                    .setX(10)
                    .setY(9)
                    .setHasStarter(false)
                    .build(),
            )
            .addBag(
                Pokemno.ItemView.newBuilder()
                    .setItemId("ITEM_GREAT_BALL")
                    .setName("Super Ball")
                    .setQuantity(5)
                    .setIsBall(true)
                    .setUsableInBattle(true)
                    .build(),
            )
            .addStarters(
                Pokemno.StarterChoice.newBuilder()
                    .setSlot(0)
                    .setSpeciesId(1)
                    .setName("Bulbasaur")
                    .setLevel(5)
                    .setBst(318)
                    .addTypes("Planta")
                    .addTypes("Veneno")
                    .build(),
            )
            .build()

        val decoded = Pokemno.ServerEnvelope.parseFrom(
            Pokemno.ServerEnvelope.newBuilder().setWelcome(welcome).build().toByteArray(),
        )
        state.applyWelcome(decoded.welcome)

        assertEquals("Villa Raíz", state.mapName)
        assertEquals("MUS_LITTLEROOT", state.musicId)
        assertTrue(state.hiddenFlags.contains("FLAG_ITEM_R102_POTION"))
        assertTrue(state.bag[0].isBall)
        assertEquals(20, state.mapWidth)
        assertEquals(1, state.starterChoices.size)
        assertFalse(state.routeLocked)

        // MoveAck map change populates playersInMap and updates musicId
        val ack = Pokemno.MoveAck.newBuilder()
            .setMapId("MAP_ROUTE101")
            .setMapName("Ruta 101")
            .setMusicId("MUS_ROUTE101")
            .setMapChanged(true)
            .setOnlineCount(3)
            .setX(10)
            .setY(18)
            .addPlayersInMap(
                Pokemno.CharacterView.newBuilder()
                    .setId("char-2")
                    .setUserId("user-2")
                    .setUsername("May")
                    .setMapId("MAP_ROUTE101")
                    .setX(12)
                    .setY(15)
                    .build(),
            )
            .build()
        state.applyMoveAck(ack)
        assertEquals("MAP_ROUTE101", state.mapId)
        assertEquals("MUS_ROUTE101", state.musicId)
        assertEquals(3, state.onlineCount)
        assertTrue(state.remotePlayers.containsKey("user-2"))
    }

    @Test
    fun battleStateDynamicFieldsRoundTrip() {
        val bs = Pokemno.BattleState.newBuilder()
            .setBattleId("b-1")
            .setNeedsSwitch(true)
            .setMegaAlreadyUsed(true)
            .setMusicId("MUS_VS_GYM_LEADER")
            .setWeather("rain")
            .setTerrain("electric")
            .addPlayerHazards("Trampa Rocas")
            .addOpponentHazards("Púas x2")
            .setTurnDeadlineSec(60)
            .build()
        val decoded = Pokemno.ServerEnvelope.parseFrom(
            Pokemno.ServerEnvelope.newBuilder().setBattleState(bs).build().toByteArray(),
        ).battleState
        assertTrue(decoded.needsSwitch)
        assertTrue(decoded.megaAlreadyUsed)
        assertEquals("MUS_VS_GYM_LEADER", decoded.musicId)
        assertEquals("rain", decoded.weather)
        assertEquals("electric", decoded.terrain)
        assertEquals("Trampa Rocas", decoded.getPlayerHazards(0))
        assertEquals(60, decoded.turnDeadlineSec)

        // FieldAction / FlyToMap / SellItem / RenamePokemon round-trip
        val fly = Pokemno.ClientEnvelope.newBuilder()
            .setFlyToMap(Pokemno.FlyToMap.newBuilder().setMapId("MAP_SLATEPORT_CITY").build())
            .build()
        val decFly = Pokemno.ClientEnvelope.parseFrom(fly.toByteArray())
        assertEquals(Pokemno.ClientEnvelope.PayloadCase.FLY_TO_MAP, decFly.payloadCase)
        assertEquals("MAP_SLATEPORT_CITY", decFly.flyToMap.mapId)

        // RQ01: UseBattleItem targeting + PokemonView stat stages + ItemView battle flags round-trip
        val useItem = Pokemno.ClientEnvelope.newBuilder()
            .setBattleAction(
                Pokemno.BattleAction.newBuilder()
                    .setBattleId("b-2")
                    .setUseItem(
                        Pokemno.UseBattleItem.newBuilder()
                            .setItemId("ITEM_ETHER")
                            .setTargetPokemonId("mon-bench")
                            .setMoveSlot(2)
                            .build(),
                    )
                    .build(),
            )
            .build()
        val decItem = Pokemno.ClientEnvelope.parseFrom(useItem.toByteArray()).battleAction.useItem
        assertEquals("ITEM_ETHER", decItem.itemId)
        assertEquals("mon-bench", decItem.targetPokemonId)
        assertEquals(2, decItem.moveSlot)

        val mon = Pokemno.PokemonView.newBuilder()
            .setSpeciesId(252)
            .setStatAtk(64)
            .setStageAtk(2)
            .setStageSpd(-1)
            .build()
        val decMon = Pokemno.PokemonView.parseFrom(mon.toByteArray())
        assertEquals(64, decMon.statAtk)
        assertEquals(2, decMon.stageAtk)
        assertEquals(-1, decMon.stageSpd)

        val iv = Pokemno.ItemView.newBuilder()
            .setItemId("ITEM_X_ATTACK")
            .setPpRestore(0)
            .setPpAll(false)
            .setBattleStatBoost("atk")
            .build()
        val decIv = Pokemno.ItemView.parseFrom(iv.toByteArray())
        assertEquals("atk", decIv.battleStatBoost)
    }

    @Test
    fun wsUrlConversionWorksForHttpAndHttps() {
        assertEquals("ws://127.0.0.1:8080", WsProtobufClient.toWsUrl("http://127.0.0.1:8080/"))
        assertEquals("wss://play.pokemno.gg", WsProtobufClient.toWsUrl("https://play.pokemno.gg"))
    }
}
