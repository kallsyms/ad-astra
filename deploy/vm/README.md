# Single-VM deployment

The deployment lives at `/opt/ad-astra` on `ad-astra.ghost.enterprises`.
Docker Engine and Compose come from Docker's official Ubuntu repository.
Services restart after a host reboot. The Compose stack contains accounts,
sandbox, PostgreSQL 17, Caddy, Prometheus and node_exporter. Live is retained
as an opt-in Compose profile but is disabled during alpha. Application
containers are non-root with read-only filesystems and bounded memory/logs.
Dependencies are pinned by digest; application images use full commit tags.

## Addresses and prerequisites

| Service | Public origin / listener |
| --- | --- |
| Accounts | `https://ad-astra.ghost.enterprises` |
| Sandbox API | `https://sandbox.ad-astra.ghost.enterprises` |
| Sandbox game | `149.28.208.10`, TCP 8443 / 10000 / 30001 |
| STUN | `149.28.208.10`, UDP 3074 / 3478; alternate replies from `140.82.49.139` |

Both web names point at the same public IP. Accounts/OAuth use one shared
hostname across environments; the sandbox API has its own hostname. Caddy
obtains and renews browser TLS certificates. Game SignOn separately uses the
existing local-CA leaf certificate expected by the patched client. The CA
private key is **not** installed here.

Set Bungie application **54896**, type Public, to this exact callback:
`https://ad-astra.ghost.enterprises/oauth/bungie/callback`.
The Bungie API key is in the private auth environment file.

The firewall permits SSH; HTTP/HTTPS (TCP 80/443 and UDP 443); game TCP
8443/10000/30001; and STUN UDP 3074/3478. PostgreSQL, app HTTP listeners,
metrics and the Caddy administration API bind only to loopback. Host networking
keeps advertised game addresses correct and avoids Docker port publishing
bypassing the host firewall. The HTTP catchall handles redirected game hosts;
API paths there are rejected so browser API credentials use HTTPS.

`config/deployment.env` selects the public IP, optional alternate-source IP,
and enabled Compose profiles; see `deployment.env.example`. Sandbox owns the
STUN listener. Live has no STUN listener, so enabling it later does not collide
with the alternate-source reply ports.

As of 2026-09-15, sandbox uses the VM's primary public address, `149.28.208.10`.
Live is stopped, excluded from default Compose startup/deployment checks and
Prometheus targets, and removed from the active account-service consumers list.
Its database and private environment configuration are retained. Deploying a new
image does not enable live.

The second public IPv4, `140.82.49.139/32`
(`stun-alt.ad-astra.ghost.enterprises`), is provider-assigned and persisted
by Vultr cloud-init in `/etc/netplan/50-cloud-init.yaml` on `enp1s0`. Netplan
uses systemd-networkd: the secondary address is static, `dhcp4: true` retains
the primary address/default route, and interface matching is by MAC. No second
default gateway is needed. Inspect with `netplan get`, validate with
`netplan generate`, and check `ip -4 addr` / `ip -4 route`. Preserve this address
in Netplan/provider metadata; an `ip addr add` alone would not survive reboot.

Set `STUN_ALTERNATE_IP=140.82.49.139` in `config/deployment.env`. Sandbox binds
alternate-source reply sockets on demand; keep that IP's UDP 3074/3478 free.
A controlled reboot verified both addresses, service restart, and alternate
STUN response sources on both ports. Local endpoint-dependent NAT may filter
alternate responses, which is precisely what the probe detects; it does not
mean the VM lacks the address. Public login verification is recorded in
`progress_logs/2026-09-15-public-sandbox-login.md`.

To enable live later, also configure `LIVE_IP`, live DNS
and Caddy routes, restore the live account-service consumer with its original
secret, add its Prometheus target, and set `COMPOSE_PROFILES=live`. The health
script already includes live when that profile is enabled. Keep both game
processes' TCP bind addresses distinct and leave alternate-source UDP ports free.

For the already-patched RPCS3 client, use the standard control tool's network
preset with `--d1-server-ip 149.28.208.10 --d1-stun-ip 149.28.208.10`.
Restart RPCS3 after changing it. Public RPCN (`np.rpcs3.net`) is trusted using
upstream's pinned ticket-signing public key; unsigned/local research tickets
are rejected. No insecure-auth mode or seeded demo accounts are enabled.

## Private configuration and content

`secrets/` holds distinct PostgreSQL role passwords, the account encryption
key, environment OAuth client secrets, Bungie API key, and game TLS leaf key.
Its parent is root-only. Only individually required files are mounted into
services. The auth encryption key must be restored with its database.

Each environment has a separate database and database role. Accounts is a third
database; provider links and OAuth state are not shared by opening a game DB.
Live has no sandbox flag. Sandbox has authenticated, account-scoped mutations.

Generate the runtime fixtures on a trusted checkout:

```sh
python3 tools/build_runtime_fixtures.py .d1/runtime-deploy
rsync -az .d1/runtime-deploy/ root@ad-astra.ghost.enterprises:/opt/ad-astra/runtime/
```

The bundle is private and mounted read-only at `/app/captures`. It contains
capture-derived protocol rows and the content manifest, not full game files,
raw pcaps, decryption keys, or the repository. Refresh it when runtime fixture
sources change. It still contains historical payload state and must never be
served as a web directory. Long-running decrypted BAP traces are disabled;
Docker retains bounded service logs.

## Deploying images

Every push to `main` deploys automatically after formatting, static analysis,
SQLite/PostgreSQL tests, both architecture smoke tests, and both image
publications succeed. The CI `deploy` job calls the reusable **Deploy VM**
workflow with that exact commit SHA. Pull requests never deploy. Deployments
are serialized; an automatic run whose commit is no longer the head of main
is skipped, preventing out-of-order builds from rolling the VM backward.

For an intentional redeploy or rollback, manually dispatch **Deploy VM** from
main with the full commit SHA of a successful image publication:

```sh
gh workflow run deploy.yml --ref main -f commit=FULL_40_CHARACTER_COMMIT_SHA
```

It uses `GITHUB_TOKEN` with **packages: read**. The VM's restricted SSH key can
only invoke `bin/deploy-from-ci`; it does not provide a shell or forwarding.
The host key is pinned in `VM_KNOWN_HOSTS`; the private SSH key is the repository
secret `VM_DEPLOY_KEY`. No GitHub PAT, repository deploy key, or persistent
registry credential is installed on the VM. The temporary Docker login under
`/run` is deleted immediately after both images are pulled.

The forced command serializes deployments, validates the SHA, pulls both images
before changing the running selection, backs up existing state, then runs
Compose and HTTP/metrics checks. Startup checks retry until listeners are ready.
On failure it restores the previous image selection if one exists. It does not
undo database migrations; a schema-incompatible downgrade needs a deliberate
backup restore. Manual dispatch can intentionally select an older published
commit; the superseded-build check applies only to automatic push deployments.

The workflow changes application images only. Apply reviewed Compose/config/
helper changes via the administrative SSH connection. Keep scripts root-owned;
install `deploy-from-ci.py` as executable `bin/deploy-from-ci`, `backup.sh` as
`bin/backup`, and `check.sh` as `bin/check`.

Common operations:

```sh
ssh root@ad-astra.ghost.enterprises
cd /opt/ad-astra
docker compose --env-file config/deployment.env --env-file images.env ps
/opt/ad-astra/bin/check
docker compose --env-file config/deployment.env --env-file images.env logs --tail 100 sandbox
```

## Backups and monitoring

`ad-astra-backup.timer` runs daily around 04:20 UTC. `bin/backup` creates a
compressed `pg_dumpall` and private configuration archive in `backups/`, retaining
14 days. The initial dumps passed gzip integrity checks. Backups are currently
**on the same VM**; offsite replication and a full restore drill remain future
operations work. Copy them only to trusted private storage. Caddy's persistent
certificate volumes survive container replacement; it can reissue browser
certificates if needed.

Prometheus stores up to seven days / 256 MB and scrapes accounts, sandbox,
and host metrics. Rules cover service failure, HTTP errors, BAP queue
backlog, host memory and disk. Rules are evaluated locally; no notification
receiver is configured. Metrics are not publicly exposed. Tunnel the UI:

```sh
ssh -L 9090:127.0.0.1:9090 root@ad-astra.ghost.enterprises
```

Open `http://127.0.0.1:9090` locally. The reusable Grafana dashboard remains in
`deploy/monitoring/grafana.json`; Grafana is not installed on this small VM.
