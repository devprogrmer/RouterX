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
                      val signer: String, val voice: Boolean)

object Signed {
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

    fun installed(context: Context): String? = runCatching {
        if (!Enrollment.available()) return null
        val text = profile(context.gameHome().absolutePath) ?: return null
        val parts = text.split(' ')
        text.takeIf { parts.size == 7 && matches(context, parts[1], parts[2]) }
    }.getOrNull()

    // PackageManager controls the installed path. Recheck the UID, live
    // signer and update metadata on every use, including session renewal.
    private data class InstalledBuild(val name: String, val uid: Int, val version: Long,
        val update: Long, val path: String, val length: Long, val modified: Long)
    private val measured = object : android.util.LruCache<InstalledBuild,String>(16) {}

    private fun artifact(pkg: android.content.pm.PackageInfo): String? {
        val info = pkg.applicationInfo ?: return null
        // A digest of the base APK alone cannot identify a split install.
        if (!info.splitSourceDirs.isNullOrEmpty()) return null
        val file = File(info.sourceDir)
        val stamp = InstalledBuild(pkg.packageName, info.uid, pkg.longVersionCode,
            pkg.lastUpdateTime, file.path, file.length(), file.lastModified())
        if (!file.isFile || stamp.length <= 0) return null
        measured.get(stamp)?.let { return it }
        val digest = MessageDigest.getInstance("SHA-256")
        val block = ByteArray(65536)
        file.inputStream().use { input ->
            var remaining = stamp.length
            while (remaining > 0) {
                val n = input.read(block, 0, minOf(block.size.toLong(), remaining).toInt())
                if (n <= 0) return null
                digest.update(block, 0, n)
                remaining -= n.toLong()
            }
            if (input.read() != -1) return null
        }
        if (stamp.length != file.length() || stamp.modified != file.lastModified()) return null
        val result = digest.digest().joinToString("") { "%02x".format(it) }
        measured.put(stamp, result)
        return result
    }

    private fun matches(context: Context, name: String, signer: String): Boolean = runCatching {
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
        if (artifact(pkg) != pins[2]) return false
        val current = pm.getPackageInfo(name, 0)
        current.lastUpdateTime == pkg.lastUpdateTime && current.longVersionCode == pkg.longVersionCode &&
            current.applicationInfo?.sourceDir == info.sourceDir && current.applicationInfo?.uid == info.uid
    }.getOrDefault(false)

    fun choices(context: Context): List<GameChoice>? = runCatching {
        val rows = org.json.JSONArray(games(context.gameHome().absolutePath) ?: return null)
        require(rows.length() <= 1024)
        val seen = mutableMapOf<Pair<String,String>,Boolean>()
        (0 until rows.length()).mapNotNull { i ->
            val row = rows.getJSONObject(i)
            val pkg = row.getString("Package")
            val signer = row.getString("Signer")
            if (!seen.getOrPut(pkg to signer) { matches(context,pkg,signer) }) null
            else GameChoice(row.getString("ID"),row.getString("Game"),row.getString("Region"),
                pkg,signer,row.getBoolean("Voice"))
        }
    }.getOrNull()

    fun reserve(context: Context, choice: GameChoice): Boolean = runCatching {
        matches(context,choice.pkg,choice.signer) && start(context.gameHome().absolutePath,choice.id)==1
    }.getOrDefault(false)
}

enum class Phase { Idle, Connecting, Waiting, Forwarding, Failed }
object Session {
    val refresh = AtomicBoolean(false)
    var phase by mutableStateOf(Phase.Idle)
    var traffic by mutableStateOf<Traffic?>(null)
    var comparison by mutableStateOf<List<Long>?>(null)
}

class GameService : VpnService() {
    private val active = AtomicBoolean(false)
    private val stopping = AtomicBoolean(false)
    private var compare=false
    @Volatile private var approved = ""
    @Volatile private var reservation: String? = null
    private val connectivity by lazy { getSystemService(ConnectivityManager::class.java) }
    private var registered = false
    private var previous: Network? = null
    private val changes = object : ConnectivityManager.NetworkCallback() {
        override fun onAvailable(network: Network) {
            if (previous != null && previous != network && active.get()) Session.refresh.set(true)
            previous = network
        }
    }

    private val watch = java.util.concurrent.Executors.newSingleThreadScheduledExecutor()
    private var lastCheck = 0L
    private external fun forward(dir: String, text: String): Int

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        if (intent?.action == STOP) {
            stopping.set(true)
            if (!active.get()) stopSelf()
            return START_NOT_STICKY
        }
        if (intent?.action != START || !active.compareAndSet(false,true)) return START_NOT_STICKY
        stopping.set(false)
        compare=intent.getBooleanExtra("compare",false)
        Session.comparison=null
        Session.refresh.set(false)
        if (!registered) {
            previous = connectivity.activeNetwork
            registered = runCatching {
                connectivity.registerDefaultNetworkCallback(changes, android.os.Handler(mainLooper))
                true
            }.getOrDefault(false)
        }
        val manager = getSystemService(NotificationManager::class.java)
        manager.createNotificationChannel(NotificationChannel("gaming","RouterX", NotificationManager.IMPORTANCE_LOW))
        val open = PendingIntent.getActivity(this, 0, Intent(this, MainActivity::class.java), PendingIntent.FLAG_IMMUTABLE)
        startForeground(41,Notification.Builder(this,"gaming").setSmallIcon(android.R.drawable.ic_menu_compass)
            .setContentTitle("RouterX").setContentIntent(open).setOngoing(true).build())
        Session.traffic = null
        Session.phase = Phase.Connecting
        Thread({
            val result = runCatching {
                val state = Signed.sync(this)
                check(state > 0)
                approved = requireNotNull(Signed.installed(this))
                reservation = if (state == 1) Signed.reference() else null
                if (state == 1) watch.scheduleWithFixedDelay({
                    if (active.get() && !stopping.get()) {
                        val connected = Session.phase == Phase.Waiting || Session.phase == Phase.Forwarding
                        Signed.sync(this, if (connected) reservation.orEmpty() else "")
                    }
                }, 12L, 12L, java.util.concurrent.TimeUnit.SECONDS)
                check(prepare(this) == null)
                forward(gameHome().absolutePath, approved)
            }.getOrDefault(-1)
            android.os.Handler(mainLooper).post {
                if (!active.getAndSet(false)) return@post
                Session.comparison=null
                Session.traffic = null
                Session.phase = if (stopping.get() || result == 0) Phase.Idle else Phase.Failed
                stopSelf()
            }
        }, "RouterX-game").start()
        return START_NOT_STICKY
    }

    // JNI calls this after socket protection and QUIC authentication.
    fun openTun(): Int = runCatching {
        if (stopping.get() || !active.get() || approved != Signed.installed(this) || prepare(this) != null) return -1
        val fields = approved.split(' ')
        val hosts = fields[3].split(',').map { it.substringBeforeLast(':').removeSurrounding("[","]") }.distinct()
        val builder = Builder().setSession("RouterX").setBlocking(false)
            .addAllowedApplication(fields[1])
        // Native validation requires a canonical signed socket address.
        if (hosts.first().contains(':')) {
            builder.setMtu(1280)
                .addAddress("fd00:90::1",128)
                .allowFamily(OsConstants.AF_INET)
            hosts.forEach { builder.addRoute(it,128) }
        } else {
            builder.setMtu(1178)
                .addAddress("10.90.0.1",32)
                .allowFamily(OsConstants.AF_INET6)
            hosts.forEach { builder.addRoute(it,32) }
        }
        val tun = builder.establish() ?: return -1
        Session.phase = Phase.Waiting
        tun.use { it.detachFd() }
    }.getOrDefault(-1)

    fun keepRunning(): Boolean {
        if (stopping.get() || !active.get()) return false
        val now = android.os.SystemClock.elapsedRealtime()
        if (now >= lastCheck + 2000L) {
            lastCheck = now
            val current = Signed.installed(this) ?: return false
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

    fun metrics(micros: Long, sent: Long, received: Long, delta: Long, loss: Long, sent2: Long, received2: Long): Boolean {
        if (active.get() && !stopping.get()) Session.traffic = Traffic(micros,sent+sent2,received+received2,delta,loss,sent2,received2)
        return displayPrefs().getBoolean("slow",false)
    }

    // Read once per session by the native adapter, before TUN is opened.
    fun dataSaver() = displayPrefs().getBoolean("onDemand",false)
    fun compareGame() = compare && active.get() && !stopping.get()

    // The hosted debug APK reports stages only. No addresses, identifiers or samples.
    private fun comparisonStage(stage:String) {
        if (applicationInfo.flags and android.content.pm.ApplicationInfo.FLAG_DEBUGGABLE != 0)
            android.util.Log.d("RouterXComparison",stage)
    }

    fun comparisonReady(authorized:Boolean) {
        comparisonStage(if (authorized) "signed" else "unsupported")
    }

    fun comparison(choice:Long,direct:Long,relay:Long,alternate:Long,turn:Long) {
        if (!compareGame()) return
        comparisonStage(if (direct>0 && relay>0) "matched" else "incomplete")
        val result=listOf(choice,direct,relay,alternate,turn)
        Session.comparison=result
        android.os.Handler(mainLooper).postDelayed({
            if (Session.comparison === result) Session.comparison=null
        },10000L)
    }

    fun needsRebind() = Session.refresh.getAndSet(false)

    fun rebound() {
        if (compareGame()) comparisonStage("rebound")
        Session.comparison=null
        if (active.get() && !stopping.get()) {
            Session.traffic = null
            Session.phase = Phase.Waiting
        }
    }

    fun confirmed() { if (active.get()) Session.phase = Phase.Forwarding }

    override fun onRevoke() { stopping.set(true); if (!active.get()) stopSelf() }
    override fun onDestroy() {
        Session.comparison=null
        watch.shutdownNow()
        if (active.getAndSet(false) || Session.phase != Phase.Failed) Session.phase = Phase.Idle
        Session.traffic = null
        if (registered) connectivity.unregisterNetworkCallback(changes)
        registered = false
        super.onDestroy()
    }
    companion object { const val STOP = "net.routerx.mobile.STOP"
        const val START = "net.routerx.mobile.START" }
}
