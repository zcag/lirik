package io.github.zcag.lirik

import android.content.Context
import org.json.JSONObject

/** Where the lirik server is and how this phone talks to it: the owner token, and the report hook it posts to. */
class Prefs(c: Context) {
    private val p = c.getSharedPreferences("lirik", Context.MODE_PRIVATE)

    var server: String?
        get() = p.getString("server", null)
        set(v) = p.edit().putString("server", v?.trimEnd('/')).apply()

    var token: String?
        get() = p.getString("token", null)
        set(v) = p.edit().putString("token", v).apply()

    var hook: String?
        get() = p.getString("hook", null)
        set(v) = p.edit().putString("hook", v).apply()

    var secret: String?
        get() = p.getString("secret", null)
        set(v) = p.edit().putString("secret", v).apply()

    /** The private authority trusted for a server, as "host pin" ([Pin]). */
    var pin: String?
        get() = p.getString("pin", null)
        set(v) = p.edit().putString("pin", v).apply()

    fun pinFor(host: String?) = pin?.split(' ')?.takeIf { it.size == 2 && it[0] == host }?.get(1)

    /** The server's version.json for the update that was last downloaded. */
    var release: String?
        get() = p.getString("release", null)
        set(v) = p.edit().putString("release", v).apply()

    var checkedAt: Long
        get() = p.getLong("checkedAt", 0)
        set(v) = p.edit().putLong("checkedAt", v).apply()

    /** The update last answered with Later, as "version time". */
    var putOff: String?
        get() = p.getString("putOff", null)
        set(v) = p.edit().putString("putOff", v).apply()

    /**
     * What this phone shows beside the lyrics ({"translation", "reading", "notes", "asked"}): one choice for the web app,
     * the stage and the car. "asked" is the last song ([Session.song]) a translation was turned on for by hand.
     */
    var extras: String?
        get() = p.getString("extras", null)
        set(v) = p.edit().putString("extras", v).apply()

    fun picked() = runCatching { JSONObject(extras ?: "{}") }.getOrDefault(JSONObject())

    val ready get() = server != null && token != null
}
