package hawkeye

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

// ClaimSummary is a list record, not a full claim detail or create input.
// Nullable fields preserve missing values separately from recorded zero.
type ClaimSummary struct {
	ID                 ClaimID            `json:"id"`
	FileNumber         FileNumber         `json:"filenumber"`
	IncidentNumber     *string            `json:"incident_number"`
	MasterClaimNumber  *FileNumber        `json:"masterclaimnumber"`
	CustomerID         CustomerID         `json:"customerid"`
	CustomerName       *string            `json:"customername"`
	ClientClaimNo      *string            `json:"clientclaimno"`
	ClaimNumber        *string            `json:"claimnumber"`
	PolicyNumber       *string            `json:"policynumber"`
	InsuredName        *string            `json:"insuredname"`
	RenterName         *string            `json:"rentername"`
	Status             *string            `json:"status"`
	InsClaimStatus     *string            `json:"insclaimstatus"`
	DateReceived       *time.Time         `json:"datereceived"`
	DateOfLoss         *time.Time         `json:"dateofloss"`
	DateFileClosed     *time.Time         `json:"datefileclosed"`
	ClaimDuration      *int               `json:"claimduration"`
	VehYear            *int               `json:"vehyear"`
	VehMake            *string            `json:"vehmake"`
	VehModel           *string            `json:"vehmodel"`
	VehColor           *string            `json:"vehcolor"`
	VehVIN             *VIN               `json:"vehvin"`
	VehPlateNumber     *string            `json:"vehplatenumber"`
	VehUnitNumber      *string            `json:"vehunitnumber"`
	InsuranceCompanies []InsuranceCompany `json:"insurancecompanies"`
	HCAdjuster         *string            `json:"hcadjuster"`
	EstimateAmount     *Money             `json:"estimateamount"`
	TotalLoss          bool               `json:"totalloss"`
	RecordDate         *time.Time         `json:"recorddate"`
	SearchInfo         *string            `json:"searchinfo"`
}

// UnmarshalJSON uses the same date and legacy identifier conventions as Claim.
func (c *ClaimSummary) UnmarshalJSON(data []byte) error {
	type plain ClaimSummary
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	if err := normalizeDates(fields, []string{"datereceived", "dateofloss", "datefileclosed", "recorddate"}); err != nil {
		return err
	}
	if raw := fields["masterclaimnumber"]; len(raw) > 0 && raw[0] == '"' {
		var text string
		if err := json.Unmarshal(raw, &text); err != nil {
			return err
		}
		if text == "" {
			fields["masterclaimnumber"] = json.RawMessage("null")
		} else {
			number, err := strconv.ParseInt(text, 10, 64)
			if err != nil {
				return fmt.Errorf("hawkeye: invalid master file number: %w", err)
			}
			fields["masterclaimnumber"], _ = json.Marshal(number)
		}
	}
	normalized, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	var decoded plain
	if err := json.Unmarshal(normalized, &decoded); err != nil {
		return err
	}
	*c = ClaimSummary(decoded)
	return nil
}

// List collects every matching summary in server order. The default is open
// claims without test files. Any failure returns nil rather than partial data.
func (s *ClaimsService) List(ctx context.Context, options ...ClaimListOption) ([]ClaimSummary, error) {
	cfg := claimListOptions{query: make(url.Values), admin: s.client.isAdmin()}
	for _, option := range options {
		if option == nil {
			return nil, fmt.Errorf("%w: nil claim list option", ErrInvalidInput)
		}
		if err := option.applyClaimList(&cfg); err != nil {
			return nil, err
		}
	}
	return collectPages(ctx, cfg.query, func(query url.Values) ([]ClaimSummary, string, error) {
		var page struct {
			Claims []ClaimSummary `json:"claims"`
			Next   string         `json:"next_page_token"`
		}
		path := "/claims"
		if encoded := query.Encode(); encoded != "" {
			path += "?" + encoded
		}
		if err := s.client.get(ctx, path, &page); err != nil {
			return nil, "", err
		}
		return page.Claims, page.Next, nil
	})
}
