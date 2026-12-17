package hawkeye_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	hawkeye "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk/v2"
)

func TestMasterClaimNumberRepresentations(t *testing.T) {
	for _, tc := range []struct {
		value string
		want  hawkeye.FileNumber
		null  bool
		bad   bool
	}{
		{value: "", null: true},
		{value: "null", null: true},
		{value: `""`, null: true},
		{value: "26110045", want: 26110045},
		{value: `"26110045"`, want: 26110045},
		{value: `"026110045"`, want: 26110045},
		{value: "0"},
		{value: `"0"`},
		{value: "9223372036854775807", want: 9223372036854775807},
		{value: `"9223372036854775807"`, want: 9223372036854775807},
		{value: "9223372036854775808", bad: true},
		{value: `"9223372036854775808"`, bad: true},
		{value: `"null"`, bad: true},
		{value: `"invalid"`, bad: true},
		{value: "1.5", bad: true},
		{value: `"1.5"`, bad: true},
		{value: "true", bad: true},
	} {
		t.Run(tc.value, func(t *testing.T) {
			body := `{}`
			if tc.value != "" {
				body = `{"masterclaimnumber":` + tc.value + `}`
			}
			var claim hawkeye.Claim
			var summary hawkeye.ClaimSummary
			claimErr := json.Unmarshal([]byte(body), &claim)
			summaryErr := json.Unmarshal([]byte(body), &summary)
			if tc.bad {
				if claimErr == nil || summaryErr == nil {
					t.Fatalf("invalid value accepted: detail=%v summary=%v", claimErr, summaryErr)
				}
				if claimErr.Error() != summaryErr.Error() ||
					!strings.Contains(claimErr.Error(), "invalid master file number") {
					t.Fatalf("inconsistent errors: detail=%v summary=%v", claimErr, summaryErr)
				}
				return
			}
			if claimErr != nil || summaryErr != nil {
				t.Fatalf("detail=%v summary=%v", claimErr, summaryErr)
			}
			for _, number := range []*hawkeye.FileNumber{claim.MasterClaimNumber, summary.MasterClaimNumber} {
				if tc.null {
					if number != nil {
						t.Fatalf("expected nil, got %v", *number)
					}
				} else if number == nil || *number != tc.want {
					t.Fatalf("master file number=%v, want %v", number, tc.want)
				}
			}
		})
	}
}

func TestResponseTimestampConventions(t *testing.T) {
	local := time.Local
	time.Local = time.FixedZone("non-UTC", 9*60*60)
	t.Cleanup(func() { time.Local = local })

	for _, tc := range []struct {
		value string
		want  string
		bad   bool
	}{
		{value: "null"},
		{value: `"2026-12-16"`, want: "2026-12-16T00:00:00Z"},
		{value: `"2026-12-16T12:13:14.123456789"`, want: "2026-12-16T12:13:14.123456789Z"},
		{value: `"2026-12-16 12:13:14.123456789"`, want: "2026-12-16T12:13:14.123456789Z"},
		{value: `"2026-12-16T12:13:14.123456789Z"`, want: "2026-12-16T12:13:14.123456789Z"},
		{value: `"2026-12-16T12:13:14.123456789-05:00"`, want: "2026-12-16T12:13:14.123456789-05:00"},
		{value: `"2026-02-30"`, bad: true},
		{value: `""`, bad: true},
		{value: "42", bad: true},
	} {
		t.Run(tc.value, func(t *testing.T) {
			var claim hawkeye.Claim
			var summary hawkeye.ClaimSummary
			var financial hawkeye.Financial
			for _, target := range []struct {
				field string
				model any
				date  **time.Time
			}{
				{"dateofloss", &claim, &claim.DateOfLoss},
				{"dateofloss", &summary, &summary.DateOfLoss},
				{"date", &financial, &financial.Date},
			} {
				err := json.Unmarshal([]byte(`{"`+target.field+`":`+tc.value+`}`), target.model)
				if tc.bad {
					if err == nil {
						t.Fatalf("%T accepted invalid date", target.model)
					}
					continue
				}
				if err != nil {
					t.Fatalf("%T: %v", target.model, err)
				}
				date := *target.date
				if tc.want == "" {
					if date != nil {
						t.Fatalf("%T: expected nil date", target.model)
					}
				} else if date == nil || date.Format(time.RFC3339Nano) != tc.want {
					t.Fatalf("%T: date=%v, want %s", target.model, date, tc.want)
				}
			}
		})
	}
}
