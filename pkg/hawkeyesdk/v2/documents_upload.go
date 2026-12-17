package hawkeye

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/netip"
	"net/url"
	"strings"
	"unicode/utf8"
)

type DocumentID int64

type DocumentsService struct{ client *Client }

// DocumentUpload supplies exactly one source. Bytes must be nonempty when used;
// URL must be public HTTPS. Local validation rejects localhost names, scoped
// addresses, and non-global IP literals. The SDK does not fetch the URL or resolve
// DNS names, so validation does not guarantee reachability or prevent DNS rebinding.
type DocumentUpload struct {
	FileNumber FileNumber
	Filename   string
	Bytes      []byte
	URL        string
}

type documentUploadOptions struct {
	writeOptions    `json:"-"`
	Category        DocType `json:"category,omitempty"`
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

// WithDocumentCategory selects an upload category or filters Documents.List.
// Omission preserves the upload default or lists all categories.
// Custom category names are accepted without a whitelist check.
func WithDocumentCategory(category DocType) documentCategoryOption {
	return documentCategoryOption{category: category}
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
	Category        DocType    `json:"category"`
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
		// Scoped addresses are not public, even when their IP prefix is global.
		if strings.Contains(host, "%") {
			return nil, fmt.Errorf("%w: document URL must be public HTTPS", ErrInvalidInput)
		}
		ip, err := netip.ParseAddr(host)
		if host == "localhost" || strings.HasSuffix(host, ".localhost") ||
			(err == nil && !isPublicDocumentIP(ip)) {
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

// isPublicDocumentIP classifies literals only, not DNS results or server redirects.
// IsGlobalUnicast alone includes special-purpose space that is not globally reachable.
func isPublicDocumentIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.Zone() != "" {
		return false
	}
	for _, prefix := range documentURLGlobalExceptions {
		if prefix.Contains(ip) {
			return true
		}
	}
	for _, prefix := range documentURLNonGlobalPrefixes {
		if prefix.Contains(ip) {
			return false
		}
	}
	return true
}

// IANA special-purpose ranges not marked globally reachable, plus deprecated
// IPv4-compatible and site-local IPv6 space. More-specific global allocations
// take precedence. Review these tables when the registries change.
// https://www.iana.org/assignments/iana-ipv4-special-registry/
// https://www.iana.org/assignments/iana-ipv6-special-registry/
var documentURLNonGlobalPrefixes = [...]netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("10.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("127.0.0.0/8"),
	netip.MustParsePrefix("169.254.0.0/16"),
	netip.MustParsePrefix("172.16.0.0/12"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"),
	netip.MustParsePrefix("192.168.0.0/16"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("::/96"),
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("100::/64"),
	netip.MustParsePrefix("100:0:0:1::/64"),
	netip.MustParsePrefix("2001::/23"),
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"),
	netip.MustParsePrefix("3fff::/20"),
	netip.MustParsePrefix("5f00::/16"),
	netip.MustParsePrefix("fc00::/7"),
	netip.MustParsePrefix("fec0::/10"),
}

var documentURLGlobalExceptions = [...]netip.Prefix{
	netip.MustParsePrefix("192.0.0.9/32"),
	netip.MustParsePrefix("192.0.0.10/32"),
	netip.MustParsePrefix("2001:1::1/128"),
	netip.MustParsePrefix("2001:1::2/128"),
	netip.MustParsePrefix("2001:1::3/128"),
	netip.MustParsePrefix("2001:3::/32"),
	netip.MustParsePrefix("2001:4:112::/48"),
	netip.MustParsePrefix("2001:20::/28"),
	netip.MustParsePrefix("2001:30::/28"),
}
