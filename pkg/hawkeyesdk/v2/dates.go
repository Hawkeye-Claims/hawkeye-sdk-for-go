package hawkeye

import (
	"encoding/json"
	"fmt"
	"time"
)

// normalizeDates converts API dates to the RFC3339 representation time.Time
// accepts. Date-only and unzoned values use UTC, independently of time.Local.
func normalizeDates(fields map[string]json.RawMessage, names []string) error {
	for _, name := range names {
		raw, ok := fields[name]
		if !ok || string(raw) == "null" {
			continue
		}
		var text string
		if err := json.Unmarshal(raw, &text); err != nil {
			return fmt.Errorf("hawkeye: invalid %s: %w", name, err)
		}
		parsed, err := parseTimestamp(text)
		if err != nil {
			return fmt.Errorf("hawkeye: invalid %s: %w", name, err)
		}
		fields[name], err = parsed.MarshalJSON()
		if err != nil {
			return err
		}
	}
	return nil
}

// parseTimestamp treats unzoned and date-only values as UTC, not time.Local.
// Offset-bearing timestamps keep their recorded offset.
func parseTimestamp(text string) (time.Time, error) {
	var parsed time.Time
	var err error
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05.999999999", "2006-01-02 15:04:05.999999999", time.DateOnly} {
		parsed, err = time.Parse(layout, text)
		if err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, err
}
