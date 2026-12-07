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
	Title string `xml:"title"`
	Link  string `xml:"link"`
}

var (
	htmlTagRe     = regexp.MustCompile(`<[^>]+>`)
	whitespaceRe  = regexp.MustCompile(`\s+`)
	utcCampaignRe = regexp.MustCompile(`([A-Za-z0-9][A-Za-z0-9\s:#'&\-]{2,48}?)\s+(\d{4}-\d{2}-\d{2}\s+at\s+\d{2}:\d{2}:\d{2})\s*[–\-]\s*(\d{4}-\d{2}-\d{2}\s+at\s+\d{2}:\d{2}:\d{2})\s*\(\s*UTC\s*\)`)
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

// FetchEUCampaigns reads the WoT EU RSS feed and extracts official Twitch Drops campaign windows.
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
		lowerLink := strings.ToLower(link)
		lowerTitle := strings.ToLower(item.Title)
		if !strings.Contains(lowerLink, "/live-streams/") && !strings.Contains(lowerTitle, "twitch drop") {
			continue
		}
		seenURL[link] = true

		articleHTML, err := ing.fetchURL(ctx, link)
		if err != nil {
			continue
		}
		parsed := ParseCampaignsFromArticleHTML(string(articleHTML), item.Title, link)
		results = append(results, parsed...)
	}

	return results, nil
}

// ParseCampaignsFromArticleHTML extracts UTC campaign windows from a worldoftanks.eu article HTML page.
func ParseCampaignsFromArticleHTML(html, articleTitle, articleURL string) []EntryInput {
	plain := htmlTagRe.ReplaceAllString(html, " ")
	plain = whitespaceRe.ReplaceAllString(plain, " ")

	matches := utcCampaignRe.FindAllStringSubmatch(plain, -1)
	if len(matches) == 0 {
		return nil
	}

	var out []EntryInput
	seenKey := make(map[string]bool)

	for _, m := range matches {
		rawName := cleanCampaignName(m[1])
		if rawName == "" {
			continue
		}
		startAt, err1 := parseWoTUTCTime(m[2])
		endAt, err2 := parseWoTUTCTime(m[3])
		if err1 != nil || err2 != nil || endAt.Before(startAt) {
			continue
		}

		key := fmt.Sprintf("wot-eu:%s:%d", strings.ToLower(rawName), startAt.Unix())
		if seenKey[key] {
			continue
		}
		seenKey[key] = true

		out = append(out, EntryInput{
			Type:        TypeDrop,
			Subtype:     "twitch_drops",
			Title:       rawName,
			Summary:     fmt.Sprintf("Official World of Tanks EU Twitch Drops campaign from %s.", strings.TrimSpace(articleTitle)),
			Rewards:     []RewardItem{{Label: "Twitch Drops"}},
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
