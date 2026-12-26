package net.routerx.mobile

// Main-looper callbacks and the native service thread share one transition.
// Ignore late loss events and never consume a request while the radio is idle.
internal class PathRecovery(initial: Long?) {
    private var current = initial
    private var pending = false
    private var attempts = 0
    private var earliest = 0L
    private var lostAt: Long? = null

    @Synchronized fun available(id: Long) {
        if (id == current) return
        current = id
        lostAt = null
        pending = true
        attempts = 0
    }

    @Synchronized fun lost(id: Long, now: Long) {
        if (id != current) return
        current = null
        lostAt = now
    }

    @Synchronized fun expired(now: Long) = lostAt?.let { now - it >= 30_000L } == true

    @Synchronized fun take(now: Long, idle: Boolean, manual: Boolean): Boolean {
        if (manual) pending = true
        if (!pending || current == null || idle || now < earliest) return false
        pending = false
        earliest = now + (2000L shl attempts)
        attempts++
        return true
    }

    @Synchronized fun complete(success: Boolean): Boolean {
        if (success) attempts = 0
        else if (attempts >= 3) return false
        else pending = true
        return true
    }
}

internal fun allowMaintenance(active: Boolean, stopping: Boolean, idle: Boolean, restricted: Boolean) =
    active && !stopping && !idle && !restricted
