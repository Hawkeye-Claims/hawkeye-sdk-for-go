package hawkeye

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

type ClaimID int64
type CustomerID int64
type InsuranceCompanyID int64
type AdjusterID int64
type AppraiserID int64
type LocationID string
type RiskCodeID int64
type UserID int64

type InsuranceCompany struct {
	ID   *InsuranceCompanyID `json:"id"`
	Name string              `json:"name"`
}

// Claim is the full detail record shared by customer and admin access.
// Pointers preserve absent/null separately from recorded zero, false or empty.
// Admin-only fields are nil when omitted by the customer route.
type Claim struct {
	ID                 ClaimID            `json:"id"`
	FileNumber         FileNumber         `json:"filenumber"`
	CustomerID         CustomerID         `json:"customerid"`
	CustomerName       *string            `json:"customername"`
	ClientClaimNo      *string            `json:"clientclaimno"`
	SearchInfo         *string            `json:"searchinfo"`
	IncidentNumber     *string            `json:"incident_number"`
	MasterClaimNumber  *FileNumber        `json:"masterclaimnumber"`
	ReceivedVia        *string            `json:"receivedvia"`
	DateReceived       *time.Time         `json:"datereceived"`
	DateFileClosed     *time.Time         `json:"datefileclosed"`
	ClaimDuration      *int               `json:"claimduration"`
	InsClaimStatus     *InsClaimStatus    `json:"insclaimstatus"`
	Status             *ClaimStatus       `json:"status"`
	SubmittedBy        *string            `json:"submittedby"`
	VehYear            *int               `json:"vehyear"`
	VehMake            *string            `json:"vehmake"`
	VehModel           *string            `json:"vehmodel"`
	VehEdition         *string            `json:"vehedition"`
	VehMileage         *int64             `json:"vehmileage"`
	VehColor           *string            `json:"vehcolor"`
	VehVIN             *VIN               `json:"vehvin"`
	VehPlateNumber     *string            `json:"vehplatenumber"`
	VehUnitNumber      *string            `json:"vehunitnumber"`
	VehicleOwner       *string            `json:"vehicleowner"`
	InsuranceCompanies []InsuranceCompany `json:"insurancecompanies"`

	ClaimNumber                *string     `json:"claimnumber"`
	PolicyNumber               *string     `json:"policynumber"`
	PolicyRequested            *bool       `json:"policyrequested"`
	PolicyReceived             *bool       `json:"policyreceived"`
	PolicyStartDate            *time.Time  `json:"policystartdate"`
	PolicyEndDate              *time.Time  `json:"policyenddate"`
	InitialPolicyStartDate     *time.Time  `json:"initialpolicystartdate"`
	SubPolicyNumber            *string     `json:"subpolicynumber"`
	SubPolicyInceptionDate     *time.Time  `json:"subpolicyinceptiondate"`
	SubPolicyExpiryDate        *time.Time  `json:"subpolicyexpirydate"`
	PriorTPAName               *string     `json:"priortpaname"`
	PriorClaimReference        *string     `json:"priorclaimreference"`
	LiabilityAccepted          *time.Time  `json:"liabilityaccepted"`
	LiabilityDenied            *time.Time  `json:"liabilitydenied"`
	DamageDescription          *string     `json:"damagedescription"`
	LossDescription            *string     `json:"lossdescription"`
	CatastropheDesc            *string     `json:"catastrophedesc"`
	Catastrophe                *string     `json:"catastrophe"`
	SeverityOfLoss             *string     `json:"severityofloss"`
	AOB                        *bool       `json:"aob"`
	POA                        *bool       `json:"poa"`
	FirstParty                 *bool       `json:"firstparty"`
	ThirdParty                 *bool       `json:"thirdparty"`
	CDW                        *bool       `json:"cdw"`
	Adjuster                   *string     `json:"adjuster"`
	AdjusterPhone              *string     `json:"adjusterphone"`
	AdjEmail                   *string     `json:"adjemail"`
	AdjFax                     *string     `json:"adjfax"`
	InsuredName                *string     `json:"insuredname"`
	ClmtName                   *string     `json:"clmtname"`
	TypeOfInsurance            *string     `json:"typeofinsurance"`
	DeductibleBasis            *string     `json:"deductiblebasis"`
	InsuredAmount              *Money      `json:"insuredamount"`
	PercentCeded               *float64    `json:"percentceded"`
	InsuredCountry             *string     `json:"insuredcountry"`
	BodilyInjuryPerPerson      *Money      `json:"bodily_injury_per_person"`
	BodilyInjuryPerLoss        *Money      `json:"bodily_injury_per_loss"`
	LiabilityPD                *Money      `json:"liability_pd"`
	FirstPartyPD               *Money      `json:"first_party_pd"`
	PIPLimit                   *Money      `json:"pip_limit"`
	DisclaimerOfCoverageIssued *bool       `json:"disclaimerofcoverageissued"`
	DisclaimerOfCoverageReason *string     `json:"disclaimerofcoveragereason"`
	ReferToUnderwriters        *string     `json:"refertounderwriters"`
	ReferredToSubrogation      *bool       `json:"referredtosubrogation"`
	RiskCodeID                 *RiskCodeID `json:"riskcodeid"`
	IBCCode                    *string     `json:"ibccode"`
	IBCSegment                 *string     `json:"ibcsegment"`
	OSFILOB                    *string     `json:"osfilob"`
	Product                    *string     `json:"product"`
	Trade                      *string     `json:"trade"`
	RiskInceptionDate          *time.Time  `json:"riskinceptiondate"`
	RiskExpiryDate             *time.Time  `json:"riskexpirydate"`
	LocationOfRiskLocationID   *LocationID `json:"locationofrisklocationid"`
	LocationOfRiskCountry      *string     `json:"locationofriskcountry"`
	StateOfFiling              *string     `json:"stateoffiling"`
	PeriodOfCoverNarrative     *string     `json:"periodofcovernarrative"`
	PCSCode                    *string     `json:"pcscode"`

	RenterName             *string    `json:"rentername"`
	RenterPhone            *string    `json:"renterphone"`
	RenterEmail            *string    `json:"renteremail"`
	RentalAgreement        *bool      `json:"rentalagreement"`
	RANumber               *string    `json:"ranumber"`
	DailyRent              *Money     `json:"dailyrent"`
	OpenAgreementDate      *time.Time `json:"openagreementdate"`
	ClosedAgreementDate    *time.Time `json:"closedagreementdate"`
	ReportBeforeRentalDate *time.Time `json:"reportbeforerentaldate"`
	ReportAfterRentalDate  *time.Time `json:"reportafterrentaldate"`
	StartRentalPeriodDate  *time.Time `json:"startrentalperioddate"`
	EndRentalPeriodDate    *time.Time `json:"endrentalperioddate"`
	PaymentMethod          *string    `json:"paymentmethod"`
	HCAdjuster             *string    `json:"hcadjuster"`
	HCAdjusterEmail        *string    `json:"hcadjusteremail"`
	AdjusterDiaryDate      *time.Time `json:"adjusterdiarydate"`
	PeerReviewDate         *time.Time `json:"peerreviewdate"`
	PeerReviewBy           *string    `json:"peerreviewby"`
	HandlingStartDate      *time.Time `json:"handlingstartdate"`
	Todo                   *string    `json:"todo"`
	InspectionDate         *time.Time `json:"inspectiondate"`
	EstimateDate           *time.Time `json:"estimatedate"`
	TotalLoss              *bool      `json:"totalloss"`
	InspNotNeeded          *bool      `json:"inspnotneeded"`
	EstimateAmount         *Money     `json:"estimateamount"`
	ACV                    *Money     `json:"acv"`
	DamageModifier         *float64   `json:"damagemodifier"`
	LaborHours             *float64   `json:"laborhours"`
	LossOfUseAmt           *Money     `json:"lossofuseamt"`
	DVAmt                  *Money     `json:"dv_amt"`
	SalvageQuote           *Money     `json:"salvagequote"`
	Towing                 *Money     `json:"towing"`
	Storage                *Money     `json:"storage"`
	DmgDepCollected        *Money     `json:"dmgdepcollected"`
	BodilyInjury           *Money     `json:"bodilyinjury"`
	Deductible             *Money     `json:"deductible"`
	Estimate               *bool      `json:"estimate"`
	LOU                    *bool      `json:"lou"`
	DV                     *bool      `json:"dv"`
	Demand                 *bool      `json:"demand"`
	Photos                 *bool      `json:"photos"`

	SettlementOffer           *Money     `json:"settlementoffer"`
	SettlementPD              *Money     `json:"settlement_pd"`
	SettlementSalvage         *Money     `json:"settlement_salvage"`
	SettlementLOU             *Money     `json:"settlement_lou"`
	SettlementDV              *Money     `json:"settlement_dv"`
	SettlementOther           *Money     `json:"settlement_other"`
	SettlementDeductible      *Money     `json:"settlement_deductible"`
	SettlementConfirmed       *time.Time `json:"settlementconfirmed"`
	DateClaimAmountAgreedWith *string    `json:"dateclaimamountagreedwith"`
	DateClaimAmountAgreed     *time.Time `json:"dateclaimamountagreed"`
	Supplement                *Money     `json:"supplement"`
	Supplement2               *Money     `json:"supplement2"`
	DemandOffer               *Money     `json:"demandoffer"`
	DemandAdminFee            *Money     `json:"demand_admin_fee"`
	DemandAppraisalFee        *Money     `json:"demand_appraisal_fee"`
	DemandDate                *time.Time `json:"demanddate"`
	SettlementTowing          *Money     `json:"settlementtowing"`
	SettlementStorage         *Money     `json:"settlementstorage"`
	SettDamageDeposit         *Money     `json:"settdamagedeposit"`
	ExGratisPayment           *Money     `json:"exgratispayment"`
	ExcessPayment             *Money     `json:"excesspayment"`
	AdministrativeFee         *Money     `json:"administrativefee"`
	AppraisalFee              *Money     `json:"appraisalfee"`

	LossType               *string    `json:"losstype"`
	DateOfLoss             *time.Time `json:"dateofloss"`
	DateOfLossToDate       *time.Time `json:"dateoflosstodate"`
	AccidentDate           *time.Time `json:"accidentdate"`
	LocationOfLossAddress  *string    `json:"locationoflossaddress"`
	LocationOfLossState    *string    `json:"locationoflossstate"`
	LocationOfLossZip      *string    `json:"locationoflosszip"`
	LocationOfLossCountry  *string    `json:"locationoflosscountry"`
	LocationOfLossCounty   *string    `json:"locationoflosscounty"`
	JurisdictionOfTheClaim *string    `json:"jurisdictionoftheclaim"`
	CauseOfLossCode1       *string    `json:"causeoflosscode1"`
	CauseOfLossCode2       *string    `json:"causeoflosscode2"`
	PoliceReportReceived   *bool      `json:"policereportreceived"`
	PoliceReportNumber     *string    `json:"policereportnumber"`
	PoliceReportDate       *time.Time `json:"policereportdate"`
	ReportingAgency        *string    `json:"reportingagency"`
	FireReportNumber       *string    `json:"firereportnumber"`
	FireReportReceived     *bool      `json:"firereportreceived"`
	FireReportingAgency    *string    `json:"firereportingagency"`
	FireReportDate         *time.Time `json:"firereportdate"`

	SubroReceivedDemand          *bool      `json:"subro_receiveddemand"`
	SubroEstimateAmount          *Money     `json:"subro_estimateamount"`
	SubroTotalLoss               *bool      `json:"subro_totalloss"`
	SubroACV                     *Money     `json:"subro_acv"`
	SubroContinuedRentalAmt      *Money     `json:"subro_continuedrentalamt"`
	SubroDVAmt                   *Money     `json:"subro_dv_amt"`
	SubroTowing                  *Money     `json:"subro_towing"`
	SubroStorage                 *Money     `json:"subro_storage"`
	SubroSalvageQuote            *Money     `json:"subro_salvagequote"`
	SubroBodilyInjury            *Money     `json:"subro_bodilyinjury"`
	SubroDemandAdminFee          *Money     `json:"subro_demand_admin_fee"`
	SubroDemandAppraisalFee      *Money     `json:"subro_demand_appraisal_fee"`
	SubroTotalDemand             *Money     `json:"subro_totaldemand"`
	DateSubrogation              *time.Time `json:"datesubrogation"`
	ProjectedRecovery            *Money     `json:"projectedrecovery"`
	LitigationStatus             *string    `json:"litigationstatus"`
	ReserveCategory              *string    `json:"reservecategory"`
	IndemnityReserve             *Money     `json:"indemnityreserve"`
	DefenceFeeReserve            *Money     `json:"defencefeereserve"`
	AdjusterFeeReserve           *Money     `json:"adjusterfeereserve"`
	TPAFeeReserve                *Money     `json:"tpafeereserve"`
	AttorneyCoverageFeeReserve   *Money     `json:"attorneycoveragefeereserve"`
	AttorneyMonitoringFeeReserve *Money     `json:"attorneymonitoringfeereserve"`
	OtherFeeReserve              *Money     `json:"otherfeereserve"`

	MedicareUSBodilyInjury                  *bool      `json:"medicareusbodilyinjury"`
	MedicareEligibilityCheckPerformance     *bool      `json:"medicareeligibilitycheckperformance"`
	MedicareOutcomeOfEligibilityStatusCheck *bool      `json:"medicareoutcomeofeligibilitystatuscheck"`
	MedicareConditionalPayments             *bool      `json:"medicareconditionalpayments"`
	MedicareMSPComplianceServices           *bool      `json:"medicaremspcomplianceservices"`
	Plan                                    *string    `json:"plan"`
	PatientName                             *string    `json:"patientname"`
	TreatmentType                           *string    `json:"treatmenttype"`
	CountryOfTreatment                      *string    `json:"countryoftreatment"`
	DateOfTreatment                         *time.Time `json:"dateoftreatment"`
	DateFeesPaid                            *time.Time `json:"datefeespaid"`
	BodyFunctionsOrStructuresAffected       *string    `json:"bodyfunctionsorstructuresaffected"`

	SalesRepName            *string      `json:"salesrepname"`
	ClaimType               *ClaimType   `json:"claimtype"`
	IsTPA                   *bool        `json:"istpa"`
	RecordDate              *time.Time   `json:"recorddate"`
	Locked                  *bool        `json:"locked"`
	VehType                 *VehicleType `json:"vehtype"`
	HCAdjID                 *AdjusterID  `json:"hc_adjid"`
	TeamLeaderAdjID         *AdjusterID  `json:"teamleader_adjid"`
	HCAssistantAdjuster     *string      `json:"hcassistantadjuster"`
	AssistAdjID             *AdjusterID  `json:"assist_adjid"`
	VirtualAsst             *string      `json:"virtualasst"`
	VirtualAsstID           *UserID      `json:"virtualasstid"`
	Appraiser               *string      `json:"appraiser"`
	AppraiserID             *AppraiserID `json:"appraiserid"`
	DateRptDue              *time.Time   `json:"daterptdue"`
	NextStatusDue           *time.Time   `json:"nextstatusdue"`
	AssistAdjusterDiaryDate *time.Time   `json:"assistadjusterdiarydate"`
	SettlementCalcPDSupd    *Money       `json:"settlementcalcpdsupd"`
}

// UnmarshalJSON accepts date-only, unzoned and offset-bearing timestamps.
// Unzoned values are UTC; date-only values are midnight UTC.
func (c *Claim) UnmarshalJSON(data []byte) error {
	type plain Claim
	var decoded plain
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	if err := normalizeDates(fields, claimDateFields); err != nil {
		return err
	}
	if err := normalizeClaimNumbers(fields); err != nil {
		return err
	}
	normalized, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(normalized, &decoded); err != nil {
		return err
	}
	*c = Claim(decoded)
	return nil
}

func normalizeClaimNumbers(fields map[string]json.RawMessage) error {
	// Hawk also sends incident numbers as integers. Quote the original
	// digits so identifiers never pass through floating point.
	if raw := fields["incident_number"]; len(raw) > 0 && raw[0] != '"' && string(raw) != "null" {
		if _, err := strconv.ParseInt(string(raw), 10, 64); err != nil {
			return fmt.Errorf("hawkeye: invalid incident_number: expected an integer or string")
		}
		fields["incident_number"] = json.RawMessage(strconv.Quote(string(raw)))
	}
	return normalizeMasterClaimNumber(fields)
}

// normalizeMasterClaimNumber accepts integer and legacy string representations.
// An empty string means no master claim, just like null or an absent field.
func normalizeMasterClaimNumber(fields map[string]json.RawMessage) error {
	raw, ok := fields["masterclaimnumber"]
	if !ok || string(raw) == "null" {
		return nil
	}
	text := string(raw)
	if len(raw) > 0 && raw[0] == '"' {
		if err := json.Unmarshal(raw, &text); err != nil {
			return fmt.Errorf("hawkeye: invalid master file number: %w", err)
		}
		if text == "" {
			fields["masterclaimnumber"] = json.RawMessage("null")
			return nil
		}
	}
	number, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return fmt.Errorf("hawkeye: invalid master file number: %w", err)
	}
	fields["masterclaimnumber"] = json.RawMessage(strconv.FormatInt(number, 10))
	return nil
}

var claimDateFields = []string{
	"datereceived", "datefileclosed", "policystartdate", "policyenddate",
	"initialpolicystartdate", "subpolicyinceptiondate", "subpolicyexpirydate",
	"liabilityaccepted", "liabilitydenied", "riskinceptiondate", "riskexpirydate",
	"openagreementdate", "closedagreementdate", "reportbeforerentaldate",
	"reportafterrentaldate", "startrentalperioddate", "endrentalperioddate",
	"adjusterdiarydate", "peerreviewdate", "handlingstartdate", "inspectiondate",
	"estimatedate", "settlementconfirmed", "dateclaimamountagreed", "demanddate",
	"dateofloss", "dateoflosstodate", "accidentdate", "policereportdate",
	"firereportdate", "datesubrogation", "dateoftreatment", "datefeespaid",
	"recorddate", "daterptdue", "nextstatusdue", "assistadjusterdiarydate",
}

type ClaimsService struct{ client *Client }

// Get retrieves a public file number on the client's selected access route.
// Invalid file number formats fail before HTTP. It never retries another route.
func (s *ClaimsService) Get(ctx context.Context, number FileNumber) (*Claim, error) {
	if err := number.Validate(); err != nil {
		return nil, err
	}
	var claim Claim
	if err := s.client.get(ctx, "/claims/"+number.String(), &claim); err != nil {
		return nil, err
	}
	return &claim, nil
}
