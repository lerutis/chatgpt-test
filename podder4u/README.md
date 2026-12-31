# Podder4U

**Made in Sweden, Erik of Sweden**

A lightweight Android 8+ podcast player built with Kotlin, Jetpack Compose and Media3.

## [Download Podder4U 0.3.5 for Android (ZIP)](https://github.com/lerutis/chatgpt-test/actions/runs/52873011988/artifacts/18291157465)

Sign in to GitHub, download the ZIP, extract it and open **Podder4U.apk** on your phone. Requires Android 8 or later.

## Install

Already on **0.2.4**? Open the APK and choose **Update**. Keep the existing app installed to preserve your subscriptions, settings and playback progress. The original 0.1.1 uses another application ID and cannot be upgraded in place.

If the link expires, open [Android builds](https://github.com/lerutis/chatgpt-test/actions/workflows/podder4u.yml) and download the **Podder4U** artifact from a successful run. This is a debug build. The build checks the application ID, version code and signing certificate against 0.2.4. A missing signing key stops publication.

## Listen

- **Episodes** combines followed podcasts. Pull down to refresh, search by title, sort by date or filter to in-progress episodes. Cached lists are available offline. Audio requires a connection.
- **Library** has a minus button for each subscription. Unfollow works even if the feed is unavailable. Use **Settings → Export OPML** to back up subscriptions.
- **Settings** offers Light, Dark and System themes, compact rows and your preferred startup view.
- **Automatic sleep timer** is opt-in. The default window is 22:00–07:00 local time with a 30-minute countdown. The start is inclusive and the end exclusive. Equal times mean all day. A countdown in progress finishes even after the time window closes. Manual timers take priority.

- **Discover** searches the Swedish and US Apple Podcasts catalogs by default. Change the region for other markets. Availability varies by country. Each search requests up to 100 matches per market.
- **Discover → Add RSS feed** accepts a direct HTTPS RSS or Atom URL, including a private token link. The app validates it before adding it. Feeds requiring a separate login, browser cookies, DRM or plain HTTP are unsupported. The latest 150 playable feed entries are shown.
- **Library → Import OPML** imports HTTPS subscriptions from AntennaPod without overwriting existing ones. Playback history is not included.
- Tap an episode in Episodes or a podcast list to read its description, publication date and duration when available. Choose **Play**, **Resume** or **Add to queue**. Opening details leaves playback unchanged. Older cached entries may need a connection to fetch notes once. The active queue lives in the playback service. The last episode, positions, subscriptions and preferences are stored locally. Streaming only.
- Select 0.75–2× speed and a 1–120 minute timer or stop after the current episode. Timed sleep includes pauses while the service lives. The optional 20-second fade affects player volume only. Timers do not survive process termination.

## Battery and privacy

No periodic feed checks, analytics, shake detection or recurring system alarms. Search terms go to Apple. A direct HTTPS feed URL is fetched directly. Providers serve audio and artwork. Subscription URLs may contain private tokens and are stored locally. Only use trusted URLs.

The player uses Media3 local wake mode during playback. It saves progress each minute and on pause. After a minute paused, the service stops the stream. The timer checks an elapsed-realtime deadline at fade or stop, independent of playback position updates. The screen does not need to be on.

## Device test plan

1. Set a two-minute timer with a long episode and lock the phone. Check fade at 100 seconds and silence at 120 seconds. Resume at normal volume. Repeat at 1.5× with Bluetooth.
2. Queue two episodes. Select episode end and skip forward 30 seconds with 10 seconds remaining. Verify no sound from the next episode. Repeat without seeking.
3. Replace a timer, cancel during fade and check volume recovery. Pause and resume within one minute. Rotate the device and check the deadline.
4. Compare the same audio, network, volume, screen time and headset for one hour playing and two hours idle. Capture before and after with `adb shell dumpsys batterystats se.erikofsweden.podder4u`. Check CPU time, partial wake locks and traffic. Inspect service state with `adb shell dumpsys activity services se.erikofsweden.podder4u`. Battery savings have not been measured.

Related AntennaPod reports [#8185](https://github.com/AntennaPod/AntennaPod/issues/8185) and [#8591](https://github.com/AntennaPod/AntennaPod/issues/8591), plus [ClockSleepTimer](https://github.com/AntennaPod/AntennaPod/blob/develop/playback/service/src/main/java/de/danoeh/antennapod/playback/service/internal/ClockSleepTimer.java). They do not establish a common cause.

## Build

Run `gradle testDebugUnitTest assembleDebug` inside podder4u with JDK 17, Gradle 8.11.1 and Android SDK 35. Output is in build/outputs/apk/debug. Unit tests cover timer arithmetic, overnight windows, daylight saving time and publication dates. Audio, lock screen and energy use require device tests.
