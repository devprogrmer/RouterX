package net.routerx.mobile

import android.content.pm.PackageInfo
import android.util.LruCache
import java.io.File
import java.security.MessageDigest

internal object ApkSet {
    private const val MAX_SPLITS = 128
    private const val MAX_BYTES = 16L * 1024 * 1024 * 1024

    private data class Part(val path: String, val size: Long, val modified: Long)
    private data class Build(val name: String, val uid: Int, val version: Long, val update: Long,
                             val parts: List<Part>)

    private val measured by lazy { LruCache<Build, String>(16) }

    private fun snapshot(pkg: PackageInfo): Build? {
        val info = pkg.applicationInfo ?: return null
        val splits = info.splitSourceDirs.orEmpty()
        val names = pkg.splitNames.orEmpty()
        if (names.size != splits.size || splits.size > MAX_SPLITS ||
            names.any { it.isBlank() } || names.toSet().size != names.size) return null
        val paths = listOf(info.sourceDir ?: return null) + splits.sorted()
        if (paths.distinct().size != paths.size) return null
        var budget = MAX_BYTES
        val parts = paths.map { path ->
            val file = File(path)
            val size = file.length()
            if (!file.isAbsolute || !file.isFile || size !in 1L..budget) return null
            budget -= size
            Part(path, size, file.lastModified())
        }
        return Build(pkg.packageName, info.uid, pkg.longVersionCode, pkg.lastUpdateTime, parts)
    }

    private fun measure(part: Part, buffer: ByteArray): String? {
        val digest = MessageDigest.getInstance("SHA-256")
        File(part.path).inputStream().use { input ->
            var remaining = part.size
            while (remaining > 0) {
                if (Thread.currentThread().isInterrupted) return null
                val n = input.read(buffer, 0, minOf(buffer.size.toLong(), remaining).toInt())
                if (n <= 0) return null
                digest.update(buffer, 0, n)
                remaining -= n.toLong()
            }
            if (input.read() != -1) return null
        }
        return digest.digest().toHexString()
    }

    // Hashes include each signed manifest, including the split's declared name.
    // Preserve the base position but ignore install order and device filenames.
    internal fun identity(base: String, splits: List<String>): String? {
        if (splits.size > MAX_SPLITS) return null
        val parts = listOf(base) + splits.sorted()
        if (parts.distinct().size != parts.size || parts.any { pin ->
            pin.length != 64 || pin.any { it !in '0'..'9' && it !in 'a'..'f' }
        }) return null
        if (splits.isEmpty()) return base
        val body = parts.joinToString("\n", "routerx/android-apks/1\n", "\n")
        return MessageDigest.getInstance("SHA-256").digest(body.toByteArray()).toHexString()
    }

    fun matches(pkg: PackageInfo, expected: String, cachedOnly: Boolean, current: () -> PackageInfo): Boolean {
        val before = snapshot(pkg) ?: return false
        val pin = measured.get(before) ?: run {
            // JNI admission and periodic checks must never hash a replacement
            // install on the forwarding thread. A fresh start can measure it.
            if (cachedOnly) return false
            val buffer = ByteArray(65536)
            val hashes = before.parts.map { measure(it, buffer) ?: return false }
            identity(hashes.first(), hashes.drop(1)) ?: return false
        }
        val after = current()
        if (after.applicationInfo?.enabled != true || after.sharedUserId != null ||
            snapshot(after) != before) return false
        measured.put(before, pin)
        return pin == expected
    }
}
