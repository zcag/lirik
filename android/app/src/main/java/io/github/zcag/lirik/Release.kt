package io.github.zcag.lirik

import org.json.JSONObject
import java.io.File
import java.net.URI
import java.security.MessageDigest

private fun hex(bytes: ByteArray) = bytes.joinToString("") { "%02x".format(it) }

fun sha256(bytes: ByteArray) = hex(MessageDigest.getInstance("SHA-256").digest(bytes))

fun sha256(f: File): String {
    val d = MessageDigest.getInstance("SHA-256")
    f.inputStream().use { i -> val b = ByteArray(65536); while (true) { val n = i.read(b); if (n < 0) break; d.update(b, 0, n) } }
    return hex(d.digest())
}

/** The address someone typed, as `scheme://host[:port]`: https unless they said otherwise; null when it is not one. */
fun serverUrl(input: String): String? {
    val t = input.trim().trimEnd('/')
    if (t.isEmpty()) return null
    val u = runCatching { URI(if ("://" in t) t else "https://$t") }.getOrNull() ?: return null
    if (u.scheme !in setOf("http", "https") || u.host == null || u.userInfo != null) return null
    return "${u.scheme}://${u.host.lowercase()}" + if (u.port > 0) ":${u.port}" else ""
}

/** `/app/version.json`: the app the server has. */
class Release(val code: Int, val name: String, val apk: String, val sha256: String, val notes: List<Pair<Int, String>>) {
    /** What changed since [own], newest first. */
    fun changes(own: Int) = notes.filter { it.first in (own + 1)..code }.map { it.second }

    companion object {
        fun parse(json: String) = JSONObject(json).run {
            val code = getInt("versionCode")
            val apk = getString("apk")
            require(apk.startsWith("/") && !apk.startsWith("//") && !apk.startsWith("/\\")) { "the update is outside the server" }
            val notes = optJSONArray("notes")?.let { a -> List(a.length()) { a.getJSONObject(it) } }.orEmpty().map { it.getInt("v") to it.getString("text") }
            Release(code, optString("versionName", "$code"), apk, getString("sha256").lowercase(), notes)
        }
    }
}

/** Why an update must not be installed, or null when it is this app from the same signer. */
fun apkProblem(ownPackage: String, ownSigners: Set<String>, apkPackage: String?, apkSigners: Set<String>) = when {
    apkPackage != ownPackage -> "it is a different app (${apkPackage ?: "unreadable"})"
    apkSigners.isEmpty() || apkSigners != ownSigners -> "it is not signed by the key this app was installed with"
    else -> null
}
