package hawkeye_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	hawkeye "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk/v2"
)

func TestClaimListCollectsFilteredPages(t *testing.T) {
	for _, admin := range []bool{false, true} {
		t.Run(fmt.Sprintf("admin=%t", admin), func(t *testing.T) {
			const cursor = "opaque+/=& ?%雪"
			calls := 0
			expected := url.Values{
				"customerid": {"10004"}, "branchid": {"10005"},
				"insurancecompaniesid": {"236"}, "policynumber": {"POL & 1"},
				"insuredname": {"Insured"}, "claimantname": {"Claimant"},
				"vin": {"1G1YY26U875100001"}, "clientclaimno": {"REF+/="},
				"filenumber": {"26110045"}, "datefrom": {"2026-06-01"},
				"dateto": {"2026-06-30"}, "page_size": {"1"},
				"includeinactive": {"true"},
			}
			prefix := "client"
			if admin {
				prefix = "admin"
				expected.Set("includetestfiles", "true")
			}
			client := claimClient(t, admin, func(w http.ResponseWriter, r *http.Request) {
				calls++
				if calls == 2 {
					expected.Set("next_page_token", cursor)
				}
				if calls > 2 || r.Method != "GET" || r.URL.Path != "/api/v2/"+prefix+"/claims" ||
					r.Header.Get("Authorization") != "Bearer token" ||
					r.Header.Get("Accept") != "application/json" ||
					!reflect.DeepEqual(r.URL.Query(), expected) {
					t.Errorf("request %d: %s %s %v", calls, r.Method, r.URL, r.Header)
				}
				if calls == 1 {
					fmt.Fprintf(w, `{"claims":[{"id":13803,"filenumber":26110045,"masterclaimnumber":"26110045","customerid":10004,"customername":"Fleet","vehvin":"LEGACY VIN","insurancecompanies":[{"id":236,"name":"Insurer"}],"estimateamount":null,"dateofloss":"2026-06-06","recorddate":"2026-12-15T21:25:22.630414","claimduration":0,"totalloss":false}],"next_page_token":%q,"page_size":1}`, cursor)
				} else {
					fmt.Fprint(w, `{"claims":[{"filenumber":26110044,"estimateamount":0,"totalloss":true,"datereceived":"2026-06-06T12:00:00-04:00"}],"next_page_token":null,"page_size":1}`)
				}
			})
			opts := []hawkeye.ClaimListOption{
				hawkeye.WithClaimCustomerID(10004), hawkeye.WithClaimBranchID(10005),
				hawkeye.WithClaimInsurerID(236), hawkeye.WithClaimPolicyNumber("POL & 1"),
				hawkeye.WithClaimInsuredName("Insured"), hawkeye.WithClaimClaimantName("Claimant"),
				hawkeye.WithClaimVIN("1G1YY26U875100001"), hawkeye.WithClaimClientReference("REF+/="),
				hawkeye.WithClaimFileNumber(26110045), hawkeye.WithPageSize(1),
				hawkeye.WithClaimLossDateRange(time.Date(2026, 6, 1, 23, 0, 0, 0, time.FixedZone("west", -7*3600)),
					time.Date(2026, 6, 30, 0, 0, 0, 0, time.UTC)),
				hawkeye.WithClaimInactive(true),
			}
			if admin {
				opts = append(opts, hawkeye.WithClaimTestFiles(true))
			}
			claims, err := client.Claims.List(context.Background(), opts...)
			if err != nil {
				t.Fatal(err)
			}
			if calls != 2 || len(claims) != 2 || claims[0].FileNumber != 26110045 || claims[1].FileNumber != 26110044 {
				t.Fatalf("calls=%d claims=%+v", calls, claims)
			}
			first, second := claims[0], claims[1]
			if first.EstimateAmount != nil || second.EstimateAmount == nil || second.EstimateAmount.Cents() != 0 ||
				first.VehVIN == nil || *first.VehVIN != "LEGACY VIN" ||
				len(first.InsuranceCompanies) != 1 || first.InsuranceCompanies[0].ID == nil ||
				*first.InsuranceCompanies[0].ID != 236 ||
				first.MasterClaimNumber == nil || *first.MasterClaimNumber != first.FileNumber ||
				first.ClaimDuration == nil || *first.ClaimDuration != 0 || !second.TotalLoss {
				t.Fatalf("summary values lost: %+v %+v", first, second)
			}
			if first.DateOfLoss == nil || first.DateOfLoss.Format(time.RFC3339) != "2026-06-06T00:00:00Z" ||
				first.RecordDate == nil || first.RecordDate.Location() != time.UTC ||
				second.DateReceived == nil || second.DateReceived.Format(time.RFC3339) != "2026-06-06T12:00:00-04:00" {
				t.Fatalf("summary dates lost: %+v %+v", first, second)
			}
		})
	}
}

func TestClaimListDefaultsAndIndependentFlags(t *testing.T) {
	for _, tc := range []struct {
		name  string
		admin bool
		opts  []hawkeye.ClaimListOption
		query url.Values
	}{
		{name: "customer defaults", query: url.Values{}},
		{name: "admin defaults", admin: true, query: url.Values{}},
		{name: "test files only", admin: true, opts: []hawkeye.ClaimListOption{hawkeye.WithClaimTestFiles(true)}, query: url.Values{"includetestfiles": {"true"}}},
		{name: "closed only", admin: true, opts: []hawkeye.ClaimListOption{hawkeye.WithClaimInactive(true)}, query: url.Values{"includeinactive": {"true"}}},
		{name: "explicit false", admin: true, opts: []hawkeye.ClaimListOption{hawkeye.WithClaimTestFiles(false), hawkeye.WithClaimInactive(false)}, query: url.Values{"includetestfiles": {"false"}, "includeinactive": {"false"}}},
		{name: "insurer name and maximum page", opts: []hawkeye.ClaimListOption{hawkeye.WithClaimInsurerName("Example & Co"), hawkeye.WithPageSize(50)}, query: url.Values{"insurancecompaniesid": {"Example & Co"}, "page_size": {"50"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := claimClient(t, tc.admin, func(w http.ResponseWriter, r *http.Request) {
				if !reflect.DeepEqual(r.URL.Query(), tc.query) {
					t.Errorf("query=%v want=%v", r.URL.Query(), tc.query)
				}
				fmt.Fprint(w, `{"claims":[],"next_page_token":null}`)
			})
			claims, err := client.Claims.List(context.Background(), tc.opts...)
			if err != nil || claims == nil || len(claims) != 0 {
				t.Fatalf("claims=%v err=%v", claims, err)
			}
		})
	}
}

func TestClaimListRejectsInvalidOptionsBeforeHTTP(t *testing.T) {
	today := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	for _, option := range []hawkeye.ClaimListOption{
		nil, hawkeye.WithPageSize(0), hawkeye.WithPageSize(51),
		hawkeye.WithClaimCustomerID(0), hawkeye.WithClaimBranchID(-1),
		hawkeye.WithClaimInsurerID(-1), hawkeye.WithClaimInsurerName(" "),
		hawkeye.WithClaimPolicyNumber(""), hawkeye.WithClaimInsuredName(" "),
		hawkeye.WithClaimClaimantName(""), hawkeye.WithClaimClientReference(""),
		hawkeye.WithClaimVIN("INVALID"), hawkeye.WithClaimFileNumber(123),
		hawkeye.WithClaimLossDateRange(today, today.AddDate(0, 0, -1)),
		hawkeye.WithClaimLossDateRange(time.Time{}, today),
		hawkeye.WithClaimLossDateRange(today, time.Time{}),
		hawkeye.WithClaimTestFiles(true), hawkeye.WithClaimTestFiles(false),
	} {
		client := claimClient(t, false, func(w http.ResponseWriter, r *http.Request) {
			t.Error("invalid option sent HTTP request")
		})
		result, err := client.Claims.List(context.Background(), option)
		if result != nil || !errors.Is(err, hawkeye.ErrInvalidInput) {
			t.Fatalf("option=%v result=%v err=%v", option, result, err)
		}
	}
}

func TestClaimListDiscardsIncompleteResults(t *testing.T) {
	for _, failure := range []string{"repeat", "cycle", "http", "decode", "date", "money", "transport", "cancel"} {
		t.Run(failure, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var calls atomic.Int32
			client := claimClient(t, false, func(w http.ResponseWriter, r *http.Request) {
				call := calls.Add(1)
				if call == 1 {
					fmt.Fprint(w, `{"claims":[{"filenumber":26110045}],"next_page_token":"A"}`)
					if failure == "cancel" {
						cancel()
					}
					return
				}
				switch failure {
				case "repeat":
					fmt.Fprint(w, `{"claims":[],"next_page_token":"A"}`)
				case "cycle":
					token := "B"
					if call == 3 {
						token = "A"
					}
					fmt.Fprintf(w, `{"claims":[],"next_page_token":%q}`, token)
				case "http":
					w.WriteHeader(http.StatusForbidden)
					fmt.Fprint(w, `{"message":"denied"}`)
				case "decode":
					fmt.Fprint(w, `{"claims":[`)
				case "date":
					fmt.Fprint(w, `{"claims":[{"dateofloss":"bad"}]}`)
				case "money":
					fmt.Fprint(w, `{"claims":[{"estimateamount":"bad"}]}`)
				case "transport":
					conn, _, err := w.(http.Hijacker).Hijack()
					if err != nil {
						t.Error(err)
						return
					}
					_ = conn.Close()
				default:
					t.Error("request after cancellation")
				}
			})
			result, err := client.Claims.List(ctx)
			if result != nil || err == nil {
				t.Fatalf("incomplete result=%v err=%v", result, err)
			}
			switch failure {
			case "repeat", "cycle":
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
			default:
				if !strings.Contains(err.Error(), "hawkeye:") && failure != "transport" {
					t.Fatal(err)
				}
			}
			maxCalls := int32(2)
			// net/http may retry an idempotent GET on a reused connection.
			if failure == "cycle" || failure == "transport" {
				maxCalls = 3
			}
			if calls.Load() > maxCalls {
				t.Fatalf("unexpected requests: %d", calls.Load())
			}
		})
	}
}

func TestClaimListAlreadyCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	client := claimClient(t, false, func(w http.ResponseWriter, r *http.Request) {
		t.Error("cancelled list sent HTTP request")
	})
	result, err := client.Claims.List(ctx)
	if result != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("result=%v err=%v", result, err)
	}
}
