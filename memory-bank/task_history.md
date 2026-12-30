# 2026-10-22 - Make scanner tool setup work on unprivileged JIT guests

- Fixed `scripts/install-ci-tools.sh` so trusted main-branch scanner jobs can install missing `jq` and `ripgrep` under `RUNNER_TEMP` without host-level sudo. Downloaded binaries are version-pinned and SHA-256 checked; package-manager installs now require root or non-interactive `sudo -n`, so CI never prompts for a password.
- Root cause was confirmed in `iptvtunerr` main job `120129720500`: `Install scanner dependencies` failed when `sudo` requested a password inside the ephemeral guest.
- Verification: `bash -n`, `git diff --check`, and a restricted-PATH no-sudo integration simulation passed using the real upstream release artifacts; `jq` parsed JSON, `rg` matched stdin, and the installer registered its private tool directory through `GITHUB_PATH`. Exact-head GitHub CI is the remaining verification.

# 2026-10-01 - Fix Unraid license discovery

- The Community Applications submission portal did not recognize the Unraid package repo's copied dual-license `LICENSE`; GitHub classified it as `Other`.
- Replaced `packaging/unraid/LICENSE` with canonical AGPL-3.0 text and documented the upstream AGPL-3.0-or-later/commercial terms in the package README. Synced the update to `snapetech/iptvtunerr-unraid`.
- Verification: GitHub now reports `licenseInfo.key=agpl-3.0` and REST `spdx_id=AGPL-3.0`. Portal Validate/Scan and submission remain pending.

# 2026-10-01 - Package for Unraid

- Added a public Unraid Community Applications template repository using the existing GHCR image, persistent appdata, masked secret inputs, and LAN/VPN guidance. Published package snapshot tag `v0.1.88`.
- Added post-commit and pre-push hooks plus `scripts/sync-platform-packages.sh`; installed `.githooks` in this checkout. Initial sync published the Unraid repository. Hook docs note that GitHub web-created tags bypass local hooks.
- Added platform suitability and install docs. Research found Threadfin is already listed in Unraid Community Apps; Unraid targets 64-bit x86; no Tunerr performance minimum has been measured.
- Verification: shell syntax, Unraid XML parse, and `git diff --check` passed. Application tests and repo verification were not run.
- Remaining: Unraid portal Validate/Scan, submission, and moderator review. Resource benchmarks are filed in `opportunities.md`.

# 2026-10-01 - Repair v0.1.90 AUR publication

- Fixed the stale `iptvtunerr.env` checksum in both AUR package recipes. The AUR workflow now regenerates local-source hashes from the selected release tag before validating and publishing package metadata.
- Verification: `validate-aur-pkgbuild-hashes.sh` passed, and the release-step simulation recovered from the previous checksum in both recipes. AUR workflow run [36938828432](https://github.com/snapetech/iptvtunerr/actions/runs/36938828432) published both `iptvtunerr-bin` and `iptvtunerr` for v0.1.90.

## 2026-09-30 - Add API-Sports Sports Hub

- Researched the requested IPTV sports reference. The exact `m3u-web-picker` name did not resolve publicly; Lume's merged Sports Hub is the closest relevant implementation and uses ESPN. Its design and API research informed Tunerr's EPG-first matcher, while Tunerr uses API-Sports directly as requested.
- Added a server-only API-Sports client for football, basketball, American football, baseball, hockey, and rugby, with fixed upstream hosts, bounded date access, global request pacing, duplicate-call coalescing, 90-second cache/stale fallback, quota metadata, and no browser-visible key.
- Added tuner REST routes for status, schedules, and lineup channel search; matched fixture teams and kickoff windows against the current merged XMLTV; added typed WebUI functions and a Sports page that plays only Tunerr lineup channels.
- Updated setup/how-to/reference docs, navigation, embedded production WebUI assets, feature/backlog indexes, and memory-bank state. Future team follows, more sports, and controlled live refresh are filed in `opportunities.md`.
- Verification: `gofmt` format check, `git diff --check`, `go vet ./...`, `go build -o /dev/null ./cmd/iptv-tunerr`, and WebUI `npm run build` passed. No tests were added or run for this feature.

## 2026-09-30 - Prepare safe GitLab mirror reconciliation

- Prepared merge candidate `4b5d293` from GitLab's cached `main` plus GitHub `main` through `4e98af0`, preserving both histories and rebuilding the combined embedded WebUI.
- Verification: frontend production build and `./scripts/verify` passed on the merge candidate.
- Attempted a normal GitLab push; the server rejected the pack with a multi-pack-index/index-pack error before updating refs. No force-push was attempted and GitLab `main` was left unchanged.
- Next: retry only after the GitLab server-side repository index is repaired and refs can be read.

## 2026-09-30 - Publish v0.1.86 with security and tester fixes

- Merged GitHub PRs #30-#39 and closed #40 as superseded by the already-landed secure dependency update.
- Fixed guide diagnostic path injection, updated vulnerable web dependencies, and fixed the tester-reported Jellyfin WebUI guide path and runtime lineup visibility.
- Published GitHub release `v0.1.86` from `c9feeb4` with binaries, archives, Linux packages, checksums, and generated release notes.
- Verification: `./scripts/verify` and `./scripts/release-readiness.sh` passed; release workflow `36777506406` passed verify, release smoke, asset build, and asset checks; CodeQL and Gitleaks passed; open code-scanning alerts and `npm audit` findings are zero.
- Local Identity Leak Check initially matched five existing co-author trailer lines on pre-release `main`. After `v0.1.86` became the latest-tag baseline, post-release checks passed; no history rewrite or scanner suppression was performed, and the historical lines remain unchanged.
- Remaining: the GitLab mirror still needs a safe normal merge after its ref/index error is repaired.

## 2026-05-29 - Fix Plex Web Live TV transcode ingress 404

- Found the remaining tester `s1002 (Network)` failure was not stale DVR state or tuner output: Plex Web's `/video/:/transcode/universal/*` and `/:/timeline` calls were returning Caddy's 9-byte `404` immediately after a successful Live TV tune.
- Direct PMS and direct Go proxy probes reached Plex/proxy, while the same encoded Live TV transcode URL through HTTPS ingress failed before the proxy. Root cause was the public-ingress abnormal-URI matcher blocking `%2f` in Plex Web's legitimate `path=%2Flivetv%2Fsessions%2F...` query value.
- Installed the patched active proxy binary (`dev-3739f33-rolling-delete-session`), backed up the previous binary, and restarted only `plex-live-tv-proxy.service`.
- Backed up the active ingress Caddyfile, narrowed the abnormal-URI deny rule so Plex playback paths `/video/:/transcode/*`, `/:/timeline*`, and `/playQueues*` can carry encoded Live TV session values, validated the Caddyfile, and restarted only the ingress service.
- Live validation: the encoded HTTPS transcode probe no longer returns Caddy's 9-byte `404`; it reaches `plex-live-tv-proxy.service`, logs `live_tv=true stream=true`, and returns a Plex/proxy response for the synthetic fake session. Timeline requests also reach the proxy instead of being denied at ingress.
- Verification: previous focused `go test -count=1 ./internal/plexlabelproxy` and full `./scripts/verify` passed for the proxy code change; the Caddyfile change was validated live with `caddy validate` and synthetic ingress probes.

## 2026-05-28 - Patch Plex rolling Live TV subscription cleanup

- Investigated the tester's post-refresh Plex Web `s1002 (Network)` retry after the stale subscription was removed and the sports bridge was switched to AAC for PMS internal fetches.
- Found the fresh retry reached the tuner and PMS successfully: the Live TV tune request was elevated, the sports bridge served the AAC profile, PMS confirmed AAC audio, and Plex Web pulled many HLS segments.
- Found the remaining proxy denial: Plex Web sent `DELETE /media/subscriptions/{id}` for the rolling Live TV playback subscription with `X-Plex-Playback-Session-Id`, and the proxy classified it as non-Live-TV because it did not carry XMLTV guide evidence.
- Patched the proxy classifier so only `DELETE /media/subscriptions/<numeric-id>` with non-empty `X-Plex-Playback-Session-Id` is elevated. Plain id-only deletes, nested scheduled paths, and library subscription edits remain non-elevated.
- Verification: `go test -count=1 ./internal/plexlabelproxy` passed and full `./scripts/verify` passed.
- Live deploy: installed the verified proxy hotfix binary on the live validation host, backed up the previous binary, restarted only `plex-live-tv-proxy.service`, and confirmed the service is active.
- Live validation: synthetic missing-token playback-session DELETE is now classified as `live_tv=true` and denied for missing token; synthetic id-only DELETE remains `live_tv=false`.
- Follow-up correction: after the tester still saw `s1002`, found the active live proxy process was still the old binary and had logged zero Live TV elevations in the retry window. Rebuilt and installed `dev-3739f33-rolling-delete`, restarted only `plex-live-tv-proxy.service`, and validated the active service now classifies playback-session DELETE as `live_tv=true` while id-only DELETE remains `live_tv=false`.
- Follow-up session-shape fix: after the tester still saw `s1002`, broadened only `DELETE /media/subscriptions/<numeric-id>` rolling Live TV cleanup classification to accept non-empty `X-Plex-Playback-Session-Id` or `X-Plex-Session-Id` from query parameters or headers. Plain id-only deletes, product-only deletes, nested scheduled paths, and library subscription edits remain non-elevated.
- Live deploy: built `dev-3739f33-rolling-delete-session`, backed up the prior live proxy binary, installed the new binary to the active proxy path, and restarted only `plex-live-tv-proxy.service`.
- Live validation: synthetic header playback-session DELETE and query session-id DELETE now log `live_tv=true` and deny missing-token; neighboring product-only DELETE logs `live_tv=false`.
- Verification after actual deploys: focused proxy tests and full `./scripts/verify` passed.
- Post-deploy correction after another tester failure: no real tester Live TV requests reached the patched proxy journal after the hotfix. Restored PMS remote advertisement to the documented static proxy state: manual mapping enabled, manual port `443`, relay disabled, public media HTTPS custom connection retained, and automatic mapped port cleared to `0`.
- Validation after PMS correction: active public-media HTTPS path reaches the Go proxy and logs `/media/providers` as `elevated_live_tv`; plex.tv resources advertise the public remote HTTPS custom connection.

## 2026-05-28 - Clear stale Plex NBA Live TV subscription after tester playback error

- Investigated tester screenshot showing Plex Web playback error `s1002 (Network)` for `Live: NBA Basketball` on the Sportsnet 360 raw row.
- Verified the sports tuner service and guide were healthy: `/readyz`, `/lineup.json`, and `/guide.xml` returned `200`; the current `Live: NBA Basketball` guide rows include stable `sub-title`, `date`, and `episode-num system="iptvtunerr"` identity.
- Verified the reported channel stream itself was usable: direct `/stream/10014` returned HTTP `200` and MPEG-TS bytes, and live tuner logs showed Plex had recently received first bytes and tens of MB for the same raw Sportsnet 360 stream.
- Verified recent Live TV proxy discovery requests were elevated successfully with no missing-token, unauthorized, or blocked-source denials.
- Found Plex still had a stale title-only `Live: NBA Basketball` media subscription, matching the known generic-live-sports stale identity loop.
- Backed up the relevant Plex subscription XML on the live validation host, then deleted only the stale title-only `Live: NBA Basketball` media subscription. Plex returned `200`, and `/media/subscriptions` no longer contains that rule.
- Verification: `go test -count=1 ./internal/tuner -run 'TestXMLTV_(externalSourceRemap_StabilizesRecurringEventIdentity|buildMergedEPG_stabilizesRecurringEventIdentity)'` passed; `go test -count=1 ./internal/plexlabelproxy -run 'TestIsLiveTVRequest_(MediaSubscriptionTemplateForXMLTVElevated|PostMediaSubscriptionWithPlexHintQueryElevated|MediaSubscriptionReadsElevated)|TestProxy_RewritesJSONAllowTunersForMediaProviders'` passed.

## 2026-05-18 - Fix shared-user Plex DVR subscription list failure

- Investigated the external tester's Plex Record Options save error and found PMS was returning shared-user `403` responses for read-only DVR subscription list endpoints.
- Patched the Live TV proxy so `GET /media/subscriptions` and `GET /media/subscriptions/scheduled` are classified as Live TV discovery and can borrow owner tuner entitlement.
- Kept subscription mutation scoping intact: XMLTV template/create paths and XMLTV-backed `/media/subscriptions/{id}` rule edits are elevated, while ordinary library subscription requests and id-only deletes are not widened.
- Deployed the patched proxy binary to the live instance and restarted only the Live TV proxy service.
- Verification: focused proxy tests passed; live validation showed missing-token requests are still denied, authorized subscription list requests return `200`, and an XMLTV-style rule edit is classified as Live TV without elevating a library-style edit.
- Repo/deploy follow-up: committed and pushed the full requested dirty tree as `e9bc7e2`, then installed a commit-stamped internal build to the primary/sports Tunerr binary and Live TV proxy binary paths. All three services restarted active; primary and sports ready/guide endpoints returned `200`, proxy identity returned `200`, and Plex DVR activation completed for 426 primary channels and 125 sports channels.
- Follow-up hotfix: the actual save request used `POST /media/subscriptions` with XMLTV identity in `hints[guid]` and `hints[ratingKey]` query parameters; patched and deployed the Live TV proxy classifier so bracketed subscription hint keys are elevated only when their values are Live TV/XMLTV.

## 2026-05-18 - Fix package-channel publication gaps

- Package-smoke found real drift after `v0.1.77`: Docker Hub did not have `snapetech/iptvtunerr:v0.1.77`, Jammy PPA had `v0.1.75`, COPR Fedora 43 had `v0.1.76`, Noble PPA was missing, and the direct RPM had unresolved `%systemd_*` macro scriptlet output when built outside Fedora macros.
- Changed Docker Hub publishing to target `snapetech/iptvtunerr` when Docker Hub credentials are present, and added GitLab Docker Hub promotion from the internal registry image.
- Changed GitLab release promotion to dispatch the GitHub AUR, Snap, PPA, and COPR package publisher workflows after creating the GitHub release.
- Changed PPA publishing to build both Jammy and Noble source packages and explicitly include the staged binary in `debian/source/include-binaries`.
- Changed COPR publishing to modify existing projects with Fedora 43 and Rawhide chroots before building for those chroots.
- Replaced direct RPM `%systemd_*` macro scriptlets with portable shell commands; a local package rebuild showed plain shell scriptlets.
- Verification: YAML parse, shell syntax, `git diff --check`, and targeted RPM rebuild/scriptlet inspection passed.

## 2026-05-18 - Cut v0.1.77 release

- Committed and pushed the full dirty tree requested by the operator, including Plex DVR event-window fixes, shared-user Record-button entitlement fixes, generated audit metadata, and release workflow hardening.
- Configured the Discord release webhook as the `DISCORD_RELEASE_WEBHOOK` repository secret without committing the webhook URL; the tracked tree was checked for the literal webhook value.
- Published GitHub Release `v0.1.77` with 18 assets, including raw binaries, archives, `.deb`, `.rpm`, checksums, and release manifest.
- Release workflow run `26008882309` passed verification, release smoke, asset build/verification, GitHub Release publish, Discord announcement, Matrix announcement, and package-channel dispatch.
- Latest `main` checks for the final release commit passed: CI, CodeQL, Gitleaks, Docker, and Local Identity Leak Check.
- Verification: `bash ./scripts/ci-smoke.sh`, `./scripts/release-readiness.sh`, and final GitHub Release workflow passed. Downstream AUR/Snap/PPA/COPR workflows were dispatched and were still running or queued at closeout.

## 2026-05-17 - Fix Plex recording failure on event-only sports guide rows

- Investigated a Plex "undefined" recording error on a basketball Game 7 attempt; local standby Live TV proxy had no traffic, sports lineup/guide endpoints were healthy, and the suspected NBA Pass stream returned MPEG-TS data.
- Root cause: no-EPG event sports channels were exposed with a week-long placeholder programme, which kept the row visible but gave Plex a bad DVR scheduling target.
- Patched XMLTV fallback generation so parseable live/next sports event names get bounded 3-hour programme windows from explicit timestamps or named North American timezone strings.
- Live deploy: installed the patched binary on the active tuner host, restarted the primary and sports Tunerr services, and verified the sports DVR reactivated all 160 mappings.
- Validation: DET/CLE event row now publishes `20260517230000 +0000` to `20260518020000 +0000`; direct stream pull returned MPEG-TS data; `./scripts/verify` passed.
- Follow-up: added sport-aware fallback durations so Plex users can record from Plex without Tunerr prompts: basketball/hockey 3.5h, soccer/rugby 2.5h, baseball 4.5h, plus extra padding for Game 7/finals/playoff wording.
- Live redeploy: installed the refined duration build, restarted the primary and sports services, and verified the DET/CLE row now publishes `20260517230000 +0000` to `20260518023000 +0000`; Plex activated all 158 sports mappings.
- Incident follow-up: after the user's retry still showed a Plex undefined error, Tunerr had no new Plex tune request. The matching event row was stream `1634335`, guide channel `10129`, `NEXT | DET - PISTONS VS CLE - CAVALIERS | Sun 17 May 19:00 EDT (US) | 8K EXCLUSIVE | US: NBA PASS PPV 1`.
- Emergency capture: started an operator-side ffmpeg recording of stream `1634335` to `/var/lib/iptvtunerr/emergency-recordings/det-cle-game7-20260518T001150Z.ts` and confirmed the file was growing.
- Record-button fix: PMS logs showed the shared user's `GET /media/subscriptions/template?guid=tv.plex.xmltv...` returned `403`; patched and deployed the Live TV proxy so XMLTV-backed media subscription template/create requests are classified as Live TV and borrow owner tuner entitlement. Authorized validation returned `200` for the formerly failing path.
- Verification: focused XMLTV tests passed; `./scripts/verify` passed on rerun. The first full run hit the existing `TestServer_reapplyDeferredGuidePolicyDoesNotCumulativelyShrink` timing flake, then rerun passed without code changes.

## 2026-05-16 - Cut v0.1.76 release

- Promoted the Unreleased security/dependency/CI notes into `v0.1.76`.
- Patched local-runner workflow failures by replacing Debian-only package installs with `scripts/install-ci-tools.sh` and making CodeQL use `actions/setup-go` plus a manual Go build.
- Committed and pushed release prep as `80004d4`, pushed annotated tag `v0.1.76`, and the GitHub release job uploaded binary, archive, `.deb`, `.rpm`, checksum, and manifest assets.
- Post-release CI follow-up: replaced the Gitleaks third-party action with direct CLI installation/execution because the action cache extraction failed on the local self-hosted runner.
- Post-release channel follow-up: patched PPA, COPR, and Snap workflows for local-runner portability; successful reruns published PPA, COPR, and Snap.
- Verification: `./scripts/release-readiness.sh` passed; macOS bare-metal and Windows package smoke were skipped by default; latest `main` CI, CodeQL, Gitleaks, Local Identity Leak Check, PPA, COPR, and Snap runs completed successfully.

## 2026-05-16 - GitHub PR and security maintenance

- Merged Dependabot PRs `#19` (`github.com/hanwen/go-fuse/v2` to `v2.10.1`) and `#20` (`golang.org/x/net` to `v0.54.0`).
- Applied the stale/conflicting Dependabot PR `#15` directly by upgrading `github.com/andybalholm/brotli` to `v1.2.1` and refreshing `vendor/`.
- Hardened CodeQL findings by removing raw apparent-source and trusted proxy header values from Plex label proxy logs, constraining Plex provider lineup URLs to the configured provider origin, and rejecting invalid HDHomeRun lineup URL schemes/credentials.
- Switched GitHub Actions Linux jobs to the local self-hosted Linux runner labels and Windows package jobs to self-hosted Windows labels.
- Updated the Plex Live TV entitlement proxy runbook for the new redacted audit log fields.
- Verification: focused package tests passed; `./scripts/verify` passed.

## 2026-05-15 - Prepare v0.1.75 release

- Promoted the populated Unreleased changelog notes for Plex Live TV proxy stability and release-process fixes into `v0.1.75`.
- Confirmed the repo was already clean on `main` before release-prep edits; no unrelated dirty files were present to include.
- Verification: `./scripts/verify` passed; `./scripts/release-readiness.sh` passed.

## 2026-05-14 - Fix Winget install validation path

- Inspected `microsoft/winget-pkgs#374269` after the Microsoft package-manager bot reported a general installation failure.
- Root cause: the submitted ZIP portable manifest pointed `NestedInstallerFiles.RelativeFilePath` at root-level `iptv-tunerr-v0.1.68-windows-amd64.exe`, but the release ZIP contains `iptv-tunerr-v0.1.68-windows-amd64/iptv-tunerr.exe`.
- Patched `packaging/scripts/update-winget-manifests.sh` to generate the correct nested executable path and added a Windows ZIP nested-path assertion to `scripts/verify-release-assets.sh`.
- Pushed winget-pkgs PR update commit `740f80f081e` with only the manifest path correction.
- Verification: downloaded the v0.1.68 Windows ZIP, confirmed the corrected manifest path exists in the archive, then ran `./scripts/build-release-assets.sh v0.0.0 dist && ./scripts/verify-release-assets.sh v0.0.0 dist`.

## 2026-05-13 - Pause noisy Windows package publishing

- Closed duplicate automated Winget PRs `microsoft/winget-pkgs#374279`, `#374280`, and `#374285`; kept the original `#374269` open for the first validation gate.
- Confirmed `#374269` has a green `license/cla` check after the agreement comment, but is labeled `Internal-Error`, `Needs-Attention`, and `Validation-Guide` by Microsoft's validation system.
- Confirmed Chocolatey package packing succeeds and the public feed has no existing `iptvtunerr` package entry, but `choco push` returns `403 Forbidden` from Chocolatey's push endpoint.
- Removed Chocolatey and Winget from the automatic post-release channel dispatch list; the workflows remain available for manual dispatch after their external gates are resolved.

## 2026-05-13 - Patch Snap release payload layout

- `v0.1.72` confirmed release assets, Docker, AUR, COPR, PPA, and Winget paths were working, while Snap reached the pack step and failed because the command path referenced a versioned directory that was absent from Snapcraft's dump-plugin prime output.
- Changed the Snap workflow to build a root-level `iptv-tunerr` tarball inside `packaging/snap/` and keep the Snap app command as `iptv-tunerr`.
- Chocolatey remains blocked by a remote `403 Forbidden` during `choco push`, which points at package/account/API-key permission rather than local packaging.

## 2026-05-13 - Add AUR release-channel scaffolding

- Added AUR package metadata for `iptvtunerr` (source build from tagged GitHub archive) and `iptvtunerr-bin` (Linux amd64 release asset).
- Added systemd, sysusers, tmpfiles, env, and install metadata under `packaging/aur/`.
- Added AUR helper scripts for SSH setup, clone/push, `.SRCINFO` generation, and checksum validation.
- Added `.github/workflows/release-aur.yml` to publish both AUR packages on GitHub release publication or manual tag dispatch when `AUR_SSH_KEY` is configured.
- Added `AUR_SSH_KEY` to `snapetech/iptvtunerr` GitHub secrets from the local AUR SSH key, then created and pushed the initial `iptvtunerr` and `iptvtunerr-bin` AUR repos.
- Unsealed local OpenBao and checked for release-channel credentials; COPR/Snapcraft credentials were not present there. Added available PPA credentials (`GPG_PRIVATE_KEY`, `LAUNCHPAD_SFTP_KEY`, `LAUNCHPAD_SFTP_USER`) to `snapetech/iptvtunerr`.
- Created Launchpad PPA `ppa:keefshape/iptvtunerr`; Launchpad account `keefshape` has display name `slskdn`.
- Added provided COPR credentials as `COPR_LOGIN` and `COPR_TOKEN` GitHub secrets for `snapetech/iptvtunerr`.
- Installed `snapd` from AUR and `snapcraft` via snap locally; attempted constrained Snapcraft credential export, but it requires Ubuntu One interactive email/password/2FA and no local Snapcraft session exists.
- Confirmed user completed Snapcraft credential export and `SNAPCRAFT_STORE_CREDENTIALS` is present in `snapetech/iptvtunerr`.
- Documented the AUR setup and remaining credential sources in `docs/how-to/release-channels.md`.
- Verification: `bash -n packaging/scripts/*.sh`, AUR checksum validation, `.SRCINFO` generation for both packages, and a Go build/version smoke passed.
- Verification: `./scripts/verify` passed after the packaging changes; AUR `list-repos` shows `iptvtunerr` and `iptvtunerr-bin`; fresh HTTPS clones of both AUR repos include `.SRCINFO`, `PKGBUILD`, and support files.
- Opportunity filed: Snap, Launchpad/PPA, and COPR packaging still need adapted package metadata/workflows.

## 2026-05-13 - Add Windows channel scaffolding

- Added Chocolatey package metadata and install/uninstall scripts for the Windows amd64 GitHub Release ZIP.
- Added Winget manifest generator for `snapetech.iptvtunerr`.
- Added manual GitHub Actions workflows for Chocolatey publishing and Winget PR submission from a release tag.
- Added `WINGETCREATE_GITHUB_TOKEN` from the authenticated GitHub CLI token.
- Documented Windows release-channel status and required secrets in `docs/how-to/release-channels.md`.
- Verification: `bash -n packaging/scripts/*.sh`, Winget manifest generation smoke, and `./scripts/windows-baremetal-package.sh` passed.
- Remaining: native Windows host proof is still recommended.

## 2026-05-13 - Add Snap, PPA, COPR, and Docker release-channel wiring

- Added Snap metadata and `release-snap.yml` to build/publish the strict `iptvtunerr` snap from the release binary.
- Added Debian package metadata and `release-ppa.yml` to build/sign/upload a source package to `ppa:keefshape/iptvtunerr`.
- Added RPM spec and `release-copr.yml` to build/upload an SRPM to the `slskdn/iptvtunerr` COPR project.
- Set repo variable `DOCKERHUB_USERNAME=keefshape`; existing Docker workflow now has the Docker Hub username needed to publish alongside GHCR.
- Added `CHOCO_API_KEY` GitHub secret from the `slskdn` Chocolatey account.
- Documented container, Linux package, and Windows package-channel status in `docs/how-to/release-channels.md`.
- Verification: packaging script syntax passed; `./scripts/windows-baremetal-package.sh` passed. Debian/RPM package CLIs were not installed locally, so PPA/COPR workflows still need first-run validation in Actions.

## 2026-05-13 - Harden tag-only release asset pipeline

- Added `scripts/build-release-assets.sh` to produce raw executables, Linux/macOS tarballs, Windows ZIPs, `SHA256SUMS.txt`, and `release-manifest.json` for Linux amd64/arm64/armv7, macOS amd64/arm64, and Windows amd64/arm64.
- Added `scripts/build-linux-package-assets.sh` to add direct `.deb` and `.rpm` assets to GitHub Releases.
- Added `scripts/verify-release-assets.sh` and wired CI to build and verify the full release asset set with a dummy version.
- Added `scripts/ensure-release-tag-on-main.sh` and wired release, Docker, AUR, Snap, PPA, COPR, Chocolatey, and Winget workflows to reject tags that do not point at current `main`.
- Changed Docker publishing to tag-only; `latest` now moves only on release tags.
- Expanded generated release notes with release asset/checksum details and install notes.
- Verification: installed local `dpkg-deb` and `rpmbuild` tooling, then the full release asset path passed locally for raw binaries, archives, `.deb`, `.rpm`, manifest, and checksum verification.

## 2026-05-13 - Enforce changelog-backed release notes

- Added `scripts/verify-changelog-entry.sh` with staged, range, and release-tag modes.
- Added `.githooks/pre-commit` plus `scripts/install-git-hooks.sh` so local commits reject release-relevant changes that omit `docs/CHANGELOG.md`.
- Wired CI to enforce changelog updates on release-relevant code, workflow, script, packaging, and docs changes.
- Wired the Release workflow to require a populated changelog section for the exact release tag before release notes are generated.
- Documented the hook installation and release changelog rule in `docs/how-to/release-channels.md`.
- Follow-up while testing releases: `v0.1.66` failed direct RPM asset generation on Ubuntu because `rpmbuild` enforced `systemd-rpm-macros`; patched the direct GitHub Release RPM build to use `--nodeps` while leaving COPR metadata intact.
- Follow-up while testing hooks: patched `.githooks/pre-push` to avoid `pipefail` broken-pipe warnings during regex scans.
- Follow-up while testing `v0.1.68`: GitHub Release and Docker succeeded, but release-event package workflows did not fan out from a release created by Actions. Manually dispatched AUR, Snap, PPA, COPR, Chocolatey, and Winget for `v0.1.68`, then patched the Release workflow to explicitly dispatch those channel workflows after asset upload.
- Follow-up while inspecting manual `v0.1.68` channel tests: PPA, Chocolatey, and Winget passed. AUR failed only its tarball layout check, Snap failed because `core24` requires `platforms`, and COPR failed because `slskdn/iptvtunerr` did not exist yet. Patched all three for `v0.1.70`.
- Follow-up while watching `v0.1.69` package-channel auto-dispatch: some queued channel jobs failed the strict tag-equals-current-main guard after a newer release-fix commit advanced `main`. Patched channel workflows to use an ancestor-in-main guard while keeping the primary Release workflow exact.
- Follow-up while watching `v0.1.71` package-channel runs: AUR, COPR, PPA, Winget, Release, Docker, and CI passed. Snap failed because the managed LXD build could not see a source tarball written outside `packaging/snap`; patched the Snap workflow to stage the tarball inside the snap project.

## 2026-05-12 - Expand sports DVR and restore slow-but-working playback

- Expanded `iptvtunerr-sports` from the strict `sports_na` recipe to `sports_now`, set `IPTV_TUNERR_LINEUP_MAX_CHANNELS=480`, disabled runtime lineup probing, and turned sports runtime guide pruning off so non-EPG sports rows remain visible.
- Verified `/lineup.json` and `/guide.xml` expose 480 sports channels and Plex activated all 480 channel mappings.
- Confirmed the guide/EPG path was not the playback blocker: direct Tunerr stream test on `CA| SPORTSNET WORLD FHD` returned about 24 MB over 20 seconds with HTTP 200.
- Patched `plex-label-proxy` to rewrite JSON `allowTuners` hints in addition to XML, because Plex Web was negotiating JSON `/media/providers` and the proxy previously logged that rewrite was skipped.
- Verification: `go test -count=1 ./internal/plexlabelproxy ./cmd/iptv-tunerr` passed; patched proxy binary installed on `kspls0`; `plex-live-tv-proxy.service` restarted; JSON `/media/providers` now reports `allowTuners: true`.
- User confirmed streams do play, but startup remains slow.

## 2026-05-12 - Repair Plex Live TV spinning after Plex Pass switch

- Found the immediate external failure was the Live TV entitlement proxy's persisted abuse block: `/media/providers` from the user's apparent external source was returning `blocked_bad_actor` even when later requests carried a valid Plex token.
- Backed up and removed `/var/lib/iptvtunerr/plex-live-tv-proxy-blocks.json`, restarted `plex-live-tv-proxy.service`, and verified the same source now gets `outcome=elevated_live_tv` with HTTP 200.
- Found Plex was still advertising a dead automatic remote route (`plex.direct:55556`) after NAT-PMP. Cleared `LastAutomaticMappedPort`, enforced `ManualPortMappingMode=1`, `ManualPortMappingPort=443`, `RelayEnabled=0`, and `customConnections=https://media.snape.tech:443`, then restarted Plex.
- Verified PMS stayed on the Plex Pass build `1.43.2.10687-563d026ea`; plex.tv resources now advertise `https://media.snape.tech:443` plus the static `plex.direct:443`, with the stale `:55556` route gone.
- Found the sports tuner lineup had dropped to 0 channels after runtime probing; disabled `IPTV_TUNERR_LINEUP_PROBE_ENABLED` in `/etc/iptvtunerr/sports.env`, restarted `iptvtunerr-sports.service`, and verified `lineup.json` recovered to 100 channels.
- Plex sports DVR activation completed successfully for all 100 channels.

## 2026-05-12 - Restore external Live TV after Plex Pass switch

- External users reported Live TV disappeared after the Plex container was recreated for the Plex Pass update channel.
- Confirmed Plex, Tunerr, and proxy services were active, but PMS returned `503 Maintenance` for several minutes while database migrations completed.
- Verified the public Cloudflare path `https://media.snape.tech` returns `200` for owner-token `/media/providers` and `/livetv/dvrs`; no-token Live TV remains denied.
- Found Plex was advertising both the intended custom remote URL and a direct `plex.direct` public-port URL. Later repair showed the working production state is static manual mapping (`ManualPortMappingMode=1`) with port 443, `RelayEnabled=0`, and `customConnections=https://media.snape.tech:443`.
- Proxy audit showed an external `/media/providers` request from `204.83.235.92` was elevated after PMS recovered.
- Updated the Live TV entitlement proxy runbook so future Plex updates keep static port mode and do not reintroduce automatic NAT-PMP routes.

## 2026-05-12 - Enable Plex Pass PMS update channel on kspls0

- Found `plex-host` was running `linuxserver/plex:latest` without `VERSION`; LSIO logs said the update routine was skipped because `VERSION` was unset.
- Recreated `plex-host` with the same host network, mounts, `/dev/dri`, and group settings plus `VERSION=latest`, which lets the signed-in Plex Pass account receive the newest entitled PMS build.
- Preserved rollback container as `plex-host.pre-version-latest-20260512-165623` and left it stopped.
- PMS upgraded from `1.43.1.10611-1e34174b1` to `1.43.2.10687-563d026ea`; `/identity` returned 200 after startup migrations.
- Validation: `plex-host`, `iptvtunerr-primary`, `iptvtunerr-sports`, and `plex-live-tv-proxy` are active; Live TV channel mappings remain enabled (`385/385` primary, `77/77` sports after guide-policy filtering).
- Updated deployment docs to require/check `VERSION=latest` for the live Plex host container.

## 2026-05-12 - Point local Tunerr env/docs at kspls0

- Updated local `.env` `IPTV_TUNERR_BASE_URL` from `http://kspld0:5004` to `http://kspls0:5004`.
- Updated the stale shared-lease deployment note in `docs/reference/cli-and-env-reference.md` to name `kspls0`.
- Verified `http://kspls0:5004/discover.json` returns 200 and advertises `http://192.168.50.84:5004`.
- Verified `http://kspls0:5004/guide.xml` returns 200 with `X-Iptvtunerr-Guide-State: ready`; response size was 6,937,320 bytes.
- Found Plex channel activation, not Tunerr guide serving, was the slow step: primary `/guide.xml` served in milliseconds, but Plex's full 385-channel activation PUT exceeded the old 60s client timeout.
- Live repair: sent full primary and sports channelmaps with a longer timeout; Plex now reports enabled `ChannelMapping` rows: primary `385/385`, sports `79/79`.
- Code fix: raised `ActivateChannelsAPI` timeout to 5 minutes and removed token-bearing activation URLs from timeout errors.
- Verification: `go test -count=1 ./internal/plex ./cmd/iptv-tunerr` passed; patched binary installed on `kspls0`; both Tunerr services restarted and `/discover.json` checks passed.

## 2026-05-12 - Fix external Plex Live TV abuse-block false positive

- External user reported the Plex Live TV provider unavailable again.
- Found the live proxy had temporarily blocked the user's apparent source after repeated missing-token Live TV probes, and the source-level block was also rejecting later `/media/providers` requests that carried valid Plex tokens.
- Immediate live fix: cleared the persisted abuse-block state and restarted `plex-live-tv-proxy.service`; the affected source resumed `elevated_live_tv` requests immediately.
- Code fix: source blocks now apply only after checking for an authorized inbound Plex token. Owner tokens and tokens already authorized for the Plex server bypass the source block; missing/unauthorized tokens remain blocked or cooled down.
- Verification: public `/identity` returned `200`, public no-token `/livetv/dvrs` returned `403`, all media services remained active, and `go test -count=1 ./cmd/iptv-tunerr ./internal/plexlabelproxy` passed.

## 2026-05-18 - Prepare v0.1.79 Plex DVR token-audit release

- Promoted the repeated URL-decoding DVR classifier hardening, safe subscription-save diagnostics, and Web UI smoke retry fix into the `v0.1.79` changelog section.
- Confirmed the prior `v0.1.78` release workflow eventually completed successfully, including Discord, Matrix, and package-channel dispatch.
- Verification before release prep: focused proxy tests, direct binary smoke, and full `./scripts/verify` passed.

## 2026-05-18 - Audit Plex Live TV token elevation gaps

- Relaxed Live TV/XMLTV text detection for repeated URL-encoding so Plex DVR save hints that arrive only as double-encoded `ratingKey` values still borrow owner tuner entitlement.
- Added safe access logging for `/media/subscriptions*` requests even when they are intentionally not elevated; logs include redacted query-key names, status, token fingerprint, and no raw values.
- Checked recent live proxy logs for fresh post-release subscription denials; the sampled window showed no new failing DVR traffic.
- Verification: `go test -count=1 ./internal/plexlabelproxy` passed.
- Follow-up: fixed a binary-smoke Web UI sidecar port-collision retry bug discovered during full verification; the tuner process can stay alive after only the sidecar listener fails, so the smoke script now kills/retries based on bind-failure log evidence.
- Verification: direct `bash scripts/ci-smoke.sh` passed; full `./scripts/verify` passed after the smoke retry fix.
- Live deploy: installed the patched proxy binary and restarted only the Live TV proxy service.
- Live validation: a no-token double-encoded XMLTV `hints[ratingKey]` subscription save probe logged `live_tv=true` with redacted query keys and was denied before elevation; a no-token library subscription probe stayed `live_tv=false` and logged redacted query keys/status.

## 2026-05-18 - Prepare v0.1.78 Plex DVR release

- Promoted the shared-user Plex DVR subscription-save classifier fix into the `v0.1.78` changelog section.
- Included release-readiness generated audit metadata in the release-prep dirty tree as requested.
- Verification: `./scripts/release-readiness.sh` passed; optional macOS and Windows package lanes were skipped by default.

## 2026-05-12 - Harden Plex Live TV proxy abuse controls

- Added env/CLI knobs for Live TV bad-source blocking threshold/window/duration, denied source+token authorization cooldown, optional persisted block state, and audit summary interval.
- Changed source identity handling to prefer trusted `CF-Connecting-IP`, then trusted `X-Forwarded-For`, then socket remote address; forwarded source headers are trusted only from loopback/private frontend peers.
- Added optional persisted JSON block/cooldown state so bad actors remain blocked across proxy restarts without storing Plex tokens.
- Added aggregate `plexlabelproxy_audit_summary` counters for elevated, denied, cooldown, cache-hit/cache-miss, and blocked requests.
- Updated `docs/scripts/validate-plex-live-tv-proxy.sh` to verify owner success, random/no-token denial, optional shared-user success, and repeated bad-attempt blocking.
- Verification: `bash -n docs/scripts/validate-plex-live-tv-proxy.sh`, `go test -count=1 ./internal/plexlabelproxy ./cmd/iptv-tunerr`, and `./scripts/verify` passed.

## 2026-05-12 - Validate v0.1.63 live Plex/Tunerr/proxy stack

- Confirmed GitHub `v0.1.63` release, CI, Docker, CodeQL, and Gitleaks completed successfully.
- Reinstalled the live proxy binary with `-X main.Version=v0.1.63`; `/opt/iptvtunerr/iptv-tunerr-proxy --version` now reports `v0.1.63`.
- Live services checked: Plex host, proxy, primary Tunerr bridge, sports Tunerr bridge, frontend tunnel, and VODFS services are running.
- Tunerr endpoints checked: primary and sports `/discover.json`, `/lineup.json`, `/lineup_status.json`, and `/guide.xml` all return `200`.
- Plex DVR state checked: two intended Tunerr DVRs, both enabled, with 479 and 92 enabled channel mappings.
- Entitlement checks: local and public Live TV owner-token paths return `200`; public no-token and fake-token Live TV paths return `403`; local non-Live-TV no-token path returns Plex `401` without entitlement audit noise.
- Added automated proxy coverage for an external shared user coming through forwarded frontend headers: shared token is authorized, Live TV request is elevated to owner token, source headers are retained for audit context, and raw tokens are not logged.
- Verification: `go test -count=1 ./internal/plexlabelproxy` passed; `./scripts/verify` passed.

## 2026-05-20 - Fix title-only Plex recording identity for short recurring shows

- Followed tester feedback that Record appeared to work for `etalk` but the guide did not show a red recording marker.
- Found Plex had created a title-only subscription `tv.plex.xmltv://movie/etalk` at `2026-05-20 18:00:08 CST`, while `/media/subscriptions/scheduled` had no `etalk` grab. Proxy logs showed no tester subscription POST, so the remaining issue was guide identity, not proxy save classification.
- Patched XMLTV output so metadata-poor short recurring rows such as `etalk` get date-specific `sub-title`, `date`, and deterministic `episode-num system="iptvtunerr"` fields; rows with existing episode metadata are preserved.
- Deployed the patched binary to the live tuner host, restarted primary/sports/proxy services, verified live `/guide.xml` now includes stable identity on `etalk` rows, forced Plex guide reloads for both DVRs, and deleted stale title-only subscription `783`.
- Verification: focused XMLTV tests and `go test -count=1 ./internal/tuner` passed.

## 2026-05-20 - Harden shared-user Plex DVR scheduled-recording visibility

- Patched the Live TV entitlement proxy so read-only `/media/subscriptions*` detail and scheduled-recording paths borrow owner tuner entitlement as DVR discovery, except `/media/subscriptions/template`, which still requires Live TV/XMLTV evidence.
- Kept mutating subscription edits scoped to XMLTV evidence and broadened form-body scanning to recognize Plex `hints[...]` fields such as `hints[ratingKey]`.
- Added regression coverage for subscription detail reads, scheduled detail reads, and body-carried XMLTV hint fields.
- Documented the new recurring Plex post-save detail-read loop in `memory-bank/recurring_loops.md`.
- Verification: `go test -count=1 ./internal/plexlabelproxy` passed; `./scripts/verify` passed.
- Live deploy: installed the patched proxy binary to the standalone Live TV proxy service and restarted `plex-live-tv-proxy.service`.
- Live validation: proxy `/identity` returned `200`; owner-token `/media/subscriptions` and `/media/subscriptions/scheduled` returned `200`; no-token `/media/subscriptions/42` returned `403`.

- 2026-05-18: Added reusable public package-channel smoke validation. New `packaging/smoke/package-smoke` installs from release/package channels, records JSON/JUnit/log evidence, checks requested-version reporting, and supports cleanup hooks. GitLab now has a tag-only `post_release_validate` stage for container, Ubuntu, Fedora, AUR, and Snap channels; GitHub has equivalent disabled `workflow_dispatch` scaffolding. Verification: shell syntax, YAML parsing, evidence success/failure checks, and `git diff --check` passed.

## 2026-05-12 - Block repeated bad Plex Live TV elevation attempts

- Added an in-process temporary block for repeated missing-token or unauthorized-token Live TV elevation attempts from the same apparent source.
- Default policy: 5 failed Live TV elevation attempts within 5 minutes blocks that source from Live TV entitlement paths for 30 minutes; ordinary non-Live-TV paths are not blocked by this guard.
- Added redacted audit outcomes for block creation (`bad_actor_blocked`) and blocked requests (`blocked_bad_actor`).
- Verification: `go test -count=1 ./internal/plexlabelproxy` passed; `./scripts/verify` passed.
- Live deploy: installed the patched proxy binary and restarted `plex-live-tv-proxy.service`.
- Live validation: `/library/sections` without a token returned `401` without an audit denial; six bad Live TV requests from a synthetic source returned `403` for the first five and `429` for the sixth, with redacted block audit logs.
- Monitoring: watched the live audit journal for 3 minutes after deploy; observed authorized Live TV elevation only, plus the synthetic block validation.

## 2026-05-12 - Add Plex Live TV proxy security audit logging

- Added redacted `plexlabelproxy_audit` log lines for Live TV owner-token elevation, missing-token denial, and unauthorized-token denial decisions.
- Audit fields include method, path, Live TV classifier state, remote address, proxy source headers, and a SHA-256 token fingerprint; raw Plex tokens are not logged.
- Updated the Live TV entitlement proxy runbook with audit queries for operator checks.
- Verification: `go test -count=1 ./internal/plexlabelproxy` passed; `./scripts/verify` passed.
- Live deploy: rebuilt and installed the proxy binary, restarted `plex-live-tv-proxy.service`, and confirmed live missing-token/fake-token probes return `403` while emitting audit lines.

## 2026-05-20 - Fix stale Plex recording marker for generic live sports rows

- Found Plex had a stale DVR subscription keyed only to `tv.plex.xmltv://movie/Live%3A%20NBA%20Basketball`, so every current `Live: NBA Basketball` XMLTV row could inherit the old recording marker.
- Patched XMLTV output so recurring event-like rows keep their visible title but gain date-specific `sub-title`, `date`, and deterministic `episode-num system="iptvtunerr"` fields, preventing Plex from collapsing future events into the same title-only movie identity.
- Broadened coverage beyond the observed NBA row to all `Live:` rows and generic sports event titles such as plain `NBA Basketball`.
- Added regression tests for both the external XMLTV remap path and the real merged EPG provider-import path.
- Deleted the stale Plex subscription, deployed the patched live Tunerr binary, restarted both Tunerr bridge services, and forced Plex guide reloads for both DVRs.
- Verification: `./scripts/verify` passed; live guide rows now include date/subtitle/episode identity fields; Plex subscriptions list is empty; primary/sports/proxy services are active; direct affected TSN stream returned MPEG-TS data.

## 2026-05-21 - Fix short recurring show recording identity and harden release channels

- Found Plex saved the tester's `etalk` attempt as title-only `tv.plex.xmltv://movie/etalk` with no scheduled grab, while proxy subscription reads were healthy.
- Patched XMLTV output so metadata-poor short recurring shows get date-specific `sub-title`, `date`, and deterministic `episode-num system="iptvtunerr"` fields without overwriting existing upstream episode metadata.
- Deployed the patched binary to the live tuner host, restarted Tunerr/proxy services, verified `etalk` guide rows now carry stable identity, reloaded both Plex DVR guides, and deleted the stale title-only subscription.
- Investigated `v0.1.81` package-channel failures: Docker hit a transient Docker Hub DNS timeout, COPR lacked `requests-gssapi` for configured GSSAPI auth, and Launchpad rejected the PPA upload after Actions reported success because the `.dsc` was not readable during incoming processing.
- Hardened release workflows: Docker build/push retries once, COPR installs `requests-gssapi`, and PPA upload validates the `.changes` file manifest then uploads payloads, `.dsc`, and `.changes` with retries in a safer order.
- Follow-up: `v0.1.82` Docker still failed because the BuildKit container could not resolve `registry-1.docker.io` through `8.8.8.8`; patched BuildKit setup to use explicit DNS servers and the Docker Hub mirror before cutting `v0.1.83`.
- Follow-up: `v0.1.83` Docker still used `8.8.8.8` despite inline DNS config, so the workflow now generates BuildKit DNS config from the runner resolver; COPR also now prefers configured API token credentials before attempting Fedora OTP/Kerberos fallback auth.
- Release: tagged and published `v0.1.84`; GitHub Release, Docker, AUR, PPA, COPR, CI, CodeQL, Gitleaks, and local-identity checks completed successfully. Launchpad PPA acceptance still requires watching asynchronous Launchpad email after the green upload job.
- Verification: focused XMLTV tests, `go test -count=1 ./internal/tuner`, YAML parsing for edited workflows, `git diff --check`, and `./scripts/release-readiness.sh` passed.

## 2026-05-20 - Release and deploy v0.1.80

- Committed the full requested dirty tree, including unrelated files, as `984b24e` and pushed `main`.
- Tagged and pushed annotated release tag `v0.1.80`.
- Published GitHub release `v0.1.80` with binary archives, raw binaries, package assets, `SHA256SUMS.txt`, and the release manifest.
- Deployed the built `v0.1.80` binary to the live network primary/sports Tunerr services and Live TV proxy service, restarted all three services, and confirmed both Tunerr `/readyz` endpoints report ready.
- Verification: `./scripts/verify`, `./scripts/release-readiness.sh`, local service health checks, live guide identity spot checks, and GitHub release asset publication passed.
- Follow-up: Docker tag workflow initially failed on a transient Docker Hub DNS lookup and was rerun; GitHub Actions status was still queued/in cleanup at handoff while the GitHub release and live deploy were complete.

## 2026-05-12 - Harden Plex Live TV entitlement proxy

- Found the live `plex-live-tv-proxy.service` was running `-elevate-all`; unauthenticated public requests to the media frontend returned `200`, so the proxy was effectively acting as an owner-token deputy for anyone who could reach it.
- Added proxy-side elevation gating: missing inbound Plex tokens are never elevated, and production CLI wiring validates inbound tokens against PMS `/library/sections` before borrowing the owner token.
- Narrowed Live TV elevation classification to known Live TV paths/helpers and safe methods, with `POST /playQueues` allowed only for Live TV stream starts.
- Updated runbook/reference/systemd docs to describe the no-friction model: Plex clients keep sending their own Plex tokens; only already-shared users can borrow owner tuner entitlement for Live TV.
- Verification: `./scripts/verify` passed; `./scripts/release-readiness.sh` passed.
- Live deploy: installed patched `/opt/iptvtunerr/iptv-tunerr-proxy`, backed up the previous binary/service under `/opt/iptvtunerr/backups/`, switched `plex-live-tv-proxy.service` from `-elevate-all` to `-elevate-live-tv -neutralize-owner-history`, and restarted it.
- Live validation: owner token returns `200`; fake token returns `401` for `/library/sections` and `403` for `/livetv/dvrs`; missing token returns `401` for libraries and `403` for Live TV; public direct `media.example.com:32400` timed out.

## 2026-05-12 - Clarify k3s remains supported

- User clarified the deployment boundary after `v0.1.59`: k3s is still a supported user/lab deployment mode; the removed fallback was only the local production split-brain path.
- Added `docs/how-to/k3s-deployment.md` with Secret, Deployment, Service, probe, Plex reachability, HDHomeRun discovery, and multi-DVR ownership guidance.
- Updated deployment docs, README, docs index, and changelog wording to include k3s while preserving the rule that the local production host is systemd-owned.
- Verification: `./scripts/verify` passed; `./scripts/release-readiness.sh` passed.

## 2026-05-12 - Prepare v0.1.59 deployment-contract release

- Added release notes for DVR safety, token redaction, retired orchestration cleanup, and supported deployment contract.
- Documented supported deployment as binary, systemd, Docker/container-on-host, or k3s with one active Tunerr owner per Plex DVR identity.
- Documented duplicate/empty Plex DVR recovery order in Plex ops patterns.
- Verification: targeted retired-path searches were clean; `./scripts/verify` passed; `./scripts/release-readiness.sh` passed.

## 2026-05-12 - Remove old cluster Tunerr/Plex fallback

- Deleted live Tunerr/Plex remnants from the orchestration namespace, including stale Tunerr deployments and matching proxy/config/secret leftovers.
- Removed repo deployment artifacts for that path: manifest tree, cluster deploy workflows, deploy scripts, Plex runbooks, and cluster-specific helper scripts.
- Updated docs/scripts/code fixtures to stop pointing operators or agents at service-DNS DVR URLs, cluster commands, or cluster recovery paths.
- Active local production direction is systemd/bare-metal ownership; k3s remains supported for users/labs when it is the single Plex DVR owner for its identity.

## 2026-05-12 - Stop the Plex host Plex DVR zombie spam

- Root cause was duplicate registrars. Bare-metal systemd Tunerr services and the removed cluster Tunerr path were registering the same Plex device IDs/friendly names with different guide URLs. Plex accumulated empty `0/0` DVR rows and entered repeated `/livetv/dvrs` timeout / maintenance windows.
- Live fix kept the host/systemd Tunerr services as the single owner, installed the patched binary, and deleted twelve empty IPTV DVR rows.
- Code fix: the watchdog no longer re-registers solely because Plex marks a device `dead` while mappings remain healthy; activation request timeout errors redact token-bearing URLs.
- Verification at that point: `./scripts/verify` passed.

## 2026-06-16 - Resolve open PR and security queues

- Inspected the full open GitHub queue: Dependabot PRs #22, #23, #26, #27, #28, and #29; Dependabot security alerts for `esbuild` and `react-router`; code scanning; secret scanning; and open issues.
- Landed one consolidated update on `main`: Vite/React tooling plus Node 22 pinning, React Router 6.30.4, Go `x/crypto` 0.53.0, Go `x/net` 0.56.0, vendored Go module refresh including `x/sys` 0.46.0, and `actions/checkout@v6` / `actions/upload-artifact@v7` in the disabled package-smoke workflow.
- Rebuilt the shipped Web UI static bundle and updated the changelog so the dependency/workflow changes pass the repo changelog gate.
- Closed superseded Dependabot PRs #22, #23, #26, #27, #28, and #29 with explicit resolution comments after the consolidated commit landed.
- Final GitHub state: open PRs, open Dependabot alerts, open code-scanning alerts, open secret-scanning alerts, and open issues are all empty.
- Verification: `npm --prefix web audit` reported zero vulnerabilities; `go run golang.org/x/vuln/cmd/govulncheck@latest ./...` reported no called Go vulnerabilities; `npm --prefix web run build`, `git diff --check`, `./scripts/check-local-identity-leaks.sh`, and full `./scripts/verify` passed.
- GitHub verification: CI, CodeQL, Gitleaks, Dependency Graph, and Local Identity checks passed for the consolidated dependency/security commit.

## 2026-06-16 - Commit dirty tree and publish v0.1.85

- Fast-forwarded local `main`, reapplied the requested dirty and unrelated tree, resolved generated-file conflicts, regenerated generated reports, promoted the changelog, and committed the full requested tree as `1c7fcd7`.
- Published `v0.1.85`: pushed `main`, pushed the annotated `v0.1.85` tag, and confirmed the GitHub Release workflow published release assets and manifest/checksum assets.
- Release content: Plex/PMS canonical env preference and startup drift warnings, Live TV proxy rolling cleanup classifier tightening, PR/security dependency upgrades from the consolidated sweep, docs/changelog/memory updates, and generated audit state.
- Verification before release: focused PMS/runtime/proxy/setupdoctor tests, changelog gate, local identity scan, staged diff check, and full `./scripts/release-readiness.sh` passed.
- GitHub verification for the release commit: Release, Docker, AUR, PPA, main CI, CodeQL, Gitleaks, and Local Identity checks completed successfully.
- COPR follow-up: initial COPR publish failed because the configured COPR API token was invalid or expired. Pushed `f5c79db` to retry configured Fedora GSSAPI fallback after token-auth expiry and reran COPR for `v0.1.85`.
- COPR final state: rerun `27634610662` still failed before upload. The workflow attempted fallback, but COPR returned a non-JSON response for write auth; browser GSSAPI login returned `401 Unauthorized`; OIDC required Fedora username/password/OTP; no readable local/OpenBao replacement secret was available.
- Filed known issue: COPR package publishing requires rotating `COPR_LOGIN`/`COPR_TOKEN` or adding valid COPR Kerberos keytab secrets, then rerunning `release-copr.yml` for `v0.1.85`.

## 2026-06-17 - Restore COPR publishing for v0.1.85

- Regenerated the COPR API token from the logged-in COPR API page after user confirmation, stored the values only in restricted temp files, verified local COPR CLI write auth, and rotated the `COPR_LOGIN`/`COPR_TOKEN` GitHub Actions secrets.
- Reran `release-copr.yml` as run `27710982704`; COPR auth and upload passed, proving the new token works.
- Found the successful upload used stale SRPM `0.1.78` because the self-hosted runner retained `~/rpmbuild/SRPMS` from an earlier release and the workflow selected the first match with `find ... -quit`.
- Patched `release-copr.yml` in commit `892e825` so COPR publishing disables the flaky Go cache restore, builds SRPMs under an isolated temporary RPM topdir, tests the exact expected SRPM name, copies it to relative `dist/`, and uploads only that explicit file.
- Reran the patched COPR workflow as run `27711455455`; it uploaded `dist/iptvtunerr-0.1.85-1.src.rpm`, created COPR build `10612565`, and `copr-cli watch-build 10612565` reported `succeeded`.
- Verification: YAML parsing for the workflow, local SRPM build smoke for `iptvtunerr 0.1.85-1`, changelog gate, local identity scan, `git diff --check`, GitHub CodeQL/Gitleaks/Local Identity, COPR workflow success, and external COPR build success passed. Local `actionlint` was unavailable.

## 2026-07-07 - Address Chocolatey moderation feedback

- Read the Chocolatey `iptvtunerr` `0.1.68` moderation page and confirmed the actionable automated review items: add `iconUrl`, `packageSourceUrl`, `releaseNotes`, and at least one enhanced software metadata URL such as docs, bug tracker, or project source. The human reviewer also asked for the author/owner fields to be checked and noted that stale `0.1.68` can be rejected so the next package version matches the software.
- Updated `packaging/chocolatey/iptvtunerr.nuspec` with `owners`, a controlled package icon URL, package/project source URLs, docs URL, bug tracker URL, and release notes URL for the current `v0.1.85` line.
- Added `docs/assets/iptvtunerr-icon.svg` for the Chocolatey package icon.
- Corrected `packaging/chocolatey/tools/chocolateyinstall.ps1` so the explicit shim target points at the nested release ZIP executable path, `iptv-tunerr-$releaseTag-windows-amd64\iptv-tunerr.exe`.
- Hardened `.github/workflows/publish-chocolatey.yml` so the `Pack and push` step rewrites the full nuspec and install script at runtime before packing. This lets an existing tag such as `v0.1.85` be republished with corrected Chocolatey metadata even though the tag itself predates the packaging fix.
- After commit `f09c6d5` was pushed, the first Chocolatey dispatch queued indefinitely because no online runner matched the old Windows runner labels. Canceled that queued run and changed Chocolatey publishing to the repo Linux runner pool, using `dotnet pack` against the nuspec and `dotnet nuget push` to publish the generated `.nupkg`. The first Linux dispatch reached `actions/setup-dotnet` but failed because it tried to install under `/usr/share/dotnet` without permission; the follow-up constrains `DOTNET_INSTALL_DIR` to runner temp.
- A follow-up Linux dispatch then hung in the release ZIP download step on the reused self-hosted workspace, so the workflow now downloads the Windows ZIP into a runner-temp asset directory with timeout-bounded `curl` retries and hashes that explicit file during packing.
- Headless checks confirmed the current package page still lists `0.1.68` as `Waiting for Maintainer`, while the `v0.1.85` workflow now gets through checkout, setup-dotnet, tag guard, asset download, and package creation before Chocolatey returns `403 Forbidden` at `https://push.chocolatey.org/api/v2/package/`.
- Attempted the exact-version `v0.1.68` moderation update, which is the Chocolatey-documented path for changes during moderation, but the old checkout's tag guard predated ancestor mode and rejected the older tag before push. The Chocolatey workflow now performs the ancestor guard inline from the current workflow file so old moderation tags can be republished.
- The next exact-version `v0.1.68` dispatch pushed successfully, but raw-package inspection showed `dotnet pack` had rewritten the root nuspec and dropped `packageSourceUrl`, `projectSourceUrl`, `docsUrl`, and `bugTrackerUrl`. Patched the workflow to replace the packed root nuspec with the exact Chocolatey nuspec and assert all moderation metadata tags before push.
- The first packed-nuspec preservation dispatch hung inside the monolithic PowerShell pack/push script before any native command output reached the log; a second bounded PowerShell attempt still hid the stall before markers printed. Patched the workflow to split prepare/push into Bash steps, use a unique temporary pack directory, emit progress markers, and bound the steps with GitHub timeouts.
- Reran `Publish Chocolatey` for `v0.1.68` as run `28960144574`; the run passed, Chocolatey returned `Created`/`Your package was pushed`, raw `.nupkg` inspection confirmed the moderation metadata and nested executable path are present, and the public Chocolatey page now shows status `Updated` with July 8, 2026 update/published dates.
- Updated the release-channel guide and changelog with the moderation state and remediation.
- Verification: `xmllint` on the nuspec and SVG, PowerShell parser checks, extracted workflow parser checks after replacing GitHub expressions, extracted Bash run-block syntax checks, simulated `Pack and push` dry run against old `v0.1.85` tag contents, local Bash prepare-step simulation, local packed-nupkg metadata inspection, local `dotnet pack` smoke for the Chocolatey nuspec, install-script shim-path stub test, `git diff --check`, local identity scan, and full `./scripts/verify` passed. `scripts/verify` regenerated tracked generated scan files.

## 2026-09-30 - Audit local Tunerr/Plex deployment and playback

- Confirmed the workspace checkout was `a7b8c30`, 24 commits behind its tracked `main`; the GitHub `main` tip was `c6cbc9bf`. No existing local edits were discarded.
- Confirmed the local machine had no Tunerr listener or service. On the Plex host, the primary, sports, and Live TV proxy services were active and last started on 2026-09-16, before release `v0.1.86` was published.
- Recent tuner logs showed `/readyz`, `/lineup.json`, and sports `/guide.xml` requests returning `200` with non-empty lineup responses. No `/stream/` requests appeared in the sampled recent tuner or proxy journals, so provider playback was not proven.
- Plex had one current direct-play library episode and no Live TV session or transcode. Recent Plex error logs had no Live TV/Tunerr failure clue.
- The Live TV watchdog service was inactive with its latest saved snapshot dated 2026-06-18. The ingress and media tunnel were active, though the latest media tunnel health-check service invocation failed while its timer remained active.
- Verification: read-only service status, bounded system/Plex logs, active session and transcode summaries, and GitHub release metadata. No tests, deployment changes, or restarts were performed. The installed binary version and end-to-end stream remained unverified because the available host diagnostics did not expose a safe binary-version or arbitrary local HTTP probe.

## 2026-09-30 - Implement repository-owned opportunity fixes

- Changed Plex internal-fetcher adaptation so explicit per-channel profile overrides win over the global `IPTV_TUNERR_PLEX_INTERNAL_FETCHER_PROFILE` fallback; documented channel-ID, guide-number, and TVG-ID precedence.
- Migrated public GitHub workflow jobs from self-hosted runners to GitHub-hosted Ubuntu/Windows runners, removing private checkout/tool paths from public action logs.
- Updated Matrix release announcements to include the generated curated release body in bounded, escaped messages and to replace same-day retry chunks. Added a release-note fragment; the next tagged release will confirm Matrix delivery.
- Wired Windows Smoke to run for relevant `main` pushes. The new native Windows run passed: [36793770645](https://github.com/snapetech/iptvtunerr/actions/runs/36793770645).
- Reconciled release evidence: AUR, PPA, and COPR publisher workflows succeeded for `v0.1.86`; its GitHub Release contains `.deb` and `.rpm` assets. Chocolatey `0.1.68` is approved and Winget PR 374269 for `0.1.68` merged. The manual Windows publishers have not submitted `v0.1.86`; Snap publishing is not configured.
- The transient `TestServer_reapplyDeferredGuidePolicyDoesNotCumulativelyShrink` failure did not recur. The unchanged retry had passed earlier, and current-main CI is green.
- Push evidence: commits `acabc21` and `5717246` advanced GitHub `main` from `c6cbc9b` by fast-forward. [CI run 36793770646](https://github.com/snapetech/iptvtunerr/actions/runs/36793770646), [CodeQL 36793770611](https://github.com/snapetech/iptvtunerr/actions/runs/36793770611), [Gitleaks 36793770617](https://github.com/snapetech/iptvtunerr/actions/runs/36793770617), [Local Identity 36793770643](https://github.com/snapetech/iptvtunerr/actions/runs/36793770643), and Windows Smoke passed.
- Static verification: `gofmt`, `git diff --check`, and the extracted Matrix shell block (`bash -n`) passed. No tests ran locally; normal GitHub push workflows ran remotely. No new release, external package submission, or live host change was made.
- GitLab was left unchanged because its ref listing continues to fail with a multi-pack-index signature error. The Snap publisher, `v0.1.86` Windows package submissions, the next Matrix delivery, and host-managed watchdog schedule remain in [opportunities.md](opportunities.md).

## 2026-09-30 - Add curated release notes and rich Discord announcements

- Ported SeerrNG's validated release-note fragment format, PR template, preview, staged validation, and CI fragment-or-internal-only gate to Tunerr. Fragments record category, audience, area, required action, and breaking status and are scanned for private local identity terms.
- Added release preparation tooling that prepends a versioned changelog section from fragments since the preceding tag while retaining all older sections. CI and tag release checks verify tag coverage, immutable published changelog sections, append-only shipped fragments, and exact fragment-to-changelog content.
- Changed the Discord release job to send the full GitHub release body as bounded embeds, verify each webhook response, and fail the announcement when the required secret or a message is missing. The existing Matrix message remains unchanged; a follow-up opportunity is filed.
- Updated release documentation and removed stale references that described an `[Unreleased]` section as the current backlog. No published tag or historical changelog section was changed, and no release was created.
- Verification: Node and Bash syntax checks, CI/Release YAML parsing, and `git diff --check` passed. Full `scripts/verify` and Go tests were not run.

## 2026-10-01 - Fix smoketest timeout data loss and publish v0.1.87

- Fixed the catalog smoketest so the global time budget cancels outstanding probes without interpreting interrupted or untested channels as failures. Completed probe failures remain removable, timeout-canceled results are not cached as failures, per-probe timeouts are honored, and the CLI reports passed/failed/untested/invalid/kept counts.
- Added a synthetic 24,908-channel timeout regression in `internal/indexer/smoketest_timeout_test.go`; it confirms channels remain when the five-minute budget expires. `./scripts/release-readiness.sh`, `./scripts/verify`, and Go tests passed.
- Published immutable tag and GitHub Release `v0.1.87` from `7f93b23`; release notes and Discord/Matrix announcements completed. No tag or commit history was rewritten.
- Pushed channel recovery commits `f82898c`, `04b455c`, and `793c665` to GitHub `main` by fast-forward. CI `36809767918`, CodeQL `36809767909`, Gitleaks `36809767913`, and Local Identity `36809767934` passed. `./scripts/verify`, `git diff --check`, and local identity checks passed.
- Recovered COPR `0.1.87-1`; AUR reports `0.1.87-1`; Chocolatey serves `0.1.87`. Launchpad Noble/Jammy source builds `33805213` and `33805214` succeeded, but source publications remained `Pending` with no apt binaries when checked; PPA workflow `36809148695` is still waiting.
- Fixed hosted BuildKit DNS with host networking. Docker run `36810312961` built all three platforms and pushed GHCR and Docker Hub `snapetech/iptvtunerr` `latest` and `v0.1.87` at matching digest `sha256:baab1bd9ff3a640ee951c2e994f626f2187e9a1469b204c132433ca6a4831a6f`. Pulled that image and verified the app version, `ffmpeg`, and `ffprobe`. Docker Hub denied `keefshape/iptvtunerr` with `insufficient_scope`, leaving that compatibility namespace stale.
- Remaining external gates: Snap stable is `0.1.78` because the Store credential was rejected; Winget PR [#444749](https://github.com/microsoft/winget-pkgs/pull/444749) is open for review; Docker Hub needs write access for the configured identity on `keefshape/iptvtunerr`; Launchpad has not yet published the built amd64 binaries.

## 2026-10-01 - Reconcile v0.1.87 release-channel status

- Verified Microsoft merged Winget PR [#444749](https://github.com/microsoft/winget-pkgs/pull/444749), submitting package version `0.1.87`.
- Launchpad Noble and Jammy source builds succeeded; publisher run `36809148695` remains active while waiting for the resulting amd64 binaries to publish.
- Per the user's instruction, deferred further Snap and Docker Hub publisher work for now. Snap stable remains `0.1.78`; the Docker Hub compatibility image `keefshape/iptvtunerr` remains stale after the registry denied write scope. The already published `snapetech/iptvtunerr` and GHCR images remain at `.87`.
- Updated the current task, known-issue and opportunity records, release-channel work breakdown, and release-channel guide to reflect the merged Winget submission and the requested deferrals.
- Verification: `git diff --check` and the repository local-identity scan passed; no application code changed and no additional tests were run.

## 2026-09-30 - Complete curated release notes and historical changelog coverage

- Added Seerrng-style validated release-note fragments, changelog preparation and tag coverage tooling, and full-content Discord embeds in commit `63f4aac`.
- CI for `63f4aac` passed the release-note fragment gate but found 17 already-published GitHub releases with no changelog section. GitHub confirmed tags `v0.1.37` and `v0.1.49` have no published Release.
- Added dated link-only sections for the 17 releases, a reasoned exception registry for the two no-release tags, and a documented history audit. Existing changelog sections were preserved byte-for-byte. Pushed follow-up `585d204` to GitHub `main` as a normal fast-forward; no tags or releases were created.
- Verification: changelog coverage passed for 79 stable tags including the two exceptions; release-note gate, JavaScript syntax, local identity scan, and diff checks passed. CI retry `36785910764` attempt 2 passed full `scripts/verify`, binary smoke, and release asset build/validation; CodeQL, Gitleaks, and Local Identity checks passed.
- Observation: the first CI attempt for `585d204` failed once in `TestServer_reapplyDeferredGuidePolicyDoesNotCumulativelyShrink`; the unchanged retry passed. Filed as an opportunity to investigate if it recurs. No Go tests were run locally.

## 2026-10-01 - Replace scoreboard proposal with M3U Web Picker Sports Automation

- Corrected the initial reference research after the user supplied `https://github.com/zschmook/m3u-web-picker`. The reference implements provider/XMLTV sports automation with optional API-Sports canonical MLB, NFL, and NCAA Football schedules, and publishes temporary event channels in a namespace separate from saved manual channels. The earlier scoreboard interpretation was wrong and remains superseded by this entry.
- Replaced the scoreboard page/client with fixed-host API-Sports adapters, normalized schedules, a bounded persistent date cache with stale fallback and quota status, persisted operator rules, strict team/time matching against Tunerr's current lineup and merged XMLTV, and independent sports M3U/XMLTV feeds routed through Tunerr's stream gateway.
- Added operator-gated configuration, events, status, and refresh routes; WebUI controls for datasets, teams, schedule windows, cache status, matched feeds, and playback; docs and memory-bank updates. Recorded remaining alias and live-provider validation gaps in `opportunities.md`.
- Verification: changed Go files passed `gofmt -s -l`, `go vet ./...`, and `go build -o /dev/null ./cmd/iptv-tunerr`; `cd web && npm run build` passed. The repository's full `gofmt -s -l .` also reports formatting differences in vendored dependencies, which were left untouched. Tests were not run per the task instruction. No commit, push, or release was requested.

## 2026-10-01 - Integrate and release API-Sports Sports Automation

- Completed the operator WebUI, API, generated sports M3U/XMLTV feeds, documentation, and README TOC integration, then published immutable release `v0.1.88`.
- GitHub Release, GHCR `latest` and version tags, AUR, COPR, Chocolatey, and Winget completed. Snap and Docker Hub were skipped per the user's instruction. The full release-readiness gate, repository verification, WebUI production build, release asset checks, and CI/security workflows passed; current CodeQL and Dependabot alert counts are zero.
- Pushed Launchpad retry fixes by normal fast-forward, preserving the release tag. Exact Jammy and Noble source packages are published; both amd64 builds report `Successfully built` on the latest check, but Launchpad has not published either exact binary. PPA run [36893644836](https://github.com/snapetech/iptvtunerr/actions/runs/36893644836) failed during earlier polling; SPH-008 remains open until the existing binaries reach `Published`.

## 2026-10-01 - Add self-service API-Sports credentials and release v0.1.89

- Added a masked API key editor to the authenticated Sports page, backed by a protected write-only endpoint and an owner-only state file. Environment-managed credentials remain read-only and take precedence; saved keys apply immediately without restarting Tunerr. Fixed the empty `team_rules` response that crashed the Sports page and documented setup and secret handling.
- Published immutable release `v0.1.89` from the self-service setup, UI crash fix, refreshed verification baselines, and release changelog.
- Verification: Go build and WebUI production build passed; `./scripts/release-readiness.sh` passed, including repository verification, Go tests, smoke checks, and focused suites. Release-note validation and changelog tag coverage passed. `npm ci` reported zero vulnerabilities.

## 2026-10-01 - Add NBA schedules and fix catalog path configuration

- Made `IPTV_TUNERR_CATALOG_PATH` the preferred catalog setting across runtime configuration, CLI help, deployment examples, the local QA helper, and the AUR systemd environment file. Kept `IPTV_TUNERR_CATALOG` as a compatible fallback.
- Added the API-NBA v2 `standard` dataset with season-start year handling, response normalization, independent product quota tracking, and a Sports page quota view. Clarified that the operator settings route accepts `PUT` or `PATCH`; `POST` returns 405.
- Reconfirmed the 24,908-channel smoketest timeout regression preserves untested rows. Updated the active backlog count for the new filesystem boundary test.
- Verification: `./scripts/release-readiness.sh`, focused config/sports/indexer tests, the 24,908-channel regression, WebUI `npm run build`, shell syntax checks, release-note preview/validation, and `git diff --check` passed. `npm ci` reported zero vulnerabilities.
- Prepared the changes for patch release `v0.1.90`; release publication follows the tagged commit.


## 2026-10-02 - Rotate Discord announcement webhook

- Replaced the `DISCORD_RELEASE_WEBHOOK` Actions secret in `snapetech/iptvtunerr` with the user-provided endpoint.
- Verification: GitHub secret listing confirms the secret name exists; repository tracked files contain no webhook ID. The value itself is not readable through GitHub's secret listing.

## 2026-10-19 - Harden Plex proxy owner-token lending

- Audit found the entitlement proxy forwarded `/livetv/../security/token` with the owner token (prefix classifier on an un-normalized path), never scrubbed owner tokens from elevated responses, let `-elevate-all` lend the owner token to owner-only PMS areas, and had an unbounded authorizer cache.
- Fixed: canonical-path gate on every elevation (`pathSafeForElevation`), Referer hints read only from Referer path/fragment, response scrubber (headers + textual/gzip bodies, fail-closed above 16 MiB, owner token swapped for the caller's own), owner-only denylist for `-elevate-all`, `-elevate-all` deprecated with warning (`-unsafe-elevate-all` acknowledges), bounded authorizer cache, constant-time token compares, `-owner-token-file`.
- Verification: new `hardening_test.go` fails on the old code and passes on the new; existing `internal/plexlabelproxy` suite unchanged and green.
- Opportunities filed: subscription write-evidence body fallback, live validation of the scrub on a real PMS (see `opportunities.md`).
## 2026-10-06 - Request-driven recording rules for SeerrNG

- Added exact-title (`title_equals`) and start-window (`start_after`/`start_before`) rule fields, applied consistently in rule preview, history, and recorder matching; unparsable bounds match nothing.
- `/recordings/rules.json` responses now include `features` (`rules_only_recorder`, `start_window`, `title_equals`); the field is never persisted.
- Added `catchup-daemon -rules-only` with `-recording-rules-file` (default `IPTV_TUNERR_RECORDING_RULES_FILE`). The daemon filters capsules by enabled rules before `-limit` via `BuildCatchupCapsulePreviewFiltered`, re-reads the rules file on change, and fails closed.
- Verification: new focused tests in `internal/tuner/recording_rules_seerrng_test.go`, existing rule tests, `go vet` for touched packages, `go build ./...`, and `go test -count=1 ./...` passed. Local Go 1.27 `gofmt -s -l .` flags vendored files (untouched). Branch is local only; no push or release.

## 2026-10-07 - Finish and push request-driven recording rules for SeerrNG

- Updated the Tunerr backlog count for the request-rule changes and made `scripts/ci-smoke.sh` portable across macOS and Linux by replacing GNU-only `sed -i` fixture edits.
- Committed the backlog count and smoke portability fix as `4c38764` and `751ae6b`, then pushed `feat/seerrng-recording-rules` to `origin` without changing the pre-existing `AGENTS.md` edit.
- Verification: the clean isolated `./scripts/verify` run passed release wiring, formatting, vet, shell syntax, all required verification steps, Go tests, build, and binary smoke. GitHub Local Identity run `37630122249` passed. No real IPTV provider was available, so no live provider result is claimed.

## 2026-10-19 - Rotate Chocolatey API key and republish v0.1.92

- Replaced the `CHOCO_API_KEY` Actions secret for `snapetech-org/iptvtunerr` with the latest Chocolatey key from Proton Pass. The value was not recorded in files or command output.
- Dispatched Chocolatey workflow run [39351964045](https://github.com/snapetech-org/iptvtunerr/actions/runs/39351964045) for `v0.1.92`. Tag validation, asset download, package preparation, and push all passed; Chocolatey returned `Created` and `Your package was pushed`.
- The Chocolatey package page reports `Pending automated review`; approval/public listing is still outstanding. Filed the publisher's `iconUrl` deprecation and unrecognized uninstall-script warnings in `opportunities.md`.

## 2026-10-19 - Unraid template moves to the main repo root

- Moved `iptvtunerr.xml` and `ca_profile.xml` to the repository root, pointed their URLs at the main repo, and removed `packaging/unraid`, `scripts/sync-platform-packages.sh`, the post-commit hook, and the pre-push package-sync block. The separate `iptvtunerr-unraid` companion repository was deleted at the operator's direction.
- Fixed the license rejection: `LICENSE` is now the canonical AGPL-3.0 text (the dual-license preamble and reflowed copy made GitHub report `other`). The commercial-license terms stay in `LICENSE-COMMERCIAL.md` and the README. Verify with `gh repo view OWNER/REPO --json licenseInfo`.

## 2026-10-19 - Security audit and remediation

- Hardened Control Deck authentication: locality checks now run before login throttling; login parsing is size-limited; failed-login tracking has bounded per-IP and overflow state; insecure random fallbacks were removed; browser-origin checks protect HTTP Basic mutations; and the embedded UI and server now share the documented CSRF header while accepting the legacy header.
- Hardened Plex subscription classification to recognize only known URL-encoded form fields and query keys. Oversized or unclassified request bodies are replayed intact to Plex.
- Closed the private identity denylist exposure in pull-request scans: a trusted scanner from the base commit reads PR files and history, and no PR code executes in the secret-bearing job. Read-only CI, scan, release, and publisher checkouts now disable persisted credentials; the stable-ref sync retains checkout auth because it performs a Git push.
- Updated `SECURITY.md`, feature guidance, known issues, opportunities, and the security release note. Remaining risks include unauthenticated LAN tuner operator routes, compatibility-scoped subscription evidence pending live Plex validation, root container execution, action tag pinning, reverse-proxy cookie trust, and unbounded guide duration inputs.
- Verification: `go vet ./...`, `go build ./...`, `gofmt`, dependency scans, shell checks, the local identity scan, and `git diff --check` passed. Actionlint passed with suppressions for two existing baseline diagnostics, which are filed in `opportunities.md`. Tests were not run. `govulncheck` found no reachable vulnerable code; its `x/crypto/openpgp` module advisory is not imported by the application (Tunerr uses the module's `bcrypt` package).

## 2026-10-19 - Publish v0.1.93 with categorized Discord announcements

- Updated the Discord release payload to show only curated user-facing changes under their release-note categories, with a direct link to release assets and checksums. GitHub retains the full commit list, asset inventory, and install notes.
- Published `v0.1.93` with 18 assets. Discord and Matrix announcement jobs passed. Docker, AUR, COPR, and Chocolatey publishers succeeded; Winget submitted PR [#456399](https://github.com/microsoft/winget-pkgs/pull/456399). PPA failed because the configured GPG signer had no secret key, so the overall Release workflow ended in failure after GitHub Release publication.
- Stable-ref run [39360483784](https://github.com/snapetech-org/iptvtunerr/actions/runs/39360483784) advanced `master` to `v0.1.93` and verified `:latest` at `sha256:81149fce942dc58183c15936e1f66f006b707cd515ffca27c9c94038efdca718`.
- Verification: main CI, CodeQL, Gitleaks, Local Identity Leak Check, release smoke, release asset validation, changelog fragment validation (3 fragments), and changelog tag coverage (86 stable tags) passed. `git diff --check` passed. Filed the prepared-changelog update loop in `recurring_loops.md`.

## 2026-10-20 - Restore Snap publishing and add repository security scans

- Removed the `publish-snap.yml` release skip and changed the release-channel wiring check to require Snap dispatch while retaining the generic deferred-channel control.
- Checked the newest Snap Store CI item in Proton Pass with its password masked. The existing `SNAPCRAFT_STORE_CREDENTIALS` repository secret succeeded; no key was created, replaced, or revoked.
- Published `v0.1.93` to Snap stable with workflow run [39361186479](https://github.com/snapetech-org/iptvtunerr/actions/runs/39361186479). The public [Snap Store page](https://snapcraft.io/iptvtunerr) shows `latest/stable 0.1.93`.
- Added Semgrep CE and Trivy scheduled/PR workflows, a local scan command, scanner maintenance command, and security-scanning documentation. Fixed the pre-commit hook's undefined repository-root variable and limited local Semgrep to one worker after the default parallel scan hit an `io_uring` allocation failure.
- Verification: `bash scripts/check-release-channel-wiring.sh`, shell syntax checks, `git diff --check`, and the staged pre-commit scan passed. Semgrep reported seven mutable action references in `release.yml`; the repository-wide SHA-pinning follow-up remains in `opportunities.md`. Push/CI verification is pending.

## 2026-10-20 - Close out Snap publishing recovery

- Pushed commit `143995a` to GitHub `main`; `master` remains at the stable `v0.1.93` tag.
- CI run [39362058325](https://github.com/snapetech-org/iptvtunerr/actions/runs/39362058325), CodeQL [39362058473](https://github.com/snapetech-org/iptvtunerr/actions/runs/39362058473), Gitleaks [39362058351](https://github.com/snapetech-org/iptvtunerr/actions/runs/39362058351), Local Identity [39362058284](https://github.com/snapetech-org/iptvtunerr/actions/runs/39362058284), Semgrep [39362058370](https://github.com/snapetech-org/iptvtunerr/actions/runs/39362058370), and Trivy [39362058275](https://github.com/snapetech-org/iptvtunerr/actions/runs/39362058275) passed.
- The `.93` Snap stable publication remains available; no new release tag or credential rotation was needed.
- Added configurable Trivy timeouts for slow initial vulnerability-database downloads: 20 minutes for filesystem scans and 30 minutes for database refresh.

## 2026-10-20 - Stabilize local Semgrep on restricted hosts

- Reproduced `io_uring_queue_init` allocation failures even with one worker. Configured the local scanner to use Semgrep's POSIX backend by default, with an environment override, and documented the workaround in [security-scanning.md](../docs/security-scanning.md).
- Retained the Trivy 20-minute scan and 30-minute database-refresh timeout controls from the shared checkout.
- Verification: shell syntax, release-channel wiring, `git diff --check`, and the staged pre-commit Semgrep scan passed; the staged scan reported zero findings in the two updated scanner scripts.

## 2026-10-20 - Fix local security scanner default mode

- Replaced string-negation checks on the `0`/`1` staged flag with arithmetic checks so the default local scan mode reaches Trivy after Semgrep. Updated the security-scanning how-to to state that both scanners run by default.
- Pushed commit `ed9265d` to GitHub `main`; `master` remains on stable tag `v0.1.93`.
- Verification: `bash -n scripts/security-scan-local.sh`, `git diff --check`, and the staged pre-commit Semgrep scan passed; Semgrep reported zero findings. GitHub CI verify, CodeQL, Gitleaks, Local Identity, Semgrep, and Trivy passed. CI smoke and release-assets jobs remained queued at final check.

## 2026-10-21 - Add OIDC sign-in to the Control Deck

- Added server-side OpenID Connect Authorization Code sign-in with PKCE,
  state/nonce validation, verified-email admission, the existing Control Deck
  cookie session, and session-bound CSRF enforcement. The tuner, stream, and
  media-server endpoint authentication boundaries are unchanged.
- Added the shared 14-provider presentation catalog in the login page, local
  provider icons, official setup links, and operator guidance covering issuer,
  redirect, admission, private-issuer, and Apple form-post configuration.
- Verification: the clean rollout worktree passed `go test ./...`; focused OIDC
  UI checks passed; a cross-project check confirmed all nine apps expose the
  same 14 branded provider IDs with byte-identical local SVG sprites. No live
  identity-provider tenant or credentials were used.


---

## Completed task: Remediate IPTV Tunerr Vite advisories (2026-10-21)

- Updated `web/package.json` and `web/package-lock.json` from Vite 8.0.16 to 8.3.5, which is beyond the fixed version for the current Vite advisories.
- The existing Dependabot PR #57 checks remained queued; the same dependency patch was applied directly to `main` for timely remediation.
- Verification: `npm --prefix web audit --json` reported 0 vulnerabilities; `git diff --check` passed. No application tests were run for this lockfile-only security update.
- Follow-up: verify that GitHub Dependabot refreshes the five Vite dependency alerts after the push.


## 2026-10-21 - Verify Vite dependency remediation

- Confirmed GitHub `main` contains the Vite 8.3.5 package and lockfile updates from commit `33c563ea`; closed redundant Dependabot PR #57.
- `npm --prefix web audit --json` reported zero vulnerabilities; Dependabot reports zero open alerts.
- Seven hosted checks were still queued and none had failed at final review. No application tests were run for this dependency-only remediation.


## 2026-10-22 - Update the Go toolchain security baseline

- Updated the Go module directive and container build image to Go 1.26.10 for the upstream `crypto/x509` security fix; added the change to the pending v0.1.94 release notes.
- Fixed the full verification script to prune vendored trees and nested Git worktrees from its Go formatting walk, avoiding false failures from local agent checkouts.
- Regenerated the candidate inventory and counts as part of the prescribed verification.
- Verification: `./scripts/verify` passed, including formatting, vet, required verification steps, all Go tests, build, ARMv7 compile, and binary smoke. `git diff --check` passed.


## 2026-10-22 - Pin IPTV Tunerr Node.js to the patched release

- Updated `.node-version`, CI, and release workflows to Node.js 22.23.4 for the October 21 Node security releases.
- Added the runtime change to the pending v0.1.94 changelog and release notes.
- Full `./scripts/verify` will be rerun before publishing the exact release head.

## 2026-10-22 - Fix CSRF bootstrap for Basic-authenticated Control Deck pages

- Fixed the first browser page load authenticated through HTTP Basic: the middleware-created session now travels in a private request context so the SPA can bootstrap that session's CSRF token before the browser sends its cookie on later requests.
- Kept CSRF mutation checks intact and added an end-to-end regression covering user and M3U account creation, rejection when the token is absent, and persistence after reopening the SQLite database.
- Confirmed the existing Compose database path, named-volume mount, and loopback-only dashboard binding remain configured; updated the operator reference, v0.1.94 changelog, release note, and recurring-loop guidance.
- Verification: the first verification run exposed a stale scanner count from the new test's filesystem-path match; updated the active backlog from 988 to 989. The final `./scripts/verify` then passed all required verification steps, all Go tests, build, ARMv7 compile, and binary smoke. `docker compose config` confirmed the persistent DB and loopback settings.
- Pushed fix commit `a78e599` to GitHub `main` and posted the diagnosis, fix, and verification summary on [issue #59](https://github.com/snapetech-org/iptvtunerr/issues/59#issuecomment-6345719064).
- Retained the 788 KB verification log and verification diagnostics under `/tmp/iptvtunerr-issue59-csrf-20261022/`; removed the isolated worktree and temporary test files.


## 2026-10-22 - Retire obsolete local audit tooling

- Removed the local security audit phase from `scripts/verify-steps.sh` and its command from `memory-bank/commands.yml`; retained normal verification steps and the separate Semgrep and Trivy workflows.
- Pushed commit `fbec513` directly to GitHub `main`.
- Verification: `bash -n scripts/verify-steps.sh` and `git diff --check` passed. Tests were not run locally. Hosted checks for the removal commit were queued at final review.

## 2026-10-22 - Remove obsolete local security audit tooling

- Removed the dedicated audit runners, generated reports, issue ledgers, stale documentation references, and the custom .NET analyzer and tests across five repositories. Semgrep and Trivy workflows remain.
- Static verification passed: `git diff --check`, modified shell syntax, JSON and XML parsing, solution structure, and source reference scans. Application tests were not run.
- Pushed directly to `main`: IPTV Tunerr `b5ed2fdde329f82e86cbc9ab4bb7df6a3eaa930f`, RedlibE `50926767ba36ceb25452ba253ef43e82bf11ba66`, SeerrNG `ffefc4c4ff963cd6c11b88ac65c80a5ea5c17475`, slskNet.Runtime `1cf394bc46c2ea0333c96e43a5c3ac5dbea3304b`, and slskR `a17ec9ea0bb160256908623f7e1455869ecd6bba`.

## 2026-10-22 - Keep identity leak scans runnable on unprivileged workers

- Replaced the jq/ripgrep matcher with a bounded Python standard-library scan that reports only file and line, preserves case-insensitive matching and commit-range selection, and fails closed for unreadable or oversized input.
- Removed privileged package installation from both identity-scan workflow paths. Pull requests still use the trusted base revision's scanner, and trusted main scans stay on the shared per-run JIT worker.
- Verification: the identity-scan suite passed with jq and ripgrep deliberately unavailable; `./scripts/verify` passed all Python and Node tests, Go tests, build, ARMv7 compile, and binary smoke. The failed hosted run was confirmed to stop at `sudo apt-get` before scanning; exact-head hosted checks must pass on the remediation PR before merge.



## 2026-10-23 - Diagnose runner queue starvation and stage safe hosted-first routing

- Audited workflow routing and job evidence across all nine applications and the shared infrastructure repository. Prepared broker fixes for main-history eligibility, rotating discovery, fair slot allocation, and one-time recovery of unstarted hosted jobs.
- IPTV Tunerr stages hosted-first routing behind `NG_HOSTED_FIRST`, deduplicates superseded scans/PR checks, and keeps release publishers queued instead of cancelling older releases. Scan enforcement and credential boundaries are preserved.
- Validation: focused routing tests and YAML/diff checks. Infrastructure policy tests pass except nine existing socket integration cases that this workspace cannot run (EPERM); those tests remain enabled for CI/host validation.
- Host installation, canary validation, switch activation, and seven-release end-to-end proof remain outstanding. Repository publication is not host deployment.


## 2026-10-23 — Prepare Linux build/release runner routing

Prepared CI, release, and Docker selectors plus routing documentation for the
coordinated nine-application runner repair. Shared policy tests cover verified tags,
exact workflow access, unstarted hosted recovery, and reusable-workflow prerequisites.
Host deployment, socket-based checks, and live artifact/release canaries remain open.
Application source and package-channel gates were not changed.

## 2026-10-23 — Review release-tag and runner-policy PRs

- Confirmed the application release convention is pushed `v<version>` tags, with PR/main validation separate and legacy recovery retained.
- Fixed stale routing assertions in IPTV Tunerr's CI tests after trusted Linux main/tag jobs gained the shared JIT route with hosted fallback. The focused runner-routing tests pass locally; push and exact-head CI remain pending.
- Packer PR #2's CI failure was GitHub's billing/spending-limit rejection before the job started, not a source-test failure. TorrentNG PR #231 was merged by another agent while its replacement checks were still queued; its release changes are not considered end-to-end verified.
- No runner host was changed, no release was created, and no other PR was merged by this task.

## 2026-10-23 — Restrict release builds to pushed version tags

- Audited the nine runner-using applications and pushed the tag-only release and recovery changes to draft PRs: BookshelfNG #193, ChaptarrNG #159, QuestarrNG #140, ROMarrNG #55, SeerrNG #395, slskR #194, slskdN #401, TorrentNG #232, and IPTV Tunerr #61. TorrentNG #232 is a follow-up to #231, which another agent merged before its checks completed.
- Restricted SeerrNG, BookshelfNG, QuestarrNG, SlskR, TorrentNG, and IPTV Tunerr manual paths so they cannot start fresh product release builds from an existing tag. Existing package-channel recovery remains tied to published outputs.
- Preserved IPTV Tunerr tester ZIP release assets by calling their builder after the pushed-tag release job; removed its standalone manual build trigger. Docker Hub stays disabled, and the reusable Docker workflow receives only its named secrets.
- Focused checks passed: BookshelfNG 6 policy tests and readiness gate; SeerrNG 36 release tests and Prettier; SlskR release policy; TorrentNG 7 policy and 5 release-note tests; IPTV Tunerr 5 dispatcher/release tests, channel wiring, 58 action-pin checks, YAML parsing, and embedded Bash syntax. QuestarrNG's workflow structure check and all changed-workflow `git diff --check` runs passed.
- Exact-head GitHub checks are pending on the application PRs. Packer #2 has a billing/spending-cap rejection before CI started. An additional IPTV Tunerr push to its GitLab mirror was rejected due to a multi-pack-index signature mismatch after the GitHub PR branch updated successfully; mirror repair is not part of this change.
- No PR was merged, runner host deployed, or release tag created. Broker deployment and end-to-end live release canaries remain unverified.

## 2026-11-05: go-jose security update

Updated go-jose v4 from 4.1.4 to 4.1.7 and its vendored code. Preserved the existing Brotli and ARM splice patches. Go package tests, vet, and application build pass; aggregate verification is blocked by the pre-existing release-channel wiring check. No runtime deployment.


## 2026-11-09 - Complete Chocolatey package discovery metadata

- Replaced transferred repository URLs with canonical snapetech-org links in the source manifest, used a durable releases index, and added the enabled GitHub Discussions forum.
- Updated the release nuspec generator and packed-metadata check to retain the discussion URL alongside existing source, docs, issues and exact-tag release notes. Preserved the exact-nuspec ZIP replacement needed after NuGet packing.
- Verification: XML, workflow YAML and embedded Bash syntax pass. The actual preparation script passed against a synthetic archive and a simulated NuGet metadata rewrite; the final ZIP retained all six metadata links, version and exact release-tag notes. Native Chocolatey packing and publication were not run.
- Delivery: focused changes committed directly to main as requested; no runtime change or release tag required.

## 2026-11-10 - Link IPTV Tunerr announcements to #changelogs

- Routed curated Discord release notes through the shared webhook and added
  one project-channel link after Discord confirms every changelog message.
- Documented both Actions secrets in the release-channel guide. Matrix continues
  to use its independent release announcement step.

## 2026-11-10 - Guard the Chocolatey release payload size

- Audit the actual Windows amd64 ZIP rather than the separate EXE; v0.1.95 is 9,559,078 bytes and does not need repacking.
- Fail publication above 190,000,000 bytes, before preparing or submitting a package. Preserve metadata, checksum generation and installer behavior.
- The actual Bash guard passed both below/at-limit acceptance cases and the one-byte-over rejection case. Workflow parsing, release-note validation and the targeted security scan passed.
- Push the focused fix to GitHub main. Preserve the divergent GitLab destination without forcing its history.

## 2026-12-10 — Review findings, merge Dependabot updates, and publish v0.1.97

- GitHub inventory showed zero open issues, nine Dependabot PRs, eight CodeQL alerts, and zero Dependabot alerts. Merged Dependabot PRs #81, #79, #78, #77, #76, #74, #72, #71, and #69. No issue comments or closures were needed.
- Hardened Plex label proxy XML parsing with `defusedxml` and size limits, allowlisted proxy response headers, validated stream preview URLs, escaped dynamic Control Deck content, and set minimal workflow permissions. Migrated compatible CI/release jobs to hosted runners and fixed release-channel tag dispatch.
- Updated vendored go-fuse splice syscall handling to preserve ARMv7 builds. Fixed tester-bundle workflow guard and added hosted installation of pinned Python support-script dependencies after the first release candidate exposed missing `defusedxml` in CI.
- Verification: `./scripts/verify` passed with `defusedxml==0.7.1` in an isolated Python venv. Hosted release verification, multi-platform builds, release asset checks, CodeQL, and final `git diff --check` passed. Open CodeQL and Dependabot alert counts are zero.
- Published GitHub release v0.1.97: https://github.com/snapetech-org/iptvtunerr/releases/tag/v0.1.97. Release assets include Linux/macOS/Windows builds, `.deb`, `.rpm`, checksums, and tester source ZIP. Recovery tester workflow run 48565470103 attached tester assets.
- AUR, COPR, Chocolatey, Winget, Docker, and Discord/Matrix announcements succeeded. PPA did not publish because its runner had no GPG signing secret key; Snap did not publish because its configured store credentials were expired. These blockers are documented in `known_issues.md` and require credential refresh before retry. The overall Release workflow is therefore marked failed even though the GitHub Release and successful channels are published.
- Hindsight correction recorded: GitHub-hosted runners are the default per the 2026-11-13 owner directive; stale JIT-only routing memory is superseded. Unrelated open PRs #62, #64, and #65 remain for separate review.
# 2026-12-10 — Proactive CVE and security remediation

- Updated the Go directive and Docker build toolchain to Go 1.27.5, updated compatible Go dependencies (including modernc.org/sqlite 1.64.0), re-vendored, and retained the local go-fuse ARMv7 syscall compatibility patch.
- Moved runtime images to Debian 13/distroless Debian 13, removed unused `curl` and `wget`, and updated Gitleaks to v8.30.1.
- Added weekly/push-to-main CodeQL and binary-level govulncheck; repaired dormant Trivy, Semgrep, and Gitleaks workflows; added Trivy container-image scanning; expanded Dependabot to Docker, npm, and pip.
- Enabled public-repository GitHub secret scanning and push protection. GitHub reports zero open Dependabot, CodeQL, and secret alerts.
- OSV, `govulncheck -mode=binary`, `npm audit`, and Gitleaks reported no findings. `./scripts/verify`, changed-workflow actionlint, and action pin checks passed. Corrected a stale tester-bundle test assertion that contradicted the already guarded manual recovery workflow.
- No product release was cut. The remaining unauthenticated LAN operator routes remain documented for separate compatibility review.
- The staged Semgrep hook initially exceeded eight minutes parsing generated vendor sources; local and hosted Semgrep now exclude `vendor/`, while dependency scanners retain that coverage.

## 2026-12-10 — Proactive vulnerability remediation and v0.1.98 release

- Reviewed security posture beyond Dependabot: Go toolchain/modules, vendored code, Python and npm dependencies, built container OS packages, GitHub workflows/actions, default CodeQL, secret scanning, open alerts, and open issues. Pushed security workflow, dependency, container, and security-settings changes to `main` in commits `8a260dd` and `cdcdd28`; subsequent Dependabot merges and WebUI fixes are recorded in their merge commits.
- Merged applicable Dependabot PRs #83 (setup-node), #86 (HLS.js), #89 (React), #85 (TanStack Table), #87 (TypeScript), and #88 (Mantine). Updated the three aligned Mantine packages together and migrated `Collapse` callers. Closed obsolete PRs #82 and #84 because they only updated action pins in the removed advanced CodeQL workflow. GitHub showed zero open issues and no open CodeQL, Dependabot, or secret-scanning alerts; no issue comments or closures were needed.
- Fixed trusted-main hosted security coverage, added weekly dependency/security scanning and Dependabot ecosystems, enabled secret scanning and push protection, updated Go to 1.27.5 and patched modules, and ensured runtime Debian packages receive current security upgrades. Trivy had found glibc/zstd CVEs in the old built image; exact-head source/config and built-image scans passed after the Dockerfile fix.
- CodeQL default analyses for Go, JavaScript/TypeScript, Python, and Actions passed. Binary `govulncheck`, Gitleaks, Trivy source/config, Trivy image, npm audit, `./scripts/verify`, and `./scripts/release-readiness.sh` passed. Semgrep `p/default` produced 152 heuristic matches; manual review found no confirmed vulnerability and documented the false-positive categories in `known_issues.md`.
- Prepared the changelog and published [v0.1.98](https://github.com/snapetech-org/iptvtunerr/releases/tag/v0.1.98). The primary release job, verify/smoke, assets, checksums, GHCR image, announcements, and tester bundle succeeded. AUR, Winget, Chocolatey, and COPR completed successfully. PPA and Snap were skipped because their signing/store credentials remain unavailable; Docker Hub remains paused. The initial COPR publisher attempt failed before upload because the Ubuntu 26.04 hosted image lacked required tooling packages. Pinned COPR to GitHub-hosted Ubuntu 24.04 and retried successfully. The fan-out workflow still reports that initial attempt's failure even though the retry passed.
- Follow-up documentation records the exact skip-list values and COPR runner constraint. Tester ZIP attachment completed successfully; task-owned worktree cleanup followed final validation.

## 2026-12-15 — Persistent supervisor tuner ports

- Added opt-in SQLite-backed HTTP port assignments for multiple tuner identities on one IP.
- Kept deployment portable and reused the existing Plex API registration workflow.
- Covered restart stability, non-reuse of removed identities, exhaustion rollback, concurrent allocation, and conflicting child settings in supervisor tests.
- Verified real discovery and lineup URLs for two children before and after a reordered supervisor restart.

## 2026-12-15 — Multi-tuner supervisor operator guide

- Documented the v0.1.99 setup in the README and linked the deployment guide from the Plex and platform docs.
- Parsed the JSON, Compose, and Kubernetes examples and ran the documented two-tuner JSON through the real supervisor.

## 2026-12-15 — Dependabot integration for v0.2.0

- Integrated Dependabot PRs #90–#94 and resolved adjacent package manifest and lockfile edits without changing the requested versions.
- Installed the combined lockfile, verified the intended versions, rebuilt the tracked Control Deck bundle, and confirmed npm audit reported zero vulnerabilities.

- 2026-12-15 — Replaced multi-part Matrix announcements with one release link. Checked the workflow with actionlint and simulated Matrix delivery with an escaped version.

## 2026-12-16 • DVR replay viewing

The DVR can suppress recording titles on this browser and play local Condensearr cuts. The separate replay map and the original file enable switching from highlights to the original recording. No video is uploaded. A map checks sizes and timeline order, so users should choose files from the same recording. In-game score graphics remain present.

The replay map boundary and mismatch test passed with Node. The web TypeScript and Vite production build passed. Embedded assets were refreshed. Browser playback, the Go build and full repository checks remain unverified.

## 2026-12-23 — Sports reschedules (#102)

- Reconciled games by provider ID across date caches. Persisted previous kickoff and observation time. Conflicts and unconfirmed revisions stay out of both sports feeds.
- Added correction handling for overlapping sources, Sports page status and before/after times, and tests covering persistence, stale regressions and source priority. Regular XMLTV and stream routes stay unchanged.
- Rebuilt the embedded UI. Checked the frontend build, the Node test, the sports regression suite with race detection and the release wiring check with positive and negative cases. Release verification also found and corrected the single-choice assumption in the Chocolatey dispatch check.
- v0.2.1 preparation passed scripts/verify, the startup smoke tests and local packaging for seven targets including the Linux amd64 DEB and RPM. These are local checks with synthetic feeds. Publication requires the release workflow on the tagged main commit.

## 2026-12-23 — v0.2.1 publication

- Published [v0.2.1](https://github.com/snapetech-org/iptvtunerr/releases/tag/v0.2.1) and [answered Discussion #102](https://github.com/snapetech-org/iptvtunerr/discussions/102#discussioncomment-20674917). GitHub's 16 release asset digests matched the release notes. The 26 uploaded files include the manifest, checksums and eight tester bundles.
- The full repository checks, startup smoke tests, Docker build, AUR, COPR and Chocolatey jobs passed. The [WinGet submission](https://github.com/snapetech-org/iptvtunerr/actions/runs/51460512353) failed on authentication, so the combined workflow is marked failed. PPA and Snap remained deferred.
- Removed the one-time publisher and restored the original manual release workflow.

## 2026-12-30 — README guide and DVR views

Rendered the bundled web interface with local example listings and recordings. Checked the two WebP files and README paths. No tuner or provider connections were used.


## 2026-12-30 — README restoration

Restored the original README in 694f08e00. Replaced the example listings and recordings with screenshots of the running Linux build showing tuner settings, adding an M3U account and scheduling a recording. Verified the original text, badges and image paths on main. The local verification script stopped at release wiring in the partial checkout.
