package hawkeye

import (
	"fmt"
	"net/url"
	"strconv"
)

// UserListOption applies only to Users.List.
type UserListOption interface {
	applyUserList(*userListOptions) error
}

type userListOptions struct {
	query url.Values
	admin bool
}

type userListOption func(*userListOptions) error

func (o userListOption) applyUserList(cfg *userListOptions) error {
	if o == nil {
		return fmt.Errorf("%w: nil user list option", ErrInvalidInput)
	}
	return o(cfg)
}

func userIDFilter(key string, id CustomerID) UserListOption {
	return userListOption(func(cfg *userListOptions) error {
		if id <= 0 {
			return fmt.Errorf("%w: %s must be positive", ErrInvalidInput, key)
		}
		cfg.query.Set(key, strconv.FormatInt(int64(id), 10))
		return nil
	})
}

// WithUserCustomerID filters users by customer on either access route.
func WithUserCustomerID(id CustomerID) UserListOption {
	return userIDFilter("customerid", id)
}

// WithUserBranchID selects a corporate branch, identified by a CustomerID.
// Admin clients reject this option before HTTP.
func WithUserBranchID(id CustomerID) UserListOption {
	return userListOption(func(cfg *userListOptions) error {
		if cfg.admin {
			return fmt.Errorf("%w: user branch selection requires customer access", ErrInvalidInput)
		}
		return userIDFilter("branchid", id).applyUserList(cfg)
	})
}

// WithUserBlocked includes blocked users when true. The default is false.
func WithUserBlocked(include bool) UserListOption {
	return userListOption(func(cfg *userListOptions) error {
		cfg.query.Set("includeblocked", strconv.FormatBool(include))
		return nil
	})
}

func (o pageSizeOption) applyUserList(cfg *userListOptions) error {
	return o.apply(cfg.query)
}
