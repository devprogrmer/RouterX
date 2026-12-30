package net.routerx.mobile

// Match the signed eight-echo result. The default decision (0) alone is
// ambiguous: native also returns it when the direct baseline was incomplete.
internal fun recommendation(values:List<Long>):Long? {
    if (values.size!=11 || values[4] !in 1L..250000L) return null
    fun complete(i:Int) = values[1+i] in 1L..250000L &&
        values[5+2*i] in 0L..250000L && values[6+2*i]==0L
    if (!complete(0)) return null
    return when (values[0]) {
        0L -> 0L.takeIf { complete(1) || complete(2) }
        1L -> 1L.takeIf { complete(1) }
        2L -> 2L.takeIf { complete(2) }
        else -> null
    }
}

// No game, account, endpoint or raw packet data. Preserve a missing reading
// across a rebind/expiry even when the connection later recovers.
internal data class Observation(val elapsedMs:Long, val sample:Traffic?)
internal data class RouteReport(
    val start:Long,
    val points:List<Observation> = emptyList(),
    val end:Long? = null
) {
    fun append(now:Long, sample:Traffic?):RouteReport {
        if (end!=null || now<start || (sample==null && points.lastOrNull()?.sample==null)) return this
        return copy(points=points.takeLast(59)+Observation(now-start,sample))
    }
    fun percentile(percent:Int):Long? {
        val ordered=points.mapNotNull { it.sample?.relayMicros?.takeIf { us -> us>0 } }.sorted()
        if (ordered.isEmpty() || (percent==95 && ordered.size<20)) return null
        return ordered[(ordered.size*percent-1)/100]
    }
    fun recovered():Boolean {
        val current=points.lastOrNull()?.sample ?: return false
        val previous=points.getOrNull(points.size-2) ?: return false
        return previous.sample==null ||
            (previous.sample.lossBasisPoints>0 && current.lossBasisPoints==0L)
    }
}

internal fun observeRoute(reports:List<RouteReport>, start:Long, now:Long, sample:Traffic?):List<RouteReport> {
    val first=reports.firstOrNull()
    if (first!=null && first.end==null && first.start==start)
        return listOf(first.append(now,sample))+reports.drop(1)
    if (sample==null || now<start) return reports
    return listOf(RouteReport(start).append(now,sample))+reports.take(4)
}
