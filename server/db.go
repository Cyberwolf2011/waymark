package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type User struct {
	ID              string `json:"id"`
	Username        string `json:"username"`
	DisplayName     string `json:"display_name"`
	IsAdmin         bool   `json:"is_admin"`
	VaultSalt       string `json:"vault_salt,omitempty"`
	VaultCheckCT    string `json:"vault_check_ct,omitempty"`
	VaultCheckIV    string `json:"vault_check_iv,omitempty"`
	VaultIterations int    `json:"vault_iterations,omitempty"`
	CreatedAt       int64  `json:"created_at"`
}

type VaultMeta struct {
	Salt       string `json:"salt"`
	CheckCT    string `json:"check_ct"`
	CheckIV    string `json:"check_iv"`
	Iterations int    `json:"iterations"`
}

type InviteCode struct {
	Code        string `json:"code"`
	CreatedBy   string `json:"created_by,omitempty"`
	MaxUses     int    `json:"max_uses"`
	UsedCount   int    `json:"used_count"`
	GrantsAdmin bool   `json:"grants_admin"`
	ExpiresAt   *int64 `json:"expires_at,omitempty"`
	CreatedAt   int64  `json:"created_at"`
}

type EncryptedPoint struct {
	ID         int64  `json:"id"`
	UserID     string `json:"-"`
	ClientUID  string `json:"client_uid"`
	DeviceID   string `json:"device_id"`
	RecordedAt int64  `json:"recorded_at"`
	DayBucket  string `json:"day_bucket"`
	Ciphertext string `json:"ciphertext"`
	Nonce      string `json:"nonce"`
	CreatedAt  int64  `json:"created_at"`
}

type DaySummary struct {
	Day   string `json:"day"`
	Count int    `json:"count"`
}

type EncryptedPlace struct {
	ID         string `json:"id"`
	UserID     string `json:"-"`
	Ciphertext string `json:"ciphertext"`
	Nonce      string `json:"nonce"`
	CreatedAt  int64  `json:"created_at"`
	UpdatedAt  int64  `json:"updated_at"`
}

type EncryptedTrip struct {
	ID         string `json:"id"`
	UserID     string `json:"-"`
	StartDay   string `json:"start_day"`
	EndDay     string `json:"end_day"`
	Ciphertext string `json:"ciphertext"`
	Nonce      string `json:"nonce"`
	CreatedAt  int64  `json:"created_at"`
	UpdatedAt  int64  `json:"updated_at"`
}

type ServerStats struct {
	UsersCount  int   `json:"users_count"`
	PointsCount int64 `json:"points_count"`
	DaysCount   int   `json:"days_count"`
	PlacesCount int   `json:"places_count"`
	TripsCount  int   `json:"trips_count"`
}

var (
	ErrInvalidInvite = errors.New("invalid or expired invite code")
	ErrUsernameTaken = errors.New("username already taken")
	ErrNotFound      = errors.New("not found")
	ErrForbidden     = errors.New("forbidden")
)

type Store struct {
	db *sql.DB
}

func openStore(dbPath string) (*Store, error) {
	// Tuned for low-RAM servers & NAS devices (including Synology DS218+ Btrfs / Kernel 4.4)
	dsn := fmt.Sprintf(
		"file:%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(ON)&_pragma=synchronous(NORMAL)&_pragma=temp_store(MEMORY)&_pragma=cache_size(-16384)",
		dbPath,
	)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}

	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Ping() error {
	return s.db.Ping()
}

func (s *Store) Close() error {
	_, _ = s.db.Exec(`PRAGMA wal_checkpoint(TRUNCATE)`)
	return s.db.Close()
}

func (s *Store) BackupTo(destPath string) error {
	_, err := s.db.Exec(`VACUUM INTO ?`, destPath)
	return err
}

func (s *Store) migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id TEXT PRIMARY KEY,
		username TEXT UNIQUE NOT NULL,
		display_name TEXT NOT NULL,
		password_hash TEXT NOT NULL,
		is_admin INTEGER NOT NULL DEFAULT 0,
		vault_salt TEXT NOT NULL DEFAULT '',
		vault_check_ct TEXT NOT NULL DEFAULT '',
		vault_check_iv TEXT NOT NULL DEFAULT '',
		vault_iterations INTEGER NOT NULL DEFAULT 200000,
		created_at INTEGER NOT NULL
	);

	CREATE TABLE IF NOT EXISTS invite_codes (
		code TEXT PRIMARY KEY,
		created_by TEXT,
		max_uses INTEGER NOT NULL DEFAULT 1,
		used_count INTEGER NOT NULL DEFAULT 0,
		grants_admin INTEGER NOT NULL DEFAULT 0,
		expires_at INTEGER,
		created_at INTEGER NOT NULL
	);

	CREATE TABLE IF NOT EXISTS points (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		client_uid TEXT NOT NULL,
		device_id TEXT NOT NULL DEFAULT '',
		recorded_at INTEGER NOT NULL,
		day_bucket TEXT NOT NULL,
		ciphertext TEXT NOT NULL,
		nonce TEXT NOT NULL,
		created_at INTEGER NOT NULL,
		UNIQUE(user_id, client_uid)
	);

	CREATE INDEX IF NOT EXISTS idx_points_user_day ON points(user_id, day_bucket, recorded_at);
	CREATE INDEX IF NOT EXISTS idx_points_user_ts ON points(user_id, recorded_at, id);

	CREATE TABLE IF NOT EXISTS places (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		ciphertext TEXT NOT NULL,
		nonce TEXT NOT NULL,
		created_at INTEGER NOT NULL,
		updated_at INTEGER NOT NULL
	);

	CREATE INDEX IF NOT EXISTS idx_places_user ON places(user_id);

	CREATE TABLE IF NOT EXISTS trips (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		start_day TEXT NOT NULL,
		end_day TEXT NOT NULL,
		ciphertext TEXT NOT NULL,
		nonce TEXT NOT NULL,
		created_at INTEGER NOT NULL,
		updated_at INTEGER NOT NULL
	);

	CREATE INDEX IF NOT EXISTS idx_trips_user ON trips(user_id, start_day DESC);
	`
	_, err := s.db.Exec(schema)
	return err
}

func randomHex(nBytes int) string {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func generateReadableInviteCode() string {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	out := make([]byte, 8)
	for i := range b {
		out[i] = alphabet[int(b[i])%len(alphabet)]
	}
	return "WMK-" + string(out[:4]) + "-" + string(out[4:])
}

func (s *Store) CountUsers() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n)
	return n, err
}

func (s *Store) EnsureBootstrapInvite(configuredCode string) (string, bool, error) {
	userCount, err := s.CountUsers()
	if err != nil {
		return "", false, err
	}
	if userCount > 0 {
		return "", false, nil
	}

	var existingCode string
	err = s.db.QueryRow(`SELECT code FROM invite_codes WHERE grants_admin = 1 AND used_count < max_uses LIMIT 1`).Scan(&existingCode)
	if err == nil {
		return existingCode, false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", false, err
	}

	code := configuredCode
	if code == "" {
		code = generateReadableInviteCode()
	}
	now := time.Now().UnixMilli()
	_, err = s.db.Exec(
		`INSERT OR IGNORE INTO invite_codes (code, created_by, max_uses, used_count, grants_admin, expires_at, created_at)
		 VALUES (?, NULL, 1, 0, 1, NULL, ?)`,
		code, now,
	)
	if err != nil {
		return "", false, err
	}
	return code, true, nil
}

func (s *Store) GetBootstrapInviteIfNoUsers() (string, error) {
	count, err := s.CountUsers()
	if err != nil {
		return "", err
	}
	if count > 0 {
		return "", nil
	}
	var code string
	err = s.db.QueryRow(`SELECT code FROM invite_codes WHERE grants_admin = 1 AND used_count < max_uses ORDER BY created_at DESC LIMIT 1`).Scan(&code)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return code, err
}

func (s *Store) CreateInvite(createdBy, customCode string, maxUses int, grantsAdmin bool, expiresAt *int64) (*InviteCode, error) {
	if maxUses <= 0 {
		maxUses = 1
	}
	code := strings.TrimSpace(customCode)
	if code == "" {
		code = generateReadableInviteCode()
	}
	now := time.Now().UnixMilli()
	var cb any
	if createdBy != "" {
		cb = createdBy
	}
	var exp any
	if expiresAt != nil {
		exp = *expiresAt
	}
	ga := 0
	if grantsAdmin {
		ga = 1
	}
	_, err := s.db.Exec(
		`INSERT INTO invite_codes (code, created_by, max_uses, used_count, grants_admin, expires_at, created_at)
		 VALUES (?, ?, ?, 0, ?, ?, ?)`,
		code, cb, maxUses, ga, exp, now,
	)
	if err != nil {
		return nil, err
	}
	return &InviteCode{
		Code:        code,
		CreatedBy:   createdBy,
		MaxUses:     maxUses,
		UsedCount:   0,
		GrantsAdmin: grantsAdmin,
		ExpiresAt:   expiresAt,
		CreatedAt:   now,
	}, nil
}

func (s *Store) ListInvites() ([]InviteCode, error) {
	rows, err := s.db.Query(`SELECT code, COALESCE(created_by, ''), max_uses, used_count, grants_admin, expires_at, created_at FROM invite_codes ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	invites := make([]InviteCode, 0)
	for rows.Next() {
		var inv InviteCode
		var ga int
		var exp sql.NullInt64
		if err := rows.Scan(&inv.Code, &inv.CreatedBy, &inv.MaxUses, &inv.UsedCount, &ga, &exp, &inv.CreatedAt); err != nil {
			return nil, err
		}
		inv.GrantsAdmin = ga != 0
		if exp.Valid {
			v := exp.Int64
			inv.ExpiresAt = &v
		}
		invites = append(invites, inv)
	}
	return invites, rows.Err()
}

func (s *Store) DeleteInvite(code string) (bool, error) {
	res, err := s.db.Exec(`DELETE FROM invite_codes WHERE code = ?`, code)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (s *Store) RegisterUser(username, displayName, passwordHash, inviteCode string) (*User, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	now := time.Now().UnixMilli()

	var maxUses, usedCount, grantsAdmin int
	var expiresAt sql.NullInt64
	err = tx.QueryRow(
		`SELECT max_uses, used_count, grants_admin, expires_at FROM invite_codes WHERE code = ?`,
		inviteCode,
	).Scan(&maxUses, &usedCount, &grantsAdmin, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrInvalidInvite
	}
	if err != nil {
		return nil, err
	}
	if usedCount >= maxUses {
		return nil, ErrInvalidInvite
	}
	if expiresAt.Valid && now > expiresAt.Int64 {
		return nil, ErrInvalidInvite
	}

	var existing int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM users WHERE username = ?`, username).Scan(&existing); err != nil {
		return nil, err
	}
	if existing > 0 {
		return nil, ErrUsernameTaken
	}

	var totalUsers int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&totalUsers); err != nil {
		return nil, err
	}
	isAdmin := grantsAdmin != 0 || totalUsers == 0
	isAdminInt := 0
	if isAdmin {
		isAdminInt = 1
	}

	userID := randomHex(16)
	_, err = tx.Exec(
		`INSERT INTO users (id, username, display_name, password_hash, is_admin, created_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		userID, username, displayName, passwordHash, isAdminInt, now,
	)
	if err != nil {
		return nil, err
	}

	if _, err := tx.Exec(`UPDATE invite_codes SET used_count = used_count + 1 WHERE code = ?`, inviteCode); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &User{
		ID:          userID,
		Username:    username,
		DisplayName: displayName,
		IsAdmin:     isAdmin,
		CreatedAt:   now,
	}, nil
}

func (s *Store) CreateInitialAdminWeb(username, displayName, passwordHash string) (*User, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var count int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&count); err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, ErrForbidden
	}

	now := time.Now().UnixMilli()
	userID := randomHex(16)
	_, err = tx.Exec(
		`INSERT INTO users (id, username, display_name, password_hash, is_admin, created_at)
		 VALUES (?, ?, ?, ?, 1, ?)`,
		userID, username, displayName, passwordHash, now,
	)
	if err != nil {
		return nil, err
	}
	_, _ = tx.Exec(`UPDATE invite_codes SET used_count = max_uses WHERE grants_admin = 1`)

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return &User{
		ID:          userID,
		Username:    username,
		DisplayName: displayName,
		IsAdmin:     true,
		CreatedAt:   now,
	}, nil
}

func (s *Store) GetUserByUsername(username string) (*User, string, error) {
	var u User
	var hash string
	var isAdmin int
	err := s.db.QueryRow(
		`SELECT id, username, display_name, password_hash, is_admin, vault_salt, vault_check_ct, vault_check_iv, vault_iterations, created_at
		 FROM users WHERE username = ?`,
		username,
	).Scan(&u.ID, &u.Username, &u.DisplayName, &hash, &isAdmin, &u.VaultSalt, &u.VaultCheckCT, &u.VaultCheckIV, &u.VaultIterations, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", ErrNotFound
	}
	if err != nil {
		return nil, "", err
	}
	u.IsAdmin = isAdmin != 0
	return &u, hash, nil
}

func (s *Store) GetUserByID(userID string) (*User, error) {
	var u User
	var isAdmin int
	err := s.db.QueryRow(
		`SELECT id, username, display_name, is_admin, vault_salt, vault_check_ct, vault_check_iv, vault_iterations, created_at
		 FROM users WHERE id = ?`,
		userID,
	).Scan(&u.ID, &u.Username, &u.DisplayName, &isAdmin, &u.VaultSalt, &u.VaultCheckCT, &u.VaultCheckIV, &u.VaultIterations, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	u.IsAdmin = isAdmin != 0
	return &u, nil
}

func (s *Store) ListAllUsers() ([]User, error) {
	rows, err := s.db.Query(
		`SELECT id, username, display_name, is_admin, vault_salt, vault_check_ct, vault_check_iv, vault_iterations, created_at
		 FROM users ORDER BY username ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]User, 0)
	for rows.Next() {
		var u User
		var isAdmin int
		if err := rows.Scan(&u.ID, &u.Username, &u.DisplayName, &isAdmin, &u.VaultSalt, &u.VaultCheckCT, &u.VaultCheckIV, &u.VaultIterations, &u.CreatedAt); err != nil {
			return nil, err
		}
		u.IsAdmin = isAdmin != 0
		users = append(users, u)
	}
	return users, rows.Err()
}

func (s *Store) SetVaultMeta(userID string, v VaultMeta) error {
	res, err := s.db.Exec(
		`UPDATE users SET vault_salt = ?, vault_check_ct = ?, vault_check_iv = ?, vault_iterations = ? WHERE id = ?`,
		v.Salt, v.CheckCT, v.CheckIV, v.Iterations, userID,
	)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) ResetUserPassword(username, newPasswordHash string) error {
	res, err := s.db.Exec(`UPDATE users SET password_hash = ? WHERE username = ?`, newPasswordHash, strings.ToLower(strings.TrimSpace(username)))
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) ResetUserPasswordByID(userID, newPasswordHash string) error {
	res, err := s.db.Exec(`UPDATE users SET password_hash = ? WHERE id = ?`, newPasswordHash, userID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) SetUserAdmin(targetUserID string, isAdmin bool) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if !isAdmin {
		var otherAdmins int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM users WHERE is_admin = 1 AND id != ?`, targetUserID).Scan(&otherAdmins); err != nil {
			return err
		}
		if otherAdmins == 0 {
			return fmt.Errorf("at least one admin must remain")
		}
	}

	val := 0
	if isAdmin {
		val = 1
	}
	res, err := tx.Exec(`UPDATE users SET is_admin = ? WHERE id = ?`, val, targetUserID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return tx.Commit()
}

func (s *Store) DeleteUserByID(targetUserID string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var isAdmin int
	err = tx.QueryRow(`SELECT is_admin FROM users WHERE id = ?`, targetUserID).Scan(&isAdmin)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if isAdmin != 0 {
		var otherAdmins int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM users WHERE is_admin = 1 AND id != ?`, targetUserID).Scan(&otherAdmins); err != nil {
			return err
		}
		if otherAdmins == 0 {
			return fmt.Errorf("cannot delete the last admin account")
		}
	}

	if _, err := tx.Exec(`DELETE FROM users WHERE id = ?`, targetUserID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) InsertPointsBatch(userID string, pts []EncryptedPoint) (inserted int, duplicates int, err error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, 0, err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(
		`INSERT OR IGNORE INTO points (user_id, client_uid, device_id, recorded_at, day_bucket, ciphertext, nonce, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
	)
	if err != nil {
		return 0, 0, err
	}
	defer stmt.Close()

	now := time.Now().UnixMilli()
	for _, p := range pts {
		res, err := stmt.Exec(userID, p.ClientUID, p.DeviceID, p.RecordedAt, p.DayBucket, p.Ciphertext, p.Nonce, now)
		if err != nil {
			return 0, 0, err
		}
		n, _ := res.RowsAffected()
		if n > 0 {
			inserted++
		} else {
			duplicates++
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, 0, err
	}
	return inserted, duplicates, nil
}

func (s *Store) ListDaysForUser(userID string) ([]DaySummary, error) {
	rows, err := s.db.Query(
		`SELECT day_bucket, COUNT(*) FROM points WHERE user_id = ? GROUP BY day_bucket ORDER BY day_bucket DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]DaySummary, 0)
	for rows.Next() {
		var d DaySummary
		if err := rows.Scan(&d.Day, &d.Count); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *Store) ListPoints(userID, fromDay, toDay string, afterTs, afterID int64, limit int) ([]EncryptedPoint, bool, error) {
	if limit <= 0 || limit > 10000 {
		limit = 2000
	}
	query := `SELECT id, user_id, client_uid, device_id, recorded_at, day_bucket, ciphertext, nonce, created_at
	          FROM points WHERE user_id = ?`
	args := []any{userID}

	if fromDay != "" {
		query += ` AND day_bucket >= ?`
		args = append(args, fromDay)
	}
	if toDay != "" {
		query += ` AND day_bucket <= ?`
		args = append(args, toDay)
	}
	if afterTs > 0 {
		query += ` AND (recorded_at > ? OR (recorded_at = ? AND id > ?))`
		args = append(args, afterTs, afterTs, afterID)
	} else if afterID > 0 {
		query += ` AND id > ?`
		args = append(args, afterID)
	}
	query += ` ORDER BY recorded_at ASC, id ASC LIMIT ?`
	args = append(args, limit+1)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()

	out := make([]EncryptedPoint, 0)
	for rows.Next() {
		var p EncryptedPoint
		if err := rows.Scan(&p.ID, &p.UserID, &p.ClientUID, &p.DeviceID, &p.RecordedAt, &p.DayBucket, &p.Ciphertext, &p.Nonce, &p.CreatedAt); err != nil {
			return nil, false, err
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	hasMore := false
	if len(out) > limit {
		hasMore = true
		out = out[:limit]
	}
	return out, hasMore, nil
}

func (s *Store) DeletePoint(userID string, id int64) (bool, error) {
	res, err := s.db.Exec(`DELETE FROM points WHERE id = ? AND user_id = ?`, id, userID)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (s *Store) DeleteDay(userID, dayBucket string) (int64, error) {
	res, err := s.db.Exec(`DELETE FROM points WHERE user_id = ? AND day_bucket = ?`, userID, dayBucket)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (s *Store) ListPlaces(userID string) ([]EncryptedPlace, error) {
	rows, err := s.db.Query(
		`SELECT id, user_id, ciphertext, nonce, created_at, updated_at FROM places WHERE user_id = ? ORDER BY created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]EncryptedPlace, 0)
	for rows.Next() {
		var p EncryptedPlace
		if err := rows.Scan(&p.ID, &p.UserID, &p.Ciphertext, &p.Nonce, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) CreatePlace(userID, ciphertext, nonce string) (*EncryptedPlace, error) {
	now := time.Now().UnixMilli()
	p := &EncryptedPlace{
		ID:         randomHex(12),
		UserID:     userID,
		Ciphertext: ciphertext,
		Nonce:      nonce,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	_, err := s.db.Exec(
		`INSERT INTO places (id, user_id, ciphertext, nonce, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
		p.ID, p.UserID, p.Ciphertext, p.Nonce, p.CreatedAt, p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Store) UpdatePlace(userID, placeID, ciphertext, nonce string) (*EncryptedPlace, error) {
	now := time.Now().UnixMilli()
	res, err := s.db.Exec(
		`UPDATE places SET ciphertext = ?, nonce = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
		ciphertext, nonce, now, placeID, userID,
	)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, ErrNotFound
	}
	var p EncryptedPlace
	err = s.db.QueryRow(
		`SELECT id, user_id, ciphertext, nonce, created_at, updated_at FROM places WHERE id = ? AND user_id = ?`,
		placeID, userID,
	).Scan(&p.ID, &p.UserID, &p.Ciphertext, &p.Nonce, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *Store) DeletePlace(userID, placeID string) (bool, error) {
	res, err := s.db.Exec(`DELETE FROM places WHERE id = ? AND user_id = ?`, placeID, userID)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (s *Store) ListTrips(userID string) ([]EncryptedTrip, error) {
	rows, err := s.db.Query(
		`SELECT id, user_id, start_day, end_day, ciphertext, nonce, created_at, updated_at FROM trips WHERE user_id = ? ORDER BY start_day DESC, created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]EncryptedTrip, 0)
	for rows.Next() {
		var t EncryptedTrip
		if err := rows.Scan(&t.ID, &t.UserID, &t.StartDay, &t.EndDay, &t.Ciphertext, &t.Nonce, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) CreateTrip(userID, startDay, endDay, ciphertext, nonce string) (*EncryptedTrip, error) {
	now := time.Now().UnixMilli()
	tr := &EncryptedTrip{
		ID:         randomHex(12),
		UserID:     userID,
		StartDay:   startDay,
		EndDay:     endDay,
		Ciphertext: ciphertext,
		Nonce:      nonce,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	_, err := s.db.Exec(
		`INSERT INTO trips (id, user_id, start_day, end_day, ciphertext, nonce, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		tr.ID, tr.UserID, tr.StartDay, tr.EndDay, tr.Ciphertext, tr.Nonce, tr.CreatedAt, tr.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return tr, nil
}

func (s *Store) UpdateTrip(userID, tripID, startDay, endDay, ciphertext, nonce string) (*EncryptedTrip, error) {
	now := time.Now().UnixMilli()
	res, err := s.db.Exec(
		`UPDATE trips SET start_day = ?, end_day = ?, ciphertext = ?, nonce = ?, updated_at = ? WHERE id = ? AND user_id = ?`,
		startDay, endDay, ciphertext, nonce, now, tripID, userID,
	)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, ErrNotFound
	}
	var tr EncryptedTrip
	err = s.db.QueryRow(
		`SELECT id, user_id, start_day, end_day, ciphertext, nonce, created_at, updated_at FROM trips WHERE id = ? AND user_id = ?`,
		tripID, userID,
	).Scan(&tr.ID, &tr.UserID, &tr.StartDay, &tr.EndDay, &tr.Ciphertext, &tr.Nonce, &tr.CreatedAt, &tr.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &tr, nil
}

func (s *Store) DeleteTrip(userID, tripID string) (bool, error) {
	res, err := s.db.Exec(`DELETE FROM trips WHERE id = ? AND user_id = ?`, tripID, userID)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (s *Store) GetServerStats() (*ServerStats, error) {
	var st ServerStats
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&st.UsersCount); err != nil {
		return nil, err
	}
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM points`).Scan(&st.PointsCount); err != nil {
		return nil, err
	}
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM (SELECT DISTINCT user_id, day_bucket FROM points)`).Scan(&st.DaysCount); err != nil {
		return nil, err
	}
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM places`).Scan(&st.PlacesCount); err != nil {
		return nil, err
	}
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM trips`).Scan(&st.TripsCount); err != nil {
		return nil, err
	}
	return &st, nil
}
