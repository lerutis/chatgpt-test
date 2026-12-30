package se.lerutis.vila

import android.content.ComponentName
import android.net.Uri
import android.os.Bundle
import android.os.SystemClock.elapsedRealtime
import androidx.activity.*
import androidx.activity.compose.*
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.*
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.ui.*
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.*
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.*
import androidx.lifecycle.*
import androidx.lifecycle.compose.*
import androidx.media3.common.*
import androidx.media3.session.MediaController
import androidx.media3.session.SessionToken
import coil.compose.AsyncImage
import kotlinx.coroutines.*

class MainActivity : ComponentActivity() {
    private var controller by mutableStateOf<MediaController?>(null)
    private var release: () -> Unit = {}
    override fun onCreate(state: Bundle?) {
        super.onCreate(state)
        enableEdgeToEdge()
        setContent {
            MaterialTheme(colorScheme = darkColorScheme(primary = Lilac, secondary = Mint,
                background = Ink, surface = Ink, surfaceVariant = Panel, secondaryContainer = Color(0xff393456))) {
                Surface(Modifier.fillMaxSize()) { App(controller) }
            }
        }
    }
    override fun onStart() {
        super.onStart()
        val future = MediaController.Builder(this, SessionToken(this, ComponentName(this, Radio::class.java))).buildAsync()
        var live = true
        future.addListener({ if (live) controller = runCatching { future.get() }.getOrNull() },
            androidx.core.content.ContextCompat.getMainExecutor(this))
        release = { live = false; controller = null; MediaController.releaseFuture(future) }
    }
    override fun onStop() {
        release()
        super.onStop()
    }
}
private val Ink = Color(0xff10101C)
private val Panel = Color(0xff202035)
private val Lilac = Color(0xffC6B4FF)
private val Mint = Color(0xff9EEAD4)
private val Muted = Color(0xffBCBACE)
private val round = RoundedCornerShape(22.dp)
private fun time(ms: Long): String {
    val s = ms.coerceAtLeast(0) / 1000
    return "%d:%02d".format(s/60, s%60)
}

@Composable private fun Cover(url: String, size: Int) {
    Box(Modifier.size(size.dp).clip(RoundedCornerShape((size/5).dp))
        .background(Brush.linearGradient(listOf(Color(0xff514782), Color(0xff312954)))), Alignment.Center) {
        Icon(Icons.Rounded.GraphicEq, null, Modifier.fillMaxSize(.55f), tint = Mint)
        if (url.isNotBlank()) AsyncImage(url, null, Modifier.fillMaxSize(), contentScale = ContentScale.Crop)
    }
}
@Composable private fun Label(title: String, sub: String, mod: Modifier = Modifier) {
    Column(mod) {
        Text(title, fontWeight = FontWeight.SemiBold, maxLines = 2, overflow = TextOverflow.Ellipsis)
        if (sub.isNotBlank()) Text(sub, color = Muted, fontSize = 13.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
    }
}

@Composable private fun App(p: MediaController?) {
    val context = LocalContext.current
    val prefs = remember { context.getSharedPreferences("vila", 0) }
    val lib = remember { Library(context) }
    var shows by remember { mutableStateOf(lib.load()) }
    var tab by rememberSaveable { mutableIntStateOf(if (shows.isEmpty()) 1 else 0) }
    var query by rememberSaveable { mutableStateOf("") }
    var results by remember { mutableStateOf(listOf<Show>()) }
    var detail by remember { mutableStateOf<Show?>(null) }
    var busy by remember { mutableStateOf(false) }
    var dialog by remember { mutableStateOf(false) }
    var tick by remember { mutableLongStateOf(elapsedRealtime()) }
    val timer by Radio.timer.collectAsStateWithLifecycle()
    val scope = rememberCoroutineScope()
    val snack = remember { SnackbarHostState() }
    fun note(s: String) { scope.launch { snack.currentSnackbarData?.dismiss(); snack.showSnackbar(s) } }
    fun runTask(block: suspend () -> Unit) {
        if (busy) return
        busy = true
        scope.launch {
            try { block() } catch (e: CancellationException) { throw e }
            catch (e: Exception) { note(e.message ?: "Kunde inte läsa innehållet") }
            finally { busy = false }
        }
    }
    suspend fun store(list: List<Show>) {
        withContext(Dispatchers.IO) { lib.write(list) }
        shows = list
    }
    val importer = rememberLauncherForActivityResult(ActivityResultContracts.OpenDocument()) { uri ->
        if (uri != null) runTask {
            val imported = withContext(Dispatchers.IO) { context.contentResolver.openInputStream(uri)!!.use { importOpml(it) } }
            val merged = (shows + imported).distinctBy { it.url }
            val count = merged.size - shows.size
            store(merged)
            tab = 0
            note("$count nya poddar importerades")
        }
    }
    val owner = LocalLifecycleOwner.current
    LaunchedEffect(p, timer, owner, p?.isPlaying) {
        if (p == null) return@LaunchedEffect
        val listener = object : Player.Listener {
            override fun onEvents(player: Player, events: Player.Events) { tick = elapsedRealtime() }
            override fun onPlayerError(error: PlaybackException) { note("Uppspelningen avbröts. Kontrollera anslutningen.") }
        }
        p.addListener(listener)
        try {
            owner.lifecycle.repeatOnLifecycle(Lifecycle.State.STARTED) {
                while (isActive) {
                    tick = elapsedRealtime()
                    delay(if (p.isPlaying || timer > 0) 1000 else Long.MAX_VALUE)
                }
            }
        } finally { p.removeListener(listener) }
    }
    val now = tick
    val current = p?.currentMediaItem
    val playing = p?.playWhenReady == true && p.playbackState != Player.STATE_ENDED
    val last = prefs.getString("last","").orEmpty()
    val ep = if (current != null) Episode(current.mediaMetadata.title.toString(), current.mediaId,
        current.mediaMetadata.artist.toString(), current.mediaMetadata.artworkUri?.toString().orEmpty())
        else Episode(prefs.getString("title","").orEmpty(), last, prefs.getString("show","").orEmpty(),prefs.getString("art","").orEmpty())
    fun play(e: Episode, queue: Boolean = false) {
        if (p == null) { note("Spelaren är inte ansluten"); return }
        val item = MediaItem.Builder().setMediaId(e.url).setUri(e.url).setMediaMetadata(MediaMetadata.Builder()
            .setTitle(e.name).setArtist(e.show).setArtworkUri(e.art.takeIf { it.isNotBlank() }?.let { Uri.parse(it) }).build()).build()
        if (queue && p.mediaItemCount > 0) { p.addMediaItem(item); note("Tillagd i kön"); return }
        if (p.currentMediaItem?.mediaId != e.url) p.setMediaItem(item, prefs.getLong("pos:${e.url}", 0))
        else if (p.playbackState == Player.STATE_ENDED) p.seekToDefaultPosition()
        p.setPlaybackSpeed(prefs.getFloat("speed", 1f))
        p.prepare()
        p.play()
    }
    fun toggle() { if (playing) p?.pause() else play(ep) }
    val timerLabel = when (timer) { -1L -> "Avsnittsslut"; 0L -> "Sovtimer"; else -> time(timer-now+999) }
    val tabs = listOf("Bibliotek","Sök","Spelare")
    val icons = listOf(Icons.Rounded.LibraryMusic, Icons.Rounded.Search, Icons.Rounded.Headphones)
    BackHandler(detail != null || tab == 2) { if (detail != null) detail = null else tab = 0 }
    Scaffold(snackbarHost = { SnackbarHost(snack) }, bottomBar = {
        Column {
            if (tab != 2 && ep.url.isNotEmpty()) Row(Modifier.fillMaxWidth().padding(horizontal = 12.dp)
                .clip(round).background(Panel).clickable { detail = null; tab = 2 }.padding(10.dp),
                verticalAlignment = Alignment.CenterVertically) {
                Cover(ep.art, 46)
                Label(ep.name, if (timer != 0L) timerLabel else ep.show, Modifier.weight(1f).padding(horizontal = 10.dp))
                IconButton({ dialog = true }, enabled = current != null) { Icon(Icons.Rounded.Bedtime,"Sovtimer", tint = Lilac) }
                FilledIconButton({ toggle() }) { Icon(if (playing) Icons.Rounded.Pause else Icons.Rounded.PlayArrow, "Spela eller pausa") }
            }
            NavigationBar(containerColor = Ink) {
                tabs.forEachIndexed { i, t ->
                    NavigationBarItem(tab == i, { tab = i; detail = null }, { Icon(icons[i], null) }, label = { Text(t) })
                }
            }
        }
    }) { insets ->
        val show = detail
        LazyColumn(Modifier.padding(insets).fillMaxSize(), contentPadding = PaddingValues(20.dp),
            verticalArrangement = Arrangement.spacedBy(14.dp)) {
            item {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    if (show != null) IconButton({ detail = null }) { Icon(Icons.Rounded.ArrowBack,"Tillbaka") }
                    else Icon(Icons.Rounded.NightlightRound, null, tint = Lilac)
                    Text("  V I L A", color = Lilac, fontWeight = FontWeight.Bold, fontSize = 14.sp)
                    Spacer(Modifier.weight(1f))
                    if (tab == 0 && show == null) TextButton({ importer.launch(arrayOf("*/*")) }, enabled = !busy) { Text("Importera OPML") }
                }
                if (busy) LinearProgressIndicator(Modifier.fillMaxWidth())
            }
            if (show != null) {
                item {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Cover(show.art, 88)
                        Column(Modifier.padding(start = 16.dp)) {
                            Text(show.name, style = MaterialTheme.typography.titleLarge)
                            val followed = shows.any { it.url == show.url }
                            FilledTonalButton({ runTask { store(if (followed) shows.filterNot { it.url == show.url }
                                else listOf(show.copy(episodes = emptyList())) + shows) } }, enabled = !busy) {
                                Text(if (followed) "Sluta följa" else "Följ podden")
                            }
                        }
                    }
                }
                items(show.episodes) { e ->
                    Row(Modifier.fillMaxWidth().clickable { play(e) }.padding(vertical = 8.dp), verticalAlignment = Alignment.CenterVertically) {
                        Icon(Icons.Rounded.PlayCircle,"Spela", tint = Mint, modifier = Modifier.size(34.dp))
                        Label(e.name, e.date, Modifier.weight(1f).padding(horizontal = 12.dp))
                        IconButton({ play(e, true) }) { Icon(Icons.Rounded.AddToQueue,"Lägg i kö") }
                    }
                    HorizontalDivider(color = Panel)
                }
            } else if (tab != 2) {
                item { Text(if (tab == 0) "Mina poddar" else "Hitta poddar", fontSize = 32.sp, fontWeight = FontWeight.Bold) }
                if (tab == 1) item {
                    fun find() = runTask {
                        results = withContext(Dispatchers.IO) { search(query.trim()) }
                        if (results.isEmpty()) note("Inga träffar")
                    }
                    OutlinedTextField(query, { query = it }, Modifier.fillMaxWidth(), singleLine = true,
                        shape = round, placeholder = { Text("Namn eller RSS-länk") },
                        keyboardOptions = androidx.compose.foundation.text.KeyboardOptions(imeAction = androidx.compose.ui.text.input.ImeAction.Search),
                        keyboardActions = androidx.compose.foundation.text.KeyboardActions(onSearch = { if (query.isNotBlank()) find() }),
                        trailingIcon = { FilledIconButton({ find() }, enabled = query.isNotBlank() && !busy) { Icon(Icons.Rounded.Search, "Sök") } })
                    if (results.isEmpty()) {
                        Spacer(Modifier.height(20.dp))
                        Column(Modifier.fillMaxWidth().clip(round).background(Brush.linearGradient(listOf(Color(0xff38305D), Panel))).padding(22.dp)) {
                            Icon(Icons.Rounded.GraphicEq, null, Modifier.size(42.dp), tint = Mint)
                            Text("Vad vill du höra?", fontSize = 23.sp, fontWeight = FontWeight.Bold)
                            Text("Sök i Apple Podcasts eller klistra in en HTTPS-länk till ett flöde.", color = Muted)
                            Row { listOf("P3", "Historia", "Teknik").forEach { s ->
                                TextButton({ query = s; find() }, enabled = !busy) { Text(s, color = Mint) }
                            } }
                        }
                    }
                }
                if (tab == 0 && shows.isEmpty()) item {
                    Text("Följ en podd eller importera dina prenumerationer från AntennaPod.", color = Muted)
                    Button({ tab = 1 }) { Text("Hitta poddar") }
                }
                items(if (tab == 0) shows else results) { s ->
                    Row(Modifier.fillMaxWidth().clip(round).background(Panel).clickable(enabled = !busy) {
                        runTask {
                            val loaded = withContext(Dispatchers.IO) { if (s.episodes.isEmpty()) feed(s.url) else s }
                            detail = loaded.copy(art = loaded.art.ifBlank { s.art })
                            if (s.art.isBlank() && shows.contains(s)) store(shows.map { if (it == s) loaded.copy(episodes = emptyList()) else it })
                        }
                    }.padding(12.dp), verticalAlignment = Alignment.CenterVertically) {
                        Cover(s.art, 64)
                        Label(s.name, Uri.parse(s.url).host.orEmpty(), Modifier.weight(1f).padding(horizontal = 14.dp))
                        Icon(Icons.Rounded.ChevronRight,null, tint = Muted)
                    }
                }
            } else if (ep.url.isEmpty()) item {
                Text("Välj ett avsnitt för att börja lyssna.")
                Button({ tab = 1 }) { Text("Sök podd") }
            } else {
                item {
                    Column(Modifier.fillMaxWidth(), horizontalAlignment = Alignment.CenterHorizontally) {
                        Cover(ep.art, 210)
                        Spacer(Modifier.height(18.dp))
                        Text(ep.show, color = Mint, maxLines = 1)
                        Text(ep.name, fontSize = 22.sp, fontWeight = FontWeight.Bold, maxLines = 3, overflow = TextOverflow.Ellipsis)
                        val pos = p?.currentPosition?.takeIf { current != null } ?: prefs.getLong("pos:${ep.url}",0)
                        val duration = (p?.duration ?: 0L).coerceAtLeast(0)
                        var drag by remember(ep.url) { mutableStateOf<Float?>(null) }
                        Slider(drag ?: (pos.toFloat()/duration.coerceAtLeast(1)).coerceIn(0f,1f), { drag = it },
                            enabled = duration > 0, onValueChangeFinished = { drag?.let { p?.seekTo((it*duration).toLong()) }; drag = null })
                        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
                            Text(time(drag?.let { (it*duration).toLong() } ?: pos), color = Muted)
                            Text(if (duration > 0) time(duration) else "–:––",color = Muted)
                        }
                        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(24.dp)) {
                            IconButton({ p?.seekTo((pos-10000).coerceAtLeast(0)) }) { Icon(Icons.Rounded.Replay10,"Bakåt 10 sekunder", Modifier.size(34.dp)) }
                            FilledIconButton({ toggle() }, Modifier.size(76.dp)) { Icon(if (playing) Icons.Rounded.Pause else Icons.Rounded.PlayArrow,"Spela eller pausa", Modifier.size(42.dp)) }
                            IconButton({ p?.seekTo(minOf(pos+30000, duration)) }, enabled = duration > 0) { Icon(Icons.Rounded.Forward30,"Framåt 30 sekunder", Modifier.size(34.dp)) }
                        }
                        Spacer(Modifier.height(18.dp))
                        Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                            var speed by remember { mutableFloatStateOf(prefs.getFloat("speed",1f)) }
                            OutlinedButton({
                                speed = if (speed >= 2f) .75f else speed + .25f
                                p?.setPlaybackSpeed(speed)
                                prefs.edit().putFloat("speed",speed).apply()
                            }) { Text("$speed×") }
                            FilledTonalButton({ dialog = true }, enabled = current != null) {
                                Icon(Icons.Rounded.Bedtime,null)
                                Text("  $timerLabel")
                            }
                        }
                    }
                }
                if (p != null && p.hasNextMediaItem()) {
                    item { Text("Härnäst", color = Mint) }
                    items((p.currentMediaItemIndex+1 until p.mediaItemCount).toList()) { i ->
                        if (i < p.mediaItemCount) Row(verticalAlignment = Alignment.CenterVertically) {
                            Text(p.getMediaItemAt(i).mediaMetadata.title.toString(), Modifier.weight(1f))
                            IconButton({ p.removeMediaItem(i) }) { Icon(Icons.Rounded.Close,"Ta bort") }
                        }
                    }
                }
            }
        }
    }
    if (dialog) {
        var minutes by remember { mutableIntStateOf(prefs.getInt("minutes",30)) }
        var fade by remember { mutableStateOf(prefs.getBoolean("fade", true)) }
        fun set(m: Int) {
            prefs.edit().putBoolean("fade",fade).putInt("minutes",minutes).apply()
            Radio.active?.arm(m) ?: note("Spelaren är inte ansluten")
            dialog = false
        }
        AlertDialog(onDismissRequest = { dialog = false }, title = { Text("Sovtimer") }, text = {
            Column(Modifier.verticalScroll(rememberScrollState())) {
                Text("$minutes min", fontSize = 32.sp, color = Mint)
                Slider(minutes.toFloat(), { minutes = it.toInt() }, valueRange = 1f..120f, steps = 118)
                Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
                    listOf(10,20,30,60).forEach { m -> TextButton({ minutes = m }, contentPadding = PaddingValues(3.dp)) { Text("$m") } }
                }
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Text("Tona ut sista 20 s", Modifier.weight(1f))
                    Switch(fade, { fade = it })
                }
                OutlinedButton({ set(-1) }, Modifier.fillMaxWidth()) { Text("Stanna efter avsnittet") }
            }
        }, confirmButton = { Button({ set(minutes) }) { Text("Starta") } },
            dismissButton = { TextButton({ if (timer != 0L) set(0) else dialog = false }) { Text(if (timer != 0L) "Stäng av" else "Avbryt") } })
    }
}
