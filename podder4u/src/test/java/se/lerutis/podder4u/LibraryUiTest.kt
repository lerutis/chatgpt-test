package se.lerutis.podder4u

import android.content.Context
import androidx.compose.material3.MaterialTheme
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.test.core.app.ApplicationProvider
import org.junit.*
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import java.io.ByteArrayOutputStream

@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w412dp-h900dp")
class LibraryUiTest {
    @get:Rule val ui = createComposeRule()
    private val url = "https://example.invalid/rss?x=1&y=2"
    private val show = Show("Test & News", url, "", listOf(
        Episode("Latest item","https://example.invalid/2.mp3","Test & News","","2026-03-03"),
        Episode("Older item","https://example.invalid/1.mp3","Test & News","","2026-01-03")
    ))

    @Test fun cachedListAndOfflineUnfollow() {
        val ctx = ApplicationProvider.getApplicationContext<Context>()
        val lib = Library(ctx)
        lib.write(listOf(show))
        Assert.assertEquals(listOf(show), lib.load())
        ui.setContent { MaterialTheme { App(null, "System") {} } }
        ui.waitUntil(10000) { ui.onAllNodesWithText("Latest item").fetchSemanticsNodes().isNotEmpty() }
        ui.onNodeWithText("Latest item").assertIsDisplayed()
        ui.onNodeWithText("Library").performClick()
        ui.onNodeWithContentDescription("Unfollow Test & News").performClick()
        ui.onNodeWithText("Unfollow").performClick()
        ui.waitUntil(10000) { ui.onAllNodesWithText("Test & News").fetchSemanticsNodes().isEmpty() }
        Assert.assertTrue(lib.load().isEmpty())
        ui.onNodeWithText("Episodes").performClick()
        ui.onNodeWithText("Latest item").assertDoesNotExist()
    }

    @Test fun preferencesAndSchedule() {
        val ctx = ApplicationProvider.getApplicationContext<Context>()
        val prefs = ctx.getSharedPreferences("podder4u",0)
        var chosen = ""
        ui.setContent { MaterialTheme { Settings(prefs, "Dark", { chosen = it }, false, {}, {}) } }
        ui.onNodeWithText("Light").performClick()
        ui.runOnIdle { Assert.assertEquals("Light", chosen) }
        ui.onNodeWithTag("Automatic sleep timer").performClick()
        ui.onNodeWithText("45").performClick()
        ui.runOnIdle {
            Assert.assertTrue(prefs.getBoolean("night",false))
            Assert.assertEquals(45,prefs.getInt("nightLength",-1))
        }
    }

    @Test fun opmlRoundTrip() {
        val output = ByteArrayOutputStream()
        exportOpml(output, listOf(show))
        val imported = importOpml(output.toByteArray().inputStream())
        Assert.assertEquals(listOf(show.copy(episodes = emptyList())), imported)
    }
}
