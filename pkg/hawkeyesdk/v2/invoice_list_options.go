package hawkeye

import (
	"fmt"
	"net/url"
	"strconv"
)

// InvoiceListOption applies only to Invoices.List.
type InvoiceListOption interface {
	applyInvoiceList(*invoiceListOptions) error
}

type invoiceListOptions struct{ query url.Values }

type invoiceListOption func(*invoiceListOptions) error

func (o invoiceListOption) applyInvoiceList(cfg *invoiceListOptions) error {
	if o == nil {
		return fmt.Errorf("%w: nil invoice list option", ErrInvalidInput)
	}
	return o(cfg)
}

func invoiceIDFilter(key string, id CustomerID) InvoiceListOption {
	return invoiceListOption(func(cfg *invoiceListOptions) error {
		if id <= 0 {
			return fmt.Errorf("%w: %s must be positive", ErrInvalidInput, key)
		}
		cfg.query.Set(key, strconv.FormatInt(int64(id), 10))
		return nil
	})
}

func WithInvoiceCustomerID(id CustomerID) InvoiceListOption {
	return invoiceIDFilter("customerid", id)
}

// WithInvoiceBranchID selects a corporate branch, whose identifier is a CustomerID.
func WithInvoiceBranchID(id CustomerID) InvoiceListOption {
	return invoiceIDFilter("branchid", id)
}

func (o pageSizeOption) applyInvoiceList(cfg *invoiceListOptions) error {
	return o.apply(cfg.query)
}
