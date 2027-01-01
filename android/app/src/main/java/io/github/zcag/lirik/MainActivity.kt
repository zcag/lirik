package io.github.zcag.lirik

import android.annotation.SuppressLint
import android.app.Activity
import android.app.AlertDialog
import android.content.ComponentName
import android.content.Intent
import android.graphics.Color
import android.net.Uri
import android.net.http.SslError
import android.os.Build
import android.os.Bundle
import android.provider.Settings
import android.text.InputType
import android.view.Gravity
import android.view.WindowManager
import android.webkit.CookieManager
import android.webkit.JavascriptInterface
import android.webkit.SslErrorHandler
import android.webkit.WebResourceError
import android.webkit.WebResourceRequest
import android.webkit.WebView
import android.webkit.WebViewClient
import android.widget.Button
import android.widget.EditText
import android.widget.LinearLayout
import android.widget.TextView
import android.widget.Toast
import org.json.JSONObject
import java.util.concurrent.Executors
import kotlin.concurrent.thread

/** The lirik web app in a WebView, signed in with the token; first it asks for the server and connects this phone. */
class MainActivity : Activity() {
    private var web: WebView? = null
    private val io = Executors.newSingleThreadExecutor()
    private var awaitingPermission = false
    private var offered: AlertDialog? = null
    private val accepted = mutableSetOf<String>()

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        if (Prefs(this).ready) open() else setup()
    }

    override fun onResume() {
        super.onResume()
        Updater.watch(this)
        Updater.check(this)
        if (awaitingPermission) {
            awaitingPermission = false
            if (packageManager.canRequestPackageInstalls()) update() else updateFailed("Installing apps from lirik is not allowed on this phone.")
        } else updateChanged()
    }

    override fun onPause() {
        Updater.watch(null)
        super.onPause()
    }

    fun updateChanged() {
        web?.evaluateJavascript("window.dispatchEvent(new Event('lirik-app'))", null)
        offerUpdate()
    }

    private fun offerUpdate() {
        if (offered?.isShowing == true) return
        val r = Updater.offer(this) ?: return
        val changes = r.changes(BuildConfig.VERSION_CODE)
        val more = (changes.size - 5).takeIf { it > 0 }?.let { "\n\nand $it more" }.orEmpty()
        offered = AlertDialog.Builder(this)
            .setTitle("lirik ${r.name} is ready")
            .setMessage(changes.take(5).joinToString("\n\n") { "• $it" }.ifEmpty { "You have ${BuildConfig.VERSION_NAME}." } + more)
            .setPositiveButton("Update") { _, _ -> update() }
            .setNegativeButton("Later") { _, _ -> Updater.putOff(this, r) }
            .setOnCancelListener { Updater.putOff(this, r) }
            .show()
    }

    private fun update() {
        if (!packageManager.canRequestPackageInstalls()) {
            awaitingPermission = true
            startActivity(Intent(Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES, Uri.parse("package:$packageName")))
        } else Updater.install(this)?.let(::updateFailed)
    }

    private fun updateFailed(why: String) {
        val link = Updater.link(this)
        AlertDialog.Builder(this)
            .setTitle("Not updated")
            .setMessage("$why\n\nThe same build is at $link")
            .setPositiveButton("Open in browser") { _, _ -> runCatching { startActivity(Intent(Intent.ACTION_VIEW, link)) } }
            .setNegativeButton("Close", null)
            .show()
    }

    private fun setup(error: String? = null, typed: Pair<String, String>? = null) {
        web = null
        val dp = resources.displayMetrics.density
        val p = Prefs(this)
        fun field(hint: String, value: String?, secret: Boolean = false) = EditText(this).apply {
            this.hint = hint
            setText(value.orEmpty())
            setSingleLine()
            inputType = if (secret) InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_PASSWORD else InputType.TYPE_TEXT_VARIATION_URI
        }
        val server = field("https://lirik.example.com", typed?.first ?: p.server)
        val token = field("Token (lirik token NAME on the server)", typed?.second ?: p.token, secret = true)
        val connect = Button(this).apply { text = "Connect" }
        val box = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            gravity = Gravity.CENTER_VERTICAL
            val pad = (24 * dp).toInt()
            setPadding(pad, pad, pad, pad)
            addView(TextView(context).apply { text = "lirik"; textSize = 32f })
            addView(TextView(context).apply { text = "Your lirik server's address and a token from it."; setPadding(0, 0, 0, pad / 2) })
            addView(server)
            addView(token)
            if (error != null) addView(TextView(context).apply { text = error; setTextColor(Color.rgb(200, 60, 60)) })
            addView(connect)
        }
        setContentView(box)
        connect.setOnClickListener {
            val t = token.text.toString().trim()
            val s = serverUrl(server.text.toString()) ?: return@setOnClickListener setup("That is not an address.", server.text.toString() to t)
            connect.isEnabled = false
            reach(s, t)
        }
    }

    /** Looks at the server before the token goes to it: a private certificate is trusted only when the owner says so. */
    private fun reach(server: String, token: String) = io.execute {
        val host = Uri.parse(server).host
        val typed = server to token
        val r = runCatching { Net.reach(server, Pin.decode(Prefs(this).pinFor(host))) }.getOrElse { Reach.Down(it.message ?: it.javaClass.simpleName) }
        when (r) {
            Reach.Ok -> connect(server, token)
            is Reach.Down -> runOnUiThread { setup("$host did not answer: ${r.why}", typed) }
            is Reach.Refused -> runOnUiThread { setup("Not connected: ${r.why}. Nothing was sent to it.", typed) }
            is Reach.Untrusted -> runOnUiThread {
                AlertDialog.Builder(this)
                    .setTitle(if (r.replaces) "Its certificate authority changed" else "A private certificate")
                    .setMessage("This phone can't check $host by itself. Trust it only if this is your own authority:\n\n${r.anchor.subjectX500Principal.name}\n${Pin.print(r.anchor)}")
                    .setPositiveButton("Trust it and connect") { _, _ ->
                        Prefs(this).pin = "$host ${Pin.encode(r.anchor)}"
                        io.execute { connect(server, token) }
                    }
                    .setNegativeButton("Cancel") { _, _ -> setup(typed = typed) }
                    .setOnCancelListener { setup(typed = typed) }
                    .show()
            }
        }
    }

    private fun connect(server: String, token: String) {
        val err = runCatching { Net.connect(this, server, token, Build.MODEL) }.exceptionOrNull()
        runOnUiThread { if (err == null) { open(); Updater.check(this, manual = true) } else setup("Could not connect: ${err.message}", server to token) }
    }

    @SuppressLint("SetJavaScriptEnabled")
    private fun open() {
        val p = Prefs(this)
        CookieManager.getInstance().setCookie(p.server, "lirik=${p.token}; path=/")
        val w = WebView(this).apply {
            settings.javaScriptEnabled = true
            settings.domStorageEnabled = true
            settings.mediaPlaybackRequiresUserGesture = false
            webViewClient = object : WebViewClient() {
                override fun onReceivedSslError(view: WebView, handler: SslErrorHandler, error: SslError) = certificate(handler, error)

                override fun onReceivedError(view: WebView, request: WebResourceRequest, error: WebResourceError) {
                    if (request.isForMainFrame && view === web) unanswered(error.description.toString())
                }
            }
            addJavascriptInterface(Native(), "lirikNative")
            setBackgroundColor(Color.BLACK)
        }
        web = w
        setContentView(w)
        w.loadUrl(p.server + "/")
        if (!listening()) askAccess()
    }

    /** The web view knows nothing of the trusted authority ([Prefs.pin]), so its certificate is checked here. */
    private fun certificate(handler: SslErrorHandler, error: SslError) {
        val url = Uri.parse(error.url)
        val host = url.host.orEmpty()
        val leaf = error.certificate.x509Certificate
        val pin = Pin.decode(Prefs(this).pinFor(host))
        val refuse = { why: String ->
            handler.cancel()
            if (host == Uri.parse(Prefs(this).server.orEmpty()).host) unanswered(why)
        }
        if (leaf == null || pin == null) return refuse("its certificate is not one this phone trusts")
        Pin.wrongName(leaf, host)?.let { return refuse(it) }
        if (runCatching { leaf.checkValidity() }.isFailure) return refuse("its certificate is not valid today")
        val key = "$host ${sha256(leaf.encoded)}"
        if (key in accepted) return handler.proceed()
        thread {
            val chain = runCatching { Pin.chainOf(host, if (url.port > 0) url.port else 443) }.getOrDefault(emptyList())
            val ok = chain.firstOrNull()?.encoded?.contentEquals(leaf.encoded) == true && Pin.validates(chain, pin)
            runOnUiThread { if (ok) { accepted += key; handler.proceed() } else refuse("its certificate is not from the authority you trusted") }
        }
    }

    private fun unanswered(why: String) {
        web = null
        val pad = (24 * resources.displayMetrics.density).toInt()
        setContentView(LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            gravity = Gravity.CENTER_VERTICAL
            setPadding(pad, pad, pad, pad)
            addView(TextView(context).apply { text = "No answer from lirik"; textSize = 24f })
            addView(TextView(context).apply { text = "${Prefs(context).server}: $why"; setPadding(0, pad / 3, 0, pad / 2) })
            addView(Button(context).apply { text = "Try again"; setOnClickListener { open() } })
            addView(Button(context).apply { text = "Change the server"; setOnClickListener { setup() } })
        })
    }

    private fun listening() = Settings.Secure.getString(contentResolver, "enabled_notification_listeners")
        ?.contains(ComponentName(this, Listener::class.java).flattenToString()) == true

    private fun askAccess() {
        AlertDialog.Builder(this)
            .setTitle("Show what this phone plays")
            .setMessage("lirik reads the players on this phone (Spotify, YouTube, podcasts) through notification access. It reads no notifications.")
            .setPositiveButton("Allow") { _, _ -> startActivity(Intent(Settings.ACTION_NOTIFICATION_LISTENER_SETTINGS)) }
            .setNegativeButton("Not now", null)
            .show()
    }

    inner class Native {
        @JavascriptInterface
        fun keepAwake(on: Boolean) = runOnUiThread {
            if (on) window.addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON) else window.clearFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
        }

        @JavascriptInterface
        fun setExtras(json: String) { Prefs(this@MainActivity).extras = json }

        @JavascriptInterface
        fun getExtras(): String? = Prefs(this@MainActivity).extras

        @JavascriptInterface
        fun openStage() = runOnUiThread { startActivity(Intent(this@MainActivity, StageActivity::class.java)) }

        /** `NativeApp` in the web app's native.svelte.ts. */
        @JavascriptInterface
        fun app(): String = JSONObject().put("version", BuildConfig.VERSION_NAME).put("server", Prefs(this@MainActivity).server)
            .put("update", Updater.state(this@MainActivity)).toString()

        @JavascriptInterface
        fun checkUpdate() = Updater.check(this@MainActivity, manual = true)

        @JavascriptInterface
        fun installUpdate() = runOnUiThread { update() }

        @JavascriptInterface
        fun changeServer() = runOnUiThread { setup() }

        @JavascriptInterface
        fun signOut() = runOnUiThread {
            Prefs(this@MainActivity).token = null
            Toast.makeText(this@MainActivity, "Signed out", Toast.LENGTH_SHORT).show()
            setup()
        }
    }

    @Deprecated("Deprecated in Java")
    override fun onBackPressed() {
        val w = web
        if (w != null && w.canGoBack()) w.goBack() else super.onBackPressed()
    }
}
