package hawkeye_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	hawkeye "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk/v2"
)

func TestDocumentUploadAttribution(t *testing.T) {
	for _, admin := range []bool{false, true} {
		t.Run(fmt.Sprintf("admin=%t", admin), func(t *testing.T) {
			var calls atomic.Int32
			wantHeaders := []string{"42", "", "87", "", ""}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				index := int(calls.Add(1)) - 1
				if index >= len(wantHeaders) {
					t.Errorf("unexpected request: %s", r.URL)
				} else {
					var want []string
					if wantHeaders[index] != "" {
						want = []string{wantHeaders[index]}
					}
					if got := r.Header.Values("X-Hawk-User-ID"); !reflect.DeepEqual(got, want) {
						t.Errorf("request %d attribution: got %v, want %v", index, got, want)
					}
				}
				if r.URL.RawQuery != "" {
					t.Errorf("attribution leaked into query: %s", r.URL)
				}
				if r.Method == http.MethodPost {
					var body map[string]json.RawMessage
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
						t.Error(err)
					}
					if len(body) != 4 || body["filenumber"] == nil || body["filename"] == nil ||
						body["file_base64"] == nil || string(body["notes"]) != `"record"` {
						t.Errorf("unexpected upload body: %s", body)
					}
				}
				fmt.Fprint(w, `{}`)
			}))
			defer server.Close()
			client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL), hawkeye.WithAdminAccess(admin))
			if err != nil {
				t.Fatal(err)
			}
			// Reuse a shared write option alongside upload-only options.
			var attribution hawkeye.WriteOption = hawkeye.WithUserID(42)
			for _, options := range [][]hawkeye.DocumentUploadOption{
				{attribution}, nil, {hawkeye.WithUserID(87)}, nil,
			} {
				options = append(options, hawkeye.WithDocumentNotes("record"))
				if _, err := client.Documents.Upload(context.Background(), hawkeye.DocumentUpload{
					FileNumber: 26110045, Filename: "report.pdf", Bytes: []byte("test"),
				}, options...); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := client.Claims.Get(context.Background(), 26110045); err != nil {
				t.Fatal(err)
			}
			if calls.Load() != int32(len(wantHeaders)) {
				t.Fatalf("got %d requests, want %d", calls.Load(), len(wantHeaders))
			}
		})
	}
}

func TestDocumentUploadInvalidAttribution(t *testing.T) {
	for _, admin := range []bool{false, true} {
		t.Run(fmt.Sprintf("admin=%t", admin), func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				fmt.Fprint(w, `{}`)
			}))
			defer server.Close()
			client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL), hawkeye.WithAdminAccess(admin))
			if err != nil {
				t.Fatal(err)
			}
			var nilWrite hawkeye.WriteOption
			for _, option := range []hawkeye.DocumentUploadOption{hawkeye.WithUserID(0), hawkeye.WithUserID(-1), nilWrite} {
				got, err := client.Documents.Upload(context.Background(), hawkeye.DocumentUpload{
					FileNumber: 26110045, Filename: "report.pdf", Bytes: []byte("test"),
				}, option)
				if got != nil || !errors.Is(err, hawkeye.ErrInvalidInput) {
					t.Fatalf("got %+v, %v", got, err)
				}
			}
			if calls.Load() != 0 {
				t.Fatalf("invalid attribution sent %d requests", calls.Load())
			}
		})
	}
}

func TestDocumentOptionsAreNotWriteOptions(t *testing.T) {
	writeType := reflect.TypeOf(hawkeye.WithUserID(42))
	for _, option := range []hawkeye.DocumentUploadOption{
		hawkeye.WithDocumentCategory("Report"), hawkeye.WithDocumentNotes("record"),
		hawkeye.WithDocumentVisibility(true), hawkeye.WithDocumentReferenceNumber("ref"),
		hawkeye.WithDocumentAmount(0),
	} {
		if reflect.TypeOf(option).AssignableTo(writeType) {
			t.Fatalf("upload-only option %T is assignable to WriteOption", option)
		}
	}
}

func TestDocumentUploadRoutesAndDefaults(t *testing.T) {
	for _, admin := range []bool{false, true} {
		for _, source := range []string{"bytes", "url"} {
			for _, visibility := range []string{"default", "true", "false"} {
				t.Run(fmt.Sprintf("admin=%t/%s/%s", admin, source, visibility), func(t *testing.T) {
					input := hawkeye.DocumentUpload{FileNumber: 26110045, Filename: "report.pdf", Bytes: []byte("%PDF-test")}
					if source == "url" {
						input.Bytes, input.URL = nil, "https://files.example.com/report.pdf"
					}
					visible := !admin
					options := []hawkeye.DocumentUploadOption{}
					if visibility != "default" {
						visible = visibility == "true"
						options = append(options, hawkeye.WithDocumentVisibility(visible), hawkeye.WithDocumentCategory("Police Report"),
							hawkeye.WithDocumentNotes("Synthetic report"))
					}
					if admin {
						options = append(options, hawkeye.WithDocumentReferenceNumber("INV-1"), hawkeye.WithDocumentAmount(hawkeye.Money(12345)))
					}
					var calls atomic.Int32
					server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						calls.Add(1)
						prefix := "/client"
						if admin {
							prefix = "/admin"
						}
						if r.Method != "POST" || r.URL.Path != "/api/v2"+prefix+"/docfiles" ||
							r.Header.Get("Authorization") != "Bearer token" || r.Header.Get("Content-Type") != "application/json" ||
							r.Header.Get("Accept") != "application/json" || r.URL.RawQuery != "" {
							t.Errorf("unexpected request: %s %s %v", r.Method, r.URL, r.Header)
						}
						var body map[string]json.RawMessage
						if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
							t.Error(err)
						}
						if string(body["filenumber"]) != "26110045" || string(body["filename"]) != `"report.pdf"` {
							t.Errorf("bad identifiers: %s", body)
						}
						if source == "bytes" {
							var encoded string
							_ = json.Unmarshal(body["file_base64"], &encoded)
							data, err := base64.StdEncoding.DecodeString(encoded)
							if err != nil || string(data) != string(input.Bytes) || body["file_url"] != nil {
								t.Errorf("bad bytes source: %s", body)
							}
						} else if string(body["file_url"]) != `"https://files.example.com/report.pdf"` || body["file_base64"] != nil {
							t.Errorf("bad URL source: %s", body)
						}
						if visibility == "default" {
							if body["visibleToClient"] != nil || body["category"] != nil || body["notes"] != nil {
								t.Errorf("defaults not omitted: %s", body)
							}
						} else if string(body["visibleToClient"]) != visibility || string(body["category"]) != `"Police Report"` ||
							string(body["notes"]) != `"Synthetic report"` {
							t.Errorf("options not encoded: %s", body)
						}
						if admin {
							if string(body["amount"]) != "123.45" || string(body["reference_number"]) != `"INV-1"` {
								t.Errorf("bad admin fields: %s", body)
							}
						} else if body["amount"] != nil || body["reference_number"] != nil {
							t.Errorf("unexpected admin fields: %s", body)
						}
						w.WriteHeader(http.StatusCreated)
						fmt.Fprintf(w, `{"docfileid":73531,"filenumber":26110045,"filename":"stored.pdf","mime_type":"application/pdf","size":9,"category":"Police Report","status":"stored","message":"Document uploaded successfully","error":0,"success":true,"url":"https://files.example.com/stored.pdf","notes":null,"visibletoclient":%t}`, visible)
					}))
					defer server.Close()
					client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL+"/api/v2"), hawkeye.WithHTTPClient(server.Client()), hawkeye.WithAdminAccess(admin))
					if err != nil {
						t.Fatal(err)
					}
					got, err := client.Documents.Upload(context.Background(), input, options...)
					if err != nil {
						t.Fatal(err)
					}
					if calls.Load() != 1 || got.ID != 73531 || got.FileNumber != 26110045 || got.Filename != "stored.pdf" ||
						got.MIMEType != "application/pdf" || got.Size != 9 || got.Category != "Police Report" ||
						got.Status != "stored" || got.Message != "Document uploaded successfully" || got.Error != 0 || !got.Success ||
						got.URL != "https://files.example.com/stored.pdf" || got.Notes != nil || got.VisibleToClient != visible {
						t.Fatalf("unexpected acknowledgment: %+v, calls=%d", got, calls.Load())
					}
				})
			}
		}
	}
}

func TestDocumentUploadLocalValidation(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		fmt.Fprint(w, `{}`)
	}))
	defer server.Close()
	client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL), hawkeye.WithHTTPClient(server.Client()))
	if err != nil {
		t.Fatal(err)
	}
	valid := func() hawkeye.DocumentUpload {
		return hawkeye.DocumentUpload{FileNumber: 26110045, Filename: "report.pdf", Bytes: []byte("test")}
	}
	tests := []struct {
		name   string
		change func(*hawkeye.DocumentUpload)
		option hawkeye.DocumentUploadOption
	}{
		{"file number", func(i *hawkeye.DocumentUpload) { i.FileNumber = 42 }, nil},
		{"empty filename", func(i *hawkeye.DocumentUpload) { i.Filename = " " }, nil},
		{"long filename", func(i *hawkeye.DocumentUpload) { i.Filename = strings.Repeat("é", 256) }, nil},
		{"invalid UTF-8", func(i *hawkeye.DocumentUpload) { i.Filename = "\xff" }, nil},
		{"no source", func(i *hawkeye.DocumentUpload) { i.Bytes = nil }, nil},
		{"empty bytes", func(i *hawkeye.DocumentUpload) { i.Bytes = []byte{} }, nil},
		{"both sources", func(i *hawkeye.DocumentUpload) { i.URL = "https://files.example.com/a" }, nil},
		{"oversize", func(i *hawkeye.DocumentUpload) { i.Bytes = make([]byte, 10*1024*1024+1) }, nil},
		{"customer reference", nil, hawkeye.WithDocumentReferenceNumber("")},
		{"customer zero amount", nil, hawkeye.WithDocumentAmount(hawkeye.Money(0))},
		{"nil option", nil, nil},
	}
	for _, address := range []string{"http://files.example.com/a", "/relative", "https:///a", "https://u:p@files.example.com/a",
		"https://files.example.com/a#fragment", "https://localhost/a", "https://127.0.0.1/a", "https://10.0.0.1/a",
		"https://LOCALHOST./a", "https://files.localhost/a",
		"https://0.0.0.1/a", "https://100.64.0.1/a", "https://100.127.255.255/a",
		"https://169.254.1.1/a", "https://172.16.0.1/a", "https://192.168.0.1/a",
		"https://192.0.0.8/a", "https://192.0.0.11/a", "https://192.0.0.170/a",
		"https://192.0.2.1/a", "https://192.88.99.1/a", "https://192.88.99.2/a",
		"https://198.18.0.1/a", "https://198.19.255.255/a",
		"https://198.51.100.1/a", "https://203.0.113.1/a",
		"https://224.0.0.1/a", "https://240.0.0.1/a", "https://255.255.255.255/a",
		"https://[::]/a", "https://[::192.0.2.1]/a",
		"https://[::ffff:100.64.0.1]/a", "https://[::ffff:c612:1]/a", "https://[::ffff:240.0.0.1]/a",
		"https://[64:ff9b:1::1]/a", "https://[100::1]/a", "https://[100:0:0:1::1]/a",
		"https://[2001::1]/a", "https://[2001:1::4]/a", "https://[2001:2::1]/a",
		"https://[2001:10::1]/a", "https://[2001:db8::1]/a", "https://[2002::1]/a",
		"https://[3fff::1]/a", "https://[5f00::1]/a",
		"https://[fc00::1]/a", "https://[fe80::1]/a", "https://[fec0::1]/a", "https://[ff02::1]/a",
		"https://[::1]/a", "https://%", "https://files.example.com:bad/a",
		"https://[fe80::1%25eth0]/report.pdf", "https://[::1%25lo]/report.pdf",
		"https://[2606:4700:4700::1111%25eth0]/report.pdf"} {
		tests = append(tests, struct {
			name   string
			change func(*hawkeye.DocumentUpload)
			option hawkeye.DocumentUploadOption
		}{address, func(i *hawkeye.DocumentUpload) { i.Bytes, i.URL = nil, address }, nil})
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			input := valid()
			if tc.change != nil {
				tc.change(&input)
			}
			options := []hawkeye.DocumentUploadOption{}
			if tc.option != nil || tc.name == "nil option" {
				options = append(options, tc.option)
			}
			got, err := client.Documents.Upload(context.Background(), input, options...)
			if !errors.Is(err, hawkeye.ErrInvalidInput) || got != nil {
				t.Fatalf("got %+v, %v", got, err)
			}
		})
	}
	if calls.Load() != 0 {
		t.Fatalf("invalid uploads sent %d requests", calls.Load())
	}
	// Limits count decoded bytes and Unicode characters, not Base64 or UTF-8 bytes.
	input := valid()
	input.Bytes = make([]byte, 10*1024*1024)
	input.Filename = strings.Repeat("é", 255)
	if _, err := client.Documents.Upload(context.Background(), input); err != nil {
		t.Fatalf("boundary rejected: %v", err)
	}
	for _, address := range []string{
		"https://files.example.com/report.pdf",
		"https://1.1.1.1/report.pdf",
		"https://100.63.255.255/report.pdf",
		"https://100.128.0.0/report.pdf",
		"https://192.0.0.9/report.pdf",
		"https://192.0.0.10/report.pdf",
		"https://192.31.196.1/report.pdf",
		"https://192.52.193.1/report.pdf",
		"https://192.175.48.1/report.pdf",
		"https://198.20.0.0/report.pdf",
		"https://[::ffff:1.1.1.1]/report.pdf",
		"https://[::ffff:c000:9]/report.pdf",
		"https://[64:ff9b::101:101]/report.pdf",
		"https://[2001:1::1]/report.pdf",
		"https://[2001:1::2]/report.pdf",
		"https://[2001:1::3]/report.pdf",
		"https://[2001:3::1]/report.pdf",
		"https://[2001:4:112::1]/report.pdf",
		"https://[2001:20::1]/report.pdf",
		"https://[2001:30::1]/report.pdf",
		"https://[2620:4f:8000::1]/report.pdf",
		"https://[2606:4700:4700::1111]/report.pdf",
	} {
		t.Run(address, func(t *testing.T) {
			input := valid()
			input.Bytes, input.URL = nil, address
			before := calls.Load()
			if _, err := client.Documents.Upload(context.Background(), input); err != nil {
				t.Fatalf("public URL rejected: %v", err)
			}
			if calls.Load() != before+1 {
				t.Fatalf("public URL sent %d requests, want 1", calls.Load()-before)
			}
		})
	}
}

func TestDocumentUploadStructuredErrors(t *testing.T) {
	for _, admin := range []bool{false, true} {
		for _, status := range []int{400, 403, 404, 413, 415, 504} {
			t.Run(fmt.Sprintf("admin=%t/status=%d", admin, status), func(t *testing.T) {
				var calls atomic.Int32
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					calls.Add(1)
					w.WriteHeader(status)
					fmt.Fprint(w, `{"error":1,"message":"Synthetic upload failure","hint":"Check document source"}`)
				}))
				defer server.Close()
				client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL), hawkeye.WithAdminAccess(admin))
				if err != nil {
					t.Fatal(err)
				}
				got, err := client.Documents.Upload(context.Background(), hawkeye.DocumentUpload{
					FileNumber: 26110045, Filename: "report.pdf", URL: "https://files.example.com/report.pdf",
				})
				var apiErr *hawkeye.APIError
				if got != nil || !errors.Is(err, hawkeye.ErrAPI) || !errors.As(err, &apiErr) ||
					apiErr.StatusCode != status || apiErr.Code != 1 || apiErr.Message != "Synthetic upload failure" ||
					apiErr.Hint != "Check document source" || calls.Load() != 1 {
					t.Fatalf("got %+v, %v; requests=%d", got, err, calls.Load())
				}
			})
		}
	}
}

func TestDocumentUploadCancellation(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1) }))
	defer server.Close()
	client, err := hawkeye.New("token", hawkeye.WithBaseURL(server.URL))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	got, err := client.Documents.Upload(ctx, hawkeye.DocumentUpload{FileNumber: 26110045, Filename: "report.pdf", Bytes: []byte("test")})
	if got != nil || !errors.Is(err, context.Canceled) || calls.Load() != 0 {
		t.Fatalf("got %+v, %v; requests=%d", got, err, calls.Load())
	}
}
