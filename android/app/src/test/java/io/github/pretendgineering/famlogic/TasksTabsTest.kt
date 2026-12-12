package io.github.pretendgineering.famlogic

import androidx.compose.ui.test.assertIsSelected
import androidx.compose.ui.test.assertIsNotSelected
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.hasClickAction
import androidx.compose.ui.test.hasText
import androidx.test.core.app.ApplicationProvider
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Before
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

/** Tasks has four tabs along the top, Tasks first and chosen to start with (made-up account, offline). */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w400dp-h800dp")
class TasksTabsTest {
    @get:Rule val rule = createComposeRule()
    @Before fun clean() {
        resetShellState()
        TasksNav.part = null; TasksNav.mine = true; TasksNav.mineShows = null
    }

    @Test fun fourTabsTasksFirst() {
        val prefs = Prefs(ApplicationProvider.getApplicationContext()).apply { memberId = "m-test" }
        val parts = listOf(Tab.Lists, Tab.Chores, Tab.Routines)
        rule.setContent { TasksScreen(prefs, parts) }
        rule.waitForIdle()
        val tab = { name: String -> rule.onNode(hasText(name) and hasClickAction()) }
        tab("Tasks").assertIsSelected()
        listOf("Checklists", "Chores", "Routines").forEach { tab(it).assertIsNotSelected() }
        tab("Chores").performClick()
        rule.waitForIdle()
        assertFalse(TasksNav.mine)
        assertEquals(Tab.Chores, TasksNav.part)
        tab("Chores").assertIsSelected()
        tab("Tasks").assertIsNotSelected()
    }
}
