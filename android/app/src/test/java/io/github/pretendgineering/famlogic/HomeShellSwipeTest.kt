package io.github.pretendgineering.famlogic

import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Text
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.performTouchInput
import androidx.compose.ui.test.swipeLeft
import androidx.compose.ui.test.swipeRight
import androidx.compose.ui.unit.dp
import androidx.test.core.app.ApplicationProvider
import org.junit.Assert.assertEquals
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

/** A sideways swipe on a section's content (not just its header) goes to the next or previous
 *  section, on a scrolling list and on Home; on Home a swipe right turns to the feed instead. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w400dp-h800dp")
class HomeShellSwipeTest {
    @get:Rule val rule = createComposeRule()
    @Before fun clean() = resetShellState()
    private val features = setOf("modules", "module:" + Modules.CALENDAR, "module:" + Modules.MEALS)

    private fun show(tab: Tab, picked: MutableList<Tab>) {
        val prefs = Prefs(ApplicationProvider.getApplicationContext())
        rule.setContent {
            HomeShell(prefs, features, tab, onTab = { picked += it }) { t ->
                if (t == Tab.Home) {
                    // Home as the app has it: beside the feed, in a pager.
                    HomePager(prefs) {
                        Column(Modifier.fillMaxSize().testTag("body").verticalScroll(rememberScrollState())) {
                            repeat(4) { Text("Tile $it", Modifier.fillMaxWidth().height(120.dp)) }
                        }
                    }
                } else {
                    LazyColumn(Modifier.fillMaxSize().testTag("body")) { items(60) { Text("Row $it", Modifier.height(48.dp)) } }
                }
            }
        }
    }

    @Test fun swipeOnAListGoesToTheNextSection() {
        val picked = mutableListOf<Tab>()
        show(Tab.Calendar, picked)
        rule.onNodeWithTag("body").performTouchInput { swipeLeft(startX = right - 60f, endX = left + 60f, durationMillis = 300) }
        rule.waitForIdle()
        assertEquals(listOf(Tab.Meals), picked)
    }

    @Test fun swipeOnAListGoesToThePreviousSection() {
        val picked = mutableListOf<Tab>()
        show(Tab.Meals, picked)
        rule.onNodeWithTag("body").performTouchInput { swipeRight(startX = left + 60f, endX = right - 60f, durationMillis = 300) }
        rule.waitForIdle()
        assertEquals(listOf(Tab.Calendar), picked)
    }

    @Test fun swipeLeftOnHomeGoesToTheNextSection() {
        val picked = mutableListOf<Tab>()
        show(Tab.Home, picked)
        rule.onNodeWithTag("body").performTouchInput { swipeLeft(startX = right - 60f, endX = left + 60f, durationMillis = 300) }
        rule.waitForIdle()
        assertEquals(listOf(Tab.Calendar), picked)
    }

    @Test fun swipeRightOnHomeTurnsToTheFeedAndBack() {
        val picked = mutableListOf<Tab>()
        show(Tab.Home, picked)
        rule.onNodeWithTag("body").performTouchInput { swipeRight(startX = left + 60f, endX = right - 60f, durationMillis = 300) }
        rule.waitForIdle()
        assertEquals(true, FeedNav.showing)
        assertEquals(emptyList<Tab>(), picked)
    }
}
