# 2026-09-15 — Public sandbox on the single-IP VM

User requested sandbox only for now, retaining one shared account hostname.
The user added `sandbox.ad-astra.ghost.enterprises` pointing to `149.28.208.10`.

Applied reviewed deployment files to `/opt/ad-astra` under the deployment lock,
after the existing backup helper saved all databases and private configuration.
Sandbox now owns public TCP 8443/10000/30001 and UDP 3074/3478. Live is stopped
and gated behind the opt-in `live` Compose profile. Its database, environment
file and prior consumer registration in the private backup are preserved.
The active accounts consumer file contains sandbox only; its existing secret,
API origin and callback remain unchanged. Accounts/OAuth remain at
`https://ad-astra.ghost.enterprises`, with the game API at
`https://sandbox.ad-astra.ghost.enterprises`.

Caddy's live routes were removed, the redirected game HTTP catchall now targets
sandbox, and Caddy obtained a valid Let's Encrypt certificate for sandbox.
Prometheus scrapes accounts/sandbox/host, excluding disabled live. Deployment
checks follow the enabled profiles. The image deployment helper itself is
unchanged; it reads the installed Compose/environment configuration.

Validation:

- Shell syntax, Compose configuration and Caddy configuration pass.
- Accounts home and OAuth discovery return 200 over valid public TLS.
- Sandbox Destiny player search returns 200; unauthenticated
  `/Sandbox/characters` returns 401.
- Sandbox HTTP API requests redirect to HTTPS (301); API requests on the
  redirected game HTTP catchall are rejected (403).
- Content manifest responses match through sandbox HTTPS and redirected game
  HTTP with the original game Host header.
- Public game TCP ports accept connections; listener inspection confirms the
  same sandbox process owns those ports and both STUN UDP listeners.
- External RFC STUN bindings and retail SignOn primary probes receive correct
  responses on both UDP 3074 and 3478.
- Accounts, sandbox and node Prometheus targets all report up.
- Re-running the default Compose `up -d --wait` used by CI succeeds, all
  deployment checks pass, and live remains exited.

No emulator login or in-world remote play was tested in this deployment pass.
The sole public IP cannot supply the retail SignOn alternate-source-IP probe;
`STUN_ALTERNATE_IP` remains empty pending a second provider-assigned address.
This limitation is separate from whether live is enabled. No external STUN
service was substituted and no unassigned address was configured.

Updated operations guidance in `deploy/vm/README.md` describes the active layout
and the additional configuration needed to enable live later.
