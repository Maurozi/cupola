package handlers

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"cupola/backend/internal/calendar"
)

// GetCalendarEntries handles GET /api/calendar/entries?from=&to=&type=&realm=.
func (a *API) GetCalendarEntries(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var filter calendar.ListFilter
	filter.Type = q.Get("type")
	filter.Realm = q.Get("realm")

	if fromStr := strings.TrimSpace(q.Get("from")); fromStr != "" {
		t, err := time.Parse(time.RFC3339, fromStr)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid 'from' timestamp (expected RFC3339)")
			return
		}
		filter.From = &t
	}
	if toStr := strings.TrimSpace(q.Get("to")); toStr != "" {
		t, err := time.Parse(time.RFC3339, toStr)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid 'to' timestamp (expected RFC3339)")
			return
		}
		filter.To = &t
	}

	entries, err := a.calendar.ListPublic(r.Context(), filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"entries": entries})
}

// GetCalendarEntry handles GET /api/calendar/entries/{id}.
func (a *API) GetCalendarEntry(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "Invalid entry id")
		return
	}
	entry, err := a.calendar.GetPublic(r.Context(), id)
	if err != nil {
		if errors.Is(err, calendar.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Calendar entry not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, entry)
}

// GetCalendarFeedICS handles GET /api/calendar/feed.ics?type=&realm=.
func (a *API) GetCalendarFeedICS(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := calendar.ListFilter{
		Type:  q.Get("type"),
		Realm: q.Get("realm"),
	}
	entries, err := a.calendar.ListPublic(r.Context(), filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	calName := "World of Tanks Calendar"
	if filter.Realm != "" {
		calName += " (" + strings.ToUpper(filter.Realm) + ")"
	}
	ics := calendar.BuildFeedICS(entries, calName)
	sum := sha256.Sum256([]byte(ics))
	etag := `"` + hex.EncodeToString(sum[:8]) + `"`

	if match := r.Header.Get("If-None-Match"); match != "" && match == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}

	w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
	w.Header().Set("Content-Disposition", `inline; filename="wot-calendar.ics"`)
	w.Header().Set("Cache-Control", "public, max-age=300")
	w.Header().Set("ETag", etag)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(ics))
}

// GetCalendarEntryICS handles GET /api/calendar/entries/{id}/event.ics.
func (a *API) GetCalendarEntryICS(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "Invalid entry id")
		return
	}
	entry, err := a.calendar.GetPublic(r.Context(), id)
	if err != nil {
		if errors.Is(err, calendar.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Calendar entry not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	ics := calendar.BuildEntryICS(*entry)
	w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="wot-event-`+strconv.FormatInt(entry.ID, 10)+`.ics"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(ics))
}

// GetAdminCalendarStatus handles GET /api/admin/calendar/status.
func (a *API) GetAdminCalendarStatus(w http.ResponseWriter, r *http.Request) {
	err := a.authorizeAdminRequest(r)
	writeJSON(w, http.StatusOK, map[string]bool{"isAdmin": err == nil})
}

// GetAdminCalendarEntries handles GET /api/admin/calendar/entries?status=&type=&realm=.
func (a *API) GetAdminCalendarEntries(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w, r) {
		return
	}
	q := r.URL.Query()
	entries, err := a.calendar.ListAdmin(r.Context(), calendar.ListFilter{
		Status: q.Get("status"),
		Type:   q.Get("type"),
		Realm:  q.Get("realm"),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"entries": entries})
}

// CreateAdminCalendarEntry handles POST /api/admin/calendar/entries.
func (a *API) CreateAdminCalendarEntry(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w, r) {
		return
	}
	var input calendar.EntryInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	created, err := a.calendar.Create(r.Context(), input)
	if err != nil {
		if errors.Is(err, calendar.ErrValidation) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// UpdateAdminCalendarEntry handles PUT /api/admin/calendar/entries/{id}.
func (a *API) UpdateAdminCalendarEntry(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w, r) {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "Invalid entry id")
		return
	}
	var input calendar.EntryInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	updated, err := a.calendar.Update(r.Context(), id, input)
	if err != nil {
		if errors.Is(err, calendar.ErrValidation) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if errors.Is(err, calendar.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Calendar entry not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

// DeleteAdminCalendarEntry handles DELETE /api/admin/calendar/entries/{id}.
func (a *API) DeleteAdminCalendarEntry(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w, r) {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "Invalid entry id")
		return
	}
	if err := a.calendar.Delete(r.Context(), id); err != nil {
		if errors.Is(err, calendar.ErrNotFound) {
			writeError(w, http.StatusNotFound, "Calendar entry not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

// SyncAdminCalendarEU handles POST /api/admin/calendar/sync.
func (a *API) SyncAdminCalendarEU(w http.ResponseWriter, r *http.Request) {
	if !a.requireAdmin(w, r) {
		return
	}
	changed, err := a.calendar.SyncEUPortal(r.Context(), calendar.NewIngestor())
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"synced": changed})
}

func (a *API) authorizeAdminRequest(r *http.Request) error {
	apiKey := strings.TrimSpace(r.Header.Get("X-Admin-Key"))
	authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
	token := ""
	if strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
		token = strings.TrimSpace(authHeader[7:])
	}
	realm := strings.TrimSpace(r.Header.Get("X-WG-Realm"))
	accountID, _ := strconv.ParseInt(strings.TrimSpace(r.Header.Get("X-WG-Account-Id")), 10, 64)
	return a.calendar.AuthorizeAdmin(r.Context(), realm, accountID, token, apiKey)
}

func (a *API) requireAdmin(w http.ResponseWriter, r *http.Request) bool {
	err := a.authorizeAdminRequest(r)
	if err == nil {
		return true
	}
	if errors.Is(err, calendar.ErrForbidden) {
		writeError(w, http.StatusForbidden, "Admin access required")
		return false
	}
	if errors.Is(err, calendar.ErrUnauthorized) {
		writeError(w, http.StatusUnauthorized, "Valid Wargaming login or admin key required")
		return false
	}
	writeError(w, http.StatusBadGateway, err.Error())
	return false
}

// RateLimiter provides lightweight per-IP rate limiting for public endpoints.
type RateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*ipBucket
	rate    float64
	burst   float64
}

type ipBucket struct {
	tokens   float64
	lastSeen time.Time
}

// NewRateLimiter creates a token-bucket limiter allowing `ratePerSec` sustained and `burst` peak requests per IP.
func NewRateLimiter(ratePerSec, burst float64) *RateLimiter {
	return &RateLimiter{
		buckets: make(map[string]*ipBucket),
		rate:    ratePerSec,
		burst:   burst,
	}
}

// Middleware wraps an http.HandlerFunc with IP rate limiting.
func (rl *RateLimiter) Middleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ip := clientIP(r)
		if !rl.allow(ip) {
			writeError(w, http.StatusTooManyRequests, "Rate limit exceeded")
			return
		}
		next(w, r)
	}
}

func (rl *RateLimiter) allow(ip string) bool {
	now := time.Now()
	rl.mu.Lock()
	defer rl.mu.Unlock()

	if len(rl.buckets) > 4096 {
		for k, b := range rl.buckets {
			if now.Sub(b.lastSeen) > 5*time.Minute {
				delete(rl.buckets, k)
			}
		}
	}

	b, ok := rl.buckets[ip]
	if !ok {
		rl.buckets[ip] = &ipBucket{tokens: rl.burst - 1, lastSeen: now}
		return true
	}
	elapsed := now.Sub(b.lastSeen).Seconds()
	b.tokens += elapsed * rl.rate
	if b.tokens > rl.burst {
		b.tokens = rl.burst
	}
	b.lastSeen = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

func clientIP(r *http.Request) string {
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		parts := strings.Split(xff, ",")
		if len(parts) > 0 && strings.TrimSpace(parts[0]) != "" {
			return strings.TrimSpace(parts[0])
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil && host != "" {
		return host
	}
	return r.RemoteAddr
}
