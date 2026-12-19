package app.waymark.ui

import android.annotation.SuppressLint
import android.app.usage.UsageStatsManager
import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.os.Build
import android.os.PowerManager
import android.provider.Settings
import android.widget.Toast
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Add
import androidx.compose.material.icons.filled.Delete
import androidx.compose.material.icons.filled.Share
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.Card
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilterChip
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.RadioButton
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TopAppBar
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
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
import androidx.core.content.FileProvider
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleEventObserver
import androidx.lifecycle.compose.LocalLifecycleOwner
import app.waymark.BuildConfig
import app.waymark.data.PowerProfile
import app.waymark.data.WaymarkRepository
import app.waymark.data.toUserMessage
import kotlinx.coroutines.launch
import java.text.SimpleDateFormat
import java.util.Date
import java.util.Locale

@SuppressLint("BatteryLife")
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun SettingsScreen(repository: WaymarkRepository) {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    val session by repository.session.collectAsState()
    val telemetry by repository.telemetry.collectAsState()
    val powerProfile by repository.powerProfile.collectAsState()
    val wifiOnlySync by repository.wifiOnlySync.collectAsState()
    val maxAccuracyMeters by repository.maxAccuracyMeters.collectAsState()
    val oledBlack by repository.oledBlack.collectAsState()
    val dynamicColor by repository.dynamicColor.collectAsState()
    val screenSecurity by repository.screenSecurity.collectAsState()
    val invites by repository.invites.collectAsState()

    var showLogoutConfirm by remember { mutableStateOf(false) }

    val pm = remember { context.getSystemService(Context.POWER_SERVICE) as PowerManager }
    var unrestricted by remember { mutableStateOf(pm.isIgnoringBatteryOptimizations(context.packageName)) }
    var bucketLabel by remember { mutableStateOf(readBucket(context)) }
    val lifecycleOwner = LocalLifecycleOwner.current
    DisposableEffect(lifecycleOwner) {
        val obs = LifecycleEventObserver { _, ev ->
            if (ev == Lifecycle.Event.ON_RESUME) {
                unrestricted = pm.isIgnoringBatteryOptimizations(context.packageName)
                bucketLabel = readBucket(context)
            }
        }
        lifecycleOwner.lifecycle.addObserver(obs)
        onDispose { lifecycleOwner.lifecycle.removeObserver(obs) }
    }

    LaunchedEffect(session) {
        if (session?.user?.isAdmin == true) {
            try { repository.refreshInvites() } catch (_: Exception) {}
        }
    }

    Scaffold(
        contentWindowInsets = WindowInsets(0, 0, 0, 0),
        topBar = { TopAppBar(title = { Text("Settings", fontWeight = FontWeight.Bold) }) }
    ) { padding ->
        Column(
            modifier = Modifier
                .fillMaxSize()
                .padding(padding)
                .verticalScroll(rememberScrollState())
                .padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(14.dp)
        ) {
            // Telemetry Card
            Card(Modifier.fillMaxWidth()) {
                Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                    Text("Battery & Sensor Telemetry", style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.Bold)
                    Text("State: ${telemetry.modeState.name.replace('_', ' ')}", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.secondary)
                    Text(
                        "Significant Motion HW: ${if (telemetry.hasSignificantMotion) "Available" else "Fallback"} • Fixes today: ${telemetry.fixesToday}",
                        style = MaterialTheme.typography.bodySmall
                    )
                    Text(
                        "Pending upload: ${telemetry.unsyncedCount} • Bucket: $bucketLabel",
                        style = MaterialTheme.typography.labelSmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                    if (telemetry.lastSyncAtMs > 0L) {
                        val fmt = SimpleDateFormat("HH:mm", Locale.getDefault()).format(Date(telemetry.lastSyncAtMs))
                        Text("Last sync: $fmt", style = MaterialTheme.typography.labelSmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                    }
                }
            }

            // Power Profile Card
            Card(Modifier.fillMaxWidth()) {
                Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text("Power Profile", style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.Bold)
                    PowerProfile.entries.forEach { profile ->
                        Row(
                            Modifier.fillMaxWidth().clickable { repository.setPowerProfile(profile) }.padding(vertical = 3.dp),
                            verticalAlignment = Alignment.CenterVertically
                        ) {
                            RadioButton(selected = powerProfile == profile, onClick = { repository.setPowerProfile(profile) })
                            Spacer(Modifier.width(4.dp))
                            Column {
                                Text(profile.title, fontWeight = FontWeight.Medium)
                                Text(profile.subtitle, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                            }
                        }
                    }
                    HorizontalDivider()
                    Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                        Column(Modifier.weight(1f)) {
                            Text("Sync on Wi-Fi Only", fontWeight = FontWeight.Medium)
                            Text("Saves cellular radio energy", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                        }
                        Switch(checked = wifiOnlySync, onCheckedChange = { repository.setWifiOnlySync(it) })
                    }
                    Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                        Text("GPS Accuracy Filter", fontWeight = FontWeight.Medium)
                        Text("Discard noisy fixes worse than selected threshold", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                            listOf(50, 150, 300).forEach { meters ->
                                FilterChip(
                                    selected = maxAccuracyMeters == meters,
                                    onClick = { repository.setMaxAccuracyMeters(meters) },
                                    label = { Text("≤ ${meters}m") }
                                )
                            }
                        }
                    }
                    OutlinedButton(
                        onClick = {
                            try {
                                context.startActivity(
                                    Intent(Settings.ACTION_REQUEST_IGNORE_BATTERY_OPTIMIZATIONS).apply {
                                        data = Uri.parse("package:${context.packageName}")
                                    }
                                )
                            } catch (_: Exception) {
                                context.startActivity(Intent(Settings.ACTION_IGNORE_BATTERY_OPTIMIZATION_SETTINGS))
                            }
                        },
                        modifier = Modifier.fillMaxWidth()
                    ) {
                        Text(if (unrestricted) "Battery: Unrestricted (Optimal)" else "Set Battery to Unrestricted")
                    }
                }
            }

            // Vault & Export Card
            Card(Modifier.fillMaxWidth()) {
                Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                    Text("Vault, Privacy & Export", style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.Bold)
                    Text(
                        if (repository.prefs.isStrongBoxBacked) "Hardware KeyStore: Titan M2 StrongBox active"
                        else "Hardware KeyStore: TEE active",
                        style = MaterialTheme.typography.labelSmall,
                        color = MaterialTheme.colorScheme.secondary
                    )
                    val fp = remember(session?.user?.id) { repository.vaultFingerprint() }
                    Column(Modifier.fillMaxWidth().clickable {
                        val cm = context.getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
                        cm.setPrimaryClip(ClipData.newPlainText("Waymark Vault Fingerprint", fp))
                        Toast.makeText(context, "Fingerprint copied", Toast.LENGTH_SHORT).show()
                    }) {
                        Text("Vault Key Fingerprint (tap to copy):", style = MaterialTheme.typography.bodySmall)
                        Text(fp, fontFamily = FontFamily.Monospace, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.primary)
                    }
                    Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        OutlinedButton(
                            onClick = {
                                scope.launch {
                                    try {
                                        val file = repository.exportAllToGpxFile()
                                        val uri = FileProvider.getUriForFile(context, "${context.packageName}.fileprovider", file)
                                        val share = Intent(Intent.ACTION_SEND).apply {
                                            type = "application/gpx+xml"
                                            putExtra(Intent.EXTRA_STREAM, uri)
                                            addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
                                        }
                                        context.startActivity(Intent.createChooser(share, "Export GPX Timeline"))
                                    } catch (e: Exception) {
                                        Toast.makeText(context, e.toUserMessage(), Toast.LENGTH_LONG).show()
                                    }
                                }
                            },
                            modifier = Modifier.weight(1f)
                        ) { Text("Export GPX") }
                        OutlinedButton(
                            onClick = {
                                val base = session?.serverUrl?.trimEnd('/').orEmpty()
                                if (base.isNotBlank()) {
                                    try {
                                        context.startActivity(Intent(Intent.ACTION_VIEW, Uri.parse(base)))
                                    } catch (_: Exception) {
                                        Toast.makeText(context, "No browser found to open $base", Toast.LENGTH_LONG).show()
                                    }
                                }
                            },
                            modifier = Modifier.weight(1f)
                        ) { Text("Open Web Map") }
                    }
                    Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                        Column(Modifier.weight(1f)) {
                            Text("Screen Security (FLAG_SECURE)", fontWeight = FontWeight.Medium)
                            Text("Blocks screenshots & app-switcher previews", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                        }
                        Switch(checked = screenSecurity, onCheckedChange = { repository.setScreenSecurity(it) })
                    }
                    Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                        Column(Modifier.weight(1f)) {
                            Text("True OLED Black", fontWeight = FontWeight.Medium)
                            Text("Pure #000000 in dark mode", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                        }
                        Switch(checked = oledBlack, onCheckedChange = { repository.setOledBlack(it) })
                    }
                    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
                        Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                            Column(Modifier.weight(1f)) {
                                Text("Material You Dynamic Color", fontWeight = FontWeight.Medium)
                            }
                            Switch(checked = dynamicColor, onCheckedChange = { repository.setDynamicColor(it) })
                        }
                    }
                }
            }

            // Admin Quick Invite Card
            if (session?.user?.isAdmin == true) {
                Card(Modifier.fillMaxWidth()) {
                    Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                        Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.SpaceBetween) {
                            Text("Admin Invites", style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.Bold)
                            Button(onClick = {
                                scope.launch {
                                    try {
                                        val inv = repository.createInvite(1)
                                        val cm = context.getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
                                        cm.setPrimaryClip(ClipData.newPlainText("Waymark Invite", inv.code))
                                        Toast.makeText(context, "Copied ${inv.code}", Toast.LENGTH_SHORT).show()
                                    } catch (e: Exception) {
                                        Toast.makeText(context, e.toUserMessage(), Toast.LENGTH_LONG).show()
                                    }
                                }
                            }) {
                                Icon(Icons.Filled.Add, contentDescription = null)
                                Spacer(Modifier.width(4.dp))
                                Text("New")
                            }
                        }
                        invites.forEach { inv ->
                            Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                                Column(Modifier.weight(1f)) {
                                    Text(inv.code, fontFamily = FontFamily.Monospace, fontWeight = FontWeight.SemiBold)
                                    Text("Used ${inv.usedCount}/${inv.maxUses}", style = MaterialTheme.typography.labelSmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                                }
                                IconButton(onClick = {
                                    val cm = context.getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
                                    cm.setPrimaryClip(ClipData.newPlainText("Waymark Invite", inv.code))
                                    Toast.makeText(context, "Copied", Toast.LENGTH_SHORT).show()
                                }) { Icon(Icons.Filled.Share, contentDescription = "Copy") }
                                IconButton(onClick = {
                                    scope.launch {
                                        try {
                                            repository.deleteInvite(inv.code)
                                        } catch (e: Exception) {
                                            Toast.makeText(context, e.toUserMessage(), Toast.LENGTH_LONG).show()
                                        }
                                    }
                                }) {
                                    Icon(Icons.Filled.Delete, contentDescription = "Delete")
                                }
                            }
                        }
                    }
                }
            }

            Button(
                colors = ButtonDefaults.buttonColors(containerColor = MaterialTheme.colorScheme.error),
                onClick = { showLogoutConfirm = true },
                modifier = Modifier.fillMaxWidth()
            ) {
                Text("Sign Out")
            }

            Text(
                "Waymark v${BuildConfig.VERSION_NAME}",
                style = MaterialTheme.typography.labelSmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                modifier = Modifier.align(Alignment.CenterHorizontally)
            )
        }
    }

    if (showLogoutConfirm) {
        AlertDialog(
            onDismissRequest = { showLogoutConfirm = false },
            title = { Text("Sign out of Waymark?") },
            text = { Text("Tracking will stop and the local encrypted cache will be wiped. Synced points remain safe on your server under your Vault Passphrase.") },
            confirmButton = {
                TextButton(onClick = {
                    showLogoutConfirm = false
                    repository.logout()
                }) { Text("Sign Out", color = MaterialTheme.colorScheme.error) }
            },
            dismissButton = { TextButton(onClick = { showLogoutConfirm = false }) { Text("Cancel") } }
        )
    }
}

private fun readBucket(context: Context): String {
    if (Build.VERSION.SDK_INT < Build.VERSION_CODES.P) return "Default"
    val usm = context.getSystemService(Context.USAGE_STATS_SERVICE) as? UsageStatsManager ?: return "Unknown"
    val bucket = usm.appStandbyBucket
    if (bucket <= 5) return "Exempted (optimal)"
    return when (bucket) {
        UsageStatsManager.STANDBY_BUCKET_ACTIVE -> "Active"
        UsageStatsManager.STANDBY_BUCKET_WORKING_SET -> "Working Set"
        UsageStatsManager.STANDBY_BUCKET_FREQUENT -> "Frequent"
        UsageStatsManager.STANDBY_BUCKET_RARE -> "Rare"
        UsageStatsManager.STANDBY_BUCKET_RESTRICTED -> "Restricted"
        else -> "Default ($bucket)"
    }
}
