package com.myricbot.myris.ui.theme

/**
 * Raw color tokens as ARGB values, so they can be checked in plain JVM tests.
 *
 * One dark theme: deep graphite surfaces, a muted terminal green accent, and amber, red and
 * blue for warning, critical and info. A status is never shown by color alone: it always has
 * an icon and text too (see StatusBadge).
 */
object ColorTokens {
    const val Background: Long = 0xFF0F1113
    const val Surface: Long = 0xFF171A1D
    const val SurfaceRaised: Long = 0xFF1F2327
    const val SurfaceHighest: Long = 0xFF272C31

    /** Decorative dividers and card borders. No contrast requirement. */
    const val OutlineSubtle: Long = 0xFF2A2F34

    /** Borders that identify a control. At least 3:1 against every surface. */
    const val OutlineStrong: Long = 0xFF6B7580

    const val TextPrimary: Long = 0xFFE7EAED
    const val TextSecondary: Long = 0xFFA3ACB5

    const val Accent: Long = 0xFF7BC79A
    const val OnAccent: Long = 0xFF0C1A12
    const val AccentContainer: Long = 0xFF1D3428
    const val OnAccentContainer: Long = 0xFFC2E8D1

    const val Warning: Long = 0xFFE3B565
    const val Critical: Long = 0xFFF0857A
    const val OnCritical: Long = 0xFF2B0E0A
    const val Info: Long = 0xFF84B6F0

    /** Opacity of the status tint behind badge text. */
    const val StatusTintAlpha: Float = 0.12f

    /** Every surface text can be drawn on. */
    val Surfaces: List<Long> = listOf(Background, Surface, SurfaceRaised, SurfaceHighest)

    /** Colors used for text or icons on the surfaces above. */
    val Foregrounds: List<Long> = listOf(TextPrimary, TextSecondary, Accent, Warning, Critical, Info)

    /** Colors used for status badges. */
    val StatusColors: List<Long> = listOf(Accent, Warning, Critical, Info, TextSecondary)
}
