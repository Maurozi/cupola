package calendar

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const euRSSURL = "https://worldoftanks.eu/en/rss/news/"

type rssDocument struct {
	Channel struct {
		Items []rssItem `xml:"item"`
	} `xml:"channel"`
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
	Category    string `xml:"category"`
}

var (
	htmlTagRe     = regexp.MustCompile(`<[^>]+>`)
	whitespaceRe  = regexp.MustCompile(`\s+`)
	utcCampaignRe = regexp.MustCompile(`([A-Za-z0-9][A-Za-z0-9\s:#'&\-]{2,48}?)\s+(\d{4}-\d{2}-\d{2}\s+at\s+\d{2}:\d{2}:\d{2})\s*[–\-]\s*(\d{4}-\d{2}-\d{2}\s+at\s+\d{2}:\d{2}:\d{2})\s*\(\s*UTC\s*\)`)
	dailyDropRe   = regexp.MustCompile(`(\d{4}-\d{2}-\d{2}\s+\d{2}:\d{2})\s+UTC\s+Your local time\s+(\d+)\s+min\s+`)
	monthRangeRe  = regexp.MustCompile(`(January|February|March|April|May|June|July|August|September|October|November|December)\s+(\d{1,2})(?:,\s*(\d{4}))?\s*(?:–|-|to|through)\s*(January|February|March|April|May|June|July|August|September|October|November|December)\s+(\d{1,2})(?:,\s*(\d{4}))?`)
)

// Ingestor fetches official World of Tanks EU announcements and extracts structured campaign windows.
type Ingestor struct {
	client *http.Client
}

// NewIngestor constructs a WoT EU RSS + article ingestor.
func NewIngestor() *Ingestor {
	return &Ingestor{
		client: &http.Client{Timeout: 15 * time.Second},
	}
}

// FetchEUCampaigns reads the WoT EU RSS feed and automatically extracts Twitch Drops, Sales, and Events.
func (ing *Ingestor) FetchEUCampaigns(ctx context.Context) ([]EntryInput, error) {
	body, err := ing.fetchURL(ctx, euRSSURL)
	if err != nil {
		return nil, fmt.Errorf("fetch EU RSS: %w", err)
	}

	var doc rssDocument
	if err := xml.Unmarshal(body, &doc); err != nil {
		return nil, fmt.Errorf("parse EU RSS: %w", err)
	}

	var results []EntryInput
	seenURL := make(map[string]bool)

	for _, item := range doc.Channel.Items {
		link := strings.TrimSpace(item.Link)
		if link == "" || seenURL[link] {
			continue
		}
		seenURL[link] = true

		cat := strings.ToLower(strings.TrimSpace(item.Category))
		lowerLink := strings.ToLower(link)
		lowerTitle := strings.ToLower(item.Title)

		// Skip technical micropatch / update notes
		if cat == "updates" || strings.Contains(lowerLink, "/updates/") {
			continue
		}

		isDrops := cat == "live streams" || strings.Contains(lowerLink, "/live-streams/") || strings.Contains(lowerTitle, "twitch drop")
		isSale := cat == "specials" || strings.Contains(lowerLink, "/specials/")

		articleBytes, err := ing.fetchURL(ctx, link)
		if err != nil {
			continue
		}
		articleHTML := string(articleBytes)

		if isDrops {
			if parsed := ParseCampaignsFromArticleHTML(articleHTML, item.Title, link); len(parsed) > 0 {
				results = append(results, parsed...)
				continue
			}
		}

		// Any article (such as WoT Monthly) can embed daily Twitch Drops blocks (e.g. 12 Days of Tankmas)
		if daily := ParseDailyTwitchDropsFromArticleHTML(articleHTML, item.Title, link); len(daily) > 0 {
			results = append(results, daily...)
		}

		pubAt := parseRSSPubDate(item.PubDate)
		entryType := TypeEvent
		if isDrops {
			entryType = TypeDrop
		} else if isSale {
			entryType = TypeMarket
		}

		if entry, ok := ParseDateRangeFromArticleHTML(articleHTML, item.Title, item.Description, link, entryType, pubAt); ok {
			results = append(results, entry)
		}
	}

	return results, nil
}

// ParseCampaignsFromArticleHTML extracts UTC campaign windows and their drop tiers from a worldoftanks.eu article HTML page.
func ParseCampaignsFromArticleHTML(html, articleTitle, articleURL string) []EntryInput {
	plain := htmlTagRe.ReplaceAllString(html, " ")
	plain = whitespaceRe.ReplaceAllString(plain, " ")

	indices := utcCampaignRe.FindAllStringSubmatchIndex(plain, -1)
	if len(indices) == 0 {
		return nil
	}

	var out []EntryInput
	seenKey := make(map[string]bool)

	for i, idx := range indices {
		rawName := cleanCampaignName(plain[idx[2]:idx[3]])
		if rawName == "" {
			continue
		}
		startAt, err1 := parseWoTUTCTime(plain[idx[4]:idx[5]])
		endAt, err2 := parseWoTUTCTime(plain[idx[6]:idx[7]])
		if err1 != nil || err2 != nil || endAt.Before(startAt) {
			continue
		}

		key := fmt.Sprintf("wot-eu:%s:%d", strings.ToLower(rawName), startAt.Unix())
		if seenKey[key] {
			continue
		}
		seenKey[key] = true

		segEnd := len(plain)
		var segment string
		if i+1 < len(indices) {
			nextDateStart := indices[i+1][4]
			nextTitle := cleanCampaignName(plain[indices[i+1][2]:indices[i+1][3]])
			segment = plain[idx[1]:nextDateStart]
			if nextTitle != "" {
				if pos := strings.LastIndex(segment, nextTitle); pos != -1 {
					segment = segment[:pos]
				}
			}
		} else {
			if idx[1]+350 < segEnd {
				segEnd = idx[1] + 350
			}
			segment = plain[idx[1]:segEnd]
		}
		rewards := extractDropsFromSegment(segment)
		if len(rewards) == 0 {
			rewards = []RewardItem{{Label: "Twitch drops"}}
		}

		rewardLabels := make([]string, len(rewards))
		for j, rw := range rewards {
			rewardLabels[j] = rw.Label
		}
		summary := fmt.Sprintf("Watch any Drops-enabled World of Tanks EU stream during this window (%s).", strings.TrimSpace(articleTitle))
		if len(rewards) > 0 && rewards[0].Label != "Twitch drops" {
			summary = fmt.Sprintf("Watch any Drops-enabled World of Tanks EU stream to earn: %s.", strings.Join(rewardLabels, " · "))
		}

		out = append(out, EntryInput{
			Type:        TypeDrop,
			Subtype:     "twitch_drops",
			Title:       rawName,
			Summary:     summary,
			Rewards:     rewards,
			StartsAt:    startAt,
			EndsAt:      endAt,
			Realms:      []string{"eu"},
			SourceURL:   articleURL,
			SourceName:  "World of Tanks EU",
			Status:      StatusConfirmed,
			Confidence:  ConfidenceOfficial,
			ExternalKey: key,
		})
	}
	return out
}

var dropMinutesRe = regexp.MustCompile(`^(\d+)\s+minutes?:\s*(.+)$`)

func extractDropsFromSegment(segment string) []RewardItem {
	parts := strings.Split(segment, "Drop after ")
	var rewards []RewardItem
	for _, part := range parts[1:] {
		trimmed := strings.TrimSpace(part)
		m := dropMinutesRe.FindStringSubmatch(trimmed)
		if m == nil {
			continue
		}
		mins := m[1]
		rewardText := strings.TrimSpace(m[2])
		// Trim any trailing campaign title or navigation text if this was the last campaign
		if idx := strings.Index(rewardText, " View campaign"); idx != -1 {
			rewardText = strings.TrimSpace(rewardText[:idx])
		}
		if idx := strings.Index(rewardText, " Close campaign"); idx != -1 {
			rewardText = strings.TrimSpace(rewardText[:idx])
		}
		if rewardText != "" {
			rewards = append(rewards, RewardItem{
				Label: fmt.Sprintf("%sm: %s", mins, rewardText),
			})
		}
	}
	return rewards
}

func cleanCampaignName(s string) string {
	s = strings.TrimSpace(s)
	// Strip trailing reward prefixes that precede the next campaign name in flattened HTML
	for _, sep := range []string{": ", "Drops ", "Organizer ", "Firefighter ", "Hand ", "Tokens "} {
		if idx := strings.LastIndex(s, sep); idx != -1 && idx+len(sep) < len(s) {
			candidate := strings.TrimSpace(s[idx+len(sep):])
			if len(candidate) >= 4 {
				s = candidate
			}
		}
	}
	return strings.TrimSpace(s)
}

func parseWoTUTCTime(s string) (time.Time, error) {
	normalized := strings.ReplaceAll(strings.TrimSpace(s), " at ", " ")
	return time.ParseInLocation("2006-01-02 15:04:05", normalized, time.UTC)
}

// ParseDailyTwitchDropsFromArticleHTML extracts daily drop windows formatted as
// "YYYY-MM-DD HH:MM UTC Your local time <N> min ..." (e.g. 12 Days of Tankmas in WoT Monthly).
func ParseDailyTwitchDropsFromArticleHTML(html, articleTitle, articleURL string) []EntryInput {
	plain := htmlTagRe.ReplaceAllString(html, " ")
	plain = whitespaceRe.ReplaceAllString(plain, " ")

	indices := dailyDropRe.FindAllStringSubmatchIndex(plain, -1)
	if len(indices) == 0 {
		return nil
	}

	prefix := strings.TrimSpace(articleTitle)
	if strings.Contains(strings.ToLower(plain), "12 days of tankmas") {
		prefix = "Tankmas"
	}

	parsedStarts := make([]time.Time, len(indices))
	for i, idx := range indices {
		t, err := time.ParseInLocation("2006-01-02 15:04", plain[idx[2]:idx[3]], time.UTC)
		if err != nil {
			continue
		}
		parsedStarts[i] = t
	}

	var out []EntryInput
	for i, idx := range indices {
		startAt := parsedStarts[i]
		if startAt.IsZero() {
			continue
		}
		endAt := startAt.Add(24 * time.Hour)
		if i+1 < len(parsedStarts) && !parsedStarts[i+1].IsZero() && parsedStarts[i+1].After(startAt) && parsedStarts[i+1].Sub(startAt) <= 36*time.Hour {
			endAt = parsedStarts[i+1]
		}

		watchMins := plain[idx[4]:idx[5]]
		segEnd := len(plain)
		if i+1 < len(indices) {
			segEnd = indices[i+1][0]
		} else if idx[1]+260 < segEnd {
			segEnd = idx[1] + 260
		}
		desc := strings.TrimSpace(plain[idx[1]:segEnd])
		if cut := strings.Index(desc, " Watch "); cut != -1 && cut > 10 {
			desc = strings.TrimSpace(desc[:cut])
		}
		if len(desc) > 220 {
			desc = strings.TrimSpace(desc[:220]) + "..."
		}

		title := fmt.Sprintf("%s #%d", prefix, i+1)
		sourceLink := articleURL
		if prefix == "Tankmas" && !strings.Contains(articleURL, "#") {
			sourceLink = articleURL + "#tankmas"
		}

		out = append(out, EntryInput{
			Type:        TypeDrop,
			Subtype:     "twitch_drops",
			Title:       title,
			Summary:     fmt.Sprintf("Watch %s min on Drops-enabled World of Tanks EU streams. %s", watchMins, desc),
			Rewards:     []RewardItem{{Label: fmt.Sprintf("%sm watch time", watchMins)}},
			StartsAt:    startAt,
			EndsAt:      endAt,
			Realms:      []string{"eu"},
			SourceURL:   sourceLink,
			SourceName:  "World of Tanks EU",
			Status:      StatusConfirmed,
			Confidence:  ConfidenceOfficial,
			ExternalKey: fmt.Sprintf("wot-eu-daily:%s:%d", strings.ToLower(prefix), startAt.Unix()),
		})
	}
	return out
}

// ParseDateRangeFromArticleHTML extracts a human-readable month/day range from an EU portal article.
func ParseDateRangeFromArticleHTML(html, title, description, articleURL, entryType string, pubAt time.Time) (EntryInput, bool) {
	plain := htmlTagRe.ReplaceAllString(html, " ")
	plain = whitespaceRe.ReplaceAllString(plain, " ")

	m := monthRangeRe.FindStringSubmatch(plain)
	if m == nil {
		return EntryInput{}, false
	}

	baseYear := pubAt.UTC().Year()
	if baseYear < 2020 {
		baseYear = time.Now().UTC().Year()
	}

	startMonth, err1 := parseMonthName(m[1])
	endMonth, err2 := parseMonthName(m[4])
	if err1 != nil || err2 != nil {
		return EntryInput{}, false
	}
	var startDay, endDay int
	if _, err := fmt.Sscanf(m[2], "%d", &startDay); err != nil {
		return EntryInput{}, false
	}
	if _, err := fmt.Sscanf(m[5], "%d", &endDay); err != nil {
		return EntryInput{}, false
	}

	startYear := baseYear
	if m[3] != "" {
		_, _ = fmt.Sscanf(m[3], "%d", &startYear)
	}
	endYear := startYear
	if m[6] != "" {
		_, _ = fmt.Sscanf(m[6], "%d", &endYear)
	} else if endMonth < startMonth {
		endYear = startYear + 1
	}

	startsAt := time.Date(startYear, startMonth, startDay, 6, 0, 0, 0, time.UTC)
	endsAt := time.Date(endYear, endMonth, endDay, 6, 0, 0, 0, time.UTC)
	if endsAt.Before(startsAt) {
		return EntryInput{}, false
	}

	summary := strings.TrimSpace(htmlTagRe.ReplaceAllString(description, " "))
	summary = whitespaceRe.ReplaceAllString(summary, " ")
	if summary == "" {
		summary = strings.TrimSpace(title)
	}

	return EntryInput{
		Type:        entryType,
		Title:       strings.TrimSpace(title),
		Summary:     summary,
		Rewards:     []RewardItem{},
		StartsAt:    startsAt,
		EndsAt:      endsAt,
		Realms:      []string{"eu"},
		SourceURL:   articleURL,
		SourceName:  "World of Tanks EU",
		Status:      StatusConfirmed,
		Confidence:  ConfidenceOfficial,
		ExternalKey: "wot-eu-rss:" + strings.TrimSpace(articleURL),
	}, true
}

func parseMonthName(name string) (time.Month, error) {
	t, err := time.Parse("January", strings.TrimSpace(name))
	if err != nil {
		return 0, err
	}
	return t.Month(), nil
}

func parseRSSPubDate(raw string) time.Time {
	raw = strings.TrimSpace(raw)
	for _, layout := range []string{time.RFC1123, time.RFC1123Z} {
		if t, err := time.Parse(layout, raw); err == nil {
			return t.UTC()
		}
	}
	return time.Now().UTC()
}

func (ing *Ingestor) fetchURL(ctx context.Context, rawURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	resp, err := ing.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 4<<20))
}
