package hawkeye

import (
	"fmt"
	"net/url"
	"strings"
)

// EntityListOption is restricted to Entities.List.
type EntityListOption interface {
	applyEntityList(*entityListOptions) error
}

// EntityClaimsOption is restricted to Entities.Claims.
type EntityClaimsOption interface {
	applyEntityClaims(url.Values) error
}

type entityListOptions struct {
	query url.Values
	admin bool
}

type entityListOption func(*entityListOptions) error

func (o entityListOption) applyEntityList(cfg *entityListOptions) error {
	if o == nil {
		return fmt.Errorf("%w: nil entity list option", ErrInvalidInput)
	}
	return o(cfg)
}

func WithEntityFileNumber(number FileNumber) EntityListOption {
	return entityListOption(func(cfg *entityListOptions) error {
		if err := number.Validate(); err != nil {
			return err
		}
		cfg.query.Set("filenumber", number.String())
		return nil
	})
}

// WithEntityName searches master or linked records by name. Admin only.
func WithEntityName(name string) EntityListOption {
	return entityListOption(func(cfg *entityListOptions) error {
		if !cfg.admin {
			return fmt.Errorf("%w: entity name search requires admin access", ErrInvalidInput)
		}
		if strings.TrimSpace(name) == "" {
			return fmt.Errorf("%w: empty entity name filter", ErrInvalidInput)
		}
		cfg.query.Set("q", name)
		return nil
	})
}

// WithEntityCategory filters by role on a claim. On an admin master search,
// it matches entities with at least one link in that role.
func WithEntityCategory(category string) entityCategoryOption {
	return entityCategoryOption{category: category}
}

type entityCategoryOption struct{ category string }

func (o entityCategoryOption) apply(query url.Values) error {
	if strings.TrimSpace(o.category) == "" {
		return fmt.Errorf("%w: empty entity category filter", ErrInvalidInput)
	}
	query.Set("category", o.category)
	return nil
}

func (o entityCategoryOption) applyEntityList(cfg *entityListOptions) error {
	return o.apply(cfg.query)
}

func (o entityCategoryOption) applyEntityClaims(query url.Values) error {
	return o.apply(query)
}

func (o pageSizeOption) applyEntityList(cfg *entityListOptions) error {
	return o.apply(cfg.query)
}

func (o pageSizeOption) applyEntityClaims(query url.Values) error {
	return o.apply(query)
}
