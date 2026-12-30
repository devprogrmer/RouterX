package net.routerx.mobile

import org.junit.Assert.*
import org.junit.Test

class RouteEvidenceTest {
    @Test fun destinationBucketsFollowSignedOrdinalsAndOneTimingSource() {
        val slots=listOf(Packets(5,4),Packets(6,3),Packets(2,1),Packets(3,2))
        val sample=destinationTraffic(12500,-1,-1,4,2,slots)!!
        assertEquals(16L,sample.sent)
        assertEquals(10L,sample.received)
        assertEquals(6L,sample.secondSent)
        assertEquals(2,sample.measured)
        assertEquals(slots,sample.destinations)
        assertNull(destinationTraffic(12500,-1,-1,3,2,slots))
        assertNull(destinationTraffic(12500,-1,-1,4,4,slots))
        assertNull(destinationTraffic(12500,-1,-1,4,0,slots.drop(1)))
        assertNull(destinationTraffic(12500,-1,-1,4,0,slots.drop(1)+Packets(-1,3)))
        val empty=List(4){Packets(0,0)}
        assertEquals(1,destinationTraffic(1,-1,-1,1,0,empty)!!.destinations.size)
    }

    @Test fun incompleteOrConflictingResultsNeverAdvise() {
        val direct=listOf(0L,10000,20000,-1,22000,300,0,400,0,-1,-1)
        assertEquals(0L,recommendation(direct))
        assertNull(recommendation(direct.take(5)))
        assertNull(recommendation(direct.toMutableList().apply { set(0,2L) }))
        for(i in listOf(1,2,4,5,7)) {
            assertNull(recommendation(direct.toMutableList().apply { set(i,-1L) }))
        }
        assertNull(recommendation(direct.toMutableList().apply { set(6,1L) }))
        assertEquals(1L,recommendation(listOf(1L,50000,20000,-1,22000,300,0,400,0,-1,-1)))
        assertEquals(2L,recommendation(listOf(2L,50000,-1,20000,22000,300,0,-1,8,400,0)))
    }

    @Test fun boundedHistoryHasRealGapsAndNearestRank() {
        fun reading(i:Int,loss:Long=0L)=Traffic(i*1000L,10L,8L,0L,loss,0L,0L)
        var reports=emptyList<RouteReport>()
        for(i in 1..19) reports=observeRoute(reports,1L,i*1000L,reading(i))
        assertNull(reports.first().percentile(95))
        reports=observeRoute(reports,1L,19500L,null)
        assertNull(reports.first().points.last().sample)
        reports=observeRoute(reports,1L,20000L,reading(20))
        val report=reports.single()
        assertTrue(report.recovered())
        assertEquals(10000L,report.percentile(50))
        assertEquals(19000L,report.percentile(95))
        val loss=report.append(21000,reading(21,200))
        assertFalse(loss.recovered())
        assertFalse(loss.append(22000,reading(22,-1)).recovered())
        assertTrue(loss.append(22000,reading(22)).recovered())
        for(i in 21..85) reports=observeRoute(reports,1L,i*1000L,reading(i))
        assertEquals(60,reports.single().points.size)
        for(i in 1..6) {
            reports=listOf(reports.first().copy(end=i*100000L))+reports.drop(1)
            reports=observeRoute(reports,i*100000L,i*100000L+1,reading(1))
        }
        assertEquals(5,reports.size)
        assertEquals(200000L,reports.last().start)
    }
}
