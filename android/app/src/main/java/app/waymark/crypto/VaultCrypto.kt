package app.waymark.crypto

import org.json.JSONObject
import java.security.MessageDigest
import java.security.SecureRandom
import java.util.Base64
import javax.crypto.Cipher
import javax.crypto.SecretKeyFactory
import javax.crypto.spec.GCMParameterSpec
import javax.crypto.spec.PBEKeySpec
import javax.crypto.spec.SecretKeySpec

/**
 * Zero-knowledge E2EE primitives matching the embedded Browser WebCrypto implementation
 * byte-for-byte:
 *  - KDF: PBKDF2-HMAC-SHA256, 200,000 iterations, 256-bit key
 *  - Cipher: AES-256-GCM, 12-byte random IV, 128-bit authentication tag
 *  - AAD: UTF-8("waymark:v1:" + context)
 */
object VaultCrypto {
    const val DEFAULT_ITERATIONS = 200_000
    const val VAULT_CHECK_PLAIN = "waymark-vault-ok-v1"
    private const val GCM_NONCE_LEN = 12
    private const val GCM_TAG_BITS = 128
    private const val SALT_LEN = 16

    private val rng = SecureRandom()
    private val b64Enc = Base64.getEncoder()
    private val b64Dec = Base64.getDecoder()

    data class EncryptedEnvelope(
        val ciphertextB64: String,
        val nonceB64: String
    )

    data class VaultInitData(
        val saltB64: String,
        val checkCtB64: String,
        val checkIvB64: String,
        val iterations: Int,
        val keyBytes: ByteArray
    )

    fun generateSalt(): ByteArray = ByteArray(SALT_LEN).also { rng.nextBytes(it) }

    fun encodeBytes(bytes: ByteArray): String = b64Enc.encodeToString(bytes)
    fun decodeBytes(b64: String): ByteArray = b64Dec.decode(b64.trim())

    fun generateRecoveryPassphrase(): String {
        val alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
        val groups = List(4) {
            val buf = ByteArray(5).also { rng.nextBytes(it) }
            buildString {
                buf.forEach { b -> append(alphabet[(b.toInt() and 0xFF) % alphabet.length]) }
            }
        }
        return "WMK-" + groups.joinToString("-")
    }

    fun deriveKey(passphrase: String, salt: ByteArray, iterations: Int = DEFAULT_ITERATIONS): ByteArray {
        val spec = PBEKeySpec(passphrase.toCharArray(), salt, iterations, 256)
        return SecretKeyFactory.getInstance("PBKDF2WithHmacSHA256").generateSecret(spec).encoded
    }

    fun vaultFingerprint(keyBytes: ByteArray): String {
        val digest = MessageDigest.getInstance("SHA-256").digest(keyBytes)
        return digest.take(12).chunked(2).joinToString(" ") { pair ->
            pair.joinToString("") { b -> "%02X".format(b) }
        }
    }

    fun encrypt(keyBytes: ByteArray, context: String, plaintext: String): EncryptedEnvelope {
        val iv = ByteArray(GCM_NONCE_LEN).also { rng.nextBytes(it) }
        return encryptWithIv(keyBytes, context, plaintext, iv)
    }

    fun encryptWithIv(keyBytes: ByteArray, context: String, plaintext: String, iv: ByteArray): EncryptedEnvelope {
        require(keyBytes.size == 32) { "AES-256 key must be 32 bytes" }
        require(iv.size == GCM_NONCE_LEN) { "GCM nonce must be 12 bytes" }
        val cipher = Cipher.getInstance("AES/GCM/NoPadding")
        cipher.init(Cipher.ENCRYPT_MODE, SecretKeySpec(keyBytes, "AES"), GCMParameterSpec(GCM_TAG_BITS, iv))
        cipher.updateAAD("waymark:v1:$context".toByteArray(Charsets.UTF_8))
        val ct = cipher.doFinal(plaintext.toByteArray(Charsets.UTF_8))
        return EncryptedEnvelope(
            ciphertextB64 = b64Enc.encodeToString(ct),
            nonceB64 = b64Enc.encodeToString(iv)
        )
    }

    fun decrypt(keyBytes: ByteArray, context: String, ciphertextB64: String, nonceB64: String): String {
        require(keyBytes.size == 32) { "AES-256 key must be 32 bytes" }
        val cipher = Cipher.getInstance("AES/GCM/NoPadding")
        cipher.init(
            Cipher.DECRYPT_MODE,
            SecretKeySpec(keyBytes, "AES"),
            GCMParameterSpec(GCM_TAG_BITS, b64Dec.decode(nonceB64.trim()))
        )
        cipher.updateAAD("waymark:v1:$context".toByteArray(Charsets.UTF_8))
        val pt = cipher.doFinal(b64Dec.decode(ciphertextB64.trim()))
        return String(pt, Charsets.UTF_8)
    }

    fun createVault(userId: String, passphrase: String): VaultInitData {
        require(passphrase.length >= 8) { "Vault passphrase must be at least 8 characters" }
        val salt = generateSalt()
        val key = deriveKey(passphrase, salt, DEFAULT_ITERATIONS)
        val env = encrypt(key, "vault:$userId", VAULT_CHECK_PLAIN)
        return VaultInitData(
            saltB64 = b64Enc.encodeToString(salt),
            checkCtB64 = env.ciphertextB64,
            checkIvB64 = env.nonceB64,
            iterations = DEFAULT_ITERATIONS,
            keyBytes = key
        )
    }

    fun verifyVaultKey(keyBytes: ByteArray, userId: String, checkCtB64: String, checkIvB64: String): Boolean =
        try {
            decrypt(keyBytes, "vault:$userId", checkCtB64, checkIvB64) == VAULT_CHECK_PLAIN
        } catch (_: Exception) {
            false
        }

    fun encryptPointJson(
        keyBytes: ByteArray,
        userId: String,
        dayBucket: String,
        payloadJson: String
    ): EncryptedEnvelope = encrypt(keyBytes, "point:$userId:$dayBucket", payloadJson)

    fun decryptPointJson(
        keyBytes: ByteArray,
        userId: String,
        dayBucket: String,
        ciphertextB64: String,
        nonceB64: String
    ): JSONObject = JSONObject(decrypt(keyBytes, "point:$userId:$dayBucket", ciphertextB64, nonceB64))

    fun encryptPlaceJson(keyBytes: ByteArray, userId: String, payloadJson: String): EncryptedEnvelope =
        encrypt(keyBytes, "place:$userId", payloadJson)

    fun decryptPlaceJson(keyBytes: ByteArray, userId: String, ciphertextB64: String, nonceB64: String): JSONObject =
        JSONObject(decrypt(keyBytes, "place:$userId", ciphertextB64, nonceB64))

    fun encryptTripJson(keyBytes: ByteArray, userId: String, payloadJson: String): EncryptedEnvelope =
        encrypt(keyBytes, "trip:$userId", payloadJson)

    fun decryptTripJson(keyBytes: ByteArray, userId: String, ciphertextB64: String, nonceB64: String): JSONObject =
        JSONObject(decrypt(keyBytes, "trip:$userId", ciphertextB64, nonceB64))
}
