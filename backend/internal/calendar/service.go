package calendar

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"strings"
	"time"

	"cupola/backend/internal/cache"
	"cupola/backend/internal/wg"
)

var (
	ErrValidation   = errors.New("invalid calendar entry")
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
)

// Service provides validated, cached calendar operations and admin authorization.
type Service struct {
	store           Store
	wgClient        *wg.Client
	adminAccountIDs map[int64]bool
	adminAPIKey     string
	listCache       *cache.Cache[string, []Entry]
	authCache       *cache.Cache[string, bool]
}

// NewService constructs a calendar Service.
func NewService(store Store, wgClient *wg.Client, adminAccountIDs map[int64]bool, adminAPIKey string) *Service {
	return &Service{
		store:           store,
		wgClient:        wgClient,
		adminAccountIDs: adminAccountIDs,
		adminAPIKey:     strings.TrimSpace(adminAPIKey),
		listCache:       cache.New[string, []Entry](),
		authCache:       cache.New[string, bool](),
	}
}

// ListPublic returns confirmed entries matching the filter, backed by a short TTL cache.
func (s *Service) ListPublic(ctx context.Context, filter ListFilter) ([]Entry, error) {
	filter.Status = StatusConfirmed
	filter.Type = normalizeOptionalType(filter.Type)
	filter.Realm = normalizeOptionalRealm(filter.Realm)

	key := cacheKey(filter)
	if cached, ok := s.listCache.Get(key); ok {
		return cached, nil
	}
	entries, err := s.store.List(ctx, filter)
	if err != nil {
		return nil, err
	}
	s.listCache.Set(key, entries, 60*time.Second)
	return entries, nil
}

// GetPublic returns a single confirmed entry.
func (s *Service) GetPublic(ctx context.Context, id int64) (*Entry, error) {
	entry, err := s.store.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if entry.Status != StatusConfirmed {
		return nil, ErrNotFound
	}
	return entry, nil
}

// ListAdmin returns entries across any status for the admin review queue.
func (s *Service) ListAdmin(ctx context.Context, filter ListFilter) ([]Entry, error) {
	filter.Type = normalizeOptionalType(filter.Type)
	filter.Realm = normalizeOptionalRealm(filter.Realm)
	filter.Status = strings.ToLower(strings.TrimSpace(filter.Status))
	return s.store.List(ctx, filter)
}

// Create validates and creates a new calendar entry.
func (s *Service) Create(ctx context.Context, input EntryInput) (*Entry, error) {
	normalized, err := normalizeAndValidateInput(input)
	if err != nil {
		return nil, err
	}
	created, err := s.store.Create(ctx, normalized)
	if err != nil {
		return nil, err
	}
	s.invalidateListCache()
	return created, nil
}

// Update validates and updates an existing calendar entry.
func (s *Service) Update(ctx context.Context, id int64, input EntryInput) (*Entry, error) {
	normalized, err := normalizeAndValidateInput(input)
	if err != nil {
		return nil, err
	}
	updated, err := s.store.Update(ctx, id, normalized)
	if err != nil {
		return nil, err
	}
	s.invalidateListCache()
	return updated, nil
}

// Delete removes an entry by ID.
func (s *Service) Delete(ctx context.Context, id int64) error {
	if err := s.store.Delete(ctx, id); err != nil {
		return err
	}
	s.invalidateListCache()
	return nil
}

// SyncEUPortal fetches official WoT EU RSS/Twitch Drop schedules and upserts them into the store.
func (s *Service) SyncEUPortal(ctx context.Context, ing *Ingestor) (int, error) {
	items, err := ing.FetchEUCampaigns(ctx)
	if err != nil {
		return 0, err
	}
	changed := 0
	for _, item := range items {
		norm, err := normalizeAndValidateInput(item)
		if err != nil {
			continue
		}
		_, updated, err := s.store.UpsertByExternalKey(ctx, norm)
		if err == nil && updated {
			changed++
		}
	}
	if changed > 0 {
		s.invalidateListCache()
	}
	return changed, nil
}

// AuthorizeAdmin verifies either a static ADMIN_API_KEY or a valid WG token belonging to an allow-listed account ID.
func (s *Service) AuthorizeAdmin(ctx context.Context, realm string, accountID int64, accessToken, apiKey string) error {
	if s.adminAPIKey != "" && apiKey != "" {
		if subtle.ConstantTimeCompare([]byte(apiKey), []byte(s.adminAPIKey)) == 1 {
			return nil
		}
		return ErrUnauthorized
	}

	if len(s.adminAccountIDs) == 0 {
		return ErrForbidden
	}
	if accountID <= 0 || strings.TrimSpace(accessToken) == "" {
		return ErrUnauthorized
	}
	if !s.adminAccountIDs[accountID] {
		return ErrForbidden
	}

	normRealm := wg.NormalizeRealm(realm)
	cacheKey := fmt.Sprintf("%s:%d:%s", normRealm, accountID, accessToken)
	if valid, ok := s.authCache.Get(cacheKey); ok {
		if !valid {
			return ErrUnauthorized
		}
		return nil
	}

	valid, err := s.wgClient.VerifyAccessToken(ctx, normRealm, accountID, accessToken)
	if err != nil {
		return fmt.Errorf("verify wargaming token: %w", err)
	}
	s.authCache.Set(cacheKey, valid, 5*time.Minute)
	if !valid {
		return ErrUnauthorized
	}
	return nil
}

func (s *Service) invalidateListCache() {
	s.listCache = cache.New[string, []Entry]()
}

func cacheKey(f ListFilter) string {
	fromStr, toStr := "", ""
	if f.From != nil {
		fromStr = f.From.UTC().Format(time.RFC3339)
	}
	if f.To != nil {
		toStr = f.To.UTC().Format(time.RFC3339)
	}
	return fmt.Sprintf("%s|%s|%s|%s|%s", f.Status, f.Type, f.Realm, fromStr, toStr)
}

func normalizeOptionalType(t string) string {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case TypeEvent, TypeMarket, TypeDrop:
		return strings.ToLower(strings.TrimSpace(t))
	default:
		return ""
	}
}

func normalizeOptionalRealm(r string) string {
	switch strings.ToLower(strings.TrimSpace(r)) {
	case "eu":
		return "eu"
	default:
		return ""
	}
}

func normalizeAndValidateInput(in EntryInput) (EntryInput, error) {
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" {
		return in, fmt.Errorf("%w: title is required", ErrValidation)
	}
	in.Summary = strings.TrimSpace(in.Summary)
	in.Subtype = strings.TrimSpace(strings.ToLower(in.Subtype))
	in.SourceURL = strings.TrimSpace(in.SourceURL)
	in.SourceName = strings.TrimSpace(in.SourceName)
	in.ExternalKey = strings.TrimSpace(in.ExternalKey)

	in.Type = strings.ToLower(strings.TrimSpace(in.Type))
	switch in.Type {
	case TypeEvent, TypeMarket, TypeDrop:
	default:
		return in, fmt.Errorf("%w: type must be event, market, or drop", ErrValidation)
	}

	if in.Status == "" {
		in.Status = StatusDraft
	} else {
		in.Status = strings.ToLower(strings.TrimSpace(in.Status))
		switch in.Status {
		case StatusDraft, StatusConfirmed, StatusCancelled:
		default:
			return in, fmt.Errorf("%w: invalid status", ErrValidation)
		}
	}

	if in.Confidence == "" {
		in.Confidence = ConfidenceAnnounced
	} else {
		in.Confidence = strings.ToLower(strings.TrimSpace(in.Confidence))
		switch in.Confidence {
		case ConfidenceOfficial, ConfidenceAnnounced, ConfidenceRumored:
		default:
			return in, fmt.Errorf("%w: invalid confidence", ErrValidation)
		}
	}

	if in.StartsAt.IsZero() || in.EndsAt.IsZero() {
		return in, fmt.Errorf("%w: startsAt and endsAt are required", ErrValidation)
	}
	in.StartsAt = in.StartsAt.UTC()
	in.EndsAt = in.EndsAt.UTC()
	if in.EndsAt.Before(in.StartsAt) {
		return in, fmt.Errorf("%w: endsAt must not be before startsAt", ErrValidation)
	}

	in.Realms = []string{"eu"}

	rewards := make([]RewardItem, 0, len(in.Rewards))
	for _, rw := range in.Rewards {
		label := strings.TrimSpace(rw.Label)
		if label != "" {
			rewards = append(rewards, RewardItem{Label: label, TankID: rw.TankID})
		}
	}
	in.Rewards = rewards

	return in, nil
}
