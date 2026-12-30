package se.lerutis.podder4u

import android.content.Context
import kotlinx.coroutines.*
import android.util.Xml
import org.json.*
import org.xmlpull.v1.XmlPullParser
import java.io.InputStream
import java.net.*
import java.io.File

data class Episode(val name: String, val url: String, val show: String, val art: String, val date: String = "", val timestamp: Long = published(date))
data class Show(val name: String, val url: String, val art: String, val episodes: List<Episode> = emptyList())

private fun <T> readUrl(url: String, read: (InputStream) -> T): T {
    require(url.startsWith("https://")) { "Enter an HTTPS address" }
    val c = URL(url).openConnection() as HttpURLConnection
    c.connectTimeout = 8000
    c.readTimeout = 12000
    c.setRequestProperty("User-Agent", "Podder4U/0.1 Android")
    return try { c.inputStream.buffered().use(read) } finally { c.disconnect() }
}

suspend fun search(text: String, region: String): List<Show> = kotlinx.coroutines.supervisorScope {
    if (text.startsWith("https://")) return@supervisorScope listOf(feed(text))
    require(!text.contains("://")) { "Use HTTPS for direct feeds" }
    val markets = if (region == "SE + US") listOf("SE", "US") else listOf(region)
    val replies = markets.map { market -> async(Dispatchers.IO) { runCatching { catalog(text, market) } } }.awaitAll()
    if (replies.all { it.isFailure }) throw replies.first().exceptionOrNull()!!
    replies.flatMap { it.getOrDefault(emptyList()) }.distinctBy { it.url }
}

private fun catalog(text: String, market: String): List<Show> {
    if (text.startsWith("https://")) return listOf(feed(text))
    val q = URLEncoder.encode(text, "UTF-8")
    return readUrl("https://itunes.apple.com/search?country=$market&media=podcast&entity=podcast&limit=100&term=$q") {
        val a = JSONObject(it.reader().readText()).getJSONArray("results")
        (0 until a.length()).map { i ->
            val o = a.getJSONObject(i)
            Show(o.optString("collectionName"), o.optString("feedUrl"), o.optString("artworkUrl600"))
        }.filter { s -> s.url.startsWith("https://") }.distinctBy { s -> s.url }
    }
}

private fun XmlPullParser.attr(key: String) = getAttributeValue(null, key).orEmpty()
fun importOpml(input: InputStream): List<Show> {
    val p = Xml.newPullParser()
    p.setInput(input, null)
    val result = mutableListOf<Show>()
    while (p.next() != XmlPullParser.END_DOCUMENT) {
        if (p.eventType == XmlPullParser.START_TAG && p.name == "outline") {
            val url = p.attr("xmlUrl")
            if (url.startsWith("https://")) result.add(Show(p.attr("title").ifBlank { p.attr("text").ifBlank { url } }, url, ""))
        }
    }
    return result.distinctBy { it.url }
}

fun feed(url: String): Show = readUrl(url) { input ->
    val p = Xml.newPullParser()
    p.setInput(input, null)
    var title = ""
    var art = ""
    var item = false
    var name = ""
    var date = ""
    var audio = ""
    val episodes = mutableListOf<Episode>()
    while (p.next() != XmlPullParser.END_DOCUMENT && episodes.size < 150) {
        if (p.eventType == XmlPullParser.START_TAG) when(p.name) {
            "item", "entry" -> { item = true; name = ""; date = ""; audio = "" }
            "title" -> if (item) name = p.nextText().trim() else if (title.isBlank()) title = p.nextText().trim()
            "image" -> if (!item && p.attr("href").isNotEmpty()) art = p.attr("href")
            "url" -> if (!item && art.isEmpty()) art = p.nextText().trim()
            "pubDate", "published" -> if (item) date = p.nextText().trim()
            "enclosure" -> if (item && !p.attr("type").startsWith("image")) audio = p.attr("url")
            "link" -> if (item && p.attr("rel") == "enclosure") audio = p.attr("href")
        }
        if (p.eventType == XmlPullParser.END_TAG && p.name in listOf("item","entry")) {
            if (audio.startsWith("https://")) episodes.add(Episode(name.ifBlank { title }, audio, title, art, date))
            item = false
        }
    }
    require(episodes.isNotEmpty()) { "No playable HTTPS episodes found" }
    Show(title.ifBlank { url }, url, art, episodes)
}

class Library(ctx: Context) {
    private val file = File(ctx.filesDir, "library.json")
    fun load(): List<Show> = runCatching {
        val a = JSONArray(file.readText())
        (0 until a.length()).map { i ->
            val o = a.getJSONArray(i)
            val title = o.getString(0)
            val art = o.getString(2)
            val rows = o.optJSONArray(3) ?: JSONArray()
            Show(title, o.getString(1), art, (0 until rows.length()).map { j ->
                val row = rows.getJSONArray(j)
                Episode(row.getString(0), row.getString(1), title, art, row.getString(2), row.getLong(3))
            })
        }
    }.getOrDefault(emptyList())
    @Synchronized fun write(shows: List<Show>) {
        val tmp = File(file.parentFile, "library.tmp")
        tmp.writeText(JSONArray(shows.map { listOf(it.name, it.url, it.art, it.episodes.map { e -> listOf(e.name, e.url, e.date, e.timestamp) }) }).toString())
        check(tmp.renameTo(file))
    }
}

fun exportOpml(out: java.io.OutputStream, shows: List<Show>) {
    val xml = Xml.newSerializer()
    xml.setOutput(out, "UTF-8")
    xml.startDocument("UTF-8", true)
    xml.startTag(null, "opml").attribute(null,"version","2.0")
    xml.startTag(null, "head").startTag(null,"title").text("Podder4U").endTag(null,"title").endTag(null,"head")
    xml.startTag(null,"body")
    shows.forEach { s ->
        xml.startTag(null,"outline").attribute(null,"type","rss").attribute(null,"text",s.name)
            .attribute(null,"xmlUrl",s.url).endTag(null,"outline")
    }
    xml.endTag(null,"body").endTag(null,"opml")
    xml.endDocument()
}

suspend fun fetchShows(shows: List<Show>): Map<String,Show> = coroutineScope {
    val slots = kotlinx.coroutines.sync.Semaphore(4)
    shows.map { old -> async(Dispatchers.IO) {
        slots.acquire()
        try {
            val result = feed(old.url)
            old.url to result.copy(art = result.art.ifBlank { old.art })
        } catch (e: CancellationException) { throw e }
        catch (_: Exception) { null }
        finally { slots.release() }
    } }.awaitAll().filterNotNull().toMap()
}
