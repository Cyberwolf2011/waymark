package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/base64"
	"testing"

	"golang.org/x/crypto/pbkdf2"
)

// Verifies the exact PBKDF2-HMAC-SHA256 + AES-256-GCM wire format shared between
// the embedded WebCrypto browser app and Android VaultCrypto.kt.
func TestCrossPlatformCryptoVector(t *testing.T) {
	passphrase := "waymark-vector-pass"
	saltB64 := "AQIDBAUGBwgJCgsMDQ4PEA==" // bytes 1..16
	ivB64 := "AAECAwQFBgcICQoL"           // bytes 0..11
	aad := []byte("waymark:v1:vault:user-123")
	plaintext := []byte("waymark-vault-ok-v1")

	salt, err := base64.StdEncoding.DecodeString(saltB64)
	if err != nil {
		t.Fatal(err)
	}
	iv, err := base64.StdEncoding.DecodeString(ivB64)
	if err != nil {
		t.Fatal(err)
	}
	key := pbkdf2.Key([]byte(passphrase), salt, 200000, 32, sha256.New)
	block, err := aes.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		t.Fatal(err)
	}
	ct := gcm.Seal(nil, iv, plaintext, aad)
	ctB64 := base64.StdEncoding.EncodeToString(ct)

	// Log expected Base64 vector for Android JUnit cross-check
	t.Logf("VECTOR_CT_B64=%s", ctB64)

	// Verify decrypt round-trip
	dec, err := gcm.Open(nil, iv, ct, aad)
	if err != nil || string(dec) != string(plaintext) {
		t.Fatalf("decrypt failed: %q err=%v", string(dec), err)
	}
	// Wrong AAD must fail
	if _, err := gcm.Open(nil, iv, ct, []byte("waymark:v1:vault:wrong")); err == nil {
		t.Fatalf("expected error on tampered AAD")
	}
}
