package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	sessionCookieName = "waymark_session"
	csrfHeaderName    = "X-Waymark-CSRF"
)

type Server struct {
	cfg       *Config
	store     *Store
	limiter   *authRateLimiter
	mux       *http.ServeMux
	startedAt time.Time
}

type ctxKey string

const (
	ctxClaimsKey ctxKey = "claims"
	ctxUserKey   ctxKey = "user"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.status = code
	sr.ResponseWriter.WriteHeader(code)
}

func newServer(cfg *Config, store *Store) *Server {
	s := &Server{
		cfg:       cfg,
		store:     store,
		limiter:   newAuthRateLimiter(20, time.Minute),
		mux:       http.NewServeMux(),
		startedAt: time.Now(),
	}
	s.routes()
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "no-referrer")

	start := time.Now()
	rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
	s.mux.ServeHTTP(rec, r)

	if r.URL.Path != "/healthz" && (rec.status >= 400 || strings.HasPrefix(r.URL.Path, "/api/auth/")) {
		log.Printf("%s %s -> %d (%s)", r.Method, r.URL.Path, rec.status, time.Since(start).Round(time.Millisecond))
	}
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /{$}", s.handleWebApp)
	s.mux.HandleFunc("GET /admin", s.handleWebApp)
	s.mux.HandleFunc("GET /admin/", s.handleWebApp)

	s.mux.HandleFunc("GET /healthz", s.handleHealth)

	s.mux.HandleFunc("POST /api/auth/register", s.handleRegister)
	s.mux.HandleFunc("POST /api/auth/login", s.handleLogin)
	s.mux.HandleFunc("POST /api/auth/logout", s.handleLogout)

	s.mux.HandleFunc("GET /api/me", s.requireAuth(s.handleMe))
	s.mux.HandleFunc("GET /api/me/vault", s.requireAuth(s.handleGetVault))
	s.mux.HandleFunc("PUT /api/me/vault", s.requireAuth(s.handleSetVault))

	s.mux.HandleFunc("POST /api/points/batch", s.requireAuth(s.handlePointsBatch))
	s.mux.HandleFunc("GET /api/days", s.requireAuth(s.handleListDays))
	s.mux.HandleFunc("GET /api/points", s.requireAuth(s.handleListPoints))
	s.mux.HandleFunc("DELETE /api/points/{id}", s.requireAuth(s.handleDeletePoint))
	s.mux.HandleFunc("DELETE /api/days/{day}", s.requireAuth(s.handleDeleteDay))

	s.mux.HandleFunc("GET /api/places", s.requireAuth(s.handleListPlaces))
	s.mux.HandleFunc("POST /api/places", s.requireAuth(s.handleCreatePlace))
	s.mux.HandleFunc("PUT /api/places/{id}", s.requireAuth(s.handleUpdatePlace))
	s.mux.HandleFunc("DELETE /api/places/{id}", s.requireAuth(s.handleDeletePlace))

	s.mux.HandleFunc("GET /api/trips", s.requireAuth(s.handleListTrips))
	s.mux.HandleFunc("POST /api/trips", s.requireAuth(s.handleCreateTrip))
	s.mux.HandleFunc("PUT /api/trips/{id}", s.requireAuth(s.handleUpdateTrip))
	s.mux.HandleFunc("DELETE /api/trips/{id}", s.requireAuth(s.handleDeleteTrip))

	s.mux.HandleFunc("GET /api/invites", s.requireAdmin(s.handleListInvites))
	s.mux.HandleFunc("POST /api/invites", s.requireAdmin(s.handleCreateInvite))
	s.mux.HandleFunc("DELETE /api/invites/{code}", s.requireAdmin(s.handleDeleteInvite))

	s.mux.HandleFunc("GET /api/admin/bootstrap-status", s.handleAdminBootstrapStatus)
	s.mux.HandleFunc("POST /api/admin/setup", s.handleAdminInitialSetup)
	s.mux.HandleFunc("GET /api/admin/overview", s.requireAdmin(s.handleAdminOverview))
	s.mux.HandleFunc("POST /api/admin/users/{id}/password", s.requireAdmin(s.handleAdminResetPassword))
	s.mux.HandleFunc("PUT /api/admin/users/{id}/role", s.requireAdmin(s.handleAdminSetRole))
	s.mux.HandleFunc("DELETE /api/admin/users/{id}", s.requireAdmin(s.handleAdminDeleteUser))
	s.mux.HandleFunc("GET /api/admin/backup", s.requireAdmin(s.handleAdminDownloadBackup))
}

func isHTTPSRequest(r *http.Request, trustProxy bool) bool {
	if r.TLS != nil {
		return true
	}
	if trustProxy && strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")), "https") {
		return true
	}
	return false
}

func setSessionCookie(w http.ResponseWriter, r *http.Request, token string, trustProxy bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   isHTTPSRequest(r, trustProxy),
		SameSite: http.SameSiteStrictMode,
		MaxAge:   7 * 24 * 3600,
	})
}

func clearSessionCookie(w http.ResponseWriter, r *http.Request, trustProxy bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   isHTTPSRequest(r, trustProxy),
		SameSite: http.SameSiteStrictMode,
		MaxAge:   -1,
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any, maxBytes int64) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	return json.NewDecoder(r.Body).Decode(dst)
}

func extractToken(r *http.Request) (token string, fromCookie bool) {
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(strings.ToLower(auth), "bearer ") {
		return strings.TrimSpace(auth[7:]), false
	}
	if c, err := r.Cookie(sessionCookieName); err == nil && strings.TrimSpace(c.Value) != "" {
		return strings.TrimSpace(c.Value), true
	}
	return "", false
}

func (s *Server) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, fromCookie := extractToken(r)
		if token == "" {
			writeError(w, http.StatusUnauthorized, "missing authorization token")
			return
		}
		if fromCookie && r.Method != http.MethodGet && r.Method != http.MethodHead {
			if r.Header.Get(csrfHeaderName) != "1" {
				writeError(w, http.StatusForbidden, "missing CSRF header")
				return
			}
		}
		claims, err := verifyJWT(s.cfg.JWTSecret, token)
		if err != nil {
			if fromCookie {
				clearSessionCookie(w, r, s.cfg.TrustProxy)
			}
			writeError(w, http.StatusUnauthorized, "invalid or expired token")
			return
		}
		user, err := s.store.GetUserByID(claims.Sub)
		if err != nil {
			if fromCookie {
				clearSessionCookie(w, r, s.cfg.TrustProxy)
			}
			writeError(w, http.StatusUnauthorized, "invalid or expired session")
			return
		}
		ctx := context.WithValue(r.Context(), ctxClaimsKey, claims)
		ctx = context.WithValue(ctx, ctxUserKey, user)
		next(w, r.WithContext(ctx))
	}
}

func (s *Server) requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return s.requireAuth(func(w http.ResponseWriter, r *http.Request) {
		user := getUser(r)
		if user == nil || !user.IsAdmin {
			writeError(w, http.StatusForbidden, "admin access required")
			return
		}
		next(w, r)
	})
}

func getClaims(r *http.Request) *JWTClaims {
	return r.Context().Value(ctxClaimsKey).(*JWTClaims)
}

func getUser(r *http.Request) *User {
	u, _ := r.Context().Value(ctxUserKey).(*User)
	return u
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if err := s.store.Ping(); err != nil {
		writeError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"service": "waymark",
		"version": appVersion,
	})
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	if !s.limiter.Allow(clientIP(r, s.cfg.TrustProxy)) {
		writeError(w, http.StatusTooManyRequests, "too many attempts, please wait")
		return
	}

	var req struct {
		Username    string `json:"username"`
		DisplayName string `json:"display_name"`
		Password    string `json:"password"`
		InviteCode  string `json:"invite_code"`
		SetCookie   bool   `json:"set_cookie"`
	}
	if err := decodeJSON(w, r, &req, 32*1024); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	username := strings.ToLower(strings.TrimSpace(req.Username))
	if !usernameRe.MatchString(username) {
		writeError(w, http.StatusBadRequest, "username must be 3-32 chars (a-z, 0-9, _, ., -)")
		return
	}
	if len(req.Password) < 8 || len(req.Password) > 128 {
		writeError(w, http.StatusBadRequest, "password must be 8-128 characters")
		return
	}
	displayName := strings.TrimSpace(req.DisplayName)
	if displayName == "" {
		displayName = username
	}
	if runes := []rune(displayName); len(runes) > 64 {
		displayName = string(runes[:64])
	}
	inviteCode := strings.TrimSpace(req.InviteCode)
	if inviteCode == "" {
		writeError(w, http.StatusBadRequest, "invite_code is required")
		return
	}

	pwHash, err := hashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to hash password")
		return
	}

	user, err := s.store.RegisterUser(username, displayName, pwHash, inviteCode)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInvite):
			writeError(w, http.StatusForbidden, "invalid or exhausted invite code")
		case errors.Is(err, ErrUsernameTaken):
			writeError(w, http.StatusConflict, "username already taken")
		default:
			writeError(w, http.StatusInternalServerError, "registration failed")
		}
		return
	}
	if user.IsAdmin {
		_ = os.Remove(filepath.Join(s.cfg.DataDir, "START-INVITE-CODE.txt"))
	}

	ttl := 90 * 24 * time.Hour
	if req.SetCookie {
		ttl = 7 * 24 * time.Hour
	}
	token, err := signJWT(s.cfg.JWTSecret, user, ttl)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to issue token")
		return
	}
	if req.SetCookie {
		setSessionCookie(w, r, token, s.cfg.TrustProxy)
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"token": token,
		"user":  user,
	})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if !s.limiter.Allow(clientIP(r, s.cfg.TrustProxy)) {
		writeError(w, http.StatusTooManyRequests, "too many attempts, please wait")
		return
	}

	var req struct {
		Username  string `json:"username"`
		Password  string `json:"password"`
		SetCookie bool   `json:"set_cookie"`
	}
	if err := decodeJSON(w, r, &req, 32*1024); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	username := strings.ToLower(strings.TrimSpace(req.Username))
	user, hash, err := s.store.GetUserByUsername(username)
	if err != nil || !verifyPassword(hash, req.Password) {
		writeError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}

	ttl := 90 * 24 * time.Hour
	if req.SetCookie {
		ttl = 7 * 24 * time.Hour
	}
	token, err := signJWT(s.cfg.JWTSecret, user, ttl)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to issue token")
		return
	}
	if req.SetCookie {
		setSessionCookie(w, r, token, s.cfg.TrustProxy)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"token": token,
		"user":  user,
	})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if _, fromCookie := extractToken(r); fromCookie && r.Header.Get(csrfHeaderName) != "1" {
		writeError(w, http.StatusForbidden, "missing CSRF header")
		return
	}
	clearSessionCookie(w, r, s.cfg.TrustProxy)
	writeJSON(w, http.StatusOK, map[string]string{"status": "logged_out"})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"user": getUser(r)})
}

func (s *Server) handleGetVault(w http.ResponseWriter, r *http.Request) {
	user := getUser(r)
	if user.VaultSalt == "" {
		writeJSON(w, http.StatusOK, map[string]any{
			"initialized": false,
			"user_id":     user.ID,
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"initialized": true,
		"user_id":     user.ID,
		"vault": VaultMeta{
			Salt:       user.VaultSalt,
			CheckCT:    user.VaultCheckCT,
			CheckIV:    user.VaultCheckIV,
			Iterations: user.VaultIterations,
		},
	})
}

func (s *Server) handleSetVault(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	user := getUser(r)
	var req struct {
		Salt       string `json:"salt"`
		CheckCT    string `json:"check_ct"`
		CheckIV    string `json:"check_iv"`
		Iterations int    `json:"iterations"`
		Overwrite  bool   `json:"overwrite"`
	}
	if err := decodeJSON(w, r, &req, 16*1024); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	salt := strings.TrimSpace(req.Salt)
	checkCT := strings.TrimSpace(req.CheckCT)
	checkIV := strings.TrimSpace(req.CheckIV)
	if salt == "" || checkCT == "" || checkIV == "" || len(salt) > 512 || len(checkCT) > 512 || len(checkIV) > 512 {
		writeError(w, http.StatusBadRequest, "salt, check_ct, and check_iv are required")
		return
	}
	if _, err := base64.StdEncoding.DecodeString(salt); err != nil {
		writeError(w, http.StatusBadRequest, "salt must be valid base64")
		return
	}
	if _, err := base64.StdEncoding.DecodeString(checkCT); err != nil {
		writeError(w, http.StatusBadRequest, "check_ct must be valid base64")
		return
	}
	if _, err := base64.StdEncoding.DecodeString(checkIV); err != nil {
		writeError(w, http.StatusBadRequest, "check_iv must be valid base64")
		return
	}
	if req.Iterations < 100000 || req.Iterations > 1000000 {
		writeError(w, http.StatusBadRequest, "iterations must be between 100000 and 1000000")
		return
	}

	if user.VaultSalt != "" && !req.Overwrite {
		writeError(w, http.StatusConflict, "vault already initialized")
		return
	}

	v := VaultMeta{
		Salt:       salt,
		CheckCT:    checkCT,
		CheckIV:    checkIV,
		Iterations: req.Iterations,
	}
	if err := s.store.SetVaultMeta(claims.Sub, v); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save vault metadata")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "saved", "vault": v})
}

func (s *Server) handlePointsBatch(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	var req struct {
		Points []struct {
			ClientUID  string `json:"client_uid"`
			DeviceID   string `json:"device_id"`
			RecordedAt int64  `json:"recorded_at"`
			DayBucket  string `json:"day_bucket"`
			Ciphertext string `json:"ciphertext"`
			Nonce      string `json:"nonce"`
		} `json:"points"`
	}
	if err := decodeJSON(w, r, &req, 2*1024*1024); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON batch payload")
		return
	}
	if len(req.Points) == 0 {
		writeJSON(w, http.StatusOK, map[string]any{"inserted": 0, "duplicates": 0})
		return
	}
	if len(req.Points) > 500 {
		writeError(w, http.StatusBadRequest, "batch exceeds maximum of 500 points")
		return
	}

	clean := make([]EncryptedPoint, 0, len(req.Points))
	for _, p := range req.Points {
		uid := strings.TrimSpace(p.ClientUID)
		day := strings.TrimSpace(p.DayBucket)
		ct := strings.TrimSpace(p.Ciphertext)
		nonce := strings.TrimSpace(p.Nonce)
		if uid == "" || len(uid) > 128 || !isValidDayBucket(day) || ct == "" || len(ct) > 8192 || nonce == "" || len(nonce) > 128 || p.RecordedAt <= 0 {
			writeError(w, http.StatusBadRequest, "invalid encrypted point entry")
			return
		}
		dev := strings.TrimSpace(p.DeviceID)
		if len(dev) > 64 {
			dev = dev[:64]
		}
		clean = append(clean, EncryptedPoint{
			ClientUID:  uid,
			DeviceID:   dev,
			RecordedAt: p.RecordedAt,
			DayBucket:  day,
			Ciphertext: ct,
			Nonce:      nonce,
		})
	}

	inserted, duplicates, err := s.store.InsertPointsBatch(claims.Sub, clean)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to store points")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"inserted":   inserted,
		"duplicates": duplicates,
	})
}

func (s *Server) handleListDays(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	days, err := s.store.ListDaysForUser(claims.Sub)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list days")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"days": days})
}

func (s *Server) handleListPoints(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	q := r.URL.Query()
	fromDay := strings.TrimSpace(q.Get("from"))
	toDay := strings.TrimSpace(q.Get("to"))
	if fromDay != "" && !isValidDayBucket(fromDay) {
		writeError(w, http.StatusBadRequest, "invalid from date (expected YYYY-MM-DD)")
		return
	}
	if toDay != "" && !isValidDayBucket(toDay) {
		writeError(w, http.StatusBadRequest, "invalid to date (expected YYYY-MM-DD)")
		return
	}
	afterTs, _ := strconv.ParseInt(q.Get("after_ts"), 10, 64)
	if afterTs < 0 {
		afterTs = 0
	}
	afterID, _ := strconv.ParseInt(q.Get("after_id"), 10, 64)
	if afterID < 0 {
		afterID = 0
	}
	limit, _ := strconv.Atoi(q.Get("limit"))
	pts, hasMore, err := s.store.ListPoints(claims.Sub, fromDay, toDay, afterTs, afterID, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load points")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"points":   pts,
		"has_more": hasMore,
	})
}

func (s *Server) handleDeletePoint(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid point id")
		return
	}
	deleted, err := s.store.DeletePoint(claims.Sub, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete point")
		return
	}
	if !deleted {
		writeError(w, http.StatusNotFound, "point not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (s *Server) handleDeleteDay(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	day := r.PathValue("day")
	if !isValidDayBucket(day) {
		writeError(w, http.StatusBadRequest, "invalid day format (expected YYYY-MM-DD)")
		return
	}
	n, err := s.store.DeleteDay(claims.Sub, day)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete day")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "deleted", "deleted_count": n})
}

func (s *Server) handleListPlaces(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	places, err := s.store.ListPlaces(claims.Sub)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list places")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"places": places})
}

func (s *Server) handleCreatePlace(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	var req struct {
		Ciphertext string `json:"ciphertext"`
		Nonce      string `json:"nonce"`
	}
	if err := decodeJSON(w, r, &req, 32*1024); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	ct := strings.TrimSpace(req.Ciphertext)
	nonce := strings.TrimSpace(req.Nonce)
	if ct == "" || len(ct) > 32768 || nonce == "" || len(nonce) > 128 {
		writeError(w, http.StatusBadRequest, "ciphertext and nonce are required")
		return
	}
	p, err := s.store.CreatePlace(claims.Sub, ct, nonce)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create place")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"place": p})
}

func (s *Server) handleUpdatePlace(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	placeID := r.PathValue("id")
	var req struct {
		Ciphertext string `json:"ciphertext"`
		Nonce      string `json:"nonce"`
	}
	if err := decodeJSON(w, r, &req, 32*1024); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	ct := strings.TrimSpace(req.Ciphertext)
	nonce := strings.TrimSpace(req.Nonce)
	if ct == "" || len(ct) > 32768 || nonce == "" || len(nonce) > 128 {
		writeError(w, http.StatusBadRequest, "ciphertext and nonce are required")
		return
	}
	p, err := s.store.UpdatePlace(claims.Sub, placeID, ct, nonce)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			writeError(w, http.StatusNotFound, "place not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to update place")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"place": p})
}

func (s *Server) handleDeletePlace(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	placeID := r.PathValue("id")
	deleted, err := s.store.DeletePlace(claims.Sub, placeID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete place")
		return
	}
	if !deleted {
		writeError(w, http.StatusNotFound, "place not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (s *Server) handleListTrips(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	trips, err := s.store.ListTrips(claims.Sub)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list trips")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"trips": trips})
}

func (s *Server) handleCreateTrip(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	var req struct {
		StartDay   string `json:"start_day"`
		EndDay     string `json:"end_day"`
		Ciphertext string `json:"ciphertext"`
		Nonce      string `json:"nonce"`
	}
	if err := decodeJSON(w, r, &req, 64*1024); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if !isValidDayBucket(req.StartDay) || !isValidDayBucket(req.EndDay) || req.EndDay < req.StartDay {
		writeError(w, http.StatusBadRequest, "invalid start_day/end_day range")
		return
	}
	ct := strings.TrimSpace(req.Ciphertext)
	nonce := strings.TrimSpace(req.Nonce)
	if ct == "" || len(ct) > 32768 || nonce == "" || len(nonce) > 128 {
		writeError(w, http.StatusBadRequest, "ciphertext and nonce are required")
		return
	}
	tr, err := s.store.CreateTrip(claims.Sub, req.StartDay, req.EndDay, ct, nonce)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create trip")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"trip": tr})
}

func (s *Server) handleUpdateTrip(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	tripID := r.PathValue("id")
	var req struct {
		StartDay   string `json:"start_day"`
		EndDay     string `json:"end_day"`
		Ciphertext string `json:"ciphertext"`
		Nonce      string `json:"nonce"`
	}
	if err := decodeJSON(w, r, &req, 64*1024); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if !isValidDayBucket(req.StartDay) || !isValidDayBucket(req.EndDay) || req.EndDay < req.StartDay {
		writeError(w, http.StatusBadRequest, "invalid start_day/end_day range")
		return
	}
	ct := strings.TrimSpace(req.Ciphertext)
	nonce := strings.TrimSpace(req.Nonce)
	if ct == "" || len(ct) > 32768 || nonce == "" || len(nonce) > 128 {
		writeError(w, http.StatusBadRequest, "ciphertext and nonce are required")
		return
	}
	tr, err := s.store.UpdateTrip(claims.Sub, tripID, req.StartDay, req.EndDay, ct, nonce)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			writeError(w, http.StatusNotFound, "trip not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to update trip")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"trip": tr})
}

func (s *Server) handleDeleteTrip(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	tripID := r.PathValue("id")
	deleted, err := s.store.DeleteTrip(claims.Sub, tripID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete trip")
		return
	}
	if !deleted {
		writeError(w, http.StatusNotFound, "trip not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (s *Server) handleListInvites(w http.ResponseWriter, r *http.Request) {
	invites, err := s.store.ListInvites()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list invites")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"invites": invites})
}

func (s *Server) handleCreateInvite(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	var req struct {
		Code         string `json:"code"`
		MaxUses      int    `json:"max_uses"`
		ExpiresHours int    `json:"expires_hours"`
		GrantsAdmin  bool   `json:"grants_admin"`
	}
	if err := decodeJSON(w, r, &req, 8*1024); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if req.MaxUses <= 0 {
		req.MaxUses = 1
	}
	if req.MaxUses > 100 {
		req.MaxUses = 100
	}
	if code := strings.TrimSpace(req.Code); code != "" && !inviteCodeRe.MatchString(code) {
		writeError(w, http.StatusBadRequest, "invite code must be 4-64 chars (A-Z, 0-9, _, -)")
		return
	}
	var expiresAt *int64
	if req.ExpiresHours > 0 {
		ts := time.Now().Add(time.Duration(req.ExpiresHours) * time.Hour).UnixMilli()
		expiresAt = &ts
	}
	inv, err := s.store.CreateInvite(claims.Sub, req.Code, req.MaxUses, req.GrantsAdmin, expiresAt)
	if err != nil {
		writeError(w, http.StatusConflict, "failed to create invite code")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"invite": inv})
}

func (s *Server) handleDeleteInvite(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	deleted, err := s.store.DeleteInvite(code)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete invite")
		return
	}
	if !deleted {
		writeError(w, http.StatusNotFound, "invite code not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (s *Server) handleAdminBootstrapStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	count, err := s.store.CountUsers()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}
	if count == 0 {
		code, _ := s.store.GetBootstrapInviteIfNoUsers()
		writeJSON(w, http.StatusOK, map[string]any{
			"needs_setup":      true,
			"authenticated":    false,
			"bootstrap_invite": code,
			"version":          appVersion,
		})
		return
	}
	if tok, _ := extractToken(r); tok != "" {
		if claims, err := verifyJWT(s.cfg.JWTSecret, tok); err == nil {
			if u, err := s.store.GetUserByID(claims.Sub); err == nil {
				writeJSON(w, http.StatusOK, map[string]any{
					"needs_setup":   false,
					"authenticated": true,
					"user":          u,
					"version":       appVersion,
				})
				return
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"needs_setup":   false,
		"authenticated": false,
		"version":       appVersion,
	})
}

func (s *Server) handleAdminInitialSetup(w http.ResponseWriter, r *http.Request) {
	if !s.limiter.Allow(clientIP(r, s.cfg.TrustProxy)) {
		writeError(w, http.StatusTooManyRequests, "too many attempts, please wait")
		return
	}
	if r.Header.Get(csrfHeaderName) != "1" {
		writeError(w, http.StatusForbidden, "missing CSRF header")
		return
	}
	var req struct {
		Username    string `json:"username"`
		DisplayName string `json:"display_name"`
		Password    string `json:"password"`
	}
	if err := decodeJSON(w, r, &req, 16*1024); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	username := strings.ToLower(strings.TrimSpace(req.Username))
	if !usernameRe.MatchString(username) {
		writeError(w, http.StatusBadRequest, "username must be 3-32 chars (a-z, 0-9, _, ., -)")
		return
	}
	if len(req.Password) < 8 || len(req.Password) > 128 {
		writeError(w, http.StatusBadRequest, "password must be 8-128 characters")
		return
	}
	displayName := strings.TrimSpace(req.DisplayName)
	if displayName == "" {
		displayName = username
	}
	if runes := []rune(displayName); len(runes) > 64 {
		displayName = string(runes[:64])
	}
	pwHash, err := hashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "password hashing failed")
		return
	}
	user, err := s.store.CreateInitialAdminWeb(username, displayName, pwHash)
	if err != nil {
		if errors.Is(err, ErrForbidden) {
			writeError(w, http.StatusConflict, "server is already initialized")
			return
		}
		writeError(w, http.StatusInternalServerError, "setup failed")
		return
	}
	_ = os.Remove(filepath.Join(s.cfg.DataDir, "START-INVITE-CODE.txt"))

	token, err := signJWT(s.cfg.JWTSecret, user, 7*24*time.Hour)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to issue token")
		return
	}
	setSessionCookie(w, r, token, s.cfg.TrustProxy)
	writeJSON(w, http.StatusCreated, map[string]any{"user": user})
}

func (s *Server) handleAdminOverview(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	me := getUser(r)
	stats, err := s.store.GetServerStats()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load stats")
		return
	}
	invites, err := s.store.ListInvites()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load invites")
		return
	}
	users, err := s.store.ListAllUsers()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load users")
		return
	}

	var dbBytes int64
	for _, suffix := range []string{"", "-wal", "-shm"} {
		if st, err := os.Stat(s.cfg.DBPath + suffix); err == nil {
			dbBytes += st.Size()
		}
	}

	type adminUserView struct {
		ID          string `json:"id"`
		Username    string `json:"username"`
		DisplayName string `json:"display_name"`
		IsAdmin     bool   `json:"is_admin"`
		VaultReady  bool   `json:"vault_ready"`
		CreatedAt   int64  `json:"created_at"`
	}
	uv := make([]adminUserView, 0, len(users))
	for _, u := range users {
		uv = append(uv, adminUserView{
			ID:          u.ID,
			Username:    u.Username,
			DisplayName: u.DisplayName,
			IsAdmin:     u.IsAdmin,
			VaultReady:  u.VaultSalt != "",
			CreatedAt:   u.CreatedAt,
		})
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"me":      me,
		"version": appVersion,
		"stats": map[string]any{
			"users_count":    stats.UsersCount,
			"points_count":   stats.PointsCount,
			"days_count":     stats.DaysCount,
			"places_count":   stats.PlacesCount,
			"trips_count":    stats.TripsCount,
			"db_bytes":       dbBytes,
			"uptime_seconds": int64(time.Since(s.startedAt).Seconds()),
		},
		"invites": invites,
		"users":   uv,
	})
}

func (s *Server) handleAdminResetPassword(w http.ResponseWriter, r *http.Request) {
	targetID := r.PathValue("id")
	var req struct {
		Password string `json:"password"`
	}
	if err := decodeJSON(w, r, &req, 8*1024); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if len(req.Password) < 8 || len(req.Password) > 128 {
		writeError(w, http.StatusBadRequest, "password must be 8-128 characters")
		return
	}
	hash, err := hashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "password hashing failed")
		return
	}
	if err := s.store.ResetUserPasswordByID(targetID, hash); err != nil {
		if errors.Is(err, ErrNotFound) {
			writeError(w, http.StatusNotFound, "user not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to reset password")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "password_updated"})
}

func (s *Server) handleAdminSetRole(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	targetID := r.PathValue("id")
	var req struct {
		IsAdmin bool `json:"is_admin"`
	}
	if err := decodeJSON(w, r, &req, 4*1024); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if targetID == claims.Sub && !req.IsAdmin {
		writeError(w, http.StatusBadRequest, "you cannot revoke your own admin role")
		return
	}
	if err := s.store.SetUserAdmin(targetID, req.IsAdmin); err != nil {
		if errors.Is(err, ErrNotFound) {
			writeError(w, http.StatusNotFound, "user not found")
			return
		}
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "role_updated"})
}

func (s *Server) handleAdminDeleteUser(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	targetID := r.PathValue("id")
	if targetID == claims.Sub {
		writeError(w, http.StatusBadRequest, "you cannot delete your own admin account")
		return
	}
	if err := s.store.DeleteUserByID(targetID); err != nil {
		if errors.Is(err, ErrNotFound) {
			writeError(w, http.StatusNotFound, "user not found")
			return
		}
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (s *Server) handleAdminDownloadBackup(w http.ResponseWriter, r *http.Request) {
	tmpDir := filepath.Join(s.cfg.DataDir, "tmp")
	_ = os.MkdirAll(tmpDir, 0o700)
	tmpFile := filepath.Join(tmpDir, fmt.Sprintf("backup-%d-%s.db", time.Now().UnixMilli(), randomHex(6)))
	defer os.Remove(tmpFile)

	if err := s.store.BackupTo(tmpFile); err != nil {
		writeError(w, http.StatusInternalServerError, "backup failed")
		return
	}
	f, err := os.Open(tmpFile)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to open backup file")
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to stat backup file")
		return
	}

	filename := "waymark-backup-" + time.Now().Format("2006-01-02") + ".db"
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	w.Header().Set("Content-Length", fmt.Sprintf("%d", st.Size()))
	w.Header().Set("Cache-Control", "no-store")
	_, _ = io.Copy(w, f)
}
