package hawkeye

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
)

// ErrPagination means the server repeated a continuation token. The list result
// is discarded because the SDK cannot establish that it collected every record.
var ErrPagination = errors.New("hawkeye: repeated continuation token")

// collectPages keeps cursors opaque and filters unchanged. Resource services
// decode their own page envelope in fetch. Errors never return partial results.
func collectPages[T any](ctx context.Context, query url.Values, fetch func(url.Values) ([]T, string, error)) ([]T, error) {
	query = cloneQuery(query)
	items := make([]T, 0)
	seen := make(map[string]bool)
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		page, next, err := fetch(cloneQuery(query))
		if err != nil {
			return nil, err
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		items = append(items, page...)
		if next == "" {
			return items, nil
		}
		if seen[next] {
			return nil, ErrPagination
		}
		seen[next] = true
		query.Set("next_page_token", next)
	}
}

func cloneQuery(query url.Values) url.Values {
	cloned := make(url.Values, len(query))
	for key, values := range query {
		cloned[key] = append([]string(nil), values...)
	}
	return cloned
}

// WithPageSize sets the requested page size, from 1 through 50. Omit this option
// to use the server default. Services opt into this shared option explicitly.
func WithPageSize(size int) pageSizeOption { return pageSizeOption{size: size} }

type pageSizeOption struct{ size int }

func (o pageSizeOption) apply(query url.Values) error {
	if o.size < 1 || o.size > 50 {
		return fmt.Errorf("%w: page size must be 1 through 50", ErrInvalidInput)
	}
	query.Set("page_size", strconv.Itoa(o.size))
	return nil
}

func (o pageSizeOption) applyClaimList(cfg *claimListOptions) error {
	return o.apply(cfg.query)
}
