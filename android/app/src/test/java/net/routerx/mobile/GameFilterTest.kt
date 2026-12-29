package net.routerx.mobile

import org.junit.Assert.*
import org.junit.Test

class GameFilterTest {
    @Test fun collectionsRemainIndependentAndReversible() {
        val pinned=setOf("net.example.match")
        val stars=togglePackage(emptySet(),"net.example.match")
        assertEquals(pinned,stars)
        assertTrue(togglePackage(stars,"net.example.match").isEmpty())
        assertEquals(setOf("net.example.match"),pinned)
    }
    @Test fun onlyVisibleFieldsCanNarrowCurrentChoices() {
        val game = GameChoice("private-id","arena","eu","net.example.match","private-pin:102:private-set","",9L)
        val other = game.copy(id="other", region="me", signer="legacy")
        val choices = listOf(game,other)
        val named = game.copy(search="Arena بازی‌کوچک Battle Zone")
        for (query in listOf("بازي كوچك","BATTLE-ZONE")) {
            assertEquals(listOf(named),filterGames(listOf(named,other),query))
        }
        assertSame(choices,filterGames(choices,"  "))
        for (query in listOf(" EU ","۱۰۲","١٠٢")) {
            assertEquals(listOf(game),filterGames(choices,query))
        }
        assertEquals(choices,filterGames(choices,"ARENA"))
        assertEquals(choices,filterGames(choices,"net.example"))
        assertTrue(filterGames(choices,"private").isEmpty())
        assertTrue(filterGames(choices,"legacy").isEmpty())
        assertTrue(filterGames(emptyList(),"arena").isEmpty())
    }
}
