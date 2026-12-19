# Contributing to Waymark

## Local Development

### Go Server (Go 1.24+)
```bash
cd server
go vet ./...
go test -race -v ./...
go run .
```

### Android App (JDK 21, Android SDK API 36)
```bash
cd android
./gradlew testDebugUnitTest lintDebug assembleDebug
```

## Guidelines
- Keep the server pure-Go (`CGO_ENABLED=0`) and compatible with `FROM scratch` and Linux Kernel 4.4+.
- Keep the Android app free of Google Play Services / Firebase dependencies.
- Keep `VaultCrypto.kt` and `server/web.go` WebCrypto wire formats byte-for-byte compatible (verify via `crypto_vector_test.go` and `VaultCryptoTest.kt`).
- Never commit local keystores, `.env`, `local.properties`, or `data/` files.
