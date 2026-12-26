package net.routerx.mobile

import org.junit.Assert.*
import org.junit.Test

class PathRecoveryTest {
    @Test fun replacementSurvivesLateLossAndDoze() {
        val path = PathRecovery(1)
        path.available(1)
        assertFalse(path.take(0, false, false))
        path.lost(1, 100)
        assertFalse(path.take(200, false, true))
        assertFalse(path.expired(30_099))
        assertTrue(path.expired(30_100))
        path.available(2)
        path.lost(1, 30_110)
        assertFalse(path.expired(61_000))
        assertFalse(path.take(61_000, true, false))
        assertTrue(path.take(61_001, false, false))
        assertTrue(path.complete(true))
        assertFalse(path.take(70_000, false, false))
    }

    @Test fun failuresBackOffAndStop() {
        val path = PathRecovery(1)
        path.available(2)
        assertTrue(path.take(0, false, false))
        assertTrue(path.complete(false))
        assertFalse(path.take(1999, false, false))
        assertTrue(path.take(2000, false, false))
        assertTrue(path.complete(false))
        assertFalse(path.take(5999, false, false))
        assertTrue(path.take(6000, false, false))
        assertFalse(path.complete(false))
    }

    @Test fun maintenanceRequiresAnActiveUnrestrictedSession() {
        for (flags in 0..15) {
            fun bit(mask: Int) = flags and mask != 0
            assertEquals(flags == 1, allowMaintenance(bit(1), bit(2), bit(4), bit(8)))
        }
    }
}
