package net.routerx.mobile

import android.content.Context
import android.content.RestrictionsManager
import android.util.Base64
import org.json.JSONObject
import java.io.File
import java.security.cert.CertificateFactory
import java.security.cert.X509Certificate

internal fun Context.gameHome(): File = File(filesDir, "managed").takeIf { it.isDirectory } ?: filesDir

internal object Enrollment {
    private val fields = setOf("leaf.der", "trust.der", "platform-ca.der", "catalog.pub",
        "authority.pub", "platform.addr", "platform.name")

    @Volatile private var allowed = false
    fun available() = allowed

    // Only the OS management channel can supply the initial anchors in
    // release builds. Never read credentials from intents or the network.
    @Synchronized
    fun sync(context: Context): Boolean {
        return try {
            val publicKey = DeviceKey.prepare(context)
            val policy = requireNotNull(context.getSystemService(RestrictionsManager::class.java))
                .applicationRestrictions.getString("routerx_device_v1")?.takeIf { it.isNotBlank() }
                ?: fixturePolicy(context)
            val target = File(context.filesDir, "managed")
            if (policy != null) {
                require(!File(context.filesDir, "leaf.der").exists() || target.isDirectory)
                install(context.filesDir, target, policy, publicKey)
            } else {
                check(!target.exists())
            }
            allowed = true
            true
        } catch (_: Exception) {
            allowed = false
            false
        }
    }

    private fun install(parent: File, target: File, policy: String, publicKey: ByteArray) {
        require(policy.length in 1..49152)
        val data = JSONObject(policy)
        require(data.keys().asSequence().toSet() == fields)
        val inputs = fields.associateWith { name ->
            val encoded = data.get(name) as String
            val bytes = Base64.decode(encoded, Base64.NO_WRAP)
            require(bytes.size in 1..8192 && Base64.encodeToString(bytes, Base64.NO_WRAP) == encoded)
            bytes
        }
        val leaf = CertificateFactory.getInstance("X.509")
            .generateCertificate(inputs.getValue("leaf.der").inputStream()) as X509Certificate
        leaf.checkValidity()
        require(leaf.publicKey.encoded.contentEquals(publicKey))
        require(leaf.basicConstraints < 0 && leaf.extendedKeyUsage?.contains("1.3.6.1.5.5.7.3.2") == true)
        for (pin in listOf("catalog.pub", "authority.pub")) {
            val key = inputs.getValue(pin)
            require(key.size == 32 && key.any { it != 0.toByte() })
        }
        for (setting in listOf("platform.name", "platform.addr")) {
            val raw = inputs.getValue(setting)
            require(raw.size <= 253 && raw.all { it.toInt() in 33..126 })
        }
        if (target.exists()) {
            // A changed policy cannot swap an active connection's roots.
            require(inputs.all { (name, value) -> File(target, name).readBytes().contentEquals(value) })
            return
        }
        val staging = File(parent, "enrolling")
        require(staging.isDirectory || staging.mkdir())
        require(staging.list()?.all { it in fields } == true)
        for ((name, value) in inputs) {
            File(staging, name).outputStream().use { out ->
                out.write(value)
                out.fd.sync()
            }
        }
        check(staging.renameTo(target))
    }
}
