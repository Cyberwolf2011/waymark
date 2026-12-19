package main

import (
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"path/filepath"
	"testing"
)

func TestClientIPCannotBeSpoofedViaXFF(t *testing.T) {
	req, _ := http.NewRequest("GET", "http://example.com/api/auth/login", nil)
	req.RemoteAddr = "172.17.0.1:12345"
	req.Header.Set("X-Forwarded-For", "1.2.3.4, 198.51.100.7")
	if got := clientIP(req, true); got != "198.51.100.7" {
		t.Fatalf("expected rightmost XFF IP 198.51.100.7, got %q", got)
	}

	req.Header.Set("X-Real-IP", "203.0.113.9")
	if got := clientIP(req, true); got != "203.0.113.9" {
		t.Fatalf("expected X-Real-IP 203.0.113.9, got %q", got)
	}

	if got := clientIP(req, false); got != "172.17.0.1" {
		t.Fatalf("expected RemoteAddr host when trustProxy=false, got %q", got)
	}
}

func TestReverseProxyAndHotBackup(t *testing.T) {
	backend, store, initCode := setupTestServer(t)
	target, _ := url.Parse(backend.URL)
	proxy := httputil.NewSingleHostReverseProxy(target)
	orig := proxy.Director
	proxy.Director = func(req *http.Request) {
		orig(req)
		req.Header.Set("X-Real-IP", "198.51.100.42")
		req.Header.Set("X-Forwarded-Proto", "https")
	}
	edge := httptest.NewServer(proxy)
	defer edge.Close()

	resp, body := doJSON(t, "GET", edge.URL+"/healthz", "", nil)
	if resp.StatusCode != 200 || body["service"] != "waymark" {
		t.Fatalf("proxy healthz failed: %d %v", resp.StatusCode, body)
	}

	resp, _ = doJSON(t, "POST", edge.URL+"/api/auth/register", "", map[string]any{
		"username":    "alice",
		"password":    "oldpassword1",
		"invite_code": initCode,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("register via proxy failed: %d", resp.StatusCode)
	}

	backupPath := filepath.Join(t.TempDir(), "hot.db")
	if err := store.BackupTo(backupPath); err != nil {
		t.Fatalf("VACUUM INTO failed: %v", err)
	}
	bStore, err := openStore(backupPath)
	if err != nil {
		t.Fatal(err)
	}
	defer bStore.Close()
	if n, _ := bStore.CountUsers(); n != 1 {
		t.Fatalf("expected 1 user in hot backup, got %d", n)
	}

	newHash, _ := hashPassword("newpassword2")
	if err := store.ResetUserPassword("alice", newHash); err != nil {
		t.Fatal(err)
	}
	resp, _ = doJSON(t, "POST", edge.URL+"/api/auth/login", "", map[string]any{
		"username": "alice",
		"password": "oldpassword1",
	})
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("old password should fail, got %d", resp.StatusCode)
	}
	resp, _ = doJSON(t, "POST", edge.URL+"/api/auth/login", "", map[string]any{
		"username": "alice",
		"password": "newpassword2",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("new password should succeed, got %d", resp.StatusCode)
	}
}
