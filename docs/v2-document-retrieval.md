# Retrieve v2 documents

Use `client.Documents` with either Customer access, the default, or
`WithAdminAccess(true)`. The SDK never retries on the other access route.

```go
categories, err := client.Documents.Categories(ctx,
    hawkeye.WithDocumentCategorySearch("police"))

documents, err := client.Documents.List(ctx, hawkeye.FileNumber(26110045),
    hawkeye.WithDocumentCategory("Police Report"),
    hawkeye.WithDocumentDateFrom(from),
    hawkeye.WithDocumentDateTo(to),
    hawkeye.WithPageSize(50))

document, err := client.Documents.Get(ctx,
    hawkeye.FileNumber(26110045), hawkeye.DocumentID(73531))
```

Check each call's error before using its result. Omit the category search option
to browse all categories. Category lookup makes one request and never paginates.
Category names can also be used with `WithDocumentCategory` during upload.

`List` collects all pages in server order, preserving category and date filters.
Page size must be 1 through 50. Either date bound may be omitted. Bounds include
the specified calendar dates on `dateadded`. Each value's location determines
its date; times of day are ignored. Invalid file numbers, bounds, IDs and options
fail locally without sending requests.

Cancellation, repeated continuation tokens and later-page failures return an
error and no partial list. Empty lists return an empty slice.

The server determines visibility. Customer reads return documents visible to
that customer. Admin lists include all non-archived documents, including hidden
ones. The SDK does not filter the response itself.

`Get` returns metadata and `URL`. It does not fetch binary content. Optional
`VisibleToClient`, `ReferenceNumber` and `Amount` pointers preserve missing values
separately from false, empty text and zero. Amounts use `Money`, in signed cents.
Nullable category, user and notes fields are pointers too. `DateAdded` accepts
offset-bearing timestamps and interprets unzoned timestamps as UTC.

Use `errors.Is(err, hawkeye.ErrNotFound)` for missing or inaccessible records and
`hawkeye.ErrForbidden` for forbidden access. Use `errors.As` with
`*hawkeye.APIError` for server diagnostics.

Runnable examples for all three methods are in
[`documents_example_test.go`](../pkg/hawkeyesdk/v2/documents_example_test.go).
