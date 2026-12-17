package hawkeye_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	hawkeye "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk/v2"
)

func ExampleFinancialsService_List() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("next_page_token") == "" {
			fmt.Fprint(w, `{"financials":[{"financialid":31,"amount":48.50,"outbound":true,"indemnitypayment":true}],"next_page_token":"opaque"}`)
			return
		}
		fmt.Fprint(w, `{"financials":[{"financialid":32,"amount":null}],"next_page_token":null}`)
	}))
	defer server.Close()
	client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL), hawkeye.WithHTTPClient(server.Client()))
	if err != nil {
		panic(err)
	}
	number, err := hawkeye.ParseFileNumber("26110045")
	if err != nil {
		panic(err)
	}
	// The same method uses admin routes with WithAdminAccess(true).
	payments, err := client.Financials.List(context.Background(), number, hawkeye.WithPageSize(1))
	if err != nil {
		panic(err)
	}
	for _, payment := range payments {
		if payment.Amount == nil {
			fmt.Println(payment.ID, "no amount")
		} else {
			fmt.Println(payment.ID, payment.Amount.Cents(), "cents; outbound:", payment.Outbound)
		}
	}
	// Output:
	// 31 4850 cents; outbound: true
	// 32 no amount
}
