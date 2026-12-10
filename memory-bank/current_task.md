# Current task — proactive CVE and security remediation (2026-12-10)

## Goal

Audit the current main branch for known vulnerabilities and security gaps beyond Dependabot, remediate confirmed exposure, add continuous coverage, verify, and deliver the changes to GitHub main.

## Scope

- Review Go modules and binary-reachable Go vulnerabilities, web lockfile, Python support dependencies, vendored code, container bases, CI actions, and GitHub security settings.
- Upgrade the Go toolchain and dependencies to current patched versions where compatible.
- Repair dormant security workflows and add recurring scans on GitHub-hosted runners with minimal permissions.
- Fix confirmed application security findings if scanners or source review identify any.
- Record findings in memory-bank and security docs; do not cut a release unless separately requested.

## Status

- Isolated worktree: `/mnt/disks/scratch/iptvtunerr-cve-20261210`, branch `codex/cve-remediation-20261210`, based on `taskgithub/main` at `b1b6424f57a255c04fce097e088e437c9519da91`.
- Original checkout has unrelated edits in `memory-bank/current_task.md` and `memory-bank/work_breakdown.md`; preserve them.
- Baseline GitHub Dependabot/CodeQL alerts, OSV scan (Go/Python/vendor/npm), binary `govulncheck`, and `npm audit` report no known open findings.
- `govulncheck` source mode crashes in its bundled Go parser on Go 1.27 syntax; binary mode succeeds with no vulnerabilities.
- Security workflow audit found Trivy, Semgrep, and Gitleaks dispatch jobs constrained to hosted runners while their inputs only offer `private`; scans are not runnable. Workflows are manual-only.
- Remediation prepared: Go 1.27.5, current Go module releases (including SQLite 1.64.0), Debian 13 container bases, least-runtime-package cleanup, Go/CodeQL/Trivy/Semgrep/Gitleaks automation, and npm/Python/Docker Dependabot coverage.
- Public-repository secret scanning and push protection are enabled; GitHub currently reports no secret alerts.
- Verification passes: `./scripts/verify`, targeted `actionlint`, workflow pin check, OSV, binary `govulncheck`, `npm audit`, and Gitleaks. One stale tester-bundle test assertion was aligned with the existing guarded manual recovery workflow.
- The first staged Semgrep run spent more than eight minutes on generated vendor sources. Local and hosted Semgrep now exclude `vendor/`, with OSV/Trivy/binary `govulncheck` retaining dependency coverage; the scoped staged hook passed on 14 first-party files with zero findings.
- Next: commit and push this reviewed change set to GitHub main, watch the new hosted scans, record final status, and remove the isolated worktree and its task-owned scanner binaries.

## Remaining known exposure

- The documented unauthenticated LAN operator routes remain an explicit network-trust limitation; no scanner found a new code-level vulnerability, and changing that access contract is outside this CVE remediation.
- Verify GitHub-hosted Trivy image scanning after this workflow lands; local Docker is unavailable in this environment.
