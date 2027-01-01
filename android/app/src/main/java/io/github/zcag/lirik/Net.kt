package io.github.zcag.lirik

import android.content.Context
import org.json.JSONObject
import java.io.File
import java.io.IOException
import java.net.HttpURLConnection
import java.net.URL
import java.security.KeyStore
import java.security.cert.X509Certificate
import javax.net.ssl.HttpsURLConnection
import javax.net.ssl.SSLContext
import javax.net.ssl.SSLException
import javax.net.ssl.SSLSocketFactory
import javax.net.ssl.TrustManagerFactory
import javax.net.ssl.X509TrustManager

class HttpError(val code: Int, said: String) : Exception(said.ifEmpty { "HTTP $code" })

/** lirik's API with the owner token, and the report hook with its secret. */
object Net {
    fun open(c: Context, path: String, bearer: String? = Prefs(c).token): HttpURLConnection {
        val url = if (path.startsWith("http")) path else Prefs(c).server + path
        return (URL(url).openConnection() as HttpURLConnection).apply {
            connectTimeout = 10_000
            readTimeout = 30_000
            val anchor = Pin.decode(Prefs(c).pinFor(this.url.host))
            if (this is HttpsURLConnection && anchor != null) sslSocketFactory = trusting { Pin.validates(it, anchor) }
            if (bearer != null) setRequestProperty("Authorization", "Bearer $bearer")
        }
    }

    fun get(c: Context, path: String) = call(open(c, path)) { it.inputStream.bufferedReader().readText() }

    fun bytes(c: Context, path: String) = call(open(c, path)) { it.inputStream.readBytes() }

    fun download(c: Context, path: String, to: File) =
        call(open(c, path)) { conn -> conn.inputStream.use { i -> to.outputStream().use { i.copyTo(it) } } }

    fun send(c: Context, path: String, body: JSONObject?, method: String = "POST", bearer: String? = Prefs(c).token, readTimeout: Int = 30_000): String {
        val conn = open(c, path, bearer)
        conn.readTimeout = readTimeout
        try {
            conn.requestMethod = method
            if (body != null) {
                conn.doOutput = true
                conn.setRequestProperty("Content-Type", "application/json")
                conn.outputStream.use { it.write(body.toString().toByteArray()) }
            }
            val code = conn.responseCode
            val said = runCatching { (if (code in 200..299) conn.inputStream else conn.errorStream)?.bufferedReader()?.readText() }.getOrNull().orEmpty()
            if (code !in 200..299) throw HttpError(code, runCatching { JSONObject(said).optString("error") }.getOrNull() ?: "")
            return said
        } finally {
            conn.disconnect()
        }
    }

    private fun <T> call(conn: HttpURLConnection, read: (HttpURLConnection) -> T): T {
        try {
            if (conn.responseCode !in 200..299) throw HttpError(conn.responseCode, "")
            return read(conn)
        } finally {
            conn.disconnect()
        }
    }

    /** Connects this phone: checks the token, then makes its report hook source once and keeps its secret. */
    fun connect(c: Context, server: String, token: String, device: String) {
        call(open(c, "$server/api/v1/sources", token)) { it.inputStream.readBytes() }
        val p = Prefs(c)
        if (server != p.server) {
            p.hook = null
            p.secret = null
        }
        p.server = server
        p.token = token
        if (p.hook == null || p.secret == null) {
            val id = JSONObject(send(c, "/api/v1/sources", JSONObject().put("kind", "player").put("label", device))).getLong("id")
            Thread.sleep(300)
            val h = JSONObject(get(c, "/api/v1/sources/$id/hook"))
            p.hook = h.getString("path")
            p.secret = h.getString("secret")
        }
    }

    /** Whether [server] answers and how its certificate stands with this phone, before anything is sent to it. */
    fun reach(server: String, trusted: X509Certificate?): Reach {
        val u = URL(server)
        val conn = u.openConnection() as HttpURLConnection
        conn.connectTimeout = 10_000
        conn.readTimeout = 10_000
        try {
            conn.responseCode
            return Reach.Ok
        } catch (e: SSLException) {
            if (conn !is HttpsURLConnection) return Reach.Down(e.message ?: "TLS failed")
        } catch (e: IOException) {
            return Reach.Down(e.message ?: e.javaClass.simpleName)
        } finally {
            conn.disconnect()
        }
        val chain = runCatching { Pin.chainOf(u.host, if (u.port > 0) u.port else 443) }
            .getOrElse { return Reach.Refused("the TLS handshake failed (${it.message ?: it.javaClass.simpleName})") }
        val leaf = chain.firstOrNull() ?: return Reach.Refused("it sent no certificate")
        Pin.wrongName(leaf, u.host)?.let { return Reach.Refused(it) }
        if (runCatching { leaf.checkValidity() }.isFailure) return Reach.Refused("its certificate is not valid today (valid ${Pin.day(leaf.notBefore)} to ${Pin.day(leaf.notAfter)})")
        if (trusted != null && Pin.validates(chain, trusted)) return Reach.Ok
        return Reach.Untrusted(caFor(server, chain) ?: chain.last(), replaces = trusted != null)
    }

    fun caFor(server: String, chain: List<X509Certificate>): X509Certificate? = casAt(server, chain).firstOrNull { Pin.validates(chain, it) }

    /** The server's /app/ca.crt, from the connection that presents this chain. It proves nothing by itself: callers check it. */
    fun casAt(server: String, chain: List<X509Certificate>): List<X509Certificate> = runCatching {
        val conn = URL("$server/app/ca.crt").openConnection() as HttpsURLConnection
        conn.connectTimeout = 10_000
        conn.readTimeout = 10_000
        conn.sslSocketFactory = trusting { it.firstOrNull()?.encoded?.contentEquals(chain[0].encoded) == true }
        try {
            if (conn.responseCode != 200) return emptyList()
            Pin.parseAll(conn.inputStream.readBytes())
        } finally {
            conn.disconnect()
        }
    }.getOrDefault(emptyList())

    private fun trusting(accept: (List<X509Certificate>) -> Boolean) = factory(trustManager(accept))

    private fun trustManager(accept: (List<X509Certificate>) -> Boolean): X509TrustManager {
        val system = TrustManagerFactory.getInstance(TrustManagerFactory.getDefaultAlgorithm())
            .apply { init(null as KeyStore?) }.trustManagers.filterIsInstance<X509TrustManager>().first()
        return Pin.trustManager(system, accept)
    }

    private fun factory(tm: X509TrustManager): SSLSocketFactory =
        SSLContext.getInstance("TLS").apply { init(null, arrayOf(tm), null) }.socketFactory
}

sealed class Reach {
    data object Ok : Reach()
    class Untrusted(val anchor: X509Certificate, val replaces: Boolean) : Reach()
    class Refused(val why: String) : Reach()
    class Down(val why: String) : Reach()
}
