package io.github.zcag.lirik

import org.json.JSONException
import org.junit.Assert.*
import org.junit.Test

class ReleaseTest {
    @Test fun addresses() {
        assertEquals("https://lirik.example", serverUrl(" lirik.example/ "))
        assertEquals("http://192.0.2.1:8740", serverUrl("http://192.0.2.1:8740/x?y"))
        for (bad in listOf("", "ftp://a", "https://me@a.example", "two words")) assertNull(bad, serverUrl(bad))
    }

    @Test fun releases() {
        val r = Release.parse("""{"versionCode":9,"versionName":"1.9","apk":"/app/lirik.apk","sha256":"AB","notes":[{"v":9,"text":"new"},{"v":7,"text":"old"}]}""")
        assertEquals(listOf("new"), r.changes(7))
        assertEquals("ab", r.sha256)
        assertThrows(IllegalArgumentException::class.java) { Release.parse("""{"versionCode":9,"apk":"//evil.example/a.apk","sha256":"ab"}""") }
    }

    @Test fun `a server that answers with its web page offers no app`() {
        assertThrows(JSONException::class.java) { Release.parse("<!doctype html><title>lirik</title>") }
    }

    @Test fun `only this app from the same signer goes in`() {
        assertNull(apkProblem("a", setOf("k"), "a", setOf("k")))
        assertNotNull(apkProblem("a", setOf("k"), "b", setOf("k")))
        assertNotNull(apkProblem("a", setOf("k"), "a", setOf("other")))
        assertNotNull(apkProblem("a", emptySet(), "a", emptySet()))
    }
}
