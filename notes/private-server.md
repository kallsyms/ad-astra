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

Current Tower-load no-peer work uses `-bap-replay-peer-udp-endpoint none` to
avoid starting bdDTLS/P2P. The best current activity corpus is May 29
Tower-launch connection `3`; it reaches more selected-account preterminal
traffic than the May 28 activity source before hitting the terminal boundary.
The May 29 prelaunch plus May 28 Tower-load tail hybrid remains useful for the
main BAP post-activity state graft; see
`progress_logs/2026-05-30-tower-load.md` for the exact local run artifacts and
hybrid capture path. Verdict runs should use the scripted YAML flow in
`tools/input_examples/select_titan_launch_tower.yml` and the patched 1.24 EBOOT
boot path, not manual controller input. That flow reliably selects the Titan,
opens the Director, selects the Tower, clicks Launch, and opens the activity
BAP TCP connection.

Do not substitute `-bap-replay-peer-udp-endpoint zero` for `none` in Tower
verdicts. `zero` keeps the captured peer records present with zeroed sockaddrs,
which leaves the client in the peer/NAT branch and prevents the useful activity
BAP handoff. `none` rewrites the subtype-1 peer response into a no-peer shape
and remains the current baseline.

The current blocker is selected-account/activity terminal semantics in the
no-peer branch. Main/activity handoff is clean enough to advertise the local
activity endpoint, defer launch-tail records, avoid generic standalone `0x1c`
promotion, and avoid replaying the same deferred launch-tail pushes twice.
Promoting live selected-account kind `0x30` as a nonterminal fallback fixed the
earlier immediate broken-pipe boundary. A later minimal-terminal fallback fixed
another replay hole: `minimal` and `terminal-status` modes now answer a live
terminal kind `0x0e` with a synthetic kind-`0x05` status even when the chosen
activity corpus has no captured terminal response burst. That moves May 29
activity connection `3` to terminal `0x0e`, minimal `0x05`, live
post-terminal `0x15`, then activity BAP close. It still does not elicit the
captured no-peer-style follow-up kind `0x23`.

Trying May 29 Tower-launch activity connection 2 as the activity replay source
did not fix the no-peer path: its captured terminal branch has no immediate
server frames after terminal `0x0e`, so the local client deferred terminal
completion and closed activity BAP about `0.13s` later.

The current YAML-driven May 29 activity replay baseline reaches the black Tower
loading screen with repeated "Contacting Destiny Servers" messages, then
disconnects with a character-server error (`weasel` in the latest observed
run). Selected-account fallback is kind-strict by default: a live request only
consumes a future captured response burst when the captured request kind
matches. Diagnostic widening such as live `0x25 -> captured 0x23` and post-
`0x2f` live `0x0f` draining captured `0x15`/`0x2d` continuation rows is opt-in
behind explicit flags. With the strict defaults, the local no-peer selected-
account sequence shares only the `03 11 25` prefix with the nearest May 29
hardware branches, then diverges into `0x0c`/`0x0d` probes and repeated `0x0f`
polling. Treat that as a protocol/semantic boundary, not an input-script
boundary.

A scripted May 29 prelaunch plus May 28 Tower-load tail hybrid retest still
ends in `porpoise`, but the main replay boundary has moved. Using May 28
activity connection `3` as the local activity replay source lets the client
enter the captured post-activity main sequence: `0x00cd`, `0x0068`, `0x12`,
several `0x2a` requests, and `0x10 -> 0x11`. The server now answers the later
post-activity `0x2a subtype=3` as `0x2b` followed by May 28 `0x7b` contexts
`173` through `176`. The activity BAP socket opens and processes selected-
account traffic through kind `0x25`, terminal kind `0x0e`, and post-terminal
kind `0x15`, then closes. Main BAP stays alive briefly and disconnects with
`porpoise`. Treat the remaining Tower blocker as activity/no-peer selected-
account terminal/post-terminal semantics, not input automation or a simple main
replay cursor miss.

The latest replay fixes suppress stale selected-account `0x0b`/`0x01`/`0x02`
fallbacks after a deferred terminal `0x0e` followed by post-terminal `0x15`,
synthesize the minimal terminal `0x05` when no captured terminal burst is
available, and prevent live `0x15`/`0x25` probes from draining mismatched
future bursts that belong to other selected-account request kinds. Together
these make the local branch closer to May 29 no-peer hardware behavior, but
still do not elicit the following live selected-account kind `0x23`; activity
BAP closes after `0x15`, then main BAP times out into the character-server
error.

A follow-up selector-rewrite probe confirmed that the local no-peer `0x30`
request uses body selector `00000000` while the May 29 captured activity
connection `3` used `00000003`. Fallback replay now annotates those response
bursts so send-time selected-account rewriting can substitute the live selector
inside replayed `0x09` frames. The scripted retest still ended in `porpoise`
and still followed `0x30 -> 0x25 -> 0x0e -> 0x15 -> close`, so this was a
replay hygiene fix rather than the Tower-load unblocker.

Targeted post-`0x30` branch replay moved the local activity boundary but did
not load Tower. Current replay can answer live `0x25` after `0x30` with the
captured `0x23` burst, prepend the missed captured `0x0f`/`0x2c` state bursts
before terminal `0x0e`, defer post-terminal `0x15`, and answer post-terminal
`0x25` with a minimal status. The client still closes activity BAP immediately
after that post-terminal status, and main BAP later times out into `porpoise`.
Treat further blind selected-account burst filling as lower value than RE of
the v1.24 selected-account handlers and the no-peer activity completion state.

A follow-up retest now defers that post-terminal `0x25` instead of fabricating
the minimal status. The scripted YAML flow still reaches the black Tower
loading/contacting screen and then ends in `porpoise`: activity BAP defers
post-terminal `0x15`, defers post-terminal `0x25`, closes almost immediately,
and main BAP times out afterward. That rules out the fabricated `0x25` status
as the primary blocker. Keep focusing on generated/RE-backed terminal `0x0e`
and no-peer selected-account completion state rather than adding more blind
post-terminal status rows.

A later control answered the earlier preterminal selected-account `0x0f` polls
with synthetic minimal kind-`0x05` statuses without advancing replay state. The
scripted Tower flow still ended in `porpoise`: the activity stream reached
`0x30`, answered the following `0x25`, answered terminal `0x0e`, answered
post-terminal `0x15`, deferred post-terminal `0x25`, then closed. That rules
out preterminal `0x0f` poll starvation as the main blocker. Treat the current
boundary as semantic no-peer selected-account completion, not input automation
or a missing simple status row.

A follow-up replay fix promoted selected-account kind `0x2f` as another real
continuation boundary. In the latest YAML-driven Tower run, activity
selected-account reached live `0x2f`, replay sent the captured `0x2f` response
burst, and post-`0x2f` `0x25`/`0x0f` traffic received richer captured rows
until that capture segment ran out. The client still sat at black Tower
loading/contacting, then disconnected from BAP and surfaced the character-
server failure. This confirms the immediate `0x2f` replay hole is fixed, but
Tower still needs generated/RE-backed no-peer selected-account continuation
state after the captured post-`0x2f` rows are exhausted. See
`progress_logs/2026-05-30-tower-load.md` for
`.d1/runlogs/server-tower-20260601-force-2f-burst.log` and flow artifacts.

A later provenance-instrumented YAML run kept the activity BAP socket alive past
the 75-second post-launch observation point, but the screen remained black. The
selected-account stream degenerated into repeated live kind-`0x0f` polls; after
capture rows ran low, replay sometimes served captured kind-`0x23` response
bursts to live `0x0f` requests. That is now the concrete Tower boundary:
input automation is working, activity BAP is not immediately dying, but replay
is still substituting incompatible captured selected-account branch rows instead
of generating the no-peer completion state the client expects.

A diagnostic `0x25`/`0x23` alignment mode allowed live `0x25` to consume
captured `0x23` after a promoted `0x2f`, but the scripted Tower run still
stayed black. That fallback is now behind
`-bap-replay-selected-account-allow-25-to-23` and defaults to false. A strict
YAML rerun with May 29 activity connection `3` still stayed black and later
`weasel`ed: the live no-peer selected-account stream shared only the initial
`03 11 25` prefix with the closest hardware branches, then inserted local
`0x0c`/`0x0d` probes and fell into long repeated `0x0f` polling. Retesting May
29 activity connection `2` also did not improve the branch. Do not treat
activity connection switching or broader cross-kind replay substitution as the
likely Tower unblocker.

The post-`0x2f` live `0x0f` continuation drain is also no longer a default
Tower baseline. It is available only through
`-bap-replay-selected-account-allow-post-2f-poll-continuation` for diagnostics.
Leaving it off gives cleaner traces: the client still reaches black Tower
loading and later `weasel`s, but the analyzer no longer reports artificial
progress from live poll requests consuming captured `0x15`/`0x2d` branch rows.

A 2026-06-01 RSP trace moved selected-account tracing to the booted 1.24
client. The plain `.d1/ps3-capture/EBOOT.elf` is stale/older
(`e14e1ced...`, 24,853,536 bytes) and should not be used for current 1.24
selected-account tracing. Use `.d1/ps3-capture/EBOOT.1.24.elf`
(`c0961b92...`, 26,181,096 bytes) or the patched RPCS3 boot ELF derived from
it.

Important caveat: a later static recheck found that the trace labels in
`tools/rpcs3_rsp_probe.py` are too strong. Breakpoints such as `0x0048e998`,
`0x00272cec`, `0x00276300`, and `0x00271494` do capture useful selected-
account register/payload snapshots, but they are not verified clean handler
entries in static disassembly. Treat the older mapping
`0x05 -> 0x00276300` and `0x0b -> 0x00271618` as provisional trace values, not
as confirmed concrete handler entry points. The next RE step is to remap the
surrounding selected-account dispatch with corrected breakpoints before
claiming exact handler semantics.

The high-level Tower conclusion still holds: minimal selected-account statuses
are not enough for Tower load. The no-peer branch needs activity/session state
that blind replay and tiny kind-`0x05` statuses are not installing. Current
server work should focus on generating no-peer-compatible selected-account
state rows, not just filling terminal/post-terminal gaps with more minimal
status rows.

A plain `continuity` control run without the synthetic post-terminal `0x15`
status did not improve this: that run hit a live terminal branch word `0x08`
and reset during the first terminal response write, before any post-terminal
`0x15` was logged. The synthetic `0x15` status is therefore not the primary
blocker; the earlier activity state and terminal branch selection still need to
be understood.

The live no-peer terminal request still differs from the hardware peer-branch
captures. Recent local terminal bodies have ended in small branch words such as
`0x04`, `0x05`, `0x06`, or `0x08` followed by zero peer/session fields and
trailer `ca9e9751`, whereas hardware peer-branch terminals carry nonzero
`0x00248d75 0x86d40000`-style fields and different trailers. The next useful
work is field-level selected-account decode/synthesis around terminal `0x0e`
and the following `0x15`, not more manual input tuning. See
`progress_logs/2026-05-30-tower-load.md` for the latest run history.

The Tower YAML flow is the canonical reproducer for protocol verdicts:
`tools/input_examples/select_titan_launch_tower.yml`. It now records 5s, 25s,
and 45s post-launch screenshots, and it intentionally presses Cross twice after
highlighting the Titan because a single Cross can leave the UI at character
select despite the Titan being selected. A terminal-mode `defer` control run
still ended in `porpoise`: activity selected-account proceeded
`0x30 -> 0x25 -> 0x0e -> 0x15 -> 0x25 -> close`, with main BAP timing out on
keepalives afterward. Treat manual cursor driving as unsuitable for comparing
Tower-load protocol changes.

A 2026-06-01 replay scanner fix corrected one concrete selected-account
alignment bug: after skipping a nonmatching captured `0x0f` response burst, the
fallback scanner was advancing one extra event and skipping the next captured
client request. With that fixed, the YAML-driven Tower run now answers the
second live activity `0x25` with the captured `0x0b`/`0x01`/`0x02` burst. This
is a real alignment improvement, but it does not load Tower; the run still ends
in `porpoise` after the activity socket closes and main BAP collapses through
post-activity `0xab -> 0x2a subtype=3` plus launch-tail `0x7b` records. A
diagnostic run suppressing launch promotion stalled before character select and
should not be treated as a Tower verdict. See
`progress_logs/2026-05-30-tower-load.md` for artifact paths.

A follow-up `continuity-post15-25-status` control answered the live
post-terminal `0x25` with a minimal selected-account `0x05` status. That did
not improve the Tower load: the activity BAP socket still closed almost
immediately, and main BAP timed out into `porpoise`. Treat the post-terminal
`0x25` response as insufficient by itself; the higher-value work remains
decoding/generating the selected-account state rows that make the no-peer
activity terminal semantically complete.

The selected-account `0x30` request selector rewrite is now deliberately
narrow. Hardware May 29 activity connection `3` uses body selector
`00000003`, while local no-peer uses `00000000`; a broad semantic rewrite was
replacing every `00000003` in large replayed response kind-`0x05` state bodies.
The current code only allows that semantic selector rewrite on response kind
`0x12`. A YAML retest with the large `0x05` rewrite disabled still ended in
`porpoise`, so this was replay hygiene rather than the Tower unblocker.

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
