package hawkeye_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	v1 "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk"
	hawkeye "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk/v2"
)

func TestDocTypeV1Labels(t *testing.T) {
	values := []hawkeye.DocType{
		hawkeye.DocTypeDefault, hawkeye.DocTypeFirstReport, hawkeye.DocTypeSecondReport,
		hawkeye.DocTypeThirdReport, hawkeye.DocTypeAcknowledgement, hawkeye.DocTypeAOB,
		hawkeye.DocTypeAssignmentSheet, hawkeye.DocTypeBill, hawkeye.DocTypeBillOfLading,
		hawkeye.DocTypeCallRecording, hawkeye.DocTypeCashCall, hawkeye.DocTypeCheckInVideo,
		hawkeye.DocTypeCheckOutVideo, hawkeye.DocTypeConditionReport,
		hawkeye.DocTypeClaimDetailsReport, hawkeye.DocTypeClaimStatusReport,
		hawkeye.DocTypeDamageAssessment, hawkeye.DocTypeDeductibleRequestFinalNotice,
		hawkeye.DocTypeDeductibleRequestFirstNotice, hawkeye.DocTypeDeliveryConfirmation,
		hawkeye.DocTypeDemand, hawkeye.DocTypeDemandLetter, hawkeye.DocTypeDenialLetter,
		hawkeye.DocTypeDriverExchange, hawkeye.DocTypeDriversLicense, hawkeye.DocTypeDVForm,
		hawkeye.DocTypeEmail, hawkeye.DocTypeExpenseReceipt, hawkeye.DocTypeHCDamageAppraisal,
		hawkeye.DocTypeImages, hawkeye.DocTypeIncidentReport, hawkeye.DocTypeInsuranceCard,
		hawkeye.DocTypeInvoice, hawkeye.DocTypeLienholderInfo, hawkeye.DocTypeMarketValuation,
		hawkeye.DocTypeMitigationLetter, hawkeye.DocTypeNonHCDamageAppraisal, hawkeye.DocTypeOther,
		hawkeye.DocTypePaymentAdvisoryLetter, hawkeye.DocTypePaymentConfirmation,
		hawkeye.DocTypePoliceReport, hawkeye.DocTypePolicy, hawkeye.DocTypePOA,
		hawkeye.DocTypeRecordedStatement, hawkeye.DocTypeRegistration, hawkeye.DocTypeRelease,
		hawkeye.DocTypeRentalAgreement, hawkeye.DocTypeReserveReport, hawkeye.DocTypeSettlementCheck,
		hawkeye.DocTypeStatusReport, hawkeye.DocTypeTitle, hawkeye.DocTypeTowBill,
		hawkeye.DocTypeTrailerInterchangeAgreement, hawkeye.DocTypeVehicleHistory,
		hawkeye.DocTypeVehicleSpecifications, hawkeye.DocTypeVendorInvoice,
		hawkeye.DocTypeInterimInvoice, hawkeye.DocTypeFinalInvoice, hawkeye.DocTypeIncidentReportACORD,
	}
	if len(values) != 59 {
		t.Fatalf("got %d document categories, want 59", len(values))
	}
	for i, value := range values {
		if value.String() != v1.DocType(i).String() {
			t.Errorf("category %d = %q, want v1 label %q", i, value, v1.DocType(i))
		}
	}
	testNamedStrings(t, values, hawkeye.ParseDocType)
}

func TestClaimDomainTypes(t *testing.T) {
	t.Run("workflow status", func(t *testing.T) {
		testNamedStrings(t, []hawkeye.ClaimStatus{
			hawkeye.ClaimStatusFirstContact, hawkeye.ClaimStatusInspected,
			hawkeye.ClaimStatusEstimated, hawkeye.ClaimStatusDemand,
			hawkeye.ClaimStatusCoverage, hawkeye.ClaimStatusSettlement,
			hawkeye.ClaimStatusCheck, hawkeye.ClaimStatusClosed,
		}, hawkeye.ParseClaimStatus)
	})
	t.Run("insurance status", func(t *testing.T) {
		testNamedStrings(t, []hawkeye.InsClaimStatus{
			hawkeye.InsClaimOpen, hawkeye.InsClaimSettled, hawkeye.InsClaimProRata,
			hawkeye.InsClaimDenied, hawkeye.InsClaimCWP, hawkeye.InsClaimDataOnly,
			hawkeye.InsClaimNone,
		}, hawkeye.ParseInsClaimStatus)
		for _, input := range []string{"", " \t\n"} {
			got, err := hawkeye.ParseInsClaimStatus(input)
			if got != hawkeye.InsClaimNone || err != nil {
				t.Fatalf("parse %q = %q, %v", input, got, err)
			}
			var status hawkeye.InsClaimStatus
			raw, _ := json.Marshal(input)
			if err := json.Unmarshal(raw, &status); err != nil || status != hawkeye.InsClaimNone {
				t.Fatalf("decode %q = %q, %v", input, status, err)
			}
		}
	})
	t.Run("vehicle type", func(t *testing.T) {
		testNamedStrings(t, []hawkeye.VehicleType{
			hawkeye.VehicleTypeStandard, hawkeye.VehicleTypeExotic,
		}, hawkeye.ParseVehicleType)
	})
	t.Run("claim type", func(t *testing.T) {
		testNamedStrings(t, []hawkeye.ClaimType{
			hawkeye.ClaimTypeFleet, hawkeye.ClaimTypeInsurance,
			hawkeye.ClaimTypeEstimateOnly, hawkeye.ClaimTypeDV,
		}, hawkeye.ParseClaimType)
	})
}

func testNamedStrings[T interface {
	~string
	String() string
	IsKnown() bool
}](t *testing.T, values []T, parse func(string) (T, error)) {
	t.Helper()
	for _, want := range values {
		t.Run(want.String(), func(t *testing.T) {
			for _, input := range []string{want.String(), " \t" + strings.ToUpper(want.String()) + "\n"} {
				got, err := parse(input)
				if err != nil || got != want || !T(input).IsKnown() {
					t.Fatalf("parse %q = %q, %v; want %q", input, got, err, want)
				}
				var decoded T
				raw, _ := json.Marshal(input)
				if err := json.Unmarshal(raw, &decoded); err != nil || decoded != want {
					t.Fatalf("decode %q = %q, %v; want %q", input, decoded, err, want)
				}
				encoded, err := json.Marshal(decoded)
				canonical, _ := json.Marshal(want.String())
				if err != nil || string(encoded) != string(canonical) {
					t.Fatalf("encode = %s, %v; want %s", encoded, err, canonical)
				}
			}
		})
	}
	const unknown = " \tFuture API Value \n"
	if got, err := parse(unknown); !errors.Is(err, hawkeye.ErrInvalidInput) || got != "" {
		t.Fatalf("unknown parse = %q, %v", got, err)
	}
	raw, _ := json.Marshal(unknown)
	var decoded T
	if err := json.Unmarshal(raw, &decoded); err != nil ||
		decoded.String() != unknown || decoded.IsKnown() {
		t.Fatalf("unknown decode = %q, %v", decoded, err)
	}
	encoded, err := json.Marshal(decoded)
	if err != nil || string(encoded) != string(raw) {
		t.Fatalf("unknown round trip = %s, %v; want %s", encoded, err, raw)
	}
	// Match encoding/json's string semantics for null, including reused values.
	if err := json.Unmarshal([]byte("null"), &decoded); err != nil || decoded.String() != unknown {
		t.Fatalf("null changed value: %q, %v", decoded, err)
	}
	pointer := &decoded
	if err := json.Unmarshal([]byte("null"), &pointer); err != nil || pointer != nil {
		t.Fatalf("null pointer = %v, %v", pointer, err)
	}
	for _, invalid := range []string{"1", "true", "{}", "[]", `"unterminated`} {
		if err := json.Unmarshal([]byte(invalid), &decoded); err == nil || decoded.String() != unknown {
			t.Fatalf("invalid JSON %s = %q, %v", invalid, decoded, err)
		}
	}
}

func TestDomainTypesInResponseModels(t *testing.T) {
	const input = `{"status":" CLAIM CLOSED ","insclaimstatus":" ","claimtype":" INS ","vehtype":" EXOTIC "}`
	var claim hawkeye.Claim
	var summary hawkeye.ClaimSummary
	if err := json.Unmarshal([]byte(input), &claim); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(input), &summary); err != nil {
		t.Fatal(err)
	}
	if claim.Status == nil || *claim.Status != hawkeye.ClaimStatusClosed ||
		claim.InsClaimStatus == nil || *claim.InsClaimStatus != hawkeye.InsClaimNone ||
		claim.ClaimType == nil || *claim.ClaimType != hawkeye.ClaimTypeInsurance ||
		claim.VehType == nil || *claim.VehType != hawkeye.VehicleTypeExotic ||
		summary.Status == nil || *summary.Status != hawkeye.ClaimStatusClosed ||
		summary.InsClaimStatus == nil || *summary.InsClaimStatus != hawkeye.InsClaimNone {
		t.Fatalf("non-canonical models: claim=%+v summary=%+v", claim, summary)
	}
	for _, raw := range []string{`{}`, `{"status":null,"insclaimstatus":null,"claimtype":null,"vehtype":null}`} {
		if err := json.Unmarshal([]byte(raw), &claim); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(raw), &summary); err != nil {
			t.Fatal(err)
		}
		if claim.Status != nil || claim.InsClaimStatus != nil || claim.ClaimType != nil ||
			claim.VehType != nil || summary.Status != nil || summary.InsClaimStatus != nil {
			t.Fatalf("missing/null not nil: claim=%+v summary=%+v", claim, summary)
		}
	}
	var document hawkeye.Document
	var result hawkeye.DocumentUploadResult
	var category hawkeye.DocumentCategory
	for _, target := range []any{&document, &result, &category} {
		if err := json.Unmarshal([]byte(`{"category":" police report ","name":" POLICE REPORT "}`), target); err != nil {
			t.Fatal(err)
		}
	}
	if document.Category == nil || *document.Category != hawkeye.DocTypePoliceReport ||
		result.Category != hawkeye.DocTypePoliceReport || category.Name != hawkeye.DocTypePoliceReport {
		t.Fatalf("non-canonical categories: %+v %+v %+v", document, result, category)
	}
	for _, raw := range []string{`{}`, `{"category":null}`} {
		if err := json.Unmarshal([]byte(raw), &document); err != nil || document.Category != nil {
			t.Fatalf("missing/null document category = %v, %v", document.Category, err)
		}
	}
	if err := json.Unmarshal([]byte(`{"category":""}`), &document); err != nil ||
		document.Category == nil || *document.Category != "" {
		t.Fatalf("empty document category = %v, %v", document.Category, err)
	}
}

func TestDocumentCustomCategory(t *testing.T) {
	const custom hawkeye.DocType = " Future & custom category "
	client := documentClient(t, false, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			if r.URL.Query().Get("category") != custom.String() {
				t.Errorf("category query = %q", r.URL.Query().Get("category"))
			}
			fmt.Fprintf(w, `{"docfiles":[{"category":%q}]}`, custom)
		case http.MethodPost:
			var body struct {
				Category hawkeye.DocType `json:"category"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Category != custom {
				t.Errorf("upload category = %q, %v", body.Category, err)
			}
			fmt.Fprintf(w, `{"category":%q}`, custom)
		}
	})
	documents, err := client.Documents.List(context.Background(), 26110045, hawkeye.WithDocumentCategory(custom))
	if err != nil || len(documents) != 1 || documents[0].Category == nil || *documents[0].Category != custom {
		t.Fatalf("custom list = %+v, %v", documents, err)
	}
	result, err := client.Documents.Upload(context.Background(), hawkeye.DocumentUpload{
		FileNumber: 26110045, Filename: "custom.txt", Bytes: []byte("custom"),
	}, hawkeye.WithDocumentCategory(custom))
	if err != nil || result.Category != custom {
		t.Fatalf("custom upload = %+v, %v", result, err)
	}
}
