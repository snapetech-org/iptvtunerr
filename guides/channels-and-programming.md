[IPTV Tunerr](../README.md) / [Guides](README.md) / Channels and programming

# Channels and programming

- [Core Capabilities](#core-capabilities)
  - [1. Live TV streaming (tuner)](#1-live-tv-streaming-tuner)
  - [2. Guide / EPG](#2-guide--epg)
  - [Sports Automation](#sports-automation)
  - [3. Multi-provider and failover](#3-multi-provider-and-failover)
  - [4. Post-index stream validation](#4-post-index-stream-validation)
- [Channel Intelligence](#channel-intelligence)
  - [Channel DNA](#channel-dna)
  - [Autopilot Memory](#autopilot-memory)
  - [Ghost Hunter](#ghost-hunter)
  - [Provider Profile And Autotune](#provider-profile-and-autotune)
  - [Guide Highlights](#guide-highlights)
  - [Catch-Up Capsules](#catch-up-capsules)
  - [Catch-Up Publishing](#catch-up-publishing)
  - [Catch-up recording (daemon & one-shot)](#catch-up-recording-daemon--one-shot)
  - [Lineup Recipes](#lineup-recipes)
- [Programming Manager](#programming-manager)
  - [Plex lineup harvest → Programming import](#plex-lineup-harvest--programming-import)
- [Downstream Publishing And Virtual Channels](#downstream-publishing-and-virtual-channels)
  - [Xtream-compatible output](#xtream-compatible-output)
  - [Virtual channels from owned media](#virtual-channels-from-owned-media)
  - [Recording, catch-up, and publish flows](#recording-catch-up-and-publish-flows)
- [Free Public Sources](#free-public-sources)
  - [Quick start](#quick-start)
  - [Merge modes](#merge-modes)
  - [NSFW and safety filtering](#nsfw-and-safety-filtering)
  - [Explore before committing](#explore-before-committing)

## Core Capabilities

### 1. Live TV streaming (tuner)

IPTV Tunerr emulates an HDHomeRun network tuner, which means your media server sees your IPTV channels as a normal tuner instead of as an unsupported custom source.

Why that matters:
- you use the built-in Live TV flow in Plex, Emby, or Jellyfin
- you avoid custom client plugins
- you get one stable endpoint even if your real provider setup is messy underneath

- Indexes channels from M3U playlists or Xtream `player_api`
- Serves `/discover.json`, `/lineup.json`, `/stream/{id}`, `/healthz`, `/readyz` (HDHomeRun-compatible + ops readiness)
- Proxies live streams; optional ffmpeg transcode (`auto` probes codec, transcodes only if needed)
- Multi-host failover, Cloudflare detection, client-adaptive codec (Plex Web)
- Tuner count enforcement, per-instance guide number offsets for multi-DVR setups

In practice, this is the layer that makes "provider host 1 is broken today" or "browser clients need safer audio/video" into gateway policy instead of a user-visible outage.

### 2. Guide / EPG

IPTV Tunerr also serves XMLTV guide data at `/guide.xml`. It works standalone or together with the tuner.

Why that matters:
- channels with no useful guide data are much less valuable in Plex/Emby/Jellyfin
- providers often ship bad `tvg-id` values or incomplete XMLTV coverage
- operators need real show blocks, times, titles, and descriptions, not just channel-name placeholders

Three guide sources, merged automatically in priority order — highest wins per channel, lower sources gap-fill:

1. **Provider EPG** (`xmltv.php`) — fetched directly from your Xtream provider using existing credentials. Real programme schedule data, no third-party EPG required. On by default when provider credentials are set.
2. **External XMLTV** — set `IPTV_TUNERR_XMLTV_URL` to fetch an upstream guide; filtered to your channels, remapped to local guide numbers. Gap-fills provider for time windows the provider EPG doesn't cover.
3. **Provider short EPG** — optional `IPTV_TUNERR_PROVIDER_SHORT_EPG_FALLBACK=true` calls `player_api.php?action=get_short_epg` for channels whose merged guide is still empty or sparse.
4. **Built-in placeholder** — always available, zero config. Fallback for channels with no data from the real sources above.

Guide cache is pre-warmed at startup, so the first guide request is not cold. Until the first real merged guide is ready, `/guide.xml` now returns `503 Service Unavailable` with a visible placeholder XMLTV body plus `Retry-After: 5` and `X-IptvTunerr-Guide-State: loading`, which keeps clients from caching provisional startup data as a real guide. If a later fetch fails, stale data is served instead of blanking the guide. Language and script normalization can also clean up multilingual feeds (`IPTV_TUNERR_XMLTV_PREFER_LANGS`, `IPTV_TUNERR_XMLTV_PREFER_LATIN`).

During catalog build, IPTV Tunerr can also repair or assign channel `TVGID`s from
provider/external XMLTV channel metadata before `LIVE_EPG_ONLY` filtering runs. That
uses deterministic tiers only (exact `tvg-id`, alias override, normalized exact-name
match). Optional alias overrides come from `IPTV_TUNERR_XMLTV_ALIASES`.

`epg-link-report` shows exactly which channels are linked, which are not, and whether the match came from an exact ID, alias, or normalized-name repair.

`guide-health` is the operator-facing answer to the tester complaint of "I only get channel names, not what's on." It checks the actual merged guide output and tells you, per channel:
- whether it has real programme rows with start/stop blocks
- whether real coverage is sparse enough to look like "Unknown airing" in clients
- whether it only has placeholder channel-name guide rows
- whether it has no guide rows at all
- whether the XMLTV match came from exact ID, alias override, name repair, or nowhere

`epg-doctor` is the one-shot workflow that combines both sides:
- deterministic XMLTV matching
- actual merged-guide coverage
- a single summary of what is broken and what to fix first

When those normalized-name repairs look trustworthy, `epg-doctor` can now emit a ready-to-review alias override file so you can persist the fixes instead of rediscovering them every run:

```bash
iptv-tunerr epg-doctor \
  -catalog ./catalog.json \
  -guide http://127.0.0.1:5004/guide.xml \
  -xmltv http://example/xmltv.xml \
  -write-aliases ./aliases.review.json

curl -s http://127.0.0.1:5004/guide/aliases.json | jq
```

These two capabilities run from the same process. They can be used independently: point your media server at the tuner URL for streams and at a different guide source, or use IPTV Tunerr for both.

### Sports Automation

Tunerr can use API-Sports schedules for MLB, NFL, NCAA Football, and NBA to find live events in the lineup you already serve. It matches both teams and the scheduled time against Tunerr's merged XMLTV guide, then publishes a separate event playlist and guide without changing your regular lineup. Generated channels still stream through Tunerr's normal `/stream/{channel_id}` gateway.

When a known fixture moves, Sports Automation drops outdated listings and shows the previous kickoff on the Sports page. Each feed returns when its programme confirms both teams at the revised time. [How reschedules work](../docs/how-to/sports-automation.md#when-kickoff-changes).

Manage datasets, team filters, refreshes, and match results from the authenticated Sports page in the WebUI. Enter the API-Sports key there; Tunerr stores it in an owner-only state file and applies it immediately. The operator API is available at `/v1/sports/automation`, `/v1/sports/credentials`, `/v1/sports/status`, `/v1/sports/events`, and `/v1/sports/refresh`; clients can import `/sports/live.m3u` with `/sports/guide.xml`. Deployments that manage secrets through environment variables can still set `IPTV_TUNERR_API_SPORTS_KEY`, which takes precedence. See the [Sports Automation guide](../docs/how-to/sports-automation.md) for setup and matching details.

### 3. Multi-provider and failover

IPTV Tunerr can pull from multiple provider subscriptions simultaneously and merge them into one catalog.

**Multiple hosts, one subscription** — failover across CDN endpoints for the same account:
```bash
IPTV_TUNERR_PROVIDER_URLS=http://host1.com,http://host2.com,http://backup.com
```
All hosts are probed at startup; the fastest/healthiest wins for catalog indexing. Every host's stream URLs are stored as per-channel fallbacks — so if CDN 1 goes down mid-stream, the gateway automatically retries on CDN 2 without re-indexing.

**Multiple subscriptions** — merge channels from separate provider accounts:
```bash
IPTV_TUNERR_PROVIDER_URL=http://provider1.com
IPTV_TUNERR_PROVIDER_USER=user1
IPTV_TUNERR_PROVIDER_PASS=pass1

IPTV_TUNERR_PROVIDER_URL_2=http://provider2.com
IPTV_TUNERR_PROVIDER_USER_2=user2
IPTV_TUNERR_PROVIDER_PASS_2=pass2
# _3, _4, ... continue the pattern
```
Each numbered provider is independently probed. The best host indexes the catalog; all provider hosts become stream URL fallbacks per channel. Channels with duplicate `tvg-id` values across providers are deduplicated — one entry in the lineup with all matching stream URLs ranked and available for failover.

When a deduplicated channel has several distinct provider-account credential sets behind it, the gateway now spreads active streams across those accounts instead of always retrying the first ranked URL. Use `IPTV_TUNERR_PROVIDER_ACCOUNT_MAX_CONCURRENT` if one credential set should allow more than one active viewer. If one specific credential set starts returning upstream concurrency-limit responses, Tunerr now learns a tighter cap for that account and exposes it on `/provider/profile.json`. If separate Tunerr pods/processes share the same upstream account, point them at the same `IPTV_TUNERR_PROVIDER_ACCOUNT_SHARED_LEASE_DIR` so they enforce one shared pool instead of one local pool per process. Shared leases default to a short `2m` stale TTL; active streams heartbeat their lease, while orphaned leases from crashes or pod replacement clear quickly.

For duplicate viewers on the exact same channel, Tunerr can also reuse one live session instead of burning another provider fetch. Today that works in three concrete lanes:
- the native `hls_go` shared relay for same-channel duplicate consumers
- the live FFmpeg HLS remux/transcode path when the requested output shape matches, including `video/mp2t` and named-profile `fMP4`
- profile-selected ffmpeg packaged HLS (`output_mux: "hls"`) for identical output profiles, where later viewers get the existing packaged session/playlist instead of starting another upstream pull

New shared viewers also get a bounded startup replay window from the existing session, which matters for late joins on formats like `fMP4` where the useful init/header bytes are at the front of the stream.

That means the practical answer for “several people are watching the same PPV” is now better than simple account spreading: if the requested output shape matches, Tunerr can keep them on one upstream/account session rather than counting each viewer as a separate provider pull.

### 4. Post-index stream validation

After indexing, IPTV Tunerr can optionally probe channels' primary stream URLs and drop channels whose completed probes fail.

```bash
IPTV_TUNERR_SMOKETEST_ENABLED=true
```

What it does:
- Probes each channel's primary stream URL concurrently
- For MPEG-TS streams: sends an HTTP Range request for the first 4 KB (avoids pulling full streams)
- For HLS streams: fetches the playlist and validates `#EXTM3U` / `#EXTINF` content
- Channels whose completed probes return a non-200/206 response or invalid content are dropped from the catalog
- Channels left untested by the sample or five-minute wall-clock cap stay in the catalog; an interrupted probe is not cached as a failure

To avoid re-probing thousands of channels on every restart, set a cache file:

```bash
IPTV_TUNERR_SMOKETEST_CACHE_FILE=/var/lib/iptvtunerr/smoketest-cache.json
IPTV_TUNERR_SMOKETEST_CACHE_TTL=4h
```

Results are cached per URL. On the next index run, channels whose URLs have a fresh cache entry skip the probe entirely — only new or expired entries are re-checked.
For a large provider, use a persistent cache and optionally set a sample cap. Each capped pass randomizes URLs, so repeated runs can gradually check the full list without replacing untested entries with false failures.

Key tuning variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `IPTV_TUNERR_SMOKETEST_ENABLED` | `false` | Enable post-index stream probing |
| `IPTV_TUNERR_SMOKETEST_TIMEOUT` | `8s` | Per-channel probe timeout |
| `IPTV_TUNERR_SMOKETEST_CONCURRENCY` | `10` | Parallel probes |
| `IPTV_TUNERR_SMOKETEST_MAX_CHANNELS` | `0` (all) | Random sample cap on unique primary stream URLs (0 = no sample cap) |
| `IPTV_TUNERR_SMOKETEST_MAX_DURATION` | `5m` | Wall-clock probe budget; remaining channels are kept as untested |
| `IPTV_TUNERR_SMOKETEST_CACHE_FILE` | — | Path to persistent probe result cache |
| `IPTV_TUNERR_SMOKETEST_CACHE_TTL` | `4h` | How long a cached result stays valid |

---

## Channel Intelligence

This is where IPTV Tunerr stops being "just a relay" and starts behaving like an operator tool.

The channel-intelligence surfaces answer questions that are otherwise annoying to debug:
- Which channels are actually trustworthy?
- Which ones only barely have guide coverage?
- Which ones have enough fallbacks to survive a bad upstream host?
- Which channels are duplicates of the same real-world station?
- What should I prune before exposing this lineup to users?

The per-channel health report scores:
- guide confidence
- stream resilience
- backup-stream depth
- next actions to improve weak channels
- and now a leaderboard view so the best and worst channels are obvious without reading the whole report

Two entry points:

```bash
# offline / operator report
iptv-tunerr channel-report -catalog ./catalog.json

# include XMLTV match provenance too
iptv-tunerr channel-report -catalog ./catalog.json -xmltv http://example/xmltv.xml -aliases ./aliases.json

# leaderboard / hall-of-fame view
iptv-tunerr channel-leaderboard -catalog ./catalog.json -limit 10
```

```bash
# live server endpoint
curl -s http://127.0.0.1:5004/channels/report.json | jq
curl -s http://127.0.0.1:5004/channels/leaderboard.json?limit=10 | jq

# guide-health / EPG doctor style report
iptv-tunerr guide-health -catalog ./catalog.json -guide http://127.0.0.1:5004/guide.xml -xmltv http://example/xmltv.xml -aliases ./aliases.json
iptv-tunerr epg-doctor -catalog ./catalog.json -guide http://127.0.0.1:5004/guide.xml -xmltv http://example/xmltv.xml -aliases ./aliases.json
curl -s http://127.0.0.1:5004/guide/health.json | jq
curl -s http://127.0.0.1:5004/guide/doctor.json | jq
```

When XMLTV is supplied, the report also shows whether a channel matched by:
- exact `tvg-id`
- alias override
- normalized-name repair
- or not at all

### Channel DNA

Each live channel now gets a persisted `dna_id`. That gives IPTV Tunerr a stable identity even when provider names, numbers, or stream URLs are noisy.

Why it matters:
- merged provider lineups can treat variants as the same underlying channel
- reports and automation can hang off a stable key instead of a brittle display name
- future routing and matching logic has something durable to learn against

Channel DNA is surfaced through:
- live endpoint: `/channels/dna.json`
- CLI export: `iptv-tunerr channel-dna-report`
- grouping by shared identity so duplicate variants become visible as one cluster

### Autopilot Memory

Autopilot memory lets IPTV Tunerr remember what already worked.

Instead of rediscovering the same successful playback decision over and over, the system can remember a winning transcode/profile choice and the last known-good stream path for a specific `dna_id + client_class` pair and reuse them later.

- startup can load a JSON memory file with remembered playback decisions
- decisions are keyed by `dna_id + client_class`
- once a stream path actually succeeds, Tunerr can remember the winning transcode/profile choice and preferred upstream URL/host for that channel/client class pair
- later requests from the same client class can reuse that remembered choice before falling back to generic client-adaptation rules

Enable it with:

```bash
IPTV_TUNERR_AUTOPILOT_STATE_FILE=/var/lib/iptvtunerr/autopilot.json
```

Autopilot now also exposes a lightweight operator report:

```bash
iptv-tunerr autopilot-report -state-file /var/lib/iptvtunerr/autopilot.json
curl -s http://127.0.0.1:5004/autopilot/report.json | jq
```

And it can now feed hot-start behavior:
- channels with repeated successful Autopilot hits can automatically get a more aggressive startup profile
- explicit favorites can be marked with `IPTV_TUNERR_HOT_START_CHANNELS`
- the ffmpeg HLS startup gate then uses lower startup thresholds and stronger keepalive/bootstrap for those channels

### Ghost Hunter

Ghost Hunter is aimed at one of the nastiest Plex support loops: playback looks dead, but something is still holding on to the session.

- `iptv-tunerr ghost-hunter` watches Plex Live TV sessions over a short observation window
- it classifies visible stalls using the same idle/lease heuristics as the built-in reaper
- it can optionally stop stale visible transcode sessions
- live server endpoint: `/plex/ghost-report.json`
- for visible stale sessions it now recommends rerunning with stop mode first
- when no visible sessions exist, it now emits a structured hidden-grab escalation with a recovery command and runbook pointer
- the CLI can trigger the guarded hidden-grab helper directly with `-recover-hidden dry-run|restart`

Examples:

```bash
iptv-tunerr ghost-hunter -observe 4s
iptv-tunerr ghost-hunter -observe 6s -stop
curl -s "http://127.0.0.1:5004/plex/ghost-report.json?observe=4s" | jq
```

Limit: hidden Plex grabs that do not appear in `/status/sessions` still need the existing recovery helper or a Plex restart, but Ghost Hunter now tells you that directly instead of leaving you to guess.

### Provider Profile And Autotune

Providers often fail in provider-specific ways: vague concurrency caps, HLS instability, Cloudflare blocks, or brittle auth/header expectations.

The provider profile makes those conditions visible:
- live server endpoint: `/provider/profile.json`
- exposes the gateway's learned effective tuner cap
- records recent upstream concurrency-limit signals
- records Cloudflare-abuse block hits when fail-fast mode is enabled
- shows current auth-context forwarding posture (`Cookie`, `Referer`, `Origin`) and related safety knobs
- now also exposes whether HLS reconnect has been auto-armed after observed HLS instability

Example:

```bash
curl -s http://127.0.0.1:5004/provider/profile.json | jq
```

Provider autotune is intentionally conservative:
- `IPTV_TUNERR_PROVIDER_AUTOTUNE=true` by default
- if `IPTV_TUNERR_FFMPEG_HLS_RECONNECT` is not explicitly set and Tunerr has already observed HLS playlist/segment instability, ffmpeg HLS reconnect is auto-enabled on later requests
- explicit `IPTV_TUNERR_FFMPEG_HLS_RECONNECT=true|false` still wins over autotune

### Guide Highlights

Guide highlights repackage the merged guide into something immediately useful instead of forcing every client or operator workflow to start from raw XMLTV.

- live endpoint: `/guide/highlights.json`
- packages the cached merged guide into:
  - `current`
  - `starting_soon`
  - `sports_now`
  - `movies_starting_soon`
- query params:
  - `soon=30m`
  - `limit=12`

Example:

```bash
curl -s "http://127.0.0.1:5004/guide/highlights.json?soon=45m&limit=10" | jq
```

### Catch-Up Capsules

Catch-up capsules turn guide rows into publishable programme blocks. This is the bridge between "Live TV is on right now" and "I want something library-like to click on."

- live endpoint: `/guide/capsules.json`
- CLI export: `iptv-tunerr catchup-capsules`
- turns real guide rows into publishable capsule candidates with:
  - `capsule_id`
  - `dna_id`
  - `lane`
  - `state`
  - `publish_at`
  - `expires_at`
- query params:
  - `horizon=3h`
  - `limit=20`

Example:

```bash
curl -s "http://127.0.0.1:5004/guide/capsules.json?horizon=4h&limit=12" | jq
curl -s "http://127.0.0.1:5004/guide/capsules.json?horizon=4h&limit=12&replay_template=http://provider.example/timeshift/{channel_id}/{duration_mins}/{start_xtream}" | jq
iptv-tunerr catchup-capsules -catalog ./catalog.json -xmltv http://127.0.0.1:5004/guide.xml -out ./capsules.json
iptv-tunerr catchup-capsules -catalog ./catalog.json -xmltv http://127.0.0.1:5004/guide.xml -layout-dir ./capsule-layout
```

### Catch-Up Publishing

Catch-up publishing takes those programme blocks and writes actual media-server-ingestible output.

- CLI: `iptv-tunerr catchup-publish`
- writes real library-ingestible `.strm + .nfo` items into lane directories:
  - `sports/`
  - `movies/`
  - `general/`
- writes `publish-manifest.json`
- can create/reuse and refresh matching movie libraries in:
  - Plex
  - Emby
  - Jellyfin
- current Jellyfin support uses Jellyfin's native virtual-folder API shape:
  - list via `GET /Library/VirtualFolders`
  - create via `POST /Library/VirtualFolders` with query params

Why this matters:
- users get a browsable near-live library, not only a DVR grid
- operators can publish sports, movies, and general lanes separately
- the same feed can be reused across Plex, Emby, and Jellyfin
- when a replay-capable source exists, the same workflow can now publish real replay `.strm` targets instead of only live launchers
- duplicate programme rows that share the same `dna_id + start + title` are now curated down to the richer capsule before export/publish
- for sources without replay URLs, `catchup-record` can record current in-progress capsules to local TS files and `record-manifest.json`; `catchup-daemon` runs the same capture path continuously with scheduling, concurrency limits, and persistent state

### Catch-up recording (daemon & one-shot)

| Command | Purpose |
|---------|---------|
| `catchup-record` | One pass: record current `in_progress` capsules from the guide into `<out-dir>` |
| `catchup-daemon` | Long-running: poll the guide, record eligible programmes, maintain `recorder-state.json` under `-out-dir` |
| `catchup-recorder-report` | Print a JSON summary of the recorder state file (same model as `/recordings/recorder.json` when the server knows the path) |

Highlights:
- **Fallback URLs**: with `-record-upstream-fallback` (default on), capture tries the Tunerr `/stream/<channel>` URL first, then catalog stream fallbacks on failure.
- **Deprioritize bad hosts**: set `IPTV_TUNERR_RECORD_DEPRIORITIZE_HOSTS=bad.cdn.example,slow.provider.com` so matching upstreams are tried after healthier catalog URLs (relay URL stays first).
- **Retention**: count limits, per-lane byte budgets, and optional `-retain-completed-max-age` / `-retain-completed-max-age-per-lane` (e.g. `72h`, `7d`).
- **Observability**: per-item and aggregate metrics for HTTP attempts, retries, bytes resumed, and upstream switches.

Full flags: [docs/reference/cli-and-env-reference.md](../docs/reference/cli-and-env-reference.md) · design context: [docs/explanations/always-on-recorder-daemon.md](../docs/explanations/always-on-recorder-daemon.md)

Live-validated on the cluster:
- Emby catch-up publish created lane libraries and on-disk `.strm + .nfo` content on the server PVC
- Jellyfin catch-up publish created the same lane libraries and on-disk content after the Jellyfin-specific API compatibility fix
- Plex catch-up publish code path is implemented and tested, but Plex itself was not running in the validation namespace during this release pass

Example:

```bash
iptv-tunerr catchup-publish \
  -catalog ./catalog.json \
  -xmltv http://127.0.0.1:5004/guide.xml \
  -stream-base-url http://127.0.0.1:5004 \
  -replay-url-template "http://provider.example/timeshift/{channel_id}/{duration_mins}/{start_xtream}" \
  -out-dir ./catchup-published \
  -register-plex
```

Replay behavior is now explicit:
- without a replay template, generated items are near-live launchers and each `.strm` points back to the matching live channel stream
- with `-replay-url-template` or `IPTV_TUNERR_CATCHUP_REPLAY_URL_TEMPLATE`, generated items become source-backed replay launchers and `.strm` points at the rendered replay URL for that programme window
- rerun the publisher on a schedule to keep the libraries fresh as programme windows roll

Useful replay template variables:
- `{channel_id}`
- `{guide_number}`
- `{start_xtream}` / `{stop_xtream}` (`YYYY-MM-DD:HH-MM`)
- `{duration_mins}`
- `{start_unix}` / `{stop_unix}`
- `{title_query}` / `{channel_name_query}`

### Lineup Recipes

You can also use the intelligence layer to shape the lineup itself instead of dumping everything into the server and hoping for the best:

```bash
IPTV_TUNERR_LINEUP_RECIPE=high_confidence  # keep only the strongest guide-ready channels
IPTV_TUNERR_LINEUP_RECIPE=balanced         # rank by combined score
IPTV_TUNERR_LINEUP_RECIPE=guide_first      # rank by guide confidence first
IPTV_TUNERR_LINEUP_RECIPE=resilient        # rank by backup-stream resilience first
IPTV_TUNERR_LINEUP_RECIPE=sports_now       # keep sports-heavy channels only
IPTV_TUNERR_LINEUP_RECIPE=sports_na        # keep North America sports-first channels only
IPTV_TUNERR_LINEUP_RECIPE=kids_safe        # keep kid/family-safe channels only
IPTV_TUNERR_LINEUP_RECIPE=locals_first     # bubble likely local/regional channels to the top
IPTV_TUNERR_LINEUP_EXCLUDE_RECIPE=sports_na # remove a built-in recipe from this lineup before applying the normal recipe
IPTV_TUNERR_LINEUP_DROP_SPORTS=true        # remove sports/event-like rows from a general/cable DVR before cap
IPTV_TUNERR_LINEUP_DEDUPE=stable           # collapse strong duplicate channel identities before cap/shard logic
IPTV_TUNERR_LINEUP_EXCLUDE_CHANNEL_IDS=123,456 # remove exact channel_id/guide_number/tvg_id values before shaping
IPTV_TUNERR_DNA_POLICY=prefer_best         # collapse duplicate dna_id variants to the strongest candidate
IPTV_TUNERR_GUIDE_POLICY=healthy           # keep only channels with non-sparse real programme blocks once guide cache is ready
IPTV_TUNERR_REGISTER_RECIPE=healthy        # use channel-intelligence scoring to prune/reorder channels before Plex/Emby/Jellyfin registration
# or: sports_now | sports_na | kids_safe | locals_first
```

For durable server-side curation beyond the built-in lineup recipes, set `IPTV_TUNERR_PROGRAMMING_RECIPE_FILE=/path/to/programming.json`. Tunerr will then expose `/programming/categories.json`, `/programming/channels.json`, `/programming/order.json`, `/programming/backups.json`, `/programming/harvest.json`, `/programming/harvest-import.json`, `/programming/recipe.json`, and `/programming/preview.json`, apply category/channel overrides before the final lineup is exposed to Plex, support `order_mode: "recommended"` for a server-side Local/News/Sports/etc. ordering, optionally collapse exact same-channel siblings into one visible row with merged backup stream URLs via `collapse_exact_backups: true`, and turn a saved Plex lineup-harvest report (`IPTV_TUNERR_PLEX_LINEUP_HARVEST_FILE`) into a previewable/applyable recipe import with reported match strategies, including a local-broadcast stem fallback when exact market strings differ.

For synthetic channels from owned media, set `IPTV_TUNERR_VIRTUAL_CHANNELS_FILE=/path/to/virtual-channels.json`; Tunerr will then expose `/virtual-channels/rules.json`, `/virtual-channels/preview.json`, `/virtual-channels/schedule.json`, `/virtual-channels/live.m3u`, and `/virtual-channels/stream/<id>.mp4`.

For catch-up preview/publish flows:

```bash
IPTV_TUNERR_CATCHUP_GUIDE_POLICY=healthy
```

---

## Programming Manager

This is the part of Tunerr that turns "here is a giant merged provider mess" into
"here is my actual lineup."

The dedicated deck now has a real server-backed Programming lane. It is not
just a thin browser filter over `lineup.json`.

What it can do now:
- browse one source/category at a time without losing global context
- show cached guide-health and next-hour EPG for large category lists in one request
- filter to channels that already have real guide coverage
- filter to channels that are not already in the curated lineup
- preview the selected channel live in the web UI through Tunerr’s own stream path
- inspect exact-match backup sources behind a visible channel
- set a preferred primary source for that collapsed row
- persist server-side manual ordering
- save all of that into a durable recipe file that survives refreshes and restarts

Key server surfaces:
- `/programming/categories.json`
- `/programming/browse.json`
- `/programming/channels.json`
- `/programming/channel-detail.json`
- `/programming/order.json`
- `/programming/backups.json`
- `/programming/recipe.json`
- `/programming/preview.json`

The practical effect is that "browse channels, check if guide data is real, hit
space, save lineup" is no longer only a tester-side curses experiment. Tunerr
now owns that workflow.

It also carries richer source descriptors when the provider gives enough signal,
so the UI can show context like:

```text
US | ENTERTAINMENT | HD / RAW / 60 FPS
```

That context is derived from source metadata where possible; Tunerr does not
fake codec/resolution truth it has not actually inferred.

### Plex lineup harvest → Programming import

Tunerr also productized the old Plex wizard/oracle experiments.

`plex-lineup-harvest` now supports two modes:
- `oracle`
  - probe several tuner cap/shape variants against Plex's HDHR/XMLTV path
  - capture discovered lineup titles and channel-map strength
- `provider`
  - query Plex's real provider lineup catalog directly by country + postal code
  - capture real cable / satellite / OTA lineup titles and optional lineup channel rows

In both modes it can:
- save structured harvest reports
- feed those reports back into Programming Manager

That means you can now go from:
- "what local-market/cable lineup does Plex like here?"

to:
- "apply that harvested lineup as a starting recipe for my real curated lineup"

Key pieces:
- CLI: `iptv-tunerr plex-lineup-harvest`
- saved report file: `IPTV_TUNERR_PLEX_LINEUP_HARVEST_FILE`
- live request surface: `/programming/harvest-request.json`
- operator workflow: `/ops/workflows/programming-harvest.json`
- `/programming/harvest.json`
- `/programming/harvest-import.json`
- `/programming/harvest-assist.json`

The deck can now:
- request a fresh harvest run directly from Plex
- preview and apply the top-ranked harvest assists directly

Important operational distinction:
- `oracle` mode is synthetic on purpose: it learns what lineup Plex maps back when you hand it a Tunerr/XMLTV tuner shape.
- `provider` mode is the real provider path: it asks Plex's lineup catalog for provider titles like cable or OTA offerings and stores those real titles in the harvest report.
- Canadian provider harvest works with a full postal code such as `S4P3X1` or `S4P 3X1`, and Tunerr now normalizes lowercase country input like `ca` before querying Plex.
- If `provider` mode is requested without an explicit country/postal code, Tunerr now falls back to a built-in timezone lookup with two stages: exact timezone matches for many common zones, then a timezone-family approximation when there is no direct hit. The lookup data lives in `internal/plexharvest/provider_tz_defaults.json`. This is deterministic and local; it does not depend on a public geolocation API.

---

## Downstream Publishing And Virtual Channels

Tunerr is no longer only an ingest-and-relay box. It now has meaningful
downstream publishing surfaces too.

### Xtream-compatible output

For downstream clients that want Xtream-style access instead of HDHR-style
tuner endpoints, Tunerr now has a read-only Xtream layer with entitlement
scoping.

It includes:
- `player_api.php`
- `get.php`
- `xmltv.php`
- `/live/<user>/<pass>/<channel>.ts`
- `/movie/<user>/<pass>/<id>.mp4`
- `/series/<user>/<pass>/<episode>.mp4`

That surface is backed by Tunerr’s real guide, lineup, VOD, and virtual-channel
pipeline. It is not a disconnected side export.

### Virtual channels from owned media

Virtual channels have moved well beyond a toy preview.

With `IPTV_TUNERR_VIRTUAL_CHANNELS_FILE`, Tunerr now supports:
- durable virtual-channel rules
- schedule preview
- rolling synthetic schedule output
- focused channel detail
- station report and recovery report surfaces
- live M3U export
- a synthetic guide at `/virtual-channels/guide.xml`
- current-slot playback at `/virtual-channels/stream/<id>.mp4`
- optional branded playback at `/virtual-channels/branded-stream/<id>.ts`
- downstream Xtream live exposure for the same virtual channels

So the owned-media path now behaves like a real publishable TV surface instead
of only a lab preview.

It also now has the first real station-ops runtime loop instead of only static
schedule metadata:
- station branding metadata with per-channel `stream_mode`
- rendered slate output and branded-stream overlays
- deck-side branding and recovery controls
- filler/recovery execution on startup failures, bad response bodies, and
  repeated midstream stall/error/content-probe events
- ordered fallback-chain walking with explicit exhaustion reporting
- persisted virtual recovery history when
  `IPTV_TUNERR_VIRTUAL_CHANNEL_RECOVERY_STATE_FILE` is configured

### Recording, catch-up, and publish flows

Tunerr also now has a broader "live source becomes library/product output" story:
- catch-up capsules
- catch-up publishing
- recorder rules/history
- one-shot and daemonized capture
- virtual channels
- Xtream publishing

That combination is the start of "simulate cable TV from messy IPTV + owned
media" rather than only "make Plex accept a playlist."

---

## Free Public Sources

Supplement or enrich your paid lineup with public M3U feeds fetched at index time. No redistribution — sources are fetched fresh on each catalog build and never committed to the repo.

~35% of the ~40k streams in public aggregator lists are actively live at any given time. The rest are dead hosts, geo-blocked, or require CF bypass. IPTV Tunerr handles this cleanly: free channels go through the same NSFW filtering, smoketest, EPG repair, CF bypass, and autopilot as paid channels.

### Quick start

```bash
# Gap-fill with UK + US public channels (government TV, news, local stations)
IPTV_TUNERR_FREE_SOURCE_IPTV_ORG_COUNTRIES=gb,us

# Add free streams as resilience fallback behind paid streams on matching channels
IPTV_TUNERR_FREE_SOURCE_MODE=merge
IPTV_TUNERR_FREE_SOURCE_IPTV_ORG_CATEGORIES=news,sports

# Use a custom aggregator feed
IPTV_TUNERR_FREE_SOURCES="$IPTV_TUNERR_FREE_SOURCE_PRIGOANA_URL"
```

### Merge modes

| Mode | What it does |
|------|-------------|
| `supplement` (default) | Add free channels whose `tvg-id` is not in the paid lineup — pure gap-fill, paid untouched |
| `merge` | Append free stream URLs as fallback behind paid on matching channels; add new channels for gaps |
| `full` | Combine everything, deduplicated by `tvg-id`; paid wins on conflicts |

Free channels are re-numbered to start after the highest paid guide number — no lineup collisions in Plex/Emby/Jellyfin.

### NSFW and safety filtering

By default, channels flagged `is_nsfw` in iptv-org's `channels.json` or on their `blocklist.json` are dropped, as are channels with a broadcast end-date. Both the blocklist and metadata are cached alongside the M3U content.

```bash
# Keep NSFW channels but tag with [NSFW] group prefix (route via separate supervisor instance)
IPTV_TUNERR_FREE_SOURCE_FILTER_NSFW=false
```

### Explore before committing

```bash
iptv-tunerr free-sources -by-group              # what's in the feed by group
iptv-tunerr free-sources -catalog ./catalog.json  # what would be added to your catalog
iptv-tunerr free-sources -probe -probe-max 50   # live pass rate on a sample
```

Full env var reference: [`docs/reference/cli-and-env-reference.md`](../docs/reference/cli-and-env-reference.md)

---

[All guides](README.md) · [Back to IPTV Tunerr](../README.md)
