# Waymark

**Zero-knowledge, self-hosted Google Timeline replacement** built for **Android (optimized for Google Pixel & GrapheneOS, zero Google Play Services)** paired with a **~12 MB pure-Go `FROM scratch` Docker backend** and an embedded **Web Map, Travel Wrapped & Admin Dashboard**.

The server **never** sees your plaintext coordinates, saved place names, or trip titles. Everything is encrypted client-side with **PBKDF2-HMAC-SHA256 (200,000 iterations) + AES-256-GCM** before leaving your phone or browser.

---

## Highlights

- **Zero-Knowledge End-to-End Encryption:** Coordinates, Saved Places, and Named Trips are encrypted locally on Android (`VaultCrypto.kt`) and decrypted purely in browser RAM (`crypto.subtle`) — verified byte-for-byte via shared cross-platform test vectors.
- **Ultra-Low-Battery Recording (Zero Play Services):** Pure AOSP `LocationManager` paired with hardware **Significant Motion** (`Sensor.TYPE_SIGNIFICANT_MOTION`) puts GNSS completely to sleep when stationary. Includes `Pixel Eco`, `Balanced Travel`, and `Passive / Zero-GPS` profiles.
- **Interactive Zero-CDN Web Map (`/`):** Slippy canvas Web Mercator map supporting Carto Dark, OpenStreetMap, OpenTopoMap, or **100% Offline Vector Grid**, route speed coloring (Walk / Bike / Drive), Heatmap overlay, and **Timeline Playback Scrubber**.
- **Travel Wrapped ("Year in Review"):** Computed strictly client-side — total distance (km), active days, total stops, longest day, farthest distance from Home, transport breakdown bars, top visited places leaderboard, and a 12-month distance bar chart.
- **Encrypted Import & Export:** Import **GPX**, legacy **Google Takeout (`Records.json` / Semantic Location History)**, or modern **Android `Timeline.json`** (parsed & encrypted in your browser, uploaded in batches of 500). Export any range as **GPX 1.1** or **GeoJSON** from web or Android.
- **GrapheneOS & Pixel Ready:** Titan M2 StrongBox hardware KeyStore (with TEE fallback), true `#000000` OLED dark mode, Material You dynamic colors, monochrome themed icon, and `FLAG_SECURE` toggle.
- **Built-In Admin Dashboard (`/admin`):** First-run setup wizard, invite-only user registration (`WMK-XXXX-XXXX`), password resets, role management, and 1-click hot SQLite backups (`VACUUM INTO`).
- **Tiny `FROM scratch` Docker Image (~12 MB):** Static pure-Go binary (`CGO_ENABLED=0`, SQLite WAL via `modernc.org/sqlite`), compatible with `linux/amd64` (including non-AVX CPUs & Linux Kernel 4.4 NAS devices like Synology DS218+) and `linux/arm64`.

---

## Quick Start (Server)

```bash
git clone https://github.com/<your-username>/waymark.git
cd waymark
cp .env.example .env   # optional: customize HOST_PORT, TZ
docker compose up -d --build
```

Open **`http://<your-server-ip>:26841/`** (or `https://waymark.example.com/` behind your reverse proxy):
1. Copy the auto-generated bootstrap invite code (`WMK-XXXX-XXXX`) **or** create your first admin account directly in the browser setup wizard.
2. Open via **HTTPS** (reverse proxy) or `localhost` to create/unlock your **E2EE Vault Passphrase** (browsers restrict WebCrypto `crypto.subtle` on plain LAN HTTP; admin tools work over LAN HTTP too). Save your passphrase in your password manager — the server cannot reset or recover it.
3. Use the same server URL, login, and Vault Passphrase inside the Waymark Android app.

Reference configs:
- [deploy/synology-ds218/README.md](deploy/synology-ds218/README.md)
- [deploy/reverse-proxy/nginx.conf.example](deploy/reverse-proxy/nginx.conf.example)
- [deploy/reverse-proxy/Caddyfile.example](deploy/reverse-proxy/Caddyfile.example)

---

## Building the Android App

Requirements: **JDK 21** and **Android SDK (API 36)**.

```bash
cd android
./gradlew testDebugUnitTest lintDebug assembleRelease
```

Release APK output: `android/app/build/outputs/apk/release/app-release.apk`.

Optional custom signing env vars (or `android/keystore.properties`, git-ignored):
`WAYMARK_KEYSTORE_PATH`, `WAYMARK_KEYSTORE_PASSWORD`, `WAYMARK_KEY_ALIAS`, `WAYMARK_KEY_PASSWORD`.

---

## Server CLI Commands

```bash
docker exec waymark /waymark-server invite 1
docker exec waymark /waymark-server users
docker exec waymark /waymark-server backup /data/manual-backup.db
docker exec waymark /waymark-server reset-password <username> <new-password>
docker exec waymark /waymark-server version
```

---

## Repository Structure

```text
waymark/
├── android/                  # Native Kotlin + Jetpack Compose Android app (Pixel / GrapheneOS)
├── server/                   # ~12 MB pure-Go backend, SQLite WAL store & embedded Web Map/Admin
├── deploy/
│   ├── synology-ds218/       # Synology DSM 7.2+ Container Manager compose & guide
│   └── reverse-proxy/        # Reference Nginx & Caddy HTTPS reverse-proxy snippets
├── .github/                  # CI workflows (Go tests, Android unit/lint, multi-arch Docker)
├── docker-compose.yml        # Default Docker Compose stack (port 26841 -> 8080)
├── .env.example              # Optional environment overrides
├── SECURITY.md               # Cryptographic spec & zero-knowledge threat model
└── LICENSE                   # MIT License
```

---

## Security & License

See [SECURITY.md](SECURITY.md) for the cryptographic specification and threat model. Released under the [MIT License](LICENSE).
