package hawkeye_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	hawkeye "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk/v2"
)

func ExampleInvoicesService_List() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("next_page_token") == "" {
			fmt.Fprint(w, `{"invoices":[{"invoiceid":10,"openbalance":null}],"next_page_token":"opaque"}`)
			return
		}
		fmt.Fprint(w, `{"invoices":[{"invoiceid":11,"openbalance":0}],"next_page_token":null}`)
	}))
	defer server.Close()
	client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL), hawkeye.WithHTTPClient(server.Client()))
	if err != nil {
		panic(err)
	}
	// One call follows every page. Branch identifiers are CustomerIDs.
	invoices, err := client.Invoices.List(context.Background(),
		hawkeye.WithInvoiceCustomerID(hawkeye.CustomerID(10004)),
		hawkeye.WithInvoiceBranchID(hawkeye.CustomerID(10005)),
		hawkeye.WithPageSize(1))
	if err != nil {
		panic(err)
	}
	for _, invoice := range invoices {
		if invoice.OpenBalance == nil {
			fmt.Println(invoice.ID, "balance unknown")
		} else {
			fmt.Println(invoice.ID, invoice.OpenBalance.Cents(), "cents")
		}
	}
	// Output:
	// 10 balance unknown
	// 11 0 cents
}

func ExampleInvoicesService_Get() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"invoiceid":10,"invoicetotal":12.34,"paidamount":0,"openbalance":12.34,"url":"https://example.test/invoice.pdf"}`)
	}))
	defer server.Close()
	client, err := hawkeye.New("token", hawkeye.WithAdminAccess(true),
		hawkeye.WithBaseURL(server.URL), hawkeye.WithHTTPClient(server.Client()))
	if err != nil {
		panic(err)
	}
	invoice, err := client.Invoices.Get(context.Background(), hawkeye.InvoiceID(10))
	if err != nil {
		panic(err)
	}
	if invoice.InvoiceTotal != nil {
		fmt.Println(invoice.InvoiceTotal.Cents(), "cents")
	}
	if invoice.URL != nil {
		// The SDK returns the link without downloading the PDF.
		fmt.Println(*invoice.URL)
	}
	// Output:
	// 1234 cents
	// https://example.test/invoice.pdf
}
