package hawkeye

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

type EntityID int64

// Entity represents a master record or a claim-linked list row.
// Claim-specific and contact fields remain nil when absent or null.
type Entity struct {
	ID          EntityID    `json:"entityid"`
	Name        string      `json:"name"`
	FileNumber  *FileNumber `json:"filenumber"`
	Category    *string     `json:"category"`
	ContactName *string     `json:"contactname"`
	Payee       *string     `json:"payee"`
	TaxID       *string     `json:"taxid"`
	Address     *string     `json:"address"`
	City        *string     `json:"city"`
	State       *string     `json:"state"`
	ZIP         *string     `json:"zip"`
	Phone       *string     `json:"phone"`
	Email       *string     `json:"email"`
}

// EntityCreate supplies a party and its role on a required claim.
type EntityCreate struct {
	FileNumber  FileNumber `json:"filenumber"`
	Name        string     `json:"name"`
	Category    string     `json:"category"`
	Payee       *string    `json:"payee,omitempty"`
	TaxID       *string    `json:"taxid,omitempty"`
	Address     *string    `json:"address,omitempty"`
	City        *string    `json:"city,omitempty"`
	State       *string    `json:"state,omitempty"`
	ZIP         *string    `json:"zip,omitempty"`
	Phone       *string    `json:"phone,omitempty"`
	Email       *string    `json:"email,omitempty"`
	ContactName *string    `json:"contactname,omitempty"`
}

type EntityCreated struct {
	ID          EntityID   `json:"entityid"`
	FileNumber  FileNumber `json:"filenumber"`
	Name        string     `json:"name"`
	Category    string     `json:"category"`
	ContactName *string    `json:"contactname"`
	Message     string     `json:"message"`
	Error       int        `json:"error"`
	Success     bool       `json:"success"`
}

// EntityClaim is a claim link, not a claim summary or detail record.
type EntityClaim struct {
	FileNumber  FileNumber `json:"filenumber"`
	Category    *string    `json:"category"`
	ContactName *string    `json:"contactname"`
}

type EntitiesService struct{ client *Client }

// Create submits once. WithUserID applies only to this request.
func (s *EntitiesService) Create(ctx context.Context, input EntityCreate, options ...WriteOption) (*EntityCreated, error) {
	if err := input.FileNumber.Validate(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(input.Name) == "" || strings.TrimSpace(input.Category) == "" {
		return nil, fmt.Errorf("%w: entity name and category are required", ErrInvalidInput)
	}
	cfg, err := collectWriteOptions(options)
	if err != nil {
		return nil, err
	}
	var created EntityCreated
	if err := s.client.post(ctx, "/entities", input, &created, cfg.userID); err != nil {
		return nil, err
	}
	return &created, nil
}

func (s *EntitiesService) Get(ctx context.Context, id EntityID) (*Entity, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: entity ID must be positive", ErrInvalidInput)
	}
	var entity Entity
	if err := s.client.get(ctx, "/entities/"+strconv.FormatInt(int64(id), 10), &entity); err != nil {
		return nil, err
	}
	return &entity, nil
}

// List collects all pages in server order. Customer access requires
// WithEntityFileNumber; admin access may omit it to browse master records.
func (s *EntitiesService) List(ctx context.Context, options ...EntityListOption) ([]Entity, error) {
	cfg := entityListOptions{query: make(url.Values), admin: s.client.isAdmin()}
	for _, option := range options {
		if option == nil {
			return nil, fmt.Errorf("%w: nil entity list option", ErrInvalidInput)
		}
		if err := option.applyEntityList(&cfg); err != nil {
			return nil, err
		}
	}
	if !cfg.admin && cfg.query.Get("filenumber") == "" {
		return nil, fmt.Errorf("%w: customer entity lists require a file number", ErrInvalidInput)
	}
	return collectPages(ctx, cfg.query, func(query url.Values) ([]Entity, string, error) {
		var page struct {
			Entities []Entity `json:"entities"`
			Next     string   `json:"next_page_token"`
		}
		if err := s.client.get(ctx, "/entities?"+query.Encode(), &page); err != nil {
			return nil, "", err
		}
		return page.Entities, page.Next, nil
	})
}

// Claims collects all links for an entity. Customer clients fail before HTTP.
func (s *EntitiesService) Claims(ctx context.Context, id EntityID, options ...EntityClaimsOption) ([]EntityClaim, error) {
	if !s.client.isAdmin() {
		return nil, fmt.Errorf("%w: entity claim lookup requires admin access", ErrInvalidInput)
	}
	if id <= 0 {
		return nil, fmt.Errorf("%w: entity ID must be positive", ErrInvalidInput)
	}
	query := make(url.Values)
	for _, option := range options {
		if option == nil {
			return nil, fmt.Errorf("%w: nil entity claims option", ErrInvalidInput)
		}
		if err := option.applyEntityClaims(query); err != nil {
			return nil, err
		}
	}
	path := "/entities/" + strconv.FormatInt(int64(id), 10) + "/claims?"
	return collectPages(ctx, query, func(query url.Values) ([]EntityClaim, string, error) {
		var page struct {
			Claims []EntityClaim `json:"claims"`
			Next   string        `json:"next_page_token"`
		}
		if err := s.client.get(ctx, path+query.Encode(), &page); err != nil {
			return nil, "", err
		}
		return page.Claims, page.Next, nil
	})
}
