package hawkeye

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// ClaimListOption applies only to Claims.List. Other resource lists use their
// own sealed option interfaces, adding methods to shared options when supported.
type ClaimListOption interface {
	applyClaimList(*claimListOptions) error
}

type claimListOptions struct {
	query url.Values
	admin bool
}

type claimListOption func(*claimListOptions) error

func (o claimListOption) applyClaimList(cfg *claimListOptions) error {
	if o == nil {
		return fmt.Errorf("%w: nil claim list option", ErrInvalidInput)
	}
	return o(cfg)
}

func claimFilter(key, value string) ClaimListOption {
	return claimListOption(func(cfg *claimListOptions) error {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("%w: empty %s filter", ErrInvalidInput, key)
		}
		cfg.query.Set(key, value)
		return nil
	})
}

func claimIDFilter(key string, id int64) ClaimListOption {
	return claimListOption(func(cfg *claimListOptions) error {
		if id <= 0 {
			return fmt.Errorf("%w: %s must be positive", ErrInvalidInput, key)
		}
		cfg.query.Set(key, strconv.FormatInt(id, 10))
		return nil
	})
}

func WithClaimCustomerID(id CustomerID) ClaimListOption {
	return claimIDFilter("customerid", int64(id))
}

// WithClaimBranchID selects a corporate branch, whose identifier is a CustomerID.
func WithClaimBranchID(id CustomerID) ClaimListOption {
	return claimIDFilter("branchid", int64(id))
}

func WithClaimInsurerID(id InsuranceCompanyID) ClaimListOption {
	return claimIDFilter("insurancecompaniesid", int64(id))
}

func WithClaimInsurerName(name string) ClaimListOption {
	return claimFilter("insurancecompaniesid", name)
}

func WithClaimPolicyNumber(number string) ClaimListOption {
	return claimFilter("policynumber", number)
}

func WithClaimInsuredName(name string) ClaimListOption {
	return claimFilter("insuredname", name)
}

func WithClaimClaimantName(name string) ClaimListOption {
	return claimFilter("claimantname", name)
}

func WithClaimClientReference(reference string) ClaimListOption {
	return claimFilter("clientclaimno", reference)
}

func WithClaimVIN(vin VIN) ClaimListOption {
	return claimListOption(func(cfg *claimListOptions) error {
		if err := vin.Validate(); err != nil {
			return err
		}
		cfg.query.Set("vin", vin.String())
		return nil
	})
}

func WithClaimFileNumber(number FileNumber) ClaimListOption {
	return claimListOption(func(cfg *claimListOptions) error {
		if err := number.Validate(); err != nil {
			return err
		}
		cfg.query.Set("filenumber", number.String())
		return nil
	})
}

// WithClaimLossDateRange includes both calendar dates. Times of day are ignored;
// dates are formatted in each value's location, without converting to UTC.
func WithClaimLossDateRange(from, to time.Time) ClaimListOption {
	return claimListOption(func(cfg *claimListOptions) error {
		start, end := from.Format(time.DateOnly), to.Format(time.DateOnly)
		if from.IsZero() || to.IsZero() || from.Year() < 1 || to.Year() < 1 ||
			from.Year() > 9999 || to.Year() > 9999 || start > end {
			return fmt.Errorf("%w: invalid loss date range", ErrInvalidInput)
		}
		cfg.query.Set("datefrom", start)
		cfg.query.Set("dateto", end)
		return nil
	})
}

// WithClaimInactive includes closed claims independently of test files.
func WithClaimInactive(include bool) ClaimListOption {
	return claimFilter("includeinactive", strconv.FormatBool(include))
}

// WithClaimTestFiles is admin-only, even when include is false.
func WithClaimTestFiles(include bool) ClaimListOption {
	return claimListOption(func(cfg *claimListOptions) error {
		if !cfg.admin {
			return fmt.Errorf("%w: test file selection requires admin access", ErrInvalidInput)
		}
		cfg.query.Set("includetestfiles", strconv.FormatBool(include))
		return nil
	})
}
