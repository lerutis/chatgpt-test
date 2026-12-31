package se.lerutis.podder4u

import android.app.TimePickerDialog
import android.content.SharedPreferences
import androidx.compose.foundation.layout.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.*
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.*

@Composable private fun Option(label: String, on: Boolean, change: (Boolean) -> Unit) {
    Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
        Text(label, Modifier.weight(1f))
        Switch(on, change, Modifier.testTag(label))
    }
}
@Composable private fun TimeChoice(label: String, value: Int, change: (Int) -> Unit) {
    val context = LocalContext.current
    OutlinedButton({
        TimePickerDialog(context, { _, h, m -> change(h * 60 + m) }, value/60, value%60, true).show()
    }) { Text("$label  %02d:%02d".format(value / 60, value % 60)) }
}

@Composable fun Settings(prefs: SharedPreferences, theme: String, changeTheme: (String) -> Unit,
                         compact: Boolean, changeCompact: (Boolean) -> Unit, export: () -> Unit) {
    var night by remember { mutableStateOf(prefs.getBoolean("night",false)) }
    var start by remember { mutableIntStateOf(prefs.getInt("from",1320)) }
    var end by remember { mutableIntStateOf(prefs.getInt("to",420)) }
    var length by remember { mutableIntStateOf(prefs.getInt("nightLength",30)) }
    var fade by remember { mutableStateOf(prefs.getBoolean("fade",true)) }
    var first by remember { mutableStateOf(prefs.getBoolean("first",true)) }
    fun update() {
        prefs.edit().putBoolean("night",night).putInt("from",start).putInt("to",end)
            .putInt("nightLength",length).apply()
        Radio.active?.schedule(true)
    }
    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Text("Settings", fontSize = 32.sp, fontWeight = FontWeight.Bold)
        Text("Appearance", color = MaterialTheme.colorScheme.primary)
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            listOf("Light","Dark","System").forEach { mode ->
                FilterChip(mode == theme, { changeTheme(mode) }, { Text(mode) })
            }
        }
        Option("Compact episode rows", compact, changeCompact)
        Option("Open Episodes on startup", first) {
            first = it
            prefs.edit().putBoolean("first",it).apply()
        }
        HorizontalDivider()
        Text("Sleep timer", color = MaterialTheme.colorScheme.primary)
        Option("Automatic sleep timer", night) { night = it; update() }
        Text("Start a countdown when playback begins during these hours or continues into them. An active countdown can finish after the window ends.",
            style = MaterialTheme.typography.bodyMedium)
        Row(Modifier.fillMaxWidth(),horizontalArrangement = Arrangement.SpaceBetween) {
            TimeChoice("From", start) { start = it; update() }
            TimeChoice("Until", end) { end = it; update() }
        }
        if (start == end) Text("Same start and end means all day.")
        Text("Countdown  ·  $length min", fontWeight = FontWeight.SemiBold)
        Slider(length.toFloat(), { length = it.toInt() }, valueRange = 1f..120f, steps = 118,
            onValueChangeFinished = { update() })
        Row(Modifier.fillMaxWidth(),horizontalArrangement = Arrangement.SpaceBetween) {
            listOf(10,20,30,45,60).forEach { m ->
                FilterChip(length == m, { length = m; update() }, { Text("$m") })
            }
        }
        Option("Fade out last 20 seconds", fade) {
            fade = it
            prefs.edit().putBoolean("fade",it).apply()
            Radio.active?.refreshFade()
        }
        HorizontalDivider()
        Text("Subscriptions", color = MaterialTheme.colorScheme.primary)
        Text("OPML includes private feed links. Keep your backup private.", style = MaterialTheme.typography.bodyMedium)
        OutlinedButton(export) { Text("Export OPML") }
    }
}
