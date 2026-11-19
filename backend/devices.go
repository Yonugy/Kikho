package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type registerDeviceRequest struct {
	Name     string `json:"name"`
	Platform string `json:"platform"`
}

type registerDeviceResponse struct {
	DeviceID    int64  `json:"device_id"`
	DeviceToken string `json:"device_token"`
}

// handleRegisterDevice ties a new device to the authenticated user and
// hands back an opaque device_token. The agent stores that token and uses
// it (not the user's login JWT) to authenticate /v1/ingest/batch calls.
func (s *Server) handleRegisterDevice(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(userIDKey).(int64)

	var req registerDeviceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if req.Name == "" {
		req.Name = "unnamed device"
	}
	if req.Platform == "" {
		req.Platform = "unknown"
	}

	deviceToken, err := randomToken(32)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not generate device token")
		return
	}

	var deviceID int64
	err = s.DB.QueryRowContext(r.Context(),
		`INSERT INTO devices (user_id, name, platform, device_token) VALUES ($1, $2, $3, $4) RETURNING id`,
		userID, req.Name, req.Platform, deviceToken,
	).Scan(&deviceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not register device")
		return
	}

	writeJSON(w, http.StatusCreated, registerDeviceResponse{DeviceID: deviceID, DeviceToken: deviceToken})
}

func randomToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

type deviceCtxKey string

const (
	deviceIDKey     deviceCtxKey = "device_id"
	deviceUserIDKey deviceCtxKey = "device_user_id"
)

// requireDevice wraps a handler so it only runs for requests carrying a
// valid "Authorization: Bearer <device_token>" header from
// handleRegisterDevice, and exposes the device's id and owning user's id in
// the request context. A device the user removed (revoked_at set, see
// handleRemoveDevice) is refused exactly like an unknown token.
func (s *Server) requireDevice(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			writeError(w, http.StatusUnauthorized, "missing bearer device token")
			return
		}
		deviceToken := strings.TrimPrefix(authHeader, "Bearer ")

		var deviceID, userID int64
		err := s.DB.QueryRowContext(r.Context(),
			`UPDATE devices SET last_seen_at = now() WHERE device_token = $1 AND revoked_at IS NULL RETURNING id, user_id`,
			deviceToken,
		).Scan(&deviceID, &userID)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "invalid device token")
			return
		}

		ctx := context.WithValue(r.Context(), deviceIDKey, deviceID)
		ctx = context.WithValue(ctx, deviceUserIDKey, userID)
		next(w, r.WithContext(ctx))
	}
}

type deviceEntry struct {
	ID         int64   `json:"id"`
	Name       string  `json:"name"`
	Platform   string  `json:"platform"`
	LastSeenAt *string `json:"last_seen_at"` // RFC 3339, null if it never synced
}

// handleListDevices serves GET /v1/me/devices: the computers currently
// allowed to upload counts to this account, most recently seen first.
// Removed devices are not listed.
func (s *Server) handleListDevices(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(userIDKey).(int64)

	rows, err := s.DB.QueryContext(r.Context(),
		`SELECT id, name, platform, last_seen_at FROM devices
		 WHERE user_id = $1 AND revoked_at IS NULL
		 ORDER BY last_seen_at DESC NULLS LAST, id DESC`,
		userID,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load devices")
		return
	}
	defer rows.Close()

	result := []deviceEntry{}
	for rows.Next() {
		var d deviceEntry
		var lastSeen sql.NullTime
		if err := rows.Scan(&d.ID, &d.Name, &d.Platform, &lastSeen); err != nil {
			writeError(w, http.StatusInternalServerError, "could not read devices")
			return
		}
		if lastSeen.Valid {
			v := lastSeen.Time.UTC().Format(time.RFC3339)
			d.LastSeenAt = &v
		}
		result = append(result, d)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "could not read devices")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// handleRemoveDevice serves DELETE /v1/me/devices/{id}. The device's
// token is switched off (revoked_at), so that computer can no longer
// upload. The row and everything it already uploaded stay: deleting the
// row would also delete its per-minute history through the foreign key,
// while the daily totals built from it stayed, leaving the two out of
// step. The app on that computer keeps counting locally and shows a
// sync error until someone signs in on it again, which registers it as
// a new device.
func (s *Server) handleRemoveDevice(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(userIDKey).(int64)
	deviceID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeErrorCode(w, http.StatusBadRequest, codeValidation, "invalid device id")
		return
	}

	result, err := s.DB.ExecContext(r.Context(),
		`UPDATE devices SET revoked_at = now() WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL`,
		deviceID, userID,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not remove device")
		return
	}
	if n, _ := result.RowsAffected(); n == 0 {
		writeError(w, http.StatusNotFound, "no such device")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "removed"})
}
