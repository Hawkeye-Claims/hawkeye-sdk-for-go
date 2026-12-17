package hawkeye_test

import (
	"encoding/json"
	"fmt"

	hawkeye "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk/v2"
)

func ExampleParseClaimStatus() {
	status, err := hawkeye.ParseClaimStatus(" CLAIM CLOSED ")
	if err != nil {
		panic(err)
	}
	fmt.Println(status == hawkeye.ClaimStatusClosed, status.String())
	// Output: true Claim closed
}

func ExampleInsClaimStatus() {
	var claim hawkeye.Claim
	if err := json.Unmarshal([]byte(`{"status":" inspected ","insclaimstatus":""}`), &claim); err != nil {
		panic(err)
	}
	if claim.Status != nil && *claim.Status == hawkeye.ClaimStatusInspected {
		fmt.Println("Inspected")
	}
	fmt.Println(*claim.InsClaimStatus == hawkeye.InsClaimNone)
	// Output:
	// Inspected
	// true
}
