package hawkeye

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

// Document contains metadata and a URL, never the document's binary content.
// Optional admin fields distinguish absence from false, empty, and zero.
type Document struct {
	ID              DocumentID `json:"docfileid"`
	FileNumber      FileNumber `json:"filenumber"`
	Filename        string     `json:"filename"`
	Category        *DocType   `json:"category"`
	DateAdded       time.Time  `json:"dateadded"`
	User            *string    `json:"user"`
	Notes           *string    `json:"notes"`
	URL             string     `json:"url"`
	Status          string     `json:"status"`
	VisibleToClient *bool      `json:"visibleToClient"`
	ReferenceNumber *string    `json:"reference_number"`
	Amount          *Money     `json:"amount"`
}

// UnmarshalJSON accepts offset-bearing and unzoned timestamps. Unzoned values
// use UTC, matching the other v2 response models.
func (d *Document) UnmarshalJSON(data []byte) error {
	type plain Document
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	if err := normalizeDates(fields, []string{"dateadded"}); err != nil {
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
	*d = Document(decoded)
	return nil
}

// List collects all matching documents in server order. Customer access returns
// server-visible documents; Admin access returns all non-archived documents.
// Errors discard the collected results rather than returning an incomplete list.
func (s *DocumentsService) List(ctx context.Context, number FileNumber, options ...DocumentListOption) ([]Document, error) {
	if err := number.Validate(); err != nil {
		return nil, err
	}
	cfg := documentListOptions{query: make(url.Values)}
	for _, option := range options {
		if option == nil {
			return nil, fmt.Errorf("%w: nil document list option", ErrInvalidInput)
		}
		if err := option.applyDocumentList(&cfg); err != nil {
			return nil, err
		}
	}
	if cfg.query.Get("datefrom") > cfg.query.Get("dateto") && cfg.query.Get("dateto") != "" {
		return nil, fmt.Errorf("%w: invalid document date range", ErrInvalidInput)
	}
	return collectPages(ctx, cfg.query, func(query url.Values) ([]Document, string, error) {
		var page struct {
			Documents []Document `json:"docfiles"`
			Next      string     `json:"next_page_token"`
		}
		path := "/docfiles/" + number.String()
		if encoded := query.Encode(); encoded != "" {
			path += "?" + encoded
		}
		if err := s.client.get(ctx, path, &page); err != nil {
			return nil, "", err
		}
		return page.Documents, page.Next, nil
	})
}

// Get retrieves metadata and a URL for a document on the given claim.
// It does not follow the URL, download content, or try another access route.
func (s *DocumentsService) Get(ctx context.Context, number FileNumber, id DocumentID) (*Document, error) {
	if err := number.Validate(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, fmt.Errorf("%w: document ID must be positive", ErrInvalidInput)
	}
	var result Document
	if err := s.client.get(ctx, "/docfiles/"+number.String()+"/"+strconv.FormatInt(int64(id), 10), &result); err != nil {
		return nil, err
	}
	return &result, nil
}
