package calendar

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

var ErrNotFound = errors.New("calendar entry not found")

// Store defines persistent operations for calendar entries.
// Implementations can be backed by a local file, SQLite, or Postgres.
type Store interface {
	List(ctx context.Context, filter ListFilter) ([]Entry, error)
	Get(ctx context.Context, id int64) (*Entry, error)
	Create(ctx context.Context, input EntryInput) (*Entry, error)
	Update(ctx context.Context, id int64, input EntryInput) (*Entry, error)
	UpsertByExternalKey(ctx context.Context, input EntryInput) (*Entry, bool, error)
	Delete(ctx context.Context, id int64) error
	SeedIfEmpty(ctx context.Context, entries []EntryInput) error
}

type fileSnapshot struct {
	NextID  int64   `json:"nextId"`
	Entries []Entry `json:"entries"`
}

// FileStore is a thread-safe, atomic JSON-file-backed Store implementation.
type FileStore struct {
	mu      sync.RWMutex
	path    string
	nextID  int64
	entries []Entry
}

// NewFileStore loads or initializes a FileStore at the given file path.
func NewFileStore(path string) (*FileStore, error) {
	s := &FileStore{
		path:   path,
		nextID: 1,
	}
	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *FileStore) load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		s.entries = []Entry{}
		return nil
	}
	if err != nil {
		return fmt.Errorf("read calendar store: %w", err)
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		s.entries = []Entry{}
		return nil
	}

	var snap fileSnapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		return fmt.Errorf("decode calendar store: %w", err)
	}
	if snap.NextID <= 0 {
		snap.NextID = 1
	}
	for _, e := range snap.Entries {
		if e.ID >= snap.NextID {
			snap.NextID = e.ID + 1
		}
	}
	s.nextID = snap.NextID
	s.entries = snap.Entries
	return nil
}

func (s *FileStore) saveLocked() error {
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create store dir: %w", err)
	}

	snap := fileSnapshot{
		NextID:  s.nextID,
		Entries: s.entries,
	}
	payload, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return fmt.Errorf("encode calendar store: %w", err)
	}

	tmpPath := s.path + ".tmp"
	if err := os.WriteFile(tmpPath, payload, 0o644); err != nil {
		return fmt.Errorf("write temp store: %w", err)
	}
	if err := os.Rename(tmpPath, s.path); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("commit store: %w", err)
	}
	return nil
}

// List returns entries matching the filter, sorted by StartsAt ascending.
func (s *FileStore) List(_ context.Context, filter ListFilter) ([]Entry, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]Entry, 0, len(s.entries))
	for _, e := range s.entries {
		if filter.Status != "" && e.Status != filter.Status {
			continue
		}
		if filter.Type != "" && e.Type != filter.Type {
			continue
		}
		if filter.Realm != "" && !containsRealm(e.Realms, filter.Realm) {
			continue
		}
		if filter.From != nil && e.EndsAt.Before(*filter.From) {
			continue
		}
		if filter.To != nil && e.StartsAt.After(*filter.To) {
			continue
		}
		out = append(out, cloneEntry(e))
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].StartsAt.Equal(out[j].StartsAt) {
			return out[i].ID < out[j].ID
		}
		return out[i].StartsAt.Before(out[j].StartsAt)
	})
	return out, nil
}

// Get returns a single entry by ID.
func (s *FileStore) Get(_ context.Context, id int64) (*Entry, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, e := range s.entries {
		if e.ID == id {
			c := cloneEntry(e)
			return &c, nil
		}
	}
	return nil, ErrNotFound
}

// Create inserts a new entry and persists the store.
func (s *FileStore) Create(_ context.Context, input EntryInput) (*Entry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	entry := Entry{
		ID:            s.nextID,
		Type:          input.Type,
		Subtype:       input.Subtype,
		Title:         input.Title,
		Summary:       input.Summary,
		Rewards:       cloneRewards(input.Rewards),
		StartsAt:      input.StartsAt.UTC(),
		EndsAt:        input.EndsAt.UTC(),
		Realms:        append([]string(nil), input.Realms...),
		SourceURL:     input.SourceURL,
		SourceName:    input.SourceName,
		Status:        input.Status,
		Confidence:    input.Confidence,
		ExternalKey:   input.ExternalKey,
		SourceChanged: input.SourceChanged,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	s.nextID++
	s.entries = append(s.entries, entry)
	if err := s.saveLocked(); err != nil {
		s.entries = s.entries[:len(s.entries)-1]
		s.nextID--
		return nil, err
	}
	c := cloneEntry(entry)
	return &c, nil
}

// Update modifies an existing entry by ID and persists the store.
func (s *FileStore) Update(_ context.Context, id int64, input EntryInput) (*Entry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, existing := range s.entries {
		if existing.ID != id {
			continue
		}
		updated := Entry{
			ID:            existing.ID,
			Type:          input.Type,
			Subtype:       input.Subtype,
			Title:         input.Title,
			Summary:       input.Summary,
			Rewards:       cloneRewards(input.Rewards),
			StartsAt:      input.StartsAt.UTC(),
			EndsAt:        input.EndsAt.UTC(),
			Realms:        append([]string(nil), input.Realms...),
			SourceURL:     input.SourceURL,
			SourceName:    input.SourceName,
			Status:        input.Status,
			Confidence:    input.Confidence,
			ExternalKey:   input.ExternalKey,
			SourceChanged: input.SourceChanged,
			CreatedAt:     existing.CreatedAt,
			UpdatedAt:     time.Now().UTC(),
		}
		s.entries[i] = updated
		if err := s.saveLocked(); err != nil {
			s.entries[i] = existing
			return nil, err
		}
		c := cloneEntry(updated)
		return &c, nil
	}
	return nil, ErrNotFound
}

// UpsertByExternalKey creates an entry if its ExternalKey does not exist yet,
// or updates it only if its dates/title changed and it wasn't manually cancelled.
func (s *FileStore) UpsertByExternalKey(ctx context.Context, input EntryInput) (*Entry, bool, error) {
	if strings.TrimSpace(input.ExternalKey) == "" {
		created, err := s.Create(ctx, input)
		return created, err == nil, err
	}

	s.mu.RLock()
	var existing *Entry
	for _, e := range s.entries {
		if e.ExternalKey == input.ExternalKey {
			c := cloneEntry(e)
			existing = &c
			break
		}
	}
	s.mu.RUnlock()

	if existing == nil {
		created, err := s.Create(ctx, input)
		return created, err == nil, err
	}
	if existing.Status == StatusCancelled {
		return existing, false, nil
	}
	if existing.Title == input.Title &&
		existing.Summary == input.Summary &&
		existing.StartsAt.Equal(input.StartsAt.UTC()) &&
		existing.EndsAt.Equal(input.EndsAt.UTC()) &&
		rewardsEqual(existing.Rewards, input.Rewards) {
		return existing, false, nil
	}
	updated, err := s.Update(ctx, existing.ID, input)
	return updated, err == nil, err
}

// Delete removes an entry by ID and persists the store.
func (s *FileStore) Delete(_ context.Context, id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, existing := range s.entries {
		if existing.ID != id {
			continue
		}
		prev := append([]Entry(nil), s.entries...)
		s.entries = append(s.entries[:i], s.entries[i+1:]...)
		if err := s.saveLocked(); err != nil {
			s.entries = prev
			return err
		}
		return nil
	}
	return ErrNotFound
}

// SeedIfEmpty populates initial entries only when the store has zero entries.
func (s *FileStore) SeedIfEmpty(ctx context.Context, entries []EntryInput) error {
	s.mu.RLock()
	empty := len(s.entries) == 0
	s.mu.RUnlock()
	if !empty {
		return nil
	}
	for _, item := range entries {
		if _, err := s.Create(ctx, item); err != nil {
			return err
		}
	}
	return nil
}

func rewardsEqual(a, b []RewardItem) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Label != b[i].Label || a[i].TankID != b[i].TankID {
			return false
		}
	}
	return true
}

func containsRealm(realms []string, target string) bool {
	for _, r := range realms {
		if strings.EqualFold(r, target) {
			return true
		}
	}
	return false
}

func cloneRewards(in []RewardItem) []RewardItem {
	if len(in) == 0 {
		return []RewardItem{}
	}
	out := make([]RewardItem, len(in))
	copy(out, in)
	return out
}

func cloneEntry(e Entry) Entry {
	e.Rewards = cloneRewards(e.Rewards)
	e.Realms = append([]string(nil), e.Realms...)
	return e
}
