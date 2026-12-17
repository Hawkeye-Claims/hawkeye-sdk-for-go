package hawkeye_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	hawkeye "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk/v2"
)

func validCreateClaim() hawkeye.CreateClaimInput {
	return hawkeye.CreateClaimInput{
		RenterName:     "Test Renter",
		InsCompaniesID: hawkeye.InsuranceCompanySelection{Name: "Allstate"},
		DateOfLoss:     time.Date(2026, 8, 12, 0, 0, 0, 0, time.FixedZone("local", -7*60*60)),
		VehMake:        "Test Make", VehModel: "Test Model", VehVIN: "1G1YY26U875100001",
	}
}

func TestCreateClaimRoutesAndFields(t *testing.T) {
	for _, admin := range []bool{false, true} {
		for _, selection := range []struct {
			name  string
			value hawkeye.InsuranceCompanySelection
			wire  string
		}{
			{"name", hawkeye.InsuranceCompanySelection{Name: "Allstate"}, `"Allstate"`},
			{"id", hawkeye.InsuranceCompanySelection{ID: 15}, `15`},
			{"ids", hawkeye.InsuranceCompanySelection{IDs: []hawkeye.InsuranceCompanyID{15, 17}}, `[15,17]`},
		} {
			t.Run(fmt.Sprintf("admin=%t/%s", admin, selection.name), func(t *testing.T) {
				input := validCreateClaim()
				input.InsCompaniesID = selection.value
				input.ClientClaimNo, input.ClaimNumber, input.Note = "CLIENT-1", "INS-1", "Facts of loss"
				input.InsuredName, input.PolicyNumber = "Test Insured", "POL-1"
				input.RenterPhone, input.RenterEmail = "555-0100", "renter@example.test"
				input.VehLocationDetails, input.VehLocationCity, input.VehLocationState = "Lot", "City", "CA"
				year := 2009
				input.VehYear = &year
				input.VehEdition, input.VehColor = "Edition", "Blue"
				input.VehPlateNumber, input.VehUnitNumber = "PLATE", "UNIT"
				customer := hawkeye.CustomerID(10004)
				prefix, selector := "/client", "branchid"
				input.BranchID = &customer
				if admin {
					prefix, selector = "/admin", "customerid"
					input.BranchID, input.CustomerID = nil, &customer
				}
				var calls atomic.Int32
				client := claimClient(t, admin, func(w http.ResponseWriter, r *http.Request) {
					calls.Add(1)
					if r.Method != http.MethodPost || r.URL.Path != "/api/v2"+prefix+"/claims" ||
						r.Header.Get("Authorization") != "Bearer token" ||
						r.Header.Get("Content-Type") != "application/json" ||
						r.Header.Get("Accept") != "application/json" || r.Header.Get("X-Hawk-User-ID") != "42" {
						t.Errorf("unexpected request: %s %s %v", r.Method, r.URL, r.Header)
					}
					var got map[string]json.RawMessage
					if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
						t.Error(err)
					}
					want := map[string]any{
						"clientclaimno": "CLIENT-1", "claimnumber": "INS-1", "note": "Facts of loss",
						"rentername": "Test Renter", "insuredname": "Test Insured", "policynumber": "POL-1",
						"renterphone": "555-0100", "renteremail": "renter@example.test", "dateofloss": "2026-08-12",
						"vehlocationdetails": "Lot", "vehlocationcity": "City", "vehlocationstate": "CA",
						"vehyear": 2009, "vehmake": "Test Make", "vehmodel": "Test Model", "vehedition": "Edition",
						"vehcolor": "Blue", "vehvin": "1G1YY26U875100001", "vehplatenumber": "PLATE", "vehunitnumber": "UNIT",
						selector: 10004,
					}
					if len(got) != len(want)+1 {
						t.Errorf("unexpected fields: %s", got)
					}
					for key, value := range want {
						data, _ := json.Marshal(value)
						if string(got[key]) != string(data) {
							t.Errorf("%s = %s, want %s", key, got[key], data)
						}
					}
					if string(got["inscompaniesid"]) != selection.wire {
						t.Errorf("insurer = %s", got["inscompaniesid"])
					}
					w.WriteHeader(http.StatusCreated)
					fmt.Fprint(w, `{"filenumber":26110045,"message":"Created","error":0,"success":true}`)
				})
				got, err := client.Claims.Create(context.Background(), input, hawkeye.WithUserID(42))
				if err != nil || got == nil || *got != (hawkeye.CreateClaimResponse{
					FileNumber: 26110045, Message: "Created", Success: true,
				}) {
					t.Fatalf("acknowledgment = %+v, %v", got, err)
				}
				if calls.Load() != 1 {
					t.Fatalf("requests = %d, want one POST only", calls.Load())
				}
			})
		}
	}
}

func TestCreateClaimCustomerSelection(t *testing.T) {
	for _, explicit := range []bool{false, true} {
		input := validCreateClaim()
		id := hawkeye.CustomerID(10004)
		if explicit {
			input.CustomerID = &id
		}
		client := claimClient(t, false, func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-Hawk-User-ID") != "" {
				t.Error("unexpected attribution")
			}
			var body map[string]json.RawMessage
			_ = json.NewDecoder(r.Body).Decode(&body)
			if _, ok := body["customerid"]; ok != explicit {
				t.Errorf("customer selection = %s", body["customerid"])
			}
			if _, ok := body["branchid"]; ok {
				t.Error("unexpected branch selector")
			}
			w.WriteHeader(http.StatusCreated)
			fmt.Fprint(w, `{"filenumber":26110045,"success":true}`)
		})
		if _, err := client.Claims.Create(context.Background(), input); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCreateClaimInvalidInputSendsNoRequest(t *testing.T) {
	cases := []struct {
		name    string
		change  func(*hawkeye.CreateClaimInput)
		admin   bool
		options []hawkeye.WriteOption
	}{
		{name: "renter", change: func(i *hawkeye.CreateClaimInput) { i.RenterName = " " }},
		{name: "make", change: func(i *hawkeye.CreateClaimInput) { i.VehMake = "" }},
		{name: "model", change: func(i *hawkeye.CreateClaimInput) { i.VehModel = "" }},
		{name: "vin", change: func(i *hawkeye.CreateClaimInput) { i.VehVIN = "INVALID" }},
		{name: "missing vin", change: func(i *hawkeye.CreateClaimInput) { i.VehVIN = "" }},
		{name: "date", change: func(i *hawkeye.CreateClaimInput) { i.DateOfLoss = time.Time{} }},
		{name: "time of day", change: func(i *hawkeye.CreateClaimInput) { i.DateOfLoss = i.DateOfLoss.Add(time.Second) }},
		{name: "insurer", change: func(i *hawkeye.CreateClaimInput) { i.InsCompaniesID = hawkeye.InsuranceCompanySelection{} }},
		{name: "blank insurer", change: func(i *hawkeye.CreateClaimInput) { i.InsCompaniesID.Name = " " }},
		{name: "negative insurer", change: func(i *hawkeye.CreateClaimInput) { i.InsCompaniesID = hawkeye.InsuranceCompanySelection{ID: -1} }},
		{name: "empty insurers", change: func(i *hawkeye.CreateClaimInput) {
			i.InsCompaniesID = hawkeye.InsuranceCompanySelection{IDs: []hawkeye.InsuranceCompanyID{}}
		}},
		{name: "invalid insurer list", change: func(i *hawkeye.CreateClaimInput) {
			i.InsCompaniesID = hawkeye.InsuranceCompanySelection{IDs: []hawkeye.InsuranceCompanyID{15, 0}}
		}},
		{name: "conflicting insurers", change: func(i *hawkeye.CreateClaimInput) { i.InsCompaniesID.ID = 15 }},
		{name: "admin customer", admin: true},
		{name: "admin branch", admin: true, change: func(i *hawkeye.CreateClaimInput) { id := hawkeye.CustomerID(1); i.BranchID = &id }},
		{name: "customer ID", change: func(i *hawkeye.CreateClaimInput) { id := hawkeye.CustomerID(0); i.CustomerID = &id }},
		{name: "branch ID", change: func(i *hawkeye.CreateClaimInput) { id := hawkeye.CustomerID(-1); i.BranchID = &id }},
		{name: "conflicting selectors", change: func(i *hawkeye.CreateClaimInput) { id := hawkeye.CustomerID(1); i.BranchID, i.CustomerID = &id, &id }},
		{name: "user ID", options: []hawkeye.WriteOption{hawkeye.WithUserID(0)}},
		{name: "nil option", options: []hawkeye.WriteOption{nil}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			client := claimClient(t, tc.admin, func(w http.ResponseWriter, r *http.Request) { calls.Add(1) })
			input := validCreateClaim()
			if tc.change != nil {
				tc.change(&input)
			}
			got, err := client.Claims.Create(context.Background(), input, tc.options...)
			if got != nil || !errors.Is(err, hawkeye.ErrInvalidInput) || calls.Load() != 0 {
				t.Fatalf("result=%+v error=%v requests=%d", got, err, calls.Load())
			}
		})
	}
}

func TestCreateClaimFailures(t *testing.T) {
	for _, admin := range []bool{false, true} {
		for _, tc := range []struct {
			status   int
			body     string
			sentinel error
		}{
			{400, `{"error":1,"message":"Ambiguous insurer","hint":"Use an ID","suggestions":[{"id":15,"name":"Allstate","match":"starts"}]}`, hawkeye.ErrInvalidInput},
			{401, `{"error":1,"message":"Unauthorized"}`, hawkeye.ErrUnauthorized},
			{403, `{"error":1,"message":"Forbidden"}`, hawkeye.ErrForbidden},
			{404, `{"error":1,"message":"Customer ID not found"}`, hawkeye.ErrNotFound},
			{500, `gateway failure`, hawkeye.ErrAPI},
			{201, `{`, nil},
		} {
			t.Run(fmt.Sprintf("admin=%t/status=%d", admin, tc.status), func(t *testing.T) {
				var calls atomic.Int32
				client := claimClient(t, admin, func(w http.ResponseWriter, r *http.Request) {
					calls.Add(1)
					w.WriteHeader(tc.status)
					fmt.Fprint(w, tc.body)
				})
				input := validCreateClaim()
				if admin {
					id := hawkeye.CustomerID(10004)
					input.CustomerID = &id
				}
				got, err := client.Claims.Create(context.Background(), input)
				if got != nil || err == nil || calls.Load() != 1 {
					t.Fatalf("result=%+v error=%v requests=%d", got, err, calls.Load())
				}
				if tc.sentinel != nil {
					var apiErr *hawkeye.APIError
					if !errors.Is(err, tc.sentinel) || !errors.As(err, &apiErr) || apiErr.StatusCode != tc.status {
						t.Fatalf("error = %v", err)
					}
					if tc.status == 400 && (apiErr.Hint != "Use an ID" || apiErr.Message != "Ambiguous insurer" ||
						!reflect.DeepEqual(apiErr.Suggestions, []hawkeye.Suggestion{{ID: 15, Name: "Allstate", Match: "starts"}})) {
						t.Fatalf("lost diagnostics: %+v", apiErr)
					}
				}
			})
		}
	}
}

func TestCreateClaimCancellation(t *testing.T) {
	var calls atomic.Int32
	client := claimClient(t, false, func(w http.ResponseWriter, r *http.Request) { calls.Add(1) })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	got, err := client.Claims.Create(ctx, validCreateClaim())
	if got != nil || !errors.Is(err, context.Canceled) || calls.Load() != 0 {
		t.Fatalf("result=%+v error=%v requests=%d", got, err, calls.Load())
	}
}

func TestCreateClaimDroppedConnectionIsNotRetried(t *testing.T) {
	var calls atomic.Int32
	client := claimClient(t, false, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		conn, _, err := w.(http.Hijacker).Hijack()
		if err != nil {
			t.Error(err)
			return
		}
		_ = conn.Close()
	})
	got, err := client.Claims.Create(context.Background(), validCreateClaim())
	if got != nil || err == nil || calls.Load() != 1 {
		t.Fatalf("result=%+v error=%v requests=%d", got, err, calls.Load())
	}
}
