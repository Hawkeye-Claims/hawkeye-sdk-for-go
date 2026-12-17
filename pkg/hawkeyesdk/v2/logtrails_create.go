package hawkeye

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"
)

// CreateLogTrailInput requires a claim and nonblank activity. A zero Date leaves
// today's date to the server. Nonzero dates use their own calendar date.
type CreateLogTrailInput struct {
	FileNumber FileNumber
	Activity   string
	Date       time.Time
}

type logTrailCreateOptions struct {
	writeOptions   `json:"-"`
	LoggedTime     *float64 `json:"loggedtime,omitempty"`
	NotifyAdjuster *bool    `json:"notify_adjuster,omitempty"`
}

// LogTrailCreateOption is sealed to the options supported by LogTrails.Create.
type LogTrailCreateOption interface {
	applyLogTrailCreate(*logTrailCreateOptions) error
}

type logTrailCreateOption func(*logTrailCreateOptions) error

func (option logTrailCreateOption) applyLogTrailCreate(options *logTrailCreateOptions) error {
	return option(options)
}

func (option WriteOption) applyLogTrailCreate(options *logTrailCreateOptions) error {
	if option == nil {
		return fmt.Errorf("%w: nil write option", ErrInvalidInput)
	}
	return option(&options.writeOptions)
}

// WithLogTrailHours records nonnegative finite hours. Requires Admin access,
// including when zero hours are supplied.
func WithLogTrailHours(hours float64) LogTrailCreateOption {
	return logTrailCreateOption(func(options *logTrailCreateOptions) error {
		if hours < 0 || math.IsNaN(hours) || math.IsInf(hours, 0) {
			return fmt.Errorf("%w: logged hours must be nonnegative and finite", ErrInvalidInput)
		}
		options.LoggedTime = &hours
		return nil
	})
}

// WithLogTrailNotifyAdjuster requires Admin access, even when false.
// Admin defaults to no notification. Customer creates always notify the
// adjuster when an email is on file and cannot override that behavior.
func WithLogTrailNotifyAdjuster(notify bool) LogTrailCreateOption {
	return logTrailCreateOption(func(options *logTrailCreateOptions) error {
		options.NotifyAdjuster = &notify
		return nil
	})
}

// LogTrailCreateResult is an acknowledgment, not a retrieved log entry.
type LogTrailCreateResult struct {
	ID      LogTrailID `json:"logtrailid"`
	Message string     `json:"message"`
	Error   int        `json:"error"`
	Success bool       `json:"success"`
}

// Create validates input before sending one request. It never retries writes.
// Future dates are rejected using today's date in the supplied date's location;
// the server remains authoritative for its own calendar and permissions.
func (s *LogTrailsService) Create(ctx context.Context, input CreateLogTrailInput, options ...LogTrailCreateOption) (*LogTrailCreateResult, error) {
	if err := input.FileNumber.Validate(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(input.Activity) == "" {
		return nil, fmt.Errorf("%w: activity is required", ErrInvalidInput)
	}
	var date string
	if !input.Date.IsZero() {
		date = input.Date.Format(time.DateOnly)
		if input.Date.Year() < 1 || input.Date.Year() > 9999 ||
			date > time.Now().In(input.Date.Location()).Format(time.DateOnly) {
			return nil, fmt.Errorf("%w: invalid or future activity date", ErrInvalidInput)
		}
	}
	var opts logTrailCreateOptions
	for _, option := range options {
		if option == nil {
			return nil, fmt.Errorf("%w: nil log trail create option", ErrInvalidInput)
		}
		if err := option.applyLogTrailCreate(&opts); err != nil {
			return nil, err
		}
	}
	if !s.client.isAdmin() && (opts.LoggedTime != nil || opts.NotifyAdjuster != nil) {
		return nil, fmt.Errorf("%w: logged hours and adjuster notification require Admin access", ErrInvalidInput)
	}
	body := struct {
		FileNumber FileNumber `json:"filenumber"`
		Activity   string     `json:"activity"`
		Date       string     `json:"date,omitempty"`
		logTrailCreateOptions
	}{input.FileNumber, input.Activity, date, opts}
	var result LogTrailCreateResult
	if err := s.client.post(ctx, "/logtrail", body, &result, opts.userID); err != nil {
		return nil, err
	}
	return &result, nil
}
