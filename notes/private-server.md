# Local Private Server

The Go server module is `github.com/kallsyms/d1-server`.

This note is the current server reference. Old Stage20 synthetic-bootstrap
iteration notes were removed from the live reference set; use the capture and
replay notes for current protocol direction.

## Development Run

Default unprivileged run:

```sh
go run ./cmd/d1-server
```

Default listeners:

- HTTP: `127.0.0.1:8080`
- HTTPS: `127.0.0.1:8443`
- STUN/UDP: `127.0.0.1:3478`, `127.0.0.1:3074`

For RPCS3 or PS3 capture paths that redirect real game HTTPS to local port
443, use privileged ports:

```sh
sudo go run ./cmd/d1-server \
  -http 127.0.0.1:80 \
  -https 127.0.0.1:443 \
  -cert .d1/certs/d1-local.crt \
  -key .d1/certs/d1-local.key
```

Do not bind UDP `3658` in the server. RPCS3 needs that port for its P2P socket
and can pause with `SYS_NET_EADDRINUSE` if the local server owns it first.

## Split Loopback NAT Layout

For local RPCS3 NAT/STUN testing, keep fake STUN separate from the game socket:

```sh
sudo ifconfig lo0 alias 127.0.0.2 255.255.255.255
python3 tools/rpcs3ctl.py network --bind-address 0.0.0.0 --swap-list 'dev-stun.demonware.net=127.0.0.2&&*.deadorbit.net=127.0.0.1&&*.demonware.net=127.0.0.1&&*.bungie.net=127.0.0.1&&*.d.net=127.0.0.1&&*.gravityshavings.net=127.0.0.1'
sudo go run ./cmd/d1-server \
  -http 127.0.0.1:80 \
  -https 127.0.0.1:443 \
  -cert .d1/certs/d1-local.crt \
  -key .d1/certs/d1-local.key \
  -stun 127.0.0.2:3478,127.0.0.2:3074 \
  -lobby-tcp 127.0.0.1:3074
```

Do not leave RPCS3's global `Net: Bind address` forced to `127.0.0.1`; that
can break RPCN login. Use `0.0.0.0` unless deliberately testing bind behavior.

## Implemented Surfaces

The server currently handles or stubs:

- Bungie SignOn binary response
- Demonware bdAuth JSON response, with client-side auth validation patched in
  current local workflows
- STUN binding requests
- Demonware NAT type discovery packets
- Demonware NAT traversal keepalive logging/swallowing
- Demonware lobby TCP 210 header/client-auth/auth-done handshake
- BAP clear preface/login/session setup enough to support capture replay
- BAP capture replay/minimization modes
- `motd`, `version`, `manifest`, `content`, `ticket_drop`, and unknown HTTP
  path discovery stubs

Unexpected HTTP requests are logged with host, path, query, content type, and a
small body hex dump. Treat those logs and the real PS3 capture as the next-route
source of truth.

## Current Direction

The current goal is no longer blind synthetic Stage20 payload guessing. The
updated 1.24/Taken King client reaches character selection when driven by the
real PS3 capture/replay path.

Current reference inputs:

- PS3 replay baseline: `captures/ps3/traffic/20260529-003132`
- decrypted BAP JSONL: `captures/ps3/traffic/20260529-003132/decrypted/decrypted_bap_with_20260527_login.jsonl`
- built-in replay alias: `-bap-replay-capture titan-light8`
- captured content manifest: `captures/ps3/content/cdn-manifest-51273.pb`
- replay milestone: `progress_logs/bap-replay-character-select-20260528.md`
- packet map/current RE: `notes/bap-packet-map.md`
- schema bitstream: `notes/bap-schema-bitstream.md`

`titan-light8` replays the May 29 hardware capture where the Titan is level 2,
light level 8, and the first-run cinematics are already marked played. The
checked-in replay uses the known-good May 27 clear BAP preface/login records
plus May 29 encrypted character/inventory traffic, because the raw May 29
`0x1a` session-login response was encrypted under that capture's SignOn token
pair. It is preferred for current RPCS3 runs because selecting the character
should move straight into the post-selection/orbit flow instead of replaying the
two cinematics from the older May 27 baseline.

Next server work should replace replayed BAP rows with generated rows one
family at a time, using the capture as ground truth. The first code layer for
that is now `internal/bap/resource.go` for `0x7b` parent/child resources and
`internal/bap/schema_bits.go` for the dense schema bitstreams inside child
bodies; capture replay reserializes parsed `0x7b` frames through those models
instead of writing the raw JSONL payload bytes directly.

May 29 capture differentials added typed understanding for generated request
tokens `0x0193`, `0x01f8`, and `0x01f9`. The server can now parse/log
equip-item requests as `u16 token + u64 runtime item instance key + u8 tail`,
select-character requests as `u16 token + u64 runtime character row key + u8
tail`, and change-character requests as the captured `01 f9 00` teardown form.
Response generation for the affected `0x7b` rows should remain capture-backed
until the `0xeb4b8439`, `0x30d274d2`, and related schema bodies are decoded
further.

Other May 29 generated mutation tokens are cataloged but intentionally left
opaque for generation: `0x0192`, `0x0195`, `0x02bd`, `0x02be`, `0x0385`, and
`0x0388`. They are useful for logging and capture-diff provenance, but their
payloads are not yet stable enough for a stateful server implementation.
