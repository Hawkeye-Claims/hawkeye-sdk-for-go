package hawkeye_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync/atomic"
	"testing"

	hawkeye "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk/v2"
)

func TestCreateClaimWithSuggestedInsurer(t *testing.T) {
	var calls atomic.Int32
	client := claimClient(t, false, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v2/client/claims" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
		}
		var body map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if calls.Add(1) == 1 {
			if string(body["inscompaniesid"]) != `"Allstate"` {
				t.Errorf("insurer = %s", body["inscompaniesid"])
			}
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"error":1,"message":"Ambiguous insurer","suggestions":[{"id":15,"name":"Allstate","match":"starts"}]}`)
			return
		}
		if string(body["inscompaniesid"]) != "15" {
			t.Errorf("suggested insurer = %s", body["inscompaniesid"])
		}
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"filenumber":26110045,"success":true}`)
	})
	input := validCreateClaim()
	_, err := client.Claims.Create(context.Background(), input)
	var apiErr *hawkeye.APIError
	if !errors.As(err, &apiErr) || len(apiErr.Suggestions) != 1 {
		t.Fatalf("missing insurer suggestion: %v", err)
	}
	input.InsCompaniesID = hawkeye.InsuranceCompanySelection{ID: apiErr.Suggestions[0].ID}
	got, err := client.Claims.Create(context.Background(), input)
	if err != nil || got == nil || !got.Success || got.FileNumber != 26110045 || calls.Load() != 2 {
		t.Fatalf("result=%+v error=%v requests=%d", got, err, calls.Load())
	}
}
