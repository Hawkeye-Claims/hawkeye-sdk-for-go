# Hawkeye v2

Import v2 alongside the existing v1 package. All 39 documented Customer and Admin
operations across eight resources are supported.
Start with the [migration guide](../../../docs/v2-migration.md) for version
differences and attributed writes. The [operation audit](../../../docs/v2-coverage.md)
maps the OpenAPI contract to public HTTP tests.
See [Log trails](logtrails.md) for notification defaults, Admin hours and date
filters, and [Invoices](invoices.md) for invoice usage.

```go
import (
    "context"
    "errors"
    "log"

    hawkeye "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk/v2"
)

client, err := hawkeye.New(token)
if err != nil {
    log.Fatal(err)
}
payment, err := client.Financials.Get(context.Background(), hawkeye.FinancialID(42))
if errors.Is(err, hawkeye.ErrNotFound) {
    // Missing or inaccessible under this route.
}
if err != nil {
    var apiErr *hawkeye.APIError
    if errors.As(err, &apiErr) {
        log.Printf("HTTP %d: %s; hint: %s", apiErr.StatusCode, apiErr.Message, apiErr.Hint)
    }
    log.Fatal(err)
}
if payment.Amount != nil {
    log.Printf("%d cents; outbound: %t", payment.Amount.Cents(), payment.Outbound)
}
```

## Client settings

`New(token)` defaults to production customer access at
`https://hawkeye.g2it.co/api/v2/client`. Construct a separate admin client with
`hawkeye.New(token, hawkeye.WithAdminAccess(true))`. Both use `Financials.Get`.
Admin responses also populate `BillingCode`, `User` and `Memo`. A forbidden
response never retries the customer route, or vice versa.

Use `WithEnvironment(hawkeye.QA)` or `WithEnvironment(hawkeye.Local)` for the
documented QA and localhost servers. Use `WithBaseURL("https://example.test/api/v2")`
for a custom API root, without an access prefix. Custom URLs and explicit
environments are mutually exclusive, regardless of option order.

Use `WithHTTPClient(httpClient)` to inject a transport and timeouts. Construction
copies the HTTP client settings but shares its transport and cookie jar. Do not
mutate those shared objects while requests run. The default timeout is 30 seconds.
Connection settings have no runtime setters. Pass a caller context to every call
for cancellation and deadlines.

`errors.Is` supports `ErrAPI`, `ErrUnauthorized`, `ErrForbidden`, `ErrNotFound`
and `ErrInvalidInput`. `errors.As` exposes status, API code, message, hint and
suggestions through `*APIError`. Transport and cancellation errors remain wrapped
by the HTTP client and support their normal error matching.

Writes do not follow redirects, including 307 and 308 responses that could replay
the submission. Redirect responses return an `*APIError` with the original status
and any API diagnostics. Reads retain the configured HTTP client's redirect behavior.

## Amounts and dates

`Money` is signed int64 cents. `Money(123)` means 1.23 major units.
`ParseMoney("1.235")` returns 124 cents. JSON reads and writes numeric major
units without binary floats. `*Money` preserves null separately from recorded
zero. A plain `Money` rejects JSON null rather than silently converting it to zero.

`Add` and `Subtract` accept another Money. `Multiply`, `Divide` and `Percentage`
accept decimal strings, including JSON exponent notation. For example,
`Money(100).Percentage("7.5")` returns 8 cents. Each operation rounds once,
half away from zero. Invalid decimal arithmetic, overflow and division by zero
return `ErrInvalidArithmetic`, `ErrOverflow` and `ErrDivisionByZero`, respectively.
Decimal input is limited to 256 characters and exponents between -1000 and 1000.
Money carries neither currency nor direction. No currency conversion is performed.
Use `Outbound` and `IndemnityPayment` independently of the amount's sign.

`FileNumber` is separate from `FinancialID`. Nullable file numbers remain nil.
Reading financial records does not validate legacy file number formats.
Dates use `*time.Time`. Date-only input is midnight UTC. Timezone-free timestamps
are interpreted as UTC, not machine-local time. Offset-bearing timestamps retain
their recorded offset. Null dates remain nil; malformed dates return a decode error.

## Claim details

```go
number, err := hawkeye.ParseFileNumber("26110045")
if err != nil {
    return err
}
claim, err := client.Claims.Get(ctx, number)
if err != nil {
    return err
}
fmt.Println(claim.FileNumber, claim.ID)
if claim.EstimateAmount != nil {
    fmt.Println(claim.EstimateAmount.Cents())
}
```

Both access levels use `Claims.Get` and return the same `Claim`. Customer access
uses `/client/claims/{filenumber}`; admin access uses `/admin/claims/{filenumber}`.
The model includes every field in both complete detail examples and both schemas,
including renter phone and email and the 18 admin staffing/control fields.
Admin-only fields such as `Locked`, `HCAdjID` and `RecordDate` are pointers.
Nil means absent or null, not false or zero. Newly created claims can have
most detail fields unset. Unknown response fields are ignored.

`ClaimID` is the internal record identifier. `FileNumber` is the public reference
used in URLs and financial records. `MasterClaimNumber` is also a `*FileNumber`;
both integer and quoted integer references are accepted. Missing, blank or
unparseable master references decode as nil in detail and list responses.
This tolerance applies only to the optional link. The claim's own `FileNumber`
and `ClaimID` still decode independently. `ClientClaimNo` and `ClaimNumber` retain the
customer reference and insurer claim number as separate strings.

`ParseFileNumber`, `NewFileNumber`, `Validate`, `String` and `Int64` support
string/numeric round trips. Validation matches exactly `^2[0-9]11[0-9]{4}$`.
`Claims.Get` rejects invalid formats with `ErrInvalidInput` before sending HTTP.
Format does not establish existence or access. `ErrNotFound` means missing or
inaccessible on the selected route. No alternate access route is tried.
Response JSON decoding does not validate legacy file number formats.

`ExtractFileNumbers(text)` matches `\b2[0-9]11[0-9]{4}\b`. It keeps source order
and duplicates, never joins separated digits, and excludes references embedded
in longer numbers or ASCII words, including underscores. Boundaries use Go's
regular-expression ASCII word semantics.

`VehVIN` uses `*VIN`. `ParseVIN` and `VIN.Validate` run locally without network
calls. They accept 1 to 17 ASCII letters or digits, case-insensitively, excluding
I, O and Q. They reject whitespace, punctuation and non-ASCII characters without
trimming or changing case. Seventeen characters is recommended for modern VINs,
not required; short historical identifiers are accepted. Check digits, vehicle
existence, model year and manufacturer assignments are not checked. Response
decoding deliberately accepts historical values that fail these input checks.

All claim calendar dates and timestamps use `*time.Time`, with the same UTC
convention described above. For example, `2026-06-07` becomes midnight UTC,
`2026-06-07T14:22:11.123` becomes `2026-06-07T14:22:11.123Z`, and an explicit
`Z` or numeric offset retains its meaning. This is an SDK convention, not a
claim that the server recorded unzoned values in UTC. JSON marshaling of detail
models emits RFC3339 timestamps; these models are not create request bodies.

Monetary amounts such as `DailyRent`, `EstimateAmount`, settlement values and
reserves use `*Money`. `PercentCeded`, `DamageModifier` and `LaborHours` use
`*float64` because percentages, modifiers and hours are not currency.
`SettlementCalcPDSupd` uses `*Money` because Hawk returns a numeric amount
when the field is populated, despite the admin schema listing it as text.
`ReferToUnderwriters` is text, and `LocationID` is string-backed to retain
location codes such as `"NY"`, consistent with the existing API models.

## Named categories and claim values

`DocType`, `ClaimStatus`, `InsClaimStatus`, `VehicleType` and `ClaimType` are
named string types. Each has typed constants, `ParseX`, `String` and `IsKnown`.
Parsers ignore case and surrounding whitespace, returning a canonical constant
or an error matching `ErrInvalidInput`. `IsKnown` uses the same recognition
rules. `String` returns the stored text without changing it.

Claim detail uses `*ClaimStatus` for `Status`, `*InsClaimStatus` for
`InsClaimStatus`, `*VehicleType` for `VehType` and `*ClaimType` for `ClaimType`.
Claim summaries use the same two status types. Compare decoded values directly:

```go
if claim.Status != nil && *claim.Status == hawkeye.ClaimStatusClosed {
    fmt.Println("Claim closed")
}
```

Known JSON strings decode to canonical constants, even with different case or
surrounding whitespace. Unknown strings retain their exact text and remain
readable, so a new server value does not break response decoding. JSON output
and `String` use the stored string. Null or absent nullable fields stay nil.
Empty insurance status text, including whitespace, decodes to `InsClaimNone`,
not nil. Other empty strings stay empty.

Workflow status constants include `ClaimStatusFirstContact` and
`ClaimStatusClosed`. Insurance status constants include `InsClaimOpen`,
`InsClaimSettled`, `InsClaimProRata`, `InsClaimDenied`, `InsClaimCWP`,
`InsClaimDataOnly` and `InsClaimNone`. Status values use API capitalization,
such as `"Claim closed"`, `"Open"` and `"Settled Pro-Rata"`.
Vehicle constants are `VehicleTypeStandard` and `VehicleTypeExotic`.
Claim types are `ClaimTypeFleet`, `ClaimTypeInsurance`, `ClaimTypeEstimateOnly`
and `ClaimTypeDV`, with values `"fleet"`, `"ins"`, `"estimate_only"` and `"dv"`.

Document categories use `DocType` in `WithDocumentCategory`, `Document.Category`,
`DocumentUploadResult.Category` and `DocumentCategory.Name`. The 59 constants
retain every v1 `DocType.String()` label, including `DocTypeDefault`,
`DocTypeFirstReport`, `DocTypeAOB`, `DocTypePOA` and `DocTypePoliceReport`.
Omitting the upload category still lets the server choose its default.
`WithDocumentCategory(hawkeye.DocTypePoliceReport)` works for uploads and lists.
Custom categories do not need SDK recognition:

```go
category := hawkeye.DocType(categoryName)
documents, err := client.Documents.List(ctx, number,
    hawkeye.WithDocumentCategory(category))
```

The list filter still rejects blank categories. `WithDocumentCategorySearch`
continues to accept a plain string for partial name matching.

## Claim search

```go
claims, err := client.Claims.List(ctx,
    hawkeye.WithClaimCustomerID(10004),
    hawkeye.WithClaimInsurerID(236),
    hawkeye.WithClaimPolicyNumber("POL-123"),
    hawkeye.WithPageSize(50),
)
if err != nil {
    return err
}
for _, claim := range claims {
    fmt.Println(claim.FileNumber)
}
```

`Claims.List` returns all matching `[]ClaimSummary` in server order, not just
the first page. It retains filters and opaque continuation tokens. Omit
`WithPageSize` for the server default, or request 1 through 50 records per page.
An empty search succeeds with an empty, non-nil slice. Cancellation, HTTP or
decoding errors and repeated tokens return nil results, never a partial list.
Use `errors.Is(err, hawkeye.ErrPagination)` to identify repeated tokens.

Both routes default to open claims. `WithClaimInactive(true)` includes closed
claims. On an admin client, `WithClaimTestFiles(true)` includes test files
independently of closed claims. Customer clients reject test file selection
before HTTP, including an explicit false value.

Options are restricted to this operation through `ClaimListOption`.
Use `WithClaimBranchID` with a `CustomerID` for corporate branches.
Other filters are `WithClaimInsurerName`, `WithClaimInsuredName`,
`WithClaimClaimantName`, `WithClaimVIN`, `WithClaimFileNumber` and
`WithClaimClientReference`. Insurer ID and exact name are alternative selectors;
the last selector wins. Repeated options otherwise use the last value too.
Invalid IDs, file numbers, VINs, empty text filters and page sizes fail locally.

`WithClaimLossDateRange(from, to)` filters loss dates inclusively. Supply
`time.Time` values; the SDK sends each local calendar date as `YYYY-MM-DD`,
ignoring the time of day. Zero dates and reversed ranges fail before HTTP.
The list sends `vin` and `insurancecompaniesid` filters, not the detail/create
field names `vehvin` and `inscompaniesid`.

`ClaimSummary` is distinct from `Claim`. It preserves nullable estimates through
`*Money`, uses `*time.Time` for dates, and accepts historical VINs on responses.
See `ExampleClaimsService_List` for a runnable, paginated usage example.

## Claim financials

```go
payments, err := client.Financials.List(ctx, number, hawkeye.WithPageSize(50))
if err != nil {
    return err
}
for _, payment := range payments {
    if payment.Amount != nil {
        fmt.Println(payment.ID, payment.Amount.Cents(), payment.Outbound)
    }
}
```

`Financials.List` requires a valid `FileNumber` on both access routes and
retains it across every page. It returns all `[]Financial` in server order,
using the same model as `Financials.Get`. Admin responses can populate
`BillingCode`, `User` and `Memo`. Nullable amounts stay nil; recorded zero
stays a non-nil `*Money`. Neither `Outbound` nor `IndemnityPayment` changes
the recorded amount's sign.

`FinancialListOption` accepts `WithPageSize(1)` through `WithPageSize(50)`.
Omit it for the server default. Invalid file numbers, nil options and invalid
page sizes fail before HTTP. Empty lists return a non-nil empty slice.
Cancellation, HTTP or decoding errors and repeated continuation tokens return
nil results rather than partial payments. Repeated tokens match `ErrPagination`.
See `ExampleFinancialsService_List` for a runnable, paginated example.

## Users

```go
users, err := client.Users.List(ctx,
    hawkeye.WithUserCustomerID(10004),
    hawkeye.WithUserBranchID(hawkeye.CustomerID(10005)),
    hawkeye.WithPageSize(50),
)
if err != nil {
    return err
}
```

`Users.List` collects all pages in server order on `/client/users` or
`/admin/users`. Filters and opaque continuation tokens survive each page.
Blocked users are excluded by default. Use `WithUserBlocked(true)` to include
them, or `WithUserBlocked(false)` to exclude them explicitly.

Both routes accept `WithUserCustomerID`. Only Customer access accepts
`WithUserBranchID`, whose ID is a `CustomerID`. Admin clients reject branch
filters locally. Customer scope is enforced by the server. Invalid IDs, nil
options and page sizes outside 1 through 50 return `ErrInvalidInput` before HTTP.
Options are sealed through `UserListOption`; claim filters and write options
cannot be passed to this list. Repeated options use the last value.

An empty result is a non-nil empty slice. Cancellation, HTTP and decoding errors,
and repeated continuation tokens return nil rather than incomplete results.
Repeated tokens match `ErrPagination`.

Each `User.ID` is a `UserID` decoded from `userid`, not a customer or branch ID.
Pass it directly to `WithUserID(user.ID)` on supported writes such as
`Claims.Create` to send `X-Hawk-User-ID`. Listing does not set attribution on
later requests; the caller chooses a user for each write, and the server checks
permissions. Nullable names, role and email remain pointers. `User.Client`
preserves the Admin-only customer name and is nil when absent or null.

See `ExampleUsersService_List` for paginated Customer usage and
`ExampleUsersService_List_attribution` for Admin lookup and write attribution.

## Entities

```go
created, err := client.Entities.Create(ctx, hawkeye.EntityCreate{
    FileNumber: 26110045,
    Name:       "Synthetic Shop",
    Category:   "body shop",
}, hawkeye.WithUserID(42))
if err != nil {
    return err
}
entity, err := client.Entities.Get(ctx, created.ID)
if err != nil {
    return err
}
fmt.Println(entity.Name)

entities, err := client.Entities.List(ctx,
    hawkeye.WithEntityFileNumber(26110045),
    hawkeye.WithEntityCategory("body shop"),
    hawkeye.WithPageSize(50),
)
if err != nil {
    return err
}
fmt.Println(len(entities))
```

`Entities.Create` requires a valid `FileNumber`, nonblank name and category.
Optional contact, payee and tax ID fields use string pointers. Nil fields are
omitted; a pointer to an empty string sends an explicit empty value.
The typed acknowledgment is separate from the input and detail record.
`WithUserID` is shared with claim creation and applies only to that write.
Omitting it on the next call sends no attribution header. Invalid user IDs fail
locally. Creates are never retried.

Customer lists require `WithEntityFileNumber`. Admin lists may omit it to browse
master records, and accept `WithEntityName` for the API's `q` search.
Both routes accept `WithEntityCategory`. On a master search this matches entities
with a claim link in that role. Customer clients reject name searches locally.
Options are sealed to the operations that accept them.

`Entities.Get(ctx, EntityID)` returns a master entity. Claim-linked list rows may
also populate `FileNumber`, `Category` and `ContactName`; these are pointers
because master records omit them. Contact fields also remain nil when absent or
null. A customer can retrieve only entities linked to claims in its token scope.
Missing or inaccessible records return `ErrNotFound`; forbidden records return
`ErrForbidden`. No alternate route is tried.

For an admin client, `admin.Entities.Claims(ctx, entity.ID,
hawkeye.WithEntityCategory("Renter"), hawkeye.WithPageSize(50))` returns all
`EntityClaim` links, with file number, nullable category and nullable contact name.
Customer clients reject this operation before HTTP.

Both list methods collect every page in server order, retaining filters and
opaque tokens. Empty results are non-nil slices. Cancellation, failed pages,
malformed responses and repeated tokens return nil, never partial results.
Page sizes must be 1 through 50. Entity IDs must be positive; file numbers follow
the same validation as claim operations. See `entities_example_test.go` for
runnable create, list, detail and reverse lookup examples.

## Tests

Run `task ci` at the repository root. Public client tests use local HTTP servers
and injected transports, with no credentials or live API calls. The same task
runs the existing v1 tests and compiles a dual-version example.
