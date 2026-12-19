package app.waymark.data

import android.content.Context
import android.content.Intent
import android.content.IntentFilter
import android.location.Location
import android.net.ConnectivityManager
import android.net.NetworkCapabilities
import android.os.BatteryManager
import app.waymark.crypto.VaultCrypto
import app.waymark.engine.GpxExporter
import app.waymark.engine.TimelineAnalyzer
import app.waymark.service.TrackingCoordinator
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.withContext
import java.io.File
import java.text.SimpleDateFormat
import java.util.Date
import java.util.Locale
import java.util.UUID

class WaymarkRepository(private val appContext: Context) {
    val prefs = SecurePrefs(appContext)
    val db = LocalDb(appContext)
    val api = ApiClient()

    private val _session = MutableStateFlow(prefs.loadSession())
    val session: StateFlow<SessionInfo?> = _session.asStateFlow()

    private val _vaultUnlocked = MutableStateFlow(prefs.loadVaultKey() != null)
    val vaultUnlocked: StateFlow<Boolean> = _vaultUnlocked.asStateFlow()

    private val _vaultMeta = MutableStateFlow<VaultMeta?>(null)
    val vaultMeta: StateFlow<VaultMeta?> = _vaultMeta.asStateFlow()

    private val _trackingEnabled = MutableStateFlow(prefs.trackingEnabled)
    val trackingEnabled: StateFlow<Boolean> = _trackingEnabled.asStateFlow()

    private val _powerProfile = MutableStateFlow(prefs.powerProfile)
    val powerProfile: StateFlow<PowerProfile> = _powerProfile.asStateFlow()

    private val _wifiOnlySync = MutableStateFlow(prefs.wifiOnlySync)
    val wifiOnlySync: StateFlow<Boolean> = _wifiOnlySync.asStateFlow()

    private val _maxAccuracyMeters = MutableStateFlow(prefs.maxAccuracyMeters)
    val maxAccuracyMeters: StateFlow<Int> = _maxAccuracyMeters.asStateFlow()

    private val _oledBlack = MutableStateFlow(prefs.oledBlackEnabled)
    val oledBlack: StateFlow<Boolean> = _oledBlack.asStateFlow()

    private val _dynamicColor = MutableStateFlow(prefs.dynamicColorEnabled)
    val dynamicColor: StateFlow<Boolean> = _dynamicColor.asStateFlow()

    private val _screenSecurity = MutableStateFlow(prefs.screenSecurityEnabled)
    val screenSecurity: StateFlow<Boolean> = _screenSecurity.asStateFlow()

    private val _days = MutableStateFlow<List<DayCount>>(emptyList())
    val days: StateFlow<List<DayCount>> = _days.asStateFlow()

    private val _places = MutableStateFlow<List<SavedPlace>>(emptyList())
    val places: StateFlow<List<SavedPlace>> = _places.asStateFlow()

    private val _trips = MutableStateFlow<List<TripInfo>>(emptyList())
    val trips: StateFlow<List<TripInfo>> = _trips.asStateFlow()

    private val _invites = MutableStateFlow<List<InviteInfo>>(emptyList())
    val invites: StateFlow<List<InviteInfo>> = _invites.asStateFlow()

    private val _telemetry = MutableStateFlow(
        TrackingTelemetry(
            unsyncedCount = db.countUnsynced(),
            fixesToday = db.countForDay(todayBucket()),
            lastSyncAtMs = prefs.lastSyncAtMs
        )
    )
    val telemetry: StateFlow<TrackingTelemetry> = _telemetry.asStateFlow()

    init {
        if (_session.value != null && _vaultUnlocked.value) {
            _days.value = db.listDays()
            _places.value = db.listPlaces()
            _trips.value = db.listTrips()
        }
    }

    fun isVaultUnlocked(): Boolean = prefs.loadVaultKey() != null

    fun vaultFingerprint(): String =
        prefs.loadVaultKey()?.let { VaultCrypto.vaultFingerprint(it) } ?: "Locked"

    fun updateTelemetry(transform: (TrackingTelemetry) -> TrackingTelemetry) {
        _telemetry.value = transform(_telemetry.value)
    }

    fun setTrackingEnabled(enabled: Boolean) {
        prefs.trackingEnabled = enabled
        _trackingEnabled.value = enabled
        TrackingCoordinator.applyConfig(appContext, reconfigure = true)
    }

    fun setPowerProfile(profile: PowerProfile) {
        prefs.powerProfile = profile
        _powerProfile.value = profile
        TrackingCoordinator.applyConfig(appContext, reconfigure = true)
    }

    fun setWifiOnlySync(wifiOnly: Boolean) {
        prefs.wifiOnlySync = wifiOnly
        _wifiOnlySync.value = wifiOnly
    }

    fun setMaxAccuracyMeters(meters: Int) {
        val clamped = meters.coerceIn(25, 500)
        prefs.maxAccuracyMeters = clamped
        _maxAccuracyMeters.value = clamped
    }

    fun setOledBlack(enabled: Boolean) {
        prefs.oledBlackEnabled = enabled
        _oledBlack.value = enabled
    }

    fun setDynamicColor(enabled: Boolean) {
        prefs.dynamicColorEnabled = enabled
        _dynamicColor.value = enabled
    }

    fun setScreenSecurity(enabled: Boolean) {
        prefs.screenSecurityEnabled = enabled
        _screenSecurity.value = enabled
    }

    suspend fun testServer(url: String): String = withContext(Dispatchers.IO) {
        api.checkHealth(url)
    }

    suspend fun register(url: String, username: String, displayName: String, password: String, invite: String) =
        withContext(Dispatchers.IO) {
            val clean = ApiClient.normalizeBaseUrl(url)
            val (token, user) = api.register(clean, username.trim(), displayName.trim().ifBlank { username.trim() }, password, invite.trim())
            val sess = SessionInfo(clean, token, user)
            prefs.saveSession(sess)
            _session.value = sess
            _vaultMeta.value = api.getVault(clean, token)
        }

    suspend fun login(url: String, username: String, password: String) = withContext(Dispatchers.IO) {
        val clean = ApiClient.normalizeBaseUrl(url)
        val (token, user) = api.login(clean, username.trim(), password)
        val sess = SessionInfo(clean, token, user)
        prefs.saveSession(sess)
        _session.value = sess
        _vaultMeta.value = api.getVault(clean, token)
    }

    suspend fun refreshVaultMeta(): VaultMeta? = withContext(Dispatchers.IO) {
        val sess = _session.value ?: return@withContext null
        val meta = api.getVault(sess.serverUrl, sess.token)
        _vaultMeta.value = meta
        meta
    }

    suspend fun createVault(passphrase: String) = withContext(Dispatchers.IO) {
        val sess = _session.value ?: error("Not signed in")
        val init = VaultCrypto.createVault(sess.user.id, passphrase)
        val meta = VaultMeta(init.saltB64, init.checkCtB64, init.checkIvB64, init.iterations)
        api.setVault(sess.serverUrl, sess.token, meta)
        prefs.saveVaultKey(init.keyBytes)
        _vaultMeta.value = meta
        _vaultUnlocked.value = true
        syncAll()
    }

    suspend fun unlockVault(passphrase: String) = withContext(Dispatchers.IO) {
        val sess = _session.value ?: error("Not signed in")
        val meta = _vaultMeta.value ?: api.getVault(sess.serverUrl, sess.token) ?: error("Vault not initialized")
        val key = VaultCrypto.deriveKey(passphrase, VaultCrypto.decodeBytes(meta.salt), meta.iterations)
        require(VaultCrypto.verifyVaultKey(key, sess.user.id, meta.checkCt, meta.checkIv)) {
            "Incorrect Vault Passphrase"
        }
        prefs.saveVaultKey(key)
        _vaultMeta.value = meta
        _vaultUnlocked.value = true
        syncAll()
    }

    fun logout() {
        prefs.trackingEnabled = false
        _trackingEnabled.value = false
        TrackingCoordinator.applyConfig(appContext)
        prefs.clearSessionAndVault()
        db.clearAll()
        File(appContext.cacheDir, "exports").deleteRecursively()
        _vaultUnlocked.value = false
        _vaultMeta.value = null
        _days.value = emptyList()
        _places.value = emptyList()
        _trips.value = emptyList()
        _invites.value = emptyList()
        _session.value = null
    }

    fun recordLocation(loc: Location) {
        val sess = _session.value ?: return
        val key = prefs.loadVaultKey() ?: return
        val ts = if (loc.time > 0L) loc.time else System.currentTimeMillis()
        val day = formatDay(ts)
        val (batPct, charging) = readBatteryState()
        val mode = if (loc.hasSpeed()) TimelineAnalyzer.classifyMode(loc.speed.toDouble()) else "still"

        val pt = LocationPoint(
            clientUid = "${prefs.deviceId()}-$ts-${UUID.randomUUID().toString().take(6)}",
            dayBucket = day,
            recordedAt = ts,
            lat = loc.latitude,
            lon = loc.longitude,
            alt = if (loc.hasAltitude()) loc.altitude else 0.0,
            acc = if (loc.hasAccuracy()) loc.accuracy else 0f,
            speed = if (loc.hasSpeed()) loc.speed else 0f,
            bearing = if (loc.hasBearing()) loc.bearing else 0f,
            activity = mode,
            provider = loc.provider ?: "gps",
            batteryPct = batPct,
            charging = charging,
            synced = false
        )
        val env = VaultCrypto.encryptPointJson(key, sess.user.id, day, pt.toPayloadJson().toString())
        db.insertPoint(pt, prefs.deviceId(), env.ciphertextB64, env.nonceB64, synced = false)
        _days.value = db.listDays()
        updateTelemetry {
            it.copy(
                lastFixAtMs = ts,
                lastAccuracyMeters = pt.acc,
                lastProvider = pt.provider,
                fixesToday = db.countForDay(todayBucket()),
                unsyncedCount = db.countUnsynced(),
                lastLat = pt.lat,
                lastLon = pt.lon
            )
        }
    }

    fun syncUnsyncedPointsIfAllowed(): Int {
        val sess = _session.value ?: return 0
        if (prefs.wifiOnlySync && !isUnmeteredWifi()) return 0
        var total = 0
        while (true) {
            val batch = db.listUnsynced(500)
            if (batch.isEmpty()) break
            try {
                api.uploadPointsBatch(sess.serverUrl, sess.token, batch)
                db.markSynced(batch.map { it.clientUid })
                total += batch.size
                val now = System.currentTimeMillis()
                prefs.lastSyncAtMs = now
                updateTelemetry { it.copy(unsyncedCount = db.countUnsynced(), lastSyncAtMs = now) }
            } catch (_: Exception) {
                break
            }
        }
        return total
    }

    suspend fun syncAll() = withContext(Dispatchers.IO) {
        val sess = _session.value ?: return@withContext
        val key = prefs.loadVaultKey() ?: return@withContext
        syncUnsyncedPointsIfAllowed()

        // Pull places & trips
        val remotePlaces = api.listPlaces(sess.serverUrl, sess.token).mapNotNull { dto ->
            try {
                val o = VaultCrypto.decryptPlaceJson(key, sess.user.id, dto.ciphertext, dto.nonce)
                val lat = o.getDouble("lat")
                val lon = o.getDouble("lon")
                if (!lat.isFinite() || !lon.isFinite() || lat !in -90.0..90.0 || lon !in -180.0..180.0) return@mapNotNull null
                SavedPlace(dto.id, o.getString("name"), o.optString("category", "custom"), lat, lon, o.optInt("radius_m", 120).coerceIn(25, 5000), o.optString("notes", ""))
            } catch (_: Exception) {
                null
            }
        }
        db.replacePlaces(remotePlaces)
        _places.value = db.listPlaces()

        val remoteTrips = api.listTrips(sess.serverUrl, sess.token).mapNotNull { dto ->
            try {
                val o = VaultCrypto.decryptTripJson(key, sess.user.id, dto.ciphertext, dto.nonce)
                TripInfo(dto.id, o.getString("title"), dto.startDay, dto.endDay, o.optString("color", "#38BDF8"), o.optString("notes", ""))
            } catch (_: Exception) {
                null
            }
        }
        db.replaceTrips(remoteTrips)
        _trips.value = db.listTrips()

        // Pull days list & latest 7 days of points from server if missing locally
        val serverDays = api.listDays(sess.serverUrl, sess.token)
        if (serverDays.isNotEmpty()) {
            val newest = serverDays.first().day
            val earliest = serverDays.take(7).last().day
            pullPointsRange(earliest, newest)
        }
        _days.value = db.listDays()
    }

    suspend fun loadPointsForDay(day: String, forceRefresh: Boolean = false): List<LocationPoint> = withContext(Dispatchers.IO) {
        val local = db.listPointsInRange(day, day)
        if (local.isNotEmpty() && !forceRefresh) return@withContext local
        try {
            pullPointsRange(day, day)
        } catch (_: Exception) {
        }
        db.listPointsInRange(day, day)
    }

    suspend fun loadPointsForYear(year: Int): List<LocationPoint> = withContext(Dispatchers.IO) {
        try {
            pullPointsRange("$year-01-01", "$year-12-31")
        } catch (_: Exception) {
        }
        db.listPointsInRange("$year-01-01", "$year-12-31")
    }

    private fun pullPointsRange(fromDay: String, toDay: String) {
        val sess = _session.value ?: return
        val key = prefs.loadVaultKey() ?: return
        var afterTs = 0L
        var afterId = 0L
        for (pageIdx in 0 until 30) {
            val page = api.listPointsPage(
                baseUrl = sess.serverUrl,
                token = sess.token,
                fromDay = fromDay,
                toDay = toDay,
                afterTs = afterTs,
                afterId = afterId,
                limit = 5000
            )
            for (dto in page.points) {
                try {
                    val o = VaultCrypto.decryptPointJson(key, sess.user.id, dto.dayBucket, dto.ciphertext, dto.nonce)
                    val lat = o.getDouble("lat")
                    val lon = o.getDouble("lon")
                    if (!lat.isFinite() || !lon.isFinite() || lat !in -90.0..90.0 || lon !in -180.0..180.0) continue
                    val pt = LocationPoint(
                        clientUid = dto.clientUid,
                        dayBucket = dto.dayBucket,
                        recordedAt = dto.recordedAt,
                        lat = lat,
                        lon = lon,
                        alt = o.optDouble("alt", 0.0),
                        acc = o.optDouble("acc", 0.0).toFloat(),
                        speed = o.optDouble("spd", 0.0).toFloat(),
                        bearing = o.optDouble("brg", 0.0).toFloat(),
                        activity = o.optString("act", "still"),
                        provider = o.optString("prov", "gps"),
                        batteryPct = o.optInt("bat", 0),
                        charging = o.optBoolean("chg", false),
                        synced = true
                    )
                    db.insertPoint(pt, dto.deviceId, dto.ciphertext, dto.nonce, synced = true)
                } catch (_: Exception) {
                }
            }
            if (!page.hasMore || page.points.isEmpty()) break
            val last = page.points.last()
            if (last.recordedAt == afterTs && last.id == afterId) break
            afterTs = last.recordedAt
            afterId = last.id
        }
    }

    suspend fun deleteDay(day: String) = withContext(Dispatchers.IO) {
        val sess = _session.value ?: return@withContext
        db.deleteDay(day)
        try {
            api.deleteDay(sess.serverUrl, sess.token, day)
        } catch (_: Exception) {
        }
        _days.value = db.listDays()
    }

    suspend fun addPlace(name: String, category: String, lat: Double, lon: Double, radiusMeters: Int) =
        withContext(Dispatchers.IO) {
            val sess = _session.value ?: error("Not signed in")
            val key = prefs.loadVaultKey() ?: error("Vault locked")
            val temp = SavedPlace("", name.trim(), category, lat, lon, radiusMeters)
            val env = VaultCrypto.encryptPlaceJson(key, sess.user.id, temp.toPayloadJson().toString())
            api.createPlace(sess.serverUrl, sess.token, env.ciphertextB64, env.nonceB64)
            syncAll()
        }

    suspend fun deletePlace(id: String) = withContext(Dispatchers.IO) {
        val sess = _session.value ?: return@withContext
        api.deletePlace(sess.serverUrl, sess.token, id)
        syncAll()
    }

    suspend fun addTrip(title: String, startDay: String, endDay: String, colorHex: String, notes: String) =
        withContext(Dispatchers.IO) {
            val sess = _session.value ?: error("Not signed in")
            val key = prefs.loadVaultKey() ?: error("Vault locked")
            val temp = TripInfo("", title.trim(), startDay, endDay, colorHex, notes.trim())
            val env = VaultCrypto.encryptTripJson(key, sess.user.id, temp.toPayloadJson().toString())
            api.createTrip(sess.serverUrl, sess.token, startDay, endDay, env.ciphertextB64, env.nonceB64)
            syncAll()
        }

    suspend fun deleteTrip(id: String) = withContext(Dispatchers.IO) {
        val sess = _session.value ?: return@withContext
        api.deleteTrip(sess.serverUrl, sess.token, id)
        syncAll()
    }

    suspend fun refreshInvites() = withContext(Dispatchers.IO) {
        val sess = _session.value ?: return@withContext
        if (!sess.user.isAdmin) return@withContext
        _invites.value = api.listInvites(sess.serverUrl, sess.token)
    }

    suspend fun createInvite(maxUses: Int = 1): InviteInfo = withContext(Dispatchers.IO) {
        val sess = _session.value ?: error("Not signed in")
        val inv = api.createInvite(sess.serverUrl, sess.token, maxUses)
        refreshInvites()
        inv
    }

    suspend fun deleteInvite(code: String) = withContext(Dispatchers.IO) {
        val sess = _session.value ?: return@withContext
        api.deleteInvite(sess.serverUrl, sess.token, code)
        refreshInvites()
    }

    suspend fun exportAllToGpxFile(): File = withContext(Dispatchers.IO) {
        val pts = db.listPointsInRange("1970-01-01", "2999-12-31")
        if (pts.isEmpty()) throw IllegalStateException("No recorded points to export yet.")
        val xml = GpxExporter.export(pts, "Waymark Timeline Export")
        val dir = File(appContext.cacheDir, "exports").apply { mkdirs() }
        val file = File(dir, "waymark-${todayBucket()}.gpx")
        file.writeText(xml, Charsets.UTF_8)
        file
    }

    private fun isUnmeteredWifi(): Boolean {
        val cm = appContext.getSystemService(Context.CONNECTIVITY_SERVICE) as ConnectivityManager
        val caps = cm.getNetworkCapabilities(cm.activeNetwork) ?: return false
        return caps.hasTransport(NetworkCapabilities.TRANSPORT_WIFI) ||
            caps.hasTransport(NetworkCapabilities.TRANSPORT_ETHERNET)
    }

    private fun readBatteryState(): Pair<Int, Boolean> {
        val intent = appContext.registerReceiver(null, IntentFilter(Intent.ACTION_BATTERY_CHANGED)) ?: return 0 to false
        val level = intent.getIntExtra(BatteryManager.EXTRA_LEVEL, -1)
        val scale = intent.getIntExtra(BatteryManager.EXTRA_SCALE, -1)
        val status = intent.getIntExtra(BatteryManager.EXTRA_STATUS, -1)
        val pct = if (level >= 0 && scale > 0) (level * 100) / scale else 0
        val chg = status == BatteryManager.BATTERY_STATUS_CHARGING || status == BatteryManager.BATTERY_STATUS_FULL
        return pct to chg
    }

    companion object {
        fun todayBucket(): String = formatDay(System.currentTimeMillis())
        fun formatDay(tsMs: Long): String = SimpleDateFormat("yyyy-MM-dd", Locale.US).format(Date(tsMs))
    }
}
