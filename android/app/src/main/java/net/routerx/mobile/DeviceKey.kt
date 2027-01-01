package net.routerx.mobile

import android.content.Context
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.util.AtomicFile
import java.io.File
import java.security.KeyPairGenerator
import java.security.KeyStore
import java.security.PrivateKey
import java.security.Signature
import java.security.spec.ECGenParameterSpec

internal object DeviceKey {
    const val ALIAS = "routerx.game.v1"

    private fun store() = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }

    // Only a public SubjectPublicKeyInfo is exported for the managed issuer.
    // Never regenerate an enrolled identity on errors or missing credentials.
    @Synchronized
    fun prepare(context: Context): ByteArray {
        val keys = store()
        val leaf = File(context.gameHome(), "leaf.der")
        if (!keys.containsAlias(ALIAS)) {
            check(!leaf.exists() && !File(context.filesDir, "retiring").exists() &&
                !File(context.filesDir, "managed").exists() && !File(context.filesDir, "personal").exists())
            val generator = KeyPairGenerator.getInstance(KeyProperties.KEY_ALGORITHM_EC, "AndroidKeyStore")
            generator.initialize(KeyGenParameterSpec.Builder(ALIAS, KeyProperties.PURPOSE_SIGN)
                .setAlgorithmParameterSpec(ECGenParameterSpec("secp256r1"))
                .setDigests(KeyProperties.DIGEST_SHA256)
                .build())
            generator.generateKeyPair()
        }
        check(keys.getKey(ALIAS, null) is PrivateKey && keys.getKey(ALIAS, null).encoded == null)
        val publicKey = keys.getCertificate(ALIAS).publicKey.encoded
        val output = AtomicFile(File(context.filesDir, "device.spki"))
        if (output.baseFile.isFile && output.baseFile.readBytes().contentEquals(publicKey)) return publicKey
        val stream = output.startWrite()
        try {
            stream.write(publicKey)
            output.finishWrite(stream)
        } catch (e: Exception) {
            output.failWrite(stream)
            throw e
        }
        return publicKey
    }

    fun proveManagedEnrollment(challenge: String, install:String?=null): ByteArray {
        require(challenge.matches(Regex("[0-9a-f]{64}")))
        return Signature.getInstance("SHA256withECDSA").run {
            initSign(store().getKey(ALIAS, null) as PrivateKey)
            val prefix=if(install==null)"RouterX managed phone v1\n" else "RouterX managed install v1\n$install\n"
            update((prefix+challenge).toByteArray())
            sign()
        }
    }

    fun proveTrial(challenge:String, installation:String):ByteArray {
        val token=Regex("[0-9a-f]{64}")
        require(token.matches(challenge) && token.matches(installation))
        return Signature.getInstance("SHA256withECDSA").run {
            initSign(store().getKey(ALIAS,null) as PrivateKey)
            update("RouterX Android trial v1\n$installation\n$challenge".toByteArray())
            sign()
        }
    }

    fun handshake(data: ByteArray): ByteArray {
        // TLS 1.3 client CertificateVerify with a SHA-256 or SHA-384 transcript.
        val prefix = ByteArray(64) { 32 } + "TLS 1.3, client CertificateVerify".toByteArray() + byteArrayOf(0)
        require((data.size - prefix.size) in listOf(32,48) && data.copyOf(prefix.size).contentEquals(prefix))
        val key = store().getKey(ALIAS, null) as PrivateKey
        return Signature.getInstance("SHA256withECDSA").run {
            initSign(key)
            update(data)
            sign()
        }
    }
}
