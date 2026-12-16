package hawkeye_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"testing"

	hawkeye "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk/v2"
)

func insuranceCompaniesClient(t *testing.T, server *httptest.Server, admin bool) *hawkeye.Client {
	t.Helper()
	client, err := hawkeye.New("token", hawkeye.WithAdminAccess(admin),
		hawkeye.WithBaseURL(server.URL), hawkeye.WithHTTPClient(server.Client()))
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestInsuranceCompaniesListCollectsPages(t *testing.T) {
	for _, admin := range []bool{false, true} {
		t.Run(fmt.Sprint("admin=", admin), func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				route := "/client/inscompanies"
				if admin {
					route = "/admin/inscompanies"
				}
				if r.Method != http.MethodGet || r.URL.Path != route ||
					r.Header.Get("Authorization") != "Bearer token" || r.Header.Get("Accept") != "application/json" {
					t.Errorf("unexpected request: %s %s, headers %v", r.Method, r.URL, r.Header)
				}
				query := r.URL.Query()
				if query.Get("page_size") != "1" || query.Has("q") || query.Has("limit") {
					t.Errorf("unexpected browse query: %v", query)
				}
				switch calls {
				case 1:
					if query.Has("next_page_token") {
						t.Errorf("first request has token: %v", query)
					}
					fmt.Fprint(w, `{"inscompanies":[{"id":1,"name":"Allstate"}],"next_page_token":"opaque +/&?="}`)
				case 2:
					if query.Get("next_page_token") != "opaque +/&?=" {
						t.Errorf("token changed: %v", query)
					}
					// An empty page is not the end when it has a continuation token.
					fmt.Fprint(w, `{"inscompanies":[],"next_page_token":"last"}`)
				case 3:
					if query.Get("next_page_token") != "last" {
						t.Errorf("unexpected token: %v", query)
					}
					fmt.Fprint(w, `{"inscompanies":[{"id":42,"name":"Progressive"}],"next_page_token":null}`)
				default:
					t.Error("unexpected extra request")
					http.Error(w, "extra request", 500)
				}
			}))
			defer server.Close()
			client := insuranceCompaniesClient(t, server, admin)
			companies, err := client.InsuranceCompanies.List(context.Background(), hawkeye.WithPageSize(1))
			if err != nil {
				t.Fatal(err)
			}
			if calls != 3 || len(companies) != 2 || companies[0].ID == nil || companies[1].ID == nil {
				t.Fatalf("calls=%d, companies=%+v", calls, companies)
			}
			var id hawkeye.InsuranceCompanyID = *companies[1].ID
			if *companies[0].ID != 1 || companies[0].Name != "Allstate" || id != 42 || companies[1].Name != "Progressive" {
				t.Fatalf("companies=%+v", companies)
			}
		})
	}
}

func TestInsuranceCompaniesSearch(t *testing.T) {
	for _, admin := range []bool{false, true} {
		for _, limit := range []int{0, 1, 20} {
			t.Run(fmt.Sprintf("admin=%v/limit=%d", admin, limit), func(t *testing.T) {
				calls := 0
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					calls++
					route := "/client/inscompanies"
					if admin {
						route = "/admin/inscompanies"
					}
					if r.Method != http.MethodGet || r.URL.Path != route || r.Header.Get("Authorization") != "Bearer token" {
						t.Errorf("unexpected request: %s %s", r.Method, r.URL)
					}
					query := r.URL.Query()
					if query.Get("q") != "Allianz & partners +/?" || query.Has("page_size") || query.Has("next_page_token") {
						t.Errorf("unexpected search query: %v", query)
					}
					if limit == 0 {
						if query.Has("limit") {
							t.Errorf("default limit must be omitted: %v", query)
						}
					} else if query.Get("limit") != strconv.Itoa(limit) {
						t.Errorf("unexpected limit: %v", query)
					}
					fmt.Fprint(w, `{"q":"Allianz & partners +/?","suggestions":[{"id":10,"name":"Allianz","probability":100},{"id":12,"name":"Partner","probability":72.5}]}`)
				}))
				defer server.Close()
				client := insuranceCompaniesClient(t, server, admin)
				var options []hawkeye.InsuranceCompanySearchOption
				if limit != 0 {
					options = append(options, hawkeye.WithInsuranceCompanySearchLimit(limit))
				}
				got, err := client.InsuranceCompanies.Search(context.Background(), "Allianz & partners +/?", options...)
				want := []hawkeye.InsuranceCompanySuggestion{
					{ID: hawkeye.InsuranceCompanyID(10), Name: "Allianz", Probability: 100},
					{ID: hawkeye.InsuranceCompanyID(12), Name: "Partner", Probability: 72.5},
				}
				if err != nil || calls != 1 || !reflect.DeepEqual(got, want) {
					t.Fatalf("calls=%d, got=%+v, err=%v", calls, got, err)
				}
			})
		}
	}
}

func TestInsuranceCompaniesEmptyResults(t *testing.T) {
	for _, admin := range []bool{false, true} {
		t.Run(fmt.Sprint("admin=", admin), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Has("q") {
					fmt.Fprint(w, `{"q":"unknown","suggestions":[]}`)
					return
				}
				if r.URL.RawQuery != "" {
					t.Errorf("default browse query: %s", r.URL.RawQuery)
				}
				fmt.Fprint(w, `{"inscompanies":[],"next_page_token":null}`)
			}))
			defer server.Close()
			client := insuranceCompaniesClient(t, server, admin)
			companies, err := client.InsuranceCompanies.List(context.Background())
			if err != nil || len(companies) != 0 {
				t.Fatalf("companies=%v, err=%v", companies, err)
			}
			suggestions, err := client.InsuranceCompanies.Search(context.Background(), "unknown")
			if err != nil || len(suggestions) != 0 {
				t.Fatalf("suggestions=%v, err=%v", suggestions, err)
			}
		})
	}
}

func TestInsuranceCompaniesInvalidOptionsSendNoRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("invalid input sent a request")
		http.Error(w, "unexpected request", 500)
	}))
	defer server.Close()
	client := insuranceCompaniesClient(t, server, false)
	for _, option := range []hawkeye.InsuranceCompanyListOption{nil, hawkeye.WithPageSize(0), hawkeye.WithPageSize(51)} {
		got, err := client.InsuranceCompanies.List(context.Background(), option)
		if got != nil || !errors.Is(err, hawkeye.ErrInvalidInput) {
			t.Fatalf("got=%v, err=%v", got, err)
		}
	}
	for _, option := range []hawkeye.InsuranceCompanySearchOption{
		nil, hawkeye.WithInsuranceCompanySearchLimit(-1), hawkeye.WithInsuranceCompanySearchLimit(0),
		hawkeye.WithInsuranceCompanySearchLimit(21),
	} {
		got, err := client.InsuranceCompanies.Search(context.Background(), "Allianz", option)
		if got != nil || !errors.Is(err, hawkeye.ErrInvalidInput) {
			t.Fatalf("got=%v, err=%v", got, err)
		}
	}
	for _, query := range []string{"", " \t\n"} {
		got, err := client.InsuranceCompanies.Search(context.Background(), query)
		if got != nil || !errors.Is(err, hawkeye.ErrInvalidInput) {
			t.Fatalf("got=%v, err=%v", got, err)
		}
	}
}

func TestInsuranceCompaniesListDiscardsIncompleteResults(t *testing.T) {
	for _, failure := range []string{"repeated token", "later error", "malformed", "cancelled"} {
		t.Run(failure, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if calls == 1 {
					if failure == "cancelled" {
						cancel()
					}
					fmt.Fprint(w, `{"inscompanies":[{"id":1,"name":"Allstate"}],"next_page_token":"again"}`)
					return
				}
				switch failure {
				case "repeated token":
					fmt.Fprint(w, `{"inscompanies":[{"id":42,"name":"Progressive"}],"next_page_token":"again"}`)
				case "later error":
					w.WriteHeader(http.StatusForbidden)
					fmt.Fprint(w, `{"message":"not allowed"}`)
				case "malformed":
					fmt.Fprint(w, `{"inscompanies":[`)
				default:
					t.Error("request after cancellation")
				}
			}))
			defer server.Close()
			client := insuranceCompaniesClient(t, server, false)
			got, err := client.InsuranceCompanies.List(ctx)
			if got != nil || err == nil {
				t.Fatalf("got=%v, err=%v", got, err)
			}
			wantCalls := 2
			switch failure {
			case "repeated token":
				if !errors.Is(err, hawkeye.ErrPagination) {
					t.Fatal(err)
				}
			case "later error":
				if !errors.Is(err, hawkeye.ErrForbidden) {
					t.Fatal(err)
				}
			case "cancelled":
				wantCalls = 1
				if !errors.Is(err, context.Canceled) {
					t.Fatal(err)
				}
			}
			if calls != wantCalls {
				t.Fatalf("calls=%d, want %d", calls, wantCalls)
			}
		})
	}
}

func TestInsuranceCompaniesSearchFailures(t *testing.T) {
	for _, failure := range []string{"api", "malformed", "cancelled"} {
		t.Run(failure, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if failure == "malformed" {
					fmt.Fprint(w, `{"suggestions":[{"probability":"invalid"}]}`)
					return
				}
				w.WriteHeader(http.StatusUnprocessableEntity)
				fmt.Fprint(w, `{"message":"ambiguous","hint":"choose an ID","suggestions":[{"id":10,"name":"Allianz","match":"close"}]}`)
			}))
			defer server.Close()
			client := insuranceCompaniesClient(t, server, true)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if failure == "cancelled" {
				cancel()
			}
			got, err := client.InsuranceCompanies.Search(ctx, "Allianz")
			if got != nil || err == nil {
				t.Fatalf("got=%v, err=%v", got, err)
			}
			if failure == "api" {
				var apiErr *hawkeye.APIError
				if !errors.Is(err, hawkeye.ErrInvalidInput) || !errors.As(err, &apiErr) ||
					apiErr.Hint != "choose an ID" || len(apiErr.Suggestions) != 1 || apiErr.Suggestions[0].Match != "close" {
					t.Fatalf("API error lost diagnostics: %v", err)
				}
			}
			wantCalls := 1
			if failure == "cancelled" {
				wantCalls = 0
				if !errors.Is(err, context.Canceled) {
					t.Fatal(err)
				}
			}
			if calls != wantCalls {
				t.Fatalf("calls=%d, want %d", calls, wantCalls)
			}
		})
	}
}
