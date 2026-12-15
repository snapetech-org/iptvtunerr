---
id: ref-testing-supervisor-config
type: reference
status: draft
tags: [reference, config, supervisor, live-tv]
---

# Testing and supervisor config

Reference for the recent test/lab features used in the single-app supervisor flow.

## CLI: supervisor mode

```bash
iptv-tunerr supervise -config /path/to/supervisor.json
```

`supervisor.json` contains a list of child `iptv-tunerr` instances (commands + env).

### Persistent ports for multiple tuners on one IP

See [Run multiple tuners on one IP](../how-to/multiple-tuners-one-ip.md) for deployment examples and registration steps. Add `tunerPorts` to assign each enabled `run` or `serve` child a stable HTTP port:

```json
{
  "tunerPorts": {
    "stateFile": "tuner-ports.sqlite",
    "firstPort": 5200,
    "lastPort": 5215,
    "bindHost": "127.0.0.1",
    "advertiseHost": "127.0.0.1"
  },
  "instances": [
    {
      "name": "news",
      "args": ["serve", "-mode=full", "-catalog=news/catalog.json"]
    },
    {
      "name": "sports",
      "args": ["serve", "-mode=full", "-catalog=sports/catalog.json"],
      "env": {"IPTV_TUNERR_GUIDE_NUMBER_OFFSET": "2000"}
    }
  ]
}
```

- Put the SQLite file in a writable directory. Relative paths are resolved beside the supervisor config. Preserve the file across restarts and back it up with the config. Run one supervisor for the port range on each bind address.
- A child's device ID defaults to its name. Set `IPTV_TUNERR_DEVICE_ID` in that child's `env` to keep the same identity when renaming it. The supervisor sets `-addr`, `-base-url`, and the corresponding child environment values. Keep those flags out of child arguments.
- Ports stay reserved for disabled or removed identities so an old Plex DVR cannot tune a different lineup at its saved address. A new identity takes the next free port in the inclusive range. Keep existing reservations inside the range when changing it. Leave the range free of other listeners.
- Leave `bindHost` at its default of `127.0.0.1` when Plex shares Tunerr's network namespace, such as two processes on one host or two containers in one pod. For Plex elsewhere, bind to a reachable interface or `0.0.0.0` and set `advertiseHost` to the hostname or IP Plex can reach. In a bridged container or a separate pod, publish the required TCP ports with the same numbers and mount the state file on persistent storage.
- The managed children default to HTTP-only tuner endpoints with the dedicated Control Deck disabled. If you enable the Deck or HDHomeRun network mode in a child's environment, assign nonconflicting listener ports.
- Start the supervisor and check each child’s `/discover.json` and `/lineup.json` from the Plex host. Register each endpoint explicitly using the [Plex setup guide](../how-to/connect-plex-to-iptv-tunerr.md). For automatic API registration, use a `run` child with `-mode=full` and `-register-plex=api`, and provide `IPTV_TUNERR_PMS_URL` and `IPTV_TUNERR_PMS_TOKEN` in that child's environment. Keep a single registration owner for each device.

## Env vars (recently added / important for testing)

### Per-child guide ID ranges (fixes multi-DVR guide collisions)

- `IPTV_TUNERR_GUIDE_NUMBER_OFFSET`
  - Adds an integer offset to exposed channel `GuideNumber` values.
  - Use unique ranges per DVR child (example: `newsus=2000`, `bcastus=1000`, `otherworld=13000`).
  - Purpose: avoid Plex client/provider cache collisions when many DVRs all start at channel `1`.

### Per-child lineup sharding (overflow buckets)

- `IPTV_TUNERR_LINEUP_SKIP`
- `IPTV_TUNERR_LINEUP_TAKE`

Behavior:
- Applied **after** pre-cap filtering/shaping (EPG-linked-only, music-drop, wizard shaping)
- Applied **before** `IPTV_TUNERR_LINEUP_MAX_CHANNELS` final cap

Use:
- Split a large category into multiple injected DVR children that all point at the same
  source M3U/XMLTV but expose different channel slices (`cat`, `cat2`, `cat3`, ...)
- Example:
  - shard 1: `TAKE=479`
  - shard 2: `SKIP=479 TAKE=479`
  - shard 3: `SKIP=958 TAKE=479`

### Built-in Plex stale-session reaper (cross-platform, no Python)

Required:
- `IPTV_TUNERR_PMS_URL`
- `IPTV_TUNERR_PMS_TOKEN`

Enable and tune:
- `IPTV_TUNERR_PLEX_SESSION_REAPER=1`
- `IPTV_TUNERR_PLEX_SESSION_REAPER_POLL_S=2`
- `IPTV_TUNERR_PLEX_SESSION_REAPER_IDLE_S=15`
- `IPTV_TUNERR_PLEX_SESSION_REAPER_RENEW_LEASE_S=20`
- `IPTV_TUNERR_PLEX_SESSION_REAPER_HARD_LEASE_S=1800`
- `IPTV_TUNERR_PLEX_SESSION_REAPER_SSE=1`

Notes:
- `IDLE_S` is the practical stale-session prune timer.
- `HARD_LEASE_S` is a backstop, not the primary timer.

### XMLTV language normalization

- `IPTV_TUNERR_XMLTV_PREFER_LANGS=en,eng`
- `IPTV_TUNERR_XMLTV_PREFER_LATIN=true`
- `IPTV_TUNERR_XMLTV_NON_LATIN_TITLE_FALLBACK=channel`

Purpose:
- prefer English variants when upstream XMLTV provides them
- reduce non-Latin titles when the feed is multilingual

Limit:
- cannot translate feeds that only provide one non-English variant

### HDHR wizard-lane shaping / behavior

- `IPTV_TUNERR_LINEUP_MAX_CHANNELS=479`
- `IPTV_TUNERR_LINEUP_DROP_MUSIC=true`
- `IPTV_TUNERR_LINEUP_SHAPE=na_en`
- `IPTV_TUNERR_LINEUP_REGION_PROFILE=ca_west` (example; make runtime-configurable)
- `IPTV_TUNERR_HDHR_SCAN_POSSIBLE=true|false`

Use:
- `true` for the dedicated HDHR wizard lane
- `false` for category/injected DVR children to reduce wizard mis-selection

## Recommended single-app test shape

- `13` injected DVR category children
- `1` HDHR wizard child (broad feed + cap/shaping)
- optional `1` second HDHR child if testing multiple wizard devices

Important:
- only one child should enable HDHR network mode on default ports unless custom HDHR ports are assigned.
- if you create overflow category shards, assign unique `IPTV_TUNERR_GUIDE_NUMBER_OFFSET` ranges per shard to avoid cross-provider channel collisions.

### Supervisor manifest generator overflow support

category children from a confirmed linked-channel count file.

Flags:
- `--category-counts-json <path>` (JSON map of base category -> linked count)
- `--category-cap 479` (overflow threshold and shard take size)

It expands categories into:
- `<category>`
- `<category>2`
- `<category>3`
...as needed, and injects per-child `IPTV_TUNERR_LINEUP_SKIP/TAKE`.

## Platform notes

- `VODFS` mount (`iptv-tunerr mount`) is Linux-only.
- HDHR network mode now compiles on Linux/macOS/Windows, but Windows runtime validation in this repo was smoke-tested under `wine` (which can fail UDP/TCP socket operations even when the app path is correct).

## Known Plex-side caveats (affect testing, not packaging)

- Plex may label multiple Live TV sources with the same server-level name (`plexKube`) in some clients.
- Plex can retain hidden "active grabs" that block new tunes until a Plex restart, even when `/status/sessions` shows no playback.

See also
--------
- [package-test-builds](../how-to/package-test-builds.md)
- [deployment](../how-to/deployment.md)
