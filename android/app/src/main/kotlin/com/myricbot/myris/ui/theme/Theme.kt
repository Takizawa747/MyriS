package com.myricbot.myris.ui.theme

import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Shapes
import androidx.compose.material3.Typography
import androidx.compose.material3.darkColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

private val MyrisColorScheme = darkColorScheme(
    primary = Color(ColorTokens.Accent),
    onPrimary = Color(ColorTokens.OnAccent),
    primaryContainer = Color(ColorTokens.AccentContainer),
    onPrimaryContainer = Color(ColorTokens.OnAccentContainer),
    secondary = Color(ColorTokens.Info),
    onSecondary = Color(ColorTokens.Background),
    tertiary = Color(ColorTokens.Warning),
    onTertiary = Color(ColorTokens.Background),
    background = Color(ColorTokens.Background),
    onBackground = Color(ColorTokens.TextPrimary),
    surface = Color(ColorTokens.Background),
    onSurface = Color(ColorTokens.TextPrimary),
    surfaceVariant = Color(ColorTokens.SurfaceRaised),
    onSurfaceVariant = Color(ColorTokens.TextSecondary),
    surfaceContainerLowest = Color(ColorTokens.Background),
    surfaceContainerLow = Color(ColorTokens.Surface),
    surfaceContainer = Color(ColorTokens.Surface),
    surfaceContainerHigh = Color(ColorTokens.SurfaceRaised),
    surfaceContainerHighest = Color(ColorTokens.SurfaceHighest),
    outline = Color(ColorTokens.OutlineStrong),
    outlineVariant = Color(ColorTokens.OutlineSubtle),
    error = Color(ColorTokens.Critical),
    onError = Color(ColorTokens.OnCritical),
)

/** Small radii keep the technical look. */
private val MyrisShapes = Shapes(
    extraSmall = RoundedCornerShape(4.dp),
    small = RoundedCornerShape(6.dp),
    medium = RoundedCornerShape(8.dp),
    large = RoundedCornerShape(12.dp),
    extraLarge = RoundedCornerShape(16.dp),
)

/** Spacing on a 4dp grid. */
object Spacing {
    val XS = 4.dp
    val S = 8.dp
    val M = 12.dp
    val L = 16.dp
    val XL = 24.dp
    val XXL = 32.dp
}

/** Monospace is only for technical values (versions, keys, hashes, terminal output). */
object MyrisTextStyles {
    val Mono = TextStyle(fontFamily = FontFamily.Monospace, fontSize = 13.sp, lineHeight = 18.sp)
    val MonoSmall = TextStyle(fontFamily = FontFamily.Monospace, fontSize = 12.sp, lineHeight = 16.sp)
}

/** `true` when animations should be skipped. */
val LocalReduceMotion = staticCompositionLocalOf { false }

@Composable
fun MyrisTheme(reduceMotion: Boolean = false, content: @Composable () -> Unit) {
    CompositionLocalProvider(LocalReduceMotion provides reduceMotion) {
        MaterialTheme(
            colorScheme = MyrisColorScheme,
            typography = Typography(),
            shapes = MyrisShapes,
            content = content,
        )
    }
}
