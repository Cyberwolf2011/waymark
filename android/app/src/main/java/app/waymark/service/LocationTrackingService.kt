package app.waymark.service

import android.annotation.SuppressLint
import android.app.Service
import android.content.Context
import android.content.Intent
import android.content.pm.ServiceInfo
import android.hardware.Sensor
import android.hardware.SensorManager
import android.hardware.TriggerEvent
import android.hardware.TriggerEventListener
import android.location.Location
import android.location.LocationListener
import android.location.LocationManager
import android.net.ConnectivityManager
import android.net.Network
import android.net.NetworkCapabilities
import android.os.Build
import android.os.CancellationSignal
import android.os.Handler
import android.os.IBinder
import android.os.Looper
import android.os.PowerManager
import androidx.core.content.ContextCompat
import app.waymark.WaymarkApp
import app.waymark.data.PowerProfile
import app.waymark.data.TrackingModeState
import app.waymark.engine.TimelineAnalyzer
import java.util.concurrent.Executors
import java.util.concurrent.RejectedExecutionException
import java.util.concurrent.atomic.AtomicBoolean

/**
 * Pure-AOSP ultra-low-battery location recording service (ZERO Google Play Services):
 *  - Uses hardware Significant Motion sensor to sleep GNSS completely when stationary
 *  - Uses single-shot LocationManager.getCurrentLocation() with a hard 12s timeout indoors
 *  - Always piggybacks LocationManager.PASSIVE_PROVIDER (free fixes from other apps)
 *  - Flushes queued points automatically when Wi-Fi becomes available even while sleeping
 *  - Encrypts every point locally with AES-256-GCM before queueing for batched upload
 */
class LocationTrackingService : Service() {

    private val handler = Handler(Looper.getMainLooper())
    private val worker = Executors.newSingleThreadExecutor()
    private val destroyed = AtomicBoolean(false)

    private lateinit var lm: LocationManager
    private lateinit var sensorManager: SensorManager
    private lateinit var connectivityManager: ConnectivityManager
    private lateinit var fixWakeLock: PowerManager.WakeLock
    private var significantMotionSensor: Sensor? = null
    private var networkCallbackRegistered = false

    @Volatile private var configured = false
    @Volatile private var activeProfile: PowerProfile? = null
    @Volatile private var motionArmed = false
    @Volatile private var isSleeping = false
    @Volatile private var lastAcceptedLocation: Location? = null
    @Volatile private var stationarySinceMs = System.currentTimeMillis()
    @Volatile private var activeCancel: CancellationSignal? = null
    @Volatile private var pendingLegacyListener: LocationListener? = null
    @Volatile private var activeFixProvider: String? = null
    @Volatile private var activeFixForceSave: Boolean = false

    private val passiveListener = LocationListener { loc ->
        handleCandidateLocation(loc, fromPassive = true)
    }

    private val networkCallback = object : ConnectivityManager.NetworkCallback() {
        override fun onCapabilitiesChanged(network: Network, caps: NetworkCapabilities) {
            if (destroyed.get()) return
            val hasUnmetered = caps.hasTransport(NetworkCapabilities.TRANSPORT_WIFI) ||
                caps.hasTransport(NetworkCapabilities.TRANSPORT_ETHERNET)
            if (hasUnmetered) {
                runOnWorker {
                    val repo = WaymarkApp.get(this@LocationTrackingService).repository
                    if (repo.db.countUnsynced() > 0) {
                        repo.syncUnsyncedPointsIfAllowed()
                    }
                }
            }
        }
    }

    private val singleShotTimeout = Runnable {
        val timedOutProvider = activeFixProvider
        val forceSave = activeFixForceSave
        cancelActiveFix()
        if (!destroyed.get() &&
            timedOutProvider == LocationManager.GPS_PROVIDER &&
            lm.isProviderEnabled(LocationManager.NETWORK_PROVIDER)
        ) {
            // Indoors GNSS timeout fallback: grab fast low-power network fix
            captureSingleShot(forceSave = forceSave, networkOnly = true)
        }
    }

    private val motionListener = object : TriggerEventListener() {
        override fun onTrigger(event: TriggerEvent?) {
            motionArmed = false
            if (destroyed.get()) return
            isSleeping = false
            stationarySinceMs = System.currentTimeMillis()
            updateModeState(TrackingModeState.ACTIVE_MOVING, "Tracking • Movement detected")
            captureSingleShot()
            val interval = WaymarkApp.get(this@LocationTrackingService).repository.prefs.powerProfile.movingIntervalMinutes
            TrackingCoordinator.scheduleNextCheck(this@LocationTrackingService, interval)
        }
    }

    companion object {
        private const val EXTRA_RECONFIGURE = "extra_reconfigure"

        @Volatile
        var activeInstance: LocationTrackingService? = null
            private set

        fun start(context: Context, reconfigure: Boolean = false) {
            val intent = Intent(context, LocationTrackingService::class.java).apply {
                putExtra(EXTRA_RECONFIGURE, reconfigure)
            }
            ContextCompat.startForegroundService(context, intent)
        }

        fun stop(context: Context) {
            context.stopService(Intent(context, LocationTrackingService::class.java))
        }
    }

    override fun onBind(intent: Intent?): IBinder? = null

    override fun onCreate() {
        super.onCreate()
        activeInstance = this
        lm = getSystemService(Context.LOCATION_SERVICE) as LocationManager
        sensorManager = getSystemService(Context.SENSOR_SERVICE) as SensorManager
        connectivityManager = getSystemService(Context.CONNECTIVITY_SERVICE) as ConnectivityManager
        val pm = getSystemService(Context.POWER_SERVICE) as PowerManager
        fixWakeLock = pm.newWakeLock(PowerManager.PARTIAL_WAKE_LOCK, "Waymark:Fix").apply {
            setReferenceCounted(false)
        }
        significantMotionSensor = sensorManager.getDefaultSensor(Sensor.TYPE_SIGNIFICANT_MOTION)

        val notif = NotificationHelper.buildTrackingNotification(this, "Waymark timeline active")
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE) {
            startForeground(
                NotificationHelper.TRACKING_NOTIFICATION_ID,
                notif,
                ServiceInfo.FOREGROUND_SERVICE_TYPE_LOCATION
            )
        } else {
            startForeground(NotificationHelper.TRACKING_NOTIFICATION_ID, notif)
        }

        WaymarkApp.get(this).repository.updateTelemetry {
            it.copy(hasSignificantMotion = significantMotionSensor != null)
        }
        registerPassiveListener()
        try {
            connectivityManager.registerDefaultNetworkCallback(networkCallback)
            networkCallbackRegistered = true
        } catch (_: Exception) {
        }
    }

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        val repo = WaymarkApp.get(this).repository
        if (repo.session.value == null || !repo.prefs.trackingEnabled || !repo.isVaultUnlocked()) {
            stopSelf()
            return START_NOT_STICKY
        }
        val profile = repo.prefs.powerProfile
        val reconfigure = intent?.getBooleanExtra(EXTRA_RECONFIGURE, false) ?: false

        // Preserve hardware Significant Motion deep sleep when the user merely opens the app
        if (configured && activeProfile == profile && !reconfigure) {
            return START_STICKY
        }

        configured = true
        activeProfile = profile
        if (!profile.gpsEnabled) {
            disarmSignificantMotion()
            isSleeping = false
            updateModeState(TrackingModeState.PASSIVE_LISTENING, "Passive / Zero-GPS mode")
            TrackingCoordinator.scheduleNextCheck(this, profile.movingIntervalMinutes)
        } else {
            disarmSignificantMotion()
            isSleeping = false
            stationarySinceMs = System.currentTimeMillis()
            updateModeState(TrackingModeState.ACTIVE_MOVING, "Tracking • ${profile.title}")
            captureSingleShot()
            TrackingCoordinator.scheduleNextCheck(this, profile.movingIntervalMinutes)
        }
        return START_STICKY
    }

    override fun onDestroy() {
        destroyed.set(true)
        if (activeInstance === this) activeInstance = null
        cancelActiveFix()
        disarmSignificantMotion()
        try {
            lm.removeUpdates(passiveListener)
        } catch (_: Exception) {
        }
        if (networkCallbackRegistered) {
            try {
                connectivityManager.unregisterNetworkCallback(networkCallback)
            } catch (_: Exception) {
            }
            networkCallbackRegistered = false
        }
        TrackingCoordinator.cancelAlarm(this)
        worker.shutdownNow()
        WaymarkApp.get(this).repository.updateTelemetry {
            it.copy(modeState = TrackingModeState.PAUSED)
        }
        super.onDestroy()
    }

    fun onAlarmTick() {
        if (destroyed.get()) return
        val repo = WaymarkApp.get(this).repository
        val profile = repo.prefs.powerProfile
        if (!repo.prefs.trackingEnabled) {
            stopSelf()
            return
        }
        runOnWorker { repo.syncUnsyncedPointsIfAllowed() }

        if (!profile.gpsEnabled) {
            captureSingleShot(networkOnly = true)
            TrackingCoordinator.scheduleNextCheck(this, profile.movingIntervalMinutes)
            return
        }

        if (isSleeping && motionArmed) {
            // Stationary & Significant Motion sensor armed: stay asleep (zero GNSS energy!)
            return
        }

        captureSingleShot()
        TrackingCoordinator.scheduleNextCheck(this, profile.movingIntervalMinutes)
    }

    fun recordNowManual() {
        if (destroyed.get()) return
        disarmSignificantMotion()
        isSleeping = false
        stationarySinceMs = System.currentTimeMillis()
        captureSingleShot(forceSave = true)
        val interval = WaymarkApp.get(this).repository.prefs.powerProfile.movingIntervalMinutes
        TrackingCoordinator.scheduleNextCheck(this, interval)
    }

    private fun runOnWorker(block: () -> Unit) {
        if (destroyed.get() || worker.isShutdown) return
        try {
            worker.execute {
                if (!destroyed.get()) block()
            }
        } catch (_: RejectedExecutionException) {
        }
    }

    private fun releaseFixWakeLock() {
        try {
            if (::fixWakeLock.isInitialized && fixWakeLock.isHeld) {
                fixWakeLock.release()
            }
        } catch (_: Exception) {
        }
    }

    @SuppressLint("MissingPermission")
    private fun cancelActiveFix() {
        handler.removeCallbacks(singleShotTimeout)
        activeCancel?.cancel()
        activeCancel = null
        pendingLegacyListener?.let { listener ->
            try {
                lm.removeUpdates(listener)
            } catch (_: Exception) {
            }
            pendingLegacyListener = null
        }
        activeFixProvider = null
        activeFixForceSave = false
        releaseFixWakeLock()
    }

    @SuppressLint("MissingPermission")
    private fun registerPassiveListener() {
        try {
            lm.requestLocationUpdates(
                LocationManager.PASSIVE_PROVIDER,
                60_000L,
                50f,
                passiveListener,
                Looper.getMainLooper()
            )
        } catch (_: Exception) {
        }
    }

    @SuppressLint("MissingPermission")
    private fun captureSingleShot(forceSave: Boolean = false, networkOnly: Boolean = false) {
        if (destroyed.get()) return
        val repo = WaymarkApp.get(this).repository
        val profile = repo.prefs.powerProfile
        val provider = when {
            networkOnly || !profile.gpsEnabled -> {
                if (lm.isProviderEnabled(LocationManager.NETWORK_PROVIDER)) LocationManager.NETWORK_PROVIDER else return
            }
            lm.isProviderEnabled(LocationManager.GPS_PROVIDER) -> LocationManager.GPS_PROVIDER
            lm.isProviderEnabled(LocationManager.NETWORK_PROVIDER) -> LocationManager.NETWORK_PROVIDER
            else -> return
        }

        cancelActiveFix()
        activeFixProvider = provider
        activeFixForceSave = forceSave
        val signal = CancellationSignal()
        activeCancel = signal
        handler.postDelayed(singleShotTimeout, 12_000L)
        try {
            fixWakeLock.acquire(14_000L)
        } catch (_: Exception) {
        }

        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
            try {
                lm.getCurrentLocation(
                    provider,
                    signal,
                    mainExecutor
                ) { loc ->
                    if (activeCancel === signal) {
                        handler.removeCallbacks(singleShotTimeout)
                        activeCancel = null
                        activeFixProvider = null
                        releaseFixWakeLock()
                    }
                    if (destroyed.get()) return@getCurrentLocation
                    if (loc != null) {
                        handleCandidateLocation(loc, fromPassive = false, forceSave = forceSave)
                    } else if (provider == LocationManager.GPS_PROVIDER && lm.isProviderEnabled(LocationManager.NETWORK_PROVIDER)) {
                        // Indoors fallback: grab fast low-power network fix
                        captureSingleShot(forceSave = forceSave, networkOnly = true)
                    }
                }
            } catch (_: Exception) {
                cancelActiveFix()
            }
        } else {
            try {
                val once = object : LocationListener {
                    override fun onLocationChanged(loc: Location) {
                        if (pendingLegacyListener === this) {
                            cancelActiveFix()
                        } else {
                            try { lm.removeUpdates(this) } catch (_: Exception) {}
                        }
                        if (!destroyed.get()) {
                            handleCandidateLocation(loc, fromPassive = false, forceSave = forceSave)
                        }
                    }
                }
                pendingLegacyListener = once
                lm.requestLocationUpdates(provider, 0L, 0f, once, Looper.getMainLooper())
            } catch (_: Exception) {
                cancelActiveFix()
            }
        }
    }

    private fun handleCandidateLocation(loc: Location, fromPassive: Boolean, forceSave: Boolean = false) {
        if (destroyed.get()) return
        val repo = WaymarkApp.get(this).repository
        val profile: PowerProfile = repo.prefs.powerProfile
        val maxAcc = repo.prefs.maxAccuracyMeters.toFloat()
        if (!forceSave && loc.hasAccuracy() && loc.accuracy > maxAcc) return

        val prev = lastAcceptedLocation
        val now = System.currentTimeMillis()
        if (!forceSave && prev != null) {
            val movedM = TimelineAnalyzer.haversineMeters(prev.latitude, prev.longitude, loc.latitude, loc.longitude)
            val dtMs = now - prev.time
            if (movedM < profile.minDistanceMeters) {
                // Device appears stationary
                if (profile.useSignificantMotionSleep && !fromPassive && significantMotionSensor != null && now - stationarySinceMs >= 5 * 60_000L) {
                    enterStationarySleep()
                }
                if (dtMs < 15 * 60_000L) {
                    return // Skip redundant stationary point to keep timeline & DB super lean
                }
            } else {
                stationarySinceMs = now
                if (isSleeping) {
                    isSleeping = false
                    updateModeState(TrackingModeState.ACTIVE_MOVING, "Tracking • ${profile.title}")
                }
            }
        } else {
            stationarySinceMs = now
        }

        lastAcceptedLocation = loc
        runOnWorker {
            repo.recordLocation(loc)
            repo.syncUnsyncedPointsIfAllowed()
        }
    }

    private fun enterStationarySleep() {
        val sensor = significantMotionSensor ?: return
        if (motionArmed) return
        val ok = sensorManager.requestTriggerSensor(motionListener, sensor)
        if (ok) {
            motionArmed = true
            isSleeping = true
            TrackingCoordinator.cancelAlarm(this)
            updateModeState(TrackingModeState.SLEEPING_MOTION_ARMED, "Sleeping • Significant Motion armed")
        }
    }

    private fun disarmSignificantMotion() {
        val sensor = significantMotionSensor ?: return
        if (motionArmed) {
            try {
                sensorManager.cancelTriggerSensor(motionListener, sensor)
            } catch (_: Exception) {
            }
            motionArmed = false
        }
    }

    private fun updateModeState(state: TrackingModeState, label: String) {
        WaymarkApp.get(this).repository.updateTelemetry { it.copy(modeState = state) }
        NotificationHelper.updateNotification(this, label)
    }
}
