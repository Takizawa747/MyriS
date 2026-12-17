package com.myricbot.myris.ui.components

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import com.myricbot.myris.ui.theme.ColorTokens
import com.myricbot.myris.ui.theme.Spacing

/** Severity of a status. Each level has its own color and icon. */
enum class StatusLevel(val argb: Long) {
    Ok(ColorTokens.Accent),
    Warning(ColorTokens.Warning),
    Critical(ColorTokens.Critical),
    Info(ColorTokens.Info),
    Neutral(ColorTokens.TextSecondary),
    ;

    val icon: ImageVector
        get() = when (this) {
            Ok -> MyrisIcons.StatusOk
            Warning -> MyrisIcons.StatusWarning
            Critical -> MyrisIcons.StatusCritical
            Info -> MyrisIcons.StatusInfo
            Neutral -> MyrisIcons.StatusNeutral
        }
}

/**
 * A status shown with color, icon and text together, so it never depends on color alone.
 * The icon is decorative; screen readers read the text.
 */
@Composable
fun StatusBadge(level: StatusLevel, text: String, modifier: Modifier = Modifier) {
    val color = Color(level.argb)
    val shape = MaterialTheme.shapes.small
    Row(
        modifier = modifier
            .semantics(mergeDescendants = true) {}
            .background(color.copy(alpha = ColorTokens.StatusTintAlpha), shape)
            .border(1.dp, color.copy(alpha = 0.55f), shape)
            .padding(horizontal = 10.dp, vertical = 6.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Icon(
            imageVector = level.icon,
            contentDescription = null,
            tint = color,
            modifier = Modifier.size(18.dp),
        )
        Spacer(Modifier.width(Spacing.S))
        Text(text = text, color = color, style = MaterialTheme.typography.labelLarge)
    }
}
