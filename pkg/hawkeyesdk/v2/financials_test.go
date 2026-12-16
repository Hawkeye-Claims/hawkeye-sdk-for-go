package hawkeye_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	v1 "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk"
	hawkeye "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk/v2"
)

func TestFinancialRoutes(t *testing.T) {
	for _, admin := range []bool{false, true} {
		t.Run(fmt.Sprintf("admin=%t", admin), func(t *testing.T) {
			prefix := "/client"
			if admin {
				prefix = "/admin"
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/api/v2"+prefix+"/financials/42" ||
					r.Header.Get("Authorization") != "Bearer token" || r.Header.Get("Accept") != "application/json" {
					t.Errorf("unexpected request: %s %s %v", r.Method, r.URL, r.Header)
				}
				extra := ""
				if admin {
					extra = `,"billingcode":"BI","user":"Synthetic User","memo":"Settlement"`
				}
				fmt.Fprintf(w, `{"financialid":42,"clientclaimno":"REF","filenumber":25110001,"incident_number":"INC","amount":-12.345,"customer":"Synthetic Customer","date":"2026-12-16","type":"Payment","payee":"Synthetic Payee","reference_number":"CHECK","status":"Paid","outbound":true,"indemnitypayment":true%s}`, extra)
			}))
			defer server.Close()
			client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL+"/api/v2/"),
				hawkeye.WithHTTPClient(server.Client()), hawkeye.WithAdminAccess(admin))
			if err != nil {
				t.Fatal(err)
			}
			got, err := client.Financials.Get(context.Background(), hawkeye.FinancialID(42))
			if err != nil {
				t.Fatal(err)
			}
			if got.ID != 42 || got.FileNumber == nil || *got.FileNumber != 25110001 ||
				got.Amount == nil || got.Amount.Cents() != -1235 || !got.Outbound || !got.IndemnityPayment ||
				got.Date == nil || !got.Date.Equal(time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)) {
				t.Fatalf("unexpected financial: %+v", got)
			}
			if got.ClientClaimNo == nil || *got.ClientClaimNo != "REF" || got.IncidentNumber == nil ||
				got.Customer == nil || got.Type == nil || got.Payee == nil || got.ReferenceNumber == nil || got.Status == nil {
				t.Fatalf("missing detail fields: %+v", got)
			}
			if admin {
				if got.BillingCode == nil || *got.BillingCode != "BI" || got.User == nil || *got.User != "Synthetic User" ||
					got.Memo == nil || *got.Memo != "Settlement" {
					t.Fatalf("missing admin fields: %+v", got)
				}
			} else if got.BillingCode != nil || got.User != nil || got.Memo != nil {
				t.Fatalf("unexpected admin fields: %+v", got)
			}
		})
	}
}

func TestFinancialNullableValuesAndDates(t *testing.T) {
	for _, tc := range []struct {
		body string
		null bool
		date string
	}{
		{`{"amount":null,"filenumber":null,"date":null}`, true, ""},
		{`{"amount":0,"filenumber":25110001,"date":"2026-12-16T12:13:14"}`, false, "2026-12-16T12:13:14Z"},
		{`{"amount":0,"filenumber":25110001,"date":"2026-12-16 12:13:14"}`, false, "2026-12-16T12:13:14Z"},
		{`{"amount":0,"filenumber":25110001,"date":"2026-12-16T12:13:14-05:00"}`, false, "2026-12-16T12:13:14-05:00"},
	} {
		t.Run(tc.body, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, tc.body) }))
			defer server.Close()
			client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL), hawkeye.WithHTTPClient(server.Client()))
			if err != nil {
				t.Fatal(err)
			}
			got, err := client.Financials.Get(context.Background(), 1)
			if err != nil {
				t.Fatal(err)
			}
			if (got.Amount == nil) != tc.null || (got.FileNumber == nil) != tc.null {
				t.Fatalf("null not preserved: %+v", got)
			}
			if !tc.null && (got.Amount.Cents() != 0 || got.Date.Format(time.RFC3339) != tc.date) {
				t.Fatalf("incorrect zero/date: %+v", got)
			}
			if tc.null && got.Date != nil {
				t.Fatal("null date not preserved")
			}
		})
	}
}

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestConstructionAndInjectedTransport(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts []hawkeye.Option
		url  string
	}{
		{"default", nil, "https://hawkeye.g2it.co/api/v2/client/financials/1"},
		{"production", []hawkeye.Option{hawkeye.WithEnvironment(hawkeye.Production)}, "https://hawkeye.g2it.co/api/v2/client/financials/1"},
		{"QA admin", []hawkeye.Option{hawkeye.WithEnvironment(hawkeye.QA), hawkeye.WithAdminAccess(true)}, "https://qa.hawkeye.g2it.co/api/v2/admin/financials/1"},
		{"local", []hawkeye.Option{hawkeye.WithEnvironment(hawkeye.Local)}, "http://localhost:3000/api/v2/client/financials/1"},
		{"custom", []hawkeye.Option{hawkeye.WithBaseURL("https://example.test/custom/")}, "https://example.test/custom/client/financials/1"},
		{"escaped path", []hawkeye.Option{hawkeye.WithBaseURL("https://example.test/tenant%2Fapi/")}, "https://example.test/tenant%2Fapi/client/financials/1"},
		{"escaped path admin", []hawkeye.Option{hawkeye.WithBaseURL("https://example.test/tenant%2Fapi///"), hawkeye.WithAdminAccess(true)}, "https://example.test/tenant%2Fapi/admin/financials/1"},
		{"escaped trailing slash", []hawkeye.Option{hawkeye.WithBaseURL("https://example.test/tenant%2F/")}, "https://example.test/tenant%2F/client/financials/1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			httpClient := &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
				calls++
				if r.URL.String() != tc.url {
					t.Errorf("URL = %s, want %s", r.URL, tc.url)
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"amount":1.23}`)), Header: make(http.Header)}, nil
			})}
			options := append(tc.opts, hawkeye.WithHTTPClient(httpClient))
			client, err := hawkeye.New("token", options...)
			if err != nil {
				t.Fatal(err)
			}
			// Changing the supplied client must not replace the saved transport.
			httpClient.Transport = nil
			got, err := client.Financials.Get(context.Background(), 1)
			if err != nil || calls != 1 || got.Amount.Cents() != 123 {
				t.Fatalf("got %v, %v; calls %d", got, err, calls)
			}
		})
	}
}

func TestInvalidOptionsAndIdentifiers(t *testing.T) {
	for _, opts := range [][]hawkeye.Option{
		{nil}, {hawkeye.WithHTTPClient(nil)}, {hawkeye.WithEnvironment("unknown")},
		{hawkeye.WithBaseURL("")}, {hawkeye.WithBaseURL("relative")},
		{hawkeye.WithBaseURL("ftp://example.test")}, {hawkeye.WithBaseURL("https://example.test/client/")},
		{hawkeye.WithBaseURL("https://example.test/admin")}, {hawkeye.WithBaseURL("https://u:p@example.test")},
		{hawkeye.WithBaseURL("https://example.test/?x=y")}, {hawkeye.WithBaseURL("https://example.test/#fragment")},
		{hawkeye.WithBaseURL("https://example.test?")}, {hawkeye.WithBaseURL("https://example.test/api/v2/?")},
		{hawkeye.WithBaseURL("https://example.test"), hawkeye.WithEnvironment(hawkeye.QA)},
		{hawkeye.WithEnvironment(hawkeye.Production), hawkeye.WithBaseURL("https://example.test")},
	} {
		if _, err := hawkeye.New("token", opts...); !errors.Is(err, hawkeye.ErrInvalidInput) {
			t.Errorf("expected invalid option error, got %v", err)
		}
	}
	for _, token := range []string{"", "  ", "token\r\nbad"} {
		if _, err := hawkeye.New(token); !errors.Is(err, hawkeye.ErrInvalidInput) {
			t.Errorf("expected token error, got %v", err)
		}
	}
	client, err := hawkeye.New("token", hawkeye.WithHTTPClient(&http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		t.Error("invalid ID sent a request")
		return nil, errors.New("unexpected request")
	})}))
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []hawkeye.FinancialID{0, -1} {
		if _, err := client.Financials.Get(context.Background(), id); !errors.Is(err, hawkeye.ErrInvalidInput) {
			t.Errorf("expected invalid ID error, got %v", err)
		}
	}
}

func TestAPIErrorsWithoutFallback(t *testing.T) {
	for _, tc := range []struct {
		status int
		target error
	}{
		{400, hawkeye.ErrInvalidInput}, {401, hawkeye.ErrUnauthorized}, {403, hawkeye.ErrForbidden},
		{404, hawkeye.ErrNotFound}, {422, hawkeye.ErrInvalidInput}, {500, hawkeye.ErrAPI},
	} {
		t.Run(fmt.Sprint(tc.status), func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.URL.Path != "/admin/financials/1" {
					t.Errorf("unexpected route %s", r.URL.Path)
				}
				w.WriteHeader(tc.status)
				fmt.Fprint(w, `{"error":1,"message":"Synthetic error","hint":"Check input","suggestions":[{"id":7,"name":"Synthetic Insurer","match":"starts"}]}`)
			}))
			defer server.Close()
			client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL), hawkeye.WithAdminAccess(true))
			if err != nil {
				t.Fatal(err)
			}
			got, err := client.Financials.Get(context.Background(), 1)
			var apiErr *hawkeye.APIError
			if got != nil || !errors.Is(err, tc.target) || !errors.Is(err, hawkeye.ErrAPI) ||
				!errors.As(err, &apiErr) || apiErr.StatusCode != tc.status || apiErr.Code != 1 ||
				apiErr.Message != "Synthetic error" || apiErr.Hint != "Check input" ||
				len(apiErr.Suggestions) != 1 || apiErr.Suggestions[0].ID != 7 || calls != 1 {
				t.Fatalf("unexpected error %v, detail %+v, calls %d", err, apiErr, calls)
			}
			if tc.status == 403 && errors.Is(err, hawkeye.ErrNotFound) ||
				tc.status == 404 && errors.Is(err, hawkeye.ErrForbidden) {
				t.Fatal("forbidden and not found conflated")
			}
		})
	}
}

func TestCancellation(t *testing.T) {
	started := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-r.Context().Done()
	}))
	defer server.Close()
	client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL), hawkeye.WithHTTPClient(server.Client()))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := client.Financials.Get(ctx, 1)
		done <- err
	}()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("request never started")
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected cancellation, got %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("cancellation did not stop request")
	}
}

func TestMalformedResponses(t *testing.T) {
	for _, body := range []string{`not JSON`, `{"amount":"1.23"}`, `{"amount":92233720368547758.08}`, `{"date":"invalid"}`} {
		t.Run(body, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, body) }))
			defer server.Close()
			client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL))
			if err != nil {
				t.Fatal(err)
			}
			if got, err := client.Financials.Get(context.Background(), 1); err == nil || got != nil {
				t.Fatalf("expected decoding failure, got %v, %v", got, err)
			}
		})
	}
}

func TestNonJSONAPIFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprint(w, "<html>Forbidden</html>")
	}))
	defer server.Close()
	client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Financials.Get(context.Background(), 1)
	var apiErr *hawkeye.APIError
	if !errors.Is(err, hawkeye.ErrForbidden) || !errors.As(err, &apiErr) || apiErr.StatusCode != 403 {
		t.Fatalf("lost HTTP error: %v", err)
	}
}

func ExampleNew() {
	legacy := v1.NewHawkeyeClient("token")
	customer, _ := hawkeye.New("token")
	admin, _ := hawkeye.New("token", hawkeye.WithAdminAccess(true))
	fmt.Println(legacy != nil, customer.Financials != nil, admin.Financials != nil)
	// Output: true true true
}
