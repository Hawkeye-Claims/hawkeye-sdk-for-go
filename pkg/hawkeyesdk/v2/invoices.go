package hawkeye

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

// InvoiceID identifies an invoice, independently of its claim's FileNumber.
type InvoiceID int64

// Invoice is shared by list and detail operations on both access routes.
// Pointers preserve absent or null values separately from recorded zero.
type Invoice struct {
	ID             InvoiceID   `json:"invoiceid"`
	Customer       *string     `json:"customer"`
	Branch         *string     `json:"branch"`
	FileNumber     *FileNumber `json:"filenumber"`
	IncidentNumber *string     `json:"incident_number"`
	InvoiceDate    *time.Time  `json:"invoicedate"`
	DueDate        *time.Time  `json:"duedate"`
	LastPayDate    *time.Time  `json:"lastpaydate"`
	InvoiceTotal   *Money      `json:"invoicetotal"`
	PaidAmount     *Money      `json:"paidamount"`
	OpenBalance    *Money      `json:"openbalance"`
	SalesRep       *string     `json:"salesrep"`
	PaymentInfo    *string     `json:"paymentinfo"`
	LastModified   *time.Time  `json:"lastmodified"`
	HCAdjuster     *string     `json:"hcadjuster"`
	URL            *string     `json:"url"`
}

// UnmarshalJSON interprets date-only and unzoned timestamps as UTC.
// Offset-bearing timestamps retain their offset; legacy file numbers remain readable.
func (i *Invoice) UnmarshalJSON(data []byte) error {
	type plain Invoice
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	if err := normalizeDates(fields, []string{"invoicedate", "duedate", "lastpaydate", "lastmodified"}); err != nil {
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
	*i = Invoice(decoded)
	return nil
}

type InvoicesService struct{ client *Client }

// Get retrieves invoice metadata. It never downloads the PDF linked by URL.
func (s *InvoicesService) Get(ctx context.Context, id InvoiceID) (*Invoice, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: invoice ID must be positive", ErrInvalidInput)
	}
	var invoice Invoice
	if err := s.client.get(ctx, "/invoices/"+strconv.FormatInt(int64(id), 10), &invoice); err != nil {
		return nil, err
	}
	return &invoice, nil
}
