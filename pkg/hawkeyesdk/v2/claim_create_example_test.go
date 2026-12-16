package hawkeye_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"

	hawkeye "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk/v2"
)

func ExampleClaimsService_Create() {
	// A local server keeps this example runnable without credentials.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"filenumber":26110045,"message":"Created","error":0,"success":true}`)
	}))
	defer server.Close()
	client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL), hawkeye.WithHTTPClient(server.Client()))
	if err != nil {
		panic(err)
	}
	created, err := client.Claims.Create(context.Background(), hawkeye.CreateClaimInput{
		RenterName:     "Test Renter",
		InsCompaniesID: hawkeye.InsuranceCompanySelection{ID: 15},
		DateOfLoss:     time.Date(2026, 8, 12, 0, 0, 0, 0, time.UTC),
		VehMake:        "Test Make",
		VehModel:       "Test Model",
		VehVIN:         "1G1YY26U875100001",
	}, hawkeye.WithUserID(42))
	if err != nil {
		panic(err)
	}
	fmt.Println(created.FileNumber, created.Success)
	// Output: 26110045 true
}
