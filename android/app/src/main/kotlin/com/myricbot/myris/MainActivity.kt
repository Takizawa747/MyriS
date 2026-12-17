package com.myricbot.myris

import android.animation.ValueAnimator
import android.os.Bundle
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.appcompat.app.AppCompatActivity
import androidx.compose.runtime.getValue
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.lifecycleScope
import com.myricbot.myris.settings.SettingsRepository
import com.myricbot.myris.ui.MyrisApp
import com.myricbot.myris.ui.theme.MyrisTheme
import kotlinx.coroutines.launch

/**
 * The only activity. It extends AppCompatActivity so that the in-app language choice
 * also works on Android 12 and older.
 */
class MainActivity : AppCompatActivity() {

    override fun onCreate(savedInstanceState: Bundle?) {
        enableEdgeToEdge()
        super.onCreate(savedInstanceState)

        val settings = SettingsRepository.from(applicationContext)
        // Animations are already off system-wide when the animator duration scale is 0.
        val systemReducesMotion = !ValueAnimator.areAnimatorsEnabled()

        setContent {
            val reduceMotionChoice by settings.reduceMotion.collectAsStateWithLifecycle(initialValue = null)
            val reduceMotion = reduceMotionChoice ?: systemReducesMotion

            MyrisTheme(reduceMotion = reduceMotion) {
                MyrisApp(
                    reduceMotion = reduceMotion,
                    onReduceMotionChange = { enabled ->
                        lifecycleScope.launch { settings.setReduceMotion(enabled) }
                    },
                )
            }
        }
    }
}
