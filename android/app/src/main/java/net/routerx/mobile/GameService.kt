package net.routerx.mobile

import android.app.*
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.net.VpnService
import android.net.ConnectivityManager
import android.net.Network
import android.system.OsConstants
import androidx.compose.runtime.*
import java.io.File
import java.security.MessageDigest
import java.util.concurrent.atomic.AtomicBoolean

data class GameChoice(val id: String, val game: String, val region: String, val pkg: String,
                      val signer: String, val secondary: String, val revision: Long,
                      val search: String = "")

object Signed {
    external fun verifyReplacement(pin: ByteArray, record: ByteArray): Boolean
    private external fun games(path: String): String?
    private external fun start(path: String, id: String): Int
    private external fun bindKey(): Boolean
    init {
        System.loadLibrary("routerx_mobile")
        check(bindKey())
    }

    // Called by rustls on the requesting thread, including QUIC workers.
    @Suppress("unused")
    fun signHandshake(data: ByteArray): ByteArray = runCatching {
        DeviceKey.handshake(data)
    }.getOrElse { byteArrayOf() }
    private external fun profile(path: String): String?

    private external fun refresh(path: String, activeTag: String): Int
    external fun reference(): String?
    external fun release(path: String, tag: String): Int

    // Fetches never block the UI or the forwarding loop. A configured phone
    // must reach the platform for a new session. An active session can only
    // continue through a temporary outage to its last verified signed expiry.
    fun sync(context: Context, activeTag: String = ""): Int {
        if (!Enrollment.sync(context)) return -1
        if (!File(context.gameHome(),"platform.addr").exists()) return 2
        return runCatching { refresh(context.gameHome().absolutePath, activeTag) }.getOrDefault(-1)
    }

    fun installed(context: Context, cachedOnly: Boolean = false): String? = runCatching {
        if (!Enrollment.available()) return null
        val text = profile(context.gameHome().absolutePath) ?: return null
        val parts = text.split(' ')
        text.takeIf { parts.size == 7 && matches(context, parts[1], parts[2], cachedOnly) }
    }.getOrNull()

    // PackageManager controls the installed path. Recheck the UID, live
    // signer and update metadata on every use, including session renewal.
    private fun matches(context: Context, name: String, signer: String, cachedOnly: Boolean = false): Boolean = runCatching {
        if (name == context.packageName) return false
        val pm = context.packageManager
        val pkg = pm.getPackageInfo(name, PackageManager.GET_SIGNING_CERTIFICATES)
        val info = pkg.applicationInfo ?: return false
        if (!info.enabled || pkg.sharedUserId != null || pm.getPackagesForUid(info.uid)?.singleOrNull() != name) return false
        val cert = pkg.signingInfo?.apkContentsSigners?.singleOrNull() ?: return false
        val hash = MessageDigest.getInstance("SHA-256").digest(cert.toByteArray()).joinToString("") { "%02x".format(it) }
        val pins = signer.split(':')
        if (hash != pins[0]) return false
        if (pins.size == 1) return true
        if (pins.size != 3 || pins[1] != pkg.longVersionCode.toString() || pins[2].length != 64) return false
        ApkSet.matches(pkg, pins[2], cachedOnly) { pm.getPackageInfo(name, 0) }
    }.getOrDefault(false)

    fun choices(context: Context): List<GameChoice>? = runCatching {
        if (!Enrollment.sync(context)) return null
        val rows = org.json.JSONArray(games(context.gameHome().absolutePath) ?: return null)
        require(rows.length() <= 1024)
        if (rows.length() == 0) return emptyList()
        val revision = rows.getJSONObject(0).getLong("Revision")
        require(revision > 0)
        val seen = mutableMapOf<Pair<String,String>,Boolean>()
        val choices = (0 until rows.length()).mapNotNull { i ->
            val row = rows.getJSONObject(i)
            require(row.getLong("Revision") == revision)
            val secondary = row.getString("Secondary")
            require(secondary in listOf("", "voice", "matchmaking", "authentication"))
            require(row.getBoolean("Voice") == (secondary == "voice"))
            val pkg = row.getString("Package")
            val signer = row.getString("Signer")
            if (!seen.getOrPut(pkg to signer) { matches(context,pkg,signer) }) null
            else GameChoice(row.getString("ID"),row.getString("Game"),row.getString("Region"),
                pkg,signer,secondary,revision,row.optString("Search","").also {
                    require(it.toByteArray().size <= 386 && it.none(Char::isISOControl))
                })
        }
        val pin = File(context.gameHome(),"catalog.pub").readBytes()
        require(pin.size == 32)
        val key = pin.toHexString()
        val prefs = context.getSharedPreferences("catalog-revisions", Context.MODE_PRIVATE)
        synchronized(this) {
            val floor = prefs.getLong(key,0L)
            require(revision >= floor)
            if (revision > floor) check(prefs.edit().putLong(key,revision).commit())
        }
        choices
    }.getOrNull()

    // The device-bound ID includes the revision, region and companion.
    // Re-read once after consent. The platform rechecks If-Match atomically.
    fun reserve(context: Context, id: String, eligible: (GameChoice) -> Boolean): GameChoice? = runCatching {
        val row=choices(context)?.singleOrNull { it.id==id } ?: return null
        if (!eligible(row) || start(context.gameHome().absolutePath,id)!=1) return null
        row
    }.getOrNull()

    fun reserve(context: Context, choice: GameChoice): Boolean =
        reserve(context,choice.id) { it==choice } != null
}

enum class Phase { Idle, Connecting, Waiting, Forwarding, Failed }
object Session {
    var started by androidx.compose.runtime.mutableLongStateOf(0L)
    val refresh = AtomicBoolean(false)
    var game by mutableStateOf<String?>(null)
    var region by mutableStateOf<String?>(null)
    var phase by mutableStateOf(Phase.Idle)
    var traffic by mutableStateOf<Traffic?>(null,androidx.compose.runtime.referentialEqualityPolicy())
    var comparison by mutableStateOf<List<Long>?>(null,androidx.compose.runtime.referentialEqualityPolicy())
    var expired by mutableStateOf(false)
    internal var reports by mutableStateOf(emptyList<RouteReport>())
        private set
    // Test the originating service's flags while holding the same monitor
    // as teardown. A late JNI callback must not reopen a closed report.
    @Synchronized internal fun publish(active:AtomicBoolean, stopping:AtomicBoolean, write:()->Unit):Boolean {
        if (!active.get() || stopping.get()) return false
        write()
        return true
    }
    @Synchronized fun clearReports() { reports=emptyList() }
    @Synchronized fun observe(sample:Traffic?) {
        reports=observeRoute(reports,started,android.os.SystemClock.elapsedRealtime(),sample)
        traffic=sample
        expired=sample==null
    }
    @Synchronized fun expire(sample:Traffic) {
        if (traffic===sample) observe(null)
    }
    @Synchronized fun endReport(){
        comparison=null
        game=null
        reports.firstOrNull()?.takeIf { it.end==null }?.let {
            reports=listOf(it.copy(end=android.os.SystemClock.elapsedRealtime()))+reports.drop(1)
        }
        traffic=null
        region=null
        expired=false
    }
}

class GameService : VpnService() {
    private val active = AtomicBoolean(false)
    private val stopping = AtomicBoolean(false)
    private var metered=false
    private var compare=false
    @Volatile private var approved = ""
    @Volatile private var reservation: String? = null
    private val connectivity by lazy { getSystemService(ConnectivityManager::class.java) }
    private var registered = false
    private val power by lazy { getSystemService(android.os.PowerManager::class.java) }
    private val activity by lazy { getSystemService(android.app.ActivityManager::class.java) }
    private lateinit var recovery: PathRecovery
    private val changes = object : ConnectivityManager.NetworkCallback() {
        override fun onAvailable(network: Network) {
            if (active.get()) recovery.available(network.networkHandle)
        }
        override fun onLost(network: Network) {
            if (active.get()) recovery.lost(network.networkHandle, android.os.SystemClock.elapsedRealtime())
        }
    }

    private val watch = java.util.concurrent.Executors.newSingleThreadScheduledExecutor()
    private var lastCheck = 0L
    private var idle = false
    private external fun forward(dir: String, text: String): Int

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        if (intent?.action == STOP) {
            stopping.set(true)
            if (!active.get()) stopSelf()
            return START_NOT_STICKY
        }
        if (intent?.action != START) {
            if (!active.get()) stopSelf(startId)
            return START_NOT_STICKY
        }
        if (!active.compareAndSet(false,true)) return START_NOT_STICKY
        stopping.set(false)
        val selected=intent.getStringExtra("choice")
        compare=selected==null && intent.getBooleanExtra("compare",false)
        Session.comparison=null
        Session.refresh.set(false)
        if (!registered) {
            recovery = PathRecovery(connectivity.activeNetwork?.networkHandle)
            registered = runCatching {
                connectivity.registerDefaultNetworkCallback(changes, android.os.Handler(mainLooper))
                true
            }.getOrDefault(false)
        }
        val manager = getSystemService(NotificationManager::class.java)
        manager.createNotificationChannel(NotificationChannel("gaming","RouterX", NotificationManager.IMPORTANCE_LOW))
        val open = PendingIntent.getActivity(this, 0, Intent(this, MainActivity::class.java), PendingIntent.FLAG_IMMUTABLE)
        val cancel = PendingIntent.getService(this, 1, Intent(this,GameService::class.java).setAction(STOP),
            PendingIntent.FLAG_IMMUTABLE)
        val promoted = runCatching {
            startForeground(41,Notification.Builder(this,"gaming").setSmallIcon(android.R.drawable.ic_menu_compass)
                .setContentTitle("RouterX").setContentIntent(open).setOngoing(true)
                .addAction(Notification.Action.Builder(null, getString(android.R.string.cancel), cancel).build())
                .build())
        }.isSuccess
        if (!promoted || !registered || activity.isBackgroundRestricted) {
            active.set(false)
            Session.phase = Phase.Failed
            stopSelf(startId)
            return START_NOT_STICKY
        }
        Session.traffic = null
        Session.expired=false
        Session.region=null
        Session.started = android.os.SystemClock.elapsedRealtime()
        Session.phase = Phase.Connecting
        Thread({
            val result = runCatching {
                val choice=selected?.let { id ->
                    check(prepare(this)==null && !stopping.get())
                    requireNotNull(Signed.reserve(this,id) { row ->
                        val network=requireNotNull(connectivity.activeNetwork)
                        val caps=requireNotNull(connectivity.getNetworkCapabilities(network))
                        metered=!caps.hasCapability(android.net.NetworkCapabilities.NET_CAPABILITY_NOT_METERED)
                        row.signer.split(':').size==3 && row.region.isNotBlank() &&
                            caps.hasCapability(android.net.NetworkCapabilities.NET_CAPABILITY_INTERNET) &&
                            active.get() && !stopping.get() && prepare(this)==null
                    })
                }
                val state = Signed.sync(this)
                check(state > 0)
                approved = requireNotNull(Signed.installed(this))
                reservation = if (state == 1) Signed.reference() else null
                if (choice!=null) {
                    val fields=approved.split(' ')
                    check(state==1 && reservation!=null && fields[1]==choice.pkg && fields[2]==choice.signer)
                    check((fields[0]=="routerx/android/2")==choice.secondary.isNotEmpty())
                }
                check(Session.publish(active,stopping) {
                    Session.region=choice?.region
                    Session.game=approved.split(' ')[1]
                })
                if (state == 1) watch.scheduleWithFixedDelay({
                    if (allowMaintenance(active.get(), stopping.get(), power.isDeviceIdleMode, activity.isBackgroundRestricted)) {
                        val connected = Session.phase == Phase.Waiting || Session.phase == Phase.Forwarding
                        Signed.sync(this, if (connected) reservation.orEmpty() else "")
                        if (!Enrollment.available()) stopping.set(true)
                    }
                }, 12L, 12L, java.util.concurrent.TimeUnit.SECONDS)
                check(prepare(this) == null)
                forward(gameHome().absolutePath, approved)
            }.getOrDefault(-1)
            android.os.Handler(mainLooper).post {
                if (!active.getAndSet(false)) return@post
                Session.endReport()
                Session.phase = if (stopping.get() || result == 0) Phase.Idle else Phase.Failed
                stopSelf()
            }
        }, "RouterX-game").start()
        return START_NOT_STICKY
    }

    // JNI has verified the assignment and protected the relay socket.
    // TCP authenticates each new stream before forwarding any game bytes.
    fun openTun(): Int = runCatching {
        if (stopping.get() || !active.get() || approved != Signed.installed(this, cachedOnly = true) || prepare(this) != null) return -1
        val fields = approved.split(' ')
        val hosts = fields[3].split(',').map { it.substringBeforeLast(':').removeSurrounding("[","]") }.distinct()
        val builder = Builder().setSession("RouterX").setBlocking(false)
            .addAllowedApplication(fields[1])
        // Native validation requires a canonical signed socket address.
        val (v6, v4) = hosts.partition { it.contains(':') }
        builder.setMtu(if (v6.isEmpty()) 1178 else 1280)
        if (v4.isEmpty()) builder.allowFamily(OsConstants.AF_INET)
        else builder.addAddress("10.90.0.1",32)
        if (v6.isEmpty()) builder.allowFamily(OsConstants.AF_INET6)
        else builder.addAddress("fd00:90::1",128)
        v4.forEach { builder.addRoute(it,32) }
        v6.forEach { builder.addRoute(it,128) }
        val tun = builder.establish() ?: return -1
        tun.use {
            if (!Session.publish(active,stopping) { Session.phase=Phase.Waiting }) return -1
            it.detachFd()
        }
    }.getOrDefault(-1)

    fun keepRunning(): Boolean {
        if (stopping.get() || !active.get()) return false
        val now = android.os.SystemClock.elapsedRealtime()
        if (now >= lastCheck + 2000L) {
            lastCheck = now
            idle = power.isDeviceIdleMode
            if (activity.isBackgroundRestricted || recovery.expired(now) || prepare(this) != null) {
                stopping.set(true)
                return false
            }
            val current = Signed.installed(this, cachedOnly = true) ?: return false
            if (reservation != Signed.reference()) return false
            if (approved != current) {
                if (reservation == null || current.substringBeforeLast(' ') != approved.substringBeforeLast(' ')) return false
                val end = current.substringAfterLast(' ').toLongOrNull() ?: return false
                if (end <= (approved.substringAfterLast(' ').toLongOrNull() ?: return false)) return false
                approved = current
            }
        }
        return true
    }

    fun metrics(micros:Long, delta:Long, loss:Long, count:Long, source:Long,
                sent:Long, received:Long, sent2:Long, received2:Long,
                sent3:Long, received3:Long, sent4:Long, received4:Long):Boolean {
        val sample=destinationTraffic(micros,delta,loss,count,source,listOf(
            Packets(sent,received),Packets(sent2,received2),Packets(sent3,received3),Packets(sent4,received4)
        )) ?: return true
        if (Session.publish(active,stopping) { Session.observe(sample) }) {
            android.os.Handler(mainLooper).postDelayed({
                if(active.get()) Session.expire(sample)
            },15000L)
        }
        return power.isDeviceIdleMode || power.isPowerSaveMode || displayPrefs().getBoolean("slow",false)
    }

    // Read once per session by the native adapter, before TUN is opened.
    fun dataSaver() = metered || power.isPowerSaveMode || displayPrefs().getBoolean("onDemand",false)
    fun compareGame() = compare && active.get() && !stopping.get()

    // The hosted debug APK reports stages only. No addresses, identifiers or samples.
    private fun comparisonStage(stage:String) {
        if (applicationInfo.flags and android.content.pm.ApplicationInfo.FLAG_DEBUGGABLE != 0)
            android.util.Log.d("RouterXComparison",stage)
    }

    fun comparisonReady(authorized:Boolean) {
        comparisonStage(if (authorized) "signed" else "unsupported")
    }

    fun comparisonDetails(choice:Long,direct:Long,relay:Long,alternate:Long,turn:Long,
                          dj:Long,dm:Long,rj:Long,rm:Long,aj:Long,am:Long) {
        if (!compareGame()) return
        comparisonStage(if (direct>0 && relay>0) "matched" else "incomplete")
        val result=listOf(choice,direct,relay,alternate,turn,dj,dm,rj,rm,aj,am)
        if (!Session.publish(active,stopping) { Session.comparison=result }) return
        android.os.Handler(mainLooper).postDelayed({
            Session.publish(active,stopping) {
                if (Session.comparison === result) Session.comparison=null
            }
        },10000L)
    }

    fun needsRebind() = recovery.take(android.os.SystemClock.elapsedRealtime(),
        idle, Session.refresh.getAndSet(false))

    fun rebindFailed() {
        if (!recovery.complete(false)) stopping.set(true)
    }

    fun rebound() {
        recovery.complete(true)
        if (compareGame()) comparisonStage("rebound")
        Session.publish(active,stopping) {
            Session.comparison=null
            Session.observe(null)
            Session.expired=false
            Session.phase = Phase.Waiting
        }
    }

    fun confirmed() { Session.publish(active,stopping) { Session.phase = Phase.Forwarding } }

    override fun onRevoke() { stopping.set(true); if (!active.get()) stopSelf() }
    override fun onDestroy() {
        stopping.set(true)
        watch.shutdownNow()
        val wasActive=active.getAndSet(false)
        Session.endReport()
        if (wasActive || Session.phase != Phase.Failed) Session.phase = Phase.Idle
        if (registered) runCatching { connectivity.unregisterNetworkCallback(changes) }
        registered = false
        stopForeground(STOP_FOREGROUND_REMOVE)
        super.onDestroy()
    }
    companion object { const val STOP = "net.routerx.mobile.STOP"
        const val START = "net.routerx.mobile.START" }
}
