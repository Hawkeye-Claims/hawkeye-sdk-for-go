package hawkeye

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// InsuranceCompanySelection accepts exactly one representation: an exact name,
// a positive ID, or a nonempty list of positive IDs.
type InsuranceCompanySelection struct {
	Name string
	ID   InsuranceCompanyID
	IDs  []InsuranceCompanyID
}

func (s InsuranceCompanySelection) MarshalJSON() ([]byte, error) {
	count := 0
	if s.Name != "" {
		count++
	}
	if s.ID != 0 {
		count++
	}
	if s.IDs != nil {
		count++
	}
	if count != 1 {
		return nil, fmt.Errorf("%w: select insurers by name, ID or IDs", ErrInvalidInput)
	}
	if s.Name != "" {
		if strings.TrimSpace(s.Name) == "" {
			return nil, fmt.Errorf("%w: empty insurer name", ErrInvalidInput)
		}
		return json.Marshal(s.Name)
	}
	if s.ID != 0 {
		if s.ID < 0 {
			return nil, fmt.Errorf("%w: insurer ID must be positive", ErrInvalidInput)
		}
		return json.Marshal(s.ID)
	}
	if len(s.IDs) == 0 {
		return nil, fmt.Errorf("%w: insurer IDs must not be empty", ErrInvalidInput)
	}
	for _, id := range s.IDs {
		if id <= 0 {
			return nil, fmt.Errorf("%w: insurer IDs must be positive", ErrInvalidInput)
		}
	}
	return json.Marshal(s.IDs)
}

// CreateClaimInput is separate from claim details and the create acknowledgment.
// DateOfLoss must be midnight in its own location; only its calendar date is sent.
// Leave both customer selectors nil to use the token's customer. Admin access
// requires CustomerID. BranchID uses CustomerID because branches are customers.
type CreateClaimInput struct {
	ClientClaimNo      string                    `json:"clientclaimno,omitempty"`
	ClaimNumber        string                    `json:"claimnumber,omitempty"`
	Note               string                    `json:"note,omitempty"`
	RenterName         string                    `json:"rentername"`
	InsCompaniesID     InsuranceCompanySelection `json:"inscompaniesid"`
	InsuredName        string                    `json:"insuredname,omitempty"`
	PolicyNumber       string                    `json:"policynumber,omitempty"`
	RenterPhone        string                    `json:"renterphone,omitempty"`
	RenterEmail        string                    `json:"renteremail,omitempty"`
	DateOfLoss         time.Time                 `json:"-"`
	VehLocationDetails string                    `json:"vehlocationdetails,omitempty"`
	VehLocationCity    string                    `json:"vehlocationcity,omitempty"`
	VehLocationState   string                    `json:"vehlocationstate,omitempty"`
	VehYear            *int                      `json:"vehyear,omitempty"`
	VehMake            string                    `json:"vehmake"`
	VehModel           string                    `json:"vehmodel"`
	VehEdition         string                    `json:"vehedition,omitempty"`
	VehColor           string                    `json:"vehcolor,omitempty"`
	VehVIN             VIN                       `json:"vehvin"`
	VehPlateNumber     string                    `json:"vehplatenumber,omitempty"`
	VehUnitNumber      string                    `json:"vehunitnumber,omitempty"`
	BranchID           *CustomerID               `json:"branchid,omitempty"`
	CustomerID         *CustomerID               `json:"customerid,omitempty"`
}

// CreateClaimResponse is the acknowledgment returned by creation, not a Claim.
type CreateClaimResponse struct {
	FileNumber FileNumber `json:"filenumber"`
	Message    string     `json:"message"`
	Error      int        `json:"error"`
	Success    bool       `json:"success"`
}

func (input CreateClaimInput) validate(admin bool) error {
	if strings.TrimSpace(input.RenterName) == "" ||
		strings.TrimSpace(input.VehMake) == "" || strings.TrimSpace(input.VehModel) == "" {
		return fmt.Errorf("%w: renter name, vehicle make and model are required", ErrInvalidInput)
	}
	if err := input.VehVIN.Validate(); err != nil {
		return err
	}
	date := input.DateOfLoss
	if date.IsZero() || date.Year() < 1 || date.Year() > 9999 ||
		date.Hour() != 0 || date.Minute() != 0 || date.Second() != 0 || date.Nanosecond() != 0 {
		return fmt.Errorf("%w: loss date must be a date at midnight", ErrInvalidInput)
	}
	if _, err := input.InsCompaniesID.MarshalJSON(); err != nil {
		return err
	}
	if input.BranchID != nil && *input.BranchID <= 0 ||
		input.CustomerID != nil && *input.CustomerID <= 0 {
		return fmt.Errorf("%w: customer and branch IDs must be positive", ErrInvalidInput)
	}
	if input.BranchID != nil && input.CustomerID != nil {
		return fmt.Errorf("%w: choose customer ID or branch ID, not both", ErrInvalidInput)
	}
	if admin && input.CustomerID == nil {
		return fmt.Errorf("%w: admin claim creation requires customer ID", ErrInvalidInput)
	}
	return nil
}

// Create validates and submits a claim without retries or a follow-up GET.
func (s *ClaimsService) Create(ctx context.Context, input CreateClaimInput, options ...WriteOption) (*CreateClaimResponse, error) {
	if err := input.validate(s.client.isAdmin()); err != nil {
		return nil, err
	}
	opts, err := collectWriteOptions(options)
	if err != nil {
		return nil, err
	}
	body := struct {
		CreateClaimInput
		DateOfLoss string `json:"dateofloss"`
	}{input, input.DateOfLoss.Format("2006-01-02")}
	var result CreateClaimResponse
	if err := s.client.post(ctx, "/claims", body, &result, opts.userID); err != nil {
		return nil, err
	}
	return &result, nil
}
