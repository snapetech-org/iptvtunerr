---
id: howto-multiple-tuners-one-ip
type: how-to
status: current
tags: [plex, tuner, supervisor, docker, kubernetes]
---

# Run multiple tuners on one IP

Starting in v0.1.99, one IPTV Tunerr supervisor can serve several logical tuners on one IP. For example, Plex can reach a news tuner on port 5200 and a sports tuner on port 5201. Each child serves its own device identity, lineup, guide, and stream URLs. The supervisor records the port assigned to each identity in SQLite and reuses that assignment when the config order changes.

Use this setup for separate lineups or DVRs on one Plex server. If you only need more simultaneous streams from one lineup, size `IPTV_TUNERR_TUNER_COUNT` to the provider's connection budget. The port pool manages tuner endpoints. Multiple active Plex servers, recording coordination, and failover are outside its scope.

## Prepare the catalogs and config

Use IPTV Tunerr v0.1.99 or later. Prepare two existing IPTV Tunerr catalogs with live channels, using `iptv-tunerr index` with each lineup's provider or M3U settings. See [deployment](deployment.md) for indexing and provider configuration.

Place `supervisor.json`, `news.json`, and `sports.json` in a writable directory. Start with this config for Plex and Tunerr on the same host or in the same pod:

```json
{
  "restart": true,
  "tunerPorts": {
    "stateFile": "tuner-ports.sqlite",
    "firstPort": 5200,
    "lastPort": 5201,
    "bindHost": "127.0.0.1",
    "advertiseHost": "127.0.0.1"
  },
  "instances": [
    {
      "name": "news",
      "args": ["serve", "-mode=full", "-catalog=news.json"]
    },
    {
      "name": "sports",
      "args": ["serve", "-mode=full", "-catalog=sports.json"],
      "env": {"IPTV_TUNERR_GUIDE_NUMBER_OFFSET": "2000"}
    }
  ]
}
```

This config starts without contacting Plex. It assumes both catalogs are readable by the Tunerr process. Choose a guide-number offset that keeps the resulting lineups disjoint. Set any child-specific XMLTV or provider settings under that child's `env`. Give each indexing child a separate writable catalog if you switch to `run`.

`bindHost` is the address each child listens on. `advertiseHost` is the hostname or address Plex uses to reach those listeners. Both are bare hosts, without a scheme or port. The advertised URL always uses HTTP and the allocated port. Choose an address reachable from Plex and restrict tuner ports to the media server or trusted network.

## Choose a deployment

### Bare metal or systemd

Run from the directory holding the config and catalogs:

```bash
iptv-tunerr supervise -config ./supervisor.json
```

For systemd, use that directory as `WorkingDirectory` and pass the absolute config path in `ExecStart`. If Plex is on another machine, bind to the Tunerr host's LAN address and use its stable LAN name or address as `advertiseHost`. Open TCP 5200 and 5201 from the Plex server. The same command and JSON work on Windows, macOS, and Linux.

### Docker Compose

For Plex on the Docker host, change `bindHost` to `0.0.0.0` in `supervisor.json` and keep `advertiseHost` set to `127.0.0.1`. Put the config and catalogs in `./tunerr-data`. Keep this directory writable by the container user (UID/GID 10001 in the standard image).

```yaml
services:
  tunerr:
    image: ghcr.io/snapetech-org/iptvtunerr:v0.1.99
    working_dir: /var/lib/iptvtunerr
    command: ["supervise", "-config", "supervisor.json"]
    volumes:
      - ./tunerr-data:/var/lib/iptvtunerr
    ports:
      - "127.0.0.1:5200:5200"
      - "127.0.0.1:5201:5201"
    restart: unless-stopped
```

Start it with `docker compose up -d`. For Plex on a different LAN host, publish the same ports on the Docker host's LAN address and advertise that address or its DNS name. If Plex and Tunerr are containers on a shared Docker network, advertise the Compose service name (`tunerr`) and omit the host port mappings. Plex in a separate container has its own loopback address.

### Kubernetes or k3s

When Tunerr runs alongside Plex in the same pod, use the loopback config and a writable persistent volume for the SQLite file. No Service is needed for the tuner ports.

When Tunerr runs in a separate pod, set `bindHost` to `0.0.0.0` and `advertiseHost` to a Service name that resolves from Plex, such as `tunerr-tuners.media.svc.cluster.local`. Keep the catalog working directory and port database on writable persistent storage. If the config lives in a read-only ConfigMap mount, set `stateFile` to an absolute path on the writable volume, such as `/data/tuner-ports.sqlite`, and set the container's `workingDir` to `/data` for the relative catalog paths.

Adapt the [k3s Deployment](k3s-deployment.md#deployment) to use the v0.1.99 or later image with `args: ["supervise", "-config", "/config/supervisor.json"]`. Use one replica and the `Recreate` deployment strategy to avoid simultaneous registration owners during rollout. Mount the ConfigMap at `/config` and a writable PVC with the catalogs at `/data`. Point the sample HTTP probes at the managed port, for example 5200. Verify each additional tuner separately.

For the separate pod, this Service selects a pod labeled `app: iptvtunerr` in the `media` namespace:

```yaml
apiVersion: v1
kind: Service
metadata:
  name: tunerr-tuners
  namespace: media
spec:
  selector:
    app: iptvtunerr
  ports:
    - name: news
      port: 5200
      targetPort: 5200
    - name: sports
      port: 5201
      targetPort: 5201
```

Plex outside the cluster needs a stable hostname or address reachable from its network, with both ports forwarded using the same numbers. Use that address for `advertiseHost`.

## Verify and register in Plex

The supervisor logs the assigned address for each child. From the Plex server's network, check those exact URLs. Adjust the host below for your deployment:

```bash
HOST=127.0.0.1
for PORT in 5200 5201; do
  BASE="http://${HOST}:${PORT}"
  curl -fsS "${BASE}/discover.json" && printf '\n'
  curl -fsS "${BASE}/lineup.json" && printf '\n'
  curl -fsS -o /dev/null "${BASE}/guide.xml"
done
```

In `discover.json`, verify that `DeviceID` differs and that `BaseURL` and `LineupURL` use the expected port. Check that each lineup contains the intended channels and that stream URLs point at the same tuner endpoint. A guide still preparing can return HTTP 503. Check its readiness again before mapping channels.

Choose one registration method per tuner:

- **Explicit setup.** Start with the `serve` config above. In Plex, open **Settings → Live TV & DVR** and use the explicit tuner address or the API workflow in the [Plex setup guide](connect-plex-to-iptv-tunerr.md). Use the full host and port for each tuner. Managed children default to HTTP only, so they will not announce themselves through HDHomeRun LAN broadcast discovery.
- **Automatic API registration.** For an already indexed catalog, set a child's args to `["run", "-mode=full", "-skip-index", "-skip-health", "-catalog=news.json", "-register-plex=api"]`. Use the appropriate catalog for each child. Supply `IPTV_TUNERR_PMS_URL` and `IPTV_TUNERR_PMS_TOKEN` in that child's environment. The supervisor filters these variables out of the inherited parent environment. Keep the private supervisor config or its secret-backed equivalent readable only to the service account. Keep a single registration owner per device.

Check Plex for two distinct registered devices and the expected guide mapping. Play a channel from each lineup, try simultaneous playback within the provider's connection budget, and schedule a short recording from each. Restart Tunerr and confirm the endpoints and mappings survive. Test the two-device flow on a disposable Plex instance before moving existing DVRs. The release verified two real Tunerr listeners and preserved assignments after restart. Live Plex registration and recording remain unverified.

## Add, retire, migrate, or recover a tuner

- **Add a tuner.** Add a `run` or `serve` child with a unique device ID, expand `lastPort` if necessary, and publish the new TCP port where required. Restart the supervisor to apply the config. Check the assigned URL before registering it.
- **Pause or retire a tuner.** Set `"disabled": true` or remove the child, then restart the supervisor. Its port stays reserved for that identity. Reintroducing the same device ID restores its port. Clean up the retired DVR in Plex when you no longer need it.
- **Rename a child.** Keep its previous device ID in the child's `IPTV_TUNERR_DEVICE_ID` override with the exact spelling. The default identity is the child name.
- **Move existing DVRs.** Record each current device ID, URI, and guide mapping before switching. The allocator uses the first available port in its state file. Verify the resulting URLs before enabling registration, then follow the [Plex cutover reference](../reference/plex-dvr-lifecycle-and-api.md) for devices whose endpoint changes.
- **Restore or roll back.** Stop the supervisor before backing up or restoring its SQLite state and config together. Keep a copy of the existing deployment. If the new setup fails, stop its registration owners, restore the previous config and database, and confirm the previous URLs before re-enabling registration. If a DVR was moved in Plex, restore or reconcile its endpoint and guide mapping there too.

## Troubleshooting

| Symptom | What to check |
|---|---|
| Port range exhausted | Removed identities still hold their ports. Increase `lastPort` and publish new ports as needed. The supervisor rolls back new reservations when an allocation fails. |
| Saved port outside configured range | Restore bounds covering every saved assignment, including retired tuners. Preserve the database until all Plex URLs have been reconciled. |
| Child fails with “address already in use” | Free the assigned port and check for an old supervisor or child. The allocator assigns from the database, so an unrelated listener can already own the port. |
| Wrong device or duplicate DVR | Compare Plex's saved URI and device ID to `/discover.json`. Check that only one owner registers that identity and that the state file survived the deployment. |
| Works on the Tunerr host but fails in Plex | Run the HTTP checks from Plex's network. Check the published port numbers, firewall, DNS resolution, and whether Plex is in a different network namespace. |
| Tuners respond but the guide is empty | Check `/guide.xml`, verify guide-number ranges, and finish channel mapping in Plex. See [guide setup and troubleshooting](connect-plex-to-iptv-tunerr.md). |
| Multiple children need Control Deck or HDHR discovery | Enable either feature explicitly per child and configure separate listener ports. The defaults are chosen to avoid conflicts on a shared host. |

## See also

- [Supervisor configuration reference](../reference/testing-and-supervisor-config.md#persistent-ports-for-multiple-tuners-on-one-ip)
- [Plex operations patterns](plex-ops-patterns.md)
- [GitHub discussion #45](https://github.com/snapetech-org/iptvtunerr/discussions/45)
