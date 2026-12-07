package calendar

import (
	"fmt"
	"strings"
	"time"
)

const icsTimeFormat = "20060102T150405Z"

// BuildFeedICS renders a full RFC 5545 VCALENDAR feed for a slice of entries.
func BuildFeedICS(entries []Entry, calName string) string {
	var b strings.Builder
	b.WriteString("BEGIN:VCALENDAR\r\n")
	b.WriteString("VERSION:2.0\r\n")
	b.WriteString("PRODID:-//Cupola//WoT Calendar//EN\r\n")
	b.WriteString("CALSCALE:GREGORIAN\r\n")
	b.WriteString("METHOD:PUBLISH\r\n")
	if calName != "" {
		writeFoldedLine(&b, "X-WR-CALNAME:"+escapeICSText(calName))
	}
	for _, e := range entries {
		writeVEvent(&b, e)
	}
	b.WriteString("END:VCALENDAR\r\n")
	return b.String()
}

// BuildEntryICS renders a single-event RFC 5545 VCALENDAR file.
func BuildEntryICS(entry Entry) string {
	return BuildFeedICS([]Entry{entry}, entry.Title)
}

func writeVEvent(b *strings.Builder, e Entry) {
	b.WriteString("BEGIN:VEVENT\r\n")
	writeFoldedLine(b, fmt.Sprintf("UID:cupola-cal-%d@cupola.local", e.ID))
	stamp := e.UpdatedAt
	if stamp.IsZero() {
		stamp = time.Now().UTC()
	}
	b.WriteString("DTSTAMP:" + stamp.UTC().Format(icsTimeFormat) + "\r\n")
	b.WriteString("DTSTART:" + e.StartsAt.UTC().Format(icsTimeFormat) + "\r\n")
	b.WriteString("DTEND:" + e.EndsAt.UTC().Format(icsTimeFormat) + "\r\n")
	writeFoldedLine(b, "SUMMARY:"+escapeICSText(fmt.Sprintf("[%s] %s", strings.ToUpper(e.Type), e.Title)))

	var descParts []string
	if e.Summary != "" {
		descParts = append(descParts, e.Summary)
	}
	if len(e.Rewards) > 0 {
		labels := make([]string, 0, len(e.Rewards))
		for _, r := range e.Rewards {
			labels = append(labels, r.Label)
		}
		descParts = append(descParts, "Rewards: "+strings.Join(labels, ", "))
	}
	if len(e.Realms) > 0 {
		descParts = append(descParts, "Realms: "+strings.ToUpper(strings.Join(e.Realms, ", ")))
	}
	if e.SourceURL != "" {
		descParts = append(descParts, "Source: "+e.SourceURL)
	}
	if len(descParts) > 0 {
		writeFoldedLine(b, "DESCRIPTION:"+escapeICSText(strings.Join(descParts, "\n")))
	}
	if e.SourceURL != "" {
		writeFoldedLine(b, "URL:"+e.SourceURL)
	}
	writeFoldedLine(b, "CATEGORIES:"+strings.ToUpper(e.Type))
	if e.Status == StatusCancelled {
		b.WriteString("STATUS:CANCELLED\r\n")
	} else {
		b.WriteString("STATUS:CONFIRMED\r\n")
	}
	b.WriteString("END:VEVENT\r\n")
}

func escapeICSText(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, "\r\n", `\n`)
	s = strings.ReplaceAll(s, "\n", `\n`)
	s = strings.ReplaceAll(s, ",", `\,`)
	s = strings.ReplaceAll(s, ";", `\;`)
	return s
}

func writeFoldedLine(b *strings.Builder, line string) {
	const maxLen = 75
	if len(line) <= maxLen {
		b.WriteString(line + "\r\n")
		return
	}
	first := true
	for len(line) > 0 {
		limit := maxLen
		if !first {
			limit = maxLen - 1
		}
		if len(line) <= limit {
			if !first {
				b.WriteByte(' ')
			}
			b.WriteString(line + "\r\n")
			break
		}
		if !first {
			b.WriteByte(' ')
		}
		b.WriteString(line[:limit] + "\r\n")
		line = line[limit:]
		first = false
	}
}
