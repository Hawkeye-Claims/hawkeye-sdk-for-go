package hawkeye

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

type FinancialID int64

// Financial is shared by customer and admin detail routes.
// Admin-only fields are nil when absent. Amount does not encode direction.
type Financial struct {
	ID               FinancialID `json:"financialid"`
	ClientClaimNo    *string     `json:"clientclaimno"`
	FileNumber       *FileNumber `json:"filenumber"`
	IncidentNumber   *string     `json:"incident_number"`
	Amount           *Money      `json:"amount"`
	Customer         *string     `json:"customer"`
	Date             *time.Time  `json:"date"`
	Type             *string     `json:"type"`
	Payee            *string     `json:"payee"`
	ReferenceNumber  *string     `json:"reference_number"`
	Status           *string     `json:"status"`
	Outbound         bool        `json:"outbound"`
	IndemnityPayment bool        `json:"indemnitypayment"`
	BillingCode      *string     `json:"billingcode"`
	User             *string     `json:"user"`
	Memo             *string     `json:"memo"`
}

// UnmarshalJSON accepts date-only and unzoned timestamps as UTC.
// Offset-bearing timestamps retain their recorded offset.
func (f *Financial) UnmarshalJSON(data []byte) error {
	type plain Financial
	var value struct {
		*plain
		Date *string `json:"date"`
	}
	var decoded Financial
	value.plain = (*plain)(&decoded)
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	if value.Date != nil {
		parsed, err := parseTimestamp(*value.Date)
		if err != nil {
			return fmt.Errorf("hawkeye: invalid financial date: %w", err)
		}
		decoded.Date = &parsed
	}
	*f = decoded
	return nil
}

type FinancialsService struct{ client *Client }

func (s *FinancialsService) Get(ctx context.Context, id FinancialID) (*Financial, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: financial ID must be positive", ErrInvalidInput)
	}
	var financial Financial
	if err := s.client.get(ctx, "/financials/"+strconv.FormatInt(int64(id), 10), &financial); err != nil {
		return nil, err
	}
	return &financial, nil
}
