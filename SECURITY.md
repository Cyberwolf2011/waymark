# Security & Zero-Knowledge Architecture

## Cryptographic Specification

All location coordinates, place names/geofences, and trip metadata are encrypted strictly on the client before transmission. Both the Android client (`VaultCrypto.kt`) and the embedded Browser Web App (`crypto.subtle`) use the exact same wire format:

| Component | Primitive | Details |
| --- | --- | --- |
| **Key Derivation** | PBKDF2-HMAC-SHA256 | 200,000 iterations, 16-byte random salt, 256-bit AES key. |
| **Vault Verifier** | AES-256-GCM | Encrypts constant `"waymark-vault-ok-v1"` with AAD `"waymark:v1:vault:<userId>"`. Only `{salt, check_ct, check_iv, iterations}` is stored on the server. |
| **Location Points** | AES-256-GCM | 12-byte random IV, 128-bit auth tag, AAD `"waymark:v1:point:<userId>:<YYYY-MM-DD>"`. |
| **Saved Places** | AES-256-GCM | AAD `"waymark:v1:place:<userId>"`. |
| **Named Trips** | AES-256-GCM | AAD `"waymark:v1:trip:<userId>"`. |
| **Android Key At-Rest** | Android KeyStore AES-256-GCM | Uses Titan M2 StrongBox when available, with automatic TEE fallback. Cloud backup & D2D transfer disabled via `data_extraction_rules.xml`. |
| **Auth / Web Sessions** | `bcrypt` (cost 11) + HS256 JWT / `HttpOnly` `SameSite=Strict` cookie | Requires `X-Waymark-CSRF: 1` header for cookie mutations; strict CSP header enforced. |

## Threat Model & Limitations

- **Zero Plaintext Coordinates on Server:** An attacker compromising `waymark.db` cannot read latitude, longitude, altitude, speed, place names, or trip titles.
- **Metadata Visible to Server:** The server still observes `user_id`, `day_bucket` (`YYYY-MM-DD`), `recorded_at` timestamps, and `device_id` to enable fast range queries and deduplication.
- **Lost Vault Passphrase:** Because Waymark is zero-knowledge, a forgotten Vault Passphrase cannot be recovered by the server admin. Always back up your passphrase in a password manager.
- **External Map Tiles:** When using Carto Dark, OpenStreetMap, or OpenTopoMap in the web dashboard, your browser requests map tiles directly from those providers. Switch the tile selector to **Offline Grid** for zero external requests.

## Reporting Vulnerabilities

Please use GitHub's **Private Vulnerability Reporting** instead of opening a public issue.
