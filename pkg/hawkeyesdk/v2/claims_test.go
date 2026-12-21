package hawkeye_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	hawkeye "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk/v2"
)

func TestClaimIncidentNumber(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  *string
	}{
		{`{"incident_number":9007199254740993}`, new("9007199254740993")},
		{`{"incident_number":"00123"}`, new("00123")},
		{`{"incident_number":null}`, nil},
		{`{}`, nil},
	} {
		var summary hawkeye.ClaimSummary
		var claim hawkeye.Claim
		for _, dst := range []any{&summary, &claim} {
			if err := json.Unmarshal([]byte(tc.input), dst); err != nil {
				t.Errorf("%T: %v", dst, err)
			}
		}
		if !reflect.DeepEqual(summary.IncidentNumber, tc.want) || !reflect.DeepEqual(claim.IncidentNumber, tc.want) {
			t.Errorf("incident number changed for %s", tc.input)
		}
	}
}

func claimFixture(t *testing.T, admin bool) map[string]json.RawMessage {
	t.Helper()
	fields := make(map[string]json.RawMessage)
	files := []string{"testdata/claim-customer.json"}
	if admin {
		files = append(files, "testdata/claim-admin-fields.json")
	}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, &fields); err != nil {
			t.Fatal(err)
		}
	}
	return fields
}

func claimClient(t *testing.T, admin bool, handler http.HandlerFunc) *hawkeye.Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client, err := hawkeye.New("token", hawkeye.WithAdminAccess(admin),
		hawkeye.WithBaseURL(server.URL+"/api/v2"), hawkeye.WithHTTPClient(server.Client()))
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestClaimCompleteExamples(t *testing.T) {
	for _, admin := range []bool{false, true} {
		t.Run(fmt.Sprintf("admin=%t", admin), func(t *testing.T) {
			fields := claimFixture(t, admin)
			prefix := "/client"
			if admin {
				prefix = "/admin"
			}
			client := claimClient(t, admin, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/api/v2"+prefix+"/claims/26110045" ||
					r.Header.Get("Authorization") != "Bearer token" || r.Header.Get("Accept") != "application/json" {
					t.Errorf("unexpected request: %s %s %v", r.Method, r.URL, r.Header)
				}
				_ = json.NewEncoder(w).Encode(fields)
			})
			claim, err := client.Claims.Get(context.Background(), 26110045)
			if err != nil {
				t.Fatal(err)
			}
			if claim.ID != 13803 || claim.FileNumber != 26110045 || claim.CustomerID != 10004 ||
				claim.MasterClaimNumber == nil || *claim.MasterClaimNumber != claim.FileNumber ||
				claim.ClientClaimNo == nil || *claim.ClientClaimNo != "CUSTOMER-REF" ||
				claim.ClaimNumber == nil || *claim.ClaimNumber != "INSURER-REF" {
				t.Fatalf("claim identifiers mixed or missing: %+v", claim)
			}
			if claim.EstimateAmount == nil || claim.EstimateAmount.Cents() != 425000 ||
				claim.DVAmt == nil || claim.DVAmt.Cents() != 41250 ||
				claim.LaborHours == nil || *claim.LaborHours != 22.5 ||
				claim.DamageModifier == nil || *claim.DamageModifier != 0.5 {
				t.Fatalf("money, rates or hours: %+v", claim)
			}
			if len(claim.InsuranceCompanies) != 1 || claim.InsuranceCompanies[0].ID == nil ||
				*claim.InsuranceCompanies[0].ID != 236 {
				t.Fatalf("insurers: %+v", claim.InsuranceCompanies)
			}
			if (claim.Locked != nil) != admin || (claim.RecordDate != nil) != admin {
				t.Fatalf("admin presence: %+v", claim)
			}
			assertClaimFields(t, claim, fields)
		})
	}
}

// Check every documented example key, including fields whose example is null.
// Re-encoding must preserve values rather than silently drop unknown fields.
func assertClaimFields(t *testing.T, claim *hawkeye.Claim, fields map[string]json.RawMessage) {
	t.Helper()
	data, err := json.Marshal(claim)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]json.RawMessage
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	types := make(map[string]reflect.Type)
	model := reflect.TypeOf(*claim)
	for i := 0; i < model.NumField(); i++ {
		field := model.Field(i)
		types[field.Tag.Get("json")] = field.Type
	}
	for key, raw := range fields {
		kind, exists := types[key]
		if !exists {
			t.Errorf("documented field %q missing from Claim", key)
			continue
		}
		want := string(raw)
		if kind == reflect.TypeOf((*time.Time)(nil)) && want != "null" {
			var date string
			_ = json.Unmarshal(raw, &date)
			var parsed time.Time
			for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05.999999999", time.DateOnly} {
				parsed, err = time.Parse(layout, date)
				if err == nil {
					break
				}
			}
			if err != nil {
				t.Fatalf("invalid fixture date %q: %v", date, err)
			}
			encoded, _ := parsed.MarshalJSON()
			want = string(encoded)
		}
		if key == "masterclaimnumber" && want != "null" {
			want = strings.Trim(want, `"`)
		}
		var expected, actual any
		if err := json.Unmarshal([]byte(want), &expected); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(got[key], &actual); err != nil {
			t.Errorf("field %s not encoded: %v", key, err)
			continue
		}
		if !reflect.DeepEqual(actual, expected) {
			t.Errorf("%s: got %s, want %s", key, got[key], want)
		}
	}
}

func TestClaimPreviouslyNullAndSchemaOnlyFields(t *testing.T) {
	fields := claimFixture(t, true)
	// Populate fields that the complete examples only demonstrate as null.
	for _, key := range strings.Fields(`
		subpolicynumber priortpaname priorclaimreference catastrophedesc catastrophe
		adjfax disclaimerofcoveragereason ibccode ibcsegment osfilob
		periodofcovernarrative pcscode peerreviewby dateclaimamountagreedwith
		causeoflosscode1 causeoflosscode2 firereportnumber firereportingagency
		litigationstatus plan patientname treatmenttype countryoftreatment
		bodyfunctionsorstructuresaffected incident_number
		renterphone renteremail refertounderwriters`) {
		// Values are synthetic, not private customer data.
		fields[key] = json.RawMessage(`"synthetic"`)
	}
	// All date fields, not just those populated in the endpoint examples.
	model := reflect.TypeOf(hawkeye.Claim{})
	for i := 0; i < model.NumField(); i++ {
		field := model.Field(i)
		if field.Type == reflect.TypeOf((*time.Time)(nil)) {
			fields[field.Tag.Get("json")] = json.RawMessage(`"2026-06-01"`)
		}
	}
	for _, key := range strings.Fields(`
		salvagequote bodilyinjury settlement_salvage settlement_other supplement2 settlementcalcpdsupd
		demandoffer demand_admin_fee demand_appraisal_fee exgratispayment excesspayment
		subro_estimateamount subro_acv subro_continuedrentalamt subro_dv_amt
		subro_towing subro_storage subro_salvagequote subro_bodilyinjury
		subro_demand_admin_fee subro_demand_appraisal_fee subro_totaldemand
		projectedrecovery defencefeereserve tpafeereserve attorneycoveragefeereserve
		attorneymonitoringfeereserve otherfeereserve`) {
		fields[key] = json.RawMessage(`12.34`)
	}
	for _, key := range strings.Fields("riskcodeid teamleader_adjid virtualasstid appraiserid") {
		fields[key] = json.RawMessage(`42`)
	}
	fields["locationofrisklocationid"] = json.RawMessage(`"NY"`)
	fields["percentceded"] = json.RawMessage(`12.5`)
	client := claimClient(t, true, func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(fields)
	})
	claim, err := client.Claims.Get(context.Background(), 26110045)
	if err != nil {
		t.Fatal(err)
	}
	assertClaimFields(t, claim, fields)
	if claim.SettlementCalcPDSupd == nil || *claim.SettlementCalcPDSupd != hawkeye.Money(1234) {
		t.Fatalf("settlementcalcpdsupd: got %v, want 1234 cents", claim.SettlementCalcPDSupd)
	}
	if claim.PercentCeded == nil || *claim.PercentCeded != 12.5 || claim.RenterPhone == nil || claim.RenterEmail == nil {
		t.Fatalf("schema-only fields or rate lost: %+v", claim)
	}
}

func TestSparseClaimAndNullVersusZero(t *testing.T) {
	for _, admin := range []bool{false, true} {
		t.Run(fmt.Sprintf("admin=%t", admin), func(t *testing.T) {
			client := claimClient(t, admin, func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprint(w, `{"id":42,"filenumber":26110045,"customerid":10004,
					"estimateamount":0,"acv":null,"laborhours":0,"percentceded":null,
					"totalloss":false,"policyrequested":null,"dateofloss":null,
					"vehvin":"historical unknown","insurancecompanies":[{"id":null,"name":"Unknown"}]}`)
			})
			claim, err := client.Claims.Get(context.Background(), 26110045)
			if err != nil {
				t.Fatal(err)
			}
			if claim.EstimateAmount == nil || claim.EstimateAmount.Cents() != 0 || claim.ACV != nil ||
				claim.LaborHours == nil || *claim.LaborHours != 0 || claim.PercentCeded != nil ||
				claim.TotalLoss == nil || *claim.TotalLoss || claim.PolicyRequested != nil ||
				claim.DateOfLoss != nil || claim.VehVIN == nil || *claim.VehVIN != "historical unknown" ||
				claim.InsuranceCompanies[0].ID != nil || claim.RenterPhone != nil {
				t.Fatalf("sparse values lost: %+v", claim)
			}
		})
	}
}

func TestClaimDateFormatsAndFailures(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"2026-06-07", "2026-06-07T00:00:00Z"},
		{"2026-06-07T14:22:11", "2026-06-07T14:22:11Z"},
		{"2026-06-07T14:22:11.123456", "2026-06-07T14:22:11.123456Z"},
		{"2026-06-07 14:22:11.123", "2026-06-07T14:22:11.123Z"},
		{"2026-06-07T14:22:11.123Z", "2026-06-07T14:22:11.123Z"},
		{"2026-06-07T14:22:11+02:00", "2026-06-07T14:22:11+02:00"},
		{"2026-02-30", ""},
		{"", ""},
		{"not-a-date", ""},
	} {
		t.Run(tc.input, func(t *testing.T) {
			client := claimClient(t, true, func(w http.ResponseWriter, r *http.Request) {
				_ = json.NewEncoder(w).Encode(map[string]string{"dateofloss": tc.input, "recorddate": tc.input})
			})
			claim, err := client.Claims.Get(context.Background(), 26110045)
			if tc.want == "" {
				if err == nil || claim != nil {
					t.Fatalf("expected decode failure: %+v, %v", claim, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if claim.DateOfLoss == nil || claim.DateOfLoss.Format(time.RFC3339Nano) != tc.want ||
				claim.RecordDate == nil || claim.RecordDate.Format(time.RFC3339Nano) != tc.want {
				t.Fatalf("date mismatch: %+v", claim)
			}
		})
	}
}

func TestClaimAccessErrorsAndLocalValidation(t *testing.T) {
	for _, admin := range []bool{false, true} {
		for _, status := range []int{http.StatusForbidden, http.StatusNotFound} {
			t.Run(fmt.Sprintf("admin=%t/status=%d", admin, status), func(t *testing.T) {
				var requests atomic.Int32
				client := claimClient(t, admin, func(w http.ResponseWriter, r *http.Request) {
					requests.Add(1)
					w.WriteHeader(status)
					fmt.Fprint(w, `{"error":1,"message":"claim not found or inaccessible"}`)
				})
				for _, number := range []hawkeye.FileNumber{0, -1, 261100450, 26120045} {
					if _, err := client.Claims.Get(context.Background(), number); !errors.Is(err, hawkeye.ErrInvalidInput) {
						t.Errorf("invalid %d: %v", number, err)
					}
				}
				if requests.Load() != 0 {
					t.Fatal("invalid file number sent HTTP")
				}
				claim, err := client.Claims.Get(context.Background(), 26110045)
				want := hawkeye.ErrNotFound
				if status == http.StatusForbidden {
					want = hawkeye.ErrForbidden
				}
				var apiErr *hawkeye.APIError
				if claim != nil || !errors.Is(err, want) || !errors.As(err, &apiErr) || apiErr.StatusCode != status {
					t.Fatalf("access error: %+v, %v", claim, err)
				}
				if requests.Load() != 1 {
					t.Fatalf("retried an access error: %d requests", requests.Load())
				}
			})
		}
	}
}

func TestClaimCancellation(t *testing.T) {
	var requests atomic.Int32
	client := claimClient(t, false, func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		fmt.Fprint(w, `{}`)
	})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := client.Claims.Get(ctx, 26110045); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation: %v", err)
	}
	if requests.Load() != 0 {
		t.Fatalf("cancelled request sent HTTP: %d", requests.Load())
	}
}

func ExampleClaimsService_Get() {
	client, err := hawkeye.New("token")
	if err != nil {
		panic(err)
	}
	number, err := hawkeye.ParseFileNumber("26110045")
	if err != nil {
		panic(err)
	}
	claim, err := client.Claims.Get(context.Background(), number)
	if err != nil {
		panic(err)
	}
	fmt.Println(claim.FileNumber, claim.Status)
}
