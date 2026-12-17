package hawkeye_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	hawkeye "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk/v2"
)

func ExampleEntitiesService_Create() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{"entityid":112,"filenumber":26110045,"name":"Synthetic Shop","category":"body shop","success":true}`)
	}))
	defer server.Close()
	client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL), hawkeye.WithHTTPClient(server.Client()))
	if err != nil {
		panic(err)
	}
	created, err := client.Entities.Create(context.Background(), hawkeye.EntityCreate{
		FileNumber: 26110045,
		Name:       "Synthetic Shop",
		Category:   "body shop",
	}, hawkeye.WithUserID(42))
	if err != nil {
		panic(err)
	}
	fmt.Println(created.ID, created.FileNumber, created.Success)
	// Output: 112 26110045 true
}

func ExampleEntitiesService_List() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("next_page_token") == "" {
			fmt.Fprint(w, `{"entities":[{"entityid":109,"name":"Synthetic Party","filenumber":26110045,"category":"Renter"}],"next_page_token":"page-two"}`)
		} else {
			fmt.Fprint(w, `{"entities":[{"entityid":112,"name":"Another Party","filenumber":26110045,"category":"Renter"}],"next_page_token":null}`)
		}
	}))
	defer server.Close()
	client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL), hawkeye.WithHTTPClient(server.Client()))
	if err != nil {
		panic(err)
	}
	entities, err := client.Entities.List(context.Background(),
		hawkeye.WithEntityFileNumber(26110045), hawkeye.WithEntityCategory("Renter"), hawkeye.WithPageSize(1))
	if err != nil {
		panic(err)
	}
	for _, entity := range entities {
		fmt.Println(entity.ID, entity.Name)
	}
	// Output:
	// 109 Synthetic Party
	// 112 Another Party
}

func ExampleEntitiesService_Get() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"entityid":109,"name":"Synthetic Party"}`)
	}))
	defer server.Close()
	client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL), hawkeye.WithHTTPClient(server.Client()))
	if err != nil {
		panic(err)
	}
	entity, err := client.Entities.Get(context.Background(), hawkeye.EntityID(109))
	if err != nil {
		panic(err)
	}
	fmt.Println(entity.Name, entity.FileNumber == nil, entity.Email == nil)
	// Output: Synthetic Party true true
}

func ExampleEntitiesService_Claims() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/admin/entities" {
			fmt.Fprint(w, `{"entities":[{"entityid":109,"name":"Synthetic Party"}]}`)
		} else {
			fmt.Fprint(w, `{"entityid":109,"claims":[{"filenumber":26110045,"category":"Renter","contactname":null}]}`)
		}
	}))
	defer server.Close()
	admin, err := hawkeye.New("token", hawkeye.WithAdminAccess(true),
		hawkeye.WithBaseURL(server.URL), hawkeye.WithHTTPClient(server.Client()))
	if err != nil {
		panic(err)
	}
	ctx := context.Background()
	entities, err := admin.Entities.List(ctx, hawkeye.WithEntityName("Synthetic"))
	if err != nil {
		panic(err)
	}
	for _, entity := range entities {
		links, err := admin.Entities.Claims(ctx, entity.ID, hawkeye.WithEntityCategory("Renter"))
		if err != nil {
			panic(err)
		}
		for _, link := range links {
			fmt.Println(entity.Name, link.FileNumber, *link.Category)
		}
	}
	// Output: Synthetic Party 26110045 Renter
}
