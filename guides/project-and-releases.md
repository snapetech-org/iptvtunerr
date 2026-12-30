[IPTV Tunerr](../README.md) / [Guides](README.md) / Project and releases

# Project and releases

- [Testing And Release Proof](#testing-and-release-proof)
- [Repo Layout](#repo-layout)
- [Documentation](#documentation)
- [License](#license)
- [Recent Changes](#recent-changes)
- [Local security scanning](#local-security-scanning)

## Testing And Release Proof

This repo is much more aggressively gated than it used to be.

The release story is now split into layers:

1. `./scripts/verify`
   - `gofmt`
   - `go vet`
   - script syntax checks
   - `go test ./...`
   - binary build
   - binary smoke via `scripts/ci-smoke.sh`

2. `./scripts/release-readiness.sh`
   - full repo verify
   - focused parity/programming/provider/WebDAV suites
   - optional host lanes like `--include-mac`

3. Host proof where available
   - macOS bare-metal smoke is real and passing
   - Windows smoke is prepared and waiting on the host/VM

What is actually smoke-covered now:
- startup/readiness contract
- guide loading behavior
- provider-account rollover
- dead ffmpeg-remux fallback to Go relay
- shared HLS relay reuse
- dedicated web UI login/session/settings/diagnostics path
- Programming Manager mutations
- harvest import flow
- Xtream publishing surfaces
- virtual-channel schedule/playback basics
- WebDAV protocol contract

What is host-proven today:
- macOS `serve` / web UI / Xtream / virtual-channel / WebDAV path

What still needs real external environments:
- Windows host proof
- some live provider/CDN edge cases
- some real client-device playback differences

The point is not to pretend every environment is solved. The point is that
"green before release" now means something specific and inspectable instead of
just "unit tests passed."

Reference:
- [`docs/explanations/release-readiness-matrix.md`](../docs/explanations/release-readiness-matrix.md)
- [`docs/how-to/mac-baremetal-smoke.md`](../docs/how-to/mac-baremetal-smoke.md)
- [`docs/how-to/windows-baremetal-smoke.md`](../docs/how-to/windows-baremetal-smoke.md)

---

## Repo Layout

```
cmd/iptv-tunerr/      CLI entrypoint
internal/tuner/       HDHR endpoints, streaming gateway, XMLTV, Plex reaper
internal/supervisor/  Multi-instance supervisor runtime
internal/plex/        Plex registration helpers (API + DB-assisted)
internal/emby/        Emby / Jellyfin registration and watchdog
internal/provider/    Xtream / M3U probing and indexing
internal/probe/       Stream URL classification + lineup.json helpers (VODFS path)
internal/materializer/ On-demand VOD download/cache (range GET, HLS via ffmpeg)
internal/catalog/     Normalized channel/VOD data model
internal/vodfs/       VOD filesystem mount (Linux only)
internal/vodwebdav/   Read-only WebDAV VOD surface for cross-platform mounting
internal/epglink/     EPG match reporting
scripts/              Packaging, Plex ops helpers, analysis tools
docs/                 Reference, how-to guides, runbooks
```

---

## Documentation

**Maps (start here)**
- [`docs/index.md`](../docs/index.md) — Diátaxis index: tutorials, how-to, reference, runbooks, epics
- [`docs/CHANGELOG.md`](../docs/CHANGELOG.md) — Tagged release summaries and version history; the next section is prepared from validated release-note fragments
- [`docs/features.md`](../docs/features.md) — Canonical capability table (kept in sync with major user-facing behavior)

**Reference**
- [`docs/reference/cli-and-env-reference.md`](../docs/reference/cli-and-env-reference.md) — Commands, flags, environment variables
- [`docs/reference/plex-livetv-http-tuning.md`](../docs/reference/plex-livetv-http-tuning.md) — Shared **`httpclient`** pool, **`seg=`** exception, **HR-008**–**HR-010**
- [`docs/reference/hls-mux-toolkit.md`](../docs/reference/hls-mux-toolkit.md) — Native **`?mux=hls` / `?mux=dash`**, **`X-IptvTunerr-Native-Mux`**, diagnostics, **`curl`** recipes
- [`docs/reference/transcode-profiles.md`](../docs/reference/transcode-profiles.md) — Profiles, **`IPTV_TUNERR_STREAM_PROFILES_FILE`**, **`?mux=`** interplay
- [`docs/reference/plex-client-compatibility-matrix.md`](../docs/reference/plex-client-compatibility-matrix.md) — Tier-1 clients, **HR-002** / **HR-003**
- [`docs/reference/lineup-epg-hygiene.md`](../docs/reference/lineup-epg-hygiene.md) — Dedupe, strip hosts, **HR-005** / **HR-006**
- [`docs/reference/plex-dvr-lifecycle-and-api.md`](../docs/reference/plex-dvr-lifecycle-and-api.md) — Plex DVR lifecycle, HDHR wizard, injection API
- [`docs/runbooks/plex-live-tv-entitlement-proxy.md`](../docs/runbooks/plex-live-tv-entitlement-proxy.md) — Run `plex-label-proxy -elevate-live-tv` as the only PMS front door for non-Home Live TV access
- [`docs/reference/plex-live-tv-proxy-frontends.md`](../docs/reference/plex-live-tv-proxy-frontends.md) — Cloudflare Tunnel, VPN, Caddy, Traefik, and nginx frontend examples for the Plex proxy
- [`docs/reference/vpn-access-patterns.md`](../docs/reference/vpn-access-patterns.md) — Tailscale, WireGuard, OpenVPN, Gluetun, NAT-PMP/static-forward, and fail-closed routing patterns
- [`docs/reference/testing-and-supervisor-config.md`](../docs/reference/testing-and-supervisor-config.md) — Supervisor, offsets, overflow shards
- [`docs/reference/epg-linking-pipeline.md`](../docs/reference/epg-linking-pipeline.md) — EPG match strategy
- [`docs/potential_fixes.md`](../docs/potential_fixes.md) — WebSafe / startup-gate context (**HR-001** pointers)
- [`docs/explanations/architecture.md`](../docs/explanations/architecture.md) — Layers, ASCII + **Mermaid** flow, package map ( **`cmd_*`**, **`gateway_*`** )
- [`docs/explanations/project-backlog.md`](../docs/explanations/project-backlog.md) — **Open work index** (epics, `memory-bank/opportunities.md`, `known_issues`, `docs-gaps`, features limits)

**How-To**
- [`docs/how-to/oidc-control-deck.md`](../docs/how-to/oidc-control-deck.md) — OIDC provider setup and login for the Control Deck, including the callback, account admission, recovery, troubleshooting, and security boundary
- [Shared provider catalog and official setup links](https://github.com/snapetech-org/seerrng/blob/main/docs/maintainers/oidc-provider-catalog.md)
- [`docs/how-to/sports-automation.md`](../docs/how-to/sports-automation.md) — Configure API-Sports schedules, WebUI automation, operator API, and generated event feeds
- [`docs/how-to/connect-plex-to-iptv-tunerr.md`](../docs/how-to/connect-plex-to-iptv-tunerr.md) — Connect Plex (UI wizard vs `-register-plex` vs API; channelmap, limits)
- [`docs/how-to/deployment.md`](../docs/how-to/deployment.md) — Binary, Docker, systemd deployment
- [`docs/how-to/platform-requirements.md`](../docs/how-to/platform-requirements.md) — FFmpeg, FUSE, platform notes
- [`docs/how-to/mount-vodfs-and-register-plex-libraries.md`](../docs/how-to/mount-vodfs-and-register-plex-libraries.md) — VOD filesystem setup
- [`docs/how-to/cloudflare-bypass.md`](../docs/how-to/cloudflare-bypass.md) — Cloudflare bypass guide
- [`docs/how-to/debug-bundle.md`](../docs/how-to/debug-bundle.md) — Debug bundle and log correlation
- [`docs/how-to/stream-compare-harness.md`](../docs/how-to/stream-compare-harness.md) — Direct vs Tunerr comparison (`scripts/stream-compare-harness.sh`)
- [`docs/how-to/live-race-harness.md`](../docs/how-to/live-race-harness.md) — Live-race diagnostics (`scripts/live-race-harness.sh`, HR-002)
- [`docs/how-to/multi-stream-harness.md`](../docs/how-to/multi-stream-harness.md) — Two-stream collapse harness (`scripts/multi-stream-harness.sh`)
- [`docs/how-to/hls-mux-proxy.md`](../docs/how-to/hls-mux-proxy.md) — **`?mux=hls` / `dash`** proxy setup
- [`docs/how-to/hybrid-hdhr-iptv.md`](../docs/how-to/hybrid-hdhr-iptv.md) — Merge hardware HDHR lineup + IPTV (**LP-012** pointers)

**Runbooks**
- [`docs/runbooks/iptvtunerr-troubleshooting.md`](../docs/runbooks/iptvtunerr-troubleshooting.md) — **`/healthz`**, **`/readyz`**, harnesses, **HR-***
- [`docs/runbooks/plex-live-tv-entitlement-proxy.md`](../docs/runbooks/plex-live-tv-entitlement-proxy.md)

**Development**
- [`AGENTS.md`](../AGENTS.md) — Agent/handoff workflow
- [`memory-bank/repo_map.md`](../memory-bank/repo_map.md) — Code navigation for contributors

Verify the build:

```bash
./scripts/verify
```

Release gate before tagging:

```bash
./scripts/release-readiness.sh
# optional extra host proof when the Mac is available
./scripts/release-readiness.sh --include-mac
```

That gate now layers the full repo verify, focused parity/programming/provider/WebDAV suites, and optional host-proof lanes instead of pretending every surface is proven by one `go test ./...`.

## License

This project is dual-licensed under the GNU Affero General Public License v3.0-or-later or a commercial license. See [LICENSE](../LICENSE) and [LICENSE-COMMERCIAL.md](../LICENSE-COMMERCIAL.md).

---

## Recent Changes

- **Sports Automation is available in the WebUI and API:** API-Sports schedules can be matched against Tunerr's current lineup and merged XMLTV guide, then exposed through separate generated M3U/XMLTV feeds — see the [setup guide](../docs/how-to/sports-automation.md).
- **Release-readiness is explicit now:** use [`scripts/release-readiness.sh`](../scripts/release-readiness.sh) plus [`docs/explanations/release-readiness-matrix.md`](../docs/explanations/release-readiness-matrix.md) to see which surfaces are unit-proven, smoke-proven, or host-proven before tagging.
- **Programming Manager is now a real product surface:** server-backed category browse, quick filters, manual order, exact-backup grouping and preference, harvest assists/import, and live preview all ship in the dedicated deck — see [`docs/features.md`](../docs/features.md) and [`docs/epics/EPIC-programming-manager.md`](../docs/epics/EPIC-programming-manager.md).
- **Virtual channels now publish downstream, not just preview:** the owned-media schedule path now has `/virtual-channels/guide.xml`, focused detail/schedule surfaces, and Xtream live exposure through `player_api.php`, `get.php`, and `/live/<user>/<pass>/virtual.<id>.mp4`.
- **Station ops is now real runtime behavior, not only metadata:** branded virtual channels can publish plain or branded stream paths, recovery/filler can cut over on startup and midstream failures, recovery history/reporting can persist across restarts, and the deck can edit branding/recovery posture directly.
- **Diagnostics moved into the operator plane:** the deck can now launch bounded `stream-compare` / `channel-diff` runs, scaffold evidence bundles, and summarize the latest `.diag` findings instead of leaving those workflows buried in shell scripts.
- **Provider-account pooling is deeper:** Tunerr now spreads live sessions across distinct account credentials, learns tighter per-account upstream caps from real limit responses, persists those learned caps across restarts, and exposes them on `/provider/profile.json`.
- **Cross-platform VOD parity is stronger:** Linux keeps native `mount`, while macOS/Windows use the read-only `vod-webdav` surface with explicit protocol contract, client-matrix harnesses, baseline-vs-host diff tooling, and a passing macOS bare-metal smoke lane.
- **Xtream parity is broader:** downstream users now get entitled `player_api.php`, `get.php`, and `xmltv.php` exports backed by Tunerr’s real live/VOD/series/guide/virtual-channel pipeline instead of a live-only starter.
- **Startup and guide readiness are less deceptive:** `/guide.xml` returns `503` with a visible loading placeholder until the first real merged guide is ready, and `/readyz` / `/healthz` remain the canonical startup gates for operators.
- **Shared HTTP idle pool**: **`IPTV_TUNERR_HTTP_MAX_IDLE_CONNS`**, **`IPTV_TUNERR_HTTP_IDLE_CONN_TIMEOUT_SEC`** across most subsystems (**HR-010**) — [plex-livetv-http-tuning](../docs/reference/plex-livetv-http-tuning.md).
- **Live-race harness + PMS**: optional Plex **`/status/sessions`** snapshots during **`scripts/live-race-harness.sh`** when **`PMS_URL`** + token are set — report summarizes players/sessions (**HR-002** / **HR-003**).
- **Stream-compare harness how-to**: [docs/how-to/stream-compare-harness.md](../docs/how-to/stream-compare-harness.md) (direct vs Tunerr + **`stream-compare-report.py`**; [runbook §9](../docs/runbooks/iptvtunerr-troubleshooting.md#9-direct-upstream-vs-tunerr-comparison-harness)).
- **Live-race harness how-to**: [docs/how-to/live-race-harness.md](../docs/how-to/live-race-harness.md) (synthetic/replay + **`live-race-harness-report.py`**; [runbook §7](../docs/runbooks/iptvtunerr-troubleshooting.md#7-unified-diagnostics-harness-all-five-experiments-in-one-run)).
- **Multi-stream harness how-to**: [docs/how-to/multi-stream-harness.md](../docs/how-to/multi-stream-harness.md) (staggered **`curl`** pulls + **`multi-stream-harness-report.py`**; [runbook §10](../docs/runbooks/iptvtunerr-troubleshooting.md#10-two-stream-collapse--second-stream-kills-the-first)).
- **Dedicated control deck**: `run` / `serve` now launch a real operator console on `:48879` with its own login/session flow, runtime snapshot, grouped settings lane, shared deck memory/activity, safe actions/workflows, and CSRF-protected state changes instead of a thin JSON/debug wrapper.
- **HLS mux toolkit and observability**: Tunerr-native `?mux=hls` / experimental `?mux=dash` now have stronger SSRF/redirect policy, grouped diagnostics, Prometheus `/metrics`, soak/demo tooling, and a dedicated operator reference at [docs/reference/hls-mux-toolkit.md](../docs/reference/hls-mux-toolkit.md).
- **Runtime EPG repair**: fixes bad or missing channel IDs before guide pruning, so "channel name only" guide entries stop surviving just because a source had a bogus `tvg-id`.
- **Channel intelligence reports**: scores each channel by guide confidence, resilience, and backup depth so you can see which channels are strong, weak, or not worth exposing.
- **Channel DNA**: gives channels a stable identity across provider variants and duplicates, so merged lineups and future automation have something more durable than a raw channel name.
- **Channel DNA provider preference**: duplicate variants can now prefer trusted provider/CDN authorities first, so the winner can reflect operator preference as well as generic channel score.
- **Autopilot memory**: remembers winning playback choices per channel and client class, including the upstream URL/host that actually worked, so the system can reuse what already worked instead of rediscovering it every time.
- **Autopilot failure memory**: repeated failures now count too, so stale remembered decisions back off instead of forcing the same bad path forever.
- **Ghost Hunter**: surfaces stale-session and hidden-grab clues for Plex instead of leaving operators to infer them from broken playback.
- **Provider profile and autotune**: shows learned concurrency caps, instability signals, Cloudflare hits, penalized bad hosts, and cautious self-tuning decisions.
- **Guide highlights and catch-up capsules**: turn raw XMLTV data into "what's on now", "starting soon", and publishable near-live programme blocks.
- **Catch-up publishing**: writes real `.strm + .nfo` items and can register lane libraries in Plex, Emby, and Jellyfin. Emby and Jellyfin were live-validated in cluster.
- **Guide-quality policy hooks**: can now use actual guide-health results, not just channel metadata, to suppress placeholder-only channels from runtime lineups and catch-up outputs.
- **Cloudflare resilience**: automatic UA cycling (Lavf→VLC→mpv→Kodi→Firefox→Chrome), full browser header profiles alongside browser UAs, HLS segment-level CF detection, learned UA persistence across restarts, per-host UA pinning, and clearance freshness monitoring. Cookie import from browser (HAR, Netscape, inline). See [Cloudflare provider support](operator-reference.md#cloudflare-provider-support).
- **Debug bundle and log correlation**: `iptv-tunerr debug-bundle` collects Tunerr-side diagnostic state. `scripts/analyze-bundle.py` correlates stream attempts, Tunerr stdout, PMS.log, and pcap to produce a ranked findings report. See [docs/how-to/debug-bundle.md](../docs/how-to/debug-bundle.md).
- **Catch-up recording (headless)**: `catchup-daemon` continuously schedules guide-derived programmes, records to `.ts` with spool-then-finalize, persists `recorder-state.json`, supports publish + optional Plex/Emby/Jellyfin lane registration, lane/channel filters, transient retries with optional HTTP `Range` resume on the same `.partial.ts`, and multi-upstream failover (Tunerr relay URL first, then catalog `stream_url` / `stream_urls`). **`IPTV_TUNERR_RECORD_DEPRIORITIZE_HOSTS`** pushes named bad CDN hosts to the end of the fallback list. Time-based completed retention and `scripts/recorder-daemon-soak.sh` for bounded soak runs. See [docs/reference/cli-and-env-reference.md](../docs/reference/cli-and-env-reference.md) (`catchup-daemon`, `catchup-record`).

See [docs/CHANGELOG.md](../docs/CHANGELOG.md) for the full version history.

## Local security scanning

Run `./scripts/security-scan-local.sh` for local Semgrep CE and the Trivy scanners that fit this repository. The installed pre-commit hook runs Semgrep on staged source/config files only; Trivy runs on demand or in CI. This public repository also runs Semgrep CE in GitHub Actions on changes and weekly. See [security-scanning.md](../docs/security-scanning.md). Use `./scripts/update-security-tools.sh` to refresh local scanner data and the Trivy database.

[All guides](README.md) · [Back to IPTV Tunerr](../README.md)
