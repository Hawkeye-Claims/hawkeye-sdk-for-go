package hawkeye_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"
	"time"

	hawkeye "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk/v2"
)

func TestInvoiceRoutes(t *testing.T) {
	for _, admin := range []bool{false, true} {
		t.Run(fmt.Sprintf("admin=%t", admin), func(t *testing.T) {
			prefix := "/client"
			if admin {
				prefix = "/admin"
			}
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.Method != http.MethodGet || r.URL.Path != "/api/v2"+prefix+"/invoices/202103906" ||
					r.URL.RawQuery != "" || r.Header.Get("Authorization") != "Bearer token" ||
					r.Header.Get("Accept") != "application/json" {
					t.Errorf("unexpected request: %s %s %v", r.Method, r.URL, r.Header)
				}
				extra := ""
				if admin {
					extra = `,"salesrep":"Synthetic Rep","paymentinfo":"ACH","lastmodified":"2026-03-10T11:12:13-05:00","hcadjuster":"Synthetic Adjuster","url":"https://example.test/invoice.pdf"`
				}
				fmt.Fprintf(w, `{"invoiceid":202103906,"customer":"Synthetic Customer","branch":"Synthetic Branch","filenumber":26110042,"incident_number":"INC-42","invoicedate":"2026-03-09","duedate":"2026-04-09","lastpaydate":"2026-03-10 11:12:13","invoicetotal":300.125,"paidamount":0,"openbalance":300.125%s}`, extra)
			}))
			defer server.Close()
			client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL+"/api/v2"),
				hawkeye.WithHTTPClient(server.Client()), hawkeye.WithAdminAccess(admin))
			if err != nil {
				t.Fatal(err)
			}
			got, err := client.Invoices.Get(context.Background(), hawkeye.InvoiceID(202103906))
			if err != nil {
				t.Fatal(err)
			}
			if got.ID != 202103906 || got.Customer == nil || *got.Customer != "Synthetic Customer" ||
				got.Branch == nil || *got.Branch != "Synthetic Branch" || got.FileNumber == nil ||
				*got.FileNumber != 26110042 || got.IncidentNumber == nil || *got.IncidentNumber != "INC-42" ||
				got.InvoiceTotal == nil || got.InvoiceTotal.Cents() != 30013 ||
				got.PaidAmount == nil || got.PaidAmount.Cents() != 0 ||
				got.OpenBalance == nil || got.OpenBalance.Cents() != 30013 {
				t.Fatalf("incorrect invoice: %+v", got)
			}
			if got.InvoiceDate == nil || got.InvoiceDate.Format(time.RFC3339) != "2026-03-09T00:00:00Z" ||
				got.DueDate == nil || got.DueDate.Format(time.RFC3339) != "2026-04-09T00:00:00Z" ||
				got.LastPayDate == nil || got.LastPayDate.Format(time.RFC3339) != "2026-03-10T11:12:13Z" {
				t.Fatalf("incorrect dates: %+v", got)
			}
			if admin {
				if got.SalesRep == nil || *got.SalesRep != "Synthetic Rep" ||
					got.PaymentInfo == nil || *got.PaymentInfo != "ACH" ||
					got.LastModified == nil || got.LastModified.Format(time.RFC3339) != "2026-03-10T11:12:13-05:00" ||
					got.HCAdjuster == nil || *got.HCAdjuster != "Synthetic Adjuster" ||
					got.URL == nil || *got.URL != "https://example.test/invoice.pdf" {
					t.Fatalf("missing admin fields: %+v", got)
				}
			} else if got.SalesRep != nil || got.PaymentInfo != nil || got.LastModified != nil ||
				got.HCAdjuster != nil || got.URL != nil {
				t.Fatalf("unexpected admin fields: %+v", got)
			}
			if calls != 1 {
				t.Fatalf("expected one metadata request, got %d", calls)
			}
		})
	}
}

func TestInvoiceNullableValues(t *testing.T) {
	for _, admin := range []bool{false, true} {
		for _, tc := range []struct {
			name string
			body string
			zero bool
		}{
			{"missing", `{"invoiceid":1}`, false},
			{"null", `{"invoiceid":1,"filenumber":null,"invoicetotal":null,"paidamount":null,"openbalance":null,"invoicedate":null,"duedate":null,"lastpaydate":null,"lastmodified":null}`, false},
			{"zero", `{"invoiceid":1,"filenumber":0,"invoicetotal":0,"paidamount":0,"openbalance":0}`, true},
		} {
			t.Run(fmt.Sprintf("admin=%t/%s", admin, tc.name), func(t *testing.T) {
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					fmt.Fprint(w, tc.body)
				}))
				defer server.Close()
				client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL), hawkeye.WithAdminAccess(admin))
				if err != nil {
					t.Fatal(err)
				}
				got, err := client.Invoices.Get(context.Background(), 1)
				if err != nil {
					t.Fatal(err)
				}
				if (got.FileNumber != nil) != tc.zero || (got.InvoiceTotal != nil) != tc.zero ||
					(got.PaidAmount != nil) != tc.zero || (got.OpenBalance != nil) != tc.zero {
					t.Fatalf("null versus zero lost: %+v", got)
				}
				if tc.zero && (*got.FileNumber != 0 || got.InvoiceTotal.Cents() != 0 ||
					got.PaidAmount.Cents() != 0 || got.OpenBalance.Cents() != 0) {
					t.Fatalf("incorrect zero values: %+v", got)
				}
				if got.InvoiceDate != nil || got.DueDate != nil || got.LastPayDate != nil || got.LastModified != nil {
					t.Fatalf("missing dates became non-nil: %+v", got)
				}
			})
		}
	}
}

func TestInvoiceMissingAndForbidden(t *testing.T) {
	for _, admin := range []bool{false, true} {
		for _, status := range []int{http.StatusNotFound, http.StatusForbidden} {
			t.Run(fmt.Sprintf("admin=%t/status=%d", admin, status), func(t *testing.T) {
				calls := 0
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					calls++
					prefix := "/client"
					if admin {
						prefix = "/admin"
					}
					if r.URL.Path != prefix+"/invoices/1" {
						t.Errorf("unexpected route: %s", r.URL.Path)
					}
					w.WriteHeader(status)
					fmt.Fprint(w, `{"error":1,"message":"invoice not found"}`)
				}))
				defer server.Close()
				client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL), hawkeye.WithAdminAccess(admin))
				if err != nil {
					t.Fatal(err)
				}
				got, err := client.Invoices.Get(context.Background(), 1)
				target := hawkeye.ErrNotFound
				other := hawkeye.ErrForbidden
				if status == http.StatusForbidden {
					target, other = other, target
				}
				var apiErr *hawkeye.APIError
				if got != nil || !errors.Is(err, target) || errors.Is(err, other) ||
					!errors.As(err, &apiErr) || apiErr.StatusCode != status || calls != 1 {
					t.Fatalf("got %v, %v; calls=%d", got, err, calls)
				}
			})
		}
	}
}

func TestInvoiceInvalidInput(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		fmt.Fprint(w, `{}`)
	}))
	defer server.Close()
	client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []hawkeye.InvoiceID{0, -1} {
		if got, err := client.Invoices.Get(context.Background(), id); got != nil || !errors.Is(err, hawkeye.ErrInvalidInput) {
			t.Fatalf("invalid invoice ID: %v, %v", got, err)
		}
	}
	for _, option := range []hawkeye.InvoiceListOption{
		nil, hawkeye.WithInvoiceCustomerID(0), hawkeye.WithInvoiceCustomerID(-1),
		hawkeye.WithInvoiceBranchID(0), hawkeye.WithInvoiceBranchID(-1),
		hawkeye.WithPageSize(0), hawkeye.WithPageSize(51),
	} {
		if got, err := client.Invoices.List(context.Background(), option); got != nil || !errors.Is(err, hawkeye.ErrInvalidInput) {
			t.Fatalf("invalid list option: %v, %v", got, err)
		}
	}
	if calls != 0 {
		t.Fatalf("invalid input sent %d requests", calls)
	}
}

func TestInvoiceMalformedResponse(t *testing.T) {
	for _, body := range []string{
		`not JSON`, `{"invoicetotal":"12.34"}`, `{"paidamount":92233720368547758.08}`,
		`{"invoicedate":"invalid"}`, `{"duedate":"invalid"}`,
		`{"lastpaydate":"invalid"}`, `{"lastmodified":"invalid"}`,
	} {
		t.Run(body, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprint(w, body)
			}))
			defer server.Close()
			client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			if got, err := client.Invoices.Get(context.Background(), 1); got != nil || err == nil {
				t.Fatalf("expected decode error: %v, %v", got, err)
			}
		})
	}
}

func TestInvoiceListRoutesAndPagination(t *testing.T) {
	for _, admin := range []bool{false, true} {
		t.Run(fmt.Sprintf("admin=%t", admin), func(t *testing.T) {
			calls := 0
			token := "opaque +/&=?"
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				prefix := "/client"
				if admin {
					prefix = "/admin"
				}
				want := url.Values{"customerid": {"10004"}, "branchid": {"10005"}, "page_size": {"1"}}
				if calls > 1 {
					want.Set("next_page_token", token)
				}
				if r.Method != http.MethodGet || r.URL.Path != "/api/v2"+prefix+"/invoices" ||
					!reflect.DeepEqual(r.URL.Query(), want) || r.Header.Get("Authorization") != "Bearer token" {
					t.Errorf("unexpected request: %s %s %v", r.Method, r.URL, r.Header)
				}
				if calls == 1 {
					fmt.Fprintf(w, `{"invoices":[{"invoiceid":3,"filenumber":null,"invoicetotal":null,"paidamount":null,"openbalance":null}],"next_page_token":%q}`, token)
					return
				}
				fmt.Fprint(w, `{"invoices":[{"invoiceid":2,"filenumber":26110042,"invoicetotal":0,"paidamount":0,"openbalance":0,"invoicedate":"2026-03-09","salesrep":"Synthetic Rep","url":"https://example.test/invoice.pdf"}],"next_page_token":null}`)
			}))
			defer server.Close()
			client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL+"/api/v2"),
				hawkeye.WithHTTPClient(server.Client()), hawkeye.WithAdminAccess(admin))
			if err != nil {
				t.Fatal(err)
			}
			got, err := client.Invoices.List(context.Background(), hawkeye.WithInvoiceCustomerID(10003),
				hawkeye.WithInvoiceCustomerID(10004), hawkeye.WithInvoiceBranchID(10005), hawkeye.WithPageSize(1))
			if err != nil {
				t.Fatal(err)
			}
			if calls != 2 || len(got) != 2 || got[0].ID != 3 || got[1].ID != 2 {
				t.Fatalf("incorrect pages: %+v; calls=%d", got, calls)
			}
			if got[0].FileNumber != nil || got[0].InvoiceTotal != nil || got[0].PaidAmount != nil || got[0].OpenBalance != nil ||
				got[1].FileNumber == nil || *got[1].FileNumber != 26110042 ||
				got[1].InvoiceTotal == nil || got[1].InvoiceTotal.Cents() != 0 ||
				got[1].PaidAmount == nil || got[1].PaidAmount.Cents() != 0 ||
				got[1].OpenBalance == nil || got[1].OpenBalance.Cents() != 0 ||
				got[1].InvoiceDate == nil || got[1].InvoiceDate.Format(time.DateOnly) != "2026-03-09" ||
				got[1].SalesRep == nil || got[1].URL == nil {
				t.Fatalf("incorrect list fields: %+v", got)
			}
		})
	}
}

func TestInvoiceListCompletionAndFailures(t *testing.T) {
	for _, admin := range []bool{false, true} {
		for _, mode := range []string{"empty", "repeated", "later failure", "decode failure", "cancelled"} {
			t.Run(fmt.Sprintf("admin=%t/%s", admin, mode), func(t *testing.T) {
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				calls := 0
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					calls++
					if calls == 1 {
						if r.URL.RawQuery != "" {
							t.Errorf("unexpected default filters: %s", r.URL.RawQuery)
						}
						if mode == "empty" {
							fmt.Fprint(w, `{"invoices":[],"next_page_token":null}`)
							return
						}
						if mode == "cancelled" {
							cancel()
						}
						fmt.Fprint(w, `{"invoices":[{"invoiceid":1}],"next_page_token":"same"}`)
						return
					}
					switch mode {
					case "repeated":
						fmt.Fprint(w, `{"invoices":[{"invoiceid":2}],"next_page_token":"same"}`)
					case "later failure":
						w.WriteHeader(http.StatusForbidden)
						fmt.Fprint(w, `{"error":1,"message":"forbidden"}`)
					case "decode failure":
						fmt.Fprint(w, `{"invoices":[{"invoicetotal":"invalid"}]}`)
					default:
						t.Error("unexpected second request")
					}
				}))
				defer server.Close()
				client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL), hawkeye.WithAdminAccess(admin))
				if err != nil {
					t.Fatal(err)
				}
				got, err := client.Invoices.List(ctx)
				if mode == "empty" {
					if err != nil || got == nil || len(got) != 0 || calls != 1 {
						t.Fatalf("empty list: %v, %v; calls=%d", got, err, calls)
					}
					return
				}
				target := map[string]error{"repeated": hawkeye.ErrPagination, "later failure": hawkeye.ErrForbidden,
					"cancelled": context.Canceled}[mode]
				wantCalls := 2
				if mode == "cancelled" {
					wantCalls = 1
				}
				if got != nil || err == nil || target != nil && !errors.Is(err, target) || calls != wantCalls {
					t.Fatalf("partial results or incorrect error: %v, %v; calls=%d", got, err, calls)
				}
			})
		}
	}
}

func TestInvoiceListOptionalFilters(t *testing.T) {
	for _, tc := range []struct {
		name    string
		options []hawkeye.InvoiceListOption
		query   url.Values
	}{
		{"none", nil, url.Values{}},
		{"customer", []hawkeye.InvoiceListOption{hawkeye.WithInvoiceCustomerID(10004)}, url.Values{"customerid": {"10004"}}},
		{"branch", []hawkeye.InvoiceListOption{hawkeye.WithInvoiceBranchID(10005)}, url.Values{"branchid": {"10005"}}},
		{"last branch and page size", []hawkeye.InvoiceListOption{
			hawkeye.WithInvoiceBranchID(10004), hawkeye.WithInvoiceBranchID(10005),
			hawkeye.WithPageSize(1), hawkeye.WithPageSize(50),
		}, url.Values{"branchid": {"10005"}, "page_size": {"50"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if !reflect.DeepEqual(r.URL.Query(), tc.query) {
					t.Errorf("query = %v, want %v", r.URL.Query(), tc.query)
				}
				fmt.Fprint(w, `{"invoices":[],"next_page_token":null}`)
			}))
			defer server.Close()
			client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := client.Invoices.List(context.Background(), tc.options...); err != nil {
				t.Fatal(err)
			}
		})
	}
}
