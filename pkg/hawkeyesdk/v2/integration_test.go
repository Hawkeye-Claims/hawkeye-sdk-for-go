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

func TestSupportingWritesAreNotReplayed(t *testing.T) {
	for _, admin := range []bool{false, true} {
		for _, operation := range []string{"docfiles", "logtrail", "entities"} {
			for _, failure := range []string{"redirect", "connection closed"} {
				t.Run(fmt.Sprintf("admin=%t/%s/%s", admin, operation, failure), func(t *testing.T) {
					var calls atomic.Int32
					server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						calls.Add(1)
						prefix := "/client/"
						if admin {
							prefix = "/admin/"
						}
						if r.Method != http.MethodPost || r.URL.Path != prefix+operation {
							t.Errorf("unexpected replay or route: %s %s", r.Method, r.URL)
							w.WriteHeader(http.StatusInternalServerError)
							return
						}
						if failure == "redirect" {
							w.Header().Set("Location", "/replayed")
							w.WriteHeader(http.StatusTemporaryRedirect)
							fmt.Fprint(w, `{"message":"Moved","hint":"Check API root"}`)
							return
						}
						conn, _, err := w.(http.Hijacker).Hijack()
						if err != nil {
							t.Error(err)
							return
						}
						_ = conn.Close()
					}))
					defer server.Close()
					client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL),
						hawkeye.WithHTTPClient(server.Client()), hawkeye.WithAdminAccess(admin))
					if err != nil {
						t.Fatal(err)
					}
					ctx := context.Background()
					switch operation {
					case "docfiles":
						got, writeErr := client.Documents.Upload(ctx, hawkeye.DocumentUpload{
							FileNumber: 26110045, Filename: "report.txt", Bytes: []byte("report"),
						})
						err = writeErr
						if got != nil {
							t.Fatal("upload returned data after failure")
						}
					case "logtrail":
						got, writeErr := client.LogTrails.Create(ctx, hawkeye.CreateLogTrailInput{
							FileNumber: 26110045, Activity: "Reviewed",
						})
						err = writeErr
						if got != nil {
							t.Fatal("log create returned data after failure")
						}
					case "entities":
						got, writeErr := client.Entities.Create(ctx, hawkeye.EntityCreate{
							FileNumber: 26110045, Name: "Synthetic Party", Category: "Renter",
						})
						err = writeErr
						if got != nil {
							t.Fatal("entity create returned data after failure")
						}
					}
					if err == nil || calls.Load() != 1 {
						t.Fatalf("err=%v requests=%d, want failure and one request", err, calls.Load())
					}
					if failure == "redirect" {
						var api *hawkeye.APIError
						if !errors.As(err, &api) || api.StatusCode != 307 || api.Hint != "Check API root" {
							t.Fatalf("lost redirect diagnostics: %v", err)
						}
					}
				})
			}
		}
	}
}

func TestConcurrentClientsKeepConfigurationSeparate(t *testing.T) {
	// Construct every client before making requests, so shared mutable settings
	// would make the earlier clients use the last client's route or token.
	var clients []*hawkeye.Client
	for _, admin := range []bool{false, true} {
		token := fmt.Sprintf("token-admin-%t", admin)
		prefix := "/api/v2/client"
		if admin {
			prefix = "/api/v2/admin"
		}
		var calls atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			if r.URL.Path != prefix+"/financials/1" || r.Header.Get("Authorization") != "Bearer "+token {
				t.Errorf("configuration leaked: %s %v", r.URL, r.Header)
			}
			fmt.Fprint(w, `{"financialid":1,"amount":0}`)
		}))
		t.Cleanup(server.Close)
		t.Cleanup(func() {
			if got := calls.Load(); got != 10 {
				t.Errorf("admin=%t requests=%d, want 10", admin, got)
			}
		})
		client, err := hawkeye.New(token, hawkeye.WithBaseURL(server.URL+"/api/v2"),
			hawkeye.WithHTTPClient(server.Client()), hawkeye.WithAdminAccess(admin))
		if err != nil {
			t.Fatal(err)
		}
		clients = append(clients, client)
	}
	for i, client := range clients {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			t.Parallel()
			for range 10 {
				got, err := client.Financials.Get(t.Context(), 1)
				if err != nil || got == nil || got.Amount == nil || got.Amount.Cents() != 0 {
					t.Fatalf("financial=%+v err=%v", got, err)
				}
			}
		})
	}
}
