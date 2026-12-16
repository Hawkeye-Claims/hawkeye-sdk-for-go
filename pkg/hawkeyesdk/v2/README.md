# Hawkeye v2

Import v2 alongside the existing v1 package. This first slice supports financial
detail reads. Other v2 operations are not implemented yet.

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

## Tests

Run `task ci` at the repository root. Public client tests use local HTTP servers
and injected transports, with no credentials or live API calls. The same task
runs the existing v1 tests and compiles a dual-version example.
