package app.waymark.data

import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import org.json.JSONArray
import org.json.JSONObject
import java.io.IOException
import java.net.URLEncoder
import java.util.concurrent.TimeUnit

class ApiException(val statusCode: Int, message: String) : IOException(message)

class ApiClient {
    val http: OkHttpClient = OkHttpClient.Builder()
        .connectTimeout(15, TimeUnit.SECONDS)
        .readTimeout(30, TimeUnit.SECONDS)
        .writeTimeout(30, TimeUnit.SECONDS)
        .build()

    private val jsonMedia = "application/json; charset=utf-8".toMediaType()

    companion object {
        fun normalizeBaseUrl(raw: String): String {
            val trimmed = raw.trim().trimEnd('/')
            return when {
                trimmed.startsWith("https://", ignoreCase = true) -> "https://" + trimmed.substring(8)
                trimmed.startsWith("http://", ignoreCase = true) -> "http://" + trimmed.substring(7)
                else -> "https://$trimmed"
            }
        }
    }

    data class EncryptedPointDto(
        val id: Long,
        val clientUid: String,
        val deviceId: String,
        val recordedAt: Long,
        val dayBucket: String,
        val ciphertext: String,
        val nonce: String
    )

    data class PointsPage(
        val points: List<EncryptedPointDto>,
        val hasMore: Boolean
    )

    data class EncryptedPlaceDto(
        val id: String,
        val ciphertext: String,
        val nonce: String
    )

    data class EncryptedTripDto(
        val id: String,
        val startDay: String,
        val endDay: String,
        val ciphertext: String,
        val nonce: String
    )

    private fun executeJson(req: Request): JSONObject {
        http.newCall(req).execute().use { resp ->
            val raw = resp.body?.string().orEmpty()
            val obj = try {
                if (raw.isNotBlank()) JSONObject(raw) else JSONObject()
            } catch (_: Exception) {
                JSONObject()
            }
            if (!resp.isSuccessful) {
                throw ApiException(resp.code, obj.optString("error", "Server error (${resp.code})"))
            }
            return obj
        }
    }

    private fun urlEncode(segment: String): String =
        URLEncoder.encode(segment, "UTF-8").replace("+", "%20")

    private fun validatedBaseUrl(raw: String): String {
        val base = normalizeBaseUrl(raw)
        if (base == "https://" || base == "http://" || base.contains(" ")) {
            throw IllegalArgumentException("Please enter a valid server URL (e.g. https://waymark.example.com).")
        }
        return base
    }

    private fun authed(baseUrl: String, path: String, token: String): Request.Builder =
        Request.Builder()
            .url(validatedBaseUrl(baseUrl) + path)
            .header("Authorization", "Bearer $token")

    fun checkHealth(baseUrl: String): String {
        val req = Request.Builder().url(validatedBaseUrl(baseUrl) + "/healthz").get().build()
        return executeJson(req).optString("version", "ok")
    }

    fun register(
        baseUrl: String,
        username: String,
        displayName: String,
        password: String,
        inviteCode: String
    ): Pair<String, UserInfo> {
        val body = JSONObject().apply {
            put("username", username)
            put("display_name", displayName)
            put("password", password)
            put("invite_code", inviteCode)
        }.toString().toRequestBody(jsonMedia)
        val req = Request.Builder().url(validatedBaseUrl(baseUrl) + "/api/auth/register").post(body).build()
        val res = executeJson(req)
        return res.getString("token") to UserInfo.fromJson(res.getJSONObject("user"))
    }

    fun login(baseUrl: String, username: String, password: String): Pair<String, UserInfo> {
        val body = JSONObject().apply {
            put("username", username)
            put("password", password)
        }.toString().toRequestBody(jsonMedia)
        val req = Request.Builder().url(validatedBaseUrl(baseUrl) + "/api/auth/login").post(body).build()
        val res = executeJson(req)
        return res.getString("token") to UserInfo.fromJson(res.getJSONObject("user"))
    }

    fun getVault(baseUrl: String, token: String): VaultMeta? {
        val res = executeJson(authed(baseUrl, "/api/me/vault", token).get().build())
        if (!res.optBoolean("initialized", false)) return null
        val v = res.getJSONObject("vault")
        return VaultMeta(
            salt = v.getString("salt"),
            checkCt = v.getString("check_ct"),
            checkIv = v.getString("check_iv"),
            iterations = v.optInt("iterations", 200_000)
        )
    }

    fun setVault(baseUrl: String, token: String, vault: VaultMeta) {
        val body = JSONObject().apply {
            put("salt", vault.salt)
            put("check_ct", vault.checkCt)
            put("check_iv", vault.checkIv)
            put("iterations", vault.iterations)
        }.toString().toRequestBody(jsonMedia)
        executeJson(authed(baseUrl, "/api/me/vault", token).put(body).build())
    }

    fun uploadPointsBatch(
        baseUrl: String,
        token: String,
        rows: List<LocalDb.UnsyncedPointRow>
    ): Pair<Int, Int> {
        val arr = JSONArray()
        rows.forEach { r ->
            arr.put(
                JSONObject().apply {
                    put("client_uid", r.clientUid)
                    put("device_id", r.deviceId)
                    put("recorded_at", r.recordedAt)
                    put("day_bucket", r.dayBucket)
                    put("ciphertext", r.ciphertext)
                    put("nonce", r.nonce)
                }
            )
        }
        val body = JSONObject().put("points", arr).toString().toRequestBody(jsonMedia)
        val res = executeJson(authed(baseUrl, "/api/points/batch", token).post(body).build())
        return res.optInt("inserted", 0) to res.optInt("duplicates", 0)
    }

    fun listDays(baseUrl: String, token: String): List<DayCount> {
        val res = executeJson(authed(baseUrl, "/api/days", token).get().build())
        val arr = res.optJSONArray("days") ?: return emptyList()
        return List(arr.length()) { i ->
            val o = arr.getJSONObject(i)
            DayCount(o.getString("day"), o.getInt("count"))
        }
    }

    fun listPointsPage(
        baseUrl: String,
        token: String,
        fromDay: String,
        toDay: String,
        afterTs: Long = 0L,
        afterId: Long = 0L,
        limit: Int = 5000
    ): PointsPage {
        val sb = StringBuilder("/api/points?from=").append(urlEncode(fromDay))
            .append("&to=").append(urlEncode(toDay))
            .append("&limit=").append(limit)
        if (afterTs > 0L) {
            sb.append("&after_ts=").append(afterTs).append("&after_id=").append(afterId)
        }
        val req = authed(baseUrl, sb.toString(), token).get().build()
        val res = executeJson(req)
        val arr = res.optJSONArray("points") ?: return PointsPage(emptyList(), false)
        val list = List(arr.length()) { i ->
            val o = arr.getJSONObject(i)
            EncryptedPointDto(
                id = o.getLong("id"),
                clientUid = o.getString("client_uid"),
                deviceId = o.optString("device_id", ""),
                recordedAt = o.getLong("recorded_at"),
                dayBucket = o.getString("day_bucket"),
                ciphertext = o.getString("ciphertext"),
                nonce = o.getString("nonce")
            )
        }
        return PointsPage(points = list, hasMore = res.optBoolean("has_more", false))
    }

    fun deleteDay(baseUrl: String, token: String, day: String) {
        executeJson(authed(baseUrl, "/api/days/${urlEncode(day)}", token).delete().build())
    }

    fun listPlaces(baseUrl: String, token: String): List<EncryptedPlaceDto> {
        val res = executeJson(authed(baseUrl, "/api/places", token).get().build())
        val arr = res.optJSONArray("places") ?: return emptyList()
        return List(arr.length()) { i ->
            val o = arr.getJSONObject(i)
            EncryptedPlaceDto(o.getString("id"), o.getString("ciphertext"), o.getString("nonce"))
        }
    }

    fun createPlace(baseUrl: String, token: String, ciphertext: String, nonce: String): String {
        val body = JSONObject().put("ciphertext", ciphertext).put("nonce", nonce).toString().toRequestBody(jsonMedia)
        return executeJson(authed(baseUrl, "/api/places", token).post(body).build()).getJSONObject("place").getString("id")
    }

    fun deletePlace(baseUrl: String, token: String, id: String) {
        executeJson(authed(baseUrl, "/api/places/${urlEncode(id)}", token).delete().build())
    }

    fun listTrips(baseUrl: String, token: String): List<EncryptedTripDto> {
        val res = executeJson(authed(baseUrl, "/api/trips", token).get().build())
        val arr = res.optJSONArray("trips") ?: return emptyList()
        return List(arr.length()) { i ->
            val o = arr.getJSONObject(i)
            EncryptedTripDto(o.getString("id"), o.getString("start_day"), o.getString("end_day"), o.getString("ciphertext"), o.getString("nonce"))
        }
    }

    fun createTrip(baseUrl: String, token: String, startDay: String, endDay: String, ciphertext: String, nonce: String): String {
        val body = JSONObject().apply {
            put("start_day", startDay)
            put("end_day", endDay)
            put("ciphertext", ciphertext)
            put("nonce", nonce)
        }.toString().toRequestBody(jsonMedia)
        return executeJson(authed(baseUrl, "/api/trips", token).post(body).build()).getJSONObject("trip").getString("id")
    }

    fun deleteTrip(baseUrl: String, token: String, id: String) {
        executeJson(authed(baseUrl, "/api/trips/${urlEncode(id)}", token).delete().build())
    }

    fun listInvites(baseUrl: String, token: String): List<InviteInfo> {
        val res = executeJson(authed(baseUrl, "/api/invites", token).get().build())
        val arr = res.optJSONArray("invites") ?: return emptyList()
        return List(arr.length()) { InviteInfo.fromJson(arr.getJSONObject(it)) }
    }

    fun createInvite(baseUrl: String, token: String, maxUses: Int = 1): InviteInfo {
        val body = JSONObject().put("max_uses", maxUses).toString().toRequestBody(jsonMedia)
        return InviteInfo.fromJson(executeJson(authed(baseUrl, "/api/invites", token).post(body).build()).getJSONObject("invite"))
    }

    fun deleteInvite(baseUrl: String, token: String, code: String) {
        executeJson(authed(baseUrl, "/api/invites/${urlEncode(code)}", token).delete().build())
    }
}
