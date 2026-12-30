[IPTV Tunerr](../README.md) / [Guides](README.md) / Installation and first channels

# Installation and first channels

- [It makes unreliable IPTV behave like a normal DVR source](#it-makes-unreliable-iptv-behave-like-a-normal-dvr-source)
  - [It fixes the stuff that usually wastes the most time](#it-fixes-the-stuff-that-usually-wastes-the-most-time)
  - [It gives operators visibility instead of guesswork](#it-gives-operators-visibility-instead-of-guesswork)
  - [It can generate and publish your own guide and channels](#it-can-generate-and-publish-your-own-guide-and-channels)
  - [It supports staged migration instead of one-shot cutovers](#it-supports-staged-migration-instead-of-one-shot-cutovers)
  - [It handles identity and OIDC migration too](#it-handles-identity-and-oidc-migration-too)
  - [It gives operators a real control plane](#it-gives-operators-a-real-control-plane)
- [Getting Your Binary](#getting-your-binary)
- [Platform Support](#platform-support)
- [Quick Start](#quick-start)
  - [Fastest First Run](#fastest-first-run)
  - [Build](#build)
  - [Minimum Configuration](#minimum-configuration)
  - [Run](#run)
  - [Connect to your media server](#connect-to-your-media-server)
  - [Automatic Two-DVR Pattern (general + sports_na)](#automatic-two-dvr-pattern-general--sports_na)
- [Setup Paths](#setup-paths)
  - [Path 1: HDHR Wizard (all three servers)](#path-1-hdhr-wizard-all-three-servers)
  - [Path 2: Programmatic / Auto-Registration](#path-2-programmatic--auto-registration)
  - [Path 3: Supervisor-Level Registration (Emby / Jellyfin)](#path-3-supervisor-level-registration-emby--jellyfin)
  - [Path 4: HDHR Network Mode (opt-in)](#path-4-hdhr-network-mode-opt-in)
- [Security Notes](#security-notes)

<h1 align="center">IPTV Tunerr</h1>
<p align="center"><strong>IPTV → Plex · Emby · Jellyfin &nbsp;|&nbsp; Live TV, Guide/EPG, VOD — one binary</strong></p>
<p align="center">
  <a href="https://github.com/snapetech-org/iptvtunerr/releases">Releases</a> •
  <a href="https://github.com/snapetech-org/iptvtunerr/issues">Issues</a> •
  <a href="channels-and-programming.md#core-capabilities">Features</a> •
  <a href="#quick-start">Quick Start</a> •
  <a href="operator-reference.md#cloudflare-provider-support">Cloudflare</a>
</p>
<p align="center">
  <a href="https://github.com/snapetech-org/iptvtunerr/actions/workflows/docker.yml"><img src="https://github.com/snapetech-org/iptvtunerr/actions/workflows/docker.yml/badge.svg" alt="Docker Build"></a>
  <a href="https://github.com/snapetech-org/iptvtunerr/releases"><img src="https://img.shields.io/github/v/release/snapetech/iptvtunerr?label=release&color=brightgreen" alt="Latest Release"></a>
  <a href="https://github.com/snapetech-org/iptvtunerr/releases"><img src="https://img.shields.io/github/downloads/snapetech/iptvtunerr/total?color=blue" alt="Downloads"></a>
  <a href="https://ghcr.io/snapetech/iptvtunerr"><img src="https://img.shields.io/badge/ghcr.io-snapetech%2Fiptvtunerr-blue?logo=github" alt="GHCR"></a>
  <a href="https://hub.docker.com/r/keefshape/iptvtunerr"><img src="https://img.shields.io/docker/pulls/keefshape/iptvtunerr?logo=docker&label=Docker+Hub" alt="Docker Hub"></a>
  <a href="https://github.com/snapetech-org/iptvtunerr/blob/main/LICENSE"><img src="https://img.shields.io/github/license/snapetech/iptvtunerr" alt="License"></a>
</p>

---

IPTV Tunerr turns messy IPTV inputs into something your media server can actually live with.

Most IPTV setups fail in the same ways:
- channels exist but do not play reliably
- guide data is missing or mismatched
- one bad provider host poisons the whole lineup
- browser clients need transcoding while TV clients do not
- Plex, Emby, and Jellyfin each want slightly different behavior

IPTV Tunerr sits in the middle and fixes those problems. It can:
- present IPTV as a normal HDHomeRun-style tuner
- repair, merge, and publish guide data instead of just passing broken `tvg-id` values through
- rank and fail over between provider hosts and duplicate streams
- adapt playback behavior by client
- generate near-live catch-up libraries when Live TV alone is not enough
- build owned-media virtual channels with branding, recovery, and station-style publishing

You can use it for just the tuner, just the guide, or as the full control plane in front of Plex, Emby, and Jellyfin.

### It makes unreliable IPTV behave like a normal DVR source

Instead of pointing Plex or Jellyfin directly at a fragile provider playlist, you give them one stable tuner endpoint. IPTV Tunerr handles probing, fallbacks, guide shaping, and client quirks upstream so your media server sees something boring and predictable.

### It fixes the stuff that usually wastes the most time

If channels only show names and no programme blocks, if one provider host keeps dying, if Plex Web needs different codecs than a set-top box, or if concurrency limits are vague and provider-specific, IPTV Tunerr is where those problems get detected and corrected.

### It gives operators visibility instead of guesswork

You can inspect channel health, guide confidence, provider behavior, stale Plex-session signals, and catch-up candidates directly. That turns "why is this channel bad?" into an answerable question.

### It can generate and publish your own guide and channels

Tunerr is not limited to relaying someone else’s EPG. It can merge provider XMLTV, external XMLTV, optional HDHomeRun guide data, placeholder fallback, and SQLite-backed guide state into one publishable surface. It can also generate guide output for owned-media virtual channels, so you can build a custom EPG instead of only consuming upstream listings.

That same lane reaches station-style publishing. Virtual channels can carry their own metadata, branding, logos, bug text, banner text, theme color, branded stream mode, filler/recovery policy, and synthetic schedule. In practice, that means Tunerr now covers a real “indie broadcaster” slice: build your own channel, brand it, publish a guide for it, and keep it on-air when the primary source fails.

### It supports staged migration instead of one-shot cutovers

Tunerr can keep the same tuner and guide identity online for Plex while you pre-roll Emby or Jellyfin beside it. Instead of hand-copying Live TV settings, you can build a migration bundle, audit one or both live targets, and apply when the result is actually ready. That migration lane now covers more than Live TV: it also reaches planned libraries, storage paths, and rollout parity checks.

The audit is meant to be usable. It reports `ready_to_apply`, target status, missing-library hints, reused-library population hints, source-vs-destination parity hints, bounded title-sample parity hints, and best-effort library-scan progress. You can use that either from the CLI or from the deck when the running process knows where the saved migration bundle lives.

### It handles identity and OIDC migration too

Tunerr can export Plex users and visible share/tuner entitlement hints into a neutral bundle, turn that into Emby or Jellyfin local-user plans, diff those plans against live targets, and apply only the missing users. It can also push the first safe layer of additive policy parity: Live TV access, sync/download access, all-library access when Plex exposes it as global, and remote access for Plex-shared users.

That same lane is now split cleanly enough to answer the real operator questions: who is missing entirely, which existing destination accounts still need additive grants, and which users are still not activation-ready because they do not have a password or auto-login path yet.

For IdP migration, Tunerr can emit a provider-agnostic OIDC identity/group plan from the same Plex bundle and apply it to Keycloak or Authentik. It supports practical onboarding controls like bootstrap passwords, Keycloak `execute-actions-email` options, redirect/lifespan hints, and Authentik recovery-email onboarding. It also stamps stable Tunerr migration metadata onto IdP-side users so the cutover stays traceable later instead of becoming a blind username/group shove.

### It gives operators a real control plane

The deck can show the same migration and OIDC readiness state as the CLI, and the OIDC workflow keeps recent apply history with success/failure badges, per-target delta counts, failure context, and `all / success / failed` filtering. That makes it possible to separate bad IdP runs from good ones without reading raw JSON walls.

This identity-migration workflow is separate from browser authentication. For the Control Deck's OIDC login, including its exact callback, provider setup, admission rules, and recovery procedure, see the [OIDC Control Deck guide](../docs/how-to/oidc-control-deck.md).

The current limits are deliberate: Tunerr does not clone Plex passwords, it does not solve folder-by-folder library grants yet, and it does not automate every OIDC provider. The current slice is overlap-friendly account bootstrap, additive rights sync, and staged migration while Plex stays online.

---

## Getting Your Binary

| Channel | Image | Tags | Notes |
|---------|-------|------|-------|
| **Docker Hub** | [`keefshape/iptvtunerr`](https://hub.docker.com/r/keefshape/iptvtunerr) | `latest`, `vX.Y.Z`, `sha-*` | Primary public registry |
| **GHCR** | [`ghcr.io/snapetech/iptvtunerr`](https://ghcr.io/snapetech/iptvtunerr) | `latest`, `vX.Y.Z`, `sha-*` | GitHub Container Registry |
| **Binaries** | [GitHub Releases](https://github.com/snapetech-org/iptvtunerr/releases) | per tag | Linux / macOS / Windows · amd64 + arm64, plus Linux arm/v7 and Windows arm64 where supported |

```bash
# Docker Hub
docker pull keefshape/iptvtunerr:latest

# GHCR
docker pull ghcr.io/snapetech/iptvtunerr:latest
```

Images are multi-arch (`linux/amd64`, `linux/arm64`, `linux/arm/v7`). `latest` tracks `main`; versioned tags are cut from `v*` git tags alongside binary release archives.

---

## Platform Support

| Feature | Linux | macOS | Windows |
|---------|-------|-------|---------|
| `run`, `serve`, `index`, `probe`, `supervise` | ✓ | ✓ | ✓ |
| HDHR HTTP endpoints | ✓ | ✓ | ✓ |
| XMLTV remap / normalization | ✓ | ✓ | ✓ |
| Plex session reaper | ✓ | ✓ | ✓ |
| `mount` / VODFS (FUSE) | ✓ | — | — |
| `vod-webdav` | ✓ | ✓ | ✓ |

Platform requirements: [`docs/how-to/platform-requirements.md`](../docs/how-to/platform-requirements.md)

Unraid package: [Unraid install](../docs/how-to/install-on-unraid.md) · [platform fit and resource notes](../docs/explanations/platform-suitability.md)

---

## Quick Start

### Fastest First Run

Start from the tracked `.env.example` in a new checkout. Set the provider and host fields for your installation, then check readiness.

```bash
cp -n .env.example .env
# edit .env
iptv-tunerr setup-doctor
iptv-tunerr probe
iptv-tunerr run -mode=easy
```

What that gives you:
- a configuration you can check before starting the tuner
- an explicit ready vs not-ready answer before you waste time debugging Plex, Emby, or Jellyfin
- exact tuner, guide, and deck URLs once config is sane

The dedicated deck also exposes the same first-run contract at `/deck/setup-doctor.json`, so the UI and CLI now agree on setup posture.

Use `-mode=easy` for a normal Plex wizard-style first run. Move to `-mode=full` only when you intentionally want the larger headless, zero-touch, or fleet-style flow.

Top-level help now stays on the narrower user path by default. Run `iptv-tunerr --all-commands` when you want the full lab/operator command surface.

### Build

```bash
go build -o iptv-tunerr ./cmd/iptv-tunerr
```

### Minimum Configuration

```bash
cp -n .env.example .env
# then edit .env
```

Or, if you want the raw minimum keys directly:

```bash
IPTV_TUNERR_PROVIDER_URL=https://your-provider.com
IPTV_TUNERR_PROVIDER_USER=username
IPTV_TUNERR_PROVIDER_PASS=password
IPTV_TUNERR_BASE_URL=http://<this-host>:5004
```

Validate before starting:

```bash
iptv-tunerr setup-doctor
```

### Run

```bash
./iptv-tunerr run
```

This fetches the catalog, checks provider health, and starts the tuner server on `:5004`.

For the shortest first-run path, use:

```bash
./iptv-tunerr run -mode=easy
```

### Connect to your media server

Three ways to add IPTV Tunerr to Plex, Emby, or Jellyfin — pick the one that fits your setup:

| Method | Best for |
|--------|----------|
| **HDHR wizard** | Quick setup, all three servers, ≤480 channels |
| **Programmatic registration** | Headless, large lineups, repeatable setup |
| **Supervisor-level registration** | Multi-instance fleet (Emby/Jellyfin only) |

**Plex — wizard:**
> Plex → Settings → Live TV & DVR → Set up DVR
> Device URL: `http://<this-host>:5004`
> Guide URL: `http://<this-host>:5004/guide.xml`

**Emby or Jellyfin — wizard:**
> Dashboard → Live TV → + (tuner hosts) → HDHomeRun
> Device URL: `http://<this-host>:5004`
> Then: Dashboard → Live TV → + (guide) → XMLTV
> Guide URL: `http://<this-host>:5004/guide.xml`

Dedicated web UI: `http://127.0.0.1:48879/` by default (`0xBEEF`) with integrated setup-readiness, health, guide, channel, recorder, provider, shared-live-session, debug, and runtime-settings views. The bundled Docker Compose setup binds this port to host loopback and persists the Control Deck database on a named volume; custom container deployments that use channel or account management must set `IPTV_TUNERR_DB_PATH` to a writable mounted path. It opens on a dedicated login page and creates a cookie-backed deck session; if `IPTV_TUNERR_WEBUI_PASS` is unset, Tunerr now generates a one-time startup password instead of falling back to `admin/admin`. Direct HTTP Basic auth still works for scripts. It stays localhost-only unless `IPTV_TUNERR_WEBUI_ALLOW_LAN=1`; browser session and OIDC state cookies are always Secure, so remote or LAN browser access needs an HTTPS reverse proxy. Optional `IPTV_TUNERR_WEBUI_STATE_FILE` persists server-derived operator activity plus non-secret deck preferences across web UI restarts, and the deck now leads with the first-run setup lane before exposing the advanced operator/workflow surface. The raw endpoint atlas and the `Advanced Ops` navigation lane are hidden by default until enabled in Deck Preferences, and diagnostics/migration/recovery workflows now point simple-path users back to Settings instead of launching the full operator surface directly, leaving guide and stream repair as the only first-class workflow lanes in the default path and routing the last diagnostics/harvest direct actions back through Settings in simple mode and labeling advanced summary cards more explicitly as advanced hints. Session-bound CSRF protection, accessible keyboard/focus/modal behavior, plus built-in migration, identity-cutover, and OIDC/IdP workflow views remain available when the matching saved bundle/plan files are configured.

Legacy `/ui/` shell: still available on the tuner port for lightweight read-only access and compatibility, but it is no longer the primary operator plane. The served `/ui/` and `/ui/guide/` pages now explicitly point operators back to the dedicated Control Deck.

**Programmatic (all servers, headless):**
```bash
# Plex zero-touch (recommended)
export IPTV_TUNERR_PMS_URL=http://<plex-host>:32400
export IPTV_TUNERR_PMS_TOKEN=<owner-token>
./iptv-tunerr run -mode=full -register-plex=api

# Emby
./iptv-tunerr run -mode=full -register-emby -emby-state-file /var/lib/tunerr/emby-reg.json

# Jellyfin
./iptv-tunerr run -mode=full -register-jellyfin -jellyfin-state-file /var/lib/tunerr/jf-reg.json
```

Full connection guide: [Setup Paths](#setup-paths)

### Automatic Two-DVR Pattern (`general` + `sports_na`)

The clean repeatable Plex pattern is now:
- one primary DVR for your normal lineup (`run -mode=full -register-plex=api`)
- one second DVR with `IPTV_TUNERR_LINEUP_RECIPE=sports_na`
- `IPTV_TUNERR_LINEUP_EXCLUDE_RECIPE=sports_na` on the primary DVR so sports do not refill the normal lineup cap
- distinct `IPTV_TUNERR_BASE_URL`, `IPTV_TUNERR_DEVICE_ID`, and `IPTV_TUNERR_FRIENDLY_NAME` per instance
- optional `IPTV_TUNERR_GUIDE_NUMBER_OFFSET` on the second DVR so guide numbers do not overlap

For Docker, systemd, bare-metal, and k3s: [`docs/how-to/deployment.md`](../docs/how-to/deployment.md). For k3s-specific manifests and ownership guardrails, see [`docs/how-to/k3s-deployment.md`](../docs/how-to/k3s-deployment.md).

---

## Setup Paths

IPTV Tunerr supports three distinct registration methods. Choose by use case:

| Use case | Recommended path |
|----------|-----------------|
| Personal setup, Plex, ≤480 channels | HDHR wizard |
| Large lineup, headless / scripted | Programmatic registration |
| Emby/Jellyfin with multi-instance fleet | Supervisor-level registration |
| Media server on a different subnet that needs UDP discovery | HDHR network mode |

---

### Path 1: HDHR Wizard (all three servers)

IPTV Tunerr emulates an HDHomeRun network tuner. Add it via the standard Live TV wizard — no plugins or custom drivers required.

**Plex:**
1. Plex → Settings → Live TV & DVR → Set up DVR
2. Device URL: `http://<host>:5004`
3. Guide data URL: `http://<host>:5004/guide.xml`

> Plex's wizard caps the visible lineup at 480 channels. If you have more, use programmatic registration instead.

**Emby:**
1. Dashboard → Live TV → Tuner Hosts → +
2. Type: HDHomeRun → URL: `http://<host>:5004`
3. Dashboard → Live TV → TV Guide Data Providers → +
4. Type: XMLTV → URL: `http://<host>:5004/guide.xml`

> Emby Live TV requires an [Emby Premiere](https://emby.media/premiere.html) subscription.

**Jellyfin:**
1. Dashboard → Live TV → Tuner Hosts → +
2. Type: HDHomeRun → URL: `http://<host>:5004`
3. Dashboard → Live TV → TV Guide Data Providers → +
4. Type: XMLTV → URL: `http://<host>:5004/guide.xml`

---

### Path 2: Programmatic / Auto-Registration

IPTV Tunerr registers the tuner and guide provider directly via the media server API — no UI interaction required. Useful for:
- headless / automated deployments
- lineups over 480 channels (bypasses Plex wizard cap)
- repeatable setup in CI or container orchestration
- a watchdog that re-registers if the channel count drops

**Plex:**
```bash
IPTV_TUNERR_PLEX_URL=http://127.0.0.1:32400
IPTV_TUNERR_PLEX_TOKEN=<your-plex-token>

./iptv-tunerr run -register-plex
```

Plex registration injects a full DVR entry via the Plex API. The tuner and guide are registered in one pass.

Reference: [`docs/reference/plex-dvr-lifecycle-and-api.md`](../docs/reference/plex-dvr-lifecycle-and-api.md)

**Emby:**
```bash
IPTV_TUNERR_EMBY_HOST=http://127.0.0.1:8096
IPTV_TUNERR_EMBY_TOKEN=<admin-api-key>

# One-shot registration
./iptv-tunerr run -register-emby

# With state file (prevents duplicate registrations across restarts)
./iptv-tunerr run -register-emby -emby-state-file /var/lib/tunerr/emby-reg.json
```

**Jellyfin:**
```bash
IPTV_TUNERR_JELLYFIN_HOST=http://127.0.0.1:8096
IPTV_TUNERR_JELLYFIN_TOKEN=<admin-api-key>

# One-shot registration
./iptv-tunerr run -register-jellyfin

# With state file
./iptv-tunerr run -register-jellyfin -jellyfin-state-file /var/lib/tunerr/jf-reg.json
```

The state file records the tuner host ID and listing provider ID assigned by Emby/Jellyfin. On restart, Tunerr reuses those IDs instead of creating duplicate entries.

A watchdog goroutine monitors the registered channel count. If it drops (e.g., Emby/Jellyfin rescans and loses the provider), Tunerr re-registers automatically.

You can register Emby and Jellyfin simultaneously alongside Plex:
```bash
./iptv-tunerr run \
  -register-plex \
  -register-emby  -emby-state-file  /var/lib/tunerr/emby-reg.json \
  -register-jellyfin -jellyfin-state-file /var/lib/tunerr/jf-reg.json
```

Full reference: [`docs/emby-jellyfin-support.md`](../docs/emby-jellyfin-support.md)

---

### Path 3: Supervisor-Level Registration (Emby / Jellyfin)

When running multiple Tunerr instances under `supervise`, you can declare Emby or Jellyfin registration inside the instance block — no extra flags needed at the instance level:

```json
{
  "instances": [
    {
      "name": "sports",
      "port": 5004,
      "env": { "IPTV_TUNERR_PROVIDER_URL": "..." },
      "emby": {
        "host": "http://127.0.0.1:8096",
        "token": "...",
        "state_file": "/var/lib/tunerr/emby-sports.json"
      }
    },
    {
      "name": "movies",
      "port": 5005,
      "env": { "IPTV_TUNERR_PROVIDER_URL": "..." },
      "jellyfin": {
        "host": "http://127.0.0.1:8096",
        "token": "...",
        "state_file": "/var/lib/tunerr/jf-movies.json"
      }
    }
  ]
}
```

Each instance registers independently. The watchdog and state-file deduplication apply per instance.

Supervisor reference: [`docs/reference/testing-and-supervisor-config.md`](../docs/reference/testing-and-supervisor-config.md)

---

### Path 4: HDHR Network Mode (opt-in)

By default, IPTV Tunerr answers HDHomeRun discovery over HTTP only. Enabling network mode adds UDP broadcast discovery (port 65001) and TCP control (port 65001), which some media server configurations require when Tunerr and the media server are on different subnets.

```bash
IPTV_TUNERR_HDHR_NETWORK_MODE=true
IPTV_TUNERR_HDHR_DEVICE_ID=DEADBEEF        # optional, auto-generated if unset
IPTV_TUNERR_HDHR_DISCOVER_PORT=65001       # default
IPTV_TUNERR_HDHR_CONTROL_PORT=65001        # default
```

Most single-host setups do not need this. Enable it only if wizard discovery fails when the media server is on a separate host or VLAN.

Reference: [`docs/hdhomerun-network-emulation.md`](../docs/hdhomerun-network-emulation.md)

---

## Security Notes

**Endpoints are unauthenticated.** All HTTP endpoints (`/lineup.json`, `/stream/*`, `/guide.xml`, etc.) have no access control. This is by design — IPTV Tunerr is a LAN-internal service and the media server is the only expected consumer. Do not expose port 5004 directly to the internet. If you need public access, put a reverse proxy with authentication (Caddy, nginx) in front.

**`catalog.json` may contain provider credentials.** The catalog is built from Xtream API responses which embed credentials in stream URLs. Restrict permissions on the catalog file: `chmod 0600 catalog.json`. In supervisor deployments, use env file injection rather than baking credentials into the config JSON.

**Stream URLs are SSRF-validated.** The stream gateway only fetches `http://` and `https://` URLs. `file://`, `ftp://`, `data:`, and other schemes are rejected before any network request is made.

---

[All guides](README.md) · [Back to IPTV Tunerr](../README.md)
