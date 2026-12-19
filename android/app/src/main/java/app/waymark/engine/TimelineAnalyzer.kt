package app.waymark.engine

import app.waymark.data.LocationPoint
import app.waymark.data.SavedPlace
import kotlin.math.asin
import kotlin.math.cos
import kotlin.math.max
import kotlin.math.sin
import kotlin.math.sqrt

object TimelineAnalyzer {

    sealed interface TimelineSegment {
        val startTs: Long
        val endTs: Long
        val centerLat: Double
        val centerLon: Double
    }

    data class VisitSegment(
        override val startTs: Long,
        override val endTs: Long,
        override val centerLat: Double,
        override val centerLon: Double,
        val placeName: String,
        val category: String,
        val matchedPlaceId: String?,
        val pointCount: Int
    ) : TimelineSegment

    data class MoveSegment(
        override val startTs: Long,
        override val endTs: Long,
        override val centerLat: Double,
        override val centerLon: Double,
        val distanceMeters: Double,
        val mode: String
    ) : TimelineSegment

    data class PlaceVisitStat(
        val name: String,
        val category: String,
        val visits: Int,
        val totalMinutes: Long
    )

    data class WrappedStats(
        val year: Int,
        val totalDistanceKm: Double,
        val activeDays: Int,
        val totalVisits: Int,
        val longestDayKm: Double,
        val longestDay: String,
        val farthestFromHomeKm: Double?,
        val walkKm: Double,
        val bikeKm: Double,
        val driveKm: Double,
        val monthlyKm: List<Double>,
        val topPlaces: List<PlaceVisitStat>
    )

    fun haversineMeters(lat1: Double, lon1: Double, lat2: Double, lon2: Double): Double {
        val r = 6_371_000.0
        val dLat = Math.toRadians(lat2 - lat1)
        val dLon = Math.toRadians(lon2 - lon1)
        val a = sin(dLat / 2.0) * sin(dLat / 2.0) +
            cos(Math.toRadians(lat1)) * cos(Math.toRadians(lat2)) *
            sin(dLon / 2.0) * sin(dLon / 2.0)
        return 2.0 * r * asin(sqrt(a.coerceIn(0.0, 1.0)))
    }

    fun classifyMode(speedMps: Double): String = when {
        speedMps < 0.7 -> "still"
        speedMps < 2.6 -> "walk"
        speedMps < 8.5 -> "bike"
        else -> "drive"
    }

    fun matchSavedPlace(lat: Double, lon: Double, places: List<SavedPlace>): SavedPlace? {
        var best: SavedPlace? = null
        var bestDist = Double.MAX_VALUE
        for (p in places) {
            val d = haversineMeters(lat, lon, p.lat, p.lon)
            if (d <= p.radiusMeters && d < bestDist) {
                best = p
                bestDist = d
            }
        }
        return best
    }

    /**
     * Filters obvious GPS spikes (jumps > 250 km/h) before computing distances or routes.
     */
    fun filterSpikes(points: List<LocationPoint>): List<LocationPoint> {
        if (points.size <= 2) return points
        val sorted = points.sortedBy { it.recordedAt }
        val kept = mutableListOf(sorted.first())
        for (i in 1 until sorted.size) {
            val prev = kept.last()
            val cur = sorted[i]
            val dtSec = max(1.0, (cur.recordedAt - prev.recordedAt) / 1000.0)
            val dist = haversineMeters(prev.lat, prev.lon, cur.lat, cur.lon)
            val speedMps = dist / dtSec
            if (speedMps <= 120.0 || dtSec > 3600.0) {
                kept.add(cur)
            }
        }
        return kept
    }

    fun totalDistanceMeters(points: List<LocationPoint>): Double {
        val clean = filterSpikes(points)
        var total = 0.0
        for (i in 1 until clean.size) {
            val d = haversineMeters(clean[i - 1].lat, clean[i - 1].lon, clean[i].lat, clean[i].lon)
            val dt = clean[i].recordedAt - clean[i - 1].recordedAt
            if (d < 200_000.0 && dt < 6 * 3_600_000L) {
                total += d
            }
        }
        return total
    }

    fun buildSegments(
        points: List<LocationPoint>,
        places: List<SavedPlace>,
        clusterRadiusMeters: Double = 90.0,
        minStayMs: Long = 5 * 60_000L
    ): List<TimelineSegment> {
        val pts = filterSpikes(points)
        if (pts.isEmpty()) return emptyList()

        val segs = mutableListOf<TimelineSegment>()
        var cluster = mutableListOf(pts[0])
        var move = mutableListOf<LocationPoint>()
        var lastVisitAnchor: LocationPoint? = null

        fun flushCluster() {
            if (cluster.isEmpty()) return
            val avgLat = cluster.map { it.lat }.average()
            val avgLon = cluster.map { it.lon }.average()
            val matched = matchSavedPlace(avgLat, avgLon, places)
            segs.add(
                VisitSegment(
                    startTs = cluster.first().recordedAt,
                    endTs = cluster.last().recordedAt,
                    centerLat = avgLat,
                    centerLon = avgLon,
                    placeName = matched?.name ?: "Stopped Location",
                    category = matched?.category ?: "custom",
                    matchedPlaceId = matched?.id,
                    pointCount = cluster.size
                )
            )
            lastVisitAnchor = cluster.last()
            cluster = mutableListOf()
        }

        fun flushMove(upcomingAnchor: LocationPoint?) {
            val chain = mutableListOf<LocationPoint>()
            val firstNext = move.firstOrNull() ?: upcomingAnchor
            val prevAnchor = lastVisitAnchor
            if (prevAnchor != null && firstNext != null && (firstNext.recordedAt - prevAnchor.recordedAt) < 6 * 3_600_000L) {
                chain.add(prevAnchor)
            }
            chain.addAll(move)
            if (upcomingAnchor != null && chain.isNotEmpty() && (upcomingAnchor.recordedAt - chain.last().recordedAt) < 6 * 3_600_000L) {
                chain.add(upcomingAnchor)
            }
            if (chain.size < 2) {
                move = mutableListOf()
                return
            }
            val dist = totalDistanceMeters(chain)
            val durSec = max(1.0, (chain.last().recordedAt - chain.first().recordedAt) / 1000.0)
            if (dist >= 120.0) {
                segs.add(
                    MoveSegment(
                        startTs = chain.first().recordedAt,
                        endTs = chain.last().recordedAt,
                        centerLat = chain.first().lat,
                        centerLon = chain.first().lon,
                        distanceMeters = dist,
                        mode = classifyMode(dist / durSec)
                    )
                )
            }
            move = mutableListOf()
        }

        for (i in 1 until pts.size) {
            val p = pts[i]
            val d = haversineMeters(cluster[0].lat, cluster[0].lon, p.lat, p.lon)
            val dt = p.recordedAt - cluster.last().recordedAt
            if (d <= clusterRadiusMeters && dt <= 3 * 3_600_000L) {
                cluster.add(p)
            } else {
                val stayDur = cluster.last().recordedAt - cluster.first().recordedAt
                if (cluster.size >= 2 && stayDur >= minStayMs) {
                    flushMove(cluster.first())
                    flushCluster()
                } else {
                    move.addAll(cluster)
                    cluster = mutableListOf()
                }
                cluster.add(p)
            }
        }

        val tailDur = cluster.last().recordedAt - cluster.first().recordedAt
        if (cluster.size >= 2 && tailDur >= minStayMs) {
            flushMove(cluster.first())
            flushCluster()
        } else {
            move.addAll(cluster)
            flushMove(null)
        }
        return segs
    }

    fun computeWrappedStats(
        year: Int,
        points: List<LocationPoint>,
        places: List<SavedPlace>
    ): WrappedStats {
        val clean = filterSpikes(points.filter { it.dayBucket.startsWith("$year-") })
        val activeDays = mutableSetOf<String>()
        val dayMeters = mutableMapOf<String, Double>()
        val monthlyMeters = DoubleArray(12)
        val home = places.firstOrNull { it.category == "home" }

        var totalMeters = 0.0
        var farthestMeters = 0.0
        var walkM = 0.0
        var bikeM = 0.0
        var driveM = 0.0

        for (i in clean.indices) {
            val p = clean[i]
            activeDays.add(p.dayBucket)
            if (home != null) {
                val fh = haversineMeters(home.lat, home.lon, p.lat, p.lon)
                if (fh > farthestMeters) farthestMeters = fh
            }
            if (i > 0) {
                val prev = clean[i - 1]
                val d = haversineMeters(prev.lat, prev.lon, p.lat, p.lon)
                val dtSec = max(1.0, (p.recordedAt - prev.recordedAt) / 1000.0)
                if (d < 200_000.0 && dtSec < 6 * 3600.0) {
                    totalMeters += d
                    dayMeters[p.dayBucket] = (dayMeters[p.dayBucket] ?: 0.0) + d
                    val monthIdx = if (p.dayBucket.length >= 7) {
                        (p.dayBucket.substring(5, 7).toIntOrNull() ?: 1).coerceIn(1, 12) - 1
                    } else 0
                    monthlyMeters[monthIdx] += d
                    when (classifyMode(d / dtSec)) {
                        "walk" -> walkM += d
                        "bike" -> bikeM += d
                        "drive" -> driveM += d
                    }
                }
            }
        }

        val bestDayEntry = dayMeters.maxByOrNull { it.value }
        val visits = buildSegments(clean, places).filterIsInstance<VisitSegment>()
        val grouped = visits.groupBy { it.placeName }.map { (name, list) ->
            val mins = list.sumOf { max(1L, (it.endTs - it.startTs) / 60_000L) }
            PlaceVisitStat(name, list.first().category, list.size, mins)
        }.sortedByDescending { it.visits }.take(6)

        return WrappedStats(
            year = year,
            totalDistanceKm = totalMeters / 1000.0,
            activeDays = activeDays.size,
            totalVisits = visits.size,
            longestDayKm = (bestDayEntry?.value ?: 0.0) / 1000.0,
            longestDay = bestDayEntry?.key.orEmpty(),
            farthestFromHomeKm = home?.let { farthestMeters / 1000.0 },
            walkKm = walkM / 1000.0,
            bikeKm = bikeM / 1000.0,
            driveKm = driveM / 1000.0,
            monthlyKm = monthlyMeters.map { it / 1000.0 },
            topPlaces = grouped
        )
    }
}
