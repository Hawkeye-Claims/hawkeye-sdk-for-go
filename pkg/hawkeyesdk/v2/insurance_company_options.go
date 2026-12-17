package hawkeye

import (
	"fmt"
	"net/url"
	"strconv"
)

// InsuranceCompanyListOption applies only to InsuranceCompanies.List.
type InsuranceCompanyListOption interface {
	applyInsuranceCompanyList(url.Values) error
}

func (o pageSizeOption) applyInsuranceCompanyList(query url.Values) error {
	return o.apply(query)
}

// InsuranceCompanySearchOption applies only to InsuranceCompanies.Search.
// Ranked search does not accept page size or continuation options.
type InsuranceCompanySearchOption interface {
	applyInsuranceCompanySearch(url.Values) error
}

type insuranceCompanySearchLimit struct{ limit int }

// WithInsuranceCompanySearchLimit requests 1 through 20 suggestions.
// Omit it to use the server default of five.
func WithInsuranceCompanySearchLimit(limit int) InsuranceCompanySearchOption {
	return insuranceCompanySearchLimit{limit: limit}
}

func (o insuranceCompanySearchLimit) applyInsuranceCompanySearch(query url.Values) error {
	if o.limit < 1 || o.limit > 20 {
		return fmt.Errorf("%w: insurance company search limit must be 1 through 20", ErrInvalidInput)
	}
	query.Set("limit", strconv.Itoa(o.limit))
	return nil
}
