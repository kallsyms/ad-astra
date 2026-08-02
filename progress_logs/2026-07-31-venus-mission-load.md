# 2026-07-31 Venus Mission Load Work

## Goal

Resume the earlier Venus launch investigation, make Director navigation
repeatable, and advance RPCS3 as far as possible toward an Ishtar Collective
world load.

## Reproducer

Added and repeatedly live-tested:

```text
tools/input_examples/from_charselect_titan_launch_venus_ishtar_nogate.yml
```

The flow assumes the Titan is in the top character slot and the current
selected-character projection exposes Venus. It selects the Titan, waits for
orbit, dismisses initial unlock cards with repeated full-length Cross presses,
opens Set Destination,
selects Venus, selects Ishtar Collective, highlights Launch, and presses it.
Run it with an output directory so all step screenshots and
`flow-summary.json` are retained:

```sh
uv run tools/rpcs3ctl.py flow \
  tools/input_examples/from_charselect_titan_launch_venus_ishtar_nogate.yml \
  --output-dir .d1/runlogs/<run-label>/venus-flow
```

The calibrated cursor moves were confirmed in multiple fresh RPCS3 runs. This
removes manual navigation as a variable from subsequent protocol comparisons.

## Hardware Reference And Ordering Fix

The target hardware corpus is:

```text
captures/ps3/traffic/20260728-122404/decrypted/decrypted_bap.jsonl
```

The Venus activity setup begins at frame `13812`. The relevant target order is:

| Frame | Session | Message |
| --- | --- | --- |
| `13829` | activity | second heartbeat, request context `8` |
| `13831` | activity | selected-account row kind `0x05`, length `6736`, response context `7` |
| `13836` | activity | row kinds `0x01`/`342` and `0x02`/`5`, contexts `8` and `9` |
| `13841` | main | resource context `72`, length `44` |
| `13842` | main | resource context `73`, length `112` |
| `13844` | main | resource context `74`, length `71` |
| `13845` | activity | row kinds `0x0b`/`26`, `0x01`/`342`, and `0x02`/`5`, contexts `10..12` |
| `13846` | main | resource context `75`, length `49` |
| `13849` | activity | row kind `0x12`, length `62`, context `13` |
| `13850` | client activity | selected-account kind `0x30` |
| `13852` | client activity | kind `0x0f`, about two seconds later |

The server had been flattening all seven activity rows and only then sending
all four main resources. `v2/internal/bap/server.go` now emits the exact global
batch sequence:

```text
activity:3, main:2, main:1, activity:3, main:1, activity:1
```

Each boundary waits for the prior TCP writer to complete. An integration test
asserts this cross-session order. The first Venus refresh-inspirations request
(`0x30`, ordinal 1) is now explicitly silent so it cannot fall through to the
Tower fixture's incompatible kind-`0x12` response. That behavior has a focused
fixture test.

Run `.d1/runlogs/venus-mission-20260731-resume5/` confirmed the corrected
contexts in the target order, but the client still sent main BAP `0x00ab` and
displayed `porpoise`.

## Peer-State Boundary

The local and hardware selected-account join setup bodies differ at field
`E0`, body offset `0xe0`:

```text
local live setup: 0018000000000000
hardware Venus:   001801246bac36a0
```

Bytes `E0[2:8]` are therefore a useful local no-peer discriminator. Prior tests
also established that substituting the raw hardware Venus setup is not valid:
it causes the activity exchange to stop after kind `0x03`. The Tower-compatible
setup plus live-field rewriting remains necessary for RPCS3 to pass the join.

The four main-session resources at hardware contexts `72..75` are connection
or activity-preparation state. When delivered to the local zero-peer branch,
the client immediately reports main BAP `0x00ab` (`NO CONNECTION`) and enters
`porpoise`.

The positive no-peer experiment detects zero `E0[2:8]`, retains the three
activity response batch boundaries, and omits the four unsafe resources. Fresh
run `.d1/runlogs/venus-mission-20260731-resume6/` then:

1. completed the reusable Ishtar navigation flow;
2. passed the old immediate `porpoise` boundary;
3. showed the post-Launch flight/loading transition;
4. opened a second activity BAP connection;
5. sent no world-activity UDP packet; and
6. returned to orbit roughly 50 seconds later with `baboon`.

Durable screenshots:

- `captures/rpcs3/venus/20260731-ishtar-launch-flight-transition.png`
- `captures/rpcs3/venus/20260731-ishtar-nopeer-baboon.png`

The first activity stream's local selected-account sequence began:

```text
03 11 25 15 25 15 0f 0f 0f 0f 25 24 13 15 24 15 24 0f ...
```

The target hardware sequence begins:

```text
03 11 25 15 15 25 30 0f 0f 0f 25 24 13 15 24 15 24 0f 0f 11 15 06 ...
```

The local sequence never enters the hardware's following world-sensor
kind-`0x06` phase.

## Deferred-Release Negative Control

Run `.d1/runlogs/venus-mission-20260731-resume7/` temporarily held resources
`72..75` until the second activity BAP connection had completed setup. Releasing
them there still caused immediate client `0x00ab`, closed both activity
streams, and displayed `porpoise`. The temporary release experiment was then
removed; the no-peer omission is the retained baseline.

This rules out simple resource timing as the missing variable. The client must
receive a coherent peer/session/world identity and matching selected-account
state before those resource notifications are safe.

## Current Result And Next Boundary

RPCS3 now reaches the Venus flight/loading transition repeatably, but it does
not yet enter playable Ishtar Sink. The next productive work is to model the
peer/world handoff that should precede world UDP and the hardware kind-`0x06`
selected-account phase. Blindly replaying the four captured resources, moving
their timer again, or further hand-tuning the Director cursor is contradicted
by the A/B results above.

## Addendum: Second Activity World Phase

A fresh `tower-solo-gold` database must be put into the Venus projection before
boot or relog. The live-tested command is:

```sh
curl -sS -X POST http://127.0.0.1:8080/debug/last_destination \
  -H 'Content-Type: application/json' \
  --data '{"destination":"venus","projection_mode":"venus_20260728_mission"}'
```

The debug response reports the explicit projection mode as null for Venus,
but the projector selects `venus_20260728_mission` from
`last_destination=venus`. A Tower result from a fresh DB without this mutation
is an invalid Venus protocol control.

The hardware capture does not retry the first activity phase. It opens another
activity TCP session whose selected-account setup starts at frame `13939`:

| Hardware frame | Request | Response kinds/body lengths |
| --- | --- | --- |
| `13939` | world join `0x03`, context `3` | `04/398, 05/43, 00/1536, 0b/7297, 01/195, 02/5, 05/339` |
| `13960` | authoritative update `0x15`, ordinal `4`, context `10` | `05/6, 0b/117, 01/195, 02/5, 05/29108` |

Between those two bursts the target client sends, without responses, kinds
`0x11`, `0x15`, `0x15`, `0x24`, `0x15`, `0x11`, and finally the fourth
`0x15` that releases the frame-`13960` burst. A later membership acknowledgement
receives `0b/137, 01/195, 02/5`, after which hardware enters world kind `0x06`.

v2 now recognizes the second simultaneous activity session as the world phase,
keeps it isolated from Tower and first-Venus ordinal fallbacks, and has named
fixtures for the frame-`13939` and frame-`13960` bursts. Controlled live tests:

- `resume9`: raw hardware world setup; no post-setup client request; `baboon`.
- `resume10`: Tower-local join envelope plus the hardware world async rows; no
  post-setup client request; `baboon`. The hybrid was removed.
- `resume11`/`resume12`: projected the first-activity token embedded in world
  state. Two of three occurrences changed, but one remained in the large
  kind-`0x0b` row and the client still sent no post-setup request.
- `resume13`: invalid protocol attempt. The flow remained behind a Crucible
  unlock card and never launched; this exposed the automation bug.
- `resume14` through `resume17`: repeated full-length card dismissals made the
  YAML deterministic again. Every run reached Ishtar flight, opened
  `activity-3`, sent the seven frame-`13939` response rows, received no further
  request on that connection, and ended in `baboon`. Additional transient
  fixture-key and outbound raw-token guards did not alter the live trace and
  were removed rather than retained as overfit behavior.

The hardware world connection uses its own outer token
`0000f13707093f94` while also carrying the first activity token
`0000f13707093f9e` in linked state. Local RPCS3 uses one live service token for
both activity sockets. This cross-session reference is important fixture
metadata, but the A/B results do not establish it as the cause of the stall.
The current hard boundary remains: the local client accepts the world join
burst but never emits the hardware's post-setup `0x11` request. Further work
should reconstruct the peer/world identity established before frame `13939`,
not try more cursor changes or raw response mixtures.

## Addendum: World Handoff And Mission-Host Phase

Later work supersedes the old `E0[2:8]` interpretation above. Static and
structural review identifies those six bytes as the console MAC address, not a
peer/session identifier. The hardware and RPCS3 values differ because they are
different consoles. `projectVenusWorldRoutedJoin` now preserves the complete
live join, and `notes/packet-structs/0x08-0x09-selected-account.md` records the
corrected field meaning. EBOOT `0x0027492c` is the outbound selected-account
incident path, with the kind-`0x12` send at `0x00274a00`.

The automation precondition is exact: begin at character select with the Titan
already highlighted in the top slot. Starting the same flow at the title screen
can enter character creation. Only `{"destination":"venus"}` is needed at
`POST /debug/last_destination`; the endpoint persists explicit
`projection_mode` as null and the projector derives the Venus mission fixture
from the destination.

The first activity handoff is now matched by authoritative body shape rather
than ordinal: hardware's `130`-byte `c2` body and RPCS3's observed `121`-byte
`b1` sibling both release the captured handoff burst. That in turn releases the
first 53-byte world incident and marks the world handoff in the registry. The
live second activity connection now advances through the world setup,
authoritative/membership rows, and a long kind-`0x06` sequence rather than
stopping after its join.

The hardware opens a real third activity connection at frame `14192`, using a
service token distinct from the world socket. v2 now identifies that connection
as the mission-host phase and has capture-backed fixtures for:

| Hardware frame | Phase | Response kinds/body lengths |
| ---: | --- | --- |
| `14192` | host setup | `04/398, 05/43, 00/1536, 0b/7297, 01/195, 02/5, 05/339` |
| `14209` | initial host state | `05/1245` |
| `14215` | host authorization | `0b/216, 01/195, 02/5` |
| `14224` | membership 3 | `0b/116, 01/195, 02/5` |
| `14232` | membership 4 | `0b/19` |
| `14262` | kind-`0x20` state sync | `05/6` |

Live runs `resume59` through `resume62` established that the setup, initial
state, authorization, and first membership bursts all reach the mission-host
socket. The client then sends keepalives and opens replacement host connections
instead of producing the captured kind-`0x20`; no run emitted world UDP. A
temporary mapping of a compact local host request to membership 4 did not help
and was reverted.

Hardware frame `14094` is a peer-prep exchange on the world socket, about eight
seconds before host setup: its `0x15` request receives
`0b/1769, 01/342, 02/5` in two paced waves. RPCS3 does not emit that captured
13-byte request. Run `resume63` temporarily mapped local world kind-`0x06`
ordinal 35 at the corresponding phase boundary to this burst. The exact rows
were sent, but the host sequence was unchanged, the client still did not send
kind-`0x20`, and no world UDP appeared. The ordinal mapping was removed as a
negative overfit; the named fixture and capture-derived pacing remain for a
future semantic trigger.

The current result is therefore still a launch/loading transition, not a Venus
load-in. RPCS3 reaches a black Destiny loading spinner, cycles mission-host
connections, and ultimately reports `baboon`. The strongest next target is the
semantic mismatch in mission-host state: local initial authoritative bodies are
substantially shorter than hardware, and replaying more later rows by ordinal
has not caused the client to enter the captured state-sync/world-UDP path.

## Addendum: Self-Contained Flow And Host Shape Controls (2026-08-01 UTC)

The reusable automation is now
`tools/input_examples/from_charselect_titan_launch_venus_ishtar_nogate.yml`.
It begins with a `set_destination: venus` action implemented by
`tools/rpcs3ctl.py`, so a running v2 server with a fresh `tower-solo-gold`
database no longer needs a separate curl mutation. The exact precondition is
character select with the top-slot Titan already highlighted. Run `resume67`
returned HTTP `202` from the destination action, selected Venus and Ishtar
Collective, pressed Launch, and reached the Venus warp animation. This proves
the scripted navigation through launch, not a playable Venus load.

Runs `resume64` and `resume65` refined the mission-host model:

- `resume64` stored the live client peer record seen on the world socket and
  substituted it into mission-host authorization and membership rows. The
  host still retried, never sent kind `0x20`, emitted no world UDP, and ended in
  `baboon`. The projection and its focused tests remain because captured
  hardware peer identity is provably wrong for the local client.
- `resume65` showed that the local host's first membership acknowledgement has
  trailer `2`, which is not hardware membership wave 3. The latter is keyed by
  trailer `3`, followed by trailer `4`. It also made the authoritative mismatch
  explicit: hardware Venus sends bodies of `377` and `100` bytes, while local
  RPCS3 sends `163`, `10`, and `13` bytes; retry sockets use a `171/13` sibling.
  The dispatcher now keys the true Venus fixtures by body shape and leaves
  unmatched local shapes and trailer `2` silent.

The durable corpus was then searched for a host exchange whose request lengths
match local RPCS3. Tower traffic in
`captures/ps3/traffic/20260529-001245/decrypted/decrypted_bap.jsonl` at frames
`15554..15640` has exactly a `163/10/13` authority sequence and later
heartbeat. Two live controls tested that family:

- `resume67` used Tower host setup and Tower state rows. This changed behavior
  enough for the client to send a heartbeat and consume the Tower membership
  response, but it then explicitly sent `peer_leave` and returned `baboon`.
  This establishes that Tower setup introduces incompatible reservation state.
- `resume68` retained true Venus setup but supplied the shape-compatible Tower
  state/authority waves. RPCS3 sent body `163`, body `10`, membership trailer
  `2`, and body `13`, accepted the response frames, but never sent the
  hardware Tower heartbeat. It retried the host about 22 seconds later and
  ended in `baboon`.

Exact bytes explain why matching lengths were insufficient. Tower hardware
frame `15614` has body
`00000003a83302393b8b000000` and trailer `30c40560`; local `resume68` has body
`00000000a80200000001000000` and trailer `00a40560`. The captured response was
anchored to the Tower request batch and only had its service token rewritten;
it did not project these selector/key fields. All Tower-host compatibility
fixtures, pacing, and triggers were removed after the negative controls.

The retained boundary is semantic rather than temporal: generate or project
mission-host authority and membership rows for the local request's actual
selector/key material. Same-length response substitution and later-row ordinal
replay are now both live-negative strategies. RPCS3 still reaches only the
Venus flight/loading transition, sends no world UDP, and ultimately reports
`baboon`.

## Addendum: Request Mirrors, Native 171 Control, And Reusable Flow (2026-08-01)

The Venus navigation is now a self-contained feedback flow:

```sh
uv run tools/rpcs3ctl.py flow \
  tools/input_examples/from_charselect_titan_launch_venus_ishtar_nogate.yml \
  --output-dir .d1/runlogs/<run>/venus-flow
```

Its precondition is character select with the top-slot Titan highlighted. The
first action calls the v2 debug API with `destination=venus`; the remaining
steps select the Titan, enter orbit, open the Director, select Venus and Ishtar
Collective, dismiss intervening cards, and press Launch. Runs `resume67`,
`resume69` through `resume79`, and their `flow-summary.json` files repeatedly
returned status `ok` and reached the Venus warp/approach scene. This is a
navigation/launch proof only, not a playable-world proof.

### Compact Host Request Mirrors

Bit-diff reconstruction of the May 29 Tower host family against the local
RPCS3 request family found real embedded request fields rather than arbitrary
same-length similarity:

| Live request | Response row | Reconstructed mirror |
| --- | --- | --- |
| 10-byte authority | 26-byte kind `0x0b` membership | `body[4:]` at bit `72`; trailer at bit `120` |
| 10-byte authority | 538-byte kind `0x05` state | `body[6:]` at bit `4249`; first 23 trailer bits at bit `4281` |
| 13-byte authority | 1691-byte kind `0x0b` membership | `body[4:]` at bit `72`; trailer at bit `144` |
| 171-byte merged retry | source for the two rows above | the same 55-bit selector/trailer fragment at request-body bit `1140` |

The capture-anchored guards and rewrite helpers live in
`v2/internal/bap/selected_account_rewrite.go`; focused tests verify the exact
bit offsets. The 171-byte helpers remain as decoded format knowledge, but the
live 171-byte dispatcher mapping was removed after the negative controls below.

`resume69-request-mirror-projection` was the first meaningful advance over raw
same-length replay. The host accepted the projected 538-byte state row, emitted
its 1311-byte heartbeat, accepted the projected `0b/1691,01/302,02/5` response,
then immediately sent kind `0x0e` and closed. No kind `0x20` or world UDP was
observed.

Follow-up controls:

- `resume70`/`resume71` tested the later captured heartbeat-finish family.
  `resume71` again reached the host heartbeat and kind `0x0e`; it did not enter
  state sync.
- `resume72-direct-venus-heartbeat` answered that heartbeat with the Venus
  local-finish family (`05/63,0b/1701,2a/2,01/302,02/5`). The next client
  message was still kind `0x0e`.
- `resume73-batched-local-host` moved the compact rows to capture-like request
  boundaries. Retry sockets still converged on heartbeat followed by kind
  `0x0e`.
- `resume74` and `resume75` projected the merged 171-byte mirror into the
  538-byte state/26-byte membership rows. The accepting retry sent a heartbeat
  and then kind `0x0e`; no refresh `0x30` followed.

### Native 171+Heartbeat Capture Control

The June 8 solo capture at frames `283..310` has a different causal shape:

```text
client: kind 0x11 + heartbeat
client: 171-byte authority + heartbeat (same TCP batch)
server: 05/10800, 01/302, 02/5       about 36 ms later
server: 0b/26, 01/302, 02/5          about 391 ms later
client: refresh 0x30
```

Local RPCS3 does not send the second heartbeat until it receives state, so the
hardware request batch cannot be replayed exactly without a causal deadlock.
`resume76-native171-batch` and `resume77-native171-batch-retry` tested the full
captured family and exposed that mismatch: the 171-byte request alone did not
produce the local heartbeat in the same batch. `resume78-split-native171-waves`
therefore released `05/10800,01/302,02/5` on the 171-byte request and
`0b/26,01/302,02/5` on the later heartbeat with the capture-derived delays.
RPCS3 accepted the exact target six-row sequence and immediately sent kind
`0x0e`; it never sent refresh `0x30`, kind `0x20`, or world UDP. The active
171-byte mapping, refresh mapping, and split helper/test were removed.

### Client Kind `0x0e` Static Reconstruction

Ghidra initially truncated the relevant functions at PS3 register-save thunks
because of stale `CALL_RETURN` flow overrides. Clearing the overrides at
`0x00274400` and `0x00276740`, marking the thunks returning, and recreating the
functions yielded complete decompilation:

- function `0x002743fc` constructs the outbound activity message;
- string `activity_client_send_message` is referenced in that path;
- `li r5,0xe` at `0x002745b0` supplies the selected-account kind;
- `0x0027673c` is the generic bitstream serializer used before the send.

This makes kind `0x0e` a deliberate client decision after the host response,
not a server log label inferred from TCP teardown.

`tools/rpcs3_gdb_probe.py activity-disconnect` and the
`activity-disconnect-v124` preset in `tools/rpcs3_rsp_probe.py` record the two
addresses for future runtime work. The `resume79`/`resume80` attachment trials
did not produce valid dynamic evidence: this custom RPCS3 build's GDB/RSP stub
left the guest globally paused during attachment, and GDB's
`handle SIGTRAP ... pass` policy packet terminated the stub with a hex-parser
error. The unsafe signal directive was not retained. Do not infer a runtime
caller or source-object value from these failed trials.

### Current Result

The final live control in `resume79-kind0e-gdb` used the reusable YAML from a
fresh RPCS3 start. Its final flow screenshot was the Venus approach animation;
the mission-host trace later showed kind `0x0e`, no world UDP, and the UI
returned `baboon`. The current boundary is therefore the client-side semantic
predicate which rejects the host state before refresh `0x30`/kind `0x20`, not
Director navigation or capture-row timing.

## Addendum: Cross-Activity Peer Prep And Snapshot Boundary (2026-08-02)

Later capture comparison moved the working boundary back one phase. Hardware
Venus emits an exact 13-byte authoritative peer-prep request on the primary
activity socket at frame `14094`, while a kind-`0x06` world request is in
flight on the second activity socket at frame `14095`. Their response families
are asymmetric:

```text
primary: 0b/1769, 01/342, 02/5
world:   05/47, 0b/29, 01/195, 02/5
```

The response rows carry their logical service tokens, so the experimental v2
path can publish both logical families on the TCP connection which reaches the
local trigger. It also retains per-role post-peer authorization fixture
families from the July 28 and July 30 hardware captures. This is an
experimental reconstruction, not a successful world-load result.

Runs `resume143` and `resume144` observed the exact 13-byte authority body
twice on the local world connection. Runs `resume145` through `resume148`
instead followed the local fallback branch: primary heartbeat `0x25/1311`,
then world `0x20/1537`, `0x19/1538`, and peer leave `0x0e`, followed by the
short local mission-host family. In `resume148`, the earlier world sensor body
with selector `a007e02561` was present, but no peer-prep resolution event was
recorded before the heartbeat. The snapshot code therefore adds explicit arm
events, startup fixture warming, and a bounded cross-connection wait on the
heartbeat. That timing experiment has not been validated at the activity
boundary.

`resume149-prewarmed-peerprep` confirmed that the fixture warm-up itself
completes at server startup, but it is not a protocol verdict. RPCS3 had been
left at character select for hours and stopped producing main keepalives; both
flow attempts remained on the unchanged character-select frame and opened no
activity socket. The run was stopped and the full experimental source state
was preserved on a dedicated snapshot branch at the user's request.
