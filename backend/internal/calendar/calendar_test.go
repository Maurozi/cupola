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
	svc := NewService(store)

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

	sampleHTML := `<p>Festive Token Store #1 2026-11-30 at 16:00:00 – 2026-12-02 at 16:00:00 ( UTC ) Drop after 180 minutes: 5 Festive Tokens Drop after 240 minutes: 5 directives: Steady Hand Festive Token Store #2 2026-12-02 at 16:00:00 – 2026-12-04 at 16:00:00 ( UTC )</p>`
	parsed := ParseCampaignsFromArticleHTML(sampleHTML, "Festive Token Store", "https://worldoftanks.eu/en/news/live-streams/festive-token-store-winter-2026/")
	if len(parsed) != 2 {
		t.Fatalf("expected 2 parsed campaigns, got %d", len(parsed))
	}
	if parsed[0].Title != "Festive Token Store #1" || parsed[1].Title != "Festive Token Store #2" {
		t.Fatalf("unexpected parsed titles: %q, %q", parsed[0].Title, parsed[1].Title)
	}
	if len(parsed[0].Rewards) != 2 || parsed[0].Rewards[0].Label != "180m: 5 Festive Tokens" {
		t.Fatalf("expected 2 extracted drops on #1, got %+v", parsed[0].Rewards)
	}

	pubAt := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	saleEntry, ok := ParseDateRangeFromArticleHTML(
		`<div>Available December 7 – December 14</div>`,
		"Festive Offers Week 2",
		"<p>Four festive premiums.</p>",
		"https://worldoftanks.eu/en/news/specials/december-offers-2026-week-2/",
		TypeMarket,
		pubAt,
	)
	if !ok || saleEntry.Type != TypeMarket || saleEntry.StartsAt.Day() != 7 || saleEntry.EndsAt.Day() != 14 {
		t.Fatalf("expected parsed market date range Dec 7-14, got ok=%v %+v", ok, saleEntry)
	}

	tankmasHTML := `<div id="tankmas">12 Days of Tankmas returns 2026-12-02 13:00 UTC Your local time 180 min 1 Consumables Bundle 2026-12-03 13:00 UTC Your local time 180 min 1 Universal Booklet</div>`
	tankmas := ParseDailyTwitchDropsFromArticleHTML(tankmasHTML, "WoT Monthly: December", "https://worldoftanks.eu/en/news/general-news/wot-monthly-december-2026/")
	if len(tankmas) != 2 || tankmas[0].Title != "Tankmas #1" || tankmas[1].Title != "Tankmas #2" {
		t.Fatalf("expected 2 Tankmas drops, got %+v", tankmas)
	}
}
