package app.waymark.ui

import android.widget.Toast
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Add
import androidx.compose.material.icons.filled.Delete
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilterChip
import androidx.compose.material3.FloatingActionButton
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TopAppBar
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import app.waymark.data.WaymarkRepository
import app.waymark.data.toUserMessage
import kotlinx.coroutines.launch
import java.util.Locale

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun PlacesScreen(repository: WaymarkRepository) {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    val places by repository.places.collectAsState()
    var showAdd by remember { mutableStateOf(false) }

    Scaffold(
        contentWindowInsets = WindowInsets(0, 0, 0, 0),
        topBar = {
            TopAppBar(title = { Text("Saved Places", fontWeight = FontWeight.Bold) })
        },
        floatingActionButton = {
            FloatingActionButton(onClick = { showAdd = true }) {
                Icon(Icons.Filled.Add, contentDescription = "Add place")
            }
        }
    ) { padding ->
        LazyColumn(
            contentPadding = PaddingValues(16.dp),
            verticalArrangement = Arrangement.spacedBy(10.dp),
            modifier = Modifier.fillMaxSize().padding(padding)
        ) {
            if (places.isEmpty()) {
                item {
                    Card(Modifier.fillMaxWidth()) {
                        Text(
                            "No saved places yet. Add 'Home' to unlock 'Farthest from Home' stats in Travel Wrapped.",
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                            modifier = Modifier.padding(16.dp)
                        )
                    }
                }
            } else {
                items(places, key = { it.id }) { p ->
                    Card(Modifier.fillMaxWidth()) {
                        Row(Modifier.padding(14.dp), verticalAlignment = Alignment.CenterVertically) {
                            Column(Modifier.weight(1f)) {
                                Text(p.name, fontWeight = FontWeight.SemiBold)
                                Text(
                                    "${p.category.replaceFirstChar { it.uppercase() }} • ${p.radiusMeters} m geofence",
                                    style = MaterialTheme.typography.labelSmall,
                                    color = MaterialTheme.colorScheme.primary
                                )
                                Text(
                                    String.format(Locale.US, "%.5f, %.5f", p.lat, p.lon),
                                    fontFamily = FontFamily.Monospace,
                                    style = MaterialTheme.typography.labelSmall,
                                    color = MaterialTheme.colorScheme.onSurfaceVariant
                                )
                            }
                            IconButton(onClick = {
                                scope.launch {
                                    try {
                                        repository.deletePlace(p.id)
                                    } catch (e: Exception) {
                                        Toast.makeText(context, e.toUserMessage(), Toast.LENGTH_LONG).show()
                                    }
                                }
                            }) {
                                Icon(Icons.Filled.Delete, contentDescription = "Delete place")
                            }
                        }
                    }
                }
            }
        }
    }

    if (showAdd) {
        var name by remember { mutableStateOf("") }
        var category by remember { mutableStateOf("home") }
        var latText by remember { mutableStateOf("") }
        var lonText by remember { mutableStateOf("") }
        var radiusText by remember { mutableStateOf("120") }

        AlertDialog(
            onDismissRequest = { showAdd = false },
            title = { Text("Add Encrypted Place") },
            text = {
                Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    OutlinedTextField(name, { name = it }, label = { Text("Name (e.g. Home)") }, singleLine = true, modifier = Modifier.fillMaxWidth())
                    Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                        listOf("home", "work", "gym", "custom").forEach { cat ->
                            FilterChip(
                                selected = category == cat,
                                onClick = { category = cat },
                                label = { Text(cat.replaceFirstChar { it.uppercase() }) }
                            )
                        }
                    }
                    OutlinedButton(
                        onClick = {
                            val last = repository.db.getLatestPoint()
                            if (last != null) {
                                latText = String.format(Locale.US, "%.6f", last.lat)
                                lonText = String.format(Locale.US, "%.6f", last.lon)
                            } else {
                                Toast.makeText(context, "No recorded location yet", Toast.LENGTH_SHORT).show()
                            }
                        },
                        modifier = Modifier.fillMaxWidth()
                    ) {
                        Text("Use Latest Recorded Location")
                    }
                    OutlinedTextField(latText, { latText = it }, label = { Text("Latitude") }, singleLine = true, modifier = Modifier.fillMaxWidth())
                    OutlinedTextField(lonText, { lonText = it }, label = { Text("Longitude") }, singleLine = true, modifier = Modifier.fillMaxWidth())
                    OutlinedTextField(radiusText, { radiusText = it }, label = { Text("Radius (meters)") }, singleLine = true, modifier = Modifier.fillMaxWidth())
                }
            },
            confirmButton = {
                val latVal = latText.trim().toDoubleOrNull()
                val lonVal = lonText.trim().toDoubleOrNull()
                val validCoords = latVal != null && lonVal != null && latVal in -90.0..90.0 && lonVal in -180.0..180.0
                Button(
                    enabled = name.isNotBlank() && validCoords,
                    onClick = {
                        showAdd = false
                        scope.launch {
                            try {
                                repository.addPlace(
                                    name = name,
                                    category = category,
                                    lat = latVal!!,
                                    lon = lonVal!!,
                                    radiusMeters = (radiusText.toIntOrNull() ?: 120).coerceIn(25, 2000)
                                )
                                Toast.makeText(context, "Place saved & encrypted", Toast.LENGTH_SHORT).show()
                            } catch (e: Exception) {
                                Toast.makeText(context, e.toUserMessage(), Toast.LENGTH_LONG).show()
                            }
                        }
                    }
                ) { Text("Save") }
            },
            dismissButton = { TextButton(onClick = { showAdd = false }) { Text("Cancel") } }
        )
    }
}
