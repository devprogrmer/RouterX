package net.routerx.mobile

import java.security.MessageDigest
import org.junit.Assert.*
import org.junit.Test

class ApkSetTest {
    private val base = "b".repeat(64)
    private val first = "a".repeat(64)
    private val last = "c".repeat(64)

    @Test fun exactSetHasOneEncodingAndKeepsStandaloneCompatible() {
        assertEquals(base, ApkSet.identity(base, emptyList()))
        val canonical = "routerx/android-apks/1\n$base\n$first\n$last\n"
        val expected = MessageDigest.getInstance("SHA-256").digest(canonical.toByteArray()).toHexString()
        assertEquals(expected, ApkSet.identity(base, listOf(last, first)))
        assertEquals(expected, ApkSet.identity(base, listOf(first, last)))
        assertNotEquals(expected, ApkSet.identity(first, listOf(base, last)))
        assertNotEquals(expected, ApkSet.identity(base, listOf(first)))
    }

    @Test fun rejectsAmbiguityAndOversizeSets() {
        assertNull(ApkSet.identity(base, listOf(base)))
        assertNull(ApkSet.identity(base, listOf(first, first)))
        assertNull(ApkSet.identity(base, listOf("x".repeat(64))))
        assertNull(ApkSet.identity(base, listOf(first + "\n")))
        val splits = List(129) { it.toString(16).padStart(64, '0') }
        assertNotNull(ApkSet.identity(base, splits.take(128)))
        assertNull(ApkSet.identity(base, splits))
    }
}
