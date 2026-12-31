package net.routerx.mobile

import android.content.Context
import android.content.RestrictionsManager
import android.os.Bundle
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.util.AtomicFile
import java.io.File
import java.security.KeyStore
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec

internal data class AccountAuthority(val host: String, val managed: Boolean)

internal object AccountBootstrap {
    private const val POLICY = "routerx_account_host"
    private const val KEY = "routerx.account.authority.v1"

    fun resolve(policy: Bundle, embedded: String): AccountAuthority? {
        if (policy.getBoolean("restrictions_pending")) return null
        val managed = policy.containsKey(POLICY)
        val value = if (managed) policy.getString(POLICY) else embedded
        return accountHost(value)?.let { AccountAuthority(it, managed) }
    }

    fun current(context: Context): AccountAuthority? = try {
        context.getSystemService(RestrictionsManager::class.java)?.applicationRestrictions
            ?.let { resolve(it, BuildConfig.ACCOUNT_HOST) }
    } catch (_: RuntimeException) { null }

    // The cache can confirm a binding but can never supply an authority.
    // A new signed package or administrator may rotate it without network access.
    @Synchronized
    fun bind(context: Context, authority: AccountAuthority): AccountAuthority {
        val file = AtomicFile(File(context.noBackupFilesDir, "account-authority.v1"))
        val store = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
        val key = if (store.containsAlias(KEY)) store.getKey(KEY, null) as SecretKey else {
            KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, "AndroidKeyStore").run {
                init(KeyGenParameterSpec.Builder(KEY, KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT)
                    .setBlockModes(KeyProperties.BLOCK_MODE_GCM)
                    .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE).build())
                generateKey()
            }
        }
        val expected = "${authority.managed}:${authority.host}".toByteArray()
        val cipher = Cipher.getInstance("AES/GCM/NoPadding")
        if (file.baseFile.isFile) {
            val bytes = file.readFully()
            require(bytes.size in 29..300)
            cipher.init(Cipher.DECRYPT_MODE, key, GCMParameterSpec(128, bytes, 0, 12))
            if (cipher.doFinal(bytes, 12, bytes.size - 12).contentEquals(expected)) return authority
        }
        cipher.init(Cipher.ENCRYPT_MODE, key)
        check(cipher.iv.size == 12)
        val record = cipher.iv + cipher.doFinal(expected)
        val output = file.startWrite()
        try {
            output.write(record)
            file.finishWrite(output)
        } catch (e: Exception) {
            file.failWrite(output)
            throw e
        }
        check(file.readFully().contentEquals(record))
        return authority
    }

    fun open(context: Context): PlayerApi? {
        val authority = current(context) ?: return null
        try { bind(context, authority) } catch (_: Exception) { return null }
        if (current(context) != authority) return null
        return PlayerApi(authority.host, { current(context)?.takeIf { it == authority }?.host })
    }
}
