package app.waymark.crypto

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Test

class VaultCryptoTest {

    @Test
    fun matchesGoAndWebCryptoTestVectorByteForByte() {
        val passphrase = "waymark-vector-pass"
        val salt = VaultCrypto.decodeBytes("AQIDBAUGBwgJCgsMDQ4PEA==")
        val iv = VaultCrypto.decodeBytes("AAECAwQFBgcICQoL")
        val key = VaultCrypto.deriveKey(passphrase, salt, 200_000)

        val env = VaultCrypto.encryptWithIv(key, "vault:user-123", "waymark-vault-ok-v1", iv)
        assertEquals("s7TaHov0xFiW4cJzJ1DRJL0gHJIXO9IgKVA6NboCRFv2hs8=", env.ciphertextB64)

        val dec = VaultCrypto.decrypt(key, "vault:user-123", env.ciphertextB64, env.nonceB64)
        assertEquals("waymark-vault-ok-v1", dec)
    }

    @Test
    fun vaultCreateVerifyAndPointRoundTrip() {
        val init = VaultCrypto.createVault("u-42", "correct-horse-battery")
        assertTrue(VaultCrypto.verifyVaultKey(init.keyBytes, "u-42", init.checkCtB64, init.checkIvB64))

        val wrongKey = VaultCrypto.deriveKey("wrong-passphrase", VaultCrypto.decodeBytes(init.saltB64), init.iterations)
        assertFalse(VaultCrypto.verifyVaultKey(wrongKey, "u-42", init.checkCtB64, init.checkIvB64))

        val payload = """{"lat":52.52,"lon":13.405,"act":"walk"}"""
        val enc = VaultCrypto.encryptPointJson(init.keyBytes, "u-42", "2025-12-19", payload)
        val dec = VaultCrypto.decryptPointJson(init.keyBytes, "u-42", "2025-12-19", enc.ciphertextB64, enc.nonceB64)
        assertEquals(52.52, dec.getDouble("lat"), 1e-6)
        assertEquals("walk", dec.getString("act"))

        // Tampered day bucket AAD must fail GCM auth
        try {
            VaultCrypto.decryptPointJson(init.keyBytes, "u-42", "2025-12-20", enc.ciphertextB64, enc.nonceB64)
            fail("Expected GCM authentication failure for wrong day bucket AAD")
        } catch (_: Exception) {
        }

        val generated = VaultCrypto.generateRecoveryPassphrase()
        assertTrue(generated.startsWith("WMK-"))
        assertTrue(generated.length >= 24)
    }
}
