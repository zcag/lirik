package io.github.zcag.lirik

import android.app.Activity
import android.content.Context
import android.content.Intent
import android.content.pm.PackageInfo
import android.content.pm.PackageManager
import android.net.Uri
import android.util.Log
import androidx.core.content.FileProvider
import org.json.JSONArray
import org.json.JSONException
import org.json.JSONObject
import java.io.File
import java.lang.ref.WeakReference
import kotlin.concurrent.thread

private const val PLAY_STORE = "com.android.vending"

/**
 * The app's own updates: the server names its build in `/app/version.json`; a newer one is downloaded and checked (the
 * hash, this package, the key this app was installed with), and goes in when someone taps Update. A server that has no
 * app to offer is no failure.
 */
object Updater {
    private const val EVERY = 3 * 3600_000L
    private const val AGAIN = 24 * 3600_000L
    @Volatile private var state = "none"
    @Volatile private var why: String? = null
    private var screen: WeakReference<MainActivity>? = null

    fun watch(a: MainActivity?) { screen = a?.let { WeakReference(it) } }

    private fun dir(c: Context) = File(c.filesDir, "update")

    private fun apk(c: Context, r: Release) = File(dir(c), "lirik-${r.code}.apk")

    /** The build that is downloaded and newer than this one. */
    fun waiting(c: Context) = Prefs(c).release?.let { runCatching { Release.parse(it) }.getOrNull() }
        ?.takeIf { it.code > BuildConfig.VERSION_CODE && apk(c, it).exists() }

    /** `AppUpdate` in the web app's native.svelte.ts. */
    fun state(c: Context): JSONObject {
        val r = waiting(c)
        val o = JSONObject().put("state", if (r != null) "ready" else state)
        r?.let { o.put("version", it.name).put("notes", JSONArray(it.changes(BuildConfig.VERSION_CODE))) }
        return o.putOpt("why", why)
    }

    private fun told(now: String, failed: String? = null) {
        state = now
        why = failed
        screen?.get()?.let { a -> a.runOnUiThread { a.updateChanged() } }
    }

    fun check(c: Context, manual: Boolean = false) {
        if (manual || System.currentTimeMillis() - Prefs(c).checkedAt > EVERY) thread { checkNow(c.applicationContext) }
    }

    @Synchronized fun checkNow(c: Context) {
        val p = Prefs(c)
        if (!p.ready) return
        told("checking")
        try {
            val json = Net.get(c, "/app/version.json")
            val r = Release.parse(json)
            p.checkedAt = System.currentTimeMillis()
            if (r.code <= BuildConfig.VERSION_CODE) {
                clear(c)
                return told("none")
            }
            val to = apk(c, r)
            if (!to.exists() || sha256(to) != r.sha256) {
                told("loading")
                clear(c)
                dir(c).mkdirs()
                val part = File(to.path + ".part")
                Net.download(c, r.apk, part)
                if (sha256(part) != r.sha256) error("the download is damaged")
                problem(c, part)?.let { error(it) }
                part.renameTo(to)
            }
            p.release = json
            told("none")
        } catch (e: Exception) {
            val unserved = e is HttpError && e.code == 404 || e is JSONException
            if (unserved) p.checkedAt = System.currentTimeMillis() else Log.w("lirik", "update check", e)
            told(if (unserved) "unserved" else "failed", if (unserved) null else e.message ?: e.javaClass.simpleName)
        }
    }

    private fun clear(c: Context) { dir(c).listFiles()?.forEach { it.delete() } }

    private fun problem(c: Context, apk: File): String? {
        val pm = c.packageManager
        fun signers(p: PackageInfo?) = p?.signingInfo?.apkContentsSigners.orEmpty().map { sha256(it.toByteArray()) }.toSet()
        val got = pm.getPackageArchiveInfo(apk.path, PackageManager.GET_SIGNING_CERTIFICATES)
        return apkProblem(c.packageName, signers(pm.getPackageInfo(c.packageName, PackageManager.GET_SIGNING_CERTIFICATES)), got?.packageName, signers(got))
    }

    /** What to bring up by itself: a waiting build, unless it was put off within the day. */
    fun offer(c: Context) = waiting(c)?.takeUnless { r ->
        val (code, at) = Prefs(c).putOff?.split(' ')?.mapNotNull { it.toLongOrNull() }?.takeIf { it.size == 2 } ?: listOf(0L, 0L)
        code == r.code.toLong() && System.currentTimeMillis() - at < AGAIN
    }

    fun putOff(c: Context, r: Release) { Prefs(c).putOff = "${r.code} ${System.currentTimeMillis()}" }

    /**
     * Opens Android's own installer on what waits, naming the Play Store as where it came from: Android Auto shows only
     * apps whose install record says so. By name, since another app may be the default for APK files and can't read this one.
     * Returns why it did not open.
     */
    fun install(a: Activity): String? {
        val r = waiting(a) ?: return "the download is gone"
        val file = apk(a, r)
        return runCatching {
            if (sha256(file) != r.sha256) { file.delete(); error("the download is damaged") }
            val view = Intent(Intent.ACTION_VIEW)
                .setDataAndType(FileProvider.getUriForFile(a, "${a.packageName}.files", file), "application/vnd.android.package-archive")
                .putExtra(Intent.EXTRA_NOT_UNKNOWN_SOURCE, true)
                .putExtra(Intent.EXTRA_INSTALLER_PACKAGE_NAME, PLAY_STORE)
                .putExtra("android.content.pm.extra.VERIFICATION_INSTALLER_PACKAGE", PLAY_STORE)
                .putExtra(Intent.EXTRA_REFERRER_NAME, "android-app://$PLAY_STORE")
                .addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION or Intent.FLAG_ACTIVITY_NEW_TASK)
            a.startActivity(view.setPackage(systemInstaller(a, view)))
        }.exceptionOrNull()?.let { Log.w("lirik", "install", it); it.message ?: it.javaClass.simpleName }
    }

    private fun systemInstaller(c: Context, view: Intent) =
        c.packageManager.queryIntentActivities(view, PackageManager.MATCH_SYSTEM_ONLY).firstOrNull()?.activityInfo?.packageName

    /** Where a browser gets the same build. */
    fun link(c: Context): Uri? = Prefs(c).server?.let { Uri.parse("$it/app/lirik.apk") }
}
