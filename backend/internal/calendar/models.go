package calendar

import "time"

const (
	TypeEvent  = "event"
	TypeMarket = "market"
	TypeDrop   = "drop"

	StatusDraft     = "draft"
	StatusConfirmed = "confirmed"
	StatusCancelled = "cancelled"

	ConfidenceOfficial  = "official"
	ConfidenceAnnounced = "announced"
	ConfidenceRumored   = "rumored"
)

// RewardItem represents a reward or featured item associated with a calendar entry.
// TankID is optional and links directly to /tank/:tankId when present.
type RewardItem struct {
	Label  string `json:"label"`
	TankID int    `json:"tankId,omitempty"`
}

// Entry represents a single World of Tanks event, market/sale, or Twitch Drop window.
type Entry struct {
	ID            int64        `json:"id"`
	Type          string       `json:"type"`
	Subtype       string       `json:"subtype,omitempty"`
	Title         string       `json:"title"`
	Summary       string       `json:"summary"`
	Rewards       []RewardItem `json:"rewards"`
	StartsAt      time.Time    `json:"startsAt"`
	EndsAt        time.Time    `json:"endsAt"`
	Realms        []string     `json:"realms"`
	SourceURL     string       `json:"sourceUrl,omitempty"`
	SourceName    string       `json:"sourceName,omitempty"`
	Status        string       `json:"status"`
	Confidence    string       `json:"confidence"`
	ExternalKey   string       `json:"externalKey,omitempty"`
	SourceChanged bool         `json:"sourceChanged,omitempty"`
	CreatedAt     time.Time    `json:"createdAt"`
	UpdatedAt     time.Time    `json:"updatedAt"`
}

// ListFilter filters calendar entries by date window, type, realm, and status.
type ListFilter struct {
	From   *time.Time
	To     *time.Time
	Type   string
	Realm  string
	Status string
}

// EntryInput holds validated fields for creating or updating a calendar entry.
type EntryInput struct {
	Type          string       `json:"type"`
	Subtype       string       `json:"subtype"`
	Title         string       `json:"title"`
	Summary       string       `json:"summary"`
	Rewards       []RewardItem `json:"rewards"`
	StartsAt      time.Time    `json:"startsAt"`
	EndsAt        time.Time    `json:"endsAt"`
	Realms        []string     `json:"realms"`
	SourceURL     string       `json:"sourceUrl"`
	SourceName    string       `json:"sourceName"`
	Status        string       `json:"status"`
	Confidence    string       `json:"confidence"`
	ExternalKey   string       `json:"externalKey"`
	SourceChanged bool         `json:"sourceChanged"`
}
