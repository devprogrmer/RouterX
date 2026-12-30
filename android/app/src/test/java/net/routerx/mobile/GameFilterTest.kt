package net.routerx.mobile

import org.junit.Assert.*
import org.junit.Test

class GameFilterTest {
    @Test fun regionChoiceNeverExpandsAuthority() {
        val a=GameChoice("a","arena","eu","example.game","signer","",4L)
        val b=a.copy(id="b",region="me")
        assertEquals(b,automaticRegion(listOf(b,a)))
        assertNull(automaticRegion(emptyList()))
        for(bad in listOf(b.copy(signer="other"),b.copy(pkg="example.other"),b.copy(revision=5L),
            b.copy(secondary="voice"),b.copy(region="eu"),b.copy(game="another"))) {
            assertNull(automaticRegion(listOf(a,bad)))
        }
    }

    @Test fun accountPolicyRejectsRedirectsAndUnprotectedCookies() {
        assertEquals("player.example",accountHost("player.example"))
        for(bad in listOf(null,"evil.example/path","u@h.example","127.0.0.1","player.example:443","a..example","-x.example")){
            assertNull(accountHost(bad))
        }
        val value="7".repeat(64)
        val raw="__Host-rx=$value; Path=/; Max-Age=28800; HttpOnly; Secure; SameSite=Strict"
        assertEquals(value,sessionCookie(raw))
        for(bad in listOf(raw.replace("; Secure",""),raw+"; Domain=example",raw.replace("Strict","None"),
            raw.replace(value,"invalid"))){
            assertTrue(runCatching { sessionCookie(bad) }.isFailure)
        }
    }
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
