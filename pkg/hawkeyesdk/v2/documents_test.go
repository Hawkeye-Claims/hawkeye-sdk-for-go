package hawkeye_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"sync/atomic"
	"testing"
	"time"

	hawkeye "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk/v2"
)

func documentClient(t *testing.T, admin bool, handler http.HandlerFunc) *hawkeye.Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL+"/api/v2"),
		hawkeye.WithHTTPClient(server.Client()), hawkeye.WithAdminAccess(admin))
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func documentPrefix(admin bool) string {
	if admin {
		return "/api/v2/admin"
	}
	return "/api/v2/client"
}

func TestDocumentCategories(t *testing.T) {
	for _, admin := range []bool{false, true} {
		for _, search := range []string{"", "Police & report"} {
			for _, empty := range []bool{false, true} {
				t.Run(fmt.Sprintf("admin=%t/search=%s/empty=%t", admin, search, empty), func(t *testing.T) {
					var calls atomic.Int32
					client := documentClient(t, admin, func(w http.ResponseWriter, r *http.Request) {
						calls.Add(1)
						want := url.Values{}
						if search != "" {
							want.Set("q", search)
						}
						if r.Method != "GET" || r.URL.Path != documentPrefix(admin)+"/documentcategories" ||
							!reflect.DeepEqual(r.URL.Query(), want) || r.Header.Get("Authorization") != "Bearer token" {
							t.Errorf("unexpected request: %s %s %v", r.Method, r.URL, r.Header)
						}
						if empty {
							fmt.Fprint(w, `{"documentcategories":[]}`)
						} else {
							// Even an unexpected continuation token must not trigger pagination.
							fmt.Fprint(w, `{"documentcategories":[{"id":4,"name":"Police Report"}],"next_page_token":"ignored"}`)
						}
					})
					var options []hawkeye.DocumentCategoryOption
					if search != "" {
						options = append(options, hawkeye.WithDocumentCategorySearch(search))
					}
					got, err := client.Documents.Categories(context.Background(), options...)
					if err != nil || got == nil || calls.Load() != 1 {
						t.Fatalf("categories=%v err=%v calls=%d", got, err, calls.Load())
					}
					if empty {
						if len(got) != 0 {
							t.Fatal(got)
						}
					} else if !reflect.DeepEqual(got, []hawkeye.DocumentCategory{{ID: 4, Name: "Police Report"}}) {
						t.Fatal(got)
					}
				})
			}
		}
	}
}

func TestDocumentListAndGet(t *testing.T) {
	for _, admin := range []bool{false, true} {
		t.Run(fmt.Sprintf("admin=%t", admin), func(t *testing.T) {
			var calls atomic.Int32
			// A local URL would expose any accidental content fetch to this handler.
			var binaryURL string
			fixture := func(id int) string {
				extra := ""
				if admin {
					extra = `,"visibleToClient":false,"reference_number":"","amount":0`
				}
				return fmt.Sprintf(`{"docfileid":%d,"filenumber":26110045,"filename":"report.pdf","category":"Police Report","dateadded":"2026-06-11T10:15:00.123","user":"","notes":null,"url":%q,"status":"stored"%s}`, id, binaryURL, extra)
			}
			client := documentClient(t, admin, func(w http.ResponseWriter, r *http.Request) {
				binaryURL = "http://" + r.Host + "/binary"
				calls.Add(1)
				if r.Method != "GET" || r.Header.Get("Authorization") != "Bearer token" ||
					r.Header.Get("Accept") != "application/json" {
					t.Errorf("unexpected request: %s %s %v", r.Method, r.URL, r.Header)
				}
				switch r.URL.Path {
				case documentPrefix(admin) + "/docfiles/26110045":
					want := url.Values{"category": {"Police Report"}, "datefrom": {"2026-06-01"},
						"dateto": {"2026-06-30"}, "page_size": {"1"}}
					id, next := 73531, `"opaque +/=&"`
					if r.URL.Query().Get("next_page_token") != "" {
						want.Set("next_page_token", "opaque +/=&")
						id, next = 73532, "null"
					}
					if !reflect.DeepEqual(r.URL.Query(), want) {
						t.Errorf("query=%v want=%v", r.URL.Query(), want)
					}
					fmt.Fprintf(w, `{"docfiles":[%s],"next_page_token":%s}`, fixture(id), next)
				case documentPrefix(admin) + "/docfiles/26110045/73531":
					if r.URL.RawQuery != "" {
						t.Error(r.URL)
					}
					fmt.Fprint(w, fixture(73531))
				default:
					t.Errorf("unexpected request or binary fetch: %s", r.URL)
					w.WriteHeader(http.StatusNotFound)
				}
			})
			from := time.Date(2026, 6, 1, 23, 0, 0, 0, time.FixedZone("west", -7*3600))
			to := time.Date(2026, 6, 30, 0, 0, 0, 0, time.UTC)
			got, err := client.Documents.List(context.Background(), 26110045, hawkeye.WithDocumentCategory("Police Report"),
				hawkeye.WithDocumentDateFrom(from), hawkeye.WithDocumentDateTo(to), hawkeye.WithPageSize(1))
			if err != nil || len(got) != 2 || calls.Load() != 2 {
				t.Fatalf("list=%+v err=%v calls=%d", got, err, calls.Load())
			}
			detail, err := client.Documents.Get(context.Background(), 26110045, hawkeye.DocumentID(73531))
			if err != nil || detail == nil || !reflect.DeepEqual(*detail, got[0]) || calls.Load() != 3 {
				t.Fatalf("detail=%+v err=%v calls=%d", detail, err, calls.Load())
			}
			if got[0].ID != 73531 || got[1].ID != 73532 || detail.FileNumber != 26110045 ||
				detail.Filename != "report.pdf" || detail.Category == nil || *detail.Category != "Police Report" ||
				detail.User == nil || *detail.User != "" || detail.Notes != nil || detail.URL != binaryURL ||
				detail.Status != "stored" || !detail.DateAdded.Equal(time.Date(2026, 6, 11, 10, 15, 0, 123000000, time.UTC)) {
				t.Fatalf("metadata=%+v", detail)
			}
			if admin {
				if detail.VisibleToClient == nil || *detail.VisibleToClient || detail.ReferenceNumber == nil ||
					*detail.ReferenceNumber != "" || detail.Amount == nil || *detail.Amount != 0 {
					t.Fatalf("admin metadata=%+v", detail)
				}
			} else if detail.VisibleToClient != nil || detail.ReferenceNumber != nil || detail.Amount != nil {
				t.Fatalf("customer metadata=%+v", detail)
			}
		})
	}
}

func TestDocumentEmptyAndNullableFields(t *testing.T) {
	for _, admin := range []bool{false, true} {
		t.Run(fmt.Sprintf("admin=%t", admin), func(t *testing.T) {
			client := documentClient(t, admin, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.RawQuery != "" {
					t.Error(r.URL)
				}
				switch r.URL.Path {
				case documentPrefix(admin) + "/docfiles/26110045":
					fmt.Fprint(w, `{"docfiles":[],"next_page_token":null}`)
				case documentPrefix(admin) + "/docfiles/26110045/1":
					fmt.Fprint(w, `{"docfileid":1,"category":null,"user":null,"notes":null,"amount":null,"reference_number":null,"visibleToClient":null,"dateadded":"2026-06-11T12:15:00+02:00"}`)
				case documentPrefix(admin) + "/docfiles/26110045/2":
					fmt.Fprint(w, `{"docfileid":2,"amount":4250.125,"reference_number":"INV-2","visibleToClient":true}`)
				default:
					t.Errorf("unexpected path: %s", r.URL)
				}
			})
			items, err := client.Documents.List(context.Background(), 26110045)
			if err != nil || items == nil || len(items) != 0 {
				t.Fatalf("items=%v err=%v", items, err)
			}
			got, err := client.Documents.Get(context.Background(), 26110045, 1)
			if err != nil {
				t.Fatal(err)
			}
			if got.Category != nil || got.User != nil || got.Notes != nil || got.Amount != nil ||
				got.ReferenceNumber != nil || got.VisibleToClient != nil ||
				!got.DateAdded.Equal(time.Date(2026, 6, 11, 10, 15, 0, 0, time.UTC)) {
				t.Fatalf("nullable fields=%+v", got)
			}
			got, err = client.Documents.Get(context.Background(), 26110045, 2)
			if err != nil || got.Amount == nil || *got.Amount != 425013 || got.ReferenceNumber == nil ||
				*got.ReferenceNumber != "INV-2" || got.VisibleToClient == nil || !*got.VisibleToClient {
				t.Fatalf("optional fields=%+v err=%v", got, err)
			}
		})
	}
}

func TestDocumentReadErrors(t *testing.T) {
	for _, admin := range []bool{false, true} {
		for _, status := range []int{403, 404} {
			t.Run(fmt.Sprintf("admin=%t/status=%d", admin, status), func(t *testing.T) {
				var calls atomic.Int32
				client := documentClient(t, admin, func(w http.ResponseWriter, r *http.Request) {
					calls.Add(1)
					w.WriteHeader(status)
					fmt.Fprint(w, `{"error":1,"message":"document not found","hint":"check file number"}`)
				})
				ctx := context.Background()
				categories, categoryErr := client.Documents.Categories(ctx)
				items, listErr := client.Documents.List(ctx, 26110045)
				detail, getErr := client.Documents.Get(ctx, 26110045, 1)
				if categories != nil || items != nil || detail != nil || calls.Load() != 3 {
					t.Fatalf("failed reads returned data or retried, calls=%d", calls.Load())
				}
				want := hawkeye.ErrNotFound
				if status == 403 {
					want = hawkeye.ErrForbidden
				}
				for _, err := range []error{categoryErr, listErr, getErr} {
					var api *hawkeye.APIError
					if !errors.Is(err, want) || !errors.As(err, &api) || api.StatusCode != status ||
						api.Message != "document not found" || api.Hint != "check file number" {
						t.Fatalf("error=%v", err)
					}
				}
			})
		}
	}
}

func TestDocumentReadValidation(t *testing.T) {
	var calls atomic.Int32
	client := documentClient(t, false, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		t.Error("invalid input sent a request")
	})
	ctx := context.Background()
	date := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	for _, options := range [][]hawkeye.DocumentListOption{
		{nil}, {hawkeye.WithPageSize(0)}, {hawkeye.WithPageSize(51)}, {hawkeye.WithDocumentCategory(" ")},
		{hawkeye.WithDocumentDateFrom(time.Time{})}, {hawkeye.WithDocumentDateTo(time.Time{})},
		{hawkeye.WithDocumentDateFrom(date.AddDate(0, 0, 1)), hawkeye.WithDocumentDateTo(date)},
	} {
		got, err := client.Documents.List(ctx, 26110045, options...)
		if got != nil || !errors.Is(err, hawkeye.ErrInvalidInput) {
			t.Fatalf("list=%v err=%v", got, err)
		}
	}
	_, listErr := client.Documents.List(ctx, 0)
	_, fileErr := client.Documents.Get(ctx, 0, 1)
	_, idErr := client.Documents.Get(ctx, 26110045, 0)
	_, negativeErr := client.Documents.Get(ctx, 26110045, -1)
	_, categoryErr := client.Documents.Categories(ctx, nil)
	for _, err := range []error{listErr, fileErr, idErr, negativeErr, categoryErr} {
		if !errors.Is(err, hawkeye.ErrInvalidInput) {
			t.Fatal(err)
		}
	}
	if calls.Load() != 0 {
		t.Fatal(calls.Load())
	}
}

func TestDocumentListIncompleteResults(t *testing.T) {
	for _, mode := range []string{"repeat", "later error", "cancel", "malformed"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var calls atomic.Int32
			client := documentClient(t, false, func(w http.ResponseWriter, r *http.Request) {
				n := calls.Add(1)
				if mode == "cancel" {
					cancel()
				}
				if n == 2 && mode == "later error" {
					w.WriteHeader(500)
					fmt.Fprint(w, `{"message":"page failed"}`)
				} else if n == 2 && mode == "malformed" {
					fmt.Fprint(w, `{"docfiles":[{"dateadded":"bad date"}]}`)
				} else {
					fmt.Fprint(w, `{"docfiles":[{"docfileid":1}],"next_page_token":"same"}`)
				}
			})
			got, err := client.Documents.List(ctx, 26110045)
			wantCalls := int32(2)
			if mode == "cancel" {
				wantCalls = 1
			}
			if got != nil || err == nil || calls.Load() != wantCalls {
				t.Fatalf("list=%v err=%v calls=%d", got, err, calls.Load())
			}
			if mode == "repeat" && !errors.Is(err, hawkeye.ErrPagination) ||
				mode == "cancel" && !errors.Is(err, context.Canceled) {
				t.Fatal(err)
			}
		})
	}
}

func TestDocumentListIndependentDateBounds(t *testing.T) {
	date := time.Date(2026, 6, 1, 23, 0, 0, 0, time.FixedZone("west", -7*3600))
	for _, bound := range []string{"datefrom", "dateto"} {
		t.Run(bound, func(t *testing.T) {
			client := documentClient(t, false, func(w http.ResponseWriter, r *http.Request) {
				if want := (url.Values{bound: {"2026-06-01"}}); !reflect.DeepEqual(r.URL.Query(), want) {
					t.Errorf("query=%v want=%v", r.URL.Query(), want)
				}
				fmt.Fprint(w, `{"docfiles":[]}`)
			})
			option := hawkeye.WithDocumentDateFrom(date)
			if bound == "dateto" {
				option = hawkeye.WithDocumentDateTo(date)
			}
			got, err := client.Documents.List(context.Background(), 26110045, option)
			if err != nil || len(got) != 0 {
				t.Fatalf("documents=%v err=%v", got, err)
			}
		})
	}
}

func TestDocumentReadsAlreadyCancelled(t *testing.T) {
	var calls atomic.Int32
	client := documentClient(t, false, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		t.Error("cancelled read sent a request")
	})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, categoryErr := client.Documents.Categories(ctx)
	_, listErr := client.Documents.List(ctx, 26110045)
	_, getErr := client.Documents.Get(ctx, 26110045, 1)
	for _, err := range []error{categoryErr, listErr, getErr} {
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	}
	if calls.Load() != 0 {
		t.Fatal(calls.Load())
	}
}
