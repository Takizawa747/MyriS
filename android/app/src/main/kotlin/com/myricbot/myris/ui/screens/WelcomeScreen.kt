package com.myricbot.myris.ui.screens

import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.material3.Button
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import com.myricbot.myris.BuildConfig
import com.myricbot.myris.R
import com.myricbot.myris.ui.components.MyrisCard
import com.myricbot.myris.ui.components.ScreenScaffold
import com.myricbot.myris.ui.components.StatusBadge
import com.myricbot.myris.ui.components.StatusLevel
import com.myricbot.myris.ui.theme.MyrisTextStyles
import com.myricbot.myris.ui.theme.Spacing

/** First screen. Until activation exists, it only says so honestly. */
@Composable
fun WelcomeScreen(onOpenSettings: () -> Unit, onOpenAbout: () -> Unit) {
    ScreenScaffold(title = null, onBack = null) {
        Spacer(Modifier.height(Spacing.XL))
        Text(
            text = stringResource(R.string.brand_name),
            style = MaterialTheme.typography.displaySmall,
            color = MaterialTheme.colorScheme.primary,
            modifier = Modifier.semantics { heading() },
        )
        Text(
            text = stringResource(R.string.welcome_tagline),
            style = MaterialTheme.typography.bodyLarge,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
        Spacer(Modifier.height(Spacing.S))
        StatusBadge(level = StatusLevel.Warning, text = stringResource(R.string.status_not_activated))
        MyrisCard {
            Text(
                text = stringResource(R.string.welcome_activation_title),
                style = MaterialTheme.typography.titleMedium,
            )
            Text(
                text = stringResource(R.string.welcome_activation_body),
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
        Spacer(Modifier.height(Spacing.S))
        Button(onClick = onOpenSettings, modifier = Modifier.fillMaxWidth()) {
            Text(text = stringResource(R.string.action_settings))
        }
        OutlinedButton(onClick = onOpenAbout, modifier = Modifier.fillMaxWidth()) {
            Text(text = stringResource(R.string.action_about))
        }
        Spacer(Modifier.height(Spacing.L))
        Text(
            text = stringResource(R.string.welcome_dev_build, BuildConfig.VERSION_NAME),
            style = MyrisTextStyles.MonoSmall,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
    }
}
