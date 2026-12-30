<a id="free-public-sources-1"></a><a id="quick-start-1"></a>

# IPTV Tunerr

Turn IPTV playlists and guide data into live TV channels for Plex, Emby and Jellyfin. Run a single tuner for a home server or manage multiple lineups from one host.

> **Keep the tuner on a trusted network.** Treat the lineup, guide and stream endpoints as unauthenticated. Keep port 5004 private. The catalog and environment file can contain provider credentials.

[Downloads](https://github.com/snapetech-org/iptvtunerr/releases) · [First run](#first-run) · [Full setup](guides/installation-and-first-channels.md#quick-start) · [Manual](docs/index.md) · [Troubleshooting](docs/runbooks/iptvtunerr-troubleshooting.md) · [All guides](guides/README.md)

<table>
<tr>
<td align="center" valign="top" width="50%"><a href="docs/readme/tv-guide.webp"><img src="docs/readme/tv-guide.webp" width="100%" alt="IPTV Tunerr TV Guide showing twelve channels in a three-hour window" /></a><br /><sub>Browse the guide</sub></td>
<td align="center" valign="top" width="50%"><a href="docs/readme/dvr.webp"><img src="docs/readme/dvr.webp" width="100%" alt="DVR list with active, scheduled and completed recordings" /></a><br /><sub>Track recordings</sub></td>
</tr>
</table>

## What the tuner does

Feed IPTV Tunerr a playlist or Xtream source. It builds a channel lineup, associates guide data with each station and exposes tuner and XMLTV endpoints. That gives you one place to diagnose an empty guide, a dead channel or a provider that needs a different playback path.

| I want to… | Open |
| --- | --- |
| Choose a native binary or container | [Downloads and image names](guides/installation-and-first-channels.md#getting-your-binary) · [Unraid](docs/how-to/install-on-unraid.md) |
| Connect my media server | [Plex setup](docs/how-to/connect-plex-to-iptv-tunerr.md) · [Emby and Jellyfin](docs/emby-jellyfin-support.md) |
| Fix missing or mismatched listings | [EPG doctor](docs/how-to/fix-guide-data-with-epg-doctor.md) · [Channel intelligence](guides/channels-and-programming.md#channel-intelligence) |
| Build a custom lineup | [Programming manager](guides/channels-and-programming.md#programming-manager) · [Virtual channels](guides/channels-and-programming.md#downstream-publishing-and-virtual-channels) |
| Separate providers or add on-demand media | [Supervisor](guides/operator-reference.md#supervisor-mode) · [VOD filesystem and WebDAV](guides/operator-reference.md#vod-filesystem-and-webdav) |

## First run

Use a new directory and the [environment example](.env.example). Fill in only the source and network settings you need. If you already have a configuration, back it up and compare it with the example instead of replacing it.

```sh
cp -n .env.example .env
# Edit .env to add your source before continuing.
iptv-tunerr setup-doctor
iptv-tunerr probe
iptv-tunerr run -mode=easy
```

Resolve any failed readiness checks first. Use the tuner and guide URLs printed by the process. Play one channel, check its current programme and change channels from the same client. If the probe works but the player cannot tune, check whether the media server can reach the advertised host and port.

## Running a service

Read the [security notes](guides/installation-and-first-channels.md#security-notes) before adding remote access. Keep provider URLs out of screenshots and support logs. For an existing installation, compare [release channels](docs/how-to/release-channels.md) and back up configuration and state before switching versions.

The [operator manual](docs/index.md) separates [tutorials](docs/tutorials/index.md), [task guides](docs/how-to/index.md), [configuration reference](docs/reference/index.md) and [runbooks](docs/runbooks/index.md). See [release evidence](guides/project-and-releases.md#testing-and-release-proof) for the scope of testing and [licensing](guides/project-and-releases.md#license) for AGPL and commercial options.

<a id="contents"></a>

## Guides

<a id="automatic-two-dvr-pattern-general--sports_na"></a><a id="build"></a><a id="connect-to-your-media-server"></a><a id="fastest-first-run"></a><a id="getting-your-binary"></a><a id="it-can-generate-and-publish-your-own-guide-and-channels"></a><a id="it-fixes-the-stuff-that-usually-wastes-the-most-time"></a><a id="it-gives-operators-a-real-control-plane"></a><a id="it-gives-operators-visibility-instead-of-guesswork"></a><a id="it-handles-identity-and-oidc-migration-too"></a><a id="it-makes-unreliable-iptv-behave-like-a-normal-dvr-source"></a><a id="it-supports-staged-migration-instead-of-one-shot-cutovers"></a><a id="minimum-configuration"></a><a id="path-1-hdhr-wizard-all-three-servers"></a><a id="path-2-programmatic--auto-registration"></a><a id="path-3-supervisor-level-registration-emby--jellyfin"></a><a id="path-4-hdhr-network-mode-opt-in"></a><a id="platform-support"></a><a id="quick-start"></a><a id="run"></a><a id="security-notes"></a><a id="setup-paths"></a>

**[Installation and first channels](guides/installation-and-first-channels.md)**

<a id="1-live-tv-streaming-tuner"></a><a id="2-guide--epg"></a><a id="3-multi-provider-and-failover"></a><a id="4-post-index-stream-validation"></a><a id="autopilot-memory"></a><a id="catch-up-capsules"></a><a id="catch-up-publishing"></a><a id="catch-up-recording-daemon--one-shot"></a><a id="channel-dna"></a><a id="channel-intelligence"></a><a id="core-capabilities"></a><a id="downstream-publishing-and-virtual-channels"></a><a id="explore-before-committing"></a><a id="free-public-sources"></a><a id="ghost-hunter"></a><a id="guide-highlights"></a><a id="lineup-recipes"></a><a id="merge-modes"></a><a id="nsfw-and-safety-filtering"></a><a id="plex-lineup-harvest--programming-import"></a><a id="programming-manager"></a><a id="provider-profile-and-autotune"></a><a id="recording-catch-up-and-publish-flows"></a><a id="sports-automation"></a><a id="virtual-channels-from-owned-media"></a><a id="xtream-compatible-output"></a>

**[Channels and programming](guides/channels-and-programming.md)**

<a id="automatic-no-config-required"></a><a id="catch-up-recording-daemon--cli"></a><a id="cli-commands"></a><a id="cloudflare-provider-support"></a><a id="diagnostics"></a><a id="emby--jellyfin"></a><a id="guide--xmltv"></a><a id="key-environment-variables"></a><a id="manual-cookie-import-if-cycling-alone-is-not-enough"></a><a id="pin-a-known-good-ua"></a><a id="plex-live-tv-entitlement-proxy"></a><a id="plex-session-reaper-optional"></a><a id="provider--input"></a><a id="quick-start-config"></a><a id="streaming"></a><a id="supervisor-mode"></a><a id="tuner-identity--lineup"></a><a id="vod-filesystem-and-webdav"></a>

**[Operator reference](guides/operator-reference.md)**

<a id="documentation"></a><a id="license"></a><a id="local-security-scanning"></a><a id="recent-changes"></a><a id="repo-layout"></a><a id="testing-and-release-proof"></a>

**[Project and releases](guides/project-and-releases.md)**

[Documentation index](docs/index.md) · [Changelog](docs/CHANGELOG.md) · [Report a security issue](SECURITY.md) · [License](LICENSE) · [Issues](https://github.com/snapetech-org/iptvtunerr/issues)
