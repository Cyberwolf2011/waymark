package app.waymark

import android.Manifest
import android.content.pm.PackageManager
import android.os.Build
import android.os.Bundle
import android.view.WindowManager
import androidx.activity.ComponentActivity
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.padding
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.DateRange
import androidx.compose.material.icons.filled.LocationOn
import androidx.compose.material.icons.filled.Place
import androidx.compose.material.icons.filled.Settings
import androidx.compose.material3.Icon
import androidx.compose.material3.NavigationBar
import androidx.compose.material3.NavigationBarItem
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.core.content.ContextCompat
import app.waymark.service.TrackingCoordinator
import app.waymark.ui.AuthScreen
import app.waymark.ui.PlacesScreen
import app.waymark.ui.SettingsScreen
import app.waymark.ui.TimelineScreen
import app.waymark.ui.VaultSetupScreen
import app.waymark.ui.WaymarkTheme
import app.waymark.ui.WrappedTripsScreen

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()

        val repository = WaymarkApp.get(this).repository

        setContent {
            val oledBlack by repository.oledBlack.collectAsState()
            val dynamicColor by repository.dynamicColor.collectAsState()
            val screenSecurity by repository.screenSecurity.collectAsState()
            val session by repository.session.collectAsState()
            val vaultUnlocked by repository.vaultUnlocked.collectAsState()

            val notifLauncher = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) {}

            LaunchedEffect(screenSecurity) {
                if (screenSecurity) window.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
                else window.clearFlags(WindowManager.LayoutParams.FLAG_SECURE)
            }

            WaymarkTheme(oledBlack = oledBlack, dynamicColor = dynamicColor) {
                when {
                    session == null -> AuthScreen(repository)
                    !vaultUnlocked -> VaultSetupScreen(repository)
                    else -> {
                        LaunchedEffect(Unit) {
                            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU &&
                                ContextCompat.checkSelfPermission(this@MainActivity, Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED
                            ) {
                                notifLauncher.launch(Manifest.permission.POST_NOTIFICATIONS)
                            }
                            TrackingCoordinator.applyConfig(this@MainActivity, reconfigure = false)
                        }
                        var tab by rememberSaveable { mutableIntStateOf(0) }
                        Scaffold(
                            contentWindowInsets = WindowInsets(0, 0, 0, 0),
                            bottomBar = {
                                NavigationBar {
                                    NavigationBarItem(
                                        selected = tab == 0,
                                        onClick = { tab = 0 },
                                        icon = { Icon(Icons.Filled.LocationOn, contentDescription = "Timeline") },
                                        label = { Text("Timeline") }
                                    )
                                    NavigationBarItem(
                                        selected = tab == 1,
                                        onClick = { tab = 1 },
                                        icon = { Icon(Icons.Filled.DateRange, contentDescription = "Wrapped") },
                                        label = { Text("Wrapped") }
                                    )
                                    NavigationBarItem(
                                        selected = tab == 2,
                                        onClick = { tab = 2 },
                                        icon = { Icon(Icons.Filled.Place, contentDescription = "Places") },
                                        label = { Text("Places") }
                                    )
                                    NavigationBarItem(
                                        selected = tab == 3,
                                        onClick = { tab = 3 },
                                        icon = { Icon(Icons.Filled.Settings, contentDescription = "Settings") },
                                        label = { Text("Settings") }
                                    )
                                }
                            }
                        ) { padding ->
                            Box(Modifier.padding(padding)) {
                                when (tab) {
                                    0 -> TimelineScreen(repository)
                                    1 -> WrappedTripsScreen(repository)
                                    2 -> PlacesScreen(repository)
                                    else -> SettingsScreen(repository)
                                }
                            }
                        }
                    }
                }
            }
        }
    }
}
