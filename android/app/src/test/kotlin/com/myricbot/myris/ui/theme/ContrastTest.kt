package com.myricbot.myris.ui.theme

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class ContrastTest {

    @Test
    fun ratioMatchesKnownValues() {
        assertEquals(21.0, Contrast.ratio(0xFF000000, 0xFFFFFFFF), 0.01)
        assertEquals(1.0, Contrast.ratio(0xFF777777, 0xFF777777), 0.0001)
    }

    @Test
    fun blendWithFullAlphaReturnsForeground() {
        assertEquals(0xFF7BC79A, Contrast.blend(0xFF7BC79A, 0xFF0F1113, 1f))
        assertEquals(0xFF0F1113, Contrast.blend(0xFF7BC79A, 0xFF0F1113, 0f))
    }

    @Test
    fun textAndIconColorsAreReadableOnEverySurface() {
        for (surface in ColorTokens.Surfaces) {
            for (foreground in ColorTokens.Foregrounds) {
                assertAtLeast(Contrast.TEXT_AA, foreground, surface)
            }
        }
    }

    @Test
    fun statusTextIsReadableOnItsTintedBadge() {
        for (surface in ColorTokens.Surfaces) {
            for (status in ColorTokens.StatusColors) {
                val tint = Contrast.blend(status, surface, ColorTokens.StatusTintAlpha)
                assertAtLeast(Contrast.TEXT_AA, status, tint)
            }
        }
    }

    @Test
    fun textOnAccentIsReadable() {
        assertAtLeast(Contrast.TEXT_AA, ColorTokens.OnAccent, ColorTokens.Accent)
        assertAtLeast(Contrast.TEXT_AA, ColorTokens.OnAccentContainer, ColorTokens.AccentContainer)
        assertAtLeast(Contrast.TEXT_AA, ColorTokens.OnCritical, ColorTokens.Critical)
    }

    @Test
    fun controlBordersAreVisibleOnEverySurface() {
        for (surface in ColorTokens.Surfaces) {
            assertAtLeast(Contrast.NON_TEXT_AA, ColorTokens.OutlineStrong, surface)
        }
    }

    private fun assertAtLeast(minimum: Double, foreground: Long, background: Long) {
        val ratio = Contrast.ratio(foreground, background)
        assertTrue(
            "Contrast of ${hex(foreground)} on ${hex(background)} is %.2f, needs %.1f".format(ratio, minimum),
            ratio >= minimum,
        )
    }

    private fun hex(argb: Long) = "#%06X".format(argb and 0xFFFFFF)
}
