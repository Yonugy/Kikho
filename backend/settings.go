package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"
)

// Profile visibility choices (2026-12, migration 00005). Who can open
// your /u/username page and see your stats.
const (
	visibilityEveryone = "everyone" // anyone with the link
	visibilityFriends  = "friends"  // accepted friends only (new accounts)
	visibilityOnlyMe   = "only_me"  // nobody but you
)

func validVisibility(v string) bool {
	return v == visibilityEveryone || v == visibilityFriends || v == visibilityOnlyMe
}

type settingsResponse struct {
	Username string `json:"username"`
	// PublicProfile is kept for older clients. It is true only when
	// ProfileVisibility is "everyone".
	PublicProfile     bool   `json:"public_profile"`
	ProfileVisibility string `json:"profile_visibility"`
	// MemberSince ("2006-01-02", same format as publicProfileResponse's
	// own field below) was added for the authenticated "Profile" tab --
	// that tab shows you your own username/member-since/stats regardless
	// of whether public_profile is on, so it can't be sourced from
	// handlePublicProfile (which 404s while private -- that's the whole
	// point of the flag). Settings was the natural place to add it since
	// it's already the one endpoint returning your own account-identity
	// fields, not a new one-off endpoint just for this.
	MemberSince string `json:"member_since"`
	// Added 2026-11 for the Account section of the web Settings page.
	// PendingEmail is the address a not-yet-confirmed "change email" is
	// waiting on, or null.
	Email         string  `json:"email"`
	EmailVerified bool    `json:"email_verified"`
	PendingEmail  *string `json:"pending_email"`
}

// loadSettings reads everything settingsResponse carries for one user.
func (s *Server) loadSettings(r *http.Request, userID int64) (settingsResponse, error) {
	var resp settingsResponse
	var createdAt time.Time
	var verifiedAt sql.NullTime
	err := s.DB.QueryRowContext(r.Context(),
		`SELECT username, public_profile, profile_visibility, created_at, email, email_verified_at FROM users WHERE id = $1`, userID,
	).Scan(&resp.Username, &resp.PublicProfile, &resp.ProfileVisibility, &createdAt, &resp.Email, &verifiedAt)
	if err != nil {
		return resp, err
	}
	resp.MemberSince = createdAt.Format("2006-01-02")
	resp.EmailVerified = verifiedAt.Valid

	var pending sql.NullString
	err = s.DB.QueryRowContext(r.Context(),
		`SELECT new_email FROM email_tokens
		 WHERE user_id = $1 AND purpose = $2 AND used_at IS NULL AND expires_at > now()
		 ORDER BY created_at DESC LIMIT 1`,
		userID, purposeChangeEmail,
	).Scan(&pending)
	if err != nil && err != sql.ErrNoRows {
		return resp, err
	}
	if pending.Valid {
		resp.PendingEmail = &pending.String
	}
	return resp, nil
}

// handleGetSettings serves GET /v1/me/settings. Originally just the one
// opt-in flag; a natural home for future account settings (excluded-apps
// sync between agent and dashboard, notification prefs, etc. -- see the
// design doc's "polish" milestone) rather than inventing a new endpoint
// each time one shows up -- member_since (see its own comment) is the
// first thing to actually land there.
func (s *Server) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(userIDKey).(int64)
	resp, err := s.loadSettings(r, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load settings")
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

type patchSettingsRequest struct {
	ProfileVisibility *string `json:"profile_visibility"`
	// Older clients still send the on/off switch: true means
	// "everyone", false means "only_me".
	PublicProfile *bool `json:"public_profile"`
}

// handlePatchSettings serves PATCH /v1/me/settings. Fields are pointers
// so an omitted field is distinguishable from an explicit value.
func (s *Server) handlePatchSettings(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(userIDKey).(int64)

	var req patchSettingsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	var visibility string
	switch {
	case req.ProfileVisibility != nil && req.PublicProfile != nil:
		writeErrorCode(w, http.StatusBadRequest, codeValidation, "Send profile_visibility or public_profile, not both.")
		return
	case req.ProfileVisibility != nil:
		visibility = *req.ProfileVisibility
		if !validVisibility(visibility) {
			writeErrorCode(w, http.StatusBadRequest, codeValidation, "profile_visibility must be everyone, friends or only_me.")
			return
		}
	case req.PublicProfile != nil:
		visibility = visibilityOnlyMe
		if *req.PublicProfile {
			visibility = visibilityEveryone
		}
	default:
		writeErrorCode(w, http.StatusBadRequest, codeValidation, "profile_visibility is required")
		return
	}
	// Letting anyone else see the profile needs a verified email
	// (2026-11). "Only me" is always allowed.
	if verified, _ := r.Context().Value(userVerifiedKey).(bool); visibility != visibilityOnlyMe && !verified {
		writeErrorCode(w, http.StatusForbidden, codeEmailNotVerified, "Verify your email before letting others see your profile.")
		return
	}

	if _, err := s.DB.ExecContext(r.Context(),
		`UPDATE users SET profile_visibility = $1, public_profile = ($1 = 'everyone') WHERE id = $2`, visibility, userID,
	); err != nil {
		writeError(w, http.StatusInternalServerError, "could not update settings")
		return
	}

	resp, err := s.loadSettings(r, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load settings")
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

type publicProfileResponse struct {
	Username        string `json:"username"`
	MemberSince     string `json:"member_since"` // "2006-01-02"
	TotalKeystrokes int    `json:"total_keystrokes"`
	TotalClicks     int    `json:"total_clicks"`
	ActiveMinutes   int    `json:"active_minutes"`
	CurrentStreak   int    `json:"current_streak"`
	LongestStreak   int    `json:"longest_streak"`
	// Visibility is the owner's setting, so the owner's own view can say
	// who else sees the page. Restricted is false here.
	Visibility string `json:"visibility"`
	Restricted bool   `json:"restricted"`
	// Activity is the last publicProfileActivityDays days of daily
	// keystroke totals for the calendar on /u/:username. Days with no
	// activity have no entry. Still no per-key or per-app data on the
	// public page, only the same all-time totals the Profile tab shows.
	Activity []publicActivityDay `json:"activity"`
}

type publicActivityDay struct {
	Date            string `json:"date"`
	TotalKeystrokes int    `json:"total_keystrokes"`
	// Clicks let the calendar mark days that count toward the streak but
	// had no keystrokes, so the streak and the calendar agree.
	TotalClicks int `json:"total_clicks"`
}

// restrictedProfileResponse is what someone who may not see the stats
// gets: the username and join date only, like a private Instagram page.
// Visibility tells the page which line to show ("only friends can see
// this" or "this profile is private").
type restrictedProfileResponse struct {
	Username    string `json:"username"`
	MemberSince string `json:"member_since"`
	Visibility  string `json:"visibility"`
	Restricted  bool   `json:"restricted"` // always true
}

// Matches the 90-day window the dashboard's Heatmap component draws.
const publicProfileActivityDays = 90

// handlePublicProfile serves GET /v1/users/{username}/public-profile.
// Signing in is optional (2026-12): the page is reachable by a shareable
// link from someone who isn't signed in, and a signed-in visitor may see
// more. Who sees the stats:
//   - the owner, always
//   - anyone, when the owner chose "everyone"
//   - accepted friends, when the owner chose "friends"
//
// Everyone else gets 200 with only the username and join date (like a
// private Instagram page). An owner whose email isn't verified shows as
// "only_me" to others, a second lock behind handlePatchSettings. An
// unknown username is 404.
func (s *Server) handlePublicProfile(w http.ResponseWriter, r *http.Request) {
	username := r.PathValue("username")

	var userID int64
	var memberSince time.Time
	var visibility string
	var verified bool
	err := s.DB.QueryRowContext(r.Context(),
		`SELECT id, created_at, profile_visibility, email_verified_at IS NOT NULL FROM users WHERE username = $1`, username,
	).Scan(&userID, &memberSince, &visibility, &verified)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "no profile for that username")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load profile")
		return
	}

	viewer, signedIn := s.viewerID(r)
	isOwner := signedIn && viewer == userID
	shown := visibility
	if !verified && !isOwner {
		shown = visibilityOnlyMe
	}
	allowed := isOwner || shown == visibilityEveryone
	if !allowed && shown == visibilityFriends && signedIn {
		var friends bool
		if err := s.DB.QueryRowContext(r.Context(),
			`SELECT EXISTS (SELECT 1 FROM friendships WHERE status = 'accepted'
			   AND ((requester_id = $1 AND addressee_id = $2) OR (requester_id = $2 AND addressee_id = $1)))`,
			viewer, userID,
		).Scan(&friends); err != nil {
			writeError(w, http.StatusInternalServerError, "could not load profile")
			return
		}
		allowed = friends
	}
	if !allowed {
		writeJSON(w, http.StatusOK, restrictedProfileResponse{
			Username:    username,
			MemberSince: memberSince.Format("2006-01-02"),
			Visibility:  shown,
			Restricted:  true,
		})
		return
	}

	resp := publicProfileResponse{
		Username:    username,
		MemberSince: memberSince.Format("2006-01-02"),
		Visibility:  shown,
		Activity:    []publicActivityDay{},
	}

	if err := s.DB.QueryRowContext(r.Context(),
		`SELECT COALESCE(SUM(total_keystrokes), 0), COALESCE(SUM(total_clicks), 0), COALESCE(SUM(active_minutes), 0)
		 FROM daily_rollups WHERE user_id = $1`, userID,
	).Scan(&resp.TotalKeystrokes, &resp.TotalClicks, &resp.ActiveMinutes); err != nil {
		writeError(w, http.StatusInternalServerError, "could not load profile stats")
		return
	}

	// No streaks row yet (never had an active day) just leaves these at
	// zero -- same "ignore the no-rows case" pattern handleMeStats uses.
	var lastActive *string
	_ = s.DB.QueryRowContext(r.Context(),
		`SELECT current_streak, longest_streak, last_active_date::text FROM streaks WHERE user_id = $1`, userID,
	).Scan(&resp.CurrentStreak, &resp.LongestStreak, &lastActive)
	resp.CurrentStreak = effectiveCurrentStreak(resp.CurrentStreak, lastActive, clientToday(r))

	since := time.Now().UTC().AddDate(0, 0, -publicProfileActivityDays)
	rows, err := s.DB.QueryContext(r.Context(),
		`SELECT date, total_keystrokes, total_clicks FROM daily_rollups
		 WHERE user_id = $1 AND date >= $2 ORDER BY date`,
		userID, since.Format("2006-01-02"),
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load profile activity")
		return
	}
	defer rows.Close()
	for rows.Next() {
		var d publicActivityDay
		var date time.Time
		if err := rows.Scan(&date, &d.TotalKeystrokes, &d.TotalClicks); err != nil {
			writeError(w, http.StatusInternalServerError, "could not read profile activity")
			return
		}
		d.Date = date.Format("2006-01-02")
		resp.Activity = append(resp.Activity, d)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, "could not read profile activity")
		return
	}

	writeJSON(w, http.StatusOK, resp)
}
