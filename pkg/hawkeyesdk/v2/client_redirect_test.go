package hawkeye_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	hawkeye "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk/v2"
)

func TestWriteRedirectsDoNotReplayAndPreserveReadRedirects(t *testing.T) {
	for _, status := range []int{301, 302, 303, 307, 308} {
		for _, customRedirect := range []bool{false, true} {
			t.Run(fmt.Sprintf("status=%d/custom=%t", status, customRedirect), func(t *testing.T) {
				var writes, redirected, callbacks atomic.Int32
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.Method == http.MethodPost {
						writes.Add(1)
					}
					if r.URL.Path == "/redirected" {
						redirected.Add(1)
						fmt.Fprint(w, `{"filenumber":26110045,"success":true}`)
						return
					}
					w.Header().Set("Location", "/redirected")
					w.WriteHeader(status)
					fmt.Fprint(w, `{"error":1,"message":"Moved","hint":"Check the API root"}`)
				}))
				defer server.Close()
				httpClient := server.Client()
				if customRedirect {
					httpClient.CheckRedirect = func(*http.Request, []*http.Request) error {
						callbacks.Add(1)
						return nil
					}
				}
				client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL),
					hawkeye.WithHTTPClient(httpClient))
				if err != nil {
					t.Fatal(err)
				}

				got, err := client.Claims.Create(context.Background(), validCreateClaim())
				var apiErr *hawkeye.APIError
				if got != nil || !errors.Is(err, hawkeye.ErrAPI) || !errors.As(err, &apiErr) {
					t.Fatalf("result=%+v error=%v, want APIError", got, err)
				}
				if apiErr.StatusCode != status || apiErr.Code != 1 ||
					apiErr.Message != "Moved" || apiErr.Hint != "Check the API root" {
					t.Fatalf("lost redirect diagnostics: %+v", apiErr)
				}
				if writes.Load() != 1 || redirected.Load() != 0 || callbacks.Load() != 0 {
					t.Fatalf("writes=%d redirected=%d callbacks=%d, want 1/0/0",
						writes.Load(), redirected.Load(), callbacks.Load())
				}

				claim, err := client.Claims.Get(context.Background(), 26110045)
				if err != nil || claim == nil || claim.FileNumber != 26110045 {
					t.Fatalf("read after write: claim=%+v error=%v", claim, err)
				}
				wantCallbacks := int32(0)
				if customRedirect {
					wantCallbacks = 1
				}
				if writes.Load() != 1 || redirected.Load() != 1 || callbacks.Load() != wantCallbacks {
					t.Fatalf("writes=%d redirected=%d callbacks=%d, want 1/1/%d",
						writes.Load(), redirected.Load(), callbacks.Load(), wantCallbacks)
				}
			})
		}
	}
}
