package hawkeye

import (
	"context"
	"fmt"
	"net/url"
)

// FinancialListOption applies only to Financials.List.
type FinancialListOption interface {
	applyFinancialList(*financialListOptions) error
}

type financialListOptions struct {
	query url.Values
}

func (o pageSizeOption) applyFinancialList(cfg *financialListOptions) error {
	return o.apply(cfg.query)
}

// List collects every payment for a valid file number in server order.
// Any failure returns nil rather than partial results. Amounts retain their
// recorded signs independently of Outbound and IndemnityPayment.
func (s *FinancialsService) List(ctx context.Context, number FileNumber, options ...FinancialListOption) ([]Financial, error) {
	if err := number.Validate(); err != nil {
		return nil, err
	}
	cfg := financialListOptions{query: url.Values{"filenumber": {number.String()}}}
	for _, option := range options {
		if option == nil {
			return nil, fmt.Errorf("%w: nil financial list option", ErrInvalidInput)
		}
		if err := option.applyFinancialList(&cfg); err != nil {
			return nil, err
		}
	}
	return collectPages(ctx, cfg.query, func(query url.Values) ([]Financial, string, error) {
		var page struct {
			Financials []Financial `json:"financials"`
			Next       string      `json:"next_page_token"`
		}
		if err := s.client.get(ctx, "/financials?"+query.Encode(), &page); err != nil {
			return nil, "", err
		}
		return page.Financials, page.Next, nil
	})
}
