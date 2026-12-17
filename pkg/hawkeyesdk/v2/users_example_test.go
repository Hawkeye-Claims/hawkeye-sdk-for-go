package hawkeye_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"

	hawkeye "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk/v2"
)

func ExampleUsersService_List() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("next_page_token") == "" {
			fmt.Fprint(w, `{"users":[{"userid":22001,"firstname":"Jane","lastname":"Doe"}],"next_page_token":"opaque"}`)
			return
		}
		fmt.Fprint(w, `{"users":[{"userid":22002,"firstname":"Alex","lastname":"Smith"}],"next_page_token":null}`)
	}))
	defer server.Close()
	client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL), hawkeye.WithHTTPClient(server.Client()))
	if err != nil {
		panic(err)
	}
	users, err := client.Users.List(context.Background(),
		hawkeye.WithUserCustomerID(hawkeye.CustomerID(10004)),
		hawkeye.WithUserBranchID(hawkeye.CustomerID(10005)),
		hawkeye.WithPageSize(1))
	if err != nil {
		panic(err)
	}
	for _, user := range users {
		fmt.Println(user.ID, *user.FirstName, *user.LastName)
	}
	// Output:
	// 22001 Jane Doe
	// 22002 Alex Smith
}

func ExampleUsersService_List_attribution() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/admin/users":
			fmt.Fprint(w, `{"users":[{"userid":22001,"client":"Test Fleet"}],"next_page_token":null}`)
		case "/admin/claims":
			fmt.Println("X-Hawk-User-ID:", r.Header.Get("X-Hawk-User-ID"))
			fmt.Fprint(w, `{"filenumber":26110045}`)
		}
	}))
	defer server.Close()
	client, err := hawkeye.New("token", hawkeye.WithAdminAccess(true),
		hawkeye.WithBaseURL(server.URL), hawkeye.WithHTTPClient(server.Client()))
	if err != nil {
		panic(err)
	}
	users, err := client.Users.List(context.Background(),
		hawkeye.WithUserCustomerID(10004), hawkeye.WithUserBlocked(false))
	if err != nil {
		panic(err)
	}
	if len(users) == 0 {
		return
	}
	fmt.Println(*users[0].Client)
	customerID := hawkeye.CustomerID(10004)
	_, err = client.Claims.Create(context.Background(),
		hawkeye.CreateClaimInput{
			CustomerID:     &customerID,
			RenterName:     "Test Renter",
			InsCompaniesID: hawkeye.InsuranceCompanySelection{ID: 15},
			DateOfLoss:     time.Date(2026, 8, 12, 0, 0, 0, 0, time.UTC),
			VehMake:        "Test Make",
			VehModel:       "Test Model",
			VehVIN:         "1G1YY26U875100001",
		},
		hawkeye.WithUserID(users[0].ID))
	if err != nil {
		panic(err)
	}
	// Output:
	// Test Fleet
	// X-Hawk-User-ID: 22001
}
