package hawkeye

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"
)

type logTrailListOptions struct {
	query    url.Values
	maxPages int
}

type LogTrailListOption interface {
	applyLogTrailList(*logTrailListOptions) error
}

type logTrailListOption func(*logTrailListOptions) error

func (option logTrailListOption) applyLogTrailList(options *logTrailListOptions) error {
	return option(options)
}

func (option pageSizeOption) applyLogTrailList(options *logTrailListOptions) error {
	return option.apply(options.query)
}

// WithLogTrailPageLimit stops List after at most n pages. Omit it to read all
// pages. Combine with WithPageSize(1) and a limit of 1 for the first entry.
func WithLogTrailPageLimit(n int) LogTrailListOption {
	return logTrailListOption(func(options *logTrailListOptions) error {
		if n < 1 {
			return fmt.Errorf("%w: log trail page limit must be positive", ErrInvalidInput)
		}
		options.maxPages = n
		return nil
	})
}

// WithLogTrailUser filters by creator name, using a case-insensitive substring.
func WithLogTrailUser(user string) LogTrailListOption {
	return logTrailListOption(func(options *logTrailListOptions) error {
		if strings.TrimSpace(user) == "" {
			return fmt.Errorf("%w: empty log trail user filter", ErrInvalidInput)
		}
		options.query.Set("user", user)
		return nil
	})
}

// WithLogTrailDateRange includes both calendar dates, ignoring times of day.
// Customer filters activity Date; Admin filters DateAdded instead.
// A zero endpoint omits that bound. At least one bound must be supplied.
func WithLogTrailDateRange(from, to time.Time) LogTrailListOption {
	return logTrailListOption(func(options *logTrailListOptions) error {
		start, end := from.Format(time.DateOnly), to.Format(time.DateOnly)
		if (from.IsZero() && to.IsZero()) ||
			(!from.IsZero() && (from.Year() < 1 || from.Year() > 9999)) ||
			(!to.IsZero() && (to.Year() < 1 || to.Year() > 9999)) ||
			(!from.IsZero() && !to.IsZero() && start > end) {
			return fmt.Errorf("%w: invalid log trail date range", ErrInvalidInput)
		}
		options.query.Del("datefrom")
		options.query.Del("dateto")
		if !from.IsZero() {
			options.query.Set("datefrom", start)
		}
		if !to.IsZero() {
			options.query.Set("dateto", end)
		}
		return nil
	})
}

// List collects entries in server order up to the optional page limit.
// Any error discards partial data.
func (s *LogTrailsService) List(ctx context.Context, number FileNumber, options ...LogTrailListOption) ([]LogTrail, error) {
	if err := number.Validate(); err != nil {
		return nil, err
	}
	opts := logTrailListOptions{query: make(url.Values)}
	for _, option := range options {
		if option == nil {
			return nil, fmt.Errorf("%w: nil log trail list option", ErrInvalidInput)
		}
		if err := option.applyLogTrailList(&opts); err != nil {
			return nil, err
		}
	}
	pages := 0
	return collectPages(ctx, opts.query, func(query url.Values) ([]LogTrail, string, error) {
		var page struct {
			Entries []LogTrail `json:"logtrail"`
			Next    string     `json:"next_page_token"`
		}
		path := "/logtrail/" + number.String()
		if encoded := query.Encode(); encoded != "" {
			path += "?" + encoded
		}
		if err := s.client.get(ctx, path, &page); err != nil {
			return nil, "", err
		}
		pages++
		if pages == opts.maxPages {
			return page.Entries, "", nil
		}
		return page.Entries, page.Next, nil
	})
}
