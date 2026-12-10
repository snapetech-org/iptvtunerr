# Current task: Resolve security findings and prepare v0.1.96 (2026-12-10)

- **Goal:** review open GitHub issues, remediate all active CodeQL/security findings, merge all open Dependabot PRs, publish a new stable release, and close resolved issues.
- **Repository:** `snapetech-org/iptvtunerr`, default branch `main`; local work is isolated in `/mnt/disks/scratch/iptvtunerr-issues-security-20261210`.
- **Findings:** GitHub has zero open issues, nine open Dependabot PRs, and eight open CodeQL alerts across workflow permissions, XML parsing, response headers, and browser DOM handling. Three other open PRs are not Dependabot changes.
- **Scope:** harden the flagged XML/header/DOM paths, scope workflow token permissions, route compatible workflows to hosted runners, repair release-channel dispatch inputs, curate notes for `v0.1.96`, merge the nine Dependabot PRs, and publish only after exact-head verification.
- **Assumptions:** `v0.1.95` is the latest stable release. The organization runner directive is authoritative; compatible GitHub-hosted runners are the default.
- **Status:** source and workflow changes are implemented; focused tests pass. Full `./scripts/verify` passed before the final documentation and release-note updates. No GitHub commits or PR merges have been made yet.
- **Next steps:** review and verify the final staged diff and release notes; commit and push the fixes; merge each Dependabot PR after checking mergeability and required checks; verify the exact `main` head, prepare the changelog, publish `v0.1.96`, inspect security alerts, then close any eligible issues with release links.
