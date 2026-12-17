package hawkeye_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"

	hawkeye "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk/v2"
)

func ExampleLogTrailsService_Create() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"logtrailid":141653,"success":true}`)
	}))
	defer server.Close()
	client, err := hawkeye.New("token", hawkeye.WithAdminAccess(true),
		hawkeye.WithBaseURL(server.URL), hawkeye.WithHTTPClient(server.Client()))
	if err != nil {
		panic(err)
	}
	result, err := client.LogTrails.Create(context.Background(), hawkeye.CreateLogTrailInput{
		FileNumber: 26110045,
		Activity:   "Reviewed estimate",
	}, hawkeye.WithUserID(42), hawkeye.WithLogTrailHours(0.25), hawkeye.WithLogTrailNotifyAdjuster(true))
	if err != nil {
		panic(err)
	}
	fmt.Println(result.ID, result.Success)
	// Output: 141653 true
}

func ExampleLogTrailsService_List() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"logtrail":[{"logtrailid":141653,"activity":"Reviewed estimate"}],"next_page_token":null}`)
	}))
	defer server.Close()
	client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL), hawkeye.WithHTTPClient(server.Client()))
	if err != nil {
		panic(err)
	}
	entries, err := client.LogTrails.List(context.Background(), 26110045,
		hawkeye.WithLogTrailUser("API User"), hawkeye.WithPageSize(50),
		hawkeye.WithLogTrailDateRange(time.Date(2020, 6, 1, 0, 0, 0, 0, time.UTC), time.Time{}))
	if err != nil {
		panic(err)
	}
	fmt.Println(entries[0].ID, *entries[0].Activity)
	// Output: 141653 Reviewed estimate
}

func ExampleLogTrailsService_Get() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"logtrailid":141653,"activity":"Reviewed estimate"}`)
	}))
	defer server.Close()
	client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL), hawkeye.WithHTTPClient(server.Client()))
	if err != nil {
		panic(err)
	}
	entry, err := client.LogTrails.Get(context.Background(), 26110045, hawkeye.LogTrailID(141653))
	if err != nil {
		panic(err)
	}
	fmt.Println(*entry.Activity)
	// Output: Reviewed estimate
}
