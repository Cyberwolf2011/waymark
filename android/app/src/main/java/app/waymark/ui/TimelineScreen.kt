package app.waymark.ui

import android.Manifest
import android.content.pm.PackageManager
import android.os.Build
import android.widget.Toast
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.gestures.detectTransformGestures
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material.icons.automirrored.filled.ArrowForward
import androidx.compose.material.icons.filled.Delete
import androidx.compose.material.icons.filled.LocationOn
import androidx.compose.material.icons.filled.Refresh
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TopAppBar
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.core.content.ContextCompat
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleEventObserver
import androidx.lifecycle.compose.LocalLifecycleOwner
import app.waymark.data.LocationPoint
import app.waymark.data.SavedPlace
import app.waymark.data.TrackingModeState
import app.waymark.data.WaymarkRepository
import app.waymark.data.toUserMessage
import app.waymark.engine.TimelineAnalyzer
import app.waymark.service.LocationTrackingService
import kotlinx.coroutines.launch
import java.text.SimpleDateFormat
import java.util.Calendar
import java.util.Date
import java.util.Locale
import kotlin.math.cos

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun TimelineScreen(repository: WaymarkRepository) {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    val trackingEnabled by repository.trackingEnabled.collectAsState()
    val telemetry by repository.telemetry.collectAsState()
    val places by repository.places.collectAsState()
    val days by repository.days.collectAsState()

    var selectedDay by remember { mutableStateOf(WaymarkRepository.todayBucket()) }
    var points by remember { mutableStateOf<List<LocationPoint>>(emptyList()) }
    var showDayPicker by remember { mutableStateOf(false) }
    var showDeleteConfirm by remember { mutableStateOf(false) }

    var hasFine by remember {
        mutableStateOf(
            ContextCompat.checkSelfPermission(context, Manifest.permission.ACCESS_FINE_LOCATION) == PackageManager.PERMISSION_GRANTED
        )
    }
    var hasBg by remember {
        mutableStateOf(
            Build.VERSION.SDK_INT < Build.VERSION_CODES.Q ||
                ContextCompat.checkSelfPermission(context, Manifest.permission.ACCESS_BACKGROUND_LOCATION) == PackageManager.PERMISSION_GRANTED
        )
    }

    val lifecycleOwner = LocalLifecycleOwner.current
    DisposableEffect(lifecycleOwner) {
        val obs = LifecycleEventObserver { _, ev ->
            if (ev == Lifecycle.Event.ON_RESUME) {
                hasFine = ContextCompat.checkSelfPermission(context, Manifest.permission.ACCESS_FINE_LOCATION) == PackageManager.PERMISSION_GRANTED
                hasBg = Build.VERSION.SDK_INT < Build.VERSION_CODES.Q ||
                    ContextCompat.checkSelfPermission(context, Manifest.permission.ACCESS_BACKGROUND_LOCATION) == PackageManager.PERMISSION_GRANTED
            }
        }
        lifecycleOwner.lifecycle.addObserver(obs)
        onDispose { lifecycleOwner.lifecycle.removeObserver(obs) }
    }

    val fgPermLauncher = rememberLauncherForActivityResult(ActivityResultContracts.RequestMultiplePermissions()) { res ->
        hasFine = res[Manifest.permission.ACCESS_FINE_LOCATION] == true
        if (hasFine && trackingEnabled) repository.setTrackingEnabled(true)
    }
    val bgPermLauncher = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { granted ->
        hasBg = granted
    }

    val segments = remember(points, places) { TimelineAnalyzer.buildSegments(points, places) }
    val distanceKm = remember(points) { TimelineAnalyzer.totalDistanceMeters(points) / 1000.0 }
    val visitsCount = remember(segments) { segments.count { it is TimelineAnalyzer.VisitSegment } }

    LaunchedEffect(selectedDay, telemetry.lastFixAtMs) {
        points = repository.loadPointsForDay(selectedDay)
    }

    Scaffold(
        contentWindowInsets = WindowInsets(0, 0, 0, 0),
        topBar = {
            TopAppBar(
                title = {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Text("Waymark", fontWeight = FontWeight.Bold)
                        Spacer(Modifier.width(10.dp))
                        val (dot, lbl) = when (telemetry.modeState) {
                            TrackingModeState.ACTIVE_MOVING -> Color(0xFF34D399) to "Tracking"
                            TrackingModeState.SLEEPING_MOTION_ARMED -> Color(0xFF38BDF8) to "Sleeping"
                            TrackingModeState.PASSIVE_LISTENING -> Color(0xFFFBBF24) to "Passive"
                            TrackingModeState.PAUSED -> Color(0xFF94A3B8) to "Paused"
                        }
                        Surface(color = dot.copy(alpha = 0.14f), shape = RoundedCornerShape(99.dp)) {
                            Row(Modifier.padding(horizontal = 8.dp, vertical = 3.dp), verticalAlignment = Alignment.CenterVertically) {
                                Box(Modifier.size(7.dp).clip(CircleShape).background(dot))
                                Spacer(Modifier.width(5.dp))
                                Text(lbl, style = MaterialTheme.typography.labelSmall, color = dot)
                            }
                        }
                    }
                },
                actions = {
                    IconButton(onClick = {
                        scope.launch {
                            try {
                                repository.syncAll()
                                points = repository.loadPointsForDay(selectedDay, forceRefresh = true)
                                Toast.makeText(context, "Synced", Toast.LENGTH_SHORT).show()
                            } catch (e: Exception) {
                                Toast.makeText(context, e.toUserMessage(), Toast.LENGTH_LONG).show()
                            }
                        }
                    }) {
                        Icon(Icons.Filled.Refresh, contentDescription = "Sync")
                    }
                    if (points.isNotEmpty()) {
                        IconButton(onClick = { showDeleteConfirm = true }) {
                            Icon(Icons.Filled.Delete, contentDescription = "Delete day")
                        }
                    }
                }
            )
        }
    ) { padding ->
        LazyColumn(
            contentPadding = PaddingValues(16.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp),
            modifier = Modifier.fillMaxSize().padding(padding)
        ) {
            if (!hasFine || !hasBg) {
                item {
                    Card(modifier = Modifier.fillMaxWidth()) {
                        Column(Modifier.padding(14.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                            Text("Location Permission Required", fontWeight = FontWeight.Bold)
                            Text(
                                if (!hasFine) "Grant Precise Location to record your private encrypted timeline."
                                else "Set Location access to 'Allow all the time' so Waymark records while locked.",
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant
                            )
                            Button(onClick = {
                                if (!hasFine) {
                                    fgPermLauncher.launch(arrayOf(Manifest.permission.ACCESS_FINE_LOCATION, Manifest.permission.ACCESS_COARSE_LOCATION))
                                } else if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
                                    bgPermLauncher.launch(Manifest.permission.ACCESS_BACKGROUND_LOCATION)
                                }
                            }) {
                                Text(if (!hasFine) "Grant Precise Location" else "Allow Background Location")
                            }
                        }
                    }
                }
            }

            // Quick tracking control bar
            item {
                Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    Button(
                        onClick = {
                            if (!trackingEnabled && !hasFine) {
                                fgPermLauncher.launch(arrayOf(Manifest.permission.ACCESS_FINE_LOCATION, Manifest.permission.ACCESS_COARSE_LOCATION))
                            } else {
                                repository.setTrackingEnabled(!trackingEnabled)
                            }
                        },
                        modifier = Modifier.weight(1f)
                    ) {
                        Text(if (trackingEnabled) "Pause Recording" else "Start Recording")
                    }
                    OutlinedButton(
                        onClick = {
                            val svc = LocationTrackingService.activeInstance
                            if (svc != null) {
                                svc.recordNowManual()
                                Toast.makeText(context, "Recording GPS point…", Toast.LENGTH_SHORT).show()
                            } else {
                                Toast.makeText(context, "Start recording first", Toast.LENGTH_SHORT).show()
                            }
                        }
                    ) {
                        Text("Record Now")
                    }
                }
            }

            // Day Navigator
            item {
                val today = WaymarkRepository.todayBucket()
                Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.SpaceBetween) {
                    IconButton(onClick = { selectedDay = shiftDay(selectedDay, -1) }) {
                        Icon(Icons.AutoMirrored.Filled.ArrowBack, contentDescription = "Previous day")
                    }
                    TextButton(onClick = { showDayPicker = true }) {
                        Text(selectedDay, style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.Bold)
                    }
                    IconButton(
                        enabled = selectedDay < today,
                        onClick = { selectedDay = shiftDay(selectedDay, 1) }
                    ) {
                        Icon(Icons.AutoMirrored.Filled.ArrowForward, contentDescription = "Next day")
                    }
                }
            }

            // Route Map Canvas
            item {
                RoutePreviewCanvas(dayKey = selectedDay, points = points, places = places)
            }

            // Daily stats strip
            item {
                Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    MiniStatCard("Distance", String.format(Locale.US, "%.1f km", distanceKm), Modifier.weight(1f))
                    MiniStatCard("Stops", visitsCount.toString(), Modifier.weight(1f))
                    MiniStatCard("Points", points.size.toString(), Modifier.weight(1f))
                }
            }

            if (segments.isEmpty()) {
                item {
                    Card(Modifier.fillMaxWidth()) {
                        Column(Modifier.padding(16.dp), horizontalAlignment = Alignment.CenterHorizontally) {
                            Icon(Icons.Filled.LocationOn, contentDescription = null, tint = MaterialTheme.colorScheme.primary)
                            Spacer(Modifier.height(6.dp))
                            Text(
                                if (points.isEmpty()) "No points recorded for $selectedDay"
                                else "${points.size} points recorded (no 5m+ stops yet)",
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant
                            )
                        }
                    }
                }
            } else {
                items(segments) { seg ->
                    SegmentCard(seg)
                }
            }
        }
    }

    if (showDayPicker) {
        AlertDialog(
            onDismissRequest = { showDayPicker = false },
            title = { Text("Recorded Days") },
            text = {
                if (days.isEmpty()) {
                    Text("No recorded days yet.")
                } else {
                    LazyColumn(Modifier.height(260.dp)) {
                        items(days, key = { it.day }) { d ->
                            Row(
                                Modifier
                                    .fillMaxWidth()
                                    .clickable {
                                        selectedDay = d.day
                                        showDayPicker = false
                                    }
                                    .padding(vertical = 10.dp),
                                horizontalArrangement = Arrangement.SpaceBetween
                            ) {
                                Text(d.day, fontWeight = FontWeight.Medium)
                                Text("${d.count} pts", color = MaterialTheme.colorScheme.onSurfaceVariant)
                            }
                        }
                    }
                }
            },
            confirmButton = { TextButton(onClick = { showDayPicker = false }) { Text("Close") } }
        )
    }

    if (showDeleteConfirm) {
        AlertDialog(
            onDismissRequest = { showDeleteConfirm = false },
            title = { Text("Delete $selectedDay?") },
            text = { Text("All encrypted location points for this day will be deleted locally and on the server.") },
            confirmButton = {
                TextButton(onClick = {
                    showDeleteConfirm = false
                    scope.launch {
                        try {
                            repository.deleteDay(selectedDay)
                            points = emptyList()
                            Toast.makeText(context, "Deleted $selectedDay", Toast.LENGTH_SHORT).show()
                        } catch (e: Exception) {
                            Toast.makeText(context, e.toUserMessage(), Toast.LENGTH_LONG).show()
                        }
                    }
                }) { Text("Delete", color = MaterialTheme.colorScheme.error) }
            },
            dismissButton = { TextButton(onClick = { showDeleteConfirm = false }) { Text("Cancel") } }
        )
    }
}

@Composable
private fun RoutePreviewCanvas(dayKey: String, points: List<LocationPoint>, places: List<SavedPlace>) {
    var zoom by remember(dayKey) { mutableFloatStateOf(1f) }
    var panX by remember(dayKey) { mutableFloatStateOf(0f) }
    var panY by remember(dayKey) { mutableFloatStateOf(0f) }
    val cleanPoints = remember(points) { TimelineAnalyzer.filterSpikes(points) }

    Surface(
        color = Color(0xFF070A10),
        shape = RoundedCornerShape(16.dp),
        modifier = Modifier
            .fillMaxWidth()
            .height(220.dp)
    ) {
        Box(
            Modifier
                .fillMaxSize()
                .pointerInput(dayKey) {
                    detectTransformGestures { _, pan, gestureZoom, _ ->
                        zoom = (zoom * gestureZoom).coerceIn(0.6f, 6f)
                        panX += pan.x
                        panY += pan.y
                    }
                }
        ) {
            Canvas(Modifier.fillMaxSize()) {
                val step = 48.dp.toPx()
                var gx = 0f
                while (gx < size.width) {
                    drawLine(Color(0x1438BDF8), Offset(gx, 0f), Offset(gx, size.height), 1f)
                    gx += step
                }
                var gy = 0f
                while (gy < size.height) {
                    drawLine(Color(0x1438BDF8), Offset(0f, gy), Offset(size.width, gy), 1f)
                    gy += step
                }

                if (cleanPoints.isEmpty()) return@Canvas
                val minLat = cleanPoints.minOf { it.lat }
                val maxLat = cleanPoints.maxOf { it.lat }
                val minLon = cleanPoints.minOf { it.lon }
                val maxLon = cleanPoints.maxOf { it.lon }
                val midLat = (minLat + maxLat) / 2.0
                val midLon = (minLon + maxLon) / 2.0
                val cosLat = cos(Math.toRadians(midLat)).coerceAtLeast(0.15)
                val latSpan = (maxLat - minLat).coerceAtLeast(0.002)
                val lonSpanScaled = ((maxLon - minLon) * cosLat).coerceAtLeast(0.002)
                val pad = 28.dp.toPx()
                val drawW = (size.width - pad * 2).coerceAtLeast(1f)
                val drawH = (size.height - pad * 2).coerceAtLeast(1f)
                val scale = minOf(drawW / lonSpanScaled.toFloat(), drawH / latSpan.toFloat())
                val cx = size.width / 2f
                val cy = size.height / 2f

                fun project(lat: Double, lon: Double): Offset {
                    val bx = cx + ((lon - midLon) * cosLat).toFloat() * scale
                    val by = cy - (lat - midLat).toFloat() * scale
                    return Offset((bx - cx) * zoom + cx + panX, (by - cy) * zoom + cy + panY)
                }

                for (pl in places) {
                    val p = project(pl.lat, pl.lon)
                    if (p.x in -40f..(size.width + 40f) && p.y in -40f..(size.height + 40f)) {
                        drawCircle(Color(0x2238BDF8), radius = 14f * zoom, center = p)
                    }
                }

                for (i in 1 until cleanPoints.size) {
                    val a = cleanPoints[i - 1]
                    val b = cleanPoints[i]
                    val d = TimelineAnalyzer.haversineMeters(a.lat, a.lon, b.lat, b.lon)
                    val dt = ((b.recordedAt - a.recordedAt) / 1000.0).coerceAtLeast(1.0)
                    if (d > 200_000.0 || dt > 6 * 3600.0) continue
                    val col = when (TimelineAnalyzer.classifyMode(d / dt)) {
                        "walk" -> Color(0xFF34D399)
                        "bike" -> Color(0xFFFBBF24)
                        else -> Color(0xFF38BDF8)
                    }
                    drawLine(col, project(a.lat, a.lon), project(b.lat, b.lon), strokeWidth = 4.5f, cap = StrokeCap.Round)
                }
                drawCircle(Color(0xFF34D399), radius = 6f, center = project(cleanPoints.first().lat, cleanPoints.first().lon))
                drawCircle(Color(0xFFF8FAFC), radius = 7f, center = project(cleanPoints.last().lat, cleanPoints.last().lon))
            }
            Text(
                text = "Pinch/drag • Full map at /",
                style = MaterialTheme.typography.labelSmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                modifier = Modifier.align(Alignment.BottomEnd).padding(8.dp)
            )
        }
    }
}

@Composable
private fun MiniStatCard(label: String, value: String, modifier: Modifier = Modifier) {
    Card(modifier = modifier) {
        Column(Modifier.padding(12.dp)) {
            Text(label, style = MaterialTheme.typography.labelSmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            Text(value, style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.Bold)
        }
    }
}

@Composable
private fun SegmentCard(seg: TimelineAnalyzer.TimelineSegment) {
    val timeFmt = remember { SimpleDateFormat("HH:mm", Locale.getDefault()) }
    val durMin = ((seg.endTs - seg.startTs) / 60_000L).coerceAtLeast(1L)
    val durStr = if (durMin >= 60) "${durMin / 60}h ${durMin % 60}m" else "${durMin}m"
    val range = "${timeFmt.format(Date(seg.startTs))} – ${timeFmt.format(Date(seg.endTs))} • $durStr"

    Card(Modifier.fillMaxWidth()) {
        Row(Modifier.padding(14.dp), verticalAlignment = Alignment.CenterVertically) {
            val dotColor = if (seg is TimelineAnalyzer.VisitSegment) Color(0xFFA78BFA) else Color(0xFF34D399)
            Box(Modifier.size(10.dp).clip(CircleShape).background(dotColor))
            Spacer(Modifier.width(12.dp))
            Column {
                when (seg) {
                    is TimelineAnalyzer.VisitSegment -> {
                        Text(seg.placeName, fontWeight = FontWeight.SemiBold)
                        Text(range, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                    }
                    is TimelineAnalyzer.MoveSegment -> {
                        Text(
                            "${seg.mode.replaceFirstChar { it.uppercase() }} • ${String.format(Locale.US, "%.2f km", seg.distanceMeters / 1000.0)}",
                            fontWeight = FontWeight.SemiBold
                        )
                        Text(range, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                    }
                }
            }
        }
    }
}

private fun shiftDay(day: String, deltaDays: Int): String {
    val fmt = SimpleDateFormat("yyyy-MM-dd", Locale.US)
    val cal = Calendar.getInstance()
    cal.time = try { fmt.parse(day) ?: Date() } catch (_: Exception) { Date() }
    cal.add(Calendar.DAY_OF_YEAR, deltaDays)
    return fmt.format(cal.time)
}
