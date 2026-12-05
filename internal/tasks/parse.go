package tasks

import (
	"regexp"
	"strings"
	"time"

	"github.com/olebedev/when"
	"github.com/olebedev/when/rules/en"
)

var whenParser = func() *when.Parser {
	p := when.New(nil)
	p.Add(en.All...)
	return p
}()

// formatDue renders a parsed time as the stored due value: "YYYY-MM-DD" for
// date-only phrases, "YYYY-MM-DD HH:MM" when a time was given.
func formatDue(t time.Time) string {
	if t.Hour() == 0 && t.Minute() == 0 && t.Second() == 0 {
		return t.Format("2006-01-02")
	}
	return t.Format("2006-01-02 15:04")
}

// ParseDue resolves a natural-language or ISO date/time expression into the
// stored due format. Returns nil,nil when nothing parseable is found.
func ParseDue(text string) *string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	// Accept ISO inputs verbatim (normalised).
	for _, layout := range []string{"2006-01-02", "2006-01-02 15:04", "2006-01-02T15:04", time.RFC3339} {
		if t, err := time.ParseInLocation(layout, text, time.Local); err == nil {
			s := formatDue(t)
			return &s
		}
	}
	res, err := whenParser.Parse(text, time.Now())
	if err != nil || res == nil {
		return nil
	}
	s := formatDue(dueTime(res))
	return &s
}

// dueTime zeroes the clock when the matched phrase carries no explicit time
// ("tomorrow", "next friday") so date-only matches stay date-only.
func dueTime(res *when.Result) time.Time {
	t := res.Time
	if hasTimeHint(res.Text) {
		return t
	}
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

var timeHintRe = regexp.MustCompile(`(?i)(\d\s*(am|pm|a\.m\.|p\.m\.|h|:\d{2})|\b(noon|midnight|morning|afternoon|evening|night|tonight)\b)`)

func hasTimeHint(s string) bool { return timeHintRe.MatchString(s) }

// ParseTitle extracts a date phrase from a task title.
// Returns the cleaned title and the resolved due value (nil if none).
// Only a match at the start or end of the title is extracted, so phrases like
// "write report for monday team" don't mangle the middle of a title.
func ParseTitle(title string) (string, *string) {
	res, err := whenParser.Parse(title, time.Now())
	if err != nil || res == nil {
		return title, nil
	}
	// Reject trivially short/fuzzy matches ("in", "at") that aren't real dates.
	matched := strings.TrimSpace(res.Text)
	if len(matched) < 3 {
		return title, nil
	}
	start, end := res.Index, res.Index+len(res.Text)
	if start != 0 && end != len(title) {
		return title, nil
	}
	clean := strings.TrimSpace(title[:start] + title[end:])
	if clean == "" {
		return title, nil // don't let the date consume the whole title
	}
	// Tidy leftover joiners/punctuation at the boundary.
	clean = strings.TrimRight(clean, " ,;:-–—")
	clean = strings.TrimLeft(clean, " ,;:-–—")
	due := formatDue(dueTime(res))
	return clean, &due
}
