package hawkeye_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	hawkeye "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk/v2"
)

func ExampleInsuranceCompaniesService_List() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("next_page_token") == "" {
			fmt.Fprint(w, `{"inscompanies":[{"id":1,"name":"Allstate"}],"next_page_token":"next"}`)
			return
		}
		fmt.Fprint(w, `{"inscompanies":[{"id":42,"name":"Progressive"}],"next_page_token":null}`)
	}))
	defer server.Close()
	client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL), hawkeye.WithHTTPClient(server.Client()))
	if err != nil {
		panic(err)
	}
	companies, err := client.InsuranceCompanies.List(context.Background(), hawkeye.WithPageSize(1))
	if err != nil {
		panic(err)
	}
	for _, company := range companies {
		fmt.Println(*company.ID, company.Name)
	}
	// Output:
	// 1 Allstate
	// 42 Progressive
}

func ExampleInsuranceCompaniesService_Search() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"q":"allianz","suggestions":[{"id":10,"name":"Allianz","probability":100}]}`)
	}))
	defer server.Close()
	// The same methods use /admin when admin access is selected at construction.
	client, err := hawkeye.New("token", hawkeye.WithAdminAccess(true),
		hawkeye.WithBaseURL(server.URL), hawkeye.WithHTTPClient(server.Client()))
	if err != nil {
		panic(err)
	}
	suggestions, err := client.InsuranceCompanies.Search(context.Background(), "allianz",
		hawkeye.WithInsuranceCompanySearchLimit(3))
	if err != nil {
		panic(err)
	}
	for _, suggestion := range suggestions {
		fmt.Println(suggestion.ID, suggestion.Name, suggestion.Probability)
	}
	// Output:
	// 10 Allianz 100
}
