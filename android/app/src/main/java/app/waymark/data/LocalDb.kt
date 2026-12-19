package app.waymark.data

import android.content.ContentValues
import android.content.Context
import android.database.sqlite.SQLiteDatabase
import android.database.sqlite.SQLiteOpenHelper

class LocalDb(context: Context) : SQLiteOpenHelper(context, "waymark_local.db", null, 1) {

    data class UnsyncedPointRow(
        val clientUid: String,
        val deviceId: String,
        val recordedAt: Long,
        val dayBucket: String,
        val ciphertext: String,
        val nonce: String
    )

    override fun onConfigure(db: SQLiteDatabase) {
        super.onConfigure(db)
        db.enableWriteAheadLogging()
    }

    override fun onCreate(db: SQLiteDatabase) {
        db.execSQL(
            """
            CREATE TABLE points (
                client_uid TEXT PRIMARY KEY,
                device_id TEXT NOT NULL,
                day_bucket TEXT NOT NULL,
                recorded_at INTEGER NOT NULL,
                lat REAL NOT NULL,
                lon REAL NOT NULL,
                alt REAL NOT NULL DEFAULT 0,
                acc REAL NOT NULL DEFAULT 0,
                spd REAL NOT NULL DEFAULT 0,
                brg REAL NOT NULL DEFAULT 0,
                activity TEXT NOT NULL DEFAULT 'still',
                provider TEXT NOT NULL DEFAULT 'gps',
                bat INTEGER NOT NULL DEFAULT 0,
                charging INTEGER NOT NULL DEFAULT 0,
                ciphertext TEXT NOT NULL,
                nonce TEXT NOT NULL,
                synced INTEGER NOT NULL DEFAULT 0
            )
            """.trimIndent()
        )
        db.execSQL("CREATE INDEX idx_pts_day ON points(day_bucket, recorded_at)")
        db.execSQL("CREATE INDEX idx_pts_synced ON points(synced, recorded_at)")

        db.execSQL(
            """
            CREATE TABLE places (
                id TEXT PRIMARY KEY,
                name TEXT NOT NULL,
                category TEXT NOT NULL,
                lat REAL NOT NULL,
                lon REAL NOT NULL,
                radius_m INTEGER NOT NULL,
                notes TEXT NOT NULL DEFAULT ''
            )
            """.trimIndent()
        )

        db.execSQL(
            """
            CREATE TABLE trips (
                id TEXT PRIMARY KEY,
                title TEXT NOT NULL,
                start_day TEXT NOT NULL,
                end_day TEXT NOT NULL,
                color_hex TEXT NOT NULL,
                notes TEXT NOT NULL DEFAULT ''
            )
            """.trimIndent()
        )
    }

    override fun onUpgrade(db: SQLiteDatabase, oldVersion: Int, newVersion: Int) {
        db.execSQL("DROP TABLE IF EXISTS points")
        db.execSQL("DROP TABLE IF EXISTS places")
        db.execSQL("DROP TABLE IF EXISTS trips")
        onCreate(db)
    }

    @Synchronized
    fun clearAll() {
        writableDatabase.apply {
            delete("points", null, null)
            delete("places", null, null)
            delete("trips", null, null)
        }
    }

    @Synchronized
    fun insertPoint(
        pt: LocationPoint,
        deviceId: String,
        ciphertext: String,
        nonce: String,
        synced: Boolean
    ) {
        val cv = ContentValues().apply {
            put("client_uid", pt.clientUid)
            put("device_id", deviceId)
            put("day_bucket", pt.dayBucket)
            put("recorded_at", pt.recordedAt)
            put("lat", pt.lat)
            put("lon", pt.lon)
            put("alt", pt.alt)
            put("acc", pt.acc)
            put("spd", pt.speed)
            put("brg", pt.bearing)
            put("activity", pt.activity)
            put("provider", pt.provider)
            put("bat", pt.batteryPct)
            put("charging", if (pt.charging) 1 else 0)
            put("ciphertext", ciphertext)
            put("nonce", nonce)
            put("synced", if (synced) 1 else 0)
        }
        writableDatabase.insertWithOnConflict("points", null, cv, SQLiteDatabase.CONFLICT_IGNORE)
    }

    @Synchronized
    fun listUnsynced(limit: Int = 500): List<UnsyncedPointRow> {
        val out = mutableListOf<UnsyncedPointRow>()
        readableDatabase.rawQuery(
            """
            SELECT client_uid, device_id, recorded_at, day_bucket, ciphertext, nonce
            FROM points WHERE synced = 0 ORDER BY recorded_at ASC LIMIT ?
            """.trimIndent(),
            arrayOf(limit.toString())
        ).use { c ->
            while (c.moveToNext()) {
                out.add(
                    UnsyncedPointRow(
                        clientUid = c.getString(0),
                        deviceId = c.getString(1),
                        recordedAt = c.getLong(2),
                        dayBucket = c.getString(3),
                        ciphertext = c.getString(4),
                        nonce = c.getString(5)
                    )
                )
            }
        }
        return out
    }

    @Synchronized
    fun markSynced(uids: List<String>) {
        if (uids.isEmpty()) return
        val db = writableDatabase
        db.beginTransaction()
        try {
            val cv = ContentValues().apply { put("synced", 1) }
            uids.forEach { uid ->
                db.update("points", cv, "client_uid = ?", arrayOf(uid))
            }
            db.setTransactionSuccessful()
        } finally {
            db.endTransaction()
        }
    }

    @Synchronized
    fun countUnsynced(): Int =
        readableDatabase.rawQuery("SELECT COUNT(*) FROM points WHERE synced = 0", null).use {
            if (it.moveToFirst()) it.getInt(0) else 0
        }

    @Synchronized
    fun countForDay(dayBucket: String): Int =
        readableDatabase.rawQuery("SELECT COUNT(*) FROM points WHERE day_bucket = ?", arrayOf(dayBucket)).use {
            if (it.moveToFirst()) it.getInt(0) else 0
        }

    @Synchronized
    fun listDays(): List<DayCount> {
        val out = mutableListOf<DayCount>()
        readableDatabase.rawQuery(
            "SELECT day_bucket, COUNT(*) FROM points GROUP BY day_bucket ORDER BY day_bucket DESC",
            null
        ).use { c ->
            while (c.moveToNext()) out.add(DayCount(c.getString(0), c.getInt(1)))
        }
        return out
    }

    @Synchronized
    fun listPointsInRange(fromDay: String, toDay: String): List<LocationPoint> {
        val out = mutableListOf<LocationPoint>()
        readableDatabase.rawQuery(
            """
            SELECT client_uid, day_bucket, recorded_at, lat, lon, alt, acc, spd, brg, activity, provider, bat, charging, synced
            FROM points
            WHERE day_bucket >= ? AND day_bucket <= ?
            ORDER BY recorded_at ASC
            """.trimIndent(),
            arrayOf(fromDay, toDay)
        ).use { c ->
            while (c.moveToNext()) {
                out.add(
                    LocationPoint(
                        clientUid = c.getString(0),
                        dayBucket = c.getString(1),
                        recordedAt = c.getLong(2),
                        lat = c.getDouble(3),
                        lon = c.getDouble(4),
                        alt = c.getDouble(5),
                        acc = c.getFloat(6),
                        speed = c.getFloat(7),
                        bearing = c.getFloat(8),
                        activity = c.getString(9),
                        provider = c.getString(10),
                        batteryPct = c.getInt(11),
                        charging = c.getInt(12) != 0,
                        synced = c.getInt(13) != 0
                    )
                )
            }
        }
        return out
    }

    @Synchronized
    fun getLatestPoint(): LocationPoint? {
        readableDatabase.rawQuery(
            """
            SELECT client_uid, day_bucket, recorded_at, lat, lon, alt, acc, spd, brg, activity, provider, bat, charging, synced
            FROM points ORDER BY recorded_at DESC LIMIT 1
            """.trimIndent(),
            null
        ).use { c ->
            if (c.moveToFirst()) {
                return LocationPoint(
                    clientUid = c.getString(0),
                    dayBucket = c.getString(1),
                    recordedAt = c.getLong(2),
                    lat = c.getDouble(3),
                    lon = c.getDouble(4),
                    alt = c.getDouble(5),
                    acc = c.getFloat(6),
                    speed = c.getFloat(7),
                    bearing = c.getFloat(8),
                    activity = c.getString(9),
                    provider = c.getString(10),
                    batteryPct = c.getInt(11),
                    charging = c.getInt(12) != 0,
                    synced = c.getInt(13) != 0
                )
            }
        }
        return null
    }

    @Synchronized
    fun deleteDay(dayBucket: String) {
        writableDatabase.delete("points", "day_bucket = ?", arrayOf(dayBucket))
    }

    @Synchronized
    fun replacePlaces(places: List<SavedPlace>) {
        val db = writableDatabase
        db.beginTransaction()
        try {
            db.delete("places", null, null)
            places.forEach { p ->
                val cv = ContentValues().apply {
                    put("id", p.id)
                    put("name", p.name)
                    put("category", p.category)
                    put("lat", p.lat)
                    put("lon", p.lon)
                    put("radius_m", p.radiusMeters)
                    put("notes", p.notes)
                }
                db.insertWithOnConflict("places", null, cv, SQLiteDatabase.CONFLICT_REPLACE)
            }
            db.setTransactionSuccessful()
        } finally {
            db.endTransaction()
        }
    }

    @Synchronized
    fun listPlaces(): List<SavedPlace> {
        val out = mutableListOf<SavedPlace>()
        readableDatabase.rawQuery(
            "SELECT id, name, category, lat, lon, radius_m, notes FROM places ORDER BY name ASC",
            null
        ).use { c ->
            while (c.moveToNext()) {
                out.add(SavedPlace(c.getString(0), c.getString(1), c.getString(2), c.getDouble(3), c.getDouble(4), c.getInt(5), c.getString(6)))
            }
        }
        return out
    }

    @Synchronized
    fun replaceTrips(trips: List<TripInfo>) {
        val db = writableDatabase
        db.beginTransaction()
        try {
            db.delete("trips", null, null)
            trips.forEach { t ->
                val cv = ContentValues().apply {
                    put("id", t.id)
                    put("title", t.title)
                    put("start_day", t.startDay)
                    put("end_day", t.endDay)
                    put("color_hex", t.colorHex)
                    put("notes", t.notes)
                }
                db.insertWithOnConflict("trips", null, cv, SQLiteDatabase.CONFLICT_REPLACE)
            }
            db.setTransactionSuccessful()
        } finally {
            db.endTransaction()
        }
    }

    @Synchronized
    fun listTrips(): List<TripInfo> {
        val out = mutableListOf<TripInfo>()
        readableDatabase.rawQuery(
            "SELECT id, title, start_day, end_day, color_hex, notes FROM trips ORDER BY start_day DESC",
            null
        ).use { c ->
            while (c.moveToNext()) {
                out.add(TripInfo(c.getString(0), c.getString(1), c.getString(2), c.getString(3), c.getString(4), c.getString(5)))
            }
        }
        return out
    }
}
