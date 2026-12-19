package app.waymark.data

import org.junit.Assert.assertEquals
import org.junit.Test

class ApiUrlTest {
    @Test
    fun normalizesServerUrls() {
        assertEquals("https://waymark.example.com", ApiClient.normalizeBaseUrl("waymark.example.com/"))
        assertEquals("https://waymark.example.com", ApiClient.normalizeBaseUrl("HTTPS://waymark.example.com///"))
        assertEquals("http://10.0.2.2:26841", ApiClient.normalizeBaseUrl("http://10.0.2.2:26841/"))
    }
}
