package io.github.pretendgineering.famlogic

import org.junit.Assert.assertEquals
import org.junit.Test

class OwnListFirstTest {
    private fun l(id: String, personal: Boolean = false, who: List<String> = emptyList(), pinned: Boolean = false) =
        FamilyList(id, id, "list", who, emptyList(), pinned = pinned, personal = personal)

    private val lists = listOf(l("p", pinned = true), l("a"), l("b"), l("mine", personal = true, who = listOf("me")))

    @Test fun ownListLeadsAfterPinned() =
        assertEquals(listOf("p", "mine", "a", "b"), ListsData(lists, true, true).shownOrder("me"))

    @Test fun ownListStaysWhereItWasDragged() =
        assertEquals(listOf("p", "a", "b", "mine"), ListsData(lists, true, true, order = listOf("a", "b", "mine")).shownOrder("me"))

    @Test fun someoneElsesOwnListIsLeftAlone() =
        assertEquals(listOf("p", "a", "b", "mine"), ListsData(lists, true, true).shownOrder("other"))
}
