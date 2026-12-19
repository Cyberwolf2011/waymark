package app.waymark.ui

import android.widget.Toast
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Add
import androidx.compose.material.icons.filled.Delete
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FloatingActionButton
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TopAppBar
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import app.waymark.data.WaymarkRepository
import app.waymark.data.toUserMessage
import app.waymark.engine.TimelineAnalyzer
import kotlinx.coroutines.launch
import java.util.Calendar
import java.util.Locale

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun WrappedTripsScreen(repository: WaymarkRepository) {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    val places by repository.places.collectAsState()
    val trips by repository.trips.collectAsState()
    val currentYear = remember { Calendar.getInstance().get(Calendar.YEAR) }
    var year by remember { mutableIntStateOf(currentYear) }
    var stats by remember { mutableStateOf<TimelineAnalyzer.WrappedStats?>(null) }
    var showAddTrip by remember { mutableStateOf(false) }

    LaunchedEffect(year, places) {
        val pts = repository.loadPointsForYear(year)
        stats = TimelineAnalyzer.computeWrappedStats(year, pts, places)
    }

    Scaffold(
        contentWindowInsets = WindowInsets(0, 0, 0, 0),
        topBar = {
            TopAppBar(
                title = { Text("Wrapped & Trips", fontWeight = FontWeight.Bold) },
                actions = {
                    TextButton(onClick = { year-- }) { Text("−") }
                    Text(year.toString(), fontWeight = FontWeight.Bold)
                    TextButton(onClick = { if (year < currentYear) year++ }) { Text("+") }
                }
            )
        },
        floatingActionButton = {
            FloatingActionButton(onClick = { showAddTrip = true }) {
                Icon(Icons.Filled.Add, contentDescription = "Add trip")
            }
        }
    ) { padding ->
        LazyColumn(
            contentPadding = PaddingValues(16.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp),
            modifier = Modifier.fillMaxSize().padding(padding)
        ) {
            item {
                val st = stats
                Card(Modifier.fillMaxWidth()) {
                    Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                        Text("$year Travel Wrapped", style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.Bold)
                        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
                            Column {
                                Text("Total Distance", style = MaterialTheme.typography.labelSmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                                Text(String.format(Locale.US, "%.1f km", st?.totalDistanceKm ?: 0.0), style = MaterialTheme.typography.headlineSmall, color = MaterialTheme.colorScheme.primary, fontWeight = FontWeight.Bold)
                            }
                            Column(horizontalAlignment = Alignment.End) {
                                Text("Active Days", style = MaterialTheme.typography.labelSmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                                Text((st?.activeDays ?: 0).toString(), style = MaterialTheme.typography.headlineSmall, fontWeight = FontWeight.Bold)
                            }
                        }
                        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
                            Text("Visits: ${st?.totalVisits ?: 0}", style = MaterialTheme.typography.bodySmall)
                            Text("Longest day: ${String.format(Locale.US, "%.1f km", st?.longestDayKm ?: 0.0)}", style = MaterialTheme.typography.bodySmall)
                        }
                        st?.farthestFromHomeKm?.let { fh ->
                            Text("Farthest from Home: ${String.format(Locale.US, "%.1f km", fh)}", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.secondary)
                        }
                    }
                }
            }

            item {
                val monthly = stats?.monthlyKm ?: List(12) { 0.0 }
                Card(Modifier.fillMaxWidth()) {
                    Column(Modifier.padding(16.dp)) {
                        Text("Monthly Distance (km)", style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.Bold)
                        Spacer(Modifier.height(10.dp))
                        val maxVal = (monthly.maxOrNull() ?: 0.0).coerceAtLeast(1.0)
                        Canvas(Modifier.fillMaxWidth().height(110.dp)) {
                            val gap = 8.dp.toPx()
                            val barW = ((size.width - gap * 11) / 12f).coerceAtLeast(4f)
                            monthly.forEachIndexed { idx, v ->
                                val h = ((v / maxVal) * (size.height - 6f)).toFloat().coerceAtLeast(4f)
                                drawRoundRect(
                                    color = Color(0xFF38BDF8),
                                    topLeft = Offset(idx * (barW + gap), size.height - h),
                                    size = Size(barW, h),
                                    cornerRadius = CornerRadius(6f, 6f)
                                )
                            }
                        }
                        Spacer(Modifier.height(4.dp))
                        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
                            listOf("J","F","M","A","M","J","J","A","S","O","N","D").forEach {
                                Text(it, style = MaterialTheme.typography.labelSmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                            }
                        }
                    }
                }
            }

            item {
                val st = stats
                val totalMode = ((st?.walkKm ?: 0.0) + (st?.bikeKm ?: 0.0) + (st?.driveKm ?: 0.0)).coerceAtLeast(0.01)
                Card(Modifier.fillMaxWidth()) {
                    Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                        Text("Transport Breakdown", style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.Bold)
                        ModeRow("Walk", st?.walkKm ?: 0.0, totalMode, Color(0xFF34D399))
                        ModeRow("Bike", st?.bikeKm ?: 0.0, totalMode, Color(0xFFFBBF24))
                        ModeRow("Drive / Transit", st?.driveKm ?: 0.0, totalMode, Color(0xFF38BDF8))
                    }
                }
            }

            val topPlaces = stats?.topPlaces.orEmpty()
            if (topPlaces.isNotEmpty()) {
                item {
                    Card(Modifier.fillMaxWidth()) {
                        Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
                            Text("Top Visited Places", style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.Bold)
                            topPlaces.forEach { tp ->
                                Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
                                    Text(tp.name, style = MaterialTheme.typography.bodySmall, fontWeight = FontWeight.Medium)
                                    val hrs = tp.totalMinutes / 60L
                                    val timeStr = if (hrs > 0) "${hrs}h ${tp.totalMinutes % 60L}m" else "${tp.totalMinutes}m"
                                    Text("${tp.visits} visits • $timeStr", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                                }
                            }
                        }
                    }
                }
            }

            item {
                Text("Named Trips (${trips.size})", style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.Bold)
            }

            if (trips.isEmpty()) {
                item {
                    Text("No named trips yet. Tap + to tag a vacation or roadtrip.", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                }
            } else {
                items(trips, key = { it.id }) { trip ->
                    Card(Modifier.fillMaxWidth()) {
                        Row(Modifier.padding(14.dp), verticalAlignment = Alignment.CenterVertically) {
                            Column(Modifier.weight(1f)) {
                                Text(trip.title, fontWeight = FontWeight.SemiBold)
                                Text("${trip.startDay} → ${trip.endDay}", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                                if (trip.notes.isNotBlank()) {
                                    Text(trip.notes, style = MaterialTheme.typography.bodySmall)
                                }
                            }
                            IconButton(onClick = {
                                scope.launch {
                                    try {
                                        repository.deleteTrip(trip.id)
                                    } catch (e: Exception) {
                                        Toast.makeText(context, e.toUserMessage(), Toast.LENGTH_LONG).show()
                                    }
                                }
                            }) {
                                Icon(Icons.Filled.Delete, contentDescription = "Delete trip")
                            }
                        }
                    }
                }
            }
        }
    }

    if (showAddTrip) {
        val today = WaymarkRepository.todayBucket()
        var title by remember { mutableStateOf("") }
        var startDay by remember { mutableStateOf(today) }
        var endDay by remember { mutableStateOf(today) }
        var notes by remember { mutableStateOf("") }
        AlertDialog(
            onDismissRequest = { showAddTrip = false },
            title = { Text("Create Encrypted Trip") },
            text = {
                Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    OutlinedTextField(title, { title = it }, label = { Text("Trip title") }, singleLine = true, modifier = Modifier.fillMaxWidth())
                    OutlinedTextField(startDay, { startDay = it }, label = { Text("Start (YYYY-MM-DD)") }, singleLine = true, modifier = Modifier.fillMaxWidth())
                    OutlinedTextField(endDay, { endDay = it }, label = { Text("End (YYYY-MM-DD)") }, singleLine = true, modifier = Modifier.fillMaxWidth())
                    OutlinedTextField(notes, { notes = it }, label = { Text("Notes (optional)") }, modifier = Modifier.fillMaxWidth())
                }
            },
            confirmButton = {
                val dateRe = Regex("""\d{4}-\d{2}-\d{2}""")
                Button(
                    enabled = title.isNotBlank() && startDay.matches(dateRe) && endDay.matches(dateRe) && endDay >= startDay,
                    onClick = {
                        showAddTrip = false
                        scope.launch {
                            try {
                                repository.addTrip(title, startDay, endDay, "#38BDF8", notes)
                                Toast.makeText(context, "Trip saved & encrypted", Toast.LENGTH_SHORT).show()
                            } catch (e: Exception) {
                                Toast.makeText(context, e.toUserMessage(), Toast.LENGTH_LONG).show()
                            }
                        }
                    }
                ) { Text("Save") }
            },
            dismissButton = { TextButton(onClick = { showAddTrip = false }) { Text("Cancel") } }
        )
    }
}

@Composable
private fun ModeRow(label: String, km: Double, total: Double, color: Color) {
    Column {
        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
            Text(label, style = MaterialTheme.typography.bodySmall)
            Text(String.format(Locale.US, "%.1f km", km), style = MaterialTheme.typography.bodySmall, fontWeight = FontWeight.SemiBold)
        }
        Spacer(Modifier.height(3.dp))
        LinearProgressIndicator(
            progress = { (km / total).toFloat().coerceIn(0f, 1f) },
            color = color,
            modifier = Modifier.fillMaxWidth().height(6.dp)
        )
    }
}
