package hawkeye_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	hawkeye "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk/v2"
)

func TestLogTrailsCreate(t *testing.T) {
	for _, admin := range []bool{false, true} {
		t.Run(fmt.Sprint("admin=", admin), func(t *testing.T) {
			prefix := "/client"
			if admin {
				prefix = "/admin"
			}
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if r.Method != http.MethodPost || r.URL.Path != prefix+"/logtrail" {
					t.Errorf("request = %s %s", r.Method, r.URL)
				}
				if r.Header.Get("Authorization") != "Bearer token" || r.Header.Get("Content-Type") != "application/json" {
					t.Errorf("headers = %v", r.Header)
				}
				wantID := ""
				if calls == 1 {
					wantID = "42"
				}
				if got := r.Header.Get("X-Hawk-User-ID"); got != wantID {
					t.Errorf("request %d user ID = %q, want %q", calls, got, wantID)
				}
				var body map[string]any
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
				}
				want := map[string]any{"filenumber": float64(26110045), "activity": "Review estimate"}
				if calls == 1 {
					want["date"] = "2020-06-12"
					if admin {
						want["loggedtime"] = 0.25
						want["notify_adjuster"] = true
					}
				}
				if calls == 3 {
					want["loggedtime"] = float64(0)
					want["notify_adjuster"] = false
				}
				if !reflect.DeepEqual(body, want) {
					t.Errorf("body = %#v, want %#v", body, want)
				}
				w.WriteHeader(http.StatusCreated)
				fmt.Fprint(w, `{"logtrailid":141653,"message":"Log entry created successfully","error":0,"success":true}`)
			}))
			defer server.Close()
			client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL), hawkeye.WithHTTPClient(server.Client()), hawkeye.WithAdminAccess(admin))
			if err != nil {
				t.Fatal(err)
			}
			input := hawkeye.CreateLogTrailInput{FileNumber: 26110045, Activity: "Review estimate", Date: time.Date(2020, 6, 12, 23, 30, 0, 0, time.FixedZone("west", -7*3600))}
			options := []hawkeye.LogTrailCreateOption{hawkeye.WithUserID(42)}
			if admin {
				options = append(options, hawkeye.WithLogTrailHours(0.25), hawkeye.WithLogTrailNotifyAdjuster(true))
			}
			result, err := client.LogTrails.Create(context.Background(), input, options...)
			if err != nil {
				t.Fatal(err)
			}
			if result.ID != 141653 || !result.Success || result.Error != 0 || result.Message != "Log entry created successfully" {
				t.Fatalf("result = %+v", result)
			}
			// Reuse the same client without attribution or optional fields.
			input.Date = time.Time{}
			if _, err := client.LogTrails.Create(context.Background(), input); err != nil {
				t.Fatal(err)
			}
			if admin {
				if _, err := client.LogTrails.Create(context.Background(), input, hawkeye.WithLogTrailHours(0), hawkeye.WithLogTrailNotifyAdjuster(false)); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

func TestLogTrailsGetAndList(t *testing.T) {
	for _, admin := range []bool{false, true} {
		t.Run(fmt.Sprint("admin=", admin), func(t *testing.T) {
			prefix := "/client"
			if admin {
				prefix = "/admin"
			}
			entry := `{"logtrailid":141653,"date":"2020-06-12","activity":"Reviewed","user":"API User"}`
			if admin {
				entry = `{"logtrailid":141653,"date":"2020-06-12","activity":"Reviewed","user":"API User","dateadded":"2020-06-13T14:32:10.512304","email":"api@example.com","loggedtime":0}`
			}
			pages := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.Header.Get("Authorization") != "Bearer token" || r.Header.Get("X-Hawk-User-ID") != "" {
					t.Errorf("request = %s %s, headers %v", r.Method, r.URL, r.Header)
				}
				switch r.URL.Path {
				case prefix + "/logtrail/26110045/141653":
					fmt.Fprint(w, entry)
				case prefix + "/logtrail/26110045":
					pages++
					q := r.URL.Query()
					if q.Get("user") != "API User" || q.Get("datefrom") != "2020-06-12" || q.Get("dateto") != "2020-06-14" || q.Get("page_size") != "1" {
						t.Errorf("filters = %v", q)
					}
					if pages == 1 {
						if q.Has("next_page_token") {
							t.Error("unexpected first-page cursor")
						}
						fmt.Fprintf(w, `{"logtrail":[%s],"next_page_token":"opaque +/&="}`, entry)
					} else {
						if q.Get("next_page_token") != "opaque +/&=" {
							t.Errorf("cursor = %q", q.Get("next_page_token"))
						}
						fmt.Fprint(w, `{"logtrail":[{"logtrailid":141654,"date":null,"activity":null,"user":null,"dateadded":"2020-06-14T10:00:00-04:00","email":null,"loggedtime":null}],"next_page_token":null}`)
					}
				default:
					t.Errorf("path = %s", r.URL.Path)
					w.WriteHeader(404)
				}
			}))
			defer server.Close()
			client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL), hawkeye.WithHTTPClient(server.Client()), hawkeye.WithAdminAccess(admin))
			if err != nil {
				t.Fatal(err)
			}
			got, err := client.LogTrails.Get(context.Background(), 26110045, 141653)
			if err != nil {
				t.Fatal(err)
			}
			if got.ID != 141653 || got.Date == nil || got.Date.Format(time.RFC3339) != "2020-06-12T00:00:00Z" ||
				got.Activity == nil || *got.Activity != "Reviewed" || got.User == nil || *got.User != "API User" {
				t.Fatalf("entry = %+v", got)
			}
			if admin {
				if got.DateAdded == nil || got.DateAdded.Format(time.RFC3339Nano) != "2020-06-13T14:32:10.512304Z" ||
					got.Email == nil || *got.Email != "api@example.com" || got.LoggedTime == nil || *got.LoggedTime != 0 {
					t.Fatalf("admin fields = %+v", got)
				}
			} else if got.DateAdded != nil || got.Email != nil || got.LoggedTime != nil {
				t.Fatalf("customer fields = %+v", got)
			}
			list, err := client.LogTrails.List(context.Background(), 26110045,
				hawkeye.WithLogTrailUser("API User"), hawkeye.WithPageSize(1),
				hawkeye.WithLogTrailDateRange(time.Date(2020, 6, 12, 0, 0, 0, 0, time.UTC), time.Date(2020, 6, 14, 0, 0, 0, 0, time.UTC)))
			if err != nil {
				t.Fatal(err)
			}
			if len(list) != 2 || !reflect.DeepEqual(list[0], *got) || list[1].ID != 141654 {
				t.Fatalf("list = %+v", list)
			}
			last := list[1]
			if last.Date != nil || last.Activity != nil || last.User != nil || last.Email != nil || last.LoggedTime != nil ||
				last.DateAdded == nil || last.DateAdded.Format(time.RFC3339) != "2020-06-14T10:00:00-04:00" {
				t.Fatalf("nullable/offset fields = %+v", last)
			}
		})
	}
}

func TestLogTrailPageLimit(t *testing.T) {
	for _, limit := range []int{1, 2} {
		t.Run(fmt.Sprint(limit), func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				if calls > limit || r.URL.Query().Get("page_size") != "1" {
					t.Errorf("unexpected request %d: %s", calls, r.URL)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				fmt.Fprintf(w, `{"logtrail":[{"logtrailid":%d}],"next_page_token":"page%d"}`, calls, calls+1)
			}))
			defer server.Close()
			client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL), hawkeye.WithAdminAccess(true))
			if err != nil {
				t.Fatal(err)
			}
			entries, err := client.LogTrails.List(context.Background(), 26110045,
				hawkeye.WithPageSize(1), hawkeye.WithLogTrailPageLimit(limit))
			if err != nil || len(entries) != limit || calls != limit {
				t.Fatalf("calls = %d, entries = %d, error = %v", calls, len(entries), err)
			}
		})
	}
}

func TestLogTrailsInvalidInputIsLocal(t *testing.T) {
	for _, admin := range []bool{false, true} {
		t.Run(fmt.Sprint("admin=", admin), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				t.Errorf("invalid input sent request %s %s", r.Method, r.URL)
				w.WriteHeader(500)
			}))
			defer server.Close()
			client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL), hawkeye.WithHTTPClient(server.Client()), hawkeye.WithAdminAccess(admin))
			if err != nil {
				t.Fatal(err)
			}
			ctx := context.Background()
			input := hawkeye.CreateLogTrailInput{FileNumber: 26110045, Activity: "Review"}
			check := func(err error) {
				t.Helper()
				if !errors.Is(err, hawkeye.ErrInvalidInput) {
					t.Errorf("error = %v, want ErrInvalidInput", err)
				}
			}
			for _, id := range []hawkeye.UserID{0, -1} {
				_, err := client.LogTrails.Create(ctx, input, hawkeye.WithUserID(id))
				check(err)
			}
			var nilWrite hawkeye.WriteOption
			for _, option := range []hawkeye.LogTrailCreateOption{nil, nilWrite, hawkeye.WithLogTrailHours(-1), hawkeye.WithLogTrailHours(math.NaN()), hawkeye.WithLogTrailHours(math.Inf(1))} {
				_, err := client.LogTrails.Create(ctx, input, option)
				check(err)
			}
			if !admin {
				for _, option := range []hawkeye.LogTrailCreateOption{hawkeye.WithLogTrailHours(0), hawkeye.WithLogTrailNotifyAdjuster(false), hawkeye.WithLogTrailNotifyAdjuster(true)} {
					_, err := client.LogTrails.Create(ctx, input, option)
					check(err)
				}
			}
			for _, bad := range []hawkeye.CreateLogTrailInput{
				{Activity: "Review"}, {FileNumber: 26110045, Activity: " \n"},
				{FileNumber: 26110045, Activity: "Review", Date: time.Now().AddDate(0, 0, 2)},
				{FileNumber: 26110045, Activity: "Review", Date: time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)},
			} {
				_, err := client.LogTrails.Create(ctx, bad)
				check(err)
			}
			for _, id := range []hawkeye.LogTrailID{0, -1} {
				_, err := client.LogTrails.Get(ctx, 26110045, id)
				check(err)
			}
			_, err = client.LogTrails.Get(ctx, 0, 1)
			check(err)
			_, err = client.LogTrails.List(ctx, 0)
			check(err)
			from := time.Date(2020, 1, 2, 0, 0, 0, 0, time.UTC)
			for _, option := range []hawkeye.LogTrailListOption{
				nil, hawkeye.WithPageSize(0), hawkeye.WithPageSize(51), hawkeye.WithLogTrailUser(" "),
				hawkeye.WithLogTrailPageLimit(0), hawkeye.WithLogTrailPageLimit(-1),
				hawkeye.WithLogTrailDateRange(time.Time{}, time.Time{}),
				hawkeye.WithLogTrailDateRange(from, from.AddDate(0, 0, -1)),
				hawkeye.WithLogTrailDateRange(time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC), time.Time{}),
			} {
				_, err := client.LogTrails.List(ctx, 26110045, option)
				check(err)
			}
		})
	}
}

func TestLogTrailsPaginationFailures(t *testing.T) {
	for _, mode := range []string{"empty", "repeat", "failure", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls++
				switch {
				case mode == "empty":
					fmt.Fprint(w, `{"logtrail":[],"next_page_token":null}`)
				case mode == "failure" && calls == 2:
					w.WriteHeader(http.StatusForbidden)
					fmt.Fprint(w, `{"error":1,"message":"Denied","hint":"Check access"}`)
				default:
					fmt.Fprint(w, `{"logtrail":[{"logtrailid":1}],"next_page_token":"repeat"}`)
					if mode == "cancel" {
						cancel()
					}
				}
			}))
			defer server.Close()
			client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL), hawkeye.WithHTTPClient(server.Client()))
			if err != nil {
				t.Fatal(err)
			}
			list, err := client.LogTrails.List(ctx, 26110045)
			switch mode {
			case "empty":
				if err != nil || list == nil || len(list) != 0 || calls != 1 {
					t.Fatalf("list=%v err=%v calls=%d", list, err, calls)
				}
				return
			case "repeat":
				if !errors.Is(err, hawkeye.ErrPagination) || calls != 2 {
					t.Fatalf("err=%v calls=%d", err, calls)
				}
			case "failure":
				var apiErr *hawkeye.APIError
				if !errors.Is(err, hawkeye.ErrForbidden) || !errors.As(err, &apiErr) || apiErr.Message != "Denied" || calls != 2 {
					t.Fatalf("err=%v calls=%d", err, calls)
				}
			case "cancel":
				if !errors.Is(err, context.Canceled) || calls != 1 {
					t.Fatalf("err=%v calls=%d", err, calls)
				}
			}
			if list != nil {
				t.Fatalf("partial list returned: %v", list)
			}
		})
	}
}

func TestLogTrailsOperationErrors(t *testing.T) {
	for _, admin := range []bool{false, true} {
		for _, operation := range []string{"create", "get", "list"} {
			t.Run(fmt.Sprintf("admin=%t/%s", admin, operation), func(t *testing.T) {
				calls := 0
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					calls++
					prefix := "/client/logtrail"
					if admin {
						prefix = "/admin/logtrail"
					}
					wantPath := prefix
					wantMethod := http.MethodPost
					if operation != "create" {
						wantPath += "/26110045"
						wantMethod = http.MethodGet
					}
					if operation == "get" {
						wantPath += "/141653"
					}
					if r.URL.Path != wantPath || r.Method != wantMethod {
						t.Errorf("request = %s %s", r.Method, r.URL)
					}
					w.WriteHeader(http.StatusNotFound)
					fmt.Fprint(w, `{"error":1,"message":"log entry not found"}`)
				}))
				defer server.Close()
				client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL), hawkeye.WithHTTPClient(server.Client()), hawkeye.WithAdminAccess(admin))
				if err != nil {
					t.Fatal(err)
				}
				switch operation {
				case "create":
					result, createErr := client.LogTrails.Create(context.Background(), hawkeye.CreateLogTrailInput{FileNumber: 26110045, Activity: "Review"})
					err = createErr
					if result != nil {
						t.Fatalf("result = %+v", result)
					}
				case "get":
					result, getErr := client.LogTrails.Get(context.Background(), 26110045, 141653)
					err = getErr
					if result != nil {
						t.Fatalf("result = %+v", result)
					}
				case "list":
					result, listErr := client.LogTrails.List(context.Background(), 26110045)
					err = listErr
					if result != nil {
						t.Fatalf("result = %+v", result)
					}
				}
				var apiErr *hawkeye.APIError
				if !errors.Is(err, hawkeye.ErrNotFound) || !errors.As(err, &apiErr) ||
					apiErr.StatusCode != 404 || apiErr.Message != "log entry not found" || calls != 1 {
					t.Fatalf("err = %v, calls = %d", err, calls)
				}
			})
		}
	}
}

func TestLogTrailsDecodeFailure(t *testing.T) {
	for _, field := range []string{"date", "dateadded"} {
		t.Run(field, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprintf(w, `{"logtrail":[{"logtrailid":1,"%s":"not-a-date"}],"next_page_token":null}`, field)
			}))
			defer server.Close()
			client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL), hawkeye.WithHTTPClient(server.Client()))
			if err != nil {
				t.Fatal(err)
			}
			list, err := client.LogTrails.List(context.Background(), 26110045)
			if err == nil || list != nil {
				t.Fatalf("list = %v, err = %v", list, err)
			}
		})
	}
}
