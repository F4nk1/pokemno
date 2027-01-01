package com.pokemno.client.overlay

import com.pokemno.client.focus.FocusPolicy
import com.pokemno.client.focus.FocusRect
import com.pokemno.client.focus.FocusScope
import com.pokemno.client.focus.SimpleFocusable
import com.pokemno.client.input.GamepadButton
import com.pokemno.client.input.InputAction
import com.pokemno.client.input.InputMode
import com.pokemno.client.input.LogicalKey
import com.pokemno.client.input.TextInputTarget
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class FocusAndOverlayRouterTest {

    @Test
    fun keyboardOnlyNavigationWorksAcross2x2BattleGridAndLinearListsWithScroll() {
        val feedback = mutableListOf<UiFeedbackEvent>()
        val router = InputRouter(feedbackListener = { feedback += it })

        // 2x2 Battle Command Grid: Fight | Bag / Pokemon | Run
        var activatedId: String? = null
        val battleItems = listOf("fight", "bag", "pokemon", "run").map { id ->
            SimpleFocusable(id) { activatedId = id }
        }
        val battleScope = FocusScope(
            scopeId = "battle-menu",
            policy = FocusPolicy.Grid2D(columns = 2),
            items = battleItems,
            defaultFocusId = "fight",
        )
        router.overlayStack.push(
            OverlayNode(id = "battle", layer = OverlayLayer.SCREEN, focusScope = battleScope),
        )
        // Advance past transition gate
        router.update(0.20f)

        assertEquals("fight", battleScope.focusedId)
        assertTrue(router.isFocusRingVisible)

        // Move right -> bag, move down -> run, press Enter -> activates "run"
        router.onKeyDown(LogicalKey.RIGHT)
        router.onKeyUp(LogicalKey.RIGHT)
        assertEquals("bag", battleScope.focusedId)

        router.onKeyDown(LogicalKey.DOWN)
        router.onKeyUp(LogicalKey.DOWN)
        assertEquals("run", battleScope.focusedId)

        router.onKeyDown(LogicalKey.ENTER)
        router.onKeyUp(LogicalKey.ENTER)
        assertEquals("run", activatedId)
        assertTrue(UiFeedbackEvent.FOCUS_MOVED in feedback)
        assertTrue(UiFeedbackEvent.CONFIRMED in feedback)
    }

    @Test
    fun modalBlocksWorldInputLeakAndRestoresExactPreviousFocusOnCancel() {
        val router = InputRouter()
        val worldReceivedActions = mutableListOf<InputAction>()
        val scrolledTo = mutableListOf<String>()

        // Layer 1: World
        router.overlayStack.push(
            OverlayNode(
                id = "overworld",
                layer = OverlayLayer.WORLD,
                closeOnCancel = false,
                onAction = { action ->
                    worldReceivedActions += action
                    true
                },
            ),
        )

        // Layer 3: Bag screen (linear vertical list skipping disabled item_2)
        val bagItems = listOf(
            SimpleFocusable("item_0"),
            SimpleFocusable("item_1"),
            SimpleFocusable("item_2", isFocusableEnabled = false),
            SimpleFocusable("item_3"),
        )
        val bagScope = FocusScope(
            scopeId = "bag",
            policy = FocusPolicy.LinearVertical(wrap = true),
            items = bagItems,
            onEnsureVisible = { scrolledTo += it },
        )
        router.overlayStack.push(
            OverlayNode(id = "bag-screen", layer = OverlayLayer.SCREEN, focusScope = bagScope),
        )
        router.update(0.20f)

        // Navigate DOWN twice: item_0 -> item_1 -> item_3 (skipping disabled item_2)
        router.onKeyDown(LogicalKey.DOWN); router.onKeyUp(LogicalKey.DOWN)
        router.onKeyDown(LogicalKey.DOWN); router.onKeyUp(LogicalKey.DOWN)
        assertEquals("item_3", bagScope.focusedId)
        assertTrue("Scroll-to-focus should track item_3", scrolledTo.last() == "item_3")
        assertTrue("World must receive zero actions while Bag is open", worldReceivedActions.isEmpty())

        // Layer 4: Push ContextMenu modal on top of Bag
        var modalChoice: String? = null
        val ctxItems = listOf(
            SimpleFocusable("use") { modalChoice = "use" },
            SimpleFocusable("give") { modalChoice = "give" },
            SimpleFocusable("toss") { modalChoice = "toss" },
        )
        val ctxScope = FocusScope("ctx-menu", FocusPolicy.LinearVertical(), ctxItems)
        router.overlayStack.push(
            OverlayNode(id = "item-context-modal", layer = OverlayLayer.MODAL, focusScope = ctxScope),
        )

        // TransitionGate prevents accidental double-confirm right after opening the modal
        router.onKeyDown(LogicalKey.ENTER); router.onKeyUp(LogicalKey.ENTER)
        assertEquals(null, modalChoice)

        // Advance past transition gate
        router.update(0.20f)

        // Navigating in modal must NOT leak to Bag or World
        router.onKeyDown(LogicalKey.DOWN); router.onKeyUp(LogicalKey.DOWN)
        assertEquals("give", ctxScope.focusedId)
        assertFalse("Bag focus should be suspended while modal is on top", bagItems[3].isFocused)
        assertTrue(worldReceivedActions.isEmpty())

        // Pressing Android Back / Esc closes modal and restores EXACT previous focus (item_3)
        router.onKeyDown(LogicalKey.ANDROID_BACK); router.onKeyUp(LogicalKey.ANDROID_BACK)
        assertFalse(router.overlayStack.contains("item-context-modal"))
        assertEquals("item_3", bagScope.focusedId)
        assertTrue("Bag item_3 must regain active focus upon modal close", bagItems[3].isFocused)
    }

    @Test
    fun pointerHoverSynchronizesFocusWithoutDoubleHighlightAndTouchHidesFocusRing() {
        val router = InputRouter()
        val items = listOf(
            SimpleFocusable("btn_a"),
            SimpleFocusable("btn_b"),
            SimpleFocusable("btn_c"),
        )
        val scope = FocusScope("menu", FocusPolicy.LinearHorizontal(), items)
        router.overlayStack.push(OverlayNode("menu", OverlayLayer.SCREEN, scope))
        router.update(0.20f)

        assertEquals("btn_a", scope.focusedId)
        assertTrue(items[0].isFocused)

        // Mouse hover moves focus cleanly to btn_c (btn_a is unfocused -> never two highlighted at once)
        assertTrue(router.onPointerHover("btn_c"))
        assertEquals(InputMode.MOUSE, router.inputMode.value)
        assertFalse(router.isFocusRingVisible)
        assertFalse(items[0].isFocused)
        assertTrue(items[2].isFocused)

        // Gamepad resumes keyboard/controller focus mode cleanly from btn_c -> btn_b
        router.onGamepadButtonDown(GamepadButton.DPAD_LEFT)
        router.onGamepadButtonUp(GamepadButton.DPAD_LEFT)
        assertEquals(InputMode.GAMEPAD, router.inputMode.value)
        assertTrue(router.isFocusRingVisible)
        assertEquals("btn_b", scope.focusedId)

        // Touch hides keyboard focus ring and activates directly
        var tapped = false
        val touchItems = listOf(SimpleFocusable("touch_ok") { tapped = true })
        val touchScope = FocusScope("touch-modal", FocusPolicy.LinearVertical(), touchItems)
        router.overlayStack.push(OverlayNode("touch-modal", OverlayLayer.MODAL, touchScope))
        router.update(0.20f)
        assertTrue(router.onPointerActivate("touch_ok", isTouch = true))
        assertEquals(InputMode.TOUCH, router.inputMode.value)
        assertFalse(router.isFocusRingVisible)
        assertTrue(tapped)
    }

    @Test
    fun spatialFallbackWindowFocusLossAndTextCaptureWorkEndToEnd() {
        val router = InputRouter()
        val items = listOf(
            SimpleFocusable("left", focusBounds = FocusRect(0f, 100f, 80f, 40f)),
            SimpleFocusable("right", focusBounds = FocusRect(200f, 100f, 80f, 40f)),
            SimpleFocusable("bottom", focusBounds = FocusRect(0f, 260f, 80f, 40f)),
        )
        val scope = FocusScope("spatial", FocusPolicy.SpatialFallback, items, defaultFocusId = "left")
        router.overlayStack.push(OverlayNode("spatial-screen", OverlayLayer.SCREEN, scope))
        router.update(0.20f)

        router.onKeyDown(LogicalKey.RIGHT)
        assertEquals("right", scope.focusedId)
        assertTrue(router.stuckKeyGuard.isHeld(InputAction.NAV_RIGHT))

        // Alt+Tab / window focus lost purges stuck keys cleanly
        router.onWindowFocusLost()
        assertTrue(router.stuckKeyGuard.snapshotHeld().isEmpty())

        // While typing in a text field, pressing W/A/S/D does NOT shift focus
        val sb = StringBuilder()
        router.textCapture.beginCapture(object : TextInputTarget {
            override val fieldId = "nick"
            override fun onCharacterTyped(ch: Char) { sb.append(ch) }
            override fun onBackspace() {}
            override fun onSubmit() {}
            override fun onCancelEdit() {}
        })
        router.onKeyDown(LogicalKey.A)
        router.onCharTyped('A')
        assertEquals("right", scope.focusedId)
        assertEquals("A", sb.toString())
    }
}
