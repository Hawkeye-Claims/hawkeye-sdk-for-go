# Invoices

`client.Invoices.List` and `client.Invoices.Get` work on both customer and admin
clients. Construct an admin client with `WithAdminAccess(true)` to select
`/admin/invoices`; the default uses `/client/invoices`. Access errors never
trigger a retry on the other route.

```go
invoices, err := client.Invoices.List(ctx,
    hawkeye.WithInvoiceCustomerID(hawkeye.CustomerID(10004)),
    hawkeye.WithInvoiceBranchID(hawkeye.CustomerID(10005)),
    hawkeye.WithPageSize(50),
)
if err != nil {
    return err
}
for _, invoice := range invoices {
    if invoice.OpenBalance != nil {
        fmt.Println(invoice.ID, invoice.OpenBalance.Cents())
    }
}

invoice, err := client.Invoices.Get(ctx, hawkeye.InvoiceID(202103906))
if err != nil {
    return err
}
if invoice.URL != nil {
    fmt.Println(*invoice.URL)
}
```

## Filters and pagination

Customer and branch filters are optional on both routes. Both identifiers use
`CustomerID`, including corporate branch IDs. Invoice lists do not accept or
send a file number filter. `InvoiceListOption` restricts options to this
operation. Repeated options use the last value.

`List` returns every matching `Invoice` in server order. It preserves filters
while following opaque continuation tokens. `WithPageSize` accepts 1 through 50;
omit it to use the server default. Nonpositive customer, branch or invoice IDs,
invalid page sizes and nil options return `ErrInvalidInput` before HTTP.

Empty results are an empty, non-nil slice. Cancellation, later-page failures,
decode errors and repeated tokens return nil results, never a partial list.
Repeated tokens match `ErrPagination`.

## Returned values

`InvoiceID` is distinct from the claim's nullable `*FileNumber`. Reading an
invoice preserves historical file numbers without validating their format.
`InvoiceTotal`, `PaidAmount` and `OpenBalance` use `*Money`: nil means missing or
null, while a non-nil zero means a recorded zero amount.

`InvoiceDate`, `DueDate`, `LastPayDate` and `LastModified` use `*time.Time`.
Date-only values become midnight UTC. Unzoned timestamps use UTC and explicit
offsets are retained, following the SDK's date convention.

Admin fields `SalesRep`, `PaymentInfo`, `LastModified`, `HCAdjuster` and `URL`
are populated when returned and remain nil when absent or null. `URL` is an
available PDF link. The SDK does not download it.

`Get` returns `ErrNotFound` for a missing or inaccessible invoice and keeps
`ErrForbidden` distinct. Use `errors.As` with `*APIError` for HTTP status and API
diagnostics.

See `ExampleInvoicesService_List` and `ExampleInvoicesService_Get` for runnable
examples backed by local HTTP servers.
