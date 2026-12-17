package hawkeye

import (
	"encoding/json"
	"fmt"
	"strings"
)

// DocType is a document category name. Custom server categories are also valid.
type DocType string

const (
	DocTypeDefault                      DocType = "Uncategorized API Document"
	DocTypeFirstReport                  DocType = "1st Report"
	DocTypeSecondReport                 DocType = "2nd Report"
	DocTypeThirdReport                  DocType = "3rd Report"
	DocTypeAcknowledgement              DocType = "Acknowledgement"
	DocTypeAOB                          DocType = "Assignment of Benefits"
	DocTypeAssignmentSheet              DocType = "Assignment Sheet"
	DocTypeBill                         DocType = "Bill"
	DocTypeBillOfLading                 DocType = "Bill of Lading"
	DocTypeCallRecording                DocType = "Call Recording"
	DocTypeCashCall                     DocType = "Cash Call"
	DocTypeCheckInVideo                 DocType = "Check-in Video (Drop-Off)"
	DocTypeCheckOutVideo                DocType = "Check-out Video (Pick up)"
	DocTypeConditionReport              DocType = "Condition Report"
	DocTypeClaimDetailsReport           DocType = "Claim Details Report"
	DocTypeClaimStatusReport            DocType = "Claim Status Report"
	DocTypeDamageAssessment             DocType = "Damage Assessment"
	DocTypeDeductibleRequestFinalNotice DocType = "Deductible Request Final Notice"
	DocTypeDeductibleRequestFirstNotice DocType = "Deductible Request First Notice"
	DocTypeDeliveryConfirmation         DocType = "Delivery Confirmation"
	DocTypeDemand                       DocType = "Demand"
	DocTypeDemandLetter                 DocType = "Demand Letter"
	DocTypeDenialLetter                 DocType = "Denial Letter"
	DocTypeDriverExchange               DocType = "Driver Exchange"
	DocTypeDriversLicense               DocType = "Drivers License"
	DocTypeDVForm                       DocType = "DV Form"
	DocTypeEmail                        DocType = "Email"
	DocTypeExpenseReceipt               DocType = "Expense Receipt"
	DocTypeHCDamageAppraisal            DocType = "HC Damage Appraisal"
	DocTypeImages                       DocType = "Images"
	DocTypeIncidentReport               DocType = "Incident Report"
	DocTypeInsuranceCard                DocType = "Insurance Card"
	DocTypeInvoice                      DocType = "Invoice"
	DocTypeLienholderInfo               DocType = "Lienholder Info"
	DocTypeMarketValuation              DocType = "Market Valuation"
	DocTypeMitigationLetter             DocType = "Mitigation Letter"
	DocTypeNonHCDamageAppraisal         DocType = "Non-HC Damage Appraisal"
	DocTypeOther                        DocType = "Other"
	DocTypePaymentAdvisoryLetter        DocType = "Payment Advisory Letter"
	DocTypePaymentConfirmation          DocType = "Payment Confirmation"
	DocTypePoliceReport                 DocType = "Police Report"
	DocTypePolicy                       DocType = "Policy"
	DocTypePOA                          DocType = "Power of Attorney"
	DocTypeRecordedStatement            DocType = "Recorded Statement"
	DocTypeRegistration                 DocType = "Registration"
	DocTypeRelease                      DocType = "Release"
	DocTypeRentalAgreement              DocType = "Rental Agreement"
	DocTypeReserveReport                DocType = "Reserve Report"
	DocTypeSettlementCheck              DocType = "Settlement Check"
	DocTypeStatusReport                 DocType = "Status Report"
	DocTypeTitle                        DocType = "Title"
	DocTypeTowBill                      DocType = "Tow Bill"
	DocTypeTrailerInterchangeAgreement  DocType = "Trailer Interchange Agreement"
	DocTypeVehicleHistory               DocType = "Vehicle History"
	DocTypeVehicleSpecifications        DocType = "Vehicle Specifications"
	DocTypeVendorInvoice                DocType = "Vendor Inv"
	DocTypeInterimInvoice               DocType = "Interim Invoice"
	DocTypeFinalInvoice                 DocType = "Final Invoice"
	DocTypeIncidentReportACORD          DocType = "Incident Report (ACORD)"
)

var knownDocTypes = [...]DocType{
	DocTypeDefault, DocTypeFirstReport, DocTypeSecondReport, DocTypeThirdReport,
	DocTypeAcknowledgement, DocTypeAOB, DocTypeAssignmentSheet, DocTypeBill,
	DocTypeBillOfLading, DocTypeCallRecording, DocTypeCashCall, DocTypeCheckInVideo,
	DocTypeCheckOutVideo, DocTypeConditionReport, DocTypeClaimDetailsReport,
	DocTypeClaimStatusReport, DocTypeDamageAssessment, DocTypeDeductibleRequestFinalNotice,
	DocTypeDeductibleRequestFirstNotice, DocTypeDeliveryConfirmation, DocTypeDemand,
	DocTypeDemandLetter, DocTypeDenialLetter, DocTypeDriverExchange, DocTypeDriversLicense,
	DocTypeDVForm, DocTypeEmail, DocTypeExpenseReceipt, DocTypeHCDamageAppraisal,
	DocTypeImages, DocTypeIncidentReport, DocTypeInsuranceCard, DocTypeInvoice,
	DocTypeLienholderInfo, DocTypeMarketValuation, DocTypeMitigationLetter,
	DocTypeNonHCDamageAppraisal, DocTypeOther, DocTypePaymentAdvisoryLetter,
	DocTypePaymentConfirmation, DocTypePoliceReport, DocTypePolicy, DocTypePOA,
	DocTypeRecordedStatement, DocTypeRegistration, DocTypeRelease, DocTypeRentalAgreement,
	DocTypeReserveReport, DocTypeSettlementCheck, DocTypeStatusReport, DocTypeTitle,
	DocTypeTowBill, DocTypeTrailerInterchangeAgreement, DocTypeVehicleHistory,
	DocTypeVehicleSpecifications, DocTypeVendorInvoice, DocTypeInterimInvoice,
	DocTypeFinalInvoice, DocTypeIncidentReportACORD,
}

// ParseDocType normalizes case and surrounding whitespace for known categories.
// Unknown names return ErrInvalidInput; cast a string to DocType for custom categories.
func ParseDocType(s string) (DocType, error) {
	return parseKnownString(s, knownDocTypes[:], "document category")
}

func (v DocType) String() string { return string(v) }

// IsKnown reports whether parsing recognizes the value, including case/space variants.
func (v DocType) IsKnown() bool { _, err := ParseDocType(string(v)); return err == nil }

// UnmarshalJSON canonicalizes known names and preserves unknown strings exactly.
// Null leaves a non-pointer value unchanged; nullable model fields use pointers.
func (v *DocType) UnmarshalJSON(data []byte) error {
	return decodeKnownString(data, v, ParseDocType)
}

// ClaimStatus is the claim workflow status, separate from the insurance outcome.
type ClaimStatus string

const (
	ClaimStatusFirstContact ClaimStatus = "1st contact"
	ClaimStatusInspected    ClaimStatus = "Inspected"
	ClaimStatusEstimated    ClaimStatus = "Estimated"
	ClaimStatusDemand       ClaimStatus = "Demand"
	ClaimStatusCoverage     ClaimStatus = "Coverage"
	ClaimStatusSettlement   ClaimStatus = "Settlement"
	ClaimStatusCheck        ClaimStatus = "Check"
	ClaimStatusClosed       ClaimStatus = "Claim closed"
)

// ParseClaimStatus normalizes case and surrounding whitespace, or returns ErrInvalidInput.
func ParseClaimStatus(s string) (ClaimStatus, error) {
	return parseKnownString(s, []ClaimStatus{
		ClaimStatusFirstContact, ClaimStatusInspected, ClaimStatusEstimated, ClaimStatusDemand,
		ClaimStatusCoverage, ClaimStatusSettlement, ClaimStatusCheck, ClaimStatusClosed,
	}, "claim status")
}

func (v ClaimStatus) String() string { return string(v) }

// IsKnown reports whether parsing recognizes the value, including case/space variants.
func (v ClaimStatus) IsKnown() bool { _, err := ParseClaimStatus(string(v)); return err == nil }

// UnmarshalJSON canonicalizes known statuses and preserves unknown strings exactly.
func (v *ClaimStatus) UnmarshalJSON(data []byte) error {
	return decodeKnownString(data, v, ParseClaimStatus)
}

// InsClaimStatus is the insurance claim outcome, separate from the workflow status.
type InsClaimStatus string

const (
	InsClaimOpen     InsClaimStatus = "Open"
	InsClaimSettled  InsClaimStatus = "Settled"
	InsClaimProRata  InsClaimStatus = "Settled Pro-Rata"
	InsClaimDenied   InsClaimStatus = "Denied"
	InsClaimCWP      InsClaimStatus = "CWP"
	InsClaimDataOnly InsClaimStatus = "Data Only"
	InsClaimNone     InsClaimStatus = "None"
)

// ParseInsClaimStatus normalizes case and surrounding whitespace.
// Empty text means InsClaimNone; unknown text returns ErrInvalidInput.
func ParseInsClaimStatus(s string) (InsClaimStatus, error) {
	if strings.TrimSpace(s) == "" {
		return InsClaimNone, nil
	}
	return parseKnownString(s, []InsClaimStatus{
		InsClaimOpen, InsClaimSettled, InsClaimProRata, InsClaimDenied,
		InsClaimCWP, InsClaimDataOnly, InsClaimNone,
	}, "insurance claim status")
}

func (v InsClaimStatus) String() string { return string(v) }

// IsKnown reports whether parsing recognizes the value, including empty text as None.
func (v InsClaimStatus) IsKnown() bool { _, err := ParseInsClaimStatus(string(v)); return err == nil }

// UnmarshalJSON canonicalizes known statuses, including empty text as None.
// Unknown strings survive exactly; null does not become None.
func (v *InsClaimStatus) UnmarshalJSON(data []byte) error {
	return decodeKnownString(data, v, ParseInsClaimStatus)
}

// VehicleType is the standard or exotic vehicle classification.
type VehicleType string

const (
	VehicleTypeStandard VehicleType = "standard"
	VehicleTypeExotic   VehicleType = "exotic"
)

// ParseVehicleType normalizes case and surrounding whitespace, or returns ErrInvalidInput.
func ParseVehicleType(s string) (VehicleType, error) {
	return parseKnownString(s, []VehicleType{VehicleTypeStandard, VehicleTypeExotic}, "vehicle type")
}

func (v VehicleType) String() string { return string(v) }

// IsKnown reports whether parsing recognizes the value, including case/space variants.
func (v VehicleType) IsKnown() bool { _, err := ParseVehicleType(string(v)); return err == nil }

// UnmarshalJSON canonicalizes known types and preserves unknown strings exactly.
func (v *VehicleType) UnmarshalJSON(data []byte) error {
	return decodeKnownString(data, v, ParseVehicleType)
}

// ClaimType is the claim classification, not a loss or insurance coverage type.
type ClaimType string

const (
	ClaimTypeFleet        ClaimType = "fleet"
	ClaimTypeInsurance    ClaimType = "ins"
	ClaimTypeEstimateOnly ClaimType = "estimate_only"
	ClaimTypeDV           ClaimType = "dv"
)

// ParseClaimType normalizes case and surrounding whitespace, or returns ErrInvalidInput.
func ParseClaimType(s string) (ClaimType, error) {
	return parseKnownString(s, []ClaimType{
		ClaimTypeFleet, ClaimTypeInsurance, ClaimTypeEstimateOnly, ClaimTypeDV,
	}, "claim type")
}

func (v ClaimType) String() string { return string(v) }

// IsKnown reports whether parsing recognizes the value, including case/space variants.
func (v ClaimType) IsKnown() bool { _, err := ParseClaimType(string(v)); return err == nil }

// UnmarshalJSON canonicalizes known types and preserves unknown strings exactly.
func (v *ClaimType) UnmarshalJSON(data []byte) error {
	return decodeKnownString(data, v, ParseClaimType)
}

func parseKnownString[T ~string](s string, known []T, name string) (T, error) {
	normalized := strings.TrimSpace(s)
	for _, value := range known {
		if strings.EqualFold(normalized, string(value)) {
			return value, nil
		}
	}
	return "", fmt.Errorf("%w: unknown %s %q", ErrInvalidInput, name, s)
}

// Decoding is deliberately more permissive than parsing for forward compatibility.
func decodeKnownString[T ~string](data []byte, dst *T, parse func(string) (T, error)) error {
	var text *string
	if err := json.Unmarshal(data, &text); err != nil {
		return err
	}
	if text == nil {
		return nil
	}
	value, err := parse(*text)
	if err != nil {
		value = T(*text)
	}
	*dst = value
	return nil
}
