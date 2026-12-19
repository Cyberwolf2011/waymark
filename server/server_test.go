package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func setupTestServer(t *testing.T) (*httptest.Server, *Store, string) {
	t.Helper()
	dir := t.TempDir()
	cfg := &Config{
		Port:              "0",
		DataDir:           dir,
		DBPath:            filepath.Join(dir, "waymark.db"),
		JWTSecret:         []byte("test-secret-0123456789abcdef0123456789abcdef"),
		InitialInviteCode: "WMK-TEST-0001",
		TrustProxy:        true,
	}
	store, err := openStore(cfg.DBPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })

	code, _, err := store.EnsureBootstrapInvite(cfg.InitialInviteCode)
	if err != nil {
		t.Fatal(err)
	}
	srv := newServer(cfg, store)
	ts := httptest.NewServer(srv)
	t.Cleanup(ts.Close)
	return ts, store, code
}

func doJSON(t *testing.T, method, url, token string, body any) (*http.Response, map[string]any) {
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
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var out map[string]any
	_ = json.Unmarshal(raw, &out)
	return resp, out
}

func TestFullWaymarkFlowAndIsolation(t *testing.T) {
	ts, _, initCode := setupTestServer(t)

	// 1. Healthcheck
	resp, body := doJSON(t, "GET", ts.URL+"/healthz", "", nil)
	if resp.StatusCode != 200 || body["service"] != "waymark" || body["status"] != "ok" {
		t.Fatalf("healthz failed: %d %v", resp.StatusCode, body)
	}

	// 2. Register fails with invalid invite
	resp, _ = doJSON(t, "POST", ts.URL+"/api/auth/register", "", map[string]any{
		"username":    "alice",
		"password":    "supersecret1",
		"invite_code": "BAD-CODE",
	})
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for bad invite, got %d", resp.StatusCode)
	}

	// 3. Register Alice (admin) & create invite for Bob
	resp, aliceReg := doJSON(t, "POST", ts.URL+"/api/auth/register", "", map[string]any{
		"username":     "alice",
		"display_name": "Alice",
		"password":     "supersecret1",
		"invite_code":  initCode,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("alice register failed: %d %v", resp.StatusCode, aliceReg)
	}
	aliceToken := aliceReg["token"].(string)

	resp, invRes := doJSON(t, "POST", ts.URL+"/api/invites", aliceToken, map[string]any{"max_uses": 1})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create invite failed: %d %v", resp.StatusCode, invRes)
	}
	bobCode := invRes["invite"].(map[string]any)["code"].(string)

	resp, bobReg := doJSON(t, "POST", ts.URL+"/api/auth/register", "", map[string]any{
		"username":    "bob",
		"password":    "supersecret2",
		"invite_code": bobCode,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("bob register failed: %d %v", resp.StatusCode, bobReg)
	}
	bobToken := bobReg["token"].(string)

	// 4. Initialize vault metadata (and verify second write without overwrite returns 409)
	resp, vBefore := doJSON(t, "GET", ts.URL+"/api/me/vault", aliceToken, nil)
	if resp.StatusCode != 200 || vBefore["initialized"] != false {
		t.Fatalf("expected uninitialized vault, got %v", vBefore)
	}
	resp, _ = doJSON(t, "PUT", ts.URL+"/api/me/vault", aliceToken, map[string]any{
		"salt":       "AAAAAAAAAAAAAAAAAAAAAA==",
		"check_ct":   "BBBBBBBBBBBBBBBBBBBBBBBB",
		"check_iv":   "CCCCCCCCCCCCCCCC",
		"iterations": 200000,
	})
	if resp.StatusCode != 200 {
		t.Fatalf("set vault failed: %d", resp.StatusCode)
	}
	resp, _ = doJSON(t, "PUT", ts.URL+"/api/me/vault", aliceToken, map[string]any{
		"salt":       "DDDDDDDDDDDDDDDDDDDDDD==",
		"check_ct":   "EEEEEEEEEEEEEEEEEEEEEEEE",
		"check_iv":   "FFFFFFFFFFFFFFFF",
		"iterations": 200000,
	})
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("expected 409 on vault overwrite without flag, got %d", resp.StatusCode)
	}

	// 5. Batch upload encrypted points + idempotent deduplication
	batchPayload := map[string]any{
		"points": []map[string]any{
			{
				"client_uid":  "pt-1",
				"device_id":   "pixel-9",
				"recorded_at": 1766100000000,
				"day_bucket":  "2025-12-19",
				"ciphertext":  "CIPHERTEXT_1",
				"nonce":       "NONCE_1",
			},
			{
				"client_uid":  "pt-2",
				"device_id":   "pixel-9",
				"recorded_at": 1766100300000,
				"day_bucket":  "2025-12-19",
				"ciphertext":  "CIPHERTEXT_2",
				"nonce":       "NONCE_2",
			},
		},
	}
	resp, bRes1 := doJSON(t, "POST", ts.URL+"/api/points/batch", aliceToken, batchPayload)
	if resp.StatusCode != 200 || int(bRes1["inserted"].(float64)) != 2 || int(bRes1["duplicates"].(float64)) != 0 {
		t.Fatalf("unexpected batch result 1: %d %v", resp.StatusCode, bRes1)
	}
	resp, bRes2 := doJSON(t, "POST", ts.URL+"/api/points/batch", aliceToken, batchPayload)
	if resp.StatusCode != 200 || int(bRes2["inserted"].(float64)) != 0 || int(bRes2["duplicates"].(float64)) != 2 {
		t.Fatalf("unexpected batch dedup result 2: %d %v", resp.StatusCode, bRes2)
	}

	// 6. Days summary & range query
	resp, daysRes := doJSON(t, "GET", ts.URL+"/api/days", aliceToken, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("list days failed: %d", resp.StatusCode)
	}
	days := daysRes["days"].([]any)
	if len(days) != 1 || days[0].(map[string]any)["day"] != "2025-12-19" || int(days[0].(map[string]any)["count"].(float64)) != 2 {
		t.Fatalf("unexpected days summary: %v", days)
	}

	// Cross-user isolation: Bob sees 0 days and 0 points
	resp, bobDays := doJSON(t, "GET", ts.URL+"/api/days", bobToken, nil)
	if resp.StatusCode != 200 || len(bobDays["days"].([]any)) != 0 {
		t.Fatalf("bob should not see alice days: %v", bobDays)
	}

	resp, alicePts := doJSON(t, "GET", ts.URL+"/api/points?from=2025-12-19&to=2025-12-19", aliceToken, nil)
	pts := alicePts["points"].([]any)
	if len(pts) != 2 {
		t.Fatalf("expected 2 points for alice, got %d", len(pts))
	}
	pt1ID := int64(pts[0].(map[string]any)["id"].(float64))

	// Bob cannot delete Alice's point
	resp, _ = doJSON(t, "DELETE", ts.URL+"/api/points/"+itoa(pt1ID), bobToken, nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 when bob deletes alice point, got %d", resp.StatusCode)
	}

	// Alice deletes her day
	resp, delDay := doJSON(t, "DELETE", ts.URL+"/api/days/2025-12-19", aliceToken, nil)
	if resp.StatusCode != 200 || int(delDay["deleted_count"].(float64)) != 2 {
		t.Fatalf("delete day failed: %d %v", resp.StatusCode, delDay)
	}

	// 7. Places CRUD + isolation
	resp, plCreate := doJSON(t, "POST", ts.URL+"/api/places", aliceToken, map[string]any{
		"ciphertext": "PLACE_CT_1",
		"nonce":      "PLACE_IV_1",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create place failed: %d %v", resp.StatusCode, plCreate)
	}
	placeID := plCreate["place"].(map[string]any)["id"].(string)

	resp, _ = doJSON(t, "DELETE", ts.URL+"/api/places/"+placeID, bobToken, nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("bob should not delete alice place: %d", resp.StatusCode)
	}
	resp, _ = doJSON(t, "PUT", ts.URL+"/api/places/"+placeID, aliceToken, map[string]any{
		"ciphertext": "PLACE_CT_2",
		"nonce":      "PLACE_IV_2",
	})
	if resp.StatusCode != 200 {
		t.Fatalf("update place failed: %d", resp.StatusCode)
	}
	resp, _ = doJSON(t, "DELETE", ts.URL+"/api/places/"+placeID, aliceToken, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("delete place failed: %d", resp.StatusCode)
	}

	// 8. Trips CRUD + validation
	resp, _ = doJSON(t, "POST", ts.URL+"/api/trips", aliceToken, map[string]any{
		"start_day":  "2025-12-20",
		"end_day":    "2025-12-10",
		"ciphertext": "BAD",
		"nonce":      "BAD",
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for inverted trip date range, got %d", resp.StatusCode)
	}
	resp, trCreate := doJSON(t, "POST", ts.URL+"/api/trips", aliceToken, map[string]any{
		"start_day":  "2025-07-01",
		"end_day":    "2025-07-14",
		"ciphertext": "TRIP_CT_1",
		"nonce":      "TRIP_IV_1",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create trip failed: %d %v", resp.StatusCode, trCreate)
	}
	tripID := trCreate["trip"].(map[string]any)["id"].(string)
	resp, _ = doJSON(t, "DELETE", ts.URL+"/api/trips/"+tripID, aliceToken, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("delete trip failed: %d", resp.StatusCode)
	}
}

func itoa(v int64) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func TestKeysetPaginationAndValidation(t *testing.T) {
	ts, _, initCode := setupTestServer(t)

	resp, reg := doJSON(t, "POST", ts.URL+"/api/auth/register", "", map[string]any{
		"username":    "alice",
		"password":    "supersecret1",
		"invite_code": initCode,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("register failed: %d %v", resp.StatusCode, reg)
	}
	token := reg["token"].(string)

	// Invalid Base64 vault metadata must return 400
	resp, _ = doJSON(t, "PUT", ts.URL+"/api/me/vault", token, map[string]any{
		"salt":       "not-base64!!!",
		"check_ct":   "BBBBBBBBBBBBBBBBBBBBBBBB",
		"check_iv":   "CCCCCCCCCCCCCCCC",
		"iterations": 200000,
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for non-base64 salt, got %d", resp.StatusCode)
	}

	// Impossible calendar dates must return 400
	resp, _ = doJSON(t, "POST", ts.URL+"/api/points/batch", token, map[string]any{
		"points": []map[string]any{
			{"client_uid": "bad-date", "device_id": "p", "recorded_at": 1766100000000, "day_bucket": "2026-02-31", "ciphertext": "CT", "nonce": "IV"},
		},
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for impossible calendar date 2026-02-31, got %d", resp.StatusCode)
	}
	resp, _ = doJSON(t, "GET", ts.URL+"/api/points?from=2026-99-99", token, nil)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for impossible query date 2026-99-99, got %d", resp.StatusCode)
	}
	resp, _ = doJSON(t, "DELETE", ts.URL+"/api/days/2026-02-30", token, nil)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for impossible delete day 2026-02-30, got %d", resp.StatusCode)
	}

	// Insert newer points FIRST (ids 1, 2), then backfill older points (ids 3, 4)
	resp, _ = doJSON(t, "POST", ts.URL+"/api/points/batch", token, map[string]any{
		"points": []map[string]any{
			{"client_uid": "p3", "device_id": "p", "recorded_at": 1766100300000, "day_bucket": "2025-12-19", "ciphertext": "CT3", "nonce": "IV3"},
			{"client_uid": "p4", "device_id": "p", "recorded_at": 1766100400000, "day_bucket": "2025-12-19", "ciphertext": "CT4", "nonce": "IV4"},
		},
	})
	if resp.StatusCode != 200 {
		t.Fatalf("batch 1 failed: %d", resp.StatusCode)
	}
	resp, _ = doJSON(t, "POST", ts.URL+"/api/points/batch", token, map[string]any{
		"points": []map[string]any{
			{"client_uid": "p1", "device_id": "p", "recorded_at": 1766100100000, "day_bucket": "2025-12-19", "ciphertext": "CT1", "nonce": "IV1"},
			{"client_uid": "p2", "device_id": "p", "recorded_at": 1766100200000, "day_bucket": "2025-12-19", "ciphertext": "CT2", "nonce": "IV2"},
		},
	})
	if resp.StatusCode != 200 {
		t.Fatalf("batch 2 failed: %d", resp.StatusCode)
	}

	// Paginate with limit=2 using keyset (after_ts, after_id): must return ALL 4 points in exact chronological order!
	var got []string
	var afterTs, afterID int64
	for page := 0; page < 5; page++ {
		u := ts.URL + "/api/points?from=2025-12-19&to=2025-12-19&limit=2"
		if afterTs > 0 {
			u += "&after_ts=" + itoa(afterTs) + "&after_id=" + itoa(afterID)
		}
		resp, res := doJSON(t, "GET", u, token, nil)
		if resp.StatusCode != 200 {
			t.Fatalf("page %d failed: %d %v", page, resp.StatusCode, res)
		}
		rows := res["points"].([]any)
		for _, r := range rows {
			m := r.(map[string]any)
			got = append(got, m["client_uid"].(string))
			afterTs = int64(m["recorded_at"].(float64))
			afterID = int64(m["id"].(float64))
		}
		if res["has_more"] != true {
			break
		}
	}
	if len(got) != 4 || got[0] != "p1" || got[1] != "p2" || got[2] != "p3" || got[3] != "p4" {
		t.Fatalf("keyset pagination broke on backfilled points: got %v", got)
	}
}
