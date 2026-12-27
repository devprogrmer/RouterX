package net.routerx.mobile

import org.junit.Assert.*
import org.junit.Test

class GameFilterTest {
    @Test fun onlyVisibleFieldsCanNarrowCurrentChoices() {
        val game = GameChoice("private-id","arena","eu","net.example.match","private-pin:102:private-set","",9L)
        val other = game.copy(id="other", region="me", signer="legacy")
        val choices = listOf(game,other)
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
