package com.myricbot.myris.ui

import androidx.activity.compose.BackHandler
import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.EnterTransition
import androidx.compose.animation.ExitTransition
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.togetherWith
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.listSaver
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.saveable.rememberSaveableStateHolder
import androidx.compose.runtime.setValue
import com.myricbot.myris.navigation.BackStack
import com.myricbot.myris.navigation.Destination
import com.myricbot.myris.ui.screens.AboutScreen
import com.myricbot.myris.ui.screens.SettingsScreen
import com.myricbot.myris.ui.screens.WelcomeScreen

private const val TRANSITION_MILLIS = 150

private val BackStackSaver = listSaver<BackStack, String>(
    save = { stack -> stack.toNames() },
    restore = { names -> BackStack.fromNames(names, fallback = Destination.Welcome) },
)

/** Root of the UI: a small back stack of screens. Survives rotation and language changes. */
@Composable
fun MyrisApp(reduceMotion: Boolean, onReduceMotionChange: (Boolean) -> Unit) {
    var backStack by rememberSaveable(stateSaver = BackStackSaver) {
        mutableStateOf(BackStack.startAt(Destination.Welcome))
    }
    val screenStates = rememberSaveableStateHolder()

    BackHandler(enabled = backStack.canGoBack) { backStack = backStack.pop() }

    AnimatedContent(
        targetState = backStack.current,
        transitionSpec = {
            if (reduceMotion) {
                EnterTransition.None togetherWith ExitTransition.None
            } else {
                fadeIn(tween(TRANSITION_MILLIS)) togetherWith fadeOut(tween(TRANSITION_MILLIS))
            }
        },
        label = "destination",
    ) { destination ->
        screenStates.SaveableStateProvider(destination.name) {
            when (destination) {
                Destination.Welcome -> WelcomeScreen(
                    onOpenSettings = { backStack = backStack.push(Destination.Settings) },
                    onOpenAbout = { backStack = backStack.push(Destination.About) },
                )
                Destination.Settings -> SettingsScreen(
                    reduceMotion = reduceMotion,
                    onReduceMotionChange = onReduceMotionChange,
                    onBack = { backStack = backStack.pop() },
                )
                Destination.About -> AboutScreen(onBack = { backStack = backStack.pop() })
            }
        }
    }
}
