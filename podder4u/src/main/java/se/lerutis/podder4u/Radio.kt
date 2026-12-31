package se.lerutis.podder4u

import android.os.Handler
import android.os.Looper
import android.os.SystemClock.elapsedRealtime
import androidx.media3.common.*
import androidx.media3.exoplayer.ExoPlayer
import androidx.media3.session.*
import kotlinx.coroutines.flow.MutableStateFlow

@androidx.annotation.OptIn(androidx.media3.common.util.UnstableApi::class)
class Radio : MediaSessionService(), Player.Listener {
    companion object {
        var active: Radio? = null
            private set
        val timer = MutableStateFlow(0L)
    }
    private lateinit var player: ExoPlayer
    private lateinit var session: MediaSession
    private val clock = Sleep()
    private val handler = Handler(Looper.getMainLooper())
    private val prefs by lazy { getSharedPreferences("podder4u", MODE_PRIVATE) }
    private var last = ""
    private val tick = Runnable { checkTime() }
    private val checkpoint = object : Runnable {
        override fun run() {
            if (player.isPlaying) {
                save()
                handler.postDelayed(this, 60000)
            }
        }
    }
    override fun onCreate() {
        super.onCreate()
        player = ExoPlayer.Builder(this)
            .setAudioAttributes(AudioAttributes.Builder().setUsage(C.USAGE_MEDIA)
                .setContentType(C.AUDIO_CONTENT_TYPE_SPEECH).build(), true)
            .setHandleAudioBecomingNoisy(true).setWakeMode(C.WAKE_MODE_LOCAL).build()
        player.addListener(this)
        session = MediaSession.Builder(this, player).build()
        active = this
    }
    override fun onGetSession(controllerInfo: MediaSession.ControllerInfo) = session

    private var skipSession = false
    private var automatic = false
    private val boundary = Runnable { schedule() }

    fun schedule(changed: Boolean = false) {
        handler.removeCallbacks(boundary)
        if (changed && automatic) arm(0)
        if (changed) skipSession = false
        if (!player.isPlaying || !prefs.getBoolean("night", false)) return
        val window = Window(prefs.getInt("from",1320), prefs.getInt("to",420))
        val now = java.time.ZonedDateTime.now()
        if (window.contains(now.hour * 60 + now.minute) && !skipSession && timer.value == 0L)
            arm(prefs.getInt("nightLength",30), true)
        handler.postDelayed(boundary, window.untilNextStart(now))
    }

    fun arm(minutes: Int, auto: Boolean = false) {
        skipSession = minutes == 0 && player.playWhenReady
        automatic = auto && minutes != 0
        clock.set(minutes, elapsedRealtime())
        player.setPauseAtEndOfMediaItems(clock.end)
        timer.value = if (clock.end) -1L else clock.deadline
        checkTime()
    }
    fun refreshFade() = checkTime()
    private fun checkTime() {
        handler.removeCallbacks(tick)
        val now = elapsedRealtime()
        val fade = prefs.getBoolean("fade", true)
        val gain = clock.gain(now, fade)
        if (gain == 0f) {
            automatic = false
            clock.set(0, now)
            timer.value = 0
            player.pause()
            player.stop()
            save()
            player.volume = 1f
            return
        }
        player.volume = gain
        if (clock.deadline > 0) {
            val left = clock.left(now)
            handler.postDelayed(tick, when {
                !fade -> left
                left > 20000 -> left - 20000
                else -> minOf(500L, left)
            })
        }
    }
    private fun save(id: String = last, pos: Long = player.currentPosition) {
        if (id.isNotBlank()) prefs.edit().putLong("pos:$id", pos.coerceAtLeast(0)).apply()
    }
    override fun onPositionDiscontinuity(oldPosition: Player.PositionInfo, newPosition: Player.PositionInfo, reason: Int) {
        if (oldPosition.mediaItem?.mediaId != newPosition.mediaItem?.mediaId)
            oldPosition.mediaItem?.let { save(it.mediaId, oldPosition.positionMs) }
    }
    override fun onMediaItemTransition(mediaItem: MediaItem?, reason: Int) {
        last = mediaItem?.mediaId.orEmpty()
        if (clock.end && (reason == Player.MEDIA_ITEM_TRANSITION_REASON_AUTO || reason == Player.MEDIA_ITEM_TRANSITION_REASON_SEEK)) {
            player.pause()
            arm(0)
        }
        mediaItem?.let {
            prefs.edit().putString("last", last).putString("title", it.mediaMetadata.title.toString())
                .putString("show", it.mediaMetadata.artist.toString())
                .putString("art", it.mediaMetadata.artworkUri?.toString().orEmpty()).apply()
        }
    }
    private val idle = Runnable {
        if (!player.playWhenReady && player.playbackState != Player.STATE_ENDED) {
            save()
            player.stop()
            stopSelf()
        }
    }
    override fun onPlayWhenReadyChanged(playWhenReady: Boolean, reason: Int) {
        handler.removeCallbacks(idle)
        if (!playWhenReady) {
            skipSession = false
            handler.removeCallbacks(boundary)
            if (clock.end && reason == Player.PLAY_WHEN_READY_CHANGE_REASON_END_OF_MEDIA_ITEM) arm(0)
            handler.postDelayed(idle, 60000)
        }
    }
    override fun onIsPlayingChanged(isPlaying: Boolean) {
        handler.removeCallbacks(checkpoint)
        if (isPlaying) {
            checkTime()
            if (player.isPlaying) {
                schedule()
                handler.postDelayed(checkpoint, 60000)
            }
        } else { handler.removeCallbacks(boundary); save() }
    }
    override fun onPlaybackStateChanged(playbackState: Int) {
        if (playbackState == Player.STATE_ENDED) {
            if (clock.end) arm(0)
            save(last, 0)
        }
    }
    override fun onDestroy() {
        active = null
        timer.value = 0
        save()
        handler.removeCallbacksAndMessages(null)
        player.removeListener(this)
        session.release()
        player.release()
        super.onDestroy()
    }
}
