# Contributing to reclaimdev

Thanks for helping. Bug reports, new targets and fixes are all welcome.

## Before you start

- For a bug, open an issue with the [bug report form](https://github.com/Mayanknishad9/reclaimdev/issues/new?template=bug.yml).
- For a new cache or build folder, open an issue with the [new target form](https://github.com/Mayanknishad9/reclaimdev/issues/new?template=new-target.yml), or send the pull request directly.
- For anything larger, open an issue first so we can agree on the approach.
- For a security problem, follow [SECURITY.md](SECURITY.md) instead.

## Build and test

You need Go 1.25 or later.

```sh
git clone https://github.com/Mayanknishad9/reclaimdev
cd reclaimdev
go build .
go vet ./...
go test ./...
```

CI runs `go vet` and `go test` on Windows, macOS and Linux. Please run both before you push.

While developing, only run `scan`, `clean --dry-run` and `compact --dry-run` against your real machine. Tests that delete files must work inside `t.TempDir()`.

## Add a target

A cache target is one entry in a small file in [`internal/targets`](internal/targets), grouped by ecosystem (`node.go`, `python.go`, `golang.go` and so on):

```go
{Name: "npm", Kind: "cache", Clean: []string{"npm", "cache", "clean", "--force"}, Paths: func() []string {
	return []string{first(os.Getenv("npm_config_cache"), byOS(
		filepath.Join(os.Getenv("LOCALAPPDATA"), "npm-cache"),
		filepath.Join(home(), ".npm"),
		filepath.Join(home(), ".npm")))}
}},
```

- `Name` is what users pass to `clean`. Use the tool's name in lower case.
- `Kind` is `cache`, or `model` for model weights. Models are never part of `all-caches`.
- `Paths` returns the candidate folders. Honour the tool's documented environment variable first, then fall back to the default for each OS with `byOS(windows, darwin, other)`. Missing folders are skipped.
- `Clean` is the tool's own clean command, if it has one. It runs only when the tool is on `PATH`. Leave it out to remove the folder instead.

If you add a new file, add its slice to `All()` in [`internal/targets/targets.go`](internal/targets/targets.go). Then:

1. Add a row for the environment variable to `TestEnvOverrides` in [`internal/targets/targets_test.go`](internal/targets/targets_test.go).
2. Add the target to the tables in [README.md](README.md#what-it-finds).
3. Link the tool's documentation for the cache location and clean command in your pull request.

## Commits and pull requests

- Keep each pull request to one change.
- Use a short, imperative subject line, for example `targets: add bun cache`.
- Sign off every commit to certify the [Developer Certificate of Origin](https://developercertificate.org/):

  ```sh
  git commit -s -m "targets: add bun cache"
  ```

  This adds a `Signed-off-by: Your Name <you@example.com>` line. To sign off commits you already made, run `git rebase --signoff origin/master`.

By contributing, you agree that your contributions are licensed under the [MIT License](LICENSE).
