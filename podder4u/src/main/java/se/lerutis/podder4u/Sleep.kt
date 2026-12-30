package se.lerutis.podder4u

class Sleep {
    var deadline = 0L
        private set
    var end = false
        private set
    fun set(minutes: Int, now: Long) {
        end = minutes == -1
        deadline = if (minutes > 0) now + minutes * 60000L else 0
    }
    fun left(now: Long) = (deadline - now).coerceAtLeast(0)
    fun gain(now: Long, fade: Boolean) = when {
        deadline == 0L -> 1f
        left(now) == 0L -> 0f
        !fade -> 1f
        else -> (left(now) / 20000f).coerceAtMost(1f)
    }
}
