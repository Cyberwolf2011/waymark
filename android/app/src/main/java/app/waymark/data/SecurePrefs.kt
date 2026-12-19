package app.waymark.data

import android.content.Context
import android.content.pm.PackageManager
import android.os.Build
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.security.keystore.StrongBoxUnavailableException
import app.waymark.crypto.VaultCrypto
import org.json.JSONObject
import java.security.KeyStore
import java.util.Base64
import java.util.UUID
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec

/**
 * Hardware-backed Android KeyStore wrapper (prefers Titan M2 StrongBox on Pixel,
 * with automatic TEE fallback). Protects the JWT session token and the derived
 * 32-byte E2EE Vault Key so background tracking works without storing the passphrase.
 */
class SecurePrefs(context: Context) {
    private val appContext = context.applicationContext
    private val prefs = appContext.getSharedPreferences("waymark_secure_prefs", Context.MODE_PRIVATE)
    private val b64Enc = Base64.getEncoder()
    private val b64Dec = Base64.getDecoder()

    @Volatile
    private var cachedVaultKey: ByteArray? = null

    @Volatile
    var isStrongBoxBacked: Boolean = prefs.getBoolean(KEY_STRONGBOX_USED, false)
        private set

    companion object {
        private const val KEYSTORE_ALIAS = "waymark_master_aes_v1"
        private const val KEY_SERVER_URL = "server_url"
        private const val KEY_TOKEN_ENC = "token_enc"
        private const val KEY_USER_JSON = "user_json"
        private const val KEY_VAULT_KEY_ENC = "vault_key_enc"
        private const val KEY_DEVICE_ID = "device_id"
        private const val KEY_TRACKING_ENABLED = "tracking_enabled"
        private const val KEY_POWER_PROFILE = "power_profile"
        private const val KEY_WIFI_ONLY_SYNC = "wifi_only_sync"
        private const val KEY_MAX_ACCURACY_M = "max_accuracy_m"
        private const val KEY_OLED_BLACK = "oled_black"
        private const val KEY_DYNAMIC_COLOR = "dynamic_color"
        private const val KEY_SCREEN_SECURITY = "screen_security"
        private const val KEY_LAST_SYNC_MS = "last_sync_ms"
        private const val KEY_STRONGBOX_USED = "strongbox_used"
    }

    @Synchronized
    private fun getOrCreateMasterKey(): SecretKey {
        val ks = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
        (ks.getKey(KEYSTORE_ALIAS, null) as? SecretKey)?.let {
            isStrongBoxBacked = prefs.getBoolean(KEY_STRONGBOX_USED, false)
            return it
        }

        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P &&
            appContext.packageManager.hasSystemFeature(PackageManager.FEATURE_STRONGBOX_KEYSTORE)
        ) {
            try {
                val gen = KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, "AndroidKeyStore")
                val spec = KeyGenParameterSpec.Builder(
                    KEYSTORE_ALIAS,
                    KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT
                )
                    .setBlockModes(KeyProperties.BLOCK_MODE_GCM)
                    .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE)
                    .setKeySize(256)
                    .setIsStrongBoxBacked(true)
                    .build()
                gen.init(spec)
                val key = gen.generateKey()
                isStrongBoxBacked = true
                prefs.edit().putBoolean(KEY_STRONGBOX_USED, true).apply()
                return key
            } catch (_: StrongBoxUnavailableException) {
            } catch (_: Exception) {
            }
        }

        val gen = KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, "AndroidKeyStore")
        val spec = KeyGenParameterSpec.Builder(
            KEYSTORE_ALIAS,
            KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT
        )
            .setBlockModes(KeyProperties.BLOCK_MODE_GCM)
            .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE)
            .setKeySize(256)
            .build()
        gen.init(spec)
        isStrongBoxBacked = false
        prefs.edit().putBoolean(KEY_STRONGBOX_USED, false).apply()
        return gen.generateKey()
    }

    fun encryptSecret(plain: String): String {
        val cipher = Cipher.getInstance("AES/GCM/NoPadding")
        cipher.init(Cipher.ENCRYPT_MODE, getOrCreateMasterKey())
        val iv = cipher.iv
        val ct = cipher.doFinal(plain.toByteArray(Charsets.UTF_8))
        val out = ByteArray(1 + iv.size + ct.size)
        out[0] = iv.size.toByte()
        System.arraycopy(iv, 0, out, 1, iv.size)
        System.arraycopy(ct, 0, out, 1 + iv.size, ct.size)
        return b64Enc.encodeToString(out)
    }

    fun decryptSecret(encoded: String?): String? {
        if (encoded.isNullOrBlank()) return null
        return try {
            val combined = b64Dec.decode(encoded)
            if (combined.size < 2) return null
            val ivLen = combined[0].toInt() and 0xFF
            if (ivLen == 0 || 1 + ivLen >= combined.size) return null
            val iv = combined.copyOfRange(1, 1 + ivLen)
            val ct = combined.copyOfRange(1 + ivLen, combined.size)
            val cipher = Cipher.getInstance("AES/GCM/NoPadding")
            cipher.init(Cipher.DECRYPT_MODE, getOrCreateMasterKey(), GCMParameterSpec(128, iv))
            String(cipher.doFinal(ct), Charsets.UTF_8)
        } catch (_: Exception) {
            null
        }
    }

    fun deviceId(): String {
        val existing = prefs.getString(KEY_DEVICE_ID, null)
        if (!existing.isNullOrBlank()) return existing
        val created = "android-" + UUID.randomUUID().toString().take(8)
        prefs.edit().putString(KEY_DEVICE_ID, created).apply()
        return created
    }

    fun saveSession(session: SessionInfo) {
        prefs.edit()
            .putString(KEY_SERVER_URL, session.serverUrl)
            .putString(KEY_TOKEN_ENC, encryptSecret(session.token))
            .putString(KEY_USER_JSON, session.user.toJson().toString())
            .apply()
    }

    fun loadSession(): SessionInfo? {
        val url = prefs.getString(KEY_SERVER_URL, null) ?: return null
        val token = decryptSecret(prefs.getString(KEY_TOKEN_ENC, null)) ?: return null
        val userJson = prefs.getString(KEY_USER_JSON, null) ?: return null
        return try {
            SessionInfo(url, token, UserInfo.fromJson(JSONObject(userJson)))
        } catch (_: Exception) {
            null
        }
    }

    fun lastServerUrl(): String = prefs.getString(KEY_SERVER_URL, "") ?: ""

    @Synchronized
    fun saveVaultKey(keyBytes: ByteArray) {
        cachedVaultKey?.fill(0)
        cachedVaultKey = keyBytes.copyOf()
        prefs.edit().putString(KEY_VAULT_KEY_ENC, encryptSecret(VaultCrypto.encodeBytes(keyBytes))).apply()
    }

    @Synchronized
    fun loadVaultKey(): ByteArray? {
        cachedVaultKey?.let { return it.copyOf() }
        val dec = decryptSecret(prefs.getString(KEY_VAULT_KEY_ENC, null)) ?: return null
        return try {
            val bytes = VaultCrypto.decodeBytes(dec)
            cachedVaultKey = bytes.copyOf()
            bytes
        } catch (_: Exception) {
            null
        }
    }

    @Synchronized
    fun clearSessionAndVault() {
        cachedVaultKey?.fill(0)
        cachedVaultKey = null
        prefs.edit()
            .remove(KEY_TOKEN_ENC)
            .remove(KEY_USER_JSON)
            .remove(KEY_VAULT_KEY_ENC)
            .remove(KEY_LAST_SYNC_MS)
            .apply()
    }

    var trackingEnabled: Boolean
        get() = prefs.getBoolean(KEY_TRACKING_ENABLED, false)
        set(value) = prefs.edit().putBoolean(KEY_TRACKING_ENABLED, value).apply()

    var powerProfile: PowerProfile
        get() = PowerProfile.fromId(prefs.getString(KEY_POWER_PROFILE, PowerProfile.PIXEL_ECO.id))
        set(value) = prefs.edit().putString(KEY_POWER_PROFILE, value.id).apply()

    var wifiOnlySync: Boolean
        get() = prefs.getBoolean(KEY_WIFI_ONLY_SYNC, false)
        set(value) = prefs.edit().putBoolean(KEY_WIFI_ONLY_SYNC, value).apply()

    var maxAccuracyMeters: Int
        get() = prefs.getInt(KEY_MAX_ACCURACY_M, 150)
        set(value) = prefs.edit().putInt(KEY_MAX_ACCURACY_M, value).apply()

    var oledBlackEnabled: Boolean
        get() = prefs.getBoolean(KEY_OLED_BLACK, true)
        set(value) = prefs.edit().putBoolean(KEY_OLED_BLACK, value).apply()

    var dynamicColorEnabled: Boolean
        get() = prefs.getBoolean(KEY_DYNAMIC_COLOR, true)
        set(value) = prefs.edit().putBoolean(KEY_DYNAMIC_COLOR, value).apply()

    var screenSecurityEnabled: Boolean
        get() = prefs.getBoolean(KEY_SCREEN_SECURITY, false)
        set(value) = prefs.edit().putBoolean(KEY_SCREEN_SECURITY, value).apply()

    var lastSyncAtMs: Long
        get() = prefs.getLong(KEY_LAST_SYNC_MS, 0L)
        set(value) = prefs.edit().putLong(KEY_LAST_SYNC_MS, value).apply()
}
