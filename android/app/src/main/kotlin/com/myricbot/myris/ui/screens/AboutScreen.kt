package com.myricbot.myris.ui.screens

import android.Manifest
import android.content.pm.PackageManager
import android.os.Build
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import com.myricbot.myris.BuildConfig
import com.myricbot.myris.R
import com.myricbot.myris.ui.components.MyrisCard
import com.myricbot.myris.ui.components.ScreenScaffold
import com.myricbot.myris.ui.components.SectionHeader
import com.myricbot.myris.ui.components.StatusBadge
import com.myricbot.myris.ui.components.StatusLevel
import com.myricbot.myris.ui.components.TechLine

@Composable
fun AboutScreen(onBack: () -> Unit) {
    val context = LocalContext.current
    // Read from the installed package, so the badge cannot drift from what the app can really do.
    val canUseNetwork = remember(context) {
        context.checkSelfPermission(Manifest.permission.INTERNET) == PackageManager.PERMISSION_GRANTED
    }

    ScreenScaffold(title = stringResource(R.string.about_title), onBack = onBack) {
        Text(text = stringResource(R.string.brand_full_name), style = MaterialTheme.typography.titleLarge)
        Text(
            text = stringResource(R.string.about_description),
            style = MaterialTheme.typography.bodyMedium,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
        if (canUseNetwork) {
            StatusBadge(level = StatusLevel.Info, text = stringResource(R.string.about_network_used))
        } else {
            StatusBadge(level = StatusLevel.Ok, text = stringResource(R.string.about_network_none))
        }

        SectionHeader(text = stringResource(R.string.about_principles_title))
        MyrisCard {
            listOf(
                R.string.about_principle_free,
                R.string.about_principle_local,
                R.string.about_principle_honest,
            ).forEach { principle ->
                Text(text = stringResource(principle), style = MaterialTheme.typography.bodyMedium)
            }
        }

        SectionHeader(text = stringResource(R.string.about_build_info))
        MyrisCard {
            TechLine(
                label = stringResource(R.string.about_version),
                value = "${BuildConfig.VERSION_NAME} (${BuildConfig.VERSION_CODE})",
            )
            TechLine(label = stringResource(R.string.about_build_type), value = BuildConfig.BUILD_TYPE)
            TechLine(label = stringResource(R.string.about_android_api), value = Build.VERSION.SDK_INT.toString())
        }
    }
}
