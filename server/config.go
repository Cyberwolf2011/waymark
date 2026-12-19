package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const appVersion = "1.0.0"

type Config struct {
	Port              string
	DataDir           string
	DBPath            string
	JWTSecret         []byte
	InitialInviteCode string
	TrustProxy        bool
}

func loadConfig() (*Config, error) {
	port := envOrDefault("PORT", "8080")
	dataDir := envOrDefault("DATA_DIR", "./data")

	if err := os.MkdirAll(dataDir, 0o750); err != nil {
		return nil, fmt.Errorf("create DATA_DIR: %w", err)
	}
	tmpDir := filepath.Join(dataDir, "tmp")
	if err := os.MkdirAll(tmpDir, 0o700); err == nil {
		_ = os.Setenv("TMPDIR", tmpDir)
	}

	secret, err := loadOrCreateJWTSecret(dataDir)
	if err != nil {
		return nil, err
	}

	trustProxy := strings.ToLower(envOrDefault("TRUST_PROXY", "true")) != "false"

	return &Config{
		Port:              port,
		DataDir:           dataDir,
		DBPath:            filepath.Join(dataDir, "waymark.db"),
		JWTSecret:         secret,
		InitialInviteCode: strings.TrimSpace(os.Getenv("INITIAL_INVITE_CODE")),
		TrustProxy:        trustProxy,
	}, nil
}

func loadOrCreateJWTSecret(dataDir string) ([]byte, error) {
	if envSecret := strings.TrimSpace(os.Getenv("JWT_SECRET")); envSecret != "" {
		return []byte(envSecret), nil
	}
	secretPath := filepath.Join(dataDir, "jwt.secret")
	if raw, err := os.ReadFile(secretPath); err == nil {
		trimmed := strings.TrimSpace(string(raw))
		if len(trimmed) >= 32 {
			return []byte(trimmed), nil
		}
	}
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return nil, fmt.Errorf("generate jwt secret: %w", err)
	}
	hexSecret := hex.EncodeToString(buf)
	if err := os.WriteFile(secretPath, []byte(hexSecret+"\n"), 0o600); err != nil {
		return nil, fmt.Errorf("persist jwt secret: %w", err)
	}
	return []byte(hexSecret), nil
}

func envOrDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
