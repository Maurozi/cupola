package calendar

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFileStoreAndServiceLifecycle(t *testing.T) {
	ctx := context.Background()
	store, err := NewFileStore(filepath.Join(t.TempDir(), "calendar.json"))
	if err != nil {
		t.Fatalf("NewFileStore: %v", err)
	}
	svc := NewService(store, nil, map[int64]bool{12345: true}, "secret-key")

	now := time.Now().UTC().Truncate(time.Second)
	draft, err := svc.Create(ctx, EntryInput{
		Type:       TypeMarket,
		Title:      "Black Market Lot",
		StartsAt:   now,
		EndsAt:     now.Add(24 * time.Hour),
		Realms:     []string{"eu"},
		Status:     StatusDraft,
		Confidence: ConfidenceRumored,
	})
	if err != nil {
		t.Fatalf("Create draft: %v", err)
	}

	// Drafts must not appear in public listing
	pub, err := svc.ListPublic(ctx, ListFilter{})
	if err != nil {
		t.Fatalf("ListPublic: %v", err)
	}
	if len(pub) != 0 {
		t.Fatalf("expected 0 public entries, got %d", len(pub))
	}

	// Approve draft -> appears in public listing
	_, err = svc.Update(ctx, draft.ID, EntryInput{
		Type:       draft.Type,
		Title:      draft.Title,
		StartsAt:   draft.StartsAt,
		EndsAt:     draft.EndsAt,
		Realms:     draft.Realms,
		Status:     StatusConfirmed,
		Confidence: ConfidenceOfficial,
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}

	pub, err = svc.ListPublic(ctx, ListFilter{Realm: "eu"})
	if err != nil || len(pub) != 1 {
		t.Fatalf("expected 1 public entry for eu, got %d (err=%v)", len(pub), err)
	}

	ics := BuildFeedICS(pub, "WoT Calendar")
	if !strings.Contains(ics, "BEGIN:VCALENDAR") || !strings.Contains(ics, "Black Market Lot") {
		t.Fatalf("unexpected ICS output: %s", ics)
	}

	if err := svc.AuthorizeAdmin(ctx, "eu", 0, "", "secret-key"); err != nil {
		t.Fatalf("expected api key auth to succeed, got %v", err)
	}
	if err := svc.AuthorizeAdmin(ctx, "eu", 0, "", "wrong"); err == nil {
		t.Fatalf("expected wrong api key to fail")
	}

	sampleHTML := `<p>Festive Token Store #1 2026-11-30 at 16:00:00 – 2026-12-02 at 16:00:00 ( UTC ) Drop after 180 minutes: 5 Festive Tokens Festive Token Store #2 2026-12-02 at 16:00:00 – 2026-12-04 at 16:00:00 ( UTC )</p>`
	parsed := ParseCampaignsFromArticleHTML(sampleHTML, "Festive Token Store", "https://worldoftanks.eu/en/news/live-streams/festive-token-store-winter-2026/")
	if len(parsed) != 2 {
		t.Fatalf("expected 2 parsed campaigns, got %d", len(parsed))
	}
	if parsed[0].Title != "Festive Token Store #1" || parsed[1].Title != "Festive Token Store #2" {
		t.Fatalf("unexpected parsed titles: %q, %q", parsed[0].Title, parsed[1].Title)
	}
}
