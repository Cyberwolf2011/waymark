package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func doAdminReq(t *testing.T, client *http.Client, method, url string, withCSRF bool, body any) (*http.Response, map[string]any) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if withCSRF {
		req.Header.Set(csrfHeaderName, "1")
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var out map[string]any
	_ = json.Unmarshal(raw, &out)
	return resp, out
}

func TestWebAppAndAdminFullFlow(t *testing.T) {
	ts, _, initCode := setupTestServer(t)

	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}

	// 1. / and /admin serve HTML with strict CSP
	for _, p := range []string{"/", "/admin"} {
		pageResp, err := client.Get(ts.URL + p)
		if err != nil {
			t.Fatal(err)
		}
		html, _ := io.ReadAll(pageResp.Body)
		pageResp.Body.Close()
		if pageResp.StatusCode != 200 || !strings.Contains(string(html), "Waymark") {
			t.Fatalf("%s returned invalid page: %d", p, pageResp.StatusCode)
		}
		if pageResp.Header.Get("Content-Security-Policy") == "" {
			t.Fatalf("missing CSP on %s", p)
		}
	}

	// 2. Bootstrap status reveals initial invite code before any user exists
	resp, boot := doAdminReq(t, client, "GET", ts.URL+"/api/admin/bootstrap-status", true, nil)
	if resp.StatusCode != 200 || boot["needs_setup"] != true || boot["bootstrap_invite"] != initCode {
		t.Fatalf("unexpected bootstrap status: %v", boot)
	}

	// 3. Initial web setup creates admin & sets session cookie
	resp, setupRes := doAdminReq(t, client, "POST", ts.URL+"/api/admin/setup", true, map[string]any{
		"username":     "alice",
		"display_name": "Alice",
		"password":     "adminpass123",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("initial setup failed: %d %v", resp.StatusCode, setupRes)
	}
	aliceID := setupRes["user"].(map[string]any)["id"].(string)

	// Second setup attempt must return 409
	resp, _ = doAdminReq(t, client, "POST", ts.URL+"/api/admin/setup", true, map[string]any{
		"username": "mallory",
		"password": "password123",
	})
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("expected 409 on second setup, got %d", resp.StatusCode)
	}

	// 4. CSRF protection rejects cookie mutations without X-Waymark-CSRF
	resp, _ = doAdminReq(t, client, "POST", ts.URL+"/api/invites", false, map[string]any{"max_uses": 1})
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 without CSRF header, got %d", resp.StatusCode)
	}

	// With CSRF header, invite gets WMK- prefix
	resp, invRes := doAdminReq(t, client, "POST", ts.URL+"/api/invites", true, map[string]any{"max_uses": 2})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create invite failed: %d %v", resp.StatusCode, invRes)
	}
	code := invRes["invite"].(map[string]any)["code"].(string)
	if !strings.HasPrefix(code, "WMK-") {
		t.Fatalf("expected WMK- prefix, got %q", code)
	}

	// 5. Register Bob, add point, verify admin overview & user delete cascade
	resp, bobReg := doJSON(t, "POST", ts.URL+"/api/auth/register", "", map[string]any{
		"username":    "bob",
		"password":    "bobpass1234",
		"invite_code": code,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("bob register failed: %d %v", resp.StatusCode, bobReg)
	}
	bobToken := bobReg["token"].(string)
	bobID := bobReg["user"].(map[string]any)["id"].(string)

	resp, _ = doJSON(t, "POST", ts.URL+"/api/points/batch", bobToken, map[string]any{
		"points": []map[string]any{
			{"client_uid": "b1", "device_id": "p", "recorded_at": 1766100000000, "day_bucket": "2025-12-19", "ciphertext": "CT", "nonce": "IV"},
		},
	})
	if resp.StatusCode != 200 {
		t.Fatalf("bob batch failed: %d", resp.StatusCode)
	}

	// Admin cannot delete/demote self
	resp, _ = doAdminReq(t, client, "DELETE", ts.URL+"/api/admin/users/"+aliceID, true, nil)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 deleting self, got %d", resp.StatusCode)
	}
	resp, _ = doAdminReq(t, client, "PUT", ts.URL+"/api/admin/users/"+aliceID+"/role", true, map[string]any{"is_admin": false})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 demoting self, got %d", resp.StatusCode)
	}

	// Overview shows 1 point
	resp, ov := doAdminReq(t, client, "GET", ts.URL+"/api/admin/overview", true, nil)
	if resp.StatusCode != 200 || int(ov["stats"].(map[string]any)["points_count"].(float64)) != 1 {
		t.Fatalf("unexpected overview stats: %v", ov)
	}

	// Delete Bob -> cascades Bob's points AND invalidates Bob's existing JWT immediately
	resp, _ = doAdminReq(t, client, "DELETE", ts.URL+"/api/admin/users/"+bobID, true, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("delete bob failed: %d", resp.StatusCode)
	}
	resp, _ = doJSON(t, "GET", ts.URL+"/api/me", bobToken, nil)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for deleted user JWT on /api/me, got %d", resp.StatusCode)
	}
	resp, _ = doJSON(t, "POST", ts.URL+"/api/points/batch", bobToken, map[string]any{
		"points": []map[string]any{
			{"client_uid": "b2", "device_id": "p", "recorded_at": 1766100100000, "day_bucket": "2025-12-19", "ciphertext": "CT", "nonce": "IV"},
		},
	})
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for deleted user JWT on /api/points/batch, got %d", resp.StatusCode)
	}
	resp, ov2 := doAdminReq(t, client, "GET", ts.URL+"/api/admin/overview", true, nil)
	if resp.StatusCode != 200 || int(ov2["stats"].(map[string]any)["points_count"].(float64)) != 0 {
		t.Fatalf("expected 0 points after user delete cascade: %v", ov2)
	}

	// Logout with session cookie requires X-Waymark-CSRF header
	resp, _ = doAdminReq(t, client, "POST", ts.URL+"/api/auth/logout", false, nil)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for cookie logout without CSRF header, got %d", resp.StatusCode)
	}

	// 6. 1-click SQLite backup download
	dlResp, err := client.Get(ts.URL + "/api/admin/backup")
	if err != nil {
		t.Fatal(err)
	}
	dbBytes, _ := io.ReadAll(dlResp.Body)
	dlResp.Body.Close()
	if dlResp.StatusCode != 200 || len(dbBytes) < 4096 || !strings.Contains(dlResp.Header.Get("Content-Disposition"), "waymark-backup-") {
		t.Fatalf("invalid backup download: status=%d len=%d cd=%q", dlResp.StatusCode, len(dbBytes), dlResp.Header.Get("Content-Disposition"))
	}
	tmpDB := filepath.Join(t.TempDir(), "dl.db")
	if err := os.WriteFile(tmpDB, dbBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	checkStore, err := openStore(tmpDB)
	if err != nil {
		t.Fatalf("backup sqlite invalid: %v", err)
	}
	defer checkStore.Close()
	if n, err := checkStore.CountUsers(); err != nil || n != 1 {
		t.Fatalf("expected 1 user in backup, got %d (%v)", n, err)
	}
}
