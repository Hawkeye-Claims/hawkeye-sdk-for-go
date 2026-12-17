# Migrating from v1 to v2

Keep v1 for existing workflows. Import v2 when migrating a workflow; it is a
separate package in the same module, not a replacement for the v1 import.
No v1 methods or models have changed.

```go
import (
    v1 "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk"
    hawkeye "github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk/v2"
)
```

## Choose access when constructing the client

```go
legacy := v1.NewHawkeyeClient(token)
customer, err := hawkeye.New(token)
admin, err := hawkeye.New(adminToken, hawkeye.WithAdminAccess(true))
```

Handle each constructor error before using its client. A token alone selects
production Customer access, never Admin. Both clients expose the same services
and models. `WithAdminAccess(true)` selects `/admin` for every resource.
The server decides permissions; the SDK never probes or retries another route.
Missing or inaccessible records match `ErrNotFound`; forbidden access matches
`ErrForbidden`.

V1 exposes mutable `BaseUrl` and `HTTPClient` settings. V2 takes
`WithBaseURL` and `WithHTTPClient` at construction and has no connection setters.
Pass a custom API root such as `https://example.test/api/v2`, without `/client`
or `/admin`. `WithEnvironment(QA)` and `WithEnvironment(Local)` select the
documented servers. An explicit environment and a custom URL conflict, in
either option order. Invalid configuration returns `ErrInvalidInput` locally.
Separate clients retain separate tokens, access and endpoints.

The HTTP client settings are copied; its transport and cookie jar are shared.
Do not mutate those shared objects during requests. The default timeout is
30 seconds. Every operation accepts a context.

## Replace resource calls one workflow at a time

| V1 call | V2 call |
| --- | --- |
| `Claims.GetSingleClaim` | `Claims.Get` |
| `Claims.GetClaims`, `Claims.GetAdminClaims` | `Claims.List`, with access selected on the client |
| `Claims.CreateClaim` | `Claims.Create` |
| `DocFiles.UploadFile` | `Documents.Upload` |
| `LogTrails.CreateLogTrail` | `LogTrails.Create` |
| `InsCompanies.GetInsuranceCompanies` | `InsuranceCompanies.List` for browsing, `Search` for ranked suggestions |

`Claims.UpdateClaim` and `LoggedTime.GetLoggedTime` remain v1-only. The v2
contract has no update, delete or standalone logged-time operation. Admin log
entries expose hours, but they do not replace the standalone v1 report.
V2 never falls back to v1.

V2 document categories are string-backed `DocType` values, not v1's integer
enum. Use `DocTypePoliceReport`, `DocTypeAOB` or another typed constant instead
of v1's uppercase constants. All 59 display labels match v1 exactly.
`WithDocumentCategory` accepts `DocType`; string literals still work, but string
variables need `DocType(name)` or `ParseDocType(name)`. Direct conversion accepts
custom server categories; parsing rejects unknown values with `ErrInvalidInput`.
Category search remains a plain partial-match string.

Claim `Status`, `InsClaimStatus`, `VehType` and `ClaimType` now use pointers to
named string types instead of `*string`. Claim summaries use the two status
types too. Use typed constants for comparisons and `.String()` when passing a
value to a string-only API. Known response strings normalize to canonical API
capitalization; unknown values retain their exact text. Missing/null fields
remain nil. Empty insurance status becomes `InsClaimNone`; null remains nil.
See [named value conventions](../pkg/hawkeyesdk/v2/README.md#named-categories-and-claim-values).

Claim detail is one `Claim` type with nullable Admin fields, not separate
Customer and Admin models. Lists return `ClaimSummary`; creates return a
separate acknowledgment. Do not send a detail model as a create request.
Admin claim creation requires `CustomerID`. Customer creation can select an
accessible corporate branch with `BranchID`; it cannot combine customer and
branch selectors. Insurer creation input accepts exactly one of name, ID or ID
list through `InsuranceCompanySelection`. Ambiguous selections can return
typed error suggestions for the caller to resolve, not automatic retries.

## Validate references and preserve dates

`FileNumber` is the public claim reference, not internal `ClaimID`, insurer
`ClaimNumber` or customer `ClientClaimNo`. Use `ParseFileNumber` or
`NewFileNumber`; `String` and `Int64` round-trip valid values. The accepted
format is `^2[0-9]11[0-9]{4}$`. Format does not prove existence.
`ExtractFileNumbers` extracts whole tokens in order, retaining duplicates.
It never joins separated digits and uses ASCII word boundaries.

VIN input accepts 1 to 17 ASCII letters or digits, excluding I, O and Q,
case-insensitively. It does not trim or normalize case. Seventeen characters
is recommended, not mandatory. There is no checksum, manufacturer or vehicle
existence check and no third-party request. Legacy response VINs and file
numbers remain readable even when they fail input validation.

V2 uses `time.Time`, with pointers for nullable response dates. Date-only
responses decode at midnight UTC. Unzoned timestamps decode as UTC by SDK
convention, not as a claim about the server's original timezone.
Explicit offsets retain their meaning. Invalid response dates fail decoding.

Claim creation requires a nonzero date at midnight in its own location and
sends `YYYY-MM-DD`. List date filters use each value's calendar date, ignoring
time of day. Log creation also ignores time of day; omitting its date lets
the server choose today. V1 log dates use `MM/DD/YYYY`; do not carry that
string format into v2. Customer log filters select activity date; Admin
filters select entry creation date. See [log trail rules](../pkg/hawkeyesdk/v2/logtrails.md).

## Budget for all-page lists

V2 lists fetch every page before returning, in server order. A single SDK call
can make many HTTP requests and retain a large result in memory. Narrow filters
and give the context a deadline. `WithPageSize(1)` through `WithPageSize(50)`
controls each request, not the total result count. Filters survive opaque
continuation tokens. Empty pages with a continuation token are not the end.
Cancellation, a failed or malformed page, or a repeated token returns nil
results and an error, never a complete-looking partial list.

Category lookup and ranked insurer `Search` make one request, not an all-page
list. Search probabilities are not the match labels in validation suggestions.

Claims default to open files. Admin test-file selection is independent of
closed-file selection. Customer entity lists require a file number; Admin
can search master entities and retrieve their claim links. User branch
filtering is Customer-only. Blocked users are excluded by default.

## Keep missing financial data separate from zero

V2 `Money` stores signed int64 cents, not binary floating-point major units.
`Money(123)` is 1.23 major units. `ParseMoney("1.235")` produces 124 cents.
JSON remains a number in major units. Parsing and arithmetic round fractional
cents half away from zero. Arithmetic reports overflow, invalid decimals
and division by zero rather than silently wrapping.

Nullable amounts use `*Money`. Nil means absent or null; a non-nil zero
means recorded zero. Do not replace nil with zero unless your application
explicitly wants that loss of information. Financial `Outbound` and
`IndemnityPayment` do not alter the amount's sign. Money has no currency;
keep currencies separate. Percentages, rates and hours are not Money.
Invoice PDF links are optional metadata; retrieving an invoice does not
download the PDF.

## Attribute each write explicitly

Look up a `UserID` through `Users.List` and pass `WithUserID(id)` on the request.
It sends `X-Hawk-User-ID`, not a JSON field or query parameter. The ID must be
positive. Selection is per request; listing users or attributing one write
does not change later requests. The server checks permissions.

All four SDK writes accept it:

```go
claim, err := client.Claims.Create(ctx, claimInput, hawkeye.WithUserID(userID))
document, err := client.Documents.Upload(ctx, uploadInput, hawkeye.WithUserID(userID))
entry, err := client.LogTrails.Create(ctx, logInput, hawkeye.WithUserID(userID))
entity, err := client.Entities.Create(ctx, entityInput, hawkeye.WithUserID(userID))
```

Handle each error before using its result or submitting dependent records.
The OpenAPI contract documents attribution for claim, log and entity creation.
Upload server support is unconfirmed. The SDK sends the header for uploads,
but that does not establish that the server records the chosen author.

Uploads require exactly one source: nonempty bytes up to 10 MiB decoded, or
a public HTTPS URL. Filenames must contain 1 to 255 Unicode characters and
cannot be blank. The SDK validates URLs locally without fetching the file;
the server fetches URL uploads. Document visibility defaults to true for
Customer and false for Admin. Explicit `WithDocumentVisibility` overrides it.
Admin accepts reference number and amount.

Customer log creation notifies the HC adjuster when an email is on file.
Admin creation defaults to no notification and can opt in or record hours.
These are server defaults, preserved by omitting optional fields.

Writes do not follow redirects or implicitly retry failed submissions.
A lost response can still mean the server created the record. Investigate
before manually retrying; the SDK does not promise idempotency.

## Handle typed errors and run examples

Use `errors.Is` for `ErrInvalidInput`, `ErrUnauthorized`, `ErrForbidden`,
`ErrNotFound`, `ErrAPI` and `ErrPagination`. Use `errors.As` with `*APIError`
for HTTP status, API code, message, hint and suggestions. Context and transport
errors retain normal Go error matching.

[ExampleNew_migration](../pkg/hawkeyesdk/v2/migration_example_test.go) runs both
versions against a local server and demonstrates setup, Admin selection,
file number parsing, all-page listing, cent arithmetic and typed errors.
The resource examples demonstrate attributed
[claims](../pkg/hawkeyesdk/v2/claim_create_example_test.go),
[uploads](../pkg/hawkeyesdk/v2/documents_upload_example_test.go),
[logs](../pkg/hawkeyesdk/v2/logtrails_example_test.go) and
[entities](../pkg/hawkeyesdk/v2/entities_example_test.go).

Set up the [contributor prerequisites](../README.md#contributor-prerequisites),
then run `task ci` from the repository root. It runs both versions' tests with race
detection, compiles the examples, checks formatting and vet, and builds all
packages. No live credentials are required.
