package io.github.zcag.lirik

import io.github.zcag.nowstage.Info
import io.github.zcag.nowstage.InfoBlock
import org.json.JSONArray
import org.json.JSONObject
import java.text.DateFormat
import java.util.Date
import java.util.Locale

/** All lirik knows about the song [s] plays, as the web player's info card has it (web/src/lib/player/SongInfoCard.svelte). */
fun songInfo(s: Session): Info? {
    if (s.kind != "track") return null
    val lyrics = s.raw.optJSONObject("lyrics")?.takeIf { s.instrumental || s.lyrics != null }
    val fix = s.raw.optJSONObject("lyricsFix")
    val state = fix?.optString("state").orEmpty()
    return Info(
        listOfNotNull(about(s, lyrics?.optJSONObject("extras")), lyricsBlock(s, lyrics)),
        status = when (state) {
            "waiting" -> "Flagged, waiting to be fixed"
            "working" -> "Flagged, being fixed now"
            "fixed" -> "Lyrics fixed"
            "failed" -> "Could not be fixed"
            else -> null
        },
        statusMore = listOfNotNull(
            fix?.said("why")?.trimEnd('.', ' ')?.replaceFirstChar(Char::uppercase),
            fix?.said("at")?.takeIf { state == "fixed" }?.let(::day),
            if (state != "failed") null else fix?.said("retryAt")?.let { "It will be tried again ${day(it)}, or now if you flag it again" } ?: "Flag it again to have it retried",
        ).joinToString(". "),
        bad = state == "failed",
    )
}

private fun about(s: Session, x: JSONObject?): InfoBlock? {
    val (text, facts) = when {
        x?.optString("state") == "ready" -> {
            val languages = x.optJSONArray("languages").strings().ifEmpty { listOfNotNull(x.said("language")) }
            listOfNotNull(
                x.said("title")?.let { "“$it”" },
                x.said("about"),
                x.said("background"),
                x.optJSONObject("original")?.let { o ->
                    "Of ${o.optString("title")}" + o.said("artist")?.let { " by $it" }.orEmpty() + o.said("note")?.let { ": $it" }.orEmpty()
                },
            ) to (languages.map { Locale(it).getDisplayLanguage(Locale.ENGLISH) } + listOfNotNull(x.said("mood")) + x.optJSONArray("themes").strings())
                .joinToString(" · ")
        }
        x?.optString("state") == "failed" -> listOf("Couldn't write about it") to ""
        s.makesExtras && s.lyrics != null -> listOf("Reading the song, a moment…") to ""
        else -> return null
    }
    return InfoBlock("About the song", text, facts)
}

private fun lyricsBlock(s: Session, l: JSONObject?): InfoBlock {
    if (l == null) return InfoBlock("Lyrics", listOf(if (s.lyricsState == "looking") "Looking for them…" else "None found for this one"))
    val origin = l.optString("origin")
    val from = listOfNotNull(l.said("source"), mapOf("player" to "the player's own", "lookup" to "found by lirik", "manual" to "set by hand")[origin])
    val lines = s.lyrics?.lines.orEmpty()
    val timed = lines.count { it.words.isNotEmpty() }
    return InfoBlock("Lyrics", rows = listOfNotNull(
        "From" to from.joinToString(", ").ifEmpty { "Unknown" }.replaceFirstChar(Char::uppercase),
        "Timing" to when {
            s.instrumental -> "Instrumental"
            s.lyrics?.timed != true -> "Not synced"
            timed == 0 -> "Synced line by line"
            timed == lines.size -> "Synced line by line and word by word"
            else -> "Synced line by line, $timed of ${lines.size} lines word by word"
        },
        l.said("wordsBy")?.let { "Words timed by" to it },
        l.said("at")?.let { (mapOf("player" to "Sent", "manual" to "Set")[origin] ?: "Looked up") to day(it) },
        l.said("note")?.let { "Note" to it },
        l.said("record")?.let { "Record" to it },
        l.said("match")?.let { "Matched on" to it },
    ))
}

private fun day(at: String) = DateFormat.getDateInstance(DateFormat.MEDIUM).format(Date(epochMillis(at)))

private fun JSONObject.said(k: String) = optString(k).ifBlank { null }

private fun JSONArray?.strings() = this?.let { a -> List(a.length()) { a.optString(it) } }.orEmpty()
