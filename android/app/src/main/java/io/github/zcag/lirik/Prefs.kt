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
