package hawkeye_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"sync/atomic"
	"testing"

	hawkeye "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk/v2"
)

func TestUsersListCollectsFilteredPages(t *testing.T) {
	for _, admin := range []bool{false, true} {
		t.Run(fmt.Sprintf("admin=%t", admin), func(t *testing.T) {
			const cursor = "opaque+/=& ?%雪"
			calls := 0
			expected := url.Values{
				"customerid": {"10004"}, "includeblocked": {"true"}, "page_size": {"1"},
			}
			prefix := "client"
			options := []hawkeye.UserListOption{
				hawkeye.WithUserCustomerID(10004), hawkeye.WithUserBlocked(true), hawkeye.WithPageSize(1),
			}
			if admin {
				prefix = "admin"
			} else {
				expected.Set("branchid", "10005")
				options = append(options, hawkeye.WithUserBranchID(hawkeye.CustomerID(10005)))
			}
			client := claimClient(t, admin, func(w http.ResponseWriter, r *http.Request) {
				calls++
				if calls == 2 {
					expected.Set("next_page_token", cursor)
				}
				if calls > 2 || r.Method != http.MethodGet || r.URL.Path != "/api/v2/"+prefix+"/users" ||
					r.Header.Get("Authorization") != "Bearer token" ||
					r.Header.Get("Accept") != "application/json" ||
					!reflect.DeepEqual(r.URL.Query(), expected) {
					t.Errorf("request %d: %s %s %v", calls, r.Method, r.URL, r.Header)
				}
				if calls == 1 {
					customer := ""
					if admin {
						customer = `,"client":"Test Fleet"`
					}
					fmt.Fprintf(w, `{"users":[{"userid":22001,"role":"Branch Customer","firstname":"Jane","lastname":"Doe","email":"jane@example.com"%s}],"next_page_token":%q,"page_size":1}`, customer, cursor)
				} else {
					fmt.Fprint(w, `{"users":[{"userid":22002,"role":null,"firstname":"","lastname":null,"email":null,"client":null}],"next_page_token":null,"page_size":1}`)
				}
			})
			users, err := client.Users.List(context.Background(), options...)
			if err != nil {
				t.Fatal(err)
			}
			if calls != 2 || len(users) != 2 {
				t.Fatalf("calls=%d users=%+v", calls, users)
			}
			var id hawkeye.UserID = users[0].ID
			first, second := users[0], users[1]
			if id != 22001 || second.ID != 22002 ||
				first.Role == nil || *first.Role != "Branch Customer" ||
				first.FirstName == nil || *first.FirstName != "Jane" ||
				first.LastName == nil || *first.LastName != "Doe" ||
				first.Email == nil || *first.Email != "jane@example.com" ||
				second.Role != nil || second.FirstName == nil || *second.FirstName != "" ||
				second.LastName != nil || second.Email != nil || second.Client != nil {
				t.Fatalf("user values lost: %+v %+v", first, second)
			}
			if admin {
				if first.Client == nil || *first.Client != "Test Fleet" {
					t.Fatalf("admin customer name lost: %+v", first)
				}
			} else if first.Client != nil {
				t.Fatalf("unexpected customer name: %+v", first)
			}
		})
	}
}

func TestUsersListDefaultsAndEmptyResults(t *testing.T) {
	for _, admin := range []bool{false, true} {
		for _, explicit := range []bool{false, true} {
			t.Run(fmt.Sprintf("admin=%t/explicit=%t", admin, explicit), func(t *testing.T) {
				calls := 0
				client := claimClient(t, admin, func(w http.ResponseWriter, r *http.Request) {
					calls++
					if !reflect.DeepEqual(r.URL.Query(), url.Values{"includeblocked": {"false"}}) {
						t.Errorf("query=%v", r.URL.Query())
					}
					fmt.Fprint(w, `{"users":[],"next_page_token":null}`)
				})
				var options []hawkeye.UserListOption
				if explicit {
					options = append(options, hawkeye.WithUserBlocked(false))
				}
				users, err := client.Users.List(context.Background(), options...)
				if err != nil || users == nil || len(users) != 0 || calls != 1 {
					t.Fatalf("users=%v calls=%d err=%v", users, calls, err)
				}
			})
		}
	}
}

func TestUsersListRejectsInvalidOptionsBeforeHTTP(t *testing.T) {
	for _, admin := range []bool{false, true} {
		options := []hawkeye.UserListOption{
			nil, hawkeye.WithPageSize(0), hawkeye.WithPageSize(51),
			hawkeye.WithUserCustomerID(0), hawkeye.WithUserCustomerID(-1),
			hawkeye.WithUserBranchID(0), hawkeye.WithUserBranchID(-1),
		}
		if admin {
			options = append(options, hawkeye.WithUserBranchID(10005))
		}
		client := claimClient(t, admin, func(w http.ResponseWriter, r *http.Request) {
			t.Error("invalid option sent HTTP request")
		})
		for _, option := range options {
			result, err := client.Users.List(context.Background(), option)
			if result != nil || !errors.Is(err, hawkeye.ErrInvalidInput) {
				t.Fatalf("admin=%t option=%v result=%v err=%v", admin, option, result, err)
			}
		}
	}
}

func TestUsersListDiscardsIncompleteResults(t *testing.T) {
	for _, admin := range []bool{false, true} {
		for _, failure := range []string{"repeat", "http", "decode", "cancel", "already cancelled"} {
			t.Run(fmt.Sprintf("admin=%t/%s", admin, failure), func(t *testing.T) {
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				var calls atomic.Int32
				client := claimClient(t, admin, func(w http.ResponseWriter, r *http.Request) {
					call := calls.Add(1)
					if call == 1 {
						fmt.Fprint(w, `{"users":[{"userid":22001}],"next_page_token":"A"}`)
						if failure == "cancel" {
							cancel()
						}
						return
					}
					switch failure {
					case "repeat":
						fmt.Fprint(w, `{"users":[],"next_page_token":"A"}`)
					case "http":
						w.WriteHeader(http.StatusForbidden)
						fmt.Fprint(w, `{"message":"denied"}`)
					case "decode":
						fmt.Fprint(w, `{"users":[{"userid":"invalid"}]}`)
					default:
						t.Error("request after cancellation")
					}
				})
				if failure == "already cancelled" {
					cancel()
				}
				users, err := client.Users.List(ctx)
				if users != nil || err == nil {
					t.Fatalf("incomplete result=%v err=%v", users, err)
				}
				wantCalls := int32(2)
				switch failure {
				case "repeat":
					if !errors.Is(err, hawkeye.ErrPagination) {
						t.Fatal(err)
					}
				case "http":
					var apiErr *hawkeye.APIError
					if !errors.Is(err, hawkeye.ErrForbidden) || !errors.As(err, &apiErr) || apiErr.Message != "denied" {
						t.Fatal(err)
					}
				case "cancel", "already cancelled":
					wantCalls = 1
					if failure == "already cancelled" {
						wantCalls = 0
					}
					if !errors.Is(err, context.Canceled) {
						t.Fatal(err)
					}
				}
				if calls.Load() != wantCalls {
					t.Fatalf("calls=%d want=%d", calls.Load(), wantCalls)
				}
			})
		}
	}
}

func TestUsersListOptionsAreOperationSpecific(t *testing.T) {
	for _, option := range []any{
		hawkeye.WithUserCustomerID(1), hawkeye.WithUserBranchID(2), hawkeye.WithUserBlocked(true),
	} {
		if _, ok := option.(hawkeye.ClaimListOption); ok {
			t.Fatalf("user option %T accepted by Claims.List", option)
		}
	}
	for _, option := range []any{hawkeye.WithClaimCustomerID(1), hawkeye.WithUserID(22001)} {
		if _, ok := option.(hawkeye.UserListOption); ok {
			t.Fatalf("unrelated option %T accepted by Users.List", option)
		}
	}
}
