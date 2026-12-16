package hawkeye_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	hawkeye "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk/v2"
)

func financialListClient(t *testing.T, admin bool, handler http.HandlerFunc) *hawkeye.Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL+"/api/v2"),
		hawkeye.WithHTTPClient(server.Client()), hawkeye.WithAdminAccess(admin))
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestFinancialListCollectsClaimPayments(t *testing.T) {
	for _, admin := range []bool{false, true} {
		t.Run(fmt.Sprintf("admin=%t", admin), func(t *testing.T) {
			const cursor = "opaque+/=& ?%雪"
			calls := 0
			prefix := "client"
			extra := ""
			if admin {
				prefix = "admin"
				extra = `,"billingcode":"BI","user":"Synthetic User","memo":"Settlement"`
			}
			client := financialListClient(t, admin, func(w http.ResponseWriter, r *http.Request) {
				calls++
				expected := url.Values{"filenumber": {"26110045"}, "page_size": {"1"}}
				if calls == 2 {
					expected.Set("next_page_token", cursor)
				}
				if calls > 2 || r.Method != http.MethodGet || r.URL.Path != "/api/v2/"+prefix+"/financials" ||
					r.Header.Get("Authorization") != "Bearer token" || r.Header.Get("Accept") != "application/json" ||
					!reflect.DeepEqual(r.URL.Query(), expected) {
					t.Errorf("request %d: %s %s %v", calls, r.Method, r.URL, r.Header)
				}
				if calls == 1 {
					fmt.Fprintf(w, `{"financials":[{"financialid":31,"filenumber":26110045,"clientclaimno":"REF","incident_number":null,"amount":12.345,"customer":"Fleet","date":"2026-06-15","type":"Check","payee":"Payee","reference_number":"CHECK","status":"Clear","outbound":true,"indemnitypayment":true%s}],"next_page_token":%q}`, extra, cursor)
				} else {
					fmt.Fprint(w, `{"financials":[{"financialid":32,"amount":null},{"financialid":33,"amount":0},{"financialid":34,"amount":-1.235,"outbound":false}],"next_page_token":null}`)
				}
			})
			payments, err := client.Financials.List(context.Background(), 26110045, hawkeye.WithPageSize(1))
			if err != nil {
				t.Fatal(err)
			}
			if calls != 2 || len(payments) != 4 {
				t.Fatalf("calls=%d payments=%+v", calls, payments)
			}
			for i, payment := range payments {
				if payment.ID != hawkeye.FinancialID(31+i) {
					t.Fatalf("order lost: %+v", payments)
				}
			}
			first := payments[0]
			if first.Amount == nil || first.Amount.Cents() != 1235 || !first.Outbound || !first.IndemnityPayment ||
				payments[1].Amount != nil || payments[2].Amount == nil || payments[2].Amount.Cents() != 0 ||
				payments[3].Amount == nil || payments[3].Amount.Cents() != -124 || payments[3].Outbound {
				t.Fatalf("amount or direction lost: %+v", payments)
			}
			if first.FileNumber == nil || *first.FileNumber != 26110045 || first.ClientClaimNo == nil || *first.ClientClaimNo != "REF" ||
				first.IncidentNumber != nil || first.Customer == nil || *first.Customer != "Fleet" ||
				first.Type == nil || *first.Type != "Check" || first.Payee == nil || *first.Payee != "Payee" ||
				first.ReferenceNumber == nil || *first.ReferenceNumber != "CHECK" || first.Status == nil || *first.Status != "Clear" ||
				first.Date == nil || first.Date.Format(time.RFC3339) != "2026-06-15T00:00:00Z" {
				t.Fatalf("record fields lost: %+v", first)
			}
			if admin {
				if first.BillingCode == nil || *first.BillingCode != "BI" || first.User == nil || *first.User != "Synthetic User" ||
					first.Memo == nil || *first.Memo != "Settlement" {
					t.Fatalf("admin fields lost: %+v", first)
				}
			} else if first.BillingCode != nil || first.User != nil || first.Memo != nil {
				t.Fatalf("unexpected admin values: %+v", first)
			}
		})
	}
}

func TestFinancialListEmptyAndPageSize(t *testing.T) {
	for _, admin := range []bool{false, true} {
		for _, size := range []int{0, 50} {
			t.Run(fmt.Sprintf("admin=%t/size=%d", admin, size), func(t *testing.T) {
				calls := 0
				client := financialListClient(t, admin, func(w http.ResponseWriter, r *http.Request) {
					calls++
					expected := url.Values{"filenumber": {"26110045"}}
					if size != 0 {
						expected.Set("page_size", "50")
					}
					if !reflect.DeepEqual(r.URL.Query(), expected) {
						t.Errorf("query=%v want=%v", r.URL.Query(), expected)
					}
					fmt.Fprint(w, `{"financials":[],"next_page_token":null}`)
				})
				var options []hawkeye.FinancialListOption
				if size != 0 {
					options = append(options, hawkeye.WithPageSize(1), hawkeye.WithPageSize(size))
				}
				result, err := client.Financials.List(context.Background(), 26110045, options...)
				if err != nil || result == nil || len(result) != 0 || calls != 1 {
					t.Fatalf("result=%v calls=%d err=%v", result, calls, err)
				}
			})
		}
	}
}

func TestFinancialListInvalidInputSendsNoHTTP(t *testing.T) {
	for _, admin := range []bool{false, true} {
		client := financialListClient(t, admin, func(w http.ResponseWriter, r *http.Request) {
			t.Error("invalid input sent HTTP")
		})
		for _, number := range []hawkeye.FileNumber{0, -26110045, 123, 261100450} {
			result, err := client.Financials.List(context.Background(), number)
			if result != nil || !errors.Is(err, hawkeye.ErrInvalidInput) {
				t.Fatalf("number=%v result=%v err=%v", number, result, err)
			}
		}
		for _, option := range []hawkeye.FinancialListOption{nil, hawkeye.WithPageSize(0), hawkeye.WithPageSize(51)} {
			result, err := client.Financials.List(context.Background(), 26110045, option)
			if result != nil || !errors.Is(err, hawkeye.ErrInvalidInput) {
				t.Fatalf("option=%v result=%v err=%v", option, result, err)
			}
		}
	}
}

func TestFinancialListDiscardsIncompleteResults(t *testing.T) {
	for _, failure := range []string{"repeat", "http", "decode", "date", "money", "cancel"} {
		t.Run(failure, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var calls atomic.Int32
			client := financialListClient(t, true, func(w http.ResponseWriter, r *http.Request) {
				if calls.Add(1) == 1 {
					fmt.Fprint(w, `{"financials":[{"financialid":31}],"next_page_token":"A"}`)
					if failure == "cancel" {
						cancel()
					}
					return
				}
				switch failure {
				case "repeat":
					fmt.Fprint(w, `{"financials":[],"next_page_token":"A"}`)
				case "http":
					w.WriteHeader(http.StatusForbidden)
					fmt.Fprint(w, `{"message":"denied"}`)
				case "decode":
					fmt.Fprint(w, `{"financials":[`)
				case "date":
					fmt.Fprint(w, `{"financials":[{"date":"bad"}]}`)
				case "money":
					fmt.Fprint(w, `{"financials":[{"amount":"bad"}]}`)
				default:
					t.Error("request after cancellation")
				}
			})
			result, err := client.Financials.List(ctx, 26110045)
			if result != nil || err == nil {
				t.Fatalf("incomplete result=%v err=%v", result, err)
			}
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
			case "cancel":
				if !errors.Is(err, context.Canceled) || calls.Load() != 1 {
					t.Fatalf("calls=%d err=%v", calls.Load(), err)
				}
			}
			if calls.Load() > 2 {
				t.Fatalf("unexpected requests: %d", calls.Load())
			}
		})
	}
}

func TestFinancialListAlreadyCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	client := financialListClient(t, false, func(w http.ResponseWriter, r *http.Request) {
		t.Error("cancelled list sent HTTP")
	})
	result, err := client.Financials.List(ctx, 26110045)
	if result != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("result=%v err=%v", result, err)
	}
}
