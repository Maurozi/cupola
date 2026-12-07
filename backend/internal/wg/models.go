package wg

import "encoding/json"

// Envelope represents the standard Wargaming API response wrapper.
type Envelope[T any] struct {
	Status string `json:"status"`
	Error  *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
	Data T `json:"data"`
}

// AccountListItem is returned by /wot/account/list/.
type AccountListItem struct {
	AccountID int64  `json:"account_id"`
	Nickname  string `json:"nickname"`
}

// AccountInfo is returned by /wot/account/info/.
type AccountInfo struct {
	AccountID    int64  `json:"account_id"`
	Nickname     string `json:"nickname"`
	ClanID       *int64 `json:"clan_id"`
	GlobalRating int    `json:"global_rating"`
	Statistics   struct {
		All AccountAllStats `json:"all"`
	} `json:"statistics"`
}

// AccountAllStats holds career aggregate statistics for a commander.
type AccountAllStats struct {
	Battles         int `json:"battles"`
	Wins            int `json:"wins"`
	Shots           int `json:"shots"`
	Hits            int `json:"hits"`
	SurvivedBattles int `json:"survived_battles"`
	DamageDealt     int `json:"damage_dealt"`
	XP              int `json:"xp"`
	MaxXP           int `json:"max_xp"`
	MaxFrags        int `json:"max_frags"`
	Frags           int `json:"frags"`
	Spotted         int `json:"spotted"`
}

// AccountTankItem is returned by /wot/account/tanks/.
type AccountTankItem struct {
	TankID        int `json:"tank_id"`
	MarkOfMastery int `json:"mark_of_mastery"`
	Statistics    struct {
		Battles int `json:"battles"`
		Wins    int `json:"wins"`
	} `json:"statistics"`
}

// TankStatItem is returned by /wot/tanks/stats/.
type TankStatItem struct {
	TankID   int  `json:"tank_id"`
	InGarage bool `json:"in_garage"`
	All      struct {
		Battles           int     `json:"battles"`
		DamageDealt       int     `json:"damage_dealt"`
		AvgDamageBlocked  float64 `json:"avg_damage_blocked"`
		Spotted           int     `json:"spotted"`
	} `json:"all"`
}

// ClanInfo is returned by /wgn/clans/info/.
type ClanInfo struct {
	Tag  string `json:"tag"`
	Name string `json:"name"`
}

// EncyclopediaInfo is returned by /wot/encyclopedia/info/.
type EncyclopediaInfo struct {
	VehicleNations map[string]json.RawMessage `json:"vehicle_nations"`
	VehicleTypes   map[string]json.RawMessage `json:"vehicle_types"`
}

// EncyclopediaVehicle is returned by /wot/encyclopedia/vehicles/.
type EncyclopediaVehicle struct {
	TankID      int    `json:"tank_id"`
	Name        string `json:"name"`
	ShortName   string `json:"short_name"`
	Nation      string `json:"nation"`
	Type        string `json:"type"`
	Tier        int    `json:"tier"`
	IsPremium   bool   `json:"is_premium"`
	IsGift      bool   `json:"is_gift"`
	Description string `json:"description"`
	PriceGold   int    `json:"price_gold"`
	PriceCredit int    `json:"price_credit"`
	Images      struct {
		BigIcon     string `json:"big_icon"`
		ContourIcon string `json:"contour_icon"`
		SmallIcon   string `json:"small_icon"`
	} `json:"images"`
	DefaultProfile *DefaultProfile `json:"default_profile"`
}

// DefaultProfile represents stock vehicle specifications from Tankopedia.
type DefaultProfile struct {
	HP      int             `json:"hp"`
	Modules *ProfileModules `json:"modules,omitempty"`
	// Keep raw JSON so we can pass full profile fields cleanly to the Vue spec formatter
	Raw json.RawMessage `json:"-"`
}

// ProfileModules identifies the stock module combination for vehicleprofile lookup.
type ProfileModules struct {
	RadioID      int `json:"radio_id"`
	EngineID     int `json:"engine_id"`
	TurretID     int `json:"turret_id"`
	GunID        int `json:"gun_id"`
	SuspensionID int `json:"suspension_id"`
}
