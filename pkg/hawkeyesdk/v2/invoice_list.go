package hawkeye

import (
	"context"
	"fmt"
	"net/url"
)

// List collects every matching invoice in server order on the selected route.
// Any failure returns nil rather than a partial list. No file number filter is sent.
func (s *InvoicesService) List(ctx context.Context, options ...InvoiceListOption) ([]Invoice, error) {
	cfg := invoiceListOptions{query: make(url.Values)}
	for _, option := range options {
		if option == nil {
			return nil, fmt.Errorf("%w: nil invoice list option", ErrInvalidInput)
		}
		if err := option.applyInvoiceList(&cfg); err != nil {
			return nil, err
		}
	}
	return collectPages(ctx, cfg.query, func(query url.Values) ([]Invoice, string, error) {
		var page struct {
			Invoices []Invoice `json:"invoices"`
			Next     string    `json:"next_page_token"`
		}
		path := "/invoices"
		if encoded := query.Encode(); encoded != "" {
			path += "?" + encoded
		}
		if err := s.client.get(ctx, path, &page); err != nil {
			return nil, "", err
		}
		return page.Invoices, page.Next, nil
	})
}
