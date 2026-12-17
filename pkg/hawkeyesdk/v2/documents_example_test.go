package hawkeye_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"

	hawkeye "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk/v2"
)

func ExampleDocumentsService_Categories() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"documentcategories":[{"id":4,"name":"Police Report"}]}`)
	}))
	defer server.Close()
	client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL))
	if err != nil {
		panic(err)
	}
	categories, err := client.Documents.Categories(context.Background(),
		hawkeye.WithDocumentCategorySearch("police"))
	if err != nil {
		panic(err)
	}
	fmt.Println(categories[0].Name)
	// Output: Police Report
}

func ExampleDocumentsService_List() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("next_page_token") == "" {
			fmt.Fprint(w, `{"docfiles":[{"docfileid":73531,"filename":"report.pdf"}],"next_page_token":"next"}`)
		} else {
			fmt.Fprint(w, `{"docfiles":[{"docfileid":73532,"filename":"photos.pdf"}],"next_page_token":null}`)
		}
	}))
	defer server.Close()
	client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL))
	if err != nil {
		panic(err)
	}
	documents, err := client.Documents.List(context.Background(), 26110045,
		hawkeye.WithDocumentCategory(hawkeye.DocTypePoliceReport),
		hawkeye.WithDocumentDateFrom(time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)),
		hawkeye.WithPageSize(1))
	if err != nil {
		panic(err)
	}
	for _, document := range documents {
		fmt.Println(document.ID, document.Filename)
	}
	// Output:
	// 73531 report.pdf
	// 73532 photos.pdf
}

func ExampleDocumentsService_Get() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"docfileid":73531,"url":"https://files.example.com/report.pdf","amount":4250,"visibleToClient":false}`)
	}))
	defer server.Close()
	// Admin uses the same methods but receives optional admin metadata.
	client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL), hawkeye.WithAdminAccess(true))
	if err != nil {
		panic(err)
	}
	document, err := client.Documents.Get(context.Background(), 26110045, hawkeye.DocumentID(73531))
	if err != nil {
		panic(err)
	}
	fmt.Println(document.URL)
	if document.Amount != nil {
		fmt.Println(int64(*document.Amount), "cents")
	}
	// Output:
	// https://files.example.com/report.pdf
	// 425000 cents
}
