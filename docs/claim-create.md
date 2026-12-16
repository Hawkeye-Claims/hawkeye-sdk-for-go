# Create a v2 claim

Use `client.Claims.Create(ctx, input, options...)`. It returns a
`*CreateClaimResponse` with the assigned `FileNumber`, message, error code and
success flag. This acknowledgment is not a claim detail record. Creation sends
one POST to the client's selected route without retries or a follow-up GET.

See the runnable [`Claims.Create` example](../pkg/hawkeyesdk/v2/claim_create_example_test.go).

1. Set `RenterName`, `InsCompaniesID`, `DateOfLoss`, `VehMake`, `VehModel` and
   `VehVIN`. Loss dates must be midnight in their own location. The request uses
   that location's calendar date as `YYYY-MM-DD`, without converting to UTC.
2. Select an insurer using exactly one field of `InsuranceCompanySelection`:
   `Name` for an exact name, `ID` for one positive `InsuranceCompanyID`, or `IDs`
   for a nonempty list of positive IDs.
3. Leave `CustomerID` and `BranchID` nil for the token's default customer.
   Corporate customers can supply either selector, not both. `BranchID` uses
   the existing `CustomerID` type. Clients constructed with
   `WithAdminAccess(true)` must supply `CustomerID`.
4. Pass `WithUserID(42)` to send optional `X-Hawk-User-ID` attribution. User IDs
   must be positive. The server decides whether the user and customer are accessible.

Optional input fields cover customer and insurer claim references, notes,
insured and policy details, renter contact details, vehicle location, year,
edition, color, plate and unit number. `VehYear` is a pointer so omission differs
from a supplied zero. VIN validation uses the package's local acceptance rules:
1–17 ASCII letters or digits, excluding I, O and Q, without check-digit lookup.

Invalid required fields, dates, VINs, selections and write options fail locally
with `ErrInvalidInput`. Use `errors.As(err, &apiErr)` with `var apiErr
*hawkeye.APIError` for server failures. Insurer ambiguity retains `Message`,
`Hint` and `Suggestions`, including suggested IDs and match kinds. A failed
write can have reached the server. Check its outcome before resubmitting.
