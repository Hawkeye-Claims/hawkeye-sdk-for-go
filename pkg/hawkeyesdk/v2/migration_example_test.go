package hawkeye_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"

	v1 "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk"
	hawkeye "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk/v2"
)

func ExampleNew_migration() {
	// This local server keeps the example runnable without credentials.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/getclaims/26110045":
			fmt.Fprint(w, `[{"filenumber":26110045}]`)
		case "/api/v2/client/claims":
			if r.URL.Query().Get("next_page_token") == "" {
				fmt.Fprint(w, `{"claims":[{"filenumber":26110045}],"next_page_token":"next"}`)
			} else {
				fmt.Fprint(w, `{"claims":[{"filenumber":26110046}],"next_page_token":null}`)
			}
		case "/api/v2/admin/financials/42":
			fmt.Fprint(w, `{"financialid":42,"amount":12.345,"outbound":true}`)
		default:
			w.WriteHeader(http.StatusForbidden)
			fmt.Fprint(w, `{"message":"Denied","hint":"Check token scope"}`)
		}
	}))
	defer server.Close()

	legacy := v1.NewHawkeyeClient("token")
	legacy.BaseUrl, legacy.HTTPClient = server.URL+"/api", server.Client()
	customer, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL+"/api/v2"),
		hawkeye.WithHTTPClient(server.Client()))
	if err != nil {
		panic(err)
	}
	admin, err := hawkeye.New("admin-token", hawkeye.WithAdminAccess(true),
		hawkeye.WithBaseURL(server.URL+"/api/v2"), hawkeye.WithHTTPClient(server.Client()))
	if err != nil {
		panic(err)
	}
	number, err := hawkeye.ParseFileNumber("26110045")
	if err != nil {
		panic(err)
	}
	ctx := context.Background()
	oldClaim, err := legacy.Claims.GetSingleClaim(ctx, int(number.Int64()))
	if err != nil {
		panic(err)
	}
	fmt.Println("v1:", oldClaim.Filenumber)
	claims, err := customer.Claims.List(ctx, hawkeye.WithPageSize(1))
	if err != nil {
		panic(err)
	}
	fmt.Println("all pages:", len(claims))
	payment, err := admin.Financials.Get(ctx, 42)
	if err != nil {
		panic(err)
	}
	if payment.Amount != nil {
		total, err := payment.Amount.Add(hawkeye.Money(1))
		if err != nil {
			panic(err)
		}
		fmt.Println("cents:", total.Cents())
	}
	_, err = customer.Claims.Get(ctx, number)
	var api *hawkeye.APIError
	if errors.Is(err, hawkeye.ErrForbidden) && errors.As(err, &api) {
		fmt.Println(api.StatusCode, api.Hint)
	}
	// Output:
	// v1: 26110045
	// all pages: 2
	// cents: 1236
	// 403 Check token scope
}
