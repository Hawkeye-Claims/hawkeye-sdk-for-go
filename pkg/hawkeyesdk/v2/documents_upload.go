package hawkeye

import (
	"context"
	"encoding/base64"
	"fmt"
	"net"
	"net/url"
	"strings"
	"unicode/utf8"
)

type DocumentID int64

type DocumentsService struct{ client *Client }

// DocumentUpload supplies exactly one source. Bytes must be nonempty when used;
// URL must be public HTTPS. The SDK does not fetch or resolve the URL.
type DocumentUpload struct {
	FileNumber FileNumber
	Filename   string
	Bytes      []byte
	URL        string
}

type documentUploadOptions struct {
	writeOptions    `json:"-"`
	Category        string  `json:"category,omitempty"`
	Notes           string  `json:"notes,omitempty"`
	VisibleToClient *bool   `json:"visibleToClient,omitempty"`
	ReferenceNumber *string `json:"reference_number,omitempty"`
	Amount          *Money  `json:"amount,omitempty"`
}

// DocumentUploadOption configures an upload, including WithUserID attribution.
// Document-specific options cannot be used on other create operations.
type DocumentUploadOption interface {
	applyDocumentUpload(*documentUploadOptions) error
}

type documentUploadOption func(*documentUploadOptions) error

func (option documentUploadOption) applyDocumentUpload(options *documentUploadOptions) error {
	return option(options)
}

// WithDocumentCategory selects a category name returned by category lookup.
// Omission preserves the API's Uncategorized API Document default.
func WithDocumentCategory(category string) DocumentUploadOption {
	return documentUploadOption(func(o *documentUploadOptions) error { o.Category = category; return nil })
}

func WithDocumentNotes(notes string) DocumentUploadOption {
	return documentUploadOption(func(o *documentUploadOptions) error { o.Notes = notes; return nil })
}

// WithDocumentVisibility overrides the default: visible for Customer, hidden for Admin.
func WithDocumentVisibility(visible bool) DocumentUploadOption {
	return documentUploadOption(func(o *documentUploadOptions) error { o.VisibleToClient = &visible; return nil })
}

// WithDocumentReferenceNumber requires Admin access, even for an empty reference.
func WithDocumentReferenceNumber(reference string) DocumentUploadOption {
	return documentUploadOption(func(o *documentUploadOptions) error { o.ReferenceNumber = &reference; return nil })
}

// WithDocumentAmount requires Admin access. Zero remains a recorded amount.
func WithDocumentAmount(amount Money) DocumentUploadOption {
	return documentUploadOption(func(o *documentUploadOptions) error { o.Amount = &amount; return nil })
}

// DocumentUploadResult is an upload acknowledgment, not document metadata.
// The creation response uses visibletoclient rather than visibleToClient.
type DocumentUploadResult struct {
	ID              DocumentID `json:"docfileid"`
	FileNumber      FileNumber `json:"filenumber"`
	Filename        string     `json:"filename"`
	MIMEType        string     `json:"mime_type"`
	Size            int64      `json:"size"`
	Category        string     `json:"category"`
	Status          string     `json:"status"`
	Message         string     `json:"message"`
	Error           int        `json:"error"`
	Success         bool       `json:"success"`
	URL             string     `json:"url"`
	Notes           *string    `json:"notes"`
	VisibleToClient bool       `json:"visibletoclient"`
}

// Upload validates supplied content before sending one JSON request. The decoded
// size limit is 10 MiB. URL content size and media type are checked by the server.
// Uploads are never implicitly retried by the SDK.
func (s *DocumentsService) Upload(ctx context.Context, input DocumentUpload, options ...DocumentUploadOption) (*DocumentUploadResult, error) {
	if err := input.FileNumber.Validate(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(input.Filename) == "" || !utf8.ValidString(input.Filename) || utf8.RuneCountInString(input.Filename) > 255 {
		return nil, fmt.Errorf("%w: filename must contain 1 to 255 characters", ErrInvalidInput)
	}
	if (input.Bytes != nil) == (input.URL != "") {
		return nil, fmt.Errorf("%w: supply exactly one of Bytes or URL", ErrInvalidInput)
	}
	if input.Bytes != nil && (len(input.Bytes) == 0 || len(input.Bytes) > 10*1024*1024) {
		return nil, fmt.Errorf("%w: document bytes must contain 1 to 10485760 bytes", ErrInvalidInput)
	}
	if input.URL != "" {
		u, err := url.Parse(input.URL)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Fragment != "" || u.Opaque != "" {
			return nil, fmt.Errorf("%w: document URL must be public HTTPS without credentials or fragment", ErrInvalidInput)
		}
		host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
		// ParseIP does not recognize IPv6 zone identifiers.
		if strings.Contains(host, "%") {
			return nil, fmt.Errorf("%w: document URL must be public HTTPS", ErrInvalidInput)
		}
		ip := net.ParseIP(host)
		if host == "localhost" || strings.HasSuffix(host, ".localhost") ||
			(ip != nil && (!ip.IsGlobalUnicast() || ip.IsPrivate())) {
			return nil, fmt.Errorf("%w: document URL must be public HTTPS", ErrInvalidInput)
		}
	}
	var opts documentUploadOptions
	for _, option := range options {
		if option == nil {
			return nil, fmt.Errorf("%w: nil document upload option", ErrInvalidInput)
		}
		if err := option.applyDocumentUpload(&opts); err != nil {
			return nil, err
		}
	}
	if !s.client.isAdmin() && (opts.ReferenceNumber != nil || opts.Amount != nil) {
		return nil, fmt.Errorf("%w: document reference number and amount require Admin access", ErrInvalidInput)
	}
	body := struct {
		FileNumber FileNumber `json:"filenumber"`
		Filename   string     `json:"filename"`
		Base64     string     `json:"file_base64,omitempty"`
		URL        string     `json:"file_url,omitempty"`
		documentUploadOptions
	}{
		FileNumber: input.FileNumber, Filename: input.Filename,
		URL: input.URL, documentUploadOptions: opts,
	}
	if input.Bytes != nil {
		body.Base64 = base64.StdEncoding.EncodeToString(input.Bytes)
	}
	var result DocumentUploadResult
	if err := s.client.post(ctx, "/docfiles", body, &result, opts.userID); err != nil {
		return nil, err
	}
	return &result, nil
}
