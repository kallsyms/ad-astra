# Service metrics — September 14, 2026

Implemented process-local Prometheus registries for the current v2 game server
and independent Ad Astra account service. Defaults are dedicated loopback
listeners on 9091 and 9092, with `-metrics` overrides/disable. Public game/API/auth
handlers do not mount the operator endpoint. No raw identity, request URL,
credential, or client-address labels.

Instrumentation covers HTTP request/status/latency/in-flight/response bytes;
password, signed RPCN, BAP, bearer, OAuth and introspection validation;
outbound HTTP dependencies; HTTP/BAP connection counts/lifetime/termination;
BAP and STUN/world UDP traffic and errors; DB pool stats; Go runtime and process
CPU, RSS, virtual memory, and file descriptors. Inactive introspection records a
rejection even with HTTP 200. HTTP response wrapping preserves optional writer
interfaces using httpsnoop. Network/client timeouts and redirect policy are
preserved.

Activity gauges deduplicate account identities and shared instance pointers,
without querying the database during scrapes. Main-only sessions count as
connected; successfully joined activity streams count as active (including
loading). Separate destination and activity breakdowns are emitted, including
zeros. Parallel bubble sockets are not separate players or worlds. Retired
worlds are excluded. Legacy solo replay lacks shared instance objects and uses
account/destination grouping; global deduplication across processes is not
implemented. Tower creation/retirement/promotion and mission instance lifecycle/
committed completion receipts have event counters. Definitions and limits are
in `notes/metrics.md`.

Added context-triggered BAP socket closure so a cancelled server can release an
idle read/handshake. The app cancels its listener context on service failure as
well as external shutdown. This makes transport teardown and its gauges converge
rather than leaving idle accepted connections behind.

Validation:

- `go test ./...` passed.
- `go test -race` passed for observability, accountservice, destinyapi, bap,
  app, http, and stun. Full BAP race suite took approximately 131 seconds.
- New tests cover fixed route cardinality/no secret labels, status and response
  preservation, in-flight cleanup on panic, optional HTTP writer interfaces,
  socket byte/connection accounting, upstream HTTP/transport failures, listener
  bind failure, and inactive introspection despite HTTP 200.
- Registry tests cover shared Tower host/guest and parallel stream deduplication,
  guest departure preserving the host, retirement clearing gauges, mission bubble
  streams sharing one instance, concurrent scrapes/teardown, and rejected or
  cancelled BAP connections. No emulator or live RPCN/Bungie account was needed.
- `tools/metrics_smoke.py` ran both compiled binaries on isolated loopback ports
  with fresh SQLite stores, exercised real HTTP/BAP/STUN traffic, and scraped the
  metrics. The final run reported game RSS 35,684,352 bytes and auth RSS
  25,362,432 bytes, nonzero heap and SQL pools, one STUN request/reply, one closed
  malformed BAP connection, anonymous API traffic, and rejected OAuth exchange.
  All subprocesses stopped in the script's cleanup path.
- Prometheus promtool 3.5.0 on a3950x validated the example scrape config, all
  three alerts, and all 25 Grafana target expressions (substituting 5m for the
  Grafana rate interval). Validation containers used `--rm`; no monitoring
  service was deployed. Dashboard rendering itself was not tested in Grafana.
- Python syntax compilation and `git diff --check` passed.

Operator artifacts: `deploy/monitoring/prometheus.yml`, `alerts.yml`,
`grafana.json`. The optional node_exporter target is for whole-host monitoring;
embedded collectors measure each server process. The old replay binary under
`cmd/d1-server` is deliberately outside this current-service instrumentation.
