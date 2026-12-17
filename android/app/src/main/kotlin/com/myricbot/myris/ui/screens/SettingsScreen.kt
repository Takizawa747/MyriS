package com.myricbot.myris.ui.screens

import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.intl.LocaleList
import androidx.compose.ui.text.withStyle
import com.myricbot.myris.R
import com.myricbot.myris.settings.AppLanguage
import com.myricbot.myris.settings.LanguageSettings
import com.myricbot.myris.ui.components.MyrisCard
import com.myricbot.myris.ui.components.RadioRow
import com.myricbot.myris.ui.components.ScreenScaffold
import com.myricbot.myris.ui.components.SectionHeader
import com.myricbot.myris.ui.components.SwitchRow

@Composable
fun SettingsScreen(reduceMotion: Boolean, onReduceMotionChange: (Boolean) -> Unit, onBack: () -> Unit) {
    var selectedLanguage by remember { mutableStateOf(LanguageSettings.current()) }

    fun choose(language: AppLanguage?) {
        if (language == selectedLanguage) return
        selectedLanguage = language
        LanguageSettings.apply(language)
    }

    ScreenScaffold(title = stringResource(R.string.settings_title), onBack = onBack) {
        SectionHeader(text = stringResource(R.string.settings_language))
        MyrisCard(contentPadding = false) {
            Column(Modifier.selectableGroup()) {
                RadioRow(
                    text = AnnotatedString(stringResource(R.string.settings_language_system)),
                    selected = selectedLanguage == null,
                    onClick = { choose(null) },
                )
                AppLanguage.entries.forEach { language ->
                    RadioRow(
                        text = endonym(language),
                        selected = selectedLanguage == language,
                        onClick = { choose(language) },
                    )
                }
            }
        }
        Text(
            text = stringResource(R.string.settings_language_hint),
            style = MaterialTheme.typography.bodySmall,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )

        SectionHeader(text = stringResource(R.string.settings_display))
        MyrisCard(contentPadding = false) {
            SwitchRow(
                title = stringResource(R.string.settings_reduce_motion),
                summary = stringResource(R.string.settings_reduce_motion_summary),
                checked = reduceMotion,
                onCheckedChange = onReduceMotionChange,
            )
        }
    }
}

/** The language name tagged with its own locale, so screen readers pronounce it correctly. */
private fun endonym(language: AppLanguage): AnnotatedString = buildAnnotatedString {
    withStyle(SpanStyle(localeList = LocaleList(language.tag))) { append(language.endonym) }
}
