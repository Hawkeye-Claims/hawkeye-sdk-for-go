package hawkeye_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	hawkeye "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk/v2"
)

func ExampleClaimsService_List() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("next_page_token") == "" {
			fmt.Fprint(w, `{"claims":[{"filenumber":26110045,"estimateamount":null}],"next_page_token":"opaque"}`)
			return
		}
		fmt.Fprint(w, `{"claims":[{"filenumber":26110044,"estimateamount":12.34}],"next_page_token":null}`)
	}))
	defer server.Close()
	client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL), hawkeye.WithHTTPClient(server.Client()))
	if err != nil {
		panic(err)
	}
	// One call follows every page. Omit WithPageSize to use the server default.
	claims, err := client.Claims.List(context.Background(),
		hawkeye.WithClaimBranchID(hawkeye.CustomerID(10005)),
		hawkeye.WithClaimInsurerName("Example Insurance"),
		hawkeye.WithClaimInactive(true), hawkeye.WithPageSize(1))
	if err != nil {
		panic(err)
	}
	for _, claim := range claims {
		if claim.EstimateAmount == nil {
			fmt.Println(claim.FileNumber, "no estimate")
		} else {
			fmt.Println(claim.FileNumber, claim.EstimateAmount.Cents(), "cents")
		}
	}
	// Output:
	// 26110045 no estimate
	// 26110044 1234 cents
}
