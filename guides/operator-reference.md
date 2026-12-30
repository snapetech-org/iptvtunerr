[IPTV Tunerr](../README.md) / [Guides](README.md) / Operator reference

# Operator reference

- [Cloudflare Provider Support](#cloudflare-provider-support)
  - [Automatic (no config required)](#automatic-no-config-required)
  - [Quick start config](#quick-start-config)
  - [Pin a known-good UA](#pin-a-known-good-ua)
  - [Manual cookie import (if cycling alone is not enough)](#manual-cookie-import-if-cycling-alone-is-not-enough)
  - [Diagnostics](#diagnostics)
- [Supervisor Mode](#supervisor-mode)
- [VOD Filesystem and WebDAV](#vod-filesystem-and-webdav)
- [CLI Commands](#cli-commands)
- [Key Environment Variables](#key-environment-variables)
  - [Provider / Input](#provider--input)
  - [Tuner Identity & Lineup](#tuner-identity--lineup)
  - [Streaming](#streaming)
  - [Free Public Sources](#free-public-sources)
  - [Guide / XMLTV](#guide--xmltv)
  - [Catch-up recording (daemon / CLI)](#catch-up-recording-daemon--cli)
  - [Plex Session Reaper (Optional)](#plex-session-reaper-optional)
  - [Emby / Jellyfin](#emby--jellyfin)
- [Plex Live TV Entitlement Proxy](#plex-live-tv-entitlement-proxy)

## Cloudflare Provider Support

Some IPTV providers route endpoints through Cloudflare. This causes streams to fail even when `ffplay -i <url>` works directly — the difference is the User-Agent and full header profile sent.

### Automatic (no config required)

When Tunerr detects a CF response (403/503/520/521/524 + CF body signals) it automatically:

1. **Cycles UAs**: Lavf (auto-detected ffmpeg version), VLC, mpv, Kodi, Firefox, Chrome, curl — until one works
2. **Sends full browser profile**: when cycling lands on a browser UA, sends matching Accept/Accept-Language/Accept-Encoding/Sec-Ch-Ua headers. CF Bot Management scores the full set, not just the UA string.
3. **Detects HLS segments**: CF sometimes passes the playlist but blocks `.ts` segment fetches — detected and re-bootstrapped at the segment level
4. **Persists the working UA**: saves to `cf-learned.json` and pre-loads on restart — no re-cycling after a restart

### Quick start config

```bash
IPTV_TUNERR_CF_AUTO_BOOT=true
IPTV_TUNERR_COOKIE_JAR_FILE=/var/lib/iptvtunerr/cf-cookies.json
```

Enables full CF handling, `cf_clearance` persistence, and a background freshness monitor that proactively re-bootstraps when clearance is within 1 hour of expiry.

### Pin a known-good UA

```bash
# Per-host (skips cycling entirely for known hosts)
IPTV_TUNERR_HOST_UA=provider.example.com:vlc,cdn.example.com:lavf

# Global
IPTV_TUNERR_UPSTREAM_USER_AGENT=lavf
```

Presets: `lavf` (auto-detected ffmpeg version), `vlc`, `mpv`, `kodi`, `firefox`, or any literal UA string.

### Manual cookie import (if cycling alone is not enough)

```bash
# Inline from DevTools → Network → copy Cookie header
iptv-tunerr import-cookies -jar "$IPTV_TUNERR_COOKIE_JAR_FILE" \
  -cookie "cf_clearance=<paste>" -domain provider.example.com

# Netscape format (Cookie-Editor extension)
iptv-tunerr import-cookies -jar "$IPTV_TUNERR_COOKIE_JAR_FILE" \
  -netscape /tmp/cookies.txt

# HAR file from DevTools "Save all as HAR with content"
iptv-tunerr import-cookies -jar "$IPTV_TUNERR_COOKIE_JAR_FILE" \
  -har /tmp/session.har
```

### Diagnostics

```bash
# Per-host CF state (no running server needed)
iptv-tunerr cf-status
iptv-tunerr cf-status -json | jq

# Recent stream attempts
curl http://localhost:5004/debug/stream-attempts.json | jq

# Full diagnostic bundle
iptv-tunerr debug-bundle --out ./debug-scratch
python3 scripts/analyze-bundle.py ./debug-scratch/
```

Full guide: [docs/how-to/cloudflare-bypass.md](../docs/how-to/cloudflare-bypass.md)

---

## Supervisor Mode

One supervisor process starts a child process for each virtual tuner. Starting in [v0.1.99](https://github.com/snapetech-org/iptvtunerr/releases/tag/v0.1.99), the optional `tunerPorts` config assigns each logical tuner its own HTTP port on the same IP and saves the assignment across restarts. For example, a Plex server on the same host can reach a news lineup at `http://127.0.0.1:5200` and a sports lineup at `http://127.0.0.1:5201`.

Give each child a unique device ID or let it use its instance name. Keep the SQLite port-assignment file beside your persistent config and catalogs, or point `stateFile` at a writable volume. Set `advertiseHost` to the address Plex can reach and choose `bindHost` for the network where Tunerr is listening. Register each endpoint through the existing Plex setup flow.

```bash
iptv-tunerr supervise -config /path/to/supervisor.json
```

Follow the [multiple tuners on one IP guide](../docs/how-to/multiple-tuners-one-ip.md) for a copyable config, bare-metal, Docker and Kubernetes examples, Plex registration, and recovery. See the [supervisor configuration reference](../docs/reference/testing-and-supervisor-config.md) for field behavior and lineup settings.

---

## VOD Filesystem and WebDAV

Linux native mount:

```bash
iptv-tunerr mount -catalog ./catalog.json -mount /srv/iptvtunerr-vodfs
iptv-tunerr plex-vod-register \
  -mount /srv/iptvtunerr-vodfs \
  -plex-url http://127.0.0.1:32400 \
  -token "$PLEX_TOKEN"
```

By default this creates `VOD` (TV) and `VOD-Movies` libraries. Use `-shows-only` or `-movies-only` to register one at a time.

The mount path must be visible to the Plex server process.

Guide: [`docs/how-to/mount-vodfs-and-register-plex-libraries.md`](../docs/how-to/mount-vodfs-and-register-plex-libraries.md)

macOS / Windows parity path:

```bash
iptv-tunerr vod-webdav -catalog ./catalog.json -cache ./cache -addr 127.0.0.1:58188
```

That serves the same synthetic `Movies/` / `TV/` tree over read-only WebDAV so the OS can mount it natively. Reads still need `-cache` / `IPTV_TUNERR_CACHE` so Tunerr has somewhere to materialize bytes on demand.

Platform details: [`docs/how-to/platform-requirements.md`](../docs/how-to/platform-requirements.md)

---

## CLI Commands

| Command | Description |
|---------|-------------|
| `run` | Index + health check + serve (use for systemd/containers) |
| `serve` | Tuner server only (requires existing catalog) |
| `index` | Fetch provider data and write `catalog.json` |
| `probe` | Test and rank provider hosts — [interpreting probe results](../docs/how-to/interpreting-probe-results.md) |
| `supervise` | Run multiple child tuner instances from a JSON config |
| `channel-report` | Score channels by guide confidence, stream resilience, and EPG match quality |
| `channel-leaderboard` | Hall of fame/shame plus guide-risk and stream-risk channel leaderboards |
| `autopilot-report` | Show remembered Autopilot decisions and hottest channels |
| `guide-health` | Diagnose real guide coverage, placeholder-only channels, and XMLTV match quality |
| `epg-doctor` | Run the combined EPG diagnosis workflow in one report |
| `channel-dna-report` | Group channels by stable cross-provider `dna_id` identity |
| `ghost-hunter` | Observe Plex Live TV sessions and classify stale/hidden-grab cases |
| `plex-label-proxy` | Reverse-proxy PMS for Live TV provider labels and optional non-Home Live TV entitlement elevation |
| `hdhr-scan` | Discover physical HDHomeRun tuners on LAN (UDP) or fetch discover/lineup via HTTP |
| `plex-lineup-harvest` | Probe Plex lineup matching across tuner cap/shape variants and summarize discovered lineup titles |
| `catchup-capsules` | Export near-live capsule candidates from guide XMLTV |
| `catchup-publish` | Publish catch-up capsules as `.strm + .nfo` libraries and optionally register them |
| `catchup-record` | One-shot: record current in-progress capsules to local TS + record manifest |
| `catchup-daemon` | Continuously record guide-derived capsules with persistent state and optional publish |
| `catchup-recorder-report` | Summarize the persistent recorder state file |
| `epg-link-report` | Report EPG coverage and unmatched channels |
| `mount` | Mount VODFS (Linux only) |
| `vod-webdav` | Serve the VOD catalog over read-only WebDAV for native macOS/Windows mounting |
| `vod-webdav-mount-hint` | Print a platform-specific mount command for the VOD WebDAV surface |
| `plex-vod-register` | Create or reuse Plex VOD libraries for a VODFS mount |
| `import-cookies` | Import browser cookies (inline, Netscape, or HAR) into the cookie jar |
| `cf-status` | Show per-host Cloudflare state: cf_clearance freshness, working UA, CF-tagged flag |
| `debug-bundle` | Collect diagnostic state (stream attempts, provider profile, CF state, env) into a shareable bundle |
| `free-sources` | Fetch and report free public IPTV channels — explore, probe, diff against catalog |

Full reference: [`docs/reference/cli-and-env-reference.md`](../docs/reference/cli-and-env-reference.md)

---

## Key Environment Variables

### Provider / Input

| Variable | Description |
|----------|-------------|
| `IPTV_TUNERR_PROVIDER_URL` | Xtream or M3U provider base URL |
| `IPTV_TUNERR_PROVIDER_URLS` | Comma-separated URLs for multi-host failover |
| `IPTV_TUNERR_PROVIDER_USER` | Provider username |
| `IPTV_TUNERR_PROVIDER_PASS` | Provider password |
| `IPTV_TUNERR_M3U_URL` | Full M3U URL (skips host+credentials assembly) |
| `IPTV_TUNERR_SUBSCRIPTION_FILE` | File with `Username:` / `Password:` lines |

### Tuner Identity & Lineup

| Variable | Description |
|----------|-------------|
| `IPTV_TUNERR_BASE_URL` | URL the media server uses to reach this tuner (required) |
| `IPTV_TUNERR_DEVICE_ID` | Stable HDHomeRun device identifier |
| `IPTV_TUNERR_FRIENDLY_NAME` | Display name in media server UI |
| `IPTV_TUNERR_TUNER_COUNT` | Max concurrent streams |
| `IPTV_TUNERR_LINEUP_MAX_CHANNELS` | Max channels in lineup (default 480, Plex wizard cap) |
| `IPTV_TUNERR_GUIDE_NUMBER_OFFSET` | Channel number offset (prevents multi-DVR collisions) |
| `IPTV_TUNERR_LINEUP_EXCLUDE_RECIPE` | Remove a named recipe such as `sports_na` before final lineup shaping, useful for primary+sports DVR splits |
| `IPTV_TUNERR_LINEUP_DROP_SPORTS` | Optional sports/event-like row filter for general/cable DVRs; leave unset on sports-specific DVRs |
| `IPTV_TUNERR_LINEUP_DEDUPE` | Optional pre-cap strong duplicate collapse (`stable`/`identity`/`strong`/`true`); keeps the best representative for matching `tvg-id` or normalized channel names |
| `IPTV_TUNERR_LINEUP_EXCLUDE_CHANNEL_IDS` | Comma/space-separated exact channel IDs, guide numbers, or `tvg-id`s to remove before final lineup shaping |
| `IPTV_TUNERR_LINEUP_SKIP` / `IPTV_TUNERR_LINEUP_TAKE` | Slice lineup for overflow DVR shards |
| `IPTV_TUNERR_LINEUP_PROBE_ENABLED` | Probe the final exposed lineup before serving `lineup.json`/`guide.xml`; prunes failing feed URLs and drops channels with no valid feeds |
| `IPTV_TUNERR_LINEUP_PROBE_TIMEOUT` / `IPTV_TUNERR_LINEUP_PROBE_CONCURRENCY` / `IPTV_TUNERR_LINEUP_PROBE_MAX_DURATION` | Runtime lineup probe controls; defaults are `3s`, `2`, and `2m` |
| `IPTV_TUNERR_LINEUP_PROBE_CACHE_FILE` / `IPTV_TUNERR_LINEUP_PROBE_CACHE_TTL` | Optional runtime lineup probe cache; default TTL is `10m` |
| `IPTV_TUNERR_LINEUP_VISUAL_PROBE` | Optional ffmpeg black-frame probe after the fast lineup probe; `event` checks high-risk sports/event feeds, `all` checks every exposed feed |
| `IPTV_TUNERR_LINEUP_VISUAL_PROBE_SAMPLE` / `IPTV_TUNERR_LINEUP_VISUAL_PROBE_CONCURRENCY` / `IPTV_TUNERR_LINEUP_VISUAL_PROBE_MAX_FEEDS` / `IPTV_TUNERR_LINEUP_VISUAL_PROBE_MAX_DURATION` | Visual probe controls; defaults are `4s`, `1`, `12`, and `90s` |
| `IPTV_TUNERR_LIVE_EPG_ONLY` | Only include channels with a `tvg-id` |

### Streaming

| Variable | Description |
|----------|-------------|
| `IPTV_TUNERR_STREAM_TRANSCODE` | `off` \| `on` \| `auto` (ffprobe per tune) \| `auto_cached` (override file only; remux-first) |
| `IPTV_TUNERR_STREAM_BUFFER_BYTES` | `0` \| `auto` \| `<bytes>` |
| `IPTV_TUNERR_STREAM_PUBLIC_BASE_URL` | Optional base URL for absolute `?mux=hls` playlist lines (no trailing slash) |
| `IPTV_TUNERR_HLS_MUX_CORS` | Add CORS + `OPTIONS` preflight for `?mux=hls` (playlist + segments); default off |
| `IPTV_TUNERR_HLS_MUX_MAX_CONCURRENT` | Absolute cap on concurrent `?mux=hls&seg=` proxy requests (optional) |
| `IPTV_TUNERR_HLS_MUX_SEG_SLOTS_PER_TUNER` | Multiplier for default seg cap (`effective tuner limit × N`, default `8`) |
| `IPTV_TUNERR_FFMPEG_PATH` | Custom ffmpeg binary path |
| `IPTV_TUNERR_FFMPEG_DISABLED` | Disable ffmpeg relay and use the Go HLS relay path only |
| `IPTV_TUNERR_FFMPEG_NO_DNS_RESOLVE` | Keep the original ffmpeg input hostname instead of rewriting it to an IP. Use this for CDNs that reject direct-IP ffmpeg inputs even when the HTTP `Host` header is preserved. |
| `IPTV_TUNERR_CLIENT_ADAPT` | Detect Plex Web; apply browser-compatible codec automatically |
| `IPTV_TUNERR_CLIENT_ADAPT_STICKY_FALLBACK` | After failed native-path tune, stick WebSafe for that Plex session (see docs) |
| `IPTV_TUNERR_HLS_RELAY_FFMPEG_STDIN_NORMALIZE` | Optional experimental HLS relay normalizer. Leave disabled for Plex Live TV paths where Plex already transcodes remote playback; double-normalizing can make Plex abandon long-running tuner fetches. |
| `IPTV_TUNERR_FORCE_WEBSAFE` | Always transcode with MP3 audio |
| `IPTV_TUNERR_UPSTREAM_HEADERS` | Extra upstream request headers such as `Referer`, `Origin`, or `Host` |
| `IPTV_TUNERR_UPSTREAM_ADD_SEC_FETCH` | Add browser-style `Sec-Fetch-*` headers on upstream requests |
| `IPTV_TUNERR_UPSTREAM_USER_AGENT` | Override upstream `User-Agent` (preset: `lavf`, `vlc`, `mpv`, `kodi`, `firefox`, or literal) |
| `IPTV_TUNERR_COOKIE_JAR_FILE` | Persist upstream cookies such as Cloudflare clearance tokens |

Plex Live TV stability note: on provider HLS feeds where Plex itself is already
transcoding for remote playback, avoid stacking extra normalization stages unless
there is a proven stream-specific reason. In production testing, the Go HLS
segment relay could return a clean `200` after several minutes when the upstream
playlist stopped advancing, which caused Plex to keep requesting stale DASH
segments and eventually report playback/network errors. Direct/remux-first
ffmpeg input removed one relay stage but was not stable for all remote Plex Web
clients. The safer fallback for those feeds is normal ffmpeg transcode with
`IPTV_TUNERR_PLEX_INTERNAL_FETCHER_POLICY=websafe`,
`IPTV_TUNERR_PLEX_INTERNAL_FETCHER_PROFILE=plexsafehq`, no forced Go relay, no
stdin-normalizer, and `IPTV_TUNERR_FFMPEG_NO_DNS_RESOLVE=true` when the provider
CDN validates hostnames. A future proper implementation should make the Go relay
distinguish client disconnects, playlist end, and no-new-segment stalls in logs,
then either keep polling live playlists across temporary stalls or retry/rebase
without returning a successful completed tuner response. Direct/remux can be
retested per client once those relay diagnostics exist, but it should not be the
default recovery posture for fragile remote Plex sessions.
| `IPTV_TUNERR_CF_LEARNED_FILE` | Per-host CF learned state: working UA and CF-tagged flag (auto-derived beside jar) |
| `IPTV_TUNERR_HOST_UA` | Pin UA per hostname: `host:preset,...` — skips cycling for known-good hosts |
| `IPTV_TUNERR_CF_AUTO_BOOT` | Enable CF auto-bootstrap at startup and clearance freshness monitor |
| `IPTV_TUNERR_STREAM_ATTEMPT_LOG` | Persistent JSONL audit log of stream attempts (survives restarts) |

### Free Public Sources

| Variable | Default | Description |
|----------|---------|-------------|
| `IPTV_TUNERR_FREE_SOURCES` | — | Comma-separated public M3U URLs |
| `IPTV_TUNERR_FREE_SOURCE_IPTV_ORG_COUNTRIES` | — | Country codes for iptv-org/iptv (e.g. `us,gb,ca`) |
| `IPTV_TUNERR_FREE_SOURCE_IPTV_ORG_CATEGORIES` | — | iptv-org categories (e.g. `news,sports`) |
| `IPTV_TUNERR_FREE_SOURCE_IPTV_ORG_ALL` | `false` | Full iptv-org index (~40k channels) |
| `IPTV_TUNERR_FREE_SOURCE_MODE` | `supplement` | `supplement` \| `merge` \| `full` |
| `IPTV_TUNERR_FREE_SOURCE_FILTER_NSFW` | `true` | Drop NSFW/blocked channels (set `false` to tag instead) |
| `IPTV_TUNERR_FREE_SOURCE_FILTER_CLOSED` | `true` | Drop channels with a broadcast end-date |
| `IPTV_TUNERR_FREE_SOURCE_CACHE_TTL` | `6h` | How long M3U + metadata is reused from disk |
| `IPTV_TUNERR_FREE_SOURCE_SMOKETEST` | `false` | Probe free channels at index time (reuses smoketest cache) |

### Guide / XMLTV

| Variable | Description |
|----------|-------------|
| `IPTV_TUNERR_PROVIDER_EPG_ENABLED` | Fetch EPG from provider `xmltv.php` (default `true`) |
| `IPTV_TUNERR_PROVIDER_EPG_TIMEOUT` | Provider EPG fetch timeout (default `90s`) |
| `IPTV_TUNERR_PROVIDER_EPG_CACHE_TTL` | Provider EPG refresh interval (default `10m`) |
| `IPTV_TUNERR_PROVIDER_EPG_DISK_CACHE` | Optional path: cache provider `xmltv.php` on disk + conditional HTTP when supported |
| `IPTV_TUNERR_PROVIDER_EPG_INCREMENTAL` | Tokenized `PROVIDER_EPG_URL_SUFFIX` using SQLite horizon (`{from_unix}`, etc.) |
| `IPTV_TUNERR_EPG_SQLITE_INCREMENTAL_UPSERT` | Overlap-window SQLite sync instead of full replace |
| `IPTV_TUNERR_XMLTV_URL` | External XMLTV source — gap-fills provider EPG |
| `IPTV_TUNERR_REFIO_ALLOW_PRIVATE_HTTP` | Allow private/loopback `http(s)` guide or alias refs when intentionally loading XMLTV from localhost/LAN |
| `IPTV_TUNERR_GUIDE_INPUT_ALLOWED_URLS` | Extra remote XMLTV/alias URLs allowed beyond the configured provider/XMLTV/HDHR guide URLs |
| `IPTV_TUNERR_GUIDE_INPUT_ROOTS` | Comma-separated safe root directories for local XMLTV/alias files; refs outside these roots are rejected |
| `IPTV_TUNERR_XMLTV_CACHE_TTL` | External XMLTV refresh interval (default `10m`) |
| `IPTV_TUNERR_EPG_PRUNE_UNLINKED` | Exclude unlinked channels from guide and lineup |
| `IPTV_TUNERR_EPG_FORCE_LINEUP_MATCH` | Keep every lineup row represented in `guide.xml` even when pruning unlinked rows, using placeholder guide entries for unmatched channels |
| `IPTV_TUNERR_EPG_SQLITE_PATH` | Optional SQLite file for durable EPG rows ([ADR](../docs/adr/0003-epg-sqlite-vs-postgres.md)); merged guide sync + `/guide/epg-store.json` |
| `IPTV_TUNERR_EPG_SQLITE_RETAIN_PAST_HOURS` | Drop SQLite programmes ended more than N hours ago (after each sync); `0` = keep full snapshot |
| `IPTV_TUNERR_PROVIDER_EPG_URL_SUFFIX` | Optional `&…` query suffix on provider `xmltv.php` (panel-specific; verify with provider) |
| `IPTV_TUNERR_XMLTV_PREFER_LANGS` | Language preference for programme titles (e.g. `en,eng`) |
| `IPTV_TUNERR_XMLTV_PREFER_LATIN` | Prefer Latin script when multilingual data is available |
| `IPTV_TUNERR_CATCHUP_GUIDE_POLICY` | `off` \| `healthy` \| `strict` for catch-up capsule / publish filtering |
| `IPTV_TUNERR_CATCHUP_REPLAY_URL_TEMPLATE` | Source-backed replay URLs for capsules/publish when the provider supports it |

### Catch-up recording (daemon / CLI)

| Variable | Description |
|----------|-------------|
| `IPTV_TUNERR_CATCHUP_RECORDER_STATE_FILE` | Path to `recorder-state.json` so `serve` can expose `/recordings/recorder.json` |
| `IPTV_TUNERR_RECORD_DEPRIORITIZE_HOSTS` | Comma-separated hostnames; catalog capture fallbacks on these hosts are tried after other URLs (Tunerr `/stream/<id>` stays first) when building previews for `catchup-daemon` / `catchup-record` with upstream fallback enabled. |

### Plex Session Reaper (Optional)

| Variable | Description |
|----------|-------------|
| `IPTV_TUNERR_PMS_URL` | Plex Media Server URL |
| `IPTV_TUNERR_PMS_TOKEN` | Plex API token |
| `IPTV_TUNERR_PLEX_SESSION_REAPER` | Enable background stale-session cleanup |
| `IPTV_TUNERR_PLEX_SESSION_REAPER_IDLE_S` | Seconds idle before a session is pruned |

### Emby / Jellyfin

| Variable | Description |
|----------|-------------|
| `IPTV_TUNERR_EMBY_HOST` | Emby server URL |
| `IPTV_TUNERR_EMBY_TOKEN` | Emby API key |
| `IPTV_TUNERR_JELLYFIN_HOST` | Jellyfin server URL |
| `IPTV_TUNERR_JELLYFIN_TOKEN` | Jellyfin API key |

Full variable reference: [`docs/reference/cli-and-env-reference.md`](../docs/reference/cli-and-env-reference.md)

---

## Plex Live TV Entitlement Proxy

`iptv-tunerr plex-label-proxy` can sit in front of Plex Media Server when Plex
clients need one stable PMS URL but you need to fix Live TV behavior on the
wire.

It has two modes:

- default mode rewrites Live TV provider labels so multiple DVRs do not all
  appear as the same Plex server name
- `-elevate-live-tv` additionally replaces the Plex token only for Live TV
  requests with the PMS owner token

The entitlement mode is for the Plex sharing gap where non-Home users can
browse shared libraries but Plex hides Live TV. Normal library paths still use
the user's token, so watched/resume state for movies and shows remains theirs.
Live TV/DVR paths borrow the owner token so the client can see and use tuners.

Quick local test:

```bash
iptv-tunerr plex-label-proxy \
  -listen 127.0.0.1:33240 \
  -upstream http://127.0.0.1:32400 \
  -elevate-live-tv \
  -refresh-seconds 30
```

Use `IPTV_TUNERR_PMS_TOKEN` and, when different, `IPTV_TUNERR_PMS_OWNER_TOKEN`
in a root-only env file for the PMS owner token. Do not pass the owner token on
the command line for permanent services.

Production shape:

```text
Plex clients
  -> https://media.example.com
  -> VPN, Cloudflare Tunnel, or HTTPS frontend on TCP 443
  -> http://127.0.0.1:33240  (plex-label-proxy)
  -> http://127.0.0.1:32400  (PMS)
```

For entitlement mode, make the proxy the only path to PMS:

- keep `plex-label-proxy` bound to `127.0.0.1:33240` by default
- set Plex **Custom server access URLs** to your HTTPS frontend, for example
  `https://media.example.com:443`
- use a VPN frontend, named Cloudflare Tunnel, or normal reverse proxy on TCP
  `443`
- block direct public inbound `32400` and `33240` only after clients are using
  the HTTPS proxy URL
- validate with a Plex account that is not in Plex Home

The repeatable validation helper is:

```bash
PROXY_URL=https://media.example.com \
OWNER_TOKEN=owner-token \
USER_TOKEN=optional-real-non-home-user-token \
  docs/scripts/validate-plex-live-tv-proxy.sh
```

The detailed systemd, Cloudflare Tunnel, direct HTTPS frontend, firewall,
validation, and rollback procedure is in
[`docs/runbooks/plex-live-tv-entitlement-proxy.md`](../docs/runbooks/plex-live-tv-entitlement-proxy.md).
If you want to reproduce the same behavior without running the Tunerr proxy,
the runbook includes a manual implementation checklist plus nginx+njs examples:
[`docs/examples/plex-live-tv-elevate.nginx.conf.example`](../docs/examples/plex-live-tv-elevate.nginx.conf.example)
and [`docs/examples/plex-live-tv-elevate.njs`](../docs/examples/plex-live-tv-elevate.njs).
For Cloudflare-free remote access, see
[`docs/reference/vpn-access-patterns.md`](../docs/reference/vpn-access-patterns.md)
for Tailscale, WireGuard, OpenVPN, Gluetun, NAT-PMP/static-forward, and
fail-closed routing patterns.
The Cloudflare Tunnel templates include an automatic health timer that checks
cloudflared HA connections, the local proxy origin, and the public HTTPS URL;
it restarts `cloudflared-media.service`, and restarts `plex-live-tv-proxy.service`
first when the local origin is unhealthy.

Do not DNAT Plex's secure `*.plex.direct:32400` traffic into the HTTP proxy.
That breaks Plex Web secure connections. Use an HTTPS frontend such as VPN,
Caddy, Traefik, nginx, or Cloudflare Tunnel and advertise that URL to Plex.
Frontend examples are in
[`docs/reference/plex-live-tv-proxy-frontends.md`](../docs/reference/plex-live-tv-proxy-frontends.md).

---

[All guides](README.md) · [Back to IPTV Tunerr](../README.md)
