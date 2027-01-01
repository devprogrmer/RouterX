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
        check(!File(parent,"retiring").exists() && !File(parent,"personal.previous").exists() && !File(parent,"managed").exists() && managed(context) == null)
        check(!File(parent,"leaf.der").exists() && !File(parent,"platform.addr").exists())
        val envelope = JSONObject(bytes.decodeToString(throwOnInvalidSequence = true))
        require(envelope.keys().asSequence().toSet() == setOf("Profile","Expires"))
        val now = System.currentTimeMillis() / 1000
        require(envelope.getLong("Expires") in (now+1)..(now+86400+300))
        val publicKey = DeviceKey.prepare(context)
        val profile=envelope.getJSONObject("Profile")
        require(target.exists()==profile.has("Replacement"))
        if(target.exists()){
            val saved=context.getSharedPreferences("phone-integrity",Context.MODE_PRIVATE)
            check(saved.getString("personal",null)==fingerprint(target))
        }
        val serialized=if(target.exists()){
            require(profile.length()==1)
            val encoded=profile.getString("Replacement")
            require(encoded.matches(Regex("[A-Za-z0-9+/]+={0,2}")))
            """{"Replacement":"$encoded"}"""
        }else profile.toString()
        install(parent, target, serialized, publicKey)
        val stamp = fingerprint(target)
        check(context.getSharedPreferences("phone-integrity", Context.MODE_PRIVATE)
            .edit().putString("personal", stamp).commit())
        discardRetired(parent,"personal.previous")
        allowed = false
    }

    @Synchronized
    fun sync(context: Context): Boolean {
        return try {
            val parent = context.filesDir
            val retired = File(parent, "retiring")
            val active = File(parent, "managed")
            if (retired.exists() && !active.exists()) check(retired.renameTo(active))
            val previous=File(parent,"personal.previous")
            if(previous.exists()){
                val home=File(parent,"personal")
                val saved=context.getSharedPreferences("phone-integrity",Context.MODE_PRIVATE)
                    .getString("personal",null)
                if(!home.exists()){
                    check(saved==fingerprint(previous) && previous.renameTo(home))
                }else if(saved==fingerprint(home)){
                    discardRetired(parent,"personal.previous")
                }else{
                    check(saved==fingerprint(previous))
                    val staging=File(parent,"enrolling")
                    check(!staging.exists() && home.renameTo(staging) && previous.renameTo(home))
                }
            }
            val publicKey = DeviceKey.prepare(context)
            val policy = managed(context)
            val target = File(context.filesDir, "managed")
            val personal = File(context.filesDir, "personal")
            val integrity = context.getSharedPreferences("phone-integrity", Context.MODE_PRIVATE)
            val stamp = integrity.getString("personal", null)
            if (stamp != null) check(personal.isDirectory && fingerprint(personal) == stamp)
            val pinned = integrity.getString("managed-signer", null)
            if (pinned != null) {
                val key = File(target, "catalog.pub")
                check(key.length() == 32L && Base64.encodeToString(key.readBytes(), Base64.NO_WRAP) == pinned)
            }
            if (policy != null) {
                check(!personal.exists() && !File(context.filesDir, "leaf.der").exists())
                install(context.filesDir, target, policy, publicKey)
                if (pinned == null) {
                    val key = File(target, "catalog.pub").readBytes()
                    check(integrity.edit().putString("managed-signer", Base64.encodeToString(key, Base64.NO_WRAP)).commit())
                }
            } else {
                check(!target.exists())
                if (personal.exists()) {
                    require(personal.isDirectory && personal.list()?.toSet() == fields)
                    verifyLeaf(File(personal, "leaf.der").readBytes(), publicKey)
                    // Pin the existing private files once for pre-upgrade installations.
                    if (stamp == null) check(integrity.edit().putString("personal", fingerprint(personal)).commit())
                }
            }
            allowed = true
            true
        } catch (_: Exception) {
            allowed = false
            false
        }
    }

    private fun fingerprint(home: File): String {
        val hash = MessageDigest.getInstance("SHA-256")
        for (name in fields.sorted()) {
            val file = File(home, name)
            require(file.length() in 1L..8192L)
            hash.update(MessageDigest.getInstance("SHA-256").digest(file.readBytes()))
        }
        return Base64.encodeToString(hash.digest(), Base64.NO_WRAP)
    }

    private fun verifyLeaf(bytes: ByteArray, publicKey: ByteArray) {
        val leaf = CertificateFactory.getInstance("X.509")
            .generateCertificate(bytes.inputStream()) as X509Certificate
        leaf.checkValidity()
        require(bytes.contentEquals(leaf.encoded) && leaf.publicKey.encoded.contentEquals(publicKey))
        require(leaf.basicConstraints < 0 && leaf.extendedKeyUsage?.contains("1.3.6.1.5.5.7.3.2") == true)
    }

    private fun install(parent: File, target: File, policy: String, publicKey: ByteArray) {
        require(policy.length in 1..65536)
        val outer = JSONObject(policy)
        val record = if (outer.has("Replacement")) {
            require(target.name in setOf("managed","personal") && target.isDirectory)
            val encoded = outer.get("Replacement") as String
            require(policy == "{\"Replacement\":\"$encoded\"}")
            val raw = Base64.decode(encoded, Base64.NO_WRAP)
            require(raw.size in 101..49252 && Base64.encodeToString(raw, Base64.NO_WRAP) == encoded)
            val pin = File(target, "catalog.pub")
            require(pin.length() == 32L && Signed.verifyReplacement(pin.readBytes(), raw))
            raw
        } else null
        val data = if (record == null) outer else JSONObject(
            record.decodeToString(36, record.size - 64, throwOnInvalidSequence = true)
        )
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
            require(target.list()?.toSet() == fields)
            if (inputs.all { (name, value) -> File(target, name).let {
                    it.length() == value.size.toLong() && it.readBytes().contentEquals(value)
                } }) {
                if (target.name == "managed") discardRetired(parent)
                return
            }
            // Never replace an active identity. The next idle sync retries.
            require(record != null && Session.phase in setOf(Phase.Idle, Phase.Failed))
            val old = File(target, "leaf.der")
            require(old.length() in 1L..8192L)
            val der = old.readBytes()
            require(MessageDigest.getInstance("SHA-256").digest(der).contentEquals(record.copyOfRange(4,36)))
            val factory = CertificateFactory.getInstance("X.509")
            val previous = factory.generateCertificate(der.inputStream()) as X509Certificate
            val next = factory.generateCertificate(inputs.getValue("leaf.der").inputStream()) as X509Certificate
            require(previous.publicKey.encoded.contentEquals(publicKey) && next.notAfter.after(previous.notAfter))
            require(inputs.getValue("catalog.pub").contentEquals(File(target, "catalog.pub").readBytes()))
            if(target.name=="managed") discardRetired(parent)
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
        val retired = File(parent, if(target.name=="personal") "personal.previous" else "retiring")
        if (target.exists()) check(target.renameTo(retired))
        if (!staging.renameTo(target)) {
            if (retired.exists()) check(retired.renameTo(target))
            error("Could not activate device policy")
        }
        if (target.name == "managed") discardRetired(parent)
    }

    private fun discardRetired(parent: File, name:String="retiring") {
        val dir = File(parent, name)
        if (!dir.exists()) return
        val files = requireNotNull(dir.listFiles())
        require(files.all { it.name in fields && it.isFile })
        for (file in files) check(file.delete())
        check(dir.delete())
    }
}
