package com.myricbot.myris

import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.junit4.v2.createAndroidComposeRule
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performClick
import androidx.test.ext.junit.runners.AndroidJUnit4
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith

@RunWith(AndroidJUnit4::class)
class MainActivityTest {

    @get:Rule
    val compose = createAndroidComposeRule<MainActivity>()

    private fun text(id: Int) = compose.activity.getString(id)

    @Test
    fun welcomeShowsTheActivationStatus() {
        compose.onNodeWithText(text(R.string.status_not_activated)).assertIsDisplayed()
    }

    @Test
    fun settingsOpensAndBackReturnsToWelcome() {
        compose.onNodeWithText(text(R.string.action_settings)).performClick()
        compose.onNodeWithText(text(R.string.settings_reduce_motion)).assertIsDisplayed()

        compose.activityRule.scenario.onActivity { it.onBackPressedDispatcher.onBackPressed() }
        compose.onNodeWithText(text(R.string.status_not_activated)).assertIsDisplayed()
    }

    @Test
    fun aboutShowsThatThisBuildHasNoNetworkAccess() {
        compose.onNodeWithText(text(R.string.action_about)).performClick()
        compose.onNodeWithText(text(R.string.about_network_none)).assertIsDisplayed()
    }
}
