# Service metrics

The current binaries `v2/cmd/d1-v2-server` and `v2/cmd/ad-astra-auth` expose
Prometheus metrics on dedicated operator listeners:

| Binary | Default scrape URL |
| --- | --- |
| d1-v2-server | `http://127.0.0.1:9091/metrics` |
| ad-astra-auth | `http://127.0.0.1:9092/metrics` |

Both accept `-metrics IP:PORT`; `-metrics ''` disables exposition. Give each
process on a host a different port (e.g. sandbox `127.0.0.1:9093`). Listener bind
failure fails startup. Scrape errors are not hidden. Shutdown closes the metrics
listener before the DB. There is no public `/metrics` API route and no bearer
requirement on the operator listener; keep it on loopback or a private monitoring
network, outside the public reverse proxy.

Each process owns an independent registry with a `service="d1"` or `"auth"`
label, including runtime metrics. Add `environment` at scrape time; labels never
contain account/character/session IDs, IPs, tokens, usernames, request queries,
raw URLs, SQL, or user-supplied error strings. Route templates are allowlisted,
with `*` in identity positions and `unmatched` for unrecognized routes. D1 route
aliases share series. HTTP methods are bounded, too.

## Exported signals

| Metric | Meaning |
| --- | --- |
| `ad_astra_http_requests_total{surface,route,method,status}` | Completed requests on `api`, `sandbox`, `game`, or `auth`. Use `rate()` for RPS. |
| `ad_astra_http_request_duration_seconds` | Histogram of complete handler latency by surface/route/method. Panics count as 500 and are rethrown to the HTTP server. |
| `ad_astra_http_requests_in_flight{surface}` | Executing handlers, not idle keep-alive connections. |
| `ad_astra_http_response_bytes_total{surface}` | Response body bytes written. |
| `ad_astra_auth_attempts_total{mechanism,result}` | Password/RPCN verification, BAP credential validation, API bearer authentication, OAuth exchange, and introspection outcomes. Inactive introspection is rejected even when HTTP is 200. `bypassed` identifies insecure BAP login. |
| `ad_astra_connections_total`, `ad_astra_connections_active` | Accepted/open BAP main/activity and HTTP/HTTPS/auth HTTP connections; includes unverified handshakes. |
| `ad_astra_connection_duration_seconds`, `ad_astra_disconnects_total` | Closed connection lifetime and bounded termination reason. |
| `ad_astra_players_connected` | Distinct accounts with a live registered **main** BAP session, including menus/orbit. |
| `ad_astra_players_active` | Distinct accounts with a successful selected-account join on a live **activity** stream. This means admitted to an activity, including loading; it is not an idle/AFK or rendered-frame detector. |
| `ad_astra_destination_players{destination}` | Admitted accounts per destination. Tower, Reef, Cosmodrome, Moon, Venus, Mars, Dreadnaught, and unknown. Zero emitted when unused. |
| `ad_astra_world_instances{destination}` | Unique live admitted instance objects, not sockets or individual bubbles. Shared Tower and story/patrol streams are deduplicated by instance. Legacy solo replay worlds without instance objects are grouped by account/destination. Retired instances excluded. |
| `ad_astra_activity_players`, `ad_astra_activity_world_instances` | The same admitted population grouped by bounded activity name: Tower, Reef, Guardian Rises, Restoration, Dark Within, Devils' Lair, Cosmodrome Patrol, and legacy destination replay categories. |
| `ad_astra_matchmaking_searches`, `ad_astra_matchmaking_groups` | Unexpired strike searches and FIFO reservation groups. These are not joined-player/fireteam counts; cross-account offers remain experimental. |
| `ad_astra_world_events_total{activity,event}` | Explicit shared Tower/story/patrol creation and retirement, Tower host promotion, and first committed mission reward receipt (`completed`). Not all legacy replay worlds implement lifecycle events. |
| `ad_astra_bap_outbound_batches_queued{role}` | Sum of queued batches on live account-bound streams; not message/byte count. |
| `ad_astra_transport_bytes_total{transport,direction}` | BAP wire bytes, including handshake/framing; STUN and world UDP datagram bytes. |
| `ad_astra_protocol_messages_total{transport,direction}` | Decoded BAP messages after session creation; UDP datagrams. Early pre-auth BAP preface is included in bytes but not decoded message counts. |
| `ad_astra_protocol_errors_total{transport,operation}` | BAP read/handle/write and UDP handler/write errors. Errors at different layers may be counted separately. |
| `ad_astra_upstream_requests_total{upstream,status}` | Outgoing account-service calls (`accounts`), or auth provider/game calls (`providers_and_game`); HTTP status or `error` for transport failure. |
| `ad_astra_upstream_request_duration_seconds{upstream}` | Outgoing HTTP time to response headers, excluding body consumption. |
| `go_*` | Go heap/live allocation, GC, goroutines, threads, build info. |
| `process_*` | Process RSS, virtual memory, CPU seconds, start time, and file descriptors where supported. macOS process memory requires CGO in the Prometheus collector; Go heap metrics remain available without it. |
| `go_sql_*` | database/sql pool open/in-use/idle/max connections, waits, wait duration, and lifetime/idle closures, for either SQLite or PostgreSQL. |

Gauges are snapshots of process-local live sessions, not persisted activity rows;
a restart cannot resurrect old players. Scrapes take brief locks without database
queries. Accounts are deduplicated across parallel streams on one process.
During destination travel an account may temporarily appear in two destination
series; `players_active` still counts it once. Summing replicas assumes each
account/world is hosted on one process; global cross-process deduplication is not
implemented. Gameplay is P2P: peer-to-peer traffic never reaching this server is
not observable here. Counters reset on restart. Labeled event counters appear
only after their first event.

These instruments cover the current v2 game and independent account service;
the older `cmd/d1-server` replay/research binary is unchanged.

## Scraping and queries

Example scrape and alert configuration: `deploy/monitoring/prometheus.yml` and
`deploy/monitoring/alerts.yml`. Edit targets/environment labels for your deployment.
Run `prometheus --config.file=deploy/monitoring/prometheus.yml`. For whole-machine
RAM, CPU, disk and network (including other processes), install Linux
`node_exporter` and enable the commented target. Service collectors deliberately
measure their own processes, not the entire host. An importable Grafana dashboard
is in `deploy/monitoring/grafana.json`; select your Prometheus data source on import.

```promql
# API RPS by endpoint/environment (including sandbox)
sum by (environment, route, method) (
  rate(ad_astra_http_requests_total{surface=~"api|sandbox"}[5m])
)

# API p95 seconds
histogram_quantile(0.95, sum by (environment, route, le) (
  rate(ad_astra_http_request_duration_seconds_bucket{surface="api"}[5m])
))

# Players and worlds by destination
sum by (environment, destination) (ad_astra_destination_players)
sum by (environment, destination) (ad_astra_world_instances)

# Authentication rejections per second
sum by (environment, mechanism) (
  rate(ad_astra_auth_attempts_total{result="rejected"}[5m])
)

# Resident memory by process, and average CPU cores used
process_resident_memory_bytes
rate(process_cpu_seconds_total[5m])
```

Instrumentation uses the standard [Prometheus Go collectors](https://pkg.go.dev/github.com/prometheus/client_golang/prometheus/collectors)
and follows [bounded-label instrumentation guidance](https://prometheus.io/docs/practices/instrumentation/).
