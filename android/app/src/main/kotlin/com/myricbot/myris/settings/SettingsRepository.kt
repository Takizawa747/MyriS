package com.myricbot.myris.settings

import android.content.Context
import androidx.datastore.core.DataStore
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.booleanPreferencesKey
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.emptyPreferences
import androidx.datastore.preferences.preferencesDataStore
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.catch
import kotlinx.coroutines.flow.map
import java.io.IOException

private val Context.settingsDataStore: DataStore<Preferences> by preferencesDataStore(name = "settings")

/** Local, non-sensitive UI settings. Excluded from backups by the data extraction rules. */
class SettingsRepository private constructor(private val store: DataStore<Preferences>) {

    /** `true` or `false` once the user has chosen; `null` means "follow the system". */
    val reduceMotion: Flow<Boolean?> = store.data
        .catch { error -> if (error is IOException) emit(emptyPreferences()) else throw error }
        .map { preferences -> preferences[ReduceMotionKey] }

    suspend fun setReduceMotion(enabled: Boolean) {
        store.edit { preferences -> preferences[ReduceMotionKey] = enabled }
    }

    companion object {
        private val ReduceMotionKey = booleanPreferencesKey("reduce_motion")

        fun from(context: Context): SettingsRepository =
            SettingsRepository(context.applicationContext.settingsDataStore)
    }
}
