package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	"cupola/backend/internal/cache"
	"cupola/backend/internal/wg"
)

const encyclopediaTTL = 24 * time.Hour

// TankItem is the normalized vehicle shape consumed by the Vue frontend.
type TankItem struct {
	ID            string  `json:"id"`
	TankID        int     `json:"tankId"`
	Name          string  `json:"name"`
	Nation        string  `json:"nation"`
	Type          string  `json:"type"`
	Tier          int     `json:"tier"`
	Category      string  `json:"category"`
	IsSpecial     bool    `json:"isSpecial"`
	HP            int     `json:"hp"`
	Image         string  `json:"image"`
	ImageStem     string  `json:"imageStem,omitempty"`
	ImageHD       string  `json:"imageHd,omitempty"`
	MarkOfMastery int     `json:"markOfMastery,omitempty"`
	Battles       *int    `json:"battles,omitempty"`
	WinRate       float64 `json:"winRate,omitempty"`
	AvgDamage     int     `json:"avgDamage,omitempty"`
}

// MetaResponse holds official Wargaming nation flags and vehicle class icons.
type MetaResponse struct {
	NationFlags map[string]string `json:"nationFlags"`
	ClassIcons  map[string]string `json:"classIcons"`
}

// TankDetailResponse holds normalized vehicle info plus the raw Tankopedia entry/profile.
type TankDetailResponse struct {
	Tank         TankItem        `json:"tank"`
	Encyclopedia json.RawMessage `json:"encyclopedia"`
}

// EncyclopediaService manages Tankopedia metadata, vehicle lists, and stock profiles.
type EncyclopediaService struct {
	client       *wg.Client
	metaCache    *cache.Cache[string, MetaResponse]
	tanksCache   *cache.Cache[string, []TankItem]
	tankMapCache *cache.Cache[string, map[int]TankItem]
	detailCache  *cache.Cache[string, TankDetailResponse]
}

// NewEncyclopediaService creates a new EncyclopediaService with 24h caches.
func NewEncyclopediaService(client *wg.Client) *EncyclopediaService {
	return &EncyclopediaService{
		client:       client,
		metaCache:    cache.New[string, MetaResponse](),
		tanksCache:   cache.New[string, []TankItem](),
		tankMapCache: cache.New[string, map[int]TankItem](),
		detailCache:  cache.New[string, TankDetailResponse](),
	}
}

// NormalizeVehicleType maps WG's AT-SPG to AT_SPG.
func NormalizeVehicleType(t string) string {
	if t == "AT-SPG" {
		return "AT_SPG"
	}
	return t
}

// ClassifyCategory maps premium/gift booleans to TECH_TREE, PREMIUM, or REWARD.
func ClassifyCategory(isPremium, isGift bool) string {
	if isPremium {
		return "PREMIUM"
	}
	if isGift {
		return "REWARD"
	}
	return "TECH_TREE"
}

// ForceHTTPS upgrades http:// URLs to https://.
func ForceHTTPS(raw string) string {
	if strings.HasPrefix(strings.ToLower(raw), "http://") {
		return "https://" + raw[7:]
	}
	return raw
}

// ParseImageStem extracts e.g. g205_jagdpanzer_7_pfanne from big_icon URL.
func ParseImageStem(bigIcon string) string {
	if bigIcon == "" {
		return ""
	}
	cleaned := strings.SplitN(bigIcon, "?", 2)[0]
	base := path.Base(cleaned)
	base = strings.TrimSuffix(base, path.Ext(base))
	idx := strings.IndexByte(base, '-')
	if idx < 0 || idx+1 >= len(base) {
		return ""
	}
	return strings.ToLower(base[idx+1:])
}

// BuildHDImageURL constructs the Tankopedia HD render URL for a realm.
func BuildHDImageURL(stem, realm string) string {
	if stem == "" {
		return ""
	}
	cdn := wg.CdnRealmSlug(realm)
	return fmt.Sprintf("https://%s-wotp.wgcdn.co/dcont/tankopedia_images/%s/%s_image.png", cdn, stem, stem)
}

// GetMeta returns official nation flags and vehicle class icons for a realm.
func (s *EncyclopediaService) GetMeta(ctx context.Context, realm string) (MetaResponse, error) {
	r := wg.NormalizeRealm(realm)
	if cached, ok := s.metaCache.Get(r); ok {
		return cached, nil
	}

	info, err := s.client.FetchEncyclopediaInfo(ctx, r)
	if err != nil {
		return MetaResponse{}, err
	}

	res := MetaResponse{
		NationFlags: make(map[string]string),
		ClassIcons:  make(map[string]string),
	}

	for key, rawVal := range info.VehicleNations {
		var objVal struct {
			FlagIcon string `json:"flag_icon"`
			Icon     string `json:"icon"`
		}
		if err := json.Unmarshal(rawVal, &objVal); err == nil {
			icon := objVal.FlagIcon
			if icon == "" {
				icon = objVal.Icon
			}
			if icon != "" {
				res.NationFlags[key] = ForceHTTPS(icon)
			}
		}
	}

	for key, rawVal := range info.VehicleTypes {
		normKey := NormalizeVehicleType(key)
		var strVal string
		if err := json.Unmarshal(rawVal, &strVal); err == nil && strVal != "" {
			res.ClassIcons[normKey] = ForceHTTPS(strVal)
			continue
		}
		var objVal struct {
			Icon  string `json:"icon"`
			Image string `json:"image"`
		}
		if err := json.Unmarshal(rawVal, &objVal); err == nil {
			icon := objVal.Icon
			if icon == "" {
				icon = objVal.Image
			}
			if icon != "" {
				res.ClassIcons[normKey] = ForceHTTPS(icon)
			}
		}
	}

	s.metaCache.Set(r, res, encyclopediaTTL)
	return res, nil
}

// GetTanks returns cached Tankopedia vehicles, optionally filtered by tier, nation, or type.
func (s *EncyclopediaService) GetTanks(ctx context.Context, realm, tier, nation, vType string) ([]TankItem, error) {
	r := wg.NormalizeRealm(realm)
	cacheKey := fmt.Sprintf("%s|%s|%s|%s", r, tier, nation, vType)
	if cached, ok := s.tanksCache.Get(cacheKey); ok {
		return cached, nil
	}

	params := url.Values{}
	if tier != "" && tier != "ALL" {
		params.Set("tier", tier)
	}
	if nation != "" && nation != "ALL" {
		params.Set("nation", nation)
	}
	if vType != "" && vType != "ALL" {
		if vType == "AT_SPG" {
			params.Set("type", "AT-SPG")
		} else {
			params.Set("type", vType)
		}
	}

	rawMap, err := s.client.FetchEncyclopediaVehicles(ctx, r, params)
	if err != nil {
		return nil, err
	}

	items := make([]TankItem, 0, len(rawMap))
	metaMap, _ := s.tankMapCache.Get(r)
	if metaMap == nil {
		metaMap = make(map[int]TankItem, len(rawMap))
	} else {
		// Copy to avoid concurrent map mutation
		cloned := make(map[int]TankItem, len(metaMap)+len(rawMap))
		for k, v := range metaMap {
			cloned[k] = v
		}
		metaMap = cloned
	}

	for _, raw := range rawMap {
		if len(raw) == 0 || string(raw) == "null" {
			continue
		}
		var v wg.EncyclopediaVehicle
		if err := json.Unmarshal(raw, &v); err != nil {
			continue
		}
		item := mapEncyclopediaVehicle(v, r)
		items = append(items, item)
		metaMap[item.TankID] = item
	}

	s.tankMapCache.Set(r, metaMap, encyclopediaTTL)
	s.tanksCache.Set(cacheKey, items, encyclopediaTTL)
	return items, nil
}

// EnsureTankMetaMap returns TankItem metadata for the requested tank IDs, fetching missing ones in 100-ID chunks.
func (s *EncyclopediaService) EnsureTankMetaMap(ctx context.Context, realm string, tankIDs []int) map[int]TankItem {
	r := wg.NormalizeRealm(realm)
	metaMap, ok := s.tankMapCache.Get(r)
	if !ok {
		metaMap = make(map[int]TankItem)
	} else {
		cloned := make(map[int]TankItem, len(metaMap))
		for k, v := range metaMap {
			cloned[k] = v
		}
		metaMap = cloned
	}

	var missing []int
	seen := make(map[int]bool, len(tankIDs))
	for _, id := range tankIDs {
		if id <= 0 || seen[id] {
			continue
		}
		seen[id] = true
		if _, exists := metaMap[id]; !exists {
			missing = append(missing, id)
		}
	}

	for i := 0; i < len(missing); i += 100 {
		end := i + 100
		if end > len(missing) {
			end = len(missing)
		}
		chunk := missing[i:end]
		idStrs := make([]string, len(chunk))
		for idx, id := range chunk {
			idStrs[idx] = strconv.Itoa(id)
		}
		params := url.Values{}
		params.Set("tank_id", strings.Join(idStrs, ","))
		rawMap, err := s.client.FetchEncyclopediaVehicles(ctx, r, params)
		if err != nil {
			continue
		}
		for _, raw := range rawMap {
			if len(raw) == 0 || string(raw) == "null" {
				continue
			}
			var v wg.EncyclopediaVehicle
			if err := json.Unmarshal(raw, &v); err != nil {
				continue
			}
			item := mapEncyclopediaVehicle(v, r)
			metaMap[item.TankID] = item
		}
	}

	if len(metaMap) > 0 {
		s.tankMapCache.Set(r, metaMap, encyclopediaTTL)
	}
	return metaMap
}

// GetTankDetail returns full Tankopedia specs and resolved stock module profile for a single tank.
func (s *EncyclopediaService) GetTankDetail(ctx context.Context, realm string, tankID int) (TankDetailResponse, error) {
	r := wg.NormalizeRealm(realm)
	cacheKey := fmt.Sprintf("%s:%d", r, tankID)
	if cached, ok := s.detailCache.Get(cacheKey); ok {
		return cached, nil
	}

	params := url.Values{}
	params.Set("tank_id", strconv.Itoa(tankID))
	params.Set("fields", "tank_id,name,short_name,nation,type,tier,is_premium,is_gift,images,description,default_profile,price_gold,price_credit")

	rawMap, err := s.client.FetchEncyclopediaVehicles(ctx, r, params)
	if err != nil {
		return TankDetailResponse{}, err
	}

	rawEntry, ok := rawMap[strconv.Itoa(tankID)]
	if !ok || len(rawEntry) == 0 || string(rawEntry) == "null" {
		return TankDetailResponse{}, fmt.Errorf("vehicle not found in Tankopedia")
	}

	var parsed wg.EncyclopediaVehicle
	if err := json.Unmarshal(rawEntry, &parsed); err != nil {
		return TankDetailResponse{}, err
	}

	// Attempt to hydrate full stock profile via /wot/encyclopedia/vehicleprofile/
	if parsed.DefaultProfile != nil && parsed.DefaultProfile.Modules != nil {
		m := parsed.DefaultProfile.Modules
		profileID := fmt.Sprintf("%d-%d-%d-%d-%d", m.RadioID, m.EngineID, m.TurretID, m.GunID, m.SuspensionID)
		if fullProfile, err := s.client.FetchVehicleProfile(ctx, r, tankID, profileID); err == nil {
			var generic map[string]json.RawMessage
			if err := json.Unmarshal(rawEntry, &generic); err == nil {
				generic["default_profile"] = fullProfile
				if updated, err := json.Marshal(generic); err == nil {
					rawEntry = updated
				}
			}
		}
	}

	res := TankDetailResponse{
		Tank:         mapEncyclopediaVehicle(parsed, r),
		Encyclopedia: rawEntry,
	}
	s.detailCache.Set(cacheKey, res, encyclopediaTTL)
	return res, nil
}

func mapEncyclopediaVehicle(v wg.EncyclopediaVehicle, realm string) TankItem {
	name := v.ShortName
	if name == "" {
		name = v.Name
	}
	img := v.Images.BigIcon
	if img == "" {
		img = v.Images.ContourIcon
	}
	if img == "" {
		img = v.Images.SmallIcon
	}
	img = ForceHTTPS(img)
	stem := ParseImageStem(img)
	hp := 0
	if v.DefaultProfile != nil {
		hp = v.DefaultProfile.HP
	}
	return TankItem{
		ID:        fmt.Sprintf("wg_%d", v.TankID),
		TankID:    v.TankID,
		Name:      name,
		Nation:    v.Nation,
		Type:      NormalizeVehicleType(v.Type),
		Tier:      v.Tier,
		Category:  ClassifyCategory(v.IsPremium, v.IsGift),
		IsSpecial: v.IsPremium || v.IsGift,
		HP:        hp,
		Image:     img,
		ImageStem: stem,
		ImageHD:   BuildHDImageURL(stem, realm),
	}
}
