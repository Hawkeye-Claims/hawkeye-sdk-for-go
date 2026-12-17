package hawkeye

import (
	"context"
	"fmt"
	"net/url"
)

type DocumentCategoryID int64

// DocumentCategory names can be used with WithDocumentCategory.
type DocumentCategory struct {
	ID   DocumentCategoryID `json:"id"`
	Name string             `json:"name"`
}

// DocumentCategoryOption configures only Documents.Categories, not paginated lists.
type DocumentCategoryOption interface {
	applyDocumentCategory(url.Values) error
}

type documentCategorySearchOption struct{ query string }

func (o documentCategorySearchOption) applyDocumentCategory(query url.Values) error {
	query.Set("q", o.query)
	return nil
}

// WithDocumentCategorySearch requests a case-insensitive partial name match.
func WithDocumentCategorySearch(query string) DocumentCategoryOption {
	return documentCategorySearchOption{query: query}
}

// Categories returns category names in one request, with optional search text.
// Category lookup is not paginated.
func (s *DocumentsService) Categories(ctx context.Context, options ...DocumentCategoryOption) ([]DocumentCategory, error) {
	query := make(url.Values)
	for _, option := range options {
		if option == nil {
			return nil, fmt.Errorf("%w: nil document category option", ErrInvalidInput)
		}
		if err := option.applyDocumentCategory(query); err != nil {
			return nil, err
		}
	}
	var result struct {
		Categories []DocumentCategory `json:"documentcategories"`
	}
	path := "/documentcategories"
	if encoded := query.Encode(); encoded != "" {
		path += "?" + encoded
	}
	if err := s.client.get(ctx, path, &result); err != nil {
		return nil, err
	}
	if result.Categories == nil {
		result.Categories = make([]DocumentCategory, 0)
	}
	return result.Categories, nil
}
