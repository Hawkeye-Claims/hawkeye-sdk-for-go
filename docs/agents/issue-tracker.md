# Issue tracker: GitHub

Specs and issues live in `Hawkeye-Claims/hawkeye-sdk-for-go`. Use `gh` from
the repository checkout. Publish a spec or issue with `gh issue create`.
Use native GitHub blocking relationships for dependencies.

## Issue operations

- Read: `gh issue view <number> --json number,title,body,labels,comments,author,createdAt,updatedAt`.
- List: `gh issue list --state open --limit 1000 --search 'sort:created-asc' --json number,title,body,labels,comments`.
- Comment: `gh issue comment <number> --body-file -`.
- Update labels: `gh issue edit <number> --add-label <label>` or `--remove-label <label>`.
- Close: `gh issue close <number> --comment "..."`.

If a query returns 1000 issues, split it into smaller creation-date ranges,
preserve the filters, deduplicate by issue number and present oldest first.
Use the paginated issues API if one day reaches the cap. Exclude pull requests
from the issue queue. Report incomplete results.

## Complete discussions

Before triaging or evaluating reporter activity, read the issue body and
labels and fetch every page of comments. List results can truncate discussions.

```sh
gh api --paginate 'repos/{owner}/{repo}/issues/<number>/comments?per_page=100' --jq '.[] | {id, author: .user.login, body, createdAt: .created_at, updatedAt: .updated_at}'
```

Report retrieval failures rather than assuming no activity.

**PRs as a request surface: no.**
