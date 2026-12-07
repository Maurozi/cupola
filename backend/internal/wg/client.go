package wg

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Client wraps HTTP calls to the Wargaming Public API across realms.
type Client struct {
	appID      string
	httpClient *http.Client
}

// NewClient constructs a Wargaming API client with sensible timeouts.
func NewClient(appID string) *Client {
	return &Client{
		appID: appID,
		httpClient: &http.Client{
			Timeout: 20 * time.Second,
		},
	}
}

// NormalizeRealm restricts all Wargaming API calls to EU.
func NormalizeRealm(_ string) string {
	return "eu"
}

// CdnRealmSlug maps API realm to wgcdn subdomain slug (EU only).
func CdnRealmSlug(_ string) string {
	return "eu"
}

func (c *Client) getJSON(ctx context.Context, realm, path string, query url.Values, out any) error {
	r := NormalizeRealm(realm)
	if query == nil {
		query = url.Values{}
	}
	query.Set("application_id", c.appID)

	endpoint := fmt.Sprintf("https://api.worldoftanks.%s%s?%s", r, path, query.Encode())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 400 {
		return fmt.Errorf("wargaming API HTTP %d", resp.StatusCode)
	}

	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("decode wg response: %w", err)
	}
	return nil
}

// FetchEncyclopediaInfo fetches vehicle_nations and vehicle_types metadata.
func (c *Client) FetchEncyclopediaInfo(ctx context.Context, realm string) (*EncyclopediaInfo, error) {
	q := url.Values{}
	q.Set("fields", "vehicle_nations,vehicle_types")

	var env Envelope[EncyclopediaInfo]
	if err := c.getJSON(ctx, realm, "/wot/encyclopedia/info/", q, &env); err != nil {
		return nil, err
	}
	if env.Status != "ok" {
		msg := "failed to load encyclopedia info"
		if env.Error != nil && env.Error.Message != "" {
			msg = env.Error.Message
		}
		return nil, fmt.Errorf("%s", msg)
	}
	return &env.Data, nil
}

// FetchEncyclopediaVehicles fetches vehicles from Tankopedia with optional filters or tank_id list.
func (c *Client) FetchEncyclopediaVehicles(ctx context.Context, realm string, params url.Values) (map[string]json.RawMessage, error) {
	q := url.Values{}
	for k, v := range params {
		q[k] = v
	}
	if q.Get("fields") == "" {
		q.Set("fields", "tank_id,name,short_name,nation,type,tier,is_premium,is_gift,images.big_icon,images.contour_icon,images.small_icon,default_profile.hp")
	}

	var env Envelope[map[string]json.RawMessage]
	if err := c.getJSON(ctx, realm, "/wot/encyclopedia/vehicles/", q, &env); err != nil {
		return nil, err
	}
	if env.Status != "ok" {
		msg := "unable to load Tankopedia vehicles"
		if env.Error != nil && env.Error.Message != "" {
			msg = env.Error.Message
		}
		return nil, fmt.Errorf("%s", msg)
	}
	return env.Data, nil
}

// FetchVehicleProfile fetches the full stock module profile for a specific tank_id + profile_id.
func (c *Client) FetchVehicleProfile(ctx context.Context, realm string, tankID int, profileID string) (json.RawMessage, error) {
	q := url.Values{}
	q.Set("tank_id", strconv.Itoa(tankID))
	q.Set("profile_id", profileID)

	var env Envelope[map[string]json.RawMessage]
	if err := c.getJSON(ctx, realm, "/wot/encyclopedia/vehicleprofile/", q, &env); err != nil {
		return nil, err
	}
	if env.Status != "ok" {
		return nil, fmt.Errorf("vehicleprofile lookup failed")
	}
	raw, ok := env.Data[strconv.Itoa(tankID)]
	if !ok || len(raw) == 0 || string(raw) == "null" {
		return nil, fmt.Errorf("profile not found")
	}
	return raw, nil
}

// SearchAccounts queries /wot/account/list/.
func (c *Client) SearchAccounts(ctx context.Context, realm, search, searchType string, limit int) ([]AccountListItem, error) {
	q := url.Values{}
	q.Set("search", search)
	if searchType != "" {
		q.Set("type", searchType)
	}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}

	var env Envelope[[]AccountListItem]
	if err := c.getJSON(ctx, realm, "/wot/account/list/", q, &env); err != nil {
		return nil, err
	}
	if env.Status != "ok" {
		msg := "account search failed"
		if env.Error != nil && env.Error.Message != "" {
			msg = env.Error.Message
		}
		return nil, fmt.Errorf("%s", msg)
	}
	return env.Data, nil
}

// FetchAccountInfo fetches /wot/account/info/ for one or more comma-separated account IDs.
func (c *Client) FetchAccountInfo(ctx context.Context, realm string, accountIDs []int64, fields string) (map[string]AccountInfo, error) {
	ids := make([]string, len(accountIDs))
	for i, id := range accountIDs {
		ids[i] = strconv.FormatInt(id, 10)
	}
	q := url.Values{}
	q.Set("account_id", strings.Join(ids, ","))
	if fields != "" {
		q.Set("fields", fields)
	}

	var env Envelope[map[string]AccountInfo]
	if err := c.getJSON(ctx, realm, "/wot/account/info/", q, &env); err != nil {
		return nil, err
	}
	if env.Status != "ok" {
		return nil, fmt.Errorf("account/info lookup failed")
	}
	return env.Data, nil
}

// FetchAccountTanks fetches /wot/account/tanks/ for a single account.
func (c *Client) FetchAccountTanks(ctx context.Context, realm string, accountID int64) ([]AccountTankItem, error) {
	q := url.Values{}
	q.Set("account_id", strconv.FormatInt(accountID, 10))

	var env Envelope[map[string][]AccountTankItem]
	if err := c.getJSON(ctx, realm, "/wot/account/tanks/", q, &env); err != nil {
		return nil, err
	}
	if env.Status != "ok" {
		return nil, fmt.Errorf("account/tanks lookup failed")
	}
	return env.Data[strconv.FormatInt(accountID, 10)], nil
}

// FetchTankStats fetches /wot/tanks/stats/ for a single account.
func (c *Client) FetchTankStats(ctx context.Context, realm string, accountID int64) ([]TankStatItem, error) {
	q := url.Values{}
	q.Set("account_id", strconv.FormatInt(accountID, 10))
	q.Set("fields", "tank_id,all.battles,all.damage_dealt,all.avg_damage_blocked,all.spotted")

	var env Envelope[map[string][]TankStatItem]
	if err := c.getJSON(ctx, realm, "/wot/tanks/stats/", q, &env); err != nil {
		return nil, err
	}
	if env.Status != "ok" {
		return nil, fmt.Errorf("tanks/stats lookup failed")
	}
	return env.Data[strconv.FormatInt(accountID, 10)], nil
}

// BuildAuthLoginURL returns the Wargaming OpenID login URL for the given realm and redirect URI.
func (c *Client) BuildAuthLoginURL(realm, redirectURI string) string {
	r := NormalizeRealm(realm)
	q := url.Values{}
	q.Set("application_id", c.appID)
	q.Set("redirect_uri", redirectURI)
	q.Set("display", "page")
	return fmt.Sprintf("https://api.worldoftanks.%s/wot/auth/login/?%s", r, q.Encode())
}

// LogoutAuthToken invalidates a Wargaming access_token via /wot/auth/logout/.
func (c *Client) LogoutAuthToken(ctx context.Context, realm, accessToken string) error {
	if strings.TrimSpace(accessToken) == "" {
		return nil
	}
	r := NormalizeRealm(realm)
	form := url.Values{}
	form.Set("application_id", c.appID)
	form.Set("access_token", accessToken)

	endpoint := fmt.Sprintf("https://api.worldoftanks.%s/wot/auth/logout/", r)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

// FetchClanInfo fetches clan tag and name from /wgn/clans/info/.
func (c *Client) FetchClanInfo(ctx context.Context, realm string, clanID int64) (*ClanInfo, error) {
	q := url.Values{}
	q.Set("clan_id", strconv.FormatInt(clanID, 10))
	q.Set("fields", "tag,name")

	var env Envelope[map[string]ClanInfo]
	if err := c.getJSON(ctx, realm, "/wgn/clans/info/", q, &env); err != nil {
		return nil, err
	}
	if env.Status != "ok" {
		return nil, fmt.Errorf("clans/info lookup failed")
	}
	info, ok := env.Data[strconv.FormatInt(clanID, 10)]
	if !ok {
		return nil, fmt.Errorf("clan not found")
	}
	return &info, nil
}

// VerifyAccessToken validates a Wargaming access_token against /wot/account/info/ by checking
// that the private block is returned for the given account_id.
func (c *Client) VerifyAccessToken(ctx context.Context, realm string, accountID int64, accessToken string) (bool, error) {
	if accountID <= 0 || strings.TrimSpace(accessToken) == "" {
		return false, nil
	}
	q := url.Values{}
	q.Set("account_id", strconv.FormatInt(accountID, 10))
	q.Set("access_token", strings.TrimSpace(accessToken))
	q.Set("fields", "account_id,private.gold")

	var env Envelope[map[string]struct {
		AccountID int64           `json:"account_id"`
		Private   json.RawMessage `json:"private"`
	}]
	if err := c.getJSON(ctx, realm, "/wot/account/info/", q, &env); err != nil {
		return false, err
	}
	if env.Status != "ok" {
		return false, nil
	}
	item, ok := env.Data[strconv.FormatInt(accountID, 10)]
	if !ok || len(item.Private) == 0 || string(item.Private) == "null" {
		return false, nil
	}
	return true, nil
}

// FetchOwnedTankIDs returns the tank_ids where the player has at least 1 battle via /wot/account/tanks/.
func (c *Client) FetchOwnedTankIDs(ctx context.Context, realm string, accountID int64, _ string) ([]int, error) {
	if accountID <= 0 {
		return nil, fmt.Errorf("account_id is required")
	}
	items, err := c.FetchAccountTanks(ctx, realm, accountID)
	if err != nil {
		return nil, err
	}
	tankIDs := make([]int, 0, len(items))
	for _, item := range items {
		if item.Statistics.Battles >= 1 && item.TankID > 0 {
			tankIDs = append(tankIDs, item.TankID)
		}
	}
	return tankIDs, nil
}

// FetchGarageTankIDs returns the tank_ids currently in the player's garage via /wot/tanks/stats/ (requires access_token).
func (c *Client) FetchGarageTankIDs(ctx context.Context, realm string, accountID int64, accessToken string) ([]int, error) {
	if accountID <= 0 {
		return nil, fmt.Errorf("account_id is required")
	}
	if strings.TrimSpace(accessToken) == "" {
		return nil, fmt.Errorf("access_token is required")
	}
	q := url.Values{}
	q.Set("account_id", strconv.FormatInt(accountID, 10))
	q.Set("access_token", accessToken)
	q.Set("in_garage", "1")
	q.Set("fields", "tank_id,in_garage")

	var env Envelope[map[string][]TankStatItem]
	if err := c.getJSON(ctx, realm, "/wot/tanks/stats/", q, &env); err != nil {
		return nil, err
	}
	if env.Status != "ok" {
		return nil, fmt.Errorf("tanks/stats garage lookup failed")
	}
	items := env.Data[strconv.FormatInt(accountID, 10)]
	tankIDs := make([]int, 0, len(items))
	for _, item := range items {
		if item.TankID > 0 && item.InGarage {
			tankIDs = append(tankIDs, item.TankID)
		}
	}
	return tankIDs, nil
}
