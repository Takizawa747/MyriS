package com.myricbot.myris.navigation

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class BackStackTest {

    @Test
    fun startsWithOneDestinationAndCannotGoBack() {
        val stack = BackStack.startAt(Destination.Welcome)
        assertEquals(Destination.Welcome, stack.current)
        assertFalse(stack.canGoBack)
        assertEquals(stack, stack.pop())
    }

    @Test
    fun pushAndPopFollowOrder() {
        val stack = BackStack.startAt(Destination.Welcome)
            .push(Destination.Settings)
            .push(Destination.About)
        assertEquals(Destination.About, stack.current)
        assertTrue(stack.canGoBack)
        assertEquals(Destination.Settings, stack.pop().current)
        assertEquals(Destination.Welcome, stack.pop().pop().current)
    }

    @Test
    fun pushingTheCurrentScreenAgainDoesNothing() {
        val stack = BackStack.startAt(Destination.Welcome).push(Destination.Settings)
        assertEquals(stack, stack.push(Destination.Settings))
    }

    @Test
    fun savedNamesRestoreTheSameStack() {
        val stack = BackStack.startAt(Destination.Welcome).push(Destination.About)
        assertEquals(stack, BackStack.fromNames(stack.toNames(), fallback = Destination.Welcome))
    }

    @Test
    fun unknownSavedNamesFallBackToStart() {
        val restored = BackStack.fromNames(listOf("Removed", "AlsoRemoved"), fallback = Destination.Welcome)
        assertEquals(BackStack.startAt(Destination.Welcome), restored)
    }
}
