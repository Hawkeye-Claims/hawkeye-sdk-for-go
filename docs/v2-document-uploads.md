# V2 document uploads

Call `client.Documents.Upload` with a `DocumentUpload`. Set a validated
`FileNumber`, a filename of 1 to 255 Unicode characters, and exactly one source:

- `Bytes` contains nonempty file bytes, at most 10 MiB decoded. The SDK encodes
  standard Base64 in JSON. It does not send multipart data.
- `URL` contains a public HTTPS URL. The SDK rejects credentials, fragments,
  localhost and private or non-unicast IP literals. It does not resolve DNS or
  download content locally. The server checks reachability, size and media type.

Omit `WithDocumentCategory` to retain the API's `Uncategorized API Document`
category. Set a category using its name from the API category lookup.
`WithDocumentNotes` supplies free-text notes.

Uploads default to visible for Customer access and hidden for Admin access.
`WithDocumentVisibility(true)` or `WithDocumentVisibility(false)` overrides
either default.

Pass `hawkeye.WithUserID(42)`, the same option used by `Claims.Create`, to send
the optional `X-Hawk-User-ID` header for Customer or Admin uploads. IDs must be
positive. Omission sends no attribution header, and attribution applies only to
that request, not the JSON body or later calls.

The API's global create documentation describes this header, but the document
upload endpoint documentation omits it. The SDK can send the header; this does
not establish that the server accepts or honors it for uploads.

`WithDocumentReferenceNumber` and `WithDocumentAmount` require a client
constructed with `WithAdminAccess(true)`. Money uses cents, so
`hawkeye.Money(425000)` sends `4250.00`. Explicit zero amounts remain present.

The returned `DocumentUploadResult` is the upload acknowledgment. Its
`VisibleToClient` field decodes the creation response's `visibletoclient` key.
Metadata retrieval is a separate operation.

Uploads are not retried by the SDK. Use `errors.As` with `*hawkeye.APIError`
to inspect status, message and hint, including HTTP 413 for size, 415 for media,
and 504 for URL download timeouts. A timeout does not establish whether a write
completed; check the claim before manually retrying.

Runnable examples cover bytes and Admin URL uploads in
`pkg/hawkeyesdk/v2/documents_upload_example_test.go`.
