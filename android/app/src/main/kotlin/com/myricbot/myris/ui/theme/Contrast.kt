package com.myricbot.myris.ui.theme

import kotlin.math.max
import kotlin.math.min
import kotlin.math.pow
import kotlin.math.roundToInt

/** WCAG 2.x contrast math on ARGB colors. Plain Kotlin, so it can run in unit tests. */
object Contrast {

    /** WCAG minimum for normal text (level AA). */
    const val TEXT_AA: Double = 4.5

    /** WCAG minimum for large text and for borders that identify controls. */
    const val NON_TEXT_AA: Double = 3.0

    fun relativeLuminance(argb: Long): Double {
        fun channel(shift: Int): Double {
            val value = ((argb shr shift) and 0xFF).toDouble() / 255.0
            return if (value <= 0.04045) value / 12.92 else ((value + 0.055) / 1.055).pow(2.4)
        }
        return 0.2126 * channel(16) + 0.7152 * channel(8) + 0.0722 * channel(0)
    }

    fun ratio(first: Long, second: Long): Double {
        val a = relativeLuminance(first)
        val b = relativeLuminance(second)
        return (max(a, b) + 0.05) / (min(a, b) + 0.05)
    }

    /** Draws [foreground] with [alpha] over an opaque [background] and returns the opaque result. */
    fun blend(foreground: Long, background: Long, alpha: Float): Long {
        require(alpha in 0f..1f) { "alpha must be between 0 and 1" }
        fun mix(shift: Int): Long {
            val fg = (foreground shr shift) and 0xFF
            val bg = (background shr shift) and 0xFF
            return (fg * alpha + bg * (1 - alpha)).roundToInt().toLong() and 0xFF
        }
        return (0xFFL shl 24) or (mix(16) shl 16) or (mix(8) shl 8) or mix(0)
    }
}
