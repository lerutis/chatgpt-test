package se.lerutis.podder4u

import java.time.ZonedDateTime
import org.junit.Test
import org.junit.Assert.*

class ScheduleTest {
    @Test fun overnight() {
        val w = Window(1320,420)
        assertFalse(w.contains(1319))
        assertTrue(w.contains(1320))
        assertTrue(w.contains(1439))
        assertTrue(w.contains(0))
        assertTrue(w.contains(419))
        assertFalse(w.contains(420))
    }
    @Test fun daytimeAndAllDay() {
        assertTrue(Window(60,120).contains(90))
        assertFalse(Window(60,120).contains(0))
        assertTrue(Window(60,60).contains(0))
    }
    @Test fun startWhilePlaying() {
        val w = Window(1320,420)
        assertEquals(500L,w.untilNextStart(ZonedDateTime.parse("2026-01-03T21:59:59.500+01:00[Europe/Stockholm]")))
        assertEquals(23 * 3600000L,w.untilNextStart(ZonedDateTime.parse("2026-03-28T22:00:00+01:00[Europe/Stockholm]")))
    }
    @Test fun dates() {
        val sample = published("Wed, 30 Dec 2026 10:00:00 +0100")
        assertTrue(sample > 0)
        assertEquals(sample,published("2026-12-30T09:00:00Z"))
        assertEquals(0L,published("n/a"))
    }
}
