# Current task — proactive CVE and security remediation (2026-12-10)

## Goal

Audit current `main` for known vulnerabilities and security gaps beyond Dependabot, remediate confirmed exposure, add continuous coverage, verify, and deliver changes to GitHub. The original checkout has unrelated user edits; preserve them.

## Scope

- Review Go modules and binary-reachable Go vulnerabilities, web lockfile, Python support dependencies, vendored code, container bases, CI actions, GitHub security settings, and live security findings.
- Upgrade toolchains/dependencies to current patched versions where compatible; fix confirmed application and container vulnerabilities.
- Repair dormant security workflows and keep scheduled scans on compatible GitHub-hosted runners with minimal permissions.
- Record findings in the memory bank/security docs. The user's earlier delivery request also includes reviewing open issues, merging applicable Dependabot PRs, and cutting a release after security work is complete.

## Status

- Isolated worktree: `/mnt/disks/scratch/iptvtunerr-cve-20261210`, branch `codex/cve-remediation-20261210`; preserve the original checkout's edits to `memory-bank/current_task.md` and `memory-bank/work_breakdown.md`.
- Commit `8a260dd58bb450ac80aa67b25fa9fb0977d86ff2` is on GitHub `main`; it advances Go to 1.27.5 and patched modules, updates Debian 13 runtime bases, enables/fixes hosted security workflows and Dependabot coverage, enables secret scanning and push protection, and includes release/security documentation.
- Baseline OSV (Go/Python/vendor/npm), binary `govulncheck`, `npm audit`, and Gitleaks scans found no known dependency CVEs or secrets. The binary Go scan and Gitleaks workflows passed on the pushed commit. `govulncheck` source mode crashes in its bundled SSA parser; binary mode is used instead.
- GitHub's existing default CodeQL setup scans Go, JavaScript/TypeScript, Python, and Actions. A duplicate advanced-setup workflow failed because GitHub rejects its SARIF uploads while default setup is configured; it is removed in a follow-up. Default Actions and Python scans passed; Go and JS/TS jobs remain queued.
- Hosted Semgrep completed with 152 `p/default` matches. Source triage found the SQL reports are quoted SQLite identifiers or static migrations, process invocations use argument arrays without a shell, and reported redirects pass through `safeOIDCReturnTo`. The high-count response-write warnings include escaped HTML or non-HTML protocols. Remaining low-count patterns are being checked; no confirmed vulnerability has been found in this report yet.
- Trivy's built-image scan found fixable Debian 13 CVEs `CVE-2026-136270` (glibc) and `CVE-2026-124851` (zstd) because `apt-get install` left other base packages behind. The Docker build now upgrades available packages after `apt-get update`; a fresh hosted image scan must confirm the fix. Trivy's source/config job is still queued.
- GitHub currently has no open Dependabot, CodeQL, or secret-scanning alerts. Dependabot has created three update PRs; review/merge applicable updates only after compatibility checks.
- Full `./scripts/verify` passes after the image update and CodeQL workflow correction. Next: commit/push the follow-up, rerun hosted scans, inspect current GitHub issues and Dependabot PRs per the user's overall delivery request, then release and close applicable issues, clean the isolated worktree, and report retained outputs and scratch space.
