package com.myricbot.myris.ui.components

import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.StrokeJoin
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.graphics.vector.addPathNodes
import androidx.compose.ui.unit.dp

/** Line icons drawn on a 24x24 grid with a 2-unit stroke. Tinted by the caller. */
object MyrisIcons {
    private const val CIRCLE = "M12,3a9,9 0 1,0 0,18a9,9 0 1,0 0,-18z"

    val StatusOk: ImageVector by lazy { lineIcon("StatusOk", CIRCLE, "M8,12.5l2.7,2.7l5.3,-5.6") }
    val StatusWarning: ImageVector by lazy {
        lineIcon("StatusWarning", "M12,3.8L21.2,19.6H2.8Z", "M12,9.6v4.2", "M12,16.9v0.2")
    }
    val StatusCritical: ImageVector by lazy { lineIcon("StatusCritical", CIRCLE, "M9,9l6,6", "M15,9l-6,6") }
    val StatusInfo: ImageVector by lazy { lineIcon("StatusInfo", CIRCLE, "M12,11v5.2", "M12,7.9v0.2") }
    val StatusNeutral: ImageVector by lazy { lineIcon("StatusNeutral", CIRCLE, "M8,12h8") }

    /** Mirrored in right-to-left layouts. */
    val Back: ImageVector by lazy { lineIcon("Back", "M15,5l-7,7l7,7", autoMirror = true) }

    /** Mirrored in right-to-left layouts. */
    val Forward: ImageVector by lazy { lineIcon("Forward", "M9,5l7,7l-7,7", autoMirror = true) }

    private fun lineIcon(name: String, vararg paths: String, autoMirror: Boolean = false): ImageVector {
        val builder = ImageVector.Builder(
            name = name,
            defaultWidth = 24.dp,
            defaultHeight = 24.dp,
            viewportWidth = 24f,
            viewportHeight = 24f,
            autoMirror = autoMirror,
        )
        paths.forEach { path ->
            builder.addPath(
                pathData = addPathNodes(path),
                stroke = SolidColor(Color.Black),
                strokeLineWidth = 2f,
                strokeLineCap = StrokeCap.Round,
                strokeLineJoin = StrokeJoin.Round,
            )
        }
        return builder.build()
    }
}
