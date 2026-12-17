package net.routerx.mobile

import android.content.Context
import android.content.RestrictionsManager
import android.util.Base64
import java.security.MessageDigest
import org.json.JSONObject
import java.io.File
import java.security.cert.CertificateFactory
import java.security.cert.X509Certificate

internal fun Context.gameHome(): File = File(filesDir, "managed").takeIf { it.isDirectory }
    ?: File(filesDir, "personal").takeIf { it.isDirectory } ?: filesDir

internal object Enrollment {
    private val fields = setOf("leaf.der", "trust.der", "platform-ca.der", "catalog.pub",
        "authority.pub", "platform.addr", "platform.name")

    @Volatile private var allowed = false
    fun available() = allowed

    private fun managed(context: Context): String? {
        val restrictions = requireNotNull(context.getSystemService(RestrictionsManager::class.java))
            .applicationRestrictions
        if (restrictions.containsKey("routerx_device_v1")) {
            return requireNotNull(restrictions.getString("routerx_device_v1"))
        }
        return fixturePolicy(context)
    }

    // Only the explicit, foreground setup action can install a personal
    // profile. The confirmation value comes from the signed-in player portal.
    @Synchronized
    fun pair(context: Context, bytes: ByteArray, code: String) {
        require(bytes.size in 1..65536 && code.matches(Regex("[0-9a-f]{32}")))
        val expected = MessageDigest.getInstance("SHA-256").digest(bytes).copyOf(16)
        val actual = ByteArray(16) { i -> code.substring(2*i, 2*i+2).toInt(16).toByte() }
        require(MessageDigest.isEqual(expected, actual))
        val parent = context.filesDir
        val target = File(parent, "personal")
        check(!target.exists() && !File(parent,"managed").exists() && managed(context) == null)
        check(!File(parent,"leaf.der").exists() && !File(parent,"platform.addr").exists())
        val envelope = JSONObject(bytes.decodeToString(throwOnInvalidSequence = true))
        require(envelope.keys().asSequence().toSet() == setOf("Profile","Expires"))
        val now = System.currentTimeMillis() / 1000
        require(envelope.getLong("Expires") in (now+1)..(now+86400+300))
        val publicKey = DeviceKey.prepare(context)
        install(parent, target, envelope.getJSONObject("Profile").toString(), publicKey)
        allowed = false
    }

    @Synchronized
    fun sync(context: Context): Boolean {
        return try {
            val publicKey = DeviceKey.prepare(context)
            val policy = managed(context)
            val target = File(context.filesDir, "managed")
            val personal = File(context.filesDir, "personal")
            if (policy != null) {
                check(!personal.exists() && !File(context.filesDir, "leaf.der").exists())
                install(context.filesDir, target, policy, publicKey)
            } else {
                check(!target.exists())
                if (personal.exists()) {
                    require(personal.isDirectory && personal.list()?.toSet() == fields)
                    verifyLeaf(File(personal, "leaf.der").readBytes(), publicKey)
                }
            }
            allowed = true
            true
        } catch (_: Exception) {
            allowed = false
            false
        }
    }

    private fun verifyLeaf(bytes: ByteArray, publicKey: ByteArray) {
        val leaf = CertificateFactory.getInstance("X.509")
            .generateCertificate(bytes.inputStream()) as X509Certificate
        leaf.checkValidity()
        require(bytes.contentEquals(leaf.encoded) && leaf.publicKey.encoded.contentEquals(publicKey))
        require(leaf.basicConstraints < 0 && leaf.extendedKeyUsage?.contains("1.3.6.1.5.5.7.3.2") == true)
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
        verifyLeaf(inputs.getValue("leaf.der"), publicKey)
        for (root in listOf("trust.der","platform-ca.der")) {
            val raw = inputs.getValue(root)
            val ca = CertificateFactory.getInstance("X.509").generateCertificate(raw.inputStream()) as X509Certificate
            ca.checkValidity()
            require(ca.basicConstraints >= 0 && ca.encoded.contentEquals(raw))
        }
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
