package hawkeye_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	hawkeye "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk/v2"
)

func ExampleDocumentsService_Upload() {
	// Replace the local server option with your API environment in production.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"docfileid":73531,"status":"stored","success":true,"visibletoclient":true}`)
	}))
	defer server.Close()
	client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL))
	if err != nil {
		panic(err)
	}
	result, err := client.Documents.Upload(context.Background(), hawkeye.DocumentUpload{
		FileNumber: 26110045,
		Filename:   "rental-note.txt",
		Bytes:      []byte("Synthetic rental note"),
	}, hawkeye.WithDocumentNotes("Supporting record"), hawkeye.WithUserID(42))
	if err != nil {
		panic(err)
	}
	fmt.Println(result.ID, result.Status, result.VisibleToClient)
	// Output: 73531 stored true
}

func ExampleDocumentsService_Upload_admin() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"docfileid":73532,"status":"stored","success":true,"visibletoclient":false}`)
	}))
	defer server.Close()
	client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL), hawkeye.WithAdminAccess(true))
	if err != nil {
		panic(err)
	}
	result, err := client.Documents.Upload(context.Background(), hawkeye.DocumentUpload{
		FileNumber: 26110045,
		Filename:   "estimate.pdf",
		URL:        "https://files.example.com/estimate.pdf",
	}, hawkeye.WithDocumentCategory(hawkeye.DocTypeDemand),
		hawkeye.WithUserID(42),
		hawkeye.WithDocumentReferenceNumber("DEM-001"),
		hawkeye.WithDocumentAmount(hawkeye.Money(425000)))
	if err != nil {
		panic(err)
	}
	fmt.Println(result.ID, result.Status, result.VisibleToClient)
	// Output: 73532 stored false
}
