package app.waymark.engine

import app.waymark.data.LocationPoint
import java.text.SimpleDateFormat
import java.util.Date
import java.util.Locale
import java.util.TimeZone

object GpxExporter {
    fun export(points: List<LocationPoint>, trackName: String = "Waymark Timeline"): String {
        val iso = SimpleDateFormat("yyyy-MM-dd'T'HH:mm:ss'Z'", Locale.US).apply {
            timeZone = TimeZone.getTimeZone("UTC")
        }
        val safeName = trackName
            .replace("&", "&amp;")
            .replace("<", "&lt;")
            .replace(">", "&gt;")
            .replace("\"", "&quot;")
            .replace("'", "&apos;")

        val clean = TimelineAnalyzer.filterSpikes(points)
        return buildString {
            appendLine("""<?xml version="1.0" encoding="UTF-8"?>""")
            appendLine("""<gpx version="1.1" creator="Waymark" xmlns="http://www.topografix.com/GPX/1/1">""")
            appendLine("  <trk>")
            appendLine("    <name>$safeName</name>")
            appendLine("    <trkseg>")
            for (i in clean.indices) {
                val p = clean[i]
                if (i > 0) {
                    val prev = clean[i - 1]
                    val dist = TimelineAnalyzer.haversineMeters(prev.lat, prev.lon, p.lat, p.lon)
                    val dt = p.recordedAt - prev.recordedAt
                    if (dist > 200_000.0 || dt > 6 * 3_600_000L) {
                        appendLine("    </trkseg>")
                        appendLine("    <trkseg>")
                    }
                }
                appendLine(
                    String.format(
                        Locale.US,
                        """      <trkpt lat="%.6f" lon="%.6f"><ele>%.1f</ele><time>%s</time></trkpt>""",
                        p.lat, p.lon, p.alt, iso.format(Date(p.recordedAt))
                    )
                )
            }
            appendLine("    </trkseg>")
            appendLine("  </trk>")
            appendLine("</gpx>")
        }
    }
}
