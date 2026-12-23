## Runner rollout follow-up (2026-10-23)

The current broker source had lost hosted queue recovery while application YAML
still relied on `github.run_attempt > 1`. Release tags also bypassed main-only
selectors. The coordinated repair restores recovery, verifies main-history tags,
and synchronizes exact workflow refs. Deployment and live canaries remain open;
do not mark builds or releases successful from source checks alone.

# Known issues

## WinGet publication for v0.2.1 (2026-12-23)

- The [WinGet job](https://github.com/snapetech-org/iptvtunerr/actions/runs/51460512353) prepared the manifests but the submit command rejected the configured token. Restore the publisher credential before retrying the WinGet job alone, while v0.2.1 is the latest stable tag. The Windows downloads on GitHub are available.

## Sports fixture identity and timing (2026-12-23)

- [Discussion #102](https://github.com/snapetech-org/iptvtunerr/discussions/102) exposed an old overlap supplying a shortened end time. The revised matcher requires the same kickoff minute after an observed move. Pregame-only listings remain pending. First sightings and changed game IDs lack a reliable link to an earlier slot. See [Sports Automation](../docs/how-to/sports-automation.md#when-kickoff-changes).
- The release check assumed each publisher offered a single choice. Chocolatey now has a validation option too. Check exact membership in the action input before changing publisher workflows.

## govulncheck source parser compatibility (2026-12-10)

- The current `govulncheck` v1.1.4 source mode panics in its bundled `golang.org/x/tools` SSA builder (`unexpected expr: *ast.KeyValueExpr`) against this codebase. Do not treat the panic as a clean result. Binary mode successfully scans the shipped executable and reports reachable module vulnerabilities; `.github/workflows/govulncheck.yml` uses binary mode.
- Baseline on 2026-12-10: GitHub Dependabot, CodeQL, and secret-scanning alerts were empty; OSV found no issues in Go, Python requirements, vendored modules, or npm lockfile; `govulncheck` binary and `npm audit` reported no known vulnerabilities; Gitleaks found no secrets. Re-run scans because advisory data changes.

## Security workflow coverage (2026-12-10)

- Resolved: Trivy, Semgrep, and Gitleaks previously had `workflow_dispatch` inputs offering only `private`, while job conditions required `hosted`; those scans could never start. They now run on GitHub-hosted runners after trusted `main` pushes and weekly. `govulncheck` runs on the same trusted schedule; CodeQL uses the repository's already-configured default setup for Go, JavaScript/TypeScript, Python, and Actions. Do not add a parallel advanced-setup CodeQL workflow: GitHub rejects its SARIF uploads when default setup is enabled. Pull request builds remain outside these workflows to comply with the organization egress policy.

## Semgrep CE findings triage (2026-12-10)

- The `p/default` profile reports 152 heuristic matches on the release candidate. Manual review found no confirmed vulnerability: response writes serve encoded JSON/XML/M3U/SSE or embedded assets; SQL interpolation is limited to quoted SQLite identifiers, static migrations, and generated placeholder lists with bound values; process launches pass argument arrays without a shell; redirects use same-origin return-path validation or trusted identity-provider URLs; SHA-1 use forms stable non-security identifiers; browser-cookie flags reflect imported upstream cookies; the login form contains and validates its explicit CSRF token; and `math/rand` appears only in a smoke-test fixture. Keep the report artifact and re-triage if the surrounding code changes; do not treat the Semgrep job's successful status as zero findings.

## Mantine v9 dependency alignment (2026-12-10)

- `@mantine/core`, `@mantine/hooks`, and `@mantine/notifications` require the same exact release version. Update them together so `npm ci` does not fail on peer dependency mismatches. Mantine v9 changed `Collapse` from the `in` prop to `expanded`; keep production UI builds in the upgrade check and regenerate `internal/webui/static/dist` when the bundle changes.

## COPR release runner compatibility (2026-12-10)

- Resolved for `v0.1.98`: the Ubuntu 26.04 hosted image lacked install candidates for `krb5-user`, `libkrb5-dev`, and `oathtool`, so the COPR workflow failed before using credentials or uploading. Pin `.github/workflows/release-copr.yml` to the compatible GitHub-hosted `ubuntu-24.04` image. Re-dispatching COPR for `v0.1.98` on that runner completed successfully; retain the pin until the newer image is validated.

## Vendored go-fuse ARM32 syscall return types (2026-12-10)

- **Resolved in this task:** `go-fuse` v2.12.1's vendored Linux splice code assigns
  `syscall.Splice` directly to `int64`, which does not compile on ARMv7 where the
  syscall wrapper returns `int`. Keep the inferred syscall return type and cast
  only when assigning to the package's `int` result. The patch is in
  `vendor/github.com/hanwen/go-fuse/v2/splice/pair_linux.go`; verify with
  `GOOS=linux GOARCH=arm GOARM=7 go build -mod=vendor -o /dev/null github.com/hanwen/go-fuse/v2/splice`.
  Regenerating `vendor/` from upstream will restore the incompatible code until
  upstream fixes it.

## CI / runner operations

- **Open, 2026-10-23: queue reliability rollout is not yet deployed/activated by this session.** Packer now contains source fixes for older-main starvation, bounded rotating discovery, active-repository fairness, and hosted startup recovery. Application workflows stage `NG_HOSTED_FIRST=true` behind an operator switch; leave it unset until host deployment and canary validation. Ordinary PRs, tag publishers, platform jobs, and partially executed runs still need their configured runners. See the private [audit and rollout guide](https://github.com/snapetech-org/packer/blob/main/docs/runner-queue-audit-20261023.md). Historical deployment claims below describe earlier sessions, not verification of these new changes.

- **Pending safe deployment of Packer `af7bfcd` broker policy.** ROMarrNG showed that a run-scoped JIT runner can receive a different eligible job than the one first selected by the broker. Packer `58c28d3` unions ordered, deduplicated bootstrap packages for equal runner-label sets; `af7bfcd` rechecks capacity immediately before guest launch and removes the unused JIT registration if a drain starts. The full 83-test policy suite and both Semgrep hooks pass; exact-head Packer CI `39892170129` is queued. Deploy only after active units and online-busy registrations drain, retain hash-verified backups, restart the broker while admission remains paused, then verify the final Packer head and all affected application jobs. See Packer [broker](https://github.com/snapetech-org/packer/blob/main/scripts/shared-jit-runner-pool/gha-runner-broker.py), [policy tests](https://github.com/snapetech-org/packer/blob/main/scripts/shared-jit-runner-pool/test_policy.py), and [runner operations guide](https://github.com/snapetech-org/packer/blob/main/docs/linux-runner-pool.md).
- **Pending safe deployment of Packer `4385c8e` VM diagnostics and `16466ce` Azure Artifacts egress.** The currently deployed helper on both workers is SHA-256 `9a291cbd301d08e68aa736c73693bee7a498880b5b459d703dcaf741cddb6da6`; the tested helper captures only a bounded, sanitized QEMU stderr tail. The current proxy SHA-256 is `343e2deed4e071e978a3db1ad918d85bf0b328187f46ddf515c8e1866bc3fde0`; `16466ce` allows only the exact `pkgs.dev.azure.com` host and uses the already allowed Azure Blob suffix. Packer `16466ce` CI `39887508175` passed. BookshelfNG needs an exact-head build retry after deployment; ChaptarrNG's current BuildKit/container checks also need confirmation. See the pool [VM launcher](https://github.com/snapetech-org/packer/blob/main/scripts/shared-jit-runner-pool/gha-jit-vm.py) and [proxy allowlist](https://github.com/snapetech-org/packer/blob/main/scripts/shared-jit-runner-pool/gha-egress-proxy).
- **Resolved on 2026-10-23: Rust and Go package downloads were denied by the shared JIT egress proxy.** JIT registration and checkout worked, then Cargo and Go dependency steps received 403 responses because exact registry hosts were missing. Packer `b657288` adds the Cargo index/download and Go module/checksum endpoints without widening to parent domains. Its 73 policy tests and live CONNECT allow/deny checks pass; IPTV Tunerr Gitleaks run `39870418742` passed after deployment. SlskR's failed jobs are from the pre-fix attempt and need an exact-head rerun after that workflow completes. See the pool [proxy allowlist](https://github.com/snapetech-org/packer/blob/main/scripts/shared-jit-runner-pool/gha-egress-proxy) and [policy tests](https://github.com/snapetech-org/packer/blob/main/scripts/shared-jit-runner-pool/test_policy.py).
- **Unresolved: slskdN exact-head run `39885578055` failed after its JIT guest exited with QEMU `SIGABRT`.** The deployment helper still discards QEMU stderr, so the cause is unknown. Packer `4385c8e` captures a bounded, sanitized tail; deploy it safely, then rerun the current head and retain the host journal if it fails again. Do not infer OOM or relax admission limits.

## Plex / Deployment

- **The old local split-brain Tunerr/Plex fallback is intentionally removed (2026-05-12).** Do not recreate local production jobs that register the same Plex DVR identity as the systemd-owned host. Active supported deployment paths are binary, Docker, systemd/bare-metal, and k3s when k3s is the single owner for its Plex DVR identity.

- **Plex can report a DVR device as `dead` even when enabled channel mappings are healthy.** The watchdog must not recreate a mapped DVR solely because of that flag; recreate only when mappings are missing or badly under-activated.

## Security

- **OIDC was source-tested but not exercised against a live provider tenant in the 2026-10-21 cross-project audit.** Provider callback behavior can still depend on a specific tenant's claim shape, client registration, or browser cookie policy. Use the provider-specific setup and troubleshooting checklist before relying on OIDC as the only Control Deck sign-in path.

- **Credentials:** Keep secrets in `.env`, environment variables, host-local service environment files, or a dedicated app-managed secret file with owner-only permissions. The Sports page stores only the API-Sports key this way; never expose or commit its state file. `.env` is ignored, and secrets must never be logged.

- **Live TV abuse blocking must not override valid Plex authorization.** A source/IP block can be triggered by missing-token probes from Plex clients or shared networks. The proxy must allow an already-authorized Plex token to bypass the source block while continuing to deny missing or unauthorized tokens.

- **Tuner APIs remain unauthenticated on the trusted network.** The media-server-facing listener on port `5004` has no general authentication. Operator handlers are localhost-only by default, but `IPTV_TUNERR_UI_ALLOW_LAN=1` exposes those operator routes to LAN clients without app credentials. Do not expose port `5004` to the internet; use this LAN option only on a trusted network.

## Sports Automation

- **Event matching depends on provider and guide naming.** API-Sports does not provide channel carriage or stream URLs. Tunerr matches canonical team names/codes in current lineup channel names and merged XMLTV programme text, with programme starts limited to three hours from the canonical start. Provider-specific abbreviations and generic guide labels can leave a real game unmatched. Only current lineup channels with streams can be generated.
- **Canonical schedule coverage is limited to MLB, NFL, NCAA Football, and NBA.** NFL and NCAA Football share one API-Sports product endpoint and are partitioned by league ID. NBA uses API-NBA v2; other Basketball leagues and cups still rely on provider/EPG behavior without canonical schedule matching.

## Release / Packaging

- **Unraid repository license detection needs a canonical root license file.** The app's dual-license preamble made GitHub report `Other`, which the Community Applications portal rejected. Keep the license file the portal scans as standard AGPL-3.0 text for Licensee detection; document the `-or-later` grant and commercial alternative in the package README. Verify with `gh repo view OWNER/REPO --json licenseInfo` after syncing.
- **Winget ZIP manifests must point at the executable inside the archive directory.** The Windows release ZIP contains `iptv-tunerr-vX.Y.Z-windows-amd64/iptv-tunerr.exe`, not a root-level `iptv-tunerr-vX.Y.Z-windows-amd64.exe`. A wrong `NestedInstallerFiles.RelativeFilePath` downloads and hashes fine but fails Microsoft install validation.
- **Docker Hub compatibility image is stale; follow-up deferred.** For `v0.1.87`, the configured Docker Hub identity published `snapetech/iptvtunerr` but received `insufficient_scope` when pushing `keefshape/iptvtunerr`; GHCR and the primary Docker Hub tags are current. Per the user's latest direction, do not rerun Docker Hub publishing or seek additional access for now.
- **Launchpad binary publication is asynchronous.** For `v0.1.88`, the exact Jammy and Noble source packages are `Published`; both amd64 builds report `Successfully built` on the latest check, though Noble's state varied between processing states across earlier API reads. Neither exact amd64 binary is published yet. The first poll stopped on HTTP 502; later polling exposed delayed source visibility and a 30-second timeout that exhausted an equally short retry budget. The publisher now allows 20 minutes for source discovery and 180 seconds of curl retries per request. Report the channel as updated only after both exact amd64 binaries reach `Published`.
- **PPA signing key mismatch blocks automated publication.** The `v0.1.92`, `v0.1.93`, and `v0.1.95` Jammy and Noble publisher jobs failed signing with `No secret key` for the configured signer; `.95` failed before uploading either source package. Restore the matching signing key or update the signer configuration before treating PPA publication as available.
- **Chocolatey package availability still depends on moderation.** The automated `v0.1.92` push returned `403 Forbidden`, while the `v0.1.93` workflow push was accepted. Check the package's moderation state before claiming it is publicly available.

## Repository remotes

- **Pre-release Local Identity Leak Check matched existing dependency-update co-author trailers.** Five commit-message lines matched the private identity denylist before `v0.1.86` was tagged. Post-release main checks pass because the latest-tag scan baseline advanced; the historical lines remain in their original commits. Preserve history as directed and do not weaken the scanner.
- **GitLab mirror ref listing currently fails, and its cached `main` contains an extra donation-links commit.** The GitLab SSH service reports a multi-pack-index signature error during ref listing and rejected a normal push of verified merge candidate `4b5d293` with an index-pack error. The candidate retains the GitLab-only commit; no remote ref changed. Repair the server-side repository index, read current refs, and retry only as a normal fast-forward. Never force-push this branch.
- **The pushed `v0.1.94` tag has no GitHub Release.** Its Release workflow stopped at the changelog-history gate before verification or asset generation because the candidate removed entries from published sections `v0.1.74`, `.75`, and `.77`. Keep the tag immutable; `v0.1.95` is the published successor after restoring those sections exactly from `v0.1.93`. See the release-history recovery loop in [recurring_loops.md](recurring_loops.md).

## Release channel credentials (2026-12-10)

- **PPA publication is blocked:** the v0.1.97 hosted run could not sign source packages because the configured GPG signing secret key was unavailable to the runner (`gpg: No secret key`). Refresh the signing-key secret before retrying PPA publication.
- **Snap publication is blocked:** the configured Snap Store credentials are expired. Re-export store credentials and update the `SNAPCRAFT_STORE_CREDENTIALS` secret before retrying Snap publication.
- The v0.1.97 GitHub Release, Docker image, Discord/Matrix announcements, AUR, COPR, Chocolatey, and Winget succeeded. Do not retry PPA or Snap until their credentials change.
