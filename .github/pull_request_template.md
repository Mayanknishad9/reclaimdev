## What this changes

<!-- One or two sentences. Link the issue: Closes #123 -->

## Checklist

- [ ] `go vet ./...` and `go test ./...` pass
- [ ] Commits are signed off (`git commit -s`)
- [ ] New or changed targets have a test and a row in the README tables
- [ ] Tried only `scan`, `clean --dry-run` or `compact --dry-run` on a real machine; tests that delete use `t.TempDir()`
