package io.github.pretendgineering.famlogic

import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.performTouchInput
import androidx.compose.ui.test.swipeLeft
import androidx.compose.ui.test.swipeRight
import androidx.test.core.app.ApplicationProvider
import org.junit.Assert.assertEquals
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

/** A sideways swipe across the middle of real sections (no server: their empty or offline view)
 *  goes on to the next section. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w400dp-h800dp")
class RealScreensSwipeTest {
    @get:Rule val rule = createComposeRule()
    @Before fun clean() = resetShellState()
    private val features = setOf("modules", "module:todos", "module:chores", "module:calendar", "module:meals", "module:maintenance")

    private fun swipeFrom(tab: Tab, back: Boolean = false): List<Tab> {
        val prefs = Prefs(ApplicationProvider.getApplicationContext())
        val picked = mutableListOf<Tab>()
        rule.setContent {
            HomeShell(prefs, features, tab, onTab = { picked += it }) { t ->
                Box(Modifier.fillMaxSize().testTag("body")) {
                    when (t) {
                        Tab.Tasks -> TasksScreen(prefs, taskParts(features, prefs))
                        Tab.Calendar -> CalendarScreen(prefs)
                        Tab.Meals -> MealsScreen(prefs)
                        Tab.Maintenance -> MaintenanceScreen(prefs) {}
                        else -> {}
                    }
                }
            }
        }
        rule.waitForIdle()
        rule.onNodeWithTag("body").performTouchInput {
            if (back) swipeRight(startX = left + 60f, endX = right - 60f, durationMillis = 300)
            else swipeLeft(startX = right - 60f, endX = left + 60f, durationMillis = 300)
        }
        rule.waitForIdle()
        return picked
    }

    @Test fun tasks() { val p = swipeFrom(Tab.Tasks); assertEquals(1, p.size) }
    @Test fun calendar() { val p = swipeFrom(Tab.Calendar); assertEquals(1, p.size) }
    @Test fun meals() { val p = swipeFrom(Tab.Meals, back = true); assertEquals(1, p.size) } // the last section on the bar
}
