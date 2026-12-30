package se.lerutis.podder4u

import org.junit.Test
import org.junit.Assert.*

class SleepTest {
    @Test fun delayedCallback() {
        val s = Sleep()
        s.set(15, 700)
        assertEquals(900700L, s.deadline)
        assertEquals(0f, s.gain(905000, false), 0f)
    }
    @Test fun fadeAndCancel() {
        val s = Sleep()
        s.set(1, 0)
        assertEquals(1f, s.gain(40000, true), 0f)
        assertEquals(.5f, s.gain(50000, true), 0f)
        assertEquals(1f, s.gain(50000, false), 0f)
        s.set(0, 50000)
        assertEquals(1f, s.gain(60000, true), 0f)
    }
    @Test fun replaceAndEnd() {
        val s = Sleep()
        s.set(5, 0)
        s.set(10, 1000)
        assertEquals(301000L, s.left(300000))
        s.set(-1, 2000)
        assertTrue(s.end)
        assertEquals(0L, s.deadline)
        s.set(0, 3000)
        assertFalse(s.end)
    }
}
