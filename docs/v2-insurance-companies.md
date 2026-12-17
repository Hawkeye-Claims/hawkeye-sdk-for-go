# V2 insurance companies

Import `github.com/Hawkeye-Claims/hawkeye-sdk-for-go/pkg/hawkeyesdk/v2`
as `hawkeye`. Construct a client with `hawkeye.New(token)`. Add
`hawkeye.WithAdminAccess(true)` to use admin routes. Both routes use the same
methods and result types.

## Browse

```go
companies, err := client.InsuranceCompanies.List(ctx, hawkeye.WithPageSize(50))
```

`List` collects every page in server order. Omit `WithPageSize` to use the
server default, or request 1 through 50 records per page. Results use the
existing `InsuranceCompany` model with `*InsuranceCompanyID` and `Name`.
The pointer preserves nullable IDs in legacy claim responses that share this model.

Cancellation, a repeated continuation token or any request failure returns an
error and no partial results. Empty results have length zero.

## Search

```go
suggestions, err := client.InsuranceCompanies.Search(ctx, "allianz",
    hawkeye.WithInsuranceCompanySearchLimit(3))
```

`Search` sends `q` and an optional `limit`, never pagination parameters.
Omit the limit for the server default of five suggestions. Explicit limits
must be 1 through 20. Blank queries and invalid limits return `ErrInvalidInput`
without sending a request.

Results retain the server's ranking. Each `InsuranceCompanySuggestion` has a
typed `InsuranceCompanyID`, `Name` and numeric `Probability`. These scores
remain separate from `APIError.Suggestions`, whose `Match` field is a string.
Use a returned ID in `InsuranceCompanySelection` when creating a claim.

Runnable examples are in
[`insurance_companies_example_test.go`](../pkg/hawkeyesdk/v2/insurance_companies_example_test.go).
