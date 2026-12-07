package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"cupola/backend/internal/calendar"
	"cupola/backend/internal/service"
	"cupola/backend/internal/wg"
)

// API bundles HTTP handlers for the Cupola backend.
type API struct {
	wgClient  *wg.Client
	enc       *service.EncyclopediaService
	commander *service.CommanderService
	calendar  *calendar.Service
	imgClient *http.Client
}

// NewAPI constructs an API handler group.
func NewAPI(wgClient *wg.Client, enc *service.EncyclopediaService, commander *service.CommanderService, cal *calendar.Service) *API {
	return &API{
		wgClient:  wgClient,
		enc:       enc,
		commander: commander,
		calendar:  cal,
		imgClient: &http.Client{Timeout: 15 * time.Second},
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// Health handles GET /api/health.
func (a *API) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// GetMeta handles GET /api/meta?realm=eu.
func (a *API) GetMeta(w http.ResponseWriter, r *http.Request) {
	realm := r.URL.Query().Get("realm")
	meta, err := a.enc.GetMeta(r.Context(), realm)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, meta)
}

// GetTanks handles GET /api/tanks?realm=eu&tier=&nation=&type=.
func (a *API) GetTanks(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	tanks, err := a.enc.GetTanks(r.Context(), q.Get("realm"), q.Get("tier"), q.Get("nation"), q.Get("type"))
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tanks": tanks})
}

// GetTankDetail handles GET /api/tanks/{tankId}?realm=eu.
func (a *API) GetTankDetail(w http.ResponseWriter, r *http.Request) {
	tankIDStr := r.PathValue("tankId")
	tankID, err := strconv.Atoi(tankIDStr)
	if err != nil || tankID <= 0 {
		writeError(w, http.StatusBadRequest, "Invalid tankId")
		return
	}

	realm := r.URL.Query().Get("realm")
	detail, err := a.enc.GetTankDetail(r.Context(), realm, tankID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

// GetCommanderGarage handles GET /api/commander/{realm}/{nickname}.
func (a *API) GetCommanderGarage(w http.ResponseWriter, r *http.Request) {
	realm := r.PathValue("realm")
	nickname := r.PathValue("nickname")
	if strings.TrimSpace(nickname) == "" {
		writeError(w, http.StatusBadRequest, "Commander nickname is required")
		return
	}

	garage, err := a.commander.GetCommanderGarage(r.Context(), realm, nickname)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, garage)
}

// GetCommanderTelemetry handles GET /api/commander/{realm}/{nickname}/telemetry.
func (a *API) GetCommanderTelemetry(w http.ResponseWriter, r *http.Request) {
	realm := r.PathValue("realm")
	nickname := r.PathValue("nickname")
	if strings.TrimSpace(nickname) == "" {
		writeError(w, http.StatusBadRequest, "Commander nickname is required")
		return
	}

	telemetry, err := a.commander.GetCommanderTelemetry(r.Context(), realm, nickname)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, telemetry)
}

// GetRandomCommander handles GET /api/random-commander/{realm}?exclude=.
func (a *API) GetRandomCommander(w http.ResponseWriter, r *http.Request) {
	realm := r.PathValue("realm")
	exclude := r.URL.Query().Get("exclude")

	nickname, err := a.commander.FindRandomCommander(r.Context(), realm, exclude)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"nickname": nickname})
}

// GetAuthLoginURL handles GET /api/auth/login-url?realm=eu&redirect_uri=...
func (a *API) GetAuthLoginURL(w http.ResponseWriter, r *http.Request) {
	realm := r.URL.Query().Get("realm")
	redirectURI := strings.TrimSpace(r.URL.Query().Get("redirect_uri"))
	if redirectURI == "" {
		writeError(w, http.StatusBadRequest, "redirect_uri is required")
		return
	}
	parsed, err := url.Parse(redirectURI)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
		writeError(w, http.StatusBadRequest, "Invalid redirect_uri")
		return
	}
	loginURL := a.wgClient.BuildAuthLoginURL(realm, redirectURI)
	writeJSON(w, http.StatusOK, map[string]string{"url": loginURL})
}

// PostAuthLogout handles POST /api/auth/logout.
func (a *API) PostAuthLogout(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Realm       string `json:"realm"`
		AccessToken string `json:"accessToken"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	_ = a.wgClient.LogoutAuthToken(r.Context(), body.Realm, body.AccessToken)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *API) extractAuthContext(r *http.Request) (token string, accountID int64, realm string) {
	authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
		token = strings.TrimSpace(authHeader[7:])
	}
	accountID, _ = strconv.ParseInt(strings.TrimSpace(r.Header.Get("X-WG-Account-Id")), 10, 64)
	nickname := strings.TrimSpace(r.Header.Get("X-WG-Nickname"))
	realm = strings.TrimSpace(r.Header.Get("X-WG-Realm"))

	if accountID <= 0 && nickname != "" {
		if accounts, err := a.wgClient.SearchAccounts(r.Context(), realm, nickname, "exact", 1); err == nil && len(accounts) > 0 {
			accountID = accounts[0].AccountID
		}
	}
	return token, accountID, realm
}

// GetAuthOwnedTanks handles GET /api/auth/owned-tanks.
func (a *API) GetAuthOwnedTanks(w http.ResponseWriter, r *http.Request) {
	token, accountID, realm := a.extractAuthContext(r)

	tankIDs, err := a.wgClient.FetchOwnedTankIDs(r.Context(), realm, accountID, token)
	if err != nil {
		writeError(w, http.StatusUnauthorized, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tankIds": tankIDs})
}

// GetAuthGarageTanks handles GET /api/auth/garage-tanks.
func (a *API) GetAuthGarageTanks(w http.ResponseWriter, r *http.Request) {
	token, accountID, realm := a.extractAuthContext(r)

	tankIDs, err := a.wgClient.FetchGarageTankIDs(r.Context(), realm, accountID, token)
	if err != nil {
		writeError(w, http.StatusUnauthorized, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tankIds": tankIDs})
}

// RenderProxy handles GET /api/render-proxy?url=... for strict *.wgcdn.co images so <canvas> alpha-trim works without CORS taint.
func (a *API) RenderProxy(w http.ResponseWriter, r *http.Request) {
	rawURL := strings.TrimSpace(r.URL.Query().Get("url"))
	if rawURL == "" {
		writeError(w, http.StatusBadRequest, "Missing url parameter")
		return
	}

	parsed, err := url.Parse(rawURL)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") {
		writeError(w, http.StatusBadRequest, "Invalid url")
		return
	}
	host := strings.ToLower(parsed.Hostname())
	if !strings.HasSuffix(host, ".wgcdn.co") && host != "wgcdn.co" {
		writeError(w, http.StatusForbidden, "Host not allowed")
		return
	}

	parsed.Scheme = "https"
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, parsed.String(), nil)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid upstream request")
		return
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")

	resp, err := a.imgClient.Do(req)
	if err != nil {
		writeError(w, http.StatusBadGateway, "Failed to fetch render")
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		writeError(w, resp.StatusCode, "Upstream render unavailable")
		return
	}

	if ct := resp.Header.Get("Content-Type"); ct != "" {
		w.Header().Set("Content-Type", ct)
	} else {
		w.Header().Set("Content-Type", "image/png")
	}
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, resp.Body)
}
