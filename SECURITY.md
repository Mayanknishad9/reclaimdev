# Security policy

## Supported versions

Security fixes go into the latest release. Please upgrade before reporting.

## Reporting a vulnerability

Please do not open a public issue. Report it privately through a [GitHub security advisory](https://github.com/Mayanknishad9/reclaimdev/security/advisories/new).

Include the reclaimdev version (`reclaimdev version`), your OS, the command you ran and the steps to reproduce. You can expect a first reply within 7 days.

## Scope

reclaimdev deletes files, so treat any of these as a security issue:

- `clean` removing, or `compact` modifying, anything outside the folders documented in the README.
- Following a symbolic link or junction while sizing or deleting.
- Deleting without confirmation when `--yes` was not passed.
- Running a command other than the documented clean and compact commands.
