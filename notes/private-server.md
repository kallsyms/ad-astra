# Local Private Server

The Go server module is `github.com/kallsyms/d1-server`.

Run the development server:

```sh
go run ./cmd/d1-server
```

By default it listens on:

- HTTP: `127.0.0.1:8080`
- HTTPS: `127.0.0.1:8443`
- STUN/UDP: `127.0.0.1:3478`, `127.0.0.1:3074`

Do not bind UDP `3658` in the server. RPCS3 needs that port for its P2P socket and will pause with `SYS_NET_EADDRINUSE` if the local server owns it first.

For RPCS3 traffic redirected to port 443, run the HTTPS listener on `127.0.0.1:443`:

```sh
sudo go run ./cmd/d1-server -http 127.0.0.1:80 -https 127.0.0.1:443
```

macOS may require elevated privileges for ports below 1024. The built-in certificate is self-signed and useful for local server testing, but Destiny's SignOn path appears to use custom certificate trust. Expect the game to fail TLS until the client trust check is patched or a certificate chain accepted by the client is served.

## Loopback NAT Split

Destiny talks to `dev-stun.demonware.net` on UDP `3074`, which is also the port the game wants for its local P2P socket. Binding the fake STUN/NAT service to `127.0.0.1:3074` before RPCS3 starts makes the game fail with `SYS_NET_EADDRINUSE`.

A better local layout is to put fake STUN on a second loopback address and force RPCS3's game socket onto the primary loopback address:

```sh
sudo ifconfig lo0 alias 127.0.0.2 255.255.255.255
python3 tools/rpcs3ctl.py network --bind-address 0.0.0.0 --swap-list 'dev-stun.demonware.net=127.0.0.2&&*.deadorbit.net=127.0.0.1&&*.demonware.net=127.0.0.1&&*.bungie.net=127.0.0.1&&*.d.net=127.0.0.1&&*.gravityshavings.net=127.0.0.1'
sudo go run ./cmd/d1-server -http 127.0.0.1:80 -https 127.0.0.1:443 -stun 127.0.0.2:3478,127.0.0.2:3074
```

This does remove the UDP `3074` collision: RPCS3 binds `127.0.0.1:3074`, while the server binds `127.0.0.2:3074`. The next observed blocker was that the game then tried to bind `127.0.0.1:1001`, and macOS rejected that for non-root RPCS3 with `SYS_NET_EACCES`. Lowering `net.inet.ip.portrange.lowfirst` to `1000` did not change that privilege check. `PSN status: Simulated` avoided the RPCN path but froze later because Destiny calls PSN friend-list APIs and RPCS3 requires RPCN for those online features. Keep `PSN status: RPCN` and use `tools/patch_eboot.py` to create a patched decrypted ELF that moves the low client binds to local UDP `10001` and `10002`.

Do not leave RPCS3's global `Net: Bind address` set to `127.0.0.1`. A runtime
trial on 2026-05-10 showed that this also binds RPCN's outbound connection to
loopback, causing RPCN login failure and the in-game `buffalo` error before
SignOn. With the low-port EBOOT patches in place, keep `Bind address: 0.0.0.0`;
the game socket can still use the split-loopback fake STUN server and RPCN can
reach the real RPCN service.

## Routing

The server accepts every Host header on the same listeners. This matches the RPCS3 DNS rewrite model where multiple game domains can be mapped to `127.0.0.1`.

Implemented routes:

- `*/SignOn` and `signon.*` hosts return a Bungie binary SignOn success payload.
- Demonware `*/auth/*` returns a structurally valid bdAuth JSON response with deterministic fake tickets.
- STUN binding requests receive a minimal RFC 5389 XOR-MAPPED-ADDRESS response.
- Demonware NAT type discovery packets receive a local `bdNATTypeDiscoveryPacketReply`-style response. Test `0x03` replies are sent from an ephemeral UDP source port because the client expects the second NAT test response from the same IP but not the primary port.
- Demonware NAT traversal keepalives that start with `0e 02 00` are logged and swallowed with no response. They are background NAT traversal traffic, not the current character-list blocker.
- Demonware lobby TCP currently handles the 210 header/client-auth/auth-done handshake and keeps idle connections open for a long timeout. It does not yet implement higher-level BAP/account/character service frames.
- Demonware lobby 210 record helpers now exist in `internal/demonware/record.go`.
  Server-to-client records use the post-auth server HMAC/AES keys, AES-CBC with
  the 16-byte IV in the record header, and an 8-byte truncated HMAC-SHA1 over
  the frame excluding the HMAC trailer. Client-to-server records are decoded and
  logged by `internal/lobby/server.go` once the lobby auth handshake derives
  matching keys. The logger extracts the inner message type and, for normal task
  payloads, the raw service id plus typed task id.
- `motd`, `version`, `manifest`, `content`, `ticket_drop`, and unknown paths return non-404 discovery stubs and log the request.

Every unexpected request is logged with host, path, query, content type, and a small body hex dump. Keep those logs as the source of truth for the next route to implement.

## Current Runtime Command

The current local run command uses privileged HTTP/HTTPS ports plus the split-loopback NAT layout:

```sh
sudo go run ./cmd/d1-server \
  -http 127.0.0.1:80 \
  -https 127.0.0.1:443 \
  -cert .d1/certs/d1-local.crt \
  -key .d1/certs/d1-local.key \
  -stun 127.0.0.2:3478,127.0.0.2:3074 \
  -lobby-tcp 127.0.0.1:3074
```

As of the latest clean run, this server gets the client through SignOn,
Demonware bdAuth, lobby auth, `/m`, stage 17 package registration, and stage 18
BAP sign-in. The first uncleared clean blocker is now stage 19
`bootflow:investment_signin`: the investment table at `DAT_018da7cc+4` can be
created/prepared by BAP `0x7b` pushes, but the row remains status `2` with no
handle at entry `+0x10`, so the stage times out through cleanup `0xa1` instead
of advancing.

Do not answer encrypted BAP id `0x0a` with a guessed status-style `0x0b`
response. That earlier probe was not generated-payload compatible and the
client disconnected immediately. The newer static mapping is more specific:
the live stage-19 `0x1f7` request is sent through local table idx `1`, whose
response-id slot returns BAP id `0x0b` and whose queued completion path reaches
the field-2 promotion callback. Same-id `0x0a` replies land on the direct idx-0
field-1 route, which can copy identity state but cannot promote the investment
row by itself.

The server now has `-bap-0a-response` for controlled response trials, including
`id0b-hex:<payload>` for a hand-encoded generated `0x0b` completion payload.
The default remains `off` because `echo`, `zero16`, and the older
`token1f7-*` same-id probes all disconnect immediately or before the first
keepalive. Do not treat the existing `direct-bootstrap-valid` push mode as clean
progress on the baseline EBOOT; sent post-NAT, it disconnects before stage 19
and cleans up with param `0xa0`.

The generated `0x0b` completion path is still the most relevant static target.
The current built-in `id0b-token1f7-msg0-handle1-term` probe is structurally
parseable but still not a valid stage-19 answer. It encodes token `0x01f7`,
places qword `1` at the current `0x80801825` field-1 position, writes zero u32
fields 2 and 3, then writes zero trailing presence/extension bits. Runtime
diagnostics now prove this response parses, enqueues as a table-index-1 event,
and drains once from the primary response queue through `0x0041865c`; BAP/lobby
still close immediately afterward. The remaining blocker is downstream of the
primary queue, in simulation-event delivery or queued completion
parser/dispatcher rejection.

Two narrower diagnostics also failed: `id0b-echo` echoed the client's exact
`0x1f7` request payload under response id `0x0b`, and
`id0b-token1f7-request-id-term` copied only the three leading identity fields
from the live request before a clean zero optional/trailer byte. Both reached
the same clean bootflow point, sent BAP id `0x0b` context `3`, then BAP/lobby
closed immediately and the game displayed centipede. Do not keep rerunning
these modes as candidate fixes; map `0x80801941` and the idx-1 generated
completion object's post-drain dispatch path more precisely, then use
`id0b-hex:<payload>` for the next single hand-encoded payload if static
analysis identifies a better body.

One follow-up diagnostic, `id0b-token1f7-msg0-handle1-opt-scalars-term`, filled
the scalar-looking optional fields of nested `0x80801941`. It produced the same
runtime result: generated BAP id `0x0b` was sent, the client retired the
pending stage-19 request row, routed class/index `1` to secondary callback
`0x0007de30`, and still showed centipede. The secondary row optional words
`+0x18..+0x2c` remained zero, and the retired object still contained the
original 47-byte stage-19 request payload. This makes blind `0x80801941` body
guessing low value; the next target is the parser/decode result object passed
from `0x004181cc` to `0x00417740`.

A follow-up decoded-result marker showed that `r6` at the `0x00417740` call is
also request-derived, not the generated response body: it contains a pointer to
`RPCS3_7KCJ0UIUcU` and the trailing request nonce words. So the BAP id `0x0b`
payload is acting as a matcher/ack for the pending stage-19 request, while the
row that later fails is still built from the pending request object. The next
server-facing RE target is the class/index-1 validator/route logic that decides
`retire_route_ret = 0x0b`, not another guessed inner `0x80801941` body.

Static follow-up on class/index `1` found the relevant validator/route slots.
The runtime class object `0x0190ad84` has vslot `+0x10 -> 0x0051b908`, which
validates a decoded result object by reading `lhz(result+0)` as a field id,
looking it up with `0x00411048`, resolving a descriptor with `0x0041109c`, and
calling `0x0051cc98(descriptor, field_id, *(result+4))`. For the observed
decoded result object, the field id is `0x30` and `0x00411048(0x30)` returned
`0x80803485`.

The first validator-marker runtime was not a clean generated-`0x0b` run: the
server answered BAP `0x79` and `0x12e`, but the client never sent encrypted
`0x0a`, so no generated encrypted `0x0b` was queued. It ended at the in-game
`chicken` error, not the prior generated-`0x0b`/`centipede` baseline. Do not
use those marker values to reason about generated completion semantics until
the run log again shows encrypted `0x0a` context `3` followed by generated
encrypted id `0x0b`.

```sh
sudo go run ./cmd/d1-server \
  -http 127.0.0.1:80 \
  -https 127.0.0.1:443 \
  -cert .d1/certs/d1-local.crt \
  -key .d1/certs/d1-local.key \
  -stun 127.0.0.2:3478,127.0.0.2:3074 \
  -lobby-tcp 127.0.0.1:3074 \
  -bap-0a-trigger first-keepalive \
  -bap-0a-response id0b-hex:<payload>
```

This is a diagnostic parser/ordering check. The `hex:<payload>` value accepted
by `-bap-0a-response` is available for a single same-id hand-encoded payload,
and `id0b-hex:<payload>` is available for the queued generated-completion
payload after static analysis identifies a better candidate. Neither should be
used for broad guessing.

Runtime result for `token1f7-msg0-handle1-raw8-term`: invalid. In
`.d1/logs/server-delayed0a-raw8-bind0-20260510-160350.log`, RPCN connected,
the client cleared SignOn, Demonware auth, lobby auth, `/m`, BAP login,
`0x79`, `0x12e`, and sent BAP `0x0a`. The delayed response let the server send
the first `direct-7b-type4-snapshot` push, but the client closed BAP/lobby
immediately after the queued `0x0a` response and entered cleanup `0xa0`.

Runtime result for `token1f7-msg0-handle1-raw9-term`: invalid in the same way.
In `.d1/logs/server-delayed0a-raw9-bind0-20260510-160859.log`, the client again
closed BAP/lobby immediately after the queued `0x0a` response and entered
cleanup `0xa0`. Do not run more raw `0x01f7` message-body-position guesses.

`-bap-0a-delay` is diagnostic only. A 45s delay after the first keepalive lets
the client time out and close the Demonware lobby before the generated `0x0b`
is sent. A short 3s delay still sends generated id `0x0b` and then BAP/lobby
close immediately, so the observed failure is not simply "server responded too
quickly." Keep this flag out of normal runs unless deliberately attaching GDB
during the response window.

The current best server run is still:

```sh
sudo go run ./cmd/d1-server \
  -http 127.0.0.1:80 \
  -https 127.0.0.1:443 \
  -cert .d1/certs/d1-local.crt \
  -key .d1/certs/d1-local.key \
  -stun 127.0.0.2:3478,127.0.0.2:3074 \
  -lobby-tcp 127.0.0.1:3074 \
  -bap-0a-trigger first-keepalive \
  -bap-0a-response id0b-token1f7-msg0-handle1-term
```

That gets through the early HTTPS/Demonware/BAP setup and sends the current
diagnostic generated `0x0b`, but it still does not reach character list or
character creation on a clean baseline. Do not call the generated `0x0b`
semantically valid yet: the generated-completion and investment-promotion
markers still do not fire.

For the next live inspection, use a GDB command file instead of adding a new
EBOOT marker patch:

```sh
python3 tools/rpcs3_gdb_probe.py event-replay
gdb -q -x .d1/gdb/event-replay.gdb
```

The generated probe stops at `0x00419dcc` and prints the game-instance branch
globals, the event row, and manager queue counters. Run it after the server has
queued the generated `0x0b` response. If more attach time is needed, add a short
diagnostic `-bap-0a-delay`; keep in mind that 45s already exceeded a client
timeout, while 3s still reproduced the immediate close after `0x0b`.

Latest GDB caveat: attaching to RPCS3 does pause the emulated target until GDB
continues it. RPCS3's stub rejected hardware breakpoints during the 2026-05-10
probe, so `tools/rpcs3_gdb_probe.py` defaults to software `break`. In that
trial, software breakpoints at `0x00419dcc`, `0x00419dfc`, and `0x00419e20`
were accepted but did not fire before BAP/lobby closed after the generated
`0x0b` response. The next investigation should inspect the upstream
producer/decoder that should feed the event replay path, not add more optional
fields to the current `0x0b` body.

Static follow-up found a better first live probe for generated `0x0b`:

```sh
python3 tools/rpcs3_gdb_probe.py response-dispatch --continue-after-hit
gdb -q -x .d1/gdb/response-dispatch.gdb
```

This watches `0x008248b0 -> 0x00419d90 -> 0x004181cc` plus parser return,
queue insert, drain, and `0x004182c8` completion. Use it with a short
`-bap-0a-delay` so GDB is attached before the delayed generated response is
sent.

The first live use of this probe hit RPCS3's recurring `SIGTRAP` at
`0x000f7cf8` immediately after continue and produced no path data. The probe
generator now tells GDB to ignore/pass `SIGTRAP`; rerun the same probe before
changing the server payload again.

GDB remains too brittle on this RPCS3/macOS build for the current workflow.
The active fallback is a marker-only EBOOT diagnostic:

```sh
python3 tools/patch_eboot.py \
  --output "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.d1bap0bsecondary.elf" \
  --ca-cert .d1/certs/d1-local.crt \
  --patch-demonware-auth \
  --patch-content-manifest-signature \
  --patch-content-manifest-defaults \
  --patch-bap0b-secondary-markers
```

Read it with `python3 tools/read_bap0b_markers.py`. The marker patch records
BAP `0x0b` primary-row retirement, parser-table/bootflow return boundaries,
and the first scheduler callback chain after `0x0079740c`; it does not force
the bootflow forward.

The first restored-marker run showed why row identity is still needed: RPCS3
hit the null-PC fault after the client sent BAP `0x0a` but before the server
sent the queued generated `0x0b`, while the marker window already showed a
primary-row retire/mirror. Treat that as unrelated queue traffic until the
marker records row words or predicates on the generated row.

The latest marker-only run moved the fault boundary farther out: the BAP
parser table, primary drain, high caller, state-machine tick, and
`0x00414940` bootflow loop all return normally. The caller returns to
`0x0079740c`, but stage 19 is still parked at substate `7` with aux state `2`.
This keeps the active server task focused on producing the real investment
promotion response, not on bypassing stage 19.

Latest scheduler markers also show that the first scheduler event target is
non-null:

```text
scheduler_event_target = 0x00122090
scheduler_inner_target = 0x002fef8c
scheduler_inner_ret    = 1
```

So the next server/RE iteration should inspect later in `0x00122090` after the
first inner callback returns, while still treating the actual server-side goal
as satisfying investment sign-in cleanly.

Follow-up scheduler markers reached the later `0x00122090` completion block and
showed `0x00121e40` returning `0`, which is just an empty ring/queue pop and a
normal exit path in this caller. The final marker before the null-PC crash was
still `last_tag=0x0bf2`, with `scheduler_inner_target=0x002fef8c`. The next
discoverability patch should trace inside `0x002fef8c` or wrap its direct
subcalls; do not treat the empty completion queue as the cause of the crash.

The broad `--patch-scheduler-inner-markers` implementation should not be used
for server validation. It either executed runtime zeroes when placed at
`0x01706080`, or, after retargeting to loaded `0x0127xxxx` caves, changed timing
enough that the client paused before SignOn with SPU STOP `0x8c`.

2026-05-11: current private-server blocker is after BAP `0x0b` handling, inside scheduler callee `0x0079666c`. The client reaches the large init block and crashes between `0x0079671c` and `0x00796798`. This is still likely a semantic server-response problem leaving required investment/profile state unset, but the immediate executable boundary is now the init-call group at `0x00796724`..`0x00796794`.

2026-05-11 correction: marker-free private-server baseline is now a normal in-game `centipede` error after the generated encrypted BAP `0x0b` response. This is better than the marker-only null-PC path and should be the baseline for server iterations. Current status: SignOn, bdAuth, lobby auth, `/m`, BAP login/NAT/0x12e/0x0a/0xfa all happen; generated `0x0b` is sent; the client closes BAP/lobby immediately and reports connection lost.

2026-05-11 tooling follow-up: class-1 validator instrumentation is now opt-in
as `--patch-bap0b-validator-markers` and is no longer included in
`--patch-bap0b-ingress-markers`. Keep the next server-validation build on the
clean ingress/event-apply/secondary-router marker set first, verify that the
client still sends encrypted BAP `0x0a` context `3`, and only then add the
validator marker to compare behavior. The bad `EBOOT.d1validatorprobe.elf` run
showed `chicken` with no encrypted `0x0a`, so its marker data is not a valid
read on the generated `0x0b` completion path.

2026-05-11 parser-object follow-up: a clean marker run with
`EBOOT.d1parserprobe.elf` reproduced the generated `0x0b`/`centipede` baseline
and showed the class/index-1 parser has slot `+0x14 -> 0x00419f90` and slot
`+0x1c -> 0x0007de30`. `0x00419f90` only returns the leading halfword from the
decoded result object. So the current server response is releasing the pending
stage-19 request into the wrong/simple retire path, not entering the generated
completion path. Next server/RE work should inspect the outer event dispatch
selection before `0x00419dcc`, not keep guessing fields in nested
`0x80801941`.
