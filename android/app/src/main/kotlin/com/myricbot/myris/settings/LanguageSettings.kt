package com.myricbot.myris.settings

import androidx.appcompat.app.AppCompatDelegate
import androidx.core.os.LocaleListCompat

/**
 * Reads and changes the per-app language. On Android 13+ the system stores the choice;
 * on older versions AppCompat stores it (see autoStoreLocales in the manifest).
 */
object LanguageSettings {

    /** The chosen language, or `null` when the app follows the system language. */
    fun current(): AppLanguage? {
        val locales = AppCompatDelegate.getApplicationLocales()
        return if (locales.isEmpty) null else AppLanguage.fromTag(locales.toLanguageTags())
    }

    /** Applies [language]. `null` returns to the system language. The activity is recreated. */
    fun apply(language: AppLanguage?) {
        val locales = language?.let { LocaleListCompat.forLanguageTags(it.tag) }
            ?: LocaleListCompat.getEmptyLocaleList()
        AppCompatDelegate.setApplicationLocales(locales)
    }
}
