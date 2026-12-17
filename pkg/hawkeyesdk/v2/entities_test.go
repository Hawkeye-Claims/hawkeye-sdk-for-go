package hawkeye_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	hawkeye "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk/v2"
)

func entityClient(t *testing.T, admin bool, handler http.HandlerFunc) *hawkeye.Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL),
		hawkeye.WithHTTPClient(server.Client()), hawkeye.WithAdminAccess(admin))
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestEntitiesCreateRoutesAndAttribution(t *testing.T) {
	for _, admin := range []bool{false, true} {
		t.Run(fmt.Sprintf("admin=%t", admin), func(t *testing.T) {
			prefix := "/client"
			if admin {
				prefix = "/admin"
			}
			value := func(s string) *string { return &s }
			input := hawkeye.EntityCreate{
				FileNumber: 26110045, Name: "Synthetic Shop", Category: "body shop",
				Payee: value("Synthetic Payee"), TaxID: value("12-3456789"),
				Address: value("123 Test Street"), City: value("Test City"), State: value("FL"),
				ZIP: value("01234"), Phone: value("555-0100"), Email: value("shop@example.test"),
				ContactName: value("Synthetic Contact"),
			}
			calls := 0
			client := entityClient(t, admin, func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.Method != http.MethodPost || r.URL.Path != prefix+"/entities" ||
					r.Header.Get("Authorization") != "Bearer token" ||
					r.Header.Get("Accept") != "application/json" ||
					r.Header.Get("Content-Type") != "application/json" {
					t.Errorf("unexpected request: %s %s %v", r.Method, r.URL, r.Header)
				}
				wantUser := ""
				if calls == 1 {
					wantUser = "42"
				}
				if r.Header.Get("X-Hawk-User-ID") != wantUser {
					t.Errorf("attribution = %q, want %q", r.Header.Get("X-Hawk-User-ID"), wantUser)
				}
				if calls == 2 && len(r.Header.Values("X-Hawk-User-ID")) != 0 {
					t.Error("unattributed create must omit X-Hawk-User-ID entirely")
				}
				var body map[string]any
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
				}
				want := map[string]any{
					"filenumber": float64(26110045), "name": "Synthetic Shop", "category": "body shop",
					"payee": "Synthetic Payee", "taxid": "12-3456789", "address": "123 Test Street",
					"city": "Test City", "state": "FL", "zip": "01234", "phone": "555-0100",
					"email": "shop@example.test", "contactname": "Synthetic Contact",
				}
				if !reflect.DeepEqual(body, want) {
					t.Errorf("body = %#v, want %#v", body, want)
				}
				w.WriteHeader(http.StatusCreated)
				fmt.Fprint(w, `{"entityid":112,"filenumber":26110045,"name":"Synthetic Shop","category":"body shop","contactname":"Synthetic Contact","message":"Entity created successfully","error":0,"success":true}`)
			})
			for _, options := range [][]hawkeye.WriteOption{{hawkeye.WithUserID(42)}, nil} {
				got, err := client.Entities.Create(context.Background(), input, options...)
				if err != nil {
					t.Fatal(err)
				}
				if got.ID != 112 || got.FileNumber != input.FileNumber || got.Name != input.Name ||
					got.Category != input.Category || got.ContactName == nil || *got.ContactName != *input.ContactName ||
					got.Message != "Entity created successfully" || got.Error != 0 || !got.Success {
					t.Fatalf("acknowledgment = %+v", got)
				}
			}
			if calls != 2 {
				t.Fatalf("calls = %d, want 2", calls)
			}
		})
	}
}

func TestEntitiesMinimalCreate(t *testing.T) {
	client := entityClient(t, false, func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		if len(body) != 3 || body["filenumber"] != float64(26110045) ||
			body["name"] != "Synthetic Party" || body["category"] != "Renter" {
			t.Errorf("unexpected minimal body: %#v", body)
		}
		fmt.Fprint(w, `{"entityid":1,"contactname":null,"success":true}`)
	})
	got, err := client.Entities.Create(context.Background(), hawkeye.EntityCreate{
		FileNumber: 26110045, Name: "Synthetic Party", Category: "Renter",
	})
	if err != nil || got.ContactName != nil || !got.Success {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestEntitiesGetRoutesAndOptionalFields(t *testing.T) {
	for _, admin := range []bool{false, true} {
		for _, linked := range []bool{false, true} {
			t.Run(fmt.Sprintf("admin=%t/linked=%t", admin, linked), func(t *testing.T) {
				prefix := "/client"
				if admin {
					prefix = "/admin"
				}
				client := entityClient(t, admin, func(w http.ResponseWriter, r *http.Request) {
					if r.Method != http.MethodGet || r.URL.Path != prefix+"/entities/109" ||
						r.Header.Get("Authorization") != "Bearer token" {
						t.Errorf("unexpected request: %s %s", r.Method, r.URL)
					}
					extra := ""
					if linked {
						extra += `,"filenumber":26110045,"category":"Renter","contactname":""`
					}
					if admin {
						extra += `,"address":"123 Test Street","city":"Test City","state":"FL","zip":"01234","phone":"555-0100","email":"party@example.test","payee":"Synthetic Payee","taxid":"12-3456789"`
					}
					fmt.Fprintf(w, `{"entityid":109,"name":"Synthetic Party"%s}`, extra)
				})
				got, err := client.Entities.Get(context.Background(), hawkeye.EntityID(109))
				if err != nil {
					t.Fatal(err)
				}
				if got.ID != 109 || got.Name != "Synthetic Party" ||
					(got.FileNumber != nil) != linked || (got.Category != nil) != linked ||
					(got.ContactName != nil) != linked {
					t.Fatalf("optional claim fields = %+v", got)
				}
				if linked && (*got.FileNumber != 26110045 || *got.Category != "Renter" || *got.ContactName != "") {
					t.Fatalf("claim fields = %+v", got)
				}
				contacts := []*string{got.Address, got.City, got.State, got.ZIP, got.Phone, got.Email, got.Payee, got.TaxID}
				want := []string{"123 Test Street", "Test City", "FL", "01234", "555-0100", "party@example.test", "Synthetic Payee", "12-3456789"}
				for i, field := range contacts {
					if admin && (field == nil || *field != want[i]) || !admin && field != nil {
						t.Errorf("contact field %d = %v", i, field)
					}
				}
			})
		}
	}
}

func TestEntitiesListRoutesAndPagination(t *testing.T) {
	for _, tc := range []struct {
		name   string
		admin  bool
		linked bool
	}{
		{"customer linked", false, true},
		{"admin linked", true, true},
		{"admin master", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			prefix := "/client"
			if tc.admin {
				prefix = "/admin"
			}
			client := entityClient(t, tc.admin, func(w http.ResponseWriter, r *http.Request) {
				calls++
				q := r.URL.Query()
				if r.Method != http.MethodGet || r.URL.Path != prefix+"/entities" ||
					q.Get("category") != "Body Shop" || q.Get("page_size") != "1" ||
					r.Header.Get("Authorization") != "Bearer token" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL)
				}
				if tc.linked && q.Get("filenumber") != "26110045" || !tc.linked && q.Has("filenumber") {
					t.Errorf("file number filter = %v", q)
				}
				if tc.admin && q.Get("q") != "Synthetic & Sons" || !tc.admin && q.Has("q") {
					t.Errorf("name filter = %v", q)
				}
				wantToken := ""
				next := `"opaque+/= &?"`
				if calls == 2 {
					wantToken = "opaque+/= &?"
					next = "null"
				}
				if q.Get("next_page_token") != wantToken {
					t.Errorf("token = %q, want %q", q.Get("next_page_token"), wantToken)
				}
				extra := ""
				if tc.linked {
					extra = `,"filenumber":26110045,"category":"Body Shop","contactname":null`
				}
				if tc.admin {
					extra += `,"email":"shop@example.test","phone":null`
				}
				fmt.Fprintf(w, `{"entities":[{"entityid":%d,"name":"Synthetic Shop"%s}],"next_page_token":%s}`, calls, extra, next)
			})
			opts := []hawkeye.EntityListOption{hawkeye.WithEntityCategory("Body Shop"), hawkeye.WithPageSize(1)}
			if tc.linked {
				opts = append(opts, hawkeye.WithEntityFileNumber(26110045))
			}
			if tc.admin {
				opts = append(opts, hawkeye.WithEntityName("Synthetic & Sons"))
			}
			got, err := client.Entities.List(context.Background(), opts...)
			if err != nil || len(got) != 2 || calls != 2 {
				t.Fatalf("got %+v, %v; calls %d", got, err, calls)
			}
			for i, entity := range got {
				if entity.ID != hawkeye.EntityID(i+1) || (entity.FileNumber != nil) != tc.linked ||
					(entity.Category != nil) != tc.linked || entity.ContactName != nil || entity.Phone != nil ||
					(entity.Email != nil) != tc.admin {
					t.Fatalf("entity = %+v", entity)
				}
			}
		})
	}
}

func TestEntitiesClaimsPagination(t *testing.T) {
	calls := 0
	client := entityClient(t, true, func(w http.ResponseWriter, r *http.Request) {
		calls++
		q := r.URL.Query()
		if r.Method != http.MethodGet || r.URL.Path != "/admin/entities/109/claims" ||
			q.Get("category") != "Renter" || q.Get("page_size") != "1" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
		}
		if calls == 1 {
			if q.Has("next_page_token") {
				t.Error("unexpected initial token")
			}
			fmt.Fprint(w, `{"entityid":109,"claims":[{"filenumber":26110045,"category":"Renter","contactname":null}],"next_page_token":"next+/= &?"}`)
		} else {
			if q.Get("next_page_token") != "next+/= &?" {
				t.Errorf("lost opaque token: %v", q)
			}
			fmt.Fprint(w, `{"entityid":109,"claims":[{"filenumber":26110046,"category":"Renter","contactname":"Synthetic Contact"}],"next_page_token":null}`)
		}
	})
	got, err := client.Entities.Claims(context.Background(), 109, hawkeye.WithEntityCategory("Renter"), hawkeye.WithPageSize(1))
	if err != nil || len(got) != 2 || calls != 2 {
		t.Fatalf("got %+v, %v; calls %d", got, err, calls)
	}
	if got[0].FileNumber != 26110045 || got[0].Category == nil || *got[0].Category != "Renter" ||
		got[0].ContactName != nil || got[1].FileNumber != 26110046 ||
		got[1].Category == nil || *got[1].Category != "Renter" ||
		got[1].ContactName == nil || *got[1].ContactName != "Synthetic Contact" {
		t.Fatalf("claim links = %+v", got)
	}
}

func TestEntitiesRejectInvalidInputBeforeHTTP(t *testing.T) {
	for _, admin := range []bool{false, true} {
		t.Run(fmt.Sprintf("admin=%t", admin), func(t *testing.T) {
			client := entityClient(t, admin, func(w http.ResponseWriter, r *http.Request) {
				t.Errorf("invalid input sent HTTP: %s %s", r.Method, r.URL)
			})
			ctx := context.Background()
			check := func(err error) {
				t.Helper()
				if !errors.Is(err, hawkeye.ErrInvalidInput) {
					t.Errorf("want ErrInvalidInput, got %v", err)
				}
			}
			for _, id := range []hawkeye.EntityID{0, -1} {
				_, err := client.Entities.Get(ctx, id)
				check(err)
				_, err = client.Entities.Claims(ctx, id)
				check(err)
			}
			valid := hawkeye.EntityCreate{FileNumber: 26110045, Name: "Synthetic Party", Category: "Renter"}
			for _, input := range []hawkeye.EntityCreate{
				{}, {FileNumber: 123, Name: valid.Name, Category: valid.Category},
				{FileNumber: valid.FileNumber, Name: " ", Category: valid.Category},
				{FileNumber: valid.FileNumber, Name: valid.Name, Category: "\t"},
			} {
				_, err := client.Entities.Create(ctx, input)
				check(err)
			}
			for _, opt := range []hawkeye.WriteOption{nil, hawkeye.WithUserID(0), hawkeye.WithUserID(-1)} {
				_, err := client.Entities.Create(ctx, valid, opt)
				check(err)
			}
			for _, opt := range []hawkeye.EntityListOption{
				nil, hawkeye.WithEntityFileNumber(0), hawkeye.WithEntityFileNumber(-1),
				hawkeye.WithEntityFileNumber(123), hawkeye.WithEntityCategory(" "),
				hawkeye.WithEntityName(""), hawkeye.WithPageSize(0), hawkeye.WithPageSize(51),
			} {
				_, err := client.Entities.List(ctx, hawkeye.WithEntityFileNumber(26110045), opt)
				check(err)
			}
			for _, opt := range []hawkeye.EntityClaimsOption{
				nil, hawkeye.WithEntityCategory(" "), hawkeye.WithPageSize(0), hawkeye.WithPageSize(51),
			} {
				_, err := client.Entities.Claims(ctx, 109, opt)
				check(err)
			}
			if !admin {
				_, err := client.Entities.List(ctx)
				check(err)
				_, err = client.Entities.List(ctx, hawkeye.WithEntityFileNumber(26110045), hawkeye.WithEntityName("Party"))
				check(err)
				_, err = client.Entities.Claims(ctx, 109)
				check(err)
			}
		})
	}
}

func TestEntitiesErrorsWithoutFallback(t *testing.T) {
	for _, admin := range []bool{false, true} {
		for _, status := range []int{http.StatusNotFound, http.StatusForbidden} {
			t.Run(fmt.Sprintf("admin=%t/status=%d", admin, status), func(t *testing.T) {
				calls := 0
				prefix := "/client"
				if admin {
					prefix = "/admin"
				}
				client := entityClient(t, admin, func(w http.ResponseWriter, r *http.Request) {
					calls++
					if r.URL.Path != prefix+"/entities" && r.URL.Path != prefix+"/entities/109" &&
						r.URL.Path != prefix+"/entities/109/claims" {
						t.Errorf("unexpected route: %s", r.URL)
					}
					w.WriteHeader(status)
					fmt.Fprint(w, `{"error":1,"message":"Entity missing or inaccessible","hint":"Check scope"}`)
				})
				ctx := context.Background()
				operations := []func() error{
					func() error {
						got, err := client.Entities.Create(ctx, hawkeye.EntityCreate{FileNumber: 26110045, Name: "Party", Category: "Renter"})
						if got != nil {
							t.Error("create returned data on failure")
						}
						return err
					},
					func() error {
						got, err := client.Entities.Get(ctx, 109)
						if got != nil {
							t.Error("get returned data on failure")
						}
						return err
					},
					func() error {
						got, err := client.Entities.List(ctx, hawkeye.WithEntityFileNumber(26110045))
						if got != nil {
							t.Error("list returned data on failure")
						}
						return err
					},
				}
				if admin {
					operations = append(operations, func() error {
						got, err := client.Entities.Claims(ctx, 109)
						if got != nil {
							t.Error("claims returned data on failure")
						}
						return err
					})
				}
				target := hawkeye.ErrNotFound
				if status == http.StatusForbidden {
					target = hawkeye.ErrForbidden
				}
				for _, operation := range operations {
					err := operation()
					var apiErr *hawkeye.APIError
					if !errors.Is(err, target) || !errors.As(err, &apiErr) ||
						apiErr.StatusCode != status || apiErr.Message != "Entity missing or inaccessible" || apiErr.Hint != "Check scope" {
						t.Errorf("lost API error: %v", err)
					}
				}
				if calls != len(operations) {
					t.Errorf("calls = %d, want %d", calls, len(operations))
				}
			})
		}
	}
}

func TestEntityListsCompletionAndFailures(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		for _, mode := range []string{"empty", "repeat", "later error", "malformed", "cancel"} {
			t.Run(fmt.Sprintf("reverse=%t/%s", reverse, mode), func(t *testing.T) {
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				calls := 0
				key := "entities"
				row := `{"entityid":109}`
				if reverse {
					key, row = "claims", `{"filenumber":26110045}`
				}
				client := entityClient(t, true, func(w http.ResponseWriter, r *http.Request) {
					calls++
					switch {
					case mode == "empty":
						fmt.Fprintf(w, `{"%s":[],"next_page_token":null}`, key)
					case calls == 1:
						fmt.Fprintf(w, `{"%s":[%s],"next_page_token":"again"}`, key, row)
						if mode == "cancel" {
							cancel()
						}
					case mode == "later error":
						w.WriteHeader(http.StatusForbidden)
						fmt.Fprint(w, `{"error":1,"message":"Denied"}`)
					case mode == "malformed":
						fmt.Fprint(w, `not JSON`)
					default:
						fmt.Fprintf(w, `{"%s":[%s],"next_page_token":"again"}`, key, row)
					}
				})
				var err error
				nilResult, emptyResult := false, false
				if reverse {
					var got []hawkeye.EntityClaim
					got, err = client.Entities.Claims(ctx, 109)
					nilResult, emptyResult = got == nil, len(got) == 0
				} else {
					var got []hawkeye.Entity
					got, err = client.Entities.List(ctx)
					nilResult, emptyResult = got == nil, len(got) == 0
				}
				if mode == "empty" {
					if err != nil || nilResult || !emptyResult || calls != 1 {
						t.Fatalf("empty result: nil=%t empty=%t err=%v calls=%d", nilResult, emptyResult, err, calls)
					}
					return
				}
				if err == nil || !nilResult {
					t.Fatalf("partial result escaped: nil=%t err=%v", nilResult, err)
				}
				target := map[string]error{"repeat": hawkeye.ErrPagination, "later error": hawkeye.ErrForbidden, "cancel": context.Canceled}[mode]
				if target != nil && !errors.Is(err, target) {
					t.Errorf("error = %v, want %v", err, target)
				}
				wantCalls := 2
				if mode == "cancel" {
					wantCalls = 1
				}
				if calls != wantCalls {
					t.Errorf("calls = %d, want %d", calls, wantCalls)
				}
			})
		}
	}
}
