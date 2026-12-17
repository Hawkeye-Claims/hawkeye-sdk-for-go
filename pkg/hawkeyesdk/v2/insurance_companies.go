package hawkeye

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

// InsuranceCompaniesService browses insurers and searches ranked suggestions.
type InsuranceCompaniesService struct{ client *Client }

// InsuranceCompanySuggestion is a ranked search result. Probability is the
// server's numeric score, not the match string returned in create errors.
type InsuranceCompanySuggestion struct {
	ID          InsuranceCompanyID `json:"id"`
	Name        string             `json:"name"`
	Probability float64            `json:"probability"`
}

// List collects every insurer in server order. Any failure discards all results.
func (s *InsuranceCompaniesService) List(ctx context.Context, options ...InsuranceCompanyListOption) ([]InsuranceCompany, error) {
	query := make(url.Values)
	for _, option := range options {
		if option == nil {
			return nil, fmt.Errorf("%w: nil insurance company list option", ErrInvalidInput)
		}
		if err := option.applyInsuranceCompanyList(query); err != nil {
			return nil, err
		}
	}
	return collectPages(ctx, query, func(query url.Values) ([]InsuranceCompany, string, error) {
		var page struct {
			Companies []InsuranceCompany `json:"inscompanies"`
			Next      string             `json:"next_page_token"`
		}
		path := "/inscompanies"
		if encoded := query.Encode(); encoded != "" {
			path += "?" + encoded
		}
		if err := s.client.get(ctx, path, &page); err != nil {
			return nil, "", err
		}
		return page.Companies, page.Next, nil
	})
}

// Search returns ranked suggestions in server order without pagination.
// The server default is five suggestions. Blank queries are rejected locally
// because the endpoint would otherwise browse instead of search.
func (s *InsuranceCompaniesService) Search(ctx context.Context, query string, options ...InsuranceCompanySearchOption) ([]InsuranceCompanySuggestion, error) {
	if strings.TrimSpace(query) == "" {
		return nil, fmt.Errorf("%w: empty insurance company search query", ErrInvalidInput)
	}
	values := url.Values{"q": {query}}
	for _, option := range options {
		if option == nil {
			return nil, fmt.Errorf("%w: nil insurance company search option", ErrInvalidInput)
		}
		if err := option.applyInsuranceCompanySearch(values); err != nil {
			return nil, err
		}
	}
	var result struct {
		Suggestions []InsuranceCompanySuggestion `json:"suggestions"`
	}
	if err := s.client.get(ctx, "/inscompanies?"+values.Encode(), &result); err != nil {
		return nil, err
	}
	return result.Suggestions, nil
}
