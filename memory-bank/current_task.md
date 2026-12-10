# Current task — security, Dependabot, and v0.1.97 release (2026-12-10)

## Goal

Review open GitHub issues and security findings, merge every Dependabot PR, fix
verified findings, publish a release, and close resolved issues.

## Status

- Completed. GitHub had zero open issues at review time, so no issue comments or
  closures were applicable.
- All nine open Dependabot PRs were merged. CodeQL and Dependabot currently show
  zero open alerts.
- Security hardening, hosted-runner routing, dependency fixes, release workflow
  repair, and release documentation are on GitHub `main`.
- `./scripts/verify` passed on the final source head with `defusedxml` installed
  in a task-scoped Python virtual environment. The hosted release verification
  and asset build also passed.
- GitHub release [`v0.1.97`](https://github.com/snapetech-org/iptvtunerr/releases/tag/v0.1.97)
  is published with platform binaries, `.deb`, `.rpm`, checksums, and tester ZIP
  assets. Docker publishing and Discord/Matrix announcements succeeded.
- PPA did not publish because the runner has no configured signing secret key;
  Snap rejected the expired store credentials. AUR, COPR, Chocolatey, and
  Winget succeeded. Record and resolve those credential blockers before the
  next release.
- A post-release fix enabled tester-bundle recovery dispatch; recovery run
  48565470103 built and attached tester assets successfully.

## Scope and assumptions

- Only Dependabot PRs were to be merged. Other open PRs remain for separate
  review.
- GitHub `main` is the delivery target. The GitLab branch mirror rejects
  non-fast-forward pushes and was not force-updated.
