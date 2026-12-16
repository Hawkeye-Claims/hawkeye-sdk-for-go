package hawkeye

import (
	"context"
	"fmt"
	"net/url"
)

// User identifies a portal user. ID can be passed to WithUserID for write
// attribution through X-Hawk-User-ID. Client is the admin-only customer name.
type User struct {
	ID        UserID  `json:"userid"`
	Role      *string `json:"role"`
	FirstName *string `json:"firstname"`
	LastName  *string `json:"lastname"`
	Email     *string `json:"email"`
	Client    *string `json:"client"`
}

type UsersService struct{ client *Client }

// List collects all matching users in server order, excluding blocked users by
// default. Customer access is scoped by the server. Any failure returns nil,
// never a partial list.
func (s *UsersService) List(ctx context.Context, options ...UserListOption) ([]User, error) {
	cfg := userListOptions{
		query: url.Values{"includeblocked": {"false"}},
		admin: s.client.isAdmin(),
	}
	for _, option := range options {
		if option == nil {
			return nil, fmt.Errorf("%w: nil user list option", ErrInvalidInput)
		}
		if err := option.applyUserList(&cfg); err != nil {
			return nil, err
		}
	}
	return collectPages(ctx, cfg.query, func(query url.Values) ([]User, string, error) {
		var page struct {
			Users []User `json:"users"`
			Next  string `json:"next_page_token"`
		}
		if err := s.client.get(ctx, "/users?"+query.Encode(), &page); err != nil {
			return nil, "", err
		}
		return page.Users, page.Next, nil
	})
}
