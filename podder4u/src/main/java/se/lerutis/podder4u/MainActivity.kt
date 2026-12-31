package se.lerutis.podder4u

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
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.runtime.saveable.rememberSaveableStateHolder
import androidx.core.view.WindowCompat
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
            val prefs = remember { getSharedPreferences("podder4u",0) }
            var theme by remember { mutableStateOf(prefs.getString("theme","System") ?: "System") }
            val dark = theme == "Dark" || (theme == "System" && isSystemInDarkTheme())
            SideEffect {
                val bars = WindowCompat.getInsetsController(window, window.decorView)
                bars.isAppearanceLightStatusBars = !dark
                bars.isAppearanceLightNavigationBars = !dark
            }
            val colors = if (dark) darkColorScheme(primary = Color(0xffC6B4FF), secondary = Color(0xff9EEAD4),
                background = Color(0xff10101C), surface = Color(0xff10101C), surfaceVariant = Color(0xff202035),
                onSurfaceVariant = Color(0xffBCBACE), secondaryContainer = Color(0xff393456))
            else lightColorScheme(primary = Color(0xff5B419E), secondary = Color(0xff086A5A),
                background = Color(0xffFAF9FF), surface = Color(0xffFAF9FF), surfaceVariant = Color(0xffEEEBF8),
                onSurfaceVariant = Color(0xff555368), secondaryContainer = Color(0xffE4DAFF))
            MaterialTheme(colorScheme = colors) {
                Surface(Modifier.fillMaxSize()) { App(controller, theme) {
                    theme = it
                    prefs.edit().putString("theme",it).apply()
                } }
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
private val Ink @Composable get() = MaterialTheme.colorScheme.background
private val Panel @Composable get() = MaterialTheme.colorScheme.surfaceVariant
private val Lilac @Composable get() = MaterialTheme.colorScheme.primary
private val Mint @Composable get() = MaterialTheme.colorScheme.secondary
private val Muted @Composable get() = MaterialTheme.colorScheme.onSurfaceVariant
private val round = RoundedCornerShape(22.dp)
private fun time(ms: Long): String {
    val s = ms.coerceAtLeast(0) / 1000
    return "%d:%02d".format(s/60, s%60)
}

@Composable private fun Cover(url: String, size: Int) {
    Box(Modifier.size(size.dp).clip(RoundedCornerShape((size/5).dp))
        .background(Brush.linearGradient(listOf(Color(0xff514782), Color(0xff312954)))), Alignment.Center) {
        Icon(Icons.Rounded.GraphicEq, null, Modifier.fillMaxSize(.55f), tint = Color.White)
        if (url.isNotBlank()) AsyncImage(url, null, Modifier.fillMaxSize(), contentScale = ContentScale.Crop)
    }
}
@Composable private fun Label(title: String, sub: String, mod: Modifier = Modifier) {
    Column(mod) {
        Text(title, fontWeight = FontWeight.SemiBold, maxLines = 2, overflow = TextOverflow.Ellipsis)
        if (sub.isNotBlank()) Text(sub, color = Muted, fontSize = 13.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable internal fun App(p: MediaController?, theme: String, changeTheme: (String) -> Unit) {
    val context = LocalContext.current
    val prefs = remember { context.getSharedPreferences("podder4u", 0) }
    val lib = remember { Library(context) }
    var shows by remember { mutableStateOf(emptyList<Show>()) }
    var ready by remember { mutableStateOf(false) }
    var compact by remember { mutableStateOf(prefs.getBoolean("compact",false)) }
    var remove by remember { mutableStateOf<Show?>(null) }
    var refreshing by remember { mutableStateOf(false) }
    var oldest by remember { mutableStateOf(prefs.getBoolean("oldest",false)) }
    var filter by rememberSaveable { mutableStateOf("") }
    var progressOnly by rememberSaveable { mutableStateOf(false) }
    var tab by rememberSaveable { mutableIntStateOf(-1) }
    var region by rememberSaveable { mutableStateOf(prefs.getString("region","SE + US") ?: "SE + US") }
    var addFeed by remember { mutableStateOf(false) }
    var feedUrl by rememberSaveable { mutableStateOf("") }
    var query by rememberSaveable { mutableStateOf("") }
    var results by remember { mutableStateOf(listOf<Show>()) }
    var selected by remember { mutableStateOf<Episode?>(null) }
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
            catch (e: Exception) { note(e.message ?: "Unable to load content") }
            finally { busy = false }
        }
    }
    suspend fun store(list: List<Show>) {
        withContext(Dispatchers.IO) { lib.write(list) }
        shows = list
    }
    fun refresh(target: Show? = null, missing: Boolean = false) {
        if (busy || refreshing) return
        val source = if (target != null) listOf(target) else shows.filter { !missing || it.episodes.isEmpty() }
        if (source.isEmpty()) return
        refreshing = true
        scope.launch {
            try {
                val fresh = fetchShows(source)
                while (busy) delay(50)
                busy = true
                try {
                    if (target != null && detail?.url == target.url) detail = fresh[target.url] ?: target
                    if (fresh.isNotEmpty()) store(shows.map { fresh[it.url] ?: it })
                    if (fresh.size < source.size) note("Could not update ${source.size - fresh.size} feeds. Saved episodes kept.")
                    else if (!missing) note("Up to date")
                } finally { busy = false }
            } catch (e: CancellationException) { throw e }
            catch (_: Exception) { note("Could not save refresh") }
            finally { refreshing = false }
        }
    }
    LaunchedEffect(lib) {
        shows = withContext(Dispatchers.IO) { lib.load() }
        if (tab == -1) tab = if (shows.isEmpty()) 1 else if (prefs.getBoolean("first",true)) 3 else 0
        ready = true
    }
    LaunchedEffect(tab, ready) { if (ready && tab == 3 && !busy) refresh(missing = true) }
    val exporter = rememberLauncherForActivityResult(ActivityResultContracts.CreateDocument("text/xml")) { uri ->
        if (uri != null) runTask {
            withContext(Dispatchers.IO) { context.contentResolver.openOutputStream(uri)!!.use { exportOpml(it, shows) } }
            note("Subscriptions exported")
        }
    }
    val importer = rememberLauncherForActivityResult(ActivityResultContracts.OpenDocument()) { uri ->
        if (uri != null) runTask {
            val imported = withContext(Dispatchers.IO) { context.contentResolver.openInputStream(uri)!!.use { importOpml(it) } }
            val merged = (shows + imported).distinctBy { it.url }
            val count = merged.size - shows.size
            store(merged)
            tab = 0
            note("$count new podcasts imported")
        }
    }
    val owner = LocalLifecycleOwner.current
    LaunchedEffect(p, timer, owner, p?.isPlaying, tab) {
        if (p == null) return@LaunchedEffect
        val listener = object : Player.Listener {
            override fun onEvents(player: Player, events: Player.Events) { tick = elapsedRealtime() }
            override fun onPlayerError(error: PlaybackException) { note("Playback interrupted. Check your connection.") }
        }
        p.addListener(listener)
        try {
            owner.lifecycle.repeatOnLifecycle(Lifecycle.State.STARTED) {
                while (isActive) {
                    tick = elapsedRealtime()
                    delay(if ((tab == 2 && p.isPlaying) || timer > 0) 1000 else Long.MAX_VALUE)
                }
            }
        } finally { p.removeListener(listener) }
    }
    val now = tick
    val position = p?.currentPosition
    val duration = (p?.duration ?: 0L).coerceAtLeast(0)
    val queue = if (p != null && p.hasNextMediaItem()) {
        (p.currentMediaItemIndex+1 until p.mediaItemCount).map { it to p.getMediaItemAt(it) }
    } else emptyList()
    val current = p?.currentMediaItem
    val playing = p?.playWhenReady == true && p.playbackState != Player.STATE_ENDED
    val last = prefs.getString("last","").orEmpty()
    val ep = if (current != null) Episode(current.mediaMetadata.title.toString(), current.mediaId,
        current.mediaMetadata.artist.toString(), current.mediaMetadata.artworkUri?.toString().orEmpty())
        else Episode(prefs.getString("title","").orEmpty(), last, prefs.getString("show","").orEmpty(),prefs.getString("art","").orEmpty())
    fun play(e: Episode, queue: Boolean = false) {
        if (p == null) { note("Player unavailable"); return }
        val item = MediaItem.Builder().setMediaId(e.url).setUri(e.url).setMediaMetadata(MediaMetadata.Builder()
            .setTitle(e.name).setArtist(e.show).setArtworkUri(e.art.takeIf { it.isNotBlank() }?.let { Uri.parse(it) }).build()).build()
        if (queue) {
            if (p.mediaItemCount == 0) {
                p.pause()
                p.setMediaItem(item, prefs.getLong("pos:${e.url}", 0))
            } else p.addMediaItem(item)
            note("Added to queue")
            return
        }
        if (p.currentMediaItem?.mediaId != e.url) p.setMediaItem(item, prefs.getLong("pos:${e.url}", 0))
        else if (p.playbackState == Player.STATE_ENDED) p.seekToDefaultPosition()
        p.setPlaybackSpeed(prefs.getFloat("speed", 1f))
        p.prepare()
        p.play()
    }
    fun toggle() { if (playing) p?.pause() else play(ep) }
    val timerLabel = when (timer) { -1L -> "Episode end"; 0L -> "Sleep timer"; else -> time(timer-now+999) }
    if (!ready) { Box(Modifier.fillMaxSize(), Alignment.Center) { CircularProgressIndicator() }; return }
    val tabs = listOf("Library","Search","Player","Episodes","Settings")
    val icons = listOf(Icons.Rounded.LibraryMusic, Icons.Rounded.Search, Icons.Rounded.Headphones, Icons.Rounded.List, Icons.Rounded.Settings)
    BackHandler(detail != null || tab == 2) { if (detail != null) detail = null else tab = 0 }
    Scaffold(snackbarHost = { SnackbarHost(snack) }, bottomBar = {
        Column {
            if (tab != 2 && ep.url.isNotEmpty()) Row(Modifier.fillMaxWidth().padding(horizontal = 12.dp)
                .clip(round).background(Panel).clickable { detail = null; tab = 2 }.padding(10.dp),
                verticalAlignment = Alignment.CenterVertically) {
                Cover(ep.art, 46)
                Label(ep.name, if (timer != 0L) timerLabel else ep.show, Modifier.weight(1f).padding(horizontal = 10.dp))
                IconButton({ dialog = true }, enabled = current != null) { Icon(Icons.Rounded.Bedtime,"Sleep timer", tint = Lilac) }
                FilledIconButton({ toggle() }) { Icon(if (playing) Icons.Rounded.Pause else Icons.Rounded.PlayArrow, "Play or pause") }
            }
            NavigationBar(containerColor = Ink) {
                listOf(3,0,1,2,4).forEach { i ->
                    val t = tabs[i]
                    NavigationBarItem(tab == i, { tab = i; detail = null }, { Icon(icons[i], null) }, label = { Text(t, fontSize = 11.sp, maxLines = 1) })
                }
            }
        }
    }) { insets ->
        val show = detail
        val states = rememberSaveableStateHolder()
        val refreshable = show != null || tab == 3 || tab == 0
        val rows = remember(shows, filter, oldest, progressOnly, current?.mediaId, tab, playing) {
            if (tab != 3) emptyList() else shows.flatMap { it.episodes }.distinctBy { it.url }
                .filter { (filter.isBlank() || it.name.contains(filter,true) || it.show.contains(filter,true)) &&
                    (!progressOnly || prefs.getLong("pos:${it.url}",0) > 0 || it.url == current?.mediaId) }
                .sortedBy { if (it.timestamp == 0L) Long.MAX_VALUE else if (oldest) it.timestamp else -it.timestamp }
        }
        states.SaveableStateProvider(if (show == null) "tab$tab" else "details") {
        @Composable fun Content() {
        LazyColumn(Modifier.fillMaxSize(), contentPadding = PaddingValues(20.dp),
            verticalArrangement = Arrangement.spacedBy(14.dp)) {
            item {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    if (show != null) IconButton({ detail = null }) { Icon(Icons.Rounded.ArrowBack,"Back") }
                    else Icon(Icons.Rounded.NightlightRound, null, tint = Lilac)
                    Column(Modifier.weight(1f).padding(start = 8.dp)) {
                        Text("Podder4U", color = Lilac, fontWeight = FontWeight.Bold, fontSize = 20.sp)
                        Text("Made in Sweden, Erik of Sweden", color = Muted, fontSize = 11.sp, lineHeight = 14.sp)
                    }
                    if (tab == 0 && show == null) TextButton({ importer.launch(arrayOf("*/*")) }, enabled = !busy) { Text("Import OPML") }
                }
                if (busy || (refreshing && !refreshable)) LinearProgressIndicator(Modifier.fillMaxWidth())
            }
            if (show != null) {
                item {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Cover(show.art, 88)
                        Column(Modifier.padding(start = 16.dp)) {
                            Text(show.name, style = MaterialTheme.typography.titleLarge)
                            val followed = shows.any { it.url == show.url }
                            FilledTonalButton({ if (followed) remove = show else runTask { store(listOf(show) + shows) } }, enabled = !busy) {
                                Text(if (followed) "Unfollow" else "Follow")
                            }
                        }
                    }
                }
                items(show.episodes) { e ->
                    Row(Modifier.fillMaxWidth().clickable { selected = e }.padding(vertical = 8.dp), verticalAlignment = Alignment.CenterVertically) {
                        Icon(Icons.Rounded.Article,"Episode details", tint = Mint, modifier = Modifier.size(34.dp))
                        Label(e.name, e.date.take(16), Modifier.weight(1f).padding(horizontal = 12.dp))
                        IconButton({ play(e, true) }) { Icon(Icons.Rounded.AddToQueue,"Add to queue") }
                    }
                    HorizontalDivider(color = Panel)
                }
            } else if (tab == 4) {
                item {
                    Settings(prefs, theme, changeTheme, compact, {
                        compact = it
                        prefs.edit().putBoolean("compact",it).apply()
                    }) { exporter.launch("Podder4U.opml") }
                }
            } else if (tab == 3) {
                item {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Text("Episodes", Modifier.weight(1f), fontSize = 32.sp, fontWeight = FontWeight.Bold)
                        IconButton({ refresh() }, enabled = !busy && !refreshing && shows.isNotEmpty()) {
                            Icon(Icons.Rounded.Refresh,"Refresh episodes")
                        }
                    }
                    if (shows.isNotEmpty()) {
                        Text("Pull down to refresh", color = Muted, fontSize = 13.sp)
                        Spacer(Modifier.height(10.dp))
                        OutlinedTextField(filter, { filter = it }, Modifier.fillMaxWidth(), shape = round, singleLine = true,
                            placeholder = { Text("Filter by title or podcast") },
                            trailingIcon = { if (filter.isNotEmpty()) IconButton({filter = ""}) { Icon(Icons.Rounded.Close,"Clear") } })
                        Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                            FilterChip(progressOnly, {progressOnly = !progressOnly}, { Text("In progress") })
                            AssistChip({
                                oldest = !oldest
                                prefs.edit().putBoolean("oldest",oldest).apply()
                            }, { Text(if (oldest) "Oldest first ↑" else "Newest first ↓") })
                        }
                    }
                }
                if (shows.isEmpty()) item {
                    Text("Follow a podcast to see its episodes here.")
                    Button({ tab = 1 }) { Text("Discover") }
                } else if (rows.isEmpty()) item { Text(if (refreshing) "Updating feeds…" else "No matching episodes") }
                items(rows, key = { it.url }) { e ->
                    Row(Modifier.fillMaxWidth().clip(round).clickable { selected = e }.padding(vertical = if (compact) 1.dp else 7.dp),
                        verticalAlignment = Alignment.CenterVertically) {
                        Cover(e.art, if (compact) 40 else 60)
                        Column(Modifier.weight(1f).padding(horizontal = 10.dp)) {
                            val date = remember(e.timestamp) { if (e.timestamp > 0) java.time.Instant.ofEpochMilli(e.timestamp)
                                .atZone(java.time.ZoneId.systemDefault()).toLocalDate().toString() else "" }
                            Text(e.show, color = Mint, fontSize = 12.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
                            Text(e.name, fontWeight = FontWeight.SemiBold, maxLines = if (compact) 1 else 2, overflow = TextOverflow.Ellipsis)
                            val saved = prefs.getLong("pos:${e.url}",0)
                            if (!compact || saved > 0) Text(if (saved > 0) "$date · Resume ${time(saved)}" else date, color = Muted, fontSize = 12.sp)
                        }
                        IconButton({ play(e, true) }) { Icon(Icons.Rounded.AddToQueue,"Add to queue") }
                    }
                    HorizontalDivider(color = Panel)
                }
            } else if (tab != 2) {
                item { Text(if (tab == 0) "My podcasts" else "Discover", fontSize = 32.sp, fontWeight = FontWeight.Bold) }
                if (tab == 1) item {
                    fun find() = runTask {
                        results = withContext(Dispatchers.IO) { search(query.trim(), region) }
                        if (results.isEmpty()) note("No results. Try another region or add an RSS feed.")
                    }
                    OutlinedTextField(query, { query = it }, Modifier.fillMaxWidth(), singleLine = true,
                        shape = round, placeholder = { Text("Podcast name or RSS URL") },
                        keyboardOptions = androidx.compose.foundation.text.KeyboardOptions(imeAction = androidx.compose.ui.text.input.ImeAction.Search),
                        keyboardActions = androidx.compose.foundation.text.KeyboardActions(onSearch = { if (query.isNotBlank()) find() }),
                        trailingIcon = { FilledIconButton({ find() }, enabled = query.isNotBlank() && !busy) { Icon(Icons.Rounded.Search, "Search") } })
                    Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.SpaceBetween) {
                        TextButton({ addFeed = true }, enabled = !busy) {
                            Icon(Icons.Rounded.RssFeed, null, tint = Mint)
                            Text("  Add RSS feed", color = Mint)
                        }
                        Box {
                            var menu by remember { mutableStateOf(false) }
                            TextButton({ menu = true }) { Text("Region · $region ▾") }
                            DropdownMenu(menu, { menu = false }, modifier = Modifier.heightIn(max = 320.dp)) {
                                val markets = remember { listOf("SE + US") + java.util.Locale.getISOCountries().sorted() }
                                markets.forEach { code ->
                                    DropdownMenuItem(text = { Text(if (code == "SE + US") code else java.util.Locale("",code).getDisplayCountry(java.util.Locale.ENGLISH) + " · " + code) },
                                        onClick = {
                                            region = code
                                            prefs.edit().putString("region", code).apply()
                                            menu = false
                                            results = emptyList()
                                            if (query.isNotBlank()) find()
                                        })
                                }
                            }
                        }
                    }
                    if (results.isEmpty()) {
                        Spacer(Modifier.height(20.dp))
                        Column(Modifier.fillMaxWidth().clip(round).background(Brush.linearGradient(listOf(MaterialTheme.colorScheme.secondaryContainer, Panel))).padding(22.dp)) {
                            Icon(Icons.Rounded.GraphicEq, null, Modifier.size(42.dp), tint = Mint)
                            Text("What are you into?", fontSize = 23.sp, fontWeight = FontWeight.Bold)
                            Text("Search Apple Podcasts by name or paste a direct HTTPS feed URL.", color = Muted)
                            Row { listOf("P3", "History", "Tech").forEach { s ->
                                TextButton({ query = s; find() }, enabled = !busy) { Text(s, color = Mint) }
                            } }
                        }
                    }
                }
                if (tab == 0 && shows.isEmpty()) item {
                    Text("Follow a podcast or import your subscriptions from AntennaPod.", color = Muted)
                    Button({ tab = 1 }) { Text("Discover") }
                }
                items(if (tab == 0) shows else results) { s ->
                    Row(Modifier.fillMaxWidth().clip(round).background(Panel).clickable(enabled = !busy) {
                        runTask {
                            val loaded = withContext(Dispatchers.IO) { if (s.episodes.isEmpty()) feed(s.url) else s }
                            detail = loaded.copy(art = loaded.art.ifBlank { s.art })
                            if (s.art.isBlank() && shows.contains(s)) store(shows.map { if (it == s) loaded else it })
                        }
                    }.padding(12.dp), verticalAlignment = Alignment.CenterVertically) {
                        Cover(s.art, 64)
                        Label(s.name, Uri.parse(s.url).host.orEmpty(), Modifier.weight(1f).padding(horizontal = 14.dp))
                        if (tab == 0) IconButton({ remove = s }, enabled = !busy) {
                            Icon(Icons.Rounded.RemoveCircleOutline, "Unfollow ${s.name}", tint = Muted)
                        } else Icon(Icons.Rounded.ChevronRight,null, tint = Muted)
                    }
                }
            } else if (ep.url.isEmpty()) item {
                Text("Pick an episode to start listening.")
                Button({ tab = 1 }) { Text("Find podcasts") }
            } else {
                item {
                    Column(Modifier.fillMaxWidth(), horizontalAlignment = Alignment.CenterHorizontally) {
                        Cover(ep.art, 210)
                        Spacer(Modifier.height(18.dp))
                        Text(ep.show, color = Mint, maxLines = 1)
                        Text(ep.name, fontSize = 22.sp, fontWeight = FontWeight.Bold, maxLines = 3, overflow = TextOverflow.Ellipsis)
                        val pos = position?.takeIf { current != null } ?: prefs.getLong("pos:${ep.url}",0)
                        var drag by remember(ep.url) { mutableStateOf<Float?>(null) }
                        Slider(drag ?: (pos.toFloat()/duration.coerceAtLeast(1)).coerceIn(0f,1f), { drag = it },
                            enabled = duration > 0, onValueChangeFinished = { drag?.let { p?.seekTo((it*duration).toLong()) }; drag = null })
                        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
                            Text(time(drag?.let { (it*duration).toLong() } ?: pos), color = Muted)
                            Text(if (duration > 0) time(duration) else "–:––",color = Muted)
                        }
                        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(24.dp)) {
                            IconButton({ p?.seekTo((pos-10000).coerceAtLeast(0)) }) { Icon(Icons.Rounded.Replay10,"Back 10 seconds", Modifier.size(34.dp)) }
                            FilledIconButton({ toggle() }, Modifier.size(76.dp)) { Icon(if (playing) Icons.Rounded.Pause else Icons.Rounded.PlayArrow,"Play or pause", Modifier.size(42.dp)) }
                            IconButton({ p?.seekTo(minOf(pos+30000, duration)) }, enabled = duration > 0) { Icon(Icons.Rounded.Forward30,"Forward 30 seconds", Modifier.size(34.dp)) }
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
                if (p != null && queue.isNotEmpty()) {
                    item { Text("Up next", color = Mint) }
                    items(queue) { (i, queued) ->
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            Text(queued.mediaMetadata.title.toString(), Modifier.weight(1f))
                            IconButton({ if (i < p.mediaItemCount && p.getMediaItemAt(i) == queued) p.removeMediaItem(i) }) { Icon(Icons.Rounded.Close,"Remove") }
                        }
                    }
                }
            }
        }
        }
        Box(Modifier.padding(insets).fillMaxSize()) {
            if (refreshable) PullToRefreshBox(isRefreshing = refreshing, onRefresh = { refresh(show) },
                modifier = Modifier.fillMaxSize()) { Content() }
            else Content()
        }
        }
    }
    remove?.let { target ->
        AlertDialog(onDismissRequest = { remove = null }, title = { Text("Unfollow podcast?") },
            text = { Text("Remove ${target.name} from Library and Episodes? Your listening positions will be kept.") },
            confirmButton = { TextButton({
                runTask {
                    store(shows.filterNot { it.url == target.url })
                    if (detail?.url == target.url) detail = null
                    remove = null
                    note("Podcast removed")
                }
            }, enabled = !busy) { Text("Unfollow") } },
            dismissButton = { TextButton({ remove = null }) { Text("Cancel") } })
    }
    selected?.let { original ->
        val source = remember(original, shows) {
            shows.firstOrNull { show -> show.episodes.any { it.url == original.url } }
        }
        val e = source?.episodes?.firstOrNull { it.url == original.url } ?: original
        LaunchedEffect(original.url) {
            if (source != null && e.description == null && !refreshing && !busy) refresh(source)
        }
        val same = current?.mediaId == e.url
        val resume = if (same) position ?: 0L else prefs.getLong("pos:${e.url}",0)
        androidx.compose.ui.window.Dialog(
            onDismissRequest = { selected = null },
            properties = androidx.compose.ui.window.DialogProperties(usePlatformDefaultWidth = false)
        ) {
            Surface(Modifier.fillMaxSize()) {
                Column(Modifier.fillMaxSize().safeDrawingPadding().padding(horizontal = 20.dp)) {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        IconButton({ selected = null }) { Icon(Icons.Rounded.ArrowBack,"Back to list") }
                        Text("Episode details", style = MaterialTheme.typography.titleLarge)
                    }
                    Column(Modifier.weight(1f).verticalScroll(rememberScrollState()).padding(vertical = 16.dp),
                        verticalArrangement = Arrangement.spacedBy(14.dp)) {
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            Cover(e.art, 84)
                            Column(Modifier.padding(start = 16.dp)) {
                                Text(e.show, color = Mint, fontWeight = FontWeight.SemiBold)
                                val day = if (e.timestamp > 0) java.time.Instant.ofEpochMilli(e.timestamp)
                                    .atZone(java.time.ZoneId.systemDefault()).toLocalDate().toString() else e.date
                                Text(listOf(day,e.duration).filter { it.isNotBlank() }.joinToString("  ·  "), color = Muted)
                            }
                        }
                        Text(e.name, style = MaterialTheme.typography.headlineSmall, fontWeight = FontWeight.Bold)
                        HorizontalDivider()
                        Text("Description", color = Lilac, fontWeight = FontWeight.Bold)
                        androidx.compose.foundation.text.selection.SelectionContainer {
                            Text(when {
                                e.description == null && refreshing -> "Loading episode details…"
                                e.description == null -> "Details unavailable. Pull down in the episode list to try again."
                                e.description.isBlank() -> "No description provided by the podcast."
                                else -> e.description
                            }, lineHeight = 25.sp)
                        }
                    }
                    Row(Modifier.fillMaxWidth().padding(vertical = 12.dp), horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                        Button({
                            if (same && playing) p?.pause() else play(e)
                            selected = null
                        }, Modifier.weight(1f)) {
                            Icon(if (same && playing) Icons.Rounded.Pause else Icons.Rounded.PlayArrow,null)
                            Text(when {
                                same && playing -> "Pause"
                                resume > 0 && !(same && p?.playbackState == Player.STATE_ENDED) -> "Resume · ${time(resume)}"
                                else -> "Play"
                            })
                        }
                        OutlinedButton({ play(e, true); selected = null }) { Text("Add to queue") }
                    }
                }
            }
        }
    }
    if (addFeed) AlertDialog(
        onDismissRequest = { addFeed = false },
        title = { Text("Add RSS feed") },
        text = {
            Column {
                Text("Paste a direct HTTPS link, including a private subscription URL. Only use feeds you trust.")
                OutlinedTextField(feedUrl, { feedUrl = it }, singleLine = true, placeholder = { Text("https://…") })
            }
        },
        confirmButton = {
            Button({
                val url = feedUrl.trim()
                addFeed = false
                runTask {
                    val loaded = withContext(Dispatchers.IO) { feed(url) }
                    store(listOf(loaded) + shows.filterNot { it.url == url })
                    feedUrl = ""
                    tab = 0
                    detail = loaded
                    note("Added to library")
                }
            }, enabled = feedUrl.trim().startsWith("https://") && !busy) { Text("Add") }
        },
        dismissButton = { TextButton({ addFeed = false }) { Text("Cancel") } }
    )
    if (dialog) {
        var minutes by remember { mutableIntStateOf(prefs.getInt("minutes",30)) }
        var fade by remember { mutableStateOf(prefs.getBoolean("fade", true)) }
        fun set(m: Int) {
            prefs.edit().putBoolean("fade",fade).putInt("minutes",minutes).apply()
            Radio.active?.arm(m) ?: note("Player unavailable")
            dialog = false
        }
        AlertDialog(onDismissRequest = { dialog = false }, title = { Text("Sleep timer") }, text = {
            Column(Modifier.verticalScroll(rememberScrollState())) {
                Text("$minutes min", fontSize = 32.sp, color = Mint)
                Slider(minutes.toFloat(), { minutes = it.toInt() }, valueRange = 1f..120f, steps = 118)
                Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
                    listOf(10,20,30,60).forEach { m -> TextButton({ minutes = m }, contentPadding = PaddingValues(3.dp)) { Text("$m") } }
                }
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Text("Fade out last 20s", Modifier.weight(1f))
                    Switch(fade, { fade = it })
                }
                OutlinedButton({ set(-1) }, Modifier.fillMaxWidth()) { Text("Stop after this episode") }
            }
        }, confirmButton = { Button({ set(minutes) }) { Text("Start") } },
            dismissButton = { TextButton({ if (timer != 0L) set(0) else dialog = false }) { Text(if (timer != 0L) "Turn off" else "Cancel") } })
    }
}
