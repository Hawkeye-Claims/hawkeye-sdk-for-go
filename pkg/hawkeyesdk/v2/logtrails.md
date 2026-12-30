# Log trails

Use `client.LogTrails` on either Customer or Admin clients. The client selects
`/client/logtrail` or `/admin/logtrail`; methods never probe the other route.

```go
created, err := client.LogTrails.Create(ctx, hawkeye.CreateLogTrailInput{
    FileNumber: 26110045,
    Activity:   "Reviewed estimate",
}, hawkeye.WithUserID(42))
if err != nil {
    return err
}
entry, err := client.LogTrails.Get(ctx, 26110045, created.ID)
```

Creation requires a valid `FileNumber` and nonblank activity. Omit `Date` to let
the server choose today. Supplied dates use `YYYY-MM-DD` in their own location,
ignoring the time of day. Future dates are rejected locally against today's date
in that location; the server also validates against its calendar. Creates are
sent once, without implicit retries. The result is an acknowledgment with
`ID`, `Message`, `Error` and `Success`, not a full log entry.

Customer creates always notify the claim's HC adjuster when an email is on file.
Admin creates default to no notification. Only Admin accepts
`WithLogTrailNotifyAdjuster(bool)` and `WithLogTrailHours(float64)`, including
explicit `false` and zero. Hours must be finite and nonnegative; they are not
`Money`. Omitted options preserve server defaults.

`WithUserID` supplies `X-Hawk-User-ID` for one create only. Omitting it on the next
call sends no attribution header. Nonpositive IDs fail before any request.

```go
entries, err := client.LogTrails.List(ctx, 26110045,
    hawkeye.WithLogTrailUser("API User"),
    hawkeye.WithLogTrailDateRange(from, to),
    hawkeye.WithPageSize(50),
)
```

By default, `List` collects every page in server order and retains all filters across opaque
continuation tokens. Page size is 1 through 50. Cancellation, a later-page error
or a repeated token returns an error and no partial list.

`WithLogTrailPageLimit(n)` stops after at most `n` pages. The limit must be
positive. To request only the most recently added Admin entry, use:

```go
entries, err := client.LogTrails.List(ctx, 26110045,
    hawkeye.WithPageSize(1), hawkeye.WithLogTrailPageLimit(1),
)
```

The user filter matches a case-insensitive substring of the creator's name.
Date bounds are inclusive calendar dates. A zero bound leaves that side open;
at least one bound is required when specifying a date range. Customer date
filters use the activity's `Date`. Admin date filters use `DateAdded`, when
the entry was written, which can differ from the activity date.

Entries preserve nullable dates, activity and user. Admin responses also
preserve nullable email, date added and logged hours, including recorded zero.
Date-only and unzoned timestamps decode as UTC; offset-bearing timestamps
retain their offsets. See `logtrails_example_test.go` for runnable examples.
