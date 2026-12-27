package importhub

import (
	"strconv"
	"strings"
	"time"
)

// ParseFlexibleDate parses ISO 8601, US (MM/DD/YYYY), EU (DD/MM/YYYY),
// Excel serial dates, and Unix timestamps (seconds or milliseconds).
func ParseFlexibleDate(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02",
		"01/02/2006",
		"1/2/2006",
		"01/02/06",
		"02/01/2006",
		"2/1/2006",
		"02.01.2006",
		"02-01-2006",
		"Jan 2, 2006",
		"January 2, 2006",
		"2006/01/02",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), true
		}
	}
	// Unix seconds / milliseconds
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		if n > 1_000_000_000_000 { // ms
			return time.UnixMilli(n).UTC(), true
		}
		if n > 1_000_000_000 { // seconds
			return time.Unix(n, 0).UTC(), true
		}
	}
	// Excel serial date (days since 1899-12-30)
	if f, err := strconv.ParseFloat(s, 64); err == nil && f > 20000 && f < 80000 {
		base := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
		days := int(f)
		frac := f - float64(days)
		t := base.AddDate(0, 0, days).Add(time.Duration(frac * 24 * float64(time.Hour)))
		return t, true
	}
	return time.Time{}, false
}

// PreferEUDate tries DD/MM/YYYY when ambiguous slash dates appear with day>12.
func PreferEUDate(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	parts := strings.Split(s, "/")
	if len(parts) == 3 {
		d, _ := strconv.Atoi(parts[0])
		m, _ := strconv.Atoi(parts[1])
		if d > 12 && m >= 1 && m <= 12 {
			if t, err := time.Parse("02/01/2006", s); err == nil {
				return t.UTC(), true
			}
			if t, err := time.Parse("2/1/2006", s); err == nil {
				return t.UTC(), true
			}
		}
	}
	return ParseFlexibleDate(s)
}
