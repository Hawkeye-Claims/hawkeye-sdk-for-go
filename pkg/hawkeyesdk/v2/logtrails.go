package hawkeye

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

type LogTrailID int64

type LogTrailsService struct{ client *Client }

// LogTrail preserves nullable activity fields and the additional Admin fields.
// Hours are not money. Unzoned timestamps and date-only values use UTC.
type LogTrail struct {
	ID         LogTrailID `json:"logtrailid"`
	Date       *time.Time `json:"date"`
	Activity   *string    `json:"activity"`
	User       *string    `json:"user"`
	DateAdded  *time.Time `json:"dateadded"`
	Email      *string    `json:"email"`
	LoggedTime *float64   `json:"loggedtime"`
}

func (entry *LogTrail) UnmarshalJSON(data []byte) error {
	type plain LogTrail
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	if err := normalizeDates(fields, []string{"date", "dateadded"}); err != nil {
		return err
	}
	normalized, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	var decoded plain
	if err := json.Unmarshal(normalized, &decoded); err != nil {
		return err
	}
	*entry = LogTrail(decoded)
	return nil
}

func (s *LogTrailsService) Get(ctx context.Context, number FileNumber, id LogTrailID) (*LogTrail, error) {
	if err := number.Validate(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, fmt.Errorf("%w: log trail ID must be positive", ErrInvalidInput)
	}
	var entry LogTrail
	if err := s.client.get(ctx, fmt.Sprintf("/logtrail/%s/%d", number, id), &entry); err != nil {
		return nil, err
	}
	return &entry, nil
}
