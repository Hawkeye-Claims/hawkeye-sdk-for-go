package hawkeye_test

import (
	"context"
	"fmt"
	"net/http"
	"sync/atomic"
	"testing"

	hawkeye "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk/v2"
)

func TestCreateClaimUserIDDoesNotLeakBetweenRequests(t *testing.T) {
	for _, admin := range []bool{false, true} {
		t.Run(fmt.Sprintf("admin=%t", admin), func(t *testing.T) {
			var calls atomic.Int32
			client := claimClient(t, admin, func(w http.ResponseWriter, r *http.Request) {
				want := ""
				if calls.Add(1) == 1 {
					want = "42"
				}
				if got := r.Header.Get("X-Hawk-User-ID"); got != want {
					t.Errorf("X-Hawk-User-ID = %q, want %q", got, want)
				}
				w.WriteHeader(http.StatusCreated)
				fmt.Fprint(w, `{"filenumber":26110045,"success":true}`)
			})
			input := validCreateClaim()
			if admin {
				id := hawkeye.CustomerID(10004)
				input.CustomerID = &id
			}
			if _, err := client.Claims.Create(context.Background(), input, hawkeye.WithUserID(42)); err != nil {
				t.Fatal(err)
			}
			if _, err := client.Claims.Create(context.Background(), input); err != nil {
				t.Fatal(err)
			}
			if calls.Load() != 2 {
				t.Fatalf("requests = %d, want 2", calls.Load())
			}
		})
	}
}
