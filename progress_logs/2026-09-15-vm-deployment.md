# Initial public VM deployment — 2026-09-15

Provisioned `root@ad-astra.ghost.enterprises`, Ubuntu 26.04 AMD64, primary
IPv4 `149.28.208.10`, approximately 950 MiB RAM / 23 GiB root disk. Installed
Docker Engine 29.8.1 and Compose 5.5.1 from Docker's official repository.
Deployment files live at `/opt/ad-astra`; no full Git checkout or CA signing key
was copied to the host.

Deployed private GHCR images for commit
`995547410e0e49ff4cef40b0170d5bbb4e51f38f`, including the verified Tower liveness
fix. GitHub Actions run `35050318626` succeeded on its second attempt. The first
attempt pulled/started everything, but tested HTTP before the app listeners
opened; the readiness helper now retries connection-refused startup responses.

The workflow uses a packages-read Actions token and a forced-command SSH key.
The temporary Docker credential is removed after pulls; the VM stores no PAT
or GitHub repository credential. Administrative SSH host key was obtained over
the pre-existing trusted connection and pinned for Actions.

Services: accounts, live, sandbox, PostgreSQL, Caddy, Prometheus, node_exporter.
Three distinct database roles/databases and independent OAuth environment
consumers were generated. Secrets remain in ignored local/private remote state.
Secure RPCN verification uses the official public key from upstream revision
`6ada8fe0b5cc5f70c8b7d6a120f8304a0b86c256`; no insecure login or demo seed.
The existing SignOn leaf certificate is installed, not its CA private key.

Runtime bundle: 14 files, 31,512,323 bytes after retaining the direction field
needed by the Mars resource loader. Only referenced JSONL runtime fields and
the content manifest are copied, with hashes in the private `fixtures.json`.
Compiled BAP tests were run in an isolated temporary tree containing only this
bundle: all `TestLoad*` tests passed. The tree was removed afterward. This
checks the actual loaders without falling back to captures in the checkout.

Verified:

- Public account HTTPS with a valid Let's Encrypt certificate and OAuth discovery.
- Registration, secure/HttpOnly cookie, CSRF, logout and password login.
- Account/session persistence through an auth-container restart.
- Live OAuth token introspection succeeds only for live, not sandbox.
- Anonymous API mutations rejected; sandbox route absent in live and gated in
  sandbox. First test used a nonexistent route; corrected it to `/Sandbox/items`.
- Temporary test accounts, their tokens and matching sessions were cleaned up.
- Primary RFC STUN and Destiny four-byte probes on both public UDP ports.
- Verified game TLS with the known local CA; missing-ticket SignOn returns 401
  and cleartext SignOn returns 403. No TLS verification was disabled.
- Metrics from auth/live/sandbox/node are healthy. Prometheus config plus five
  rules and Caddy configuration validate. Metrics and DB stay on loopback.
- Daily root-only backups enabled, compressed SQL dumps pass integrity checks.
- Bounded logs, memory limits, persistent volumes and restart policies configured.

An attempted fresh RPCN ticket through the strict helper stopped before sending
credentials because official RPCN presented a self-signed TLS certificate and
no independently pinned TLS certificate was available. This did not change the
deployed ticket-signature verification. No positive live game login or Bungie
consent/import is claimed by this deployment check.

External prerequisites still pending at this checkpoint: DNS records for
`live.ad-astra.ghost.enterprises` and `sandbox.ad-astra.ghost.enterprises`, a
second assigned/routable IPv4 for the alternate-source STUN reply (also the
sandbox game address), and confirmation that Bungie app 54896 has the exact
`https://ad-astra.ghost.enterprises/oauth/bungie/callback` redirect configured.
Sandbox game binds loopback pending that address. Current operator procedure
and limitations are in `deploy/vm/README.md`.
