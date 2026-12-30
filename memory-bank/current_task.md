# Current task — Sports fixture revisions (#102)

- Track kickoff changes across schedule dates and restarts. Withhold stale event feeds until a programme confirms the revised start. Preserve the regular guide and existing stream URLs.
- Implemented and tested with synthetic schedules, overlapping XMLTV sources, and both sports feed handlers. Local verification, race tests, embedded UI build, and package checks passed. [v0.2.1](https://github.com/snapetech-org/iptvtunerr/releases/tag/v0.2.1) is published and [the reply](https://github.com/snapetech-org/iptvtunerr/discussions/102#discussioncomment-20674917) is live. WinGet submission remains pending.
- Assumption: the provider's dataset and game ID identify the fixture. XMLTV times are compared by UTC minute.

## Previous task — DVR replay viewing

- DVR replay player and recording title masking built. Confirm playback on a supported browser and run the repository checks before release.

## Previous task — Short Timeways release links

- Keep Matrix posts to the project, version and GitHub release link. Discord routing stays unchanged.

## Previous task — Dependabot updates and v0.2.0 release

- Goal: merge open Dependabot PRs #90–#94 into main and publish v0.2.0.
- Scope: preserve all five reviewed dependency changes, rebuild the embedded Control Deck bundle, and leave unrelated PRs open.
- Verification: clean frontend install, build and audit, repository verification, and the hosted release workflow.

## Previous task — multi-tuner supervisor documentation

- Goal: document persistent tuner ports in the README and the deployment docs.
- Scope: portable examples, Plex registration, validation, and safe recovery on v0.1.99 and later.
- Verification: check links, parse example configurations, and smoke-test the shared JSON example through the Tunerr supervisor.

## Previous task — persistent supervisor tuner ports (2026-12-15)

- Goal: implement the single-IP, multiple-tuner portion of GitHub discussion #45 and release it.
- Scope: opt-in persistent HTTP port assignments in the Go supervisor for bare metal, containers, and Kubernetes. Reuse the existing Plex API registration workflow.
- Verification: exercise allocation, restart stability, exhaustion and two live Tunerr endpoints, then run repository verification and the hosted release workflow.
- Assumption: one supervisor owns the configured port range and each tuner identity. Validate Plex itself separately on a disposable server.

## Implementation status

- The two-device smoke passed discovery and lineup checks before and after restarting with reversed child order.
- Live registration and recording on stock Plex remain to be validated separately.

## Previous task — proactive CVE and security remediation (2026-12-10)

## Goal

Audit IPTV Tunerr beyond Dependabot, remediate confirmed dependency, container, workflow, and application security exposure, add continuous coverage, merge applicable dependency updates, and publish a verified release. Preserve the original checkout's unrelated edits.

## Completed

- Worked in `/mnt/disks/scratch/iptvtunerr-cve-20261210` on `codex/cve-remediation-20261210`; the original checkout was not changed.
- Pushed the security baseline and dependency fixes to GitHub `main`: Go 1.27.5 and patched modules, Debian runtime package upgrades, fixed/expanded hosted security workflows, Dependabot ecosystems, and enabled secret scanning/push protection.
- Merged applicable Dependabot PRs #83, #86, #89, #85, #87, and #88. Closed obsolete CodeQL action PRs #82 and #84 because they referenced the removed advanced workflow; default CodeQL remains configured. Live issue inventory was empty, so there were no issue comments or closures to make.
- Added a per-release publisher skip list. Its default uses the dispatcher’s exact workflow filenames so unavailable PPA and Snap credentials are skipped.
- Pinned the COPR publisher to GitHub-hosted Ubuntu 24.04 after Ubuntu 26.04 lacked required system packages. The first COPR attempt failed before credentials or upload; the retry on the pinned runner completed successfully.
- Released `v0.1.98` from the changelog-prepared commit. The primary release job, verification, release smoke, asset/checksum validation, and GitHub Release upload passed. GHCR, Discord/Matrix, tester bundle, AUR, Winget, Chocolatey, and the COPR retry passed. PPA/Snap were skipped; Docker Hub remains paused. The overall fan-out job retains the first COPR attempt's failure even though its manual retry passed.

## Security findings and verification

- Trivy source/config and built-image scans passed on release candidate `0431d41851a9ac95c11a2b787779c75489ecea1e`; this confirms the Docker package upgrade removes the previously reported glibc/zstd CVEs.
- Default CodeQL Go, JavaScript/TypeScript, Python, and Actions analyses all passed on that candidate. Open CodeQL, Dependabot, secret-scanning, and issue inventories were empty.
- `govulncheck` binary scan and Gitleaks passed; `npm audit` reported zero vulnerabilities. Web UI dependencies built successfully.
- Semgrep `p/default` reported 152 heuristic matches. Manual review triaged these as non-vulnerable protocol writes, safely quoted/parameterized SQL, argument-array process launches, validated/trusted redirects, non-security SHA-1 identifiers, imported upstream cookie metadata, explicit CSRF token handling, and a test-only `math/rand` use. See `known_issues.md`; keep future findings under review rather than treating Semgrep's successful run as zero matches.
- `./scripts/verify` and `./scripts/release-readiness.sh` passed. The hosted release workflow repeated verification and release-smoke successfully. macOS and Windows host-only checks were skipped per the runbook.

## Final status

- The tester ZIP attachment job and COPR retry completed successfully. The original release fan-out job remains marked failed because it records the first COPR attempt; the retry after the runner pin passed.
- Latest main commit `19095c3` contains the default skip-list correction and task/security documentation. Trivy, Semgrep, `govulncheck`, Gitleaks, and all four default CodeQL analyses passed on this head; open issues and security-alert inventories are empty.
- Release `v0.1.98` is published and its primary assets, GHCR image, announcements, tester ZIPs, AUR, Winget, Chocolatey, and COPR retry succeeded. PPA/Snap were skipped for credential blockers; Docker Hub remains paused.
- Final cleanup: remove the task-owned scratch worktrees, preserve the original checkout, and record final repository/scratch status.


## 2026-12-30 — README restoration

Restored the original README in 694f08e00. Replaced the example listings and recordings with screenshots of the running Linux build showing tuner settings, adding an M3U account and scheduling a recording.
