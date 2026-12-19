package app.waymark.data

import org.json.JSONObject

enum class PowerProfile(
    val id: String,
    val title: String,
    val subtitle: String,
    val movingIntervalMinutes: Int,
    val minDistanceMeters: Float,
    val useSignificantMotionSleep: Boolean,
    val gpsEnabled: Boolean
) {
    PIXEL_ECO(
        id = "pixel_eco",
        title = "Pixel Eco (Recommended)",
        subtitle = "Significant Motion sleep • 3m / 120m single-shot fix while moving",
        movingIntervalMinutes = 3,
        minDistanceMeters = 120f,
        useSignificantMotionSleep = true,
        gpsEnabled = true
    ),
    BALANCED_TRAVEL(
        id = "balanced_travel",
        title = "Balanced Travel",
        subtitle = "Higher detail routes • 1m / 50m while moving, sleeps when still",
        movingIntervalMinutes = 1,
        minDistanceMeters = 50f,
        useSignificantMotionSleep = true,
        gpsEnabled = true
    ),
    PASSIVE_ONLY(
        id = "passive_only",
        title = "Passive / Zero-GPS",
        subtitle = "Never turns on GPS • piggybacks passive fixes + 20m network check",
        movingIntervalMinutes = 20,
        minDistanceMeters = 150f,
        useSignificantMotionSleep = false,
        gpsEnabled = false
    );

    companion object {
        fun fromId(id: String?): PowerProfile =
            entries.firstOrNull { it.id == id } ?: PIXEL_ECO
    }
}

enum class TrackingModeState {
    PAUSED,
    ACTIVE_MOVING,
    SLEEPING_MOTION_ARMED,
    PASSIVE_LISTENING
}

data class UserInfo(
    val id: String,
    val username: String,
    val displayName: String,
    val isAdmin: Boolean = false
) {
    fun toJson(): JSONObject = JSONObject().apply {
        put("id", id)
        put("username", username)
        put("display_name", displayName)
        put("is_admin", isAdmin)
    }

    companion object {
        fun fromJson(o: JSONObject): UserInfo = UserInfo(
            id = o.getString("id"),
            username = o.getString("username"),
            displayName = o.optString("display_name", o.getString("username")),
            isAdmin = o.optBoolean("is_admin", false)
        )
    }
}

data class VaultMeta(
    val salt: String,
    val checkCt: String,
    val checkIv: String,
    val iterations: Int
)

data class SessionInfo(
    val serverUrl: String,
    val token: String,
    val user: UserInfo
)

data class LocationPoint(
    val clientUid: String,
    val dayBucket: String,
    val recordedAt: Long,
    val lat: Double,
    val lon: Double,
    val alt: Double = 0.0,
    val acc: Float = 0f,
    val speed: Float = 0f,
    val bearing: Float = 0f,
    val activity: String = "still",
    val provider: String = "gps",
    val batteryPct: Int = 0,
    val charging: Boolean = false,
    val synced: Boolean = false
) {
    fun toPayloadJson(): JSONObject = JSONObject().apply {
        put("lat", lat)
        put("lon", lon)
        put("alt", alt)
        put("acc", acc.toDouble())
        put("spd", speed.toDouble())
        put("brg", bearing.toDouble())
        put("act", activity)
        put("prov", provider)
        put("bat", batteryPct)
        put("chg", charging)
    }
}

data class SavedPlace(
    val id: String,
    val name: String,
    val category: String,
    val lat: Double,
    val lon: Double,
    val radiusMeters: Int = 120,
    val notes: String = ""
) {
    fun toPayloadJson(): JSONObject = JSONObject().apply {
        put("name", name)
        put("category", category)
        put("lat", lat)
        put("lon", lon)
        put("radius_m", radiusMeters)
        put("notes", notes)
    }
}

data class TripInfo(
    val id: String,
    val title: String,
    val startDay: String,
    val endDay: String,
    val colorHex: String = "#38BDF8",
    val notes: String = ""
) {
    fun toPayloadJson(): JSONObject = JSONObject().apply {
        put("title", title)
        put("notes", notes)
        put("color", colorHex)
    }
}

data class DayCount(
    val day: String,
    val count: Int
)

data class InviteInfo(
    val code: String,
    val maxUses: Int,
    val usedCount: Int,
    val grantsAdmin: Boolean,
    val expiresAt: Long?,
    val createdAt: Long
) {
    companion object {
        fun fromJson(o: JSONObject): InviteInfo = InviteInfo(
            code = o.getString("code"),
            maxUses = o.optInt("max_uses", 1),
            usedCount = o.optInt("used_count", 0),
            grantsAdmin = o.optBoolean("grants_admin", false),
            expiresAt = if (o.has("expires_at") && !o.isNull("expires_at")) o.getLong("expires_at") else null,
            createdAt = o.optLong("created_at", 0L)
        )
    }
}

data class TrackingTelemetry(
    val modeState: TrackingModeState = TrackingModeState.PAUSED,
    val hasSignificantMotion: Boolean = false,
    val lastFixAtMs: Long = 0L,
    val lastAccuracyMeters: Float = 0f,
    val lastProvider: String = "",
    val fixesToday: Int = 0,
    val unsyncedCount: Int = 0,
    val lastSyncAtMs: Long = 0L,
    val lastLat: Double? = null,
    val lastLon: Double? = null
)
