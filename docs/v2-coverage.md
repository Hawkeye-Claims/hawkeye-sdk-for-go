# V2 operation audit

Audited for #20 against #7 and the Hawkeye OpenAPI 2.0.0 snapshot supplied for
integration. Contract source:
<https://hawkeye.g2it.co/api/v2/openapi.json>.
Snapshot SHA-256:
`605be86ef8ce995cdb77bf1f17ffbe1abe89db6c121d35417fb24696310ca70b`.

All 39 documented operations have representative public behavior tests:
19 Customer and 20 Admin, over 35 paths and eight resources. This is operation
coverage, not a statement that every possible server behavior is tested.
Tests use synthetic fixtures and local HTTP servers through public SDK methods.
They do not establish live server behavior or permissions.

## Contract to public tests

Paths below are relative to `/api/v2/client` or `/api/v2/admin`.
Each paired operation ID has a Customer and Admin test case. Test names refer
to files in [`pkg/hawkeyesdk/v2`](../pkg/hawkeyesdk/v2).
The final row exists only on Admin.

| Method and path | Customer operation ID | Admin operation ID | Public method | Representative test |
| --- | --- | --- | --- | --- |
| POST `/claims` | `clientCreateClaim` | `adminCreateClaim` | `Claims.Create` | `TestCreateClaimRoutesAndFields` |
| GET `/claims` | `clientListClaims` | `adminListClaims` | `Claims.List` | `TestClaimListCollectsFilteredPages` |
| GET `/claims/{filenumber}` | `clientGetClaim` | `adminGetClaim` | `Claims.Get` | `TestClaimCompleteExamples` |
| POST `/docfiles` | `clientCreateDocfile` | `adminCreateDocfile` | `Documents.Upload` | `TestDocumentUploadRoutesAndDefaults` |
| GET `/docfiles/{filenumber}` | `clientListDocfiles` | `adminListDocfiles` | `Documents.List` | `TestDocumentListAndGet` |
| GET `/docfiles/{filenumber}/{docfileid}` | `clientGetDocfile` | `adminGetDocfile` | `Documents.Get` | `TestDocumentListAndGet` |
| GET `/documentcategories` | `clientListDocumentCategories` | `adminListDocumentCategories` | `Documents.Categories` | `TestDocumentCategories` |
| POST `/logtrail` | `clientCreateLogtrail` | `adminCreateLogtrail` | `LogTrails.Create` | `TestLogTrailsCreate` |
| GET `/logtrail/{filenumber}` | `clientListLogtrail` | `adminListLogtrail` | `LogTrails.List` | `TestLogTrailsGetAndList` |
| GET `/logtrail/{filenumber}/{logtrailid}` | `clientGetLogtrail` | `adminGetLogtrail` | `LogTrails.Get` | `TestLogTrailsGetAndList` |
| POST `/entities` | `clientCreateEntity` | `adminCreateEntity` | `Entities.Create` | `TestEntitiesCreateRoutesAndAttribution` |
| GET `/entities` | `clientListEntities` | `adminListEntities` | `Entities.List` | `TestEntitiesListRoutesAndPagination` |
| GET `/entities/{entityid}` | `clientGetEntity` | `adminGetEntity` | `Entities.Get` | `TestEntitiesGetRoutesAndOptionalFields` |
| GET `/financials` | `clientListFinancials` | `adminListFinancials` | `Financials.List` | `TestFinancialListCollectsClaimPayments` |
| GET `/financials/{financialid}` | `clientGetFinancial` | `adminGetFinancial` | `Financials.Get` | `TestFinancialRoutes` |
| GET `/invoices` | `clientListInvoices` | `adminListInvoices` | `Invoices.List` | `TestInvoiceListRoutesAndPagination` |
| GET `/invoices/{invoiceid}` | `clientGetInvoice` | `adminGetInvoice` | `Invoices.Get` | `TestInvoiceRoutes` |
| GET `/inscompanies` | `clientInscompanies` | `adminInscompanies` | `InsuranceCompanies.List`, `Search` | `TestInsuranceCompaniesListCollectsPages`, `TestInsuranceCompaniesSearch` |
| GET `/users` | `clientListUsers` | `adminListUsers` | `Users.List` | `TestUsersListCollectsFilteredPages` |
| GET `/entities/{entityid}/claims` | Not documented | `adminListEntityClaims` | `Entities.Claims` | `TestEntitiesClaimsPagination` |

`documentcategories` is part of the Documents resource. Insurer browsing and
ranked search share one GET operation per access level, not two operations.

## Behavior audit

| Concern | Evidence |
| --- | --- |
| Access, bearer auth, custom HTTP client, production/QA/local/custom endpoints | Route tests above; `TestConstructionAndInjectedTransport`; `TestInvalidOptionsAndIdentifiers` |
| Separate concurrent clients | `TestConcurrentClientsKeepConfigurationSeparate` |
| Complete claim example and schema-only fields, Admin optional fields | `TestClaimCompleteExamples`; `TestClaimPreviouslyNullAndSchemaOnlyFields`; `TestSparseClaimAndNullVersusZero` |
| All-page collection, filter retention, opaque cursors, empty results | Representative list tests above and per-resource empty-result tests |
| Failed pages, cancellation, repeated cursors, no partial results | `TestClaimListDiscardsIncompleteResults`; `TestDocumentListIncompleteResults`; `TestLogTrailsPaginationFailures`; `TestEntityListsCompletionAndFailures`; `TestFinancialListDiscardsIncompleteResults`; `TestInvoiceListCompletionAndFailures`; `TestInsuranceCompaniesListDiscardsIncompleteResults`; `TestUsersListDiscardsIncompleteResults` |
| Local validation without HTTP | Per-resource invalid-input tests, including route-specific options, nil options and page-size bounds |
| Typed API errors, forbidden versus missing, diagnostics, no alternate-route fallback | `TestAPIErrorsWithoutFallback`; per-resource error tests; `TestCreateClaimFailures` for insurer suggestions |
| Four per-request attribution headers, absent on subsequent writes | `TestCreateClaimUserIDDoesNotLeakBetweenRequests`; `TestDocumentUploadAttribution`; `TestLogTrailsCreate`; `TestEntitiesCreateRoutesAndAttribution` |
| No write replay on redirects or dropped connections | `TestWriteRedirectsDoNotReplayAndPreserveReadRedirects`; `TestCreateClaimDroppedConnectionIsNotRetried`; `TestSupportingWritesAreNotReplayed` |
| File-number tokens, numeric/string conversion, local VIN rules | `TestFileNumberConversions`; `TestExtractFileNumbers`; `TestVINValidation` |
| Cents, signed rounding, arithmetic overflow and invalid operations | `TestMoneyDecimalAndWireFormat`; `TestMoneyArithmetic`; financial read and upload HTTP tests |
| Nullable amounts, zero, dates and offsets | Financial and invoice nullable tests; claim date tests; document and log list/detail fixtures |
| Both upload sources, limits, visibility and Admin metadata | `TestDocumentUploadRoutesAndDefaults`; `TestDocumentUploadLocalValidation` |
| Claim customer/branch selection and independent closed/test flags | `TestCreateClaimCustomerSelection`; `TestCreateClaimInvalidInputSendsNoRequest`; `TestClaimListDefaultsAndIndependentFlags` |
| Log notifications, Admin hours, calendar dates | `TestLogTrailsCreate`; `TestLogTrailsInvalidInputIsLocal`; `TestLogTrailsGetAndList` |
| Customer linked entities, Admin master search and reverse links | `TestEntitiesListRoutesAndPagination`; `TestEntitiesClaimsPagination`; `TestEntitiesRejectInvalidInputBeforeHTTP` |
| Ranked insurer probabilities separate from error suggestions | `TestInsuranceCompaniesSearch`; `TestInsuranceCompaniesSearchFailures`; `TestCreateClaimFailures` |
| Route-specific user filters and blocked defaults | `TestUsersListCollectsFilteredPages`; `TestUsersListDefaultsAndEmptyResults`; `TestUsersListRejectsInvalidOptionsBeforeHTTP` |

The integration audit added supporting-write replay tests and concurrent-client
isolation coverage. Existing endpoint tests remain the primary contract evidence;
there is no second 39-operation smoke suite.

## Examples and compatibility

`ExampleNew_migration` imports both versions, makes a v1 read and demonstrates
v2 Customer/Admin setup, file-number parsing, all-page lists, Money arithmetic
and typed errors. Resource examples compile attributed claim, document, log and
entity writes. The [migration guide](v2-migration.md) explains differences.

Set up the [contributor prerequisites](../README.md#contributor-prerequisites),
then run `task ci` without credentials. It checks formatting and vet, runs the
existing v1 suite and v2 suite with race detection, runs executable examples
and builds every package. The Worktrunk pre-merge hook runs the same task.

Integration result: `task ci` passed. Both package suites passed with race
detection, including the dual-version example and new replay/isolation tests.
Formatting, vet and the all-package build passed. No live credentials or
live Hawk requests were used.

## Limits of the audit

Upload attribution is an SDK header capability; server support is unconfirmed
and absent from the snapshot's upload parameters. No test claims otherwise.
Visibility, notification and date-filter meaning are documented server rules.
Local tests verify the SDK's wire behavior, not the server's implementation.
UTC interpretation of unzoned timestamps is an explicit SDK convention.
