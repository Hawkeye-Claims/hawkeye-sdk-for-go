package hawkeye

import (
	"fmt"
	"net/url"
	"strings"
	"time"
)

// DocumentListOption configures only Documents.List.
type DocumentListOption interface {
	applyDocumentList(*documentListOptions) error
}

type documentListOptions struct{ query url.Values }
type documentListOption func(*documentListOptions) error

func (o documentListOption) applyDocumentList(cfg *documentListOptions) error {
	if o == nil {
		return fmt.Errorf("%w: nil document list option", ErrInvalidInput)
	}
	return o(cfg)
}

type documentCategoryOption struct{ category DocType }

func (o documentCategoryOption) applyDocumentUpload(cfg *documentUploadOptions) error {
	cfg.Category = o.category
	return nil
}

func (o documentCategoryOption) applyDocumentList(cfg *documentListOptions) error {
	if strings.TrimSpace(o.category.String()) == "" {
		return fmt.Errorf("%w: empty document category filter", ErrInvalidInput)
	}
	cfg.query.Set("category", o.category.String())
	return nil
}

func (o pageSizeOption) applyDocumentList(cfg *documentListOptions) error {
	return o.apply(cfg.query)
}

// WithDocumentDateFrom includes documents added on or after the calendar date.
// Times of day are ignored; the value's location determines the date.
func WithDocumentDateFrom(date time.Time) DocumentListOption {
	return documentDateFilter("datefrom", date)
}

// WithDocumentDateTo includes documents added on or before the calendar date.
// Either date bound can be supplied independently.
func WithDocumentDateTo(date time.Time) DocumentListOption {
	return documentDateFilter("dateto", date)
}

func documentDateFilter(key string, date time.Time) DocumentListOption {
	return documentListOption(func(cfg *documentListOptions) error {
		if date.IsZero() || date.Year() < 1 || date.Year() > 9999 {
			return fmt.Errorf("%w: invalid document date bound", ErrInvalidInput)
		}
		cfg.query.Set(key, date.Format(time.DateOnly))
		return nil
	})
}
