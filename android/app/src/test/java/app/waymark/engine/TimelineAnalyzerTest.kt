package app.waymark.engine

import app.waymark.data.LocationPoint
import app.waymark.data.SavedPlace
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertTrue
import org.junit.Test

class TimelineAnalyzerTest {

    @Test
    fun haversineDistanceIsAccurate() {
        // Berlin Brandenburg Gate -> Cologne Cathedral (~477 km)
        val meters = TimelineAnalyzer.haversineMeters(52.5163, 13.3777, 50.9413, 6.9583)
        val km = meters / 1000.0
        assertTrue("Expected ~477 km, got $km", km in 470.0..485.0)
    }

    @Test
    fun clustersVisitsMatchesPlacesAndComputesWrappedStats() {
        val home = SavedPlace("p1", "Home", "home", 52.5200, 13.4050, radiusMeters = 150)
        val base = 1750000000000L
        val pts = listOf(
            // Dwell at Home for 20 min
            LocationPoint("1", "2025-06-15", base, 52.5200, 13.4050),
            LocationPoint("2", "2025-06-15", base + 10 * 60_000L, 52.5201, 13.4051),
            LocationPoint("3", "2025-06-15", base + 20 * 60_000L, 52.5200, 13.4049),
            // Move ~2 km
            LocationPoint("4", "2025-06-15", base + 30 * 60_000L, 52.5380, 13.4050),
            // Dwell at unknown cafe for 15 min
            LocationPoint("5", "2025-06-15", base + 45 * 60_000L, 52.5381, 13.4051)
        )

        val segs = TimelineAnalyzer.buildSegments(pts, listOf(home))
        val visits = segs.filterIsInstance<TimelineAnalyzer.VisitSegment>()
        val moves = segs.filterIsInstance<TimelineAnalyzer.MoveSegment>()
        assertEquals(2, visits.size)
        assertEquals(1, moves.size)
        assertTrue("Expected ~2 km move bridged between visits, got ${moves[0].distanceMeters}", moves[0].distanceMeters > 1800.0)
        assertEquals("Home", visits[0].placeName)
        assertEquals("Stopped Location", visits[1].placeName)

        val wrapped = TimelineAnalyzer.computeWrappedStats(2025, pts, listOf(home))
        assertEquals(1, wrapped.activeDays)
        assertEquals(2, wrapped.totalVisits)
        assertTrue(wrapped.totalDistanceKm > 1.8)
        assertNotNull(wrapped.farthestFromHomeKm)
        assertTrue(wrapped.monthlyKm[5] > 1.8) // June = index 5

        val gpx = GpxExporter.export(pts, "Test Track \"Berlin\"")
        assertTrue(gpx.contains("<gpx version=\"1.1\""))
        assertTrue(gpx.contains("&quot;Berlin&quot;"))
        assertTrue(gpx.contains("<trkpt lat=\"52.520000\" lon=\"13.405000\">"))
        assertTrue(gpx.contains("</gpx>"))
    }

    @Test
    fun filtersGpsSpikesAndSplitsMultiHourGpxSegments() {
        val base = 1750000000000L
        val pts = listOf(
            LocationPoint("1", "2025-06-15", base, 52.5200, 13.4050),
            // Bogus 500 km GPS spike 10 seconds later -> must be dropped
            LocationPoint("spike", "2025-06-15", base + 10_000L, 48.1351, 11.5820),
            LocationPoint("2", "2025-06-15", base + 60_000L, 52.5210, 13.4050),
            // Next point 8 hours later in another city -> must NOT add to distance & must split <trkseg>
            LocationPoint("3", "2025-06-15", base + 8 * 3_600_000L, 53.5511, 9.9937)
        )

        val clean = TimelineAnalyzer.filterSpikes(pts)
        assertEquals(3, clean.size)
        assertTrue(clean.none { it.clientUid == "spike" })

        val totalM = TimelineAnalyzer.totalDistanceMeters(pts)
        assertTrue("Expected ~111m without spike or 8h jump, got $totalM", totalM in 80.0..200.0)

        val gpx = GpxExporter.export(pts, "Split Track")
        assertTrue(gpx.contains("</trkseg>"))
        val segCount = gpx.split("<trkseg>").size - 1
        assertEquals(2, segCount)
    }
}
