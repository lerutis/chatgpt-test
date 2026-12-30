package se.lerutis.podder4u

import java.time.*
import java.time.format.DateTimeFormatter
import java.util.Locale

data class Window(val start: Int, val end: Int) {
    fun contains(minute: Int) = when {
        start == end -> true
        start < end -> minute in start until end
        else -> minute >= start || minute < end
    }

    fun untilNextStart(now: ZonedDateTime): Long {
        val today = now.toLocalDate()
        val at = LocalTime.of(start/60, start%60)
        val next = today.atTime(at).atZone(now.zone)
        val target = if (next.isAfter(now)) next else today.plusDays(1).atTime(at).atZone(now.zone)
        return Duration.between(now, target).toMillis().coerceAtLeast(1)
    }
}

private val rssDate = DateTimeFormatter.ofPattern("d MMM uuuu HH:mm:ss Z", Locale.ENGLISH)
fun published(raw: String): Long {
    val s = raw.trim()
    return runCatching { ZonedDateTime.parse(s, DateTimeFormatter.RFC_1123_DATE_TIME).toInstant().toEpochMilli() }
        .recoverCatching { OffsetDateTime.parse(s).toInstant().toEpochMilli() }
        .recoverCatching { OffsetDateTime.parse(s.substringAfter(", ").replace("UTC","+0000"), rssDate).toInstant().toEpochMilli() }
        .recoverCatching { LocalDate.parse(s.take(10)).atStartOfDay(ZoneOffset.UTC).toInstant().toEpochMilli() }
        .getOrDefault(0L)
}
