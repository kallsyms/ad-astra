# 2026-06-13 v2 Stateful Server

## RPCS3 smoke: v2-rpcs3-20260613-smoke4

Run directory:

- `.d1/runlogs/v2-rpcs3-20260613-smoke4/`

Server command used the new v2 server with the working RPCS3 HTTPS pairing:

- boot ELF:
  `~/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf`
- TLS cert/key:
  `.d1/certs/capture-local/signon-wildcard.crt` and
  `.d1/certs/capture-local/signon-wildcard.key`
- v2 listeners:
  `127.0.0.1:8080`, `127.0.0.1:8443`, BAP main `127.0.0.1:10000`,
  activity BAP `127.0.0.1:30001`, STUN `127.0.0.2:3478,127.0.0.2:3074`,
  world UDP `127.0.0.1:3074`

The first RPCS3 attempt with v2 advertised retail content as
`https://127.0.0.1:8443`, which reproduced the post-SignOn
`unknown certificate`/`nightingale` path. v2 was changed to advertise local
HTTP content by default when `-http` is enabled:

- default content base: `http://127.0.0.1:<http-port>/retail/v1`
- override flags: `-content-base-url` and `-content-path`

After that fix, smoke4 completed SignOn, downloaded the captured content
manifest from local HTTP, opened main BAP, completed clear preface/session
crypto, answered `0x79/0x7a`, `0x12e/0x12f`, two generated `0x0a/0x0b`
requests, `0x0c/0x0d`, and keepalives. It wrote both aggregate and
per-connection JSONL traces:

- `.d1/runlogs/v2-rpcs3-20260613-smoke4/decrypted_bap.jsonl`
- `.d1/runlogs/v2-rpcs3-20260613-smoke4/connection-000.bap.jsonl`

The client then disconnected before character select and displayed `chicken`.
The trace has one main BAP connection with 24 frames and no selected-account
phase. This is not a Tower validation.

Initial diff checks:

- `tools/diff_bap_traces.py summary` on smoke4 reports 24 frames on conn0.
- `compare --focus conn --left-conn 0 --right-conn 0` against
  `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl` shows
  v2 stops before gold's subsequent `0x7b`, `0x20/0x21`, `0x01f8`,
  identity/resource, launch, and activity traffic.
- `bytes --focus conn` confirms expected dynamic differences in clear preface
  and session setup, plus v2 server-preface differences.
- `diff-of-diffs --focus conn` against
  `.d1/runlogs/rpcs3-tower-20260610-live06-arm-signon8443/decrypted_bap.jsonl`
  highlights v2's `0x1f` response as candidate-only different from gold while
  that replay run matched gold exactly for `0x1f`.

Next target: determine whether the pre-character-select `chicken` is caused by
the synthetic `0x1f` preface, the early generated `0x00ce`/resource state
shape, or a missing post-`0x0c`/pre-identity server push present in the replay
path.

## RPCS3 smoke: v2-rpcs3-20260613-smoke5

Run directory:

- `.d1/runlogs/v2-rpcs3-20260613-smoke5/`

Change under test: `0x1f` retail preface now uses the exact
`tower-solo-gold` clear preface payload from
`captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl` instead
of the synthetic v2 preface.

Result: unchanged from smoke4. RPCS3 still reported `chicken` after the same
24-frame main BAP exchange and disconnected before character select.

Conclusion: capture-backed `0x1f` is correct to keep, but it is not sufficient
for the pre-character-select path.

## RPCS3 smoke: v2-rpcs3-20260613-smoke6

Run directory:

- `.d1/runlogs/v2-rpcs3-20260613-smoke6/`

Additional change under test: after the main-BAP `0x0c` gate with payload
`044000000007bad13f`, v2 now sends the normal `0x0d` status and then pushes
the capture-backed bootstrap `0x7b` resource list on context `1`. v2 also
answers the subsequent `0x15` request with a compact `0x16` status.

Result: RPCS3 advanced beyond smoke4/smoke5. The main trace includes:

- `0x0c ctx=6 -> 0x0d`
- server-pushed `0x7b ctx=1 payload_len=17285`
- `0x20 ctx=7 -> 0x21`
- `0x15 ctx=8 payload_len=620 -> 0x16`
- later keepalives

The client reached character select. The deterministic Tower YAML did not
continue to launch, because step 3 failed its character-select image match:

- reference: `.d1/runlogs/fixed-sidecar-charselect.png`
- last similarity: `0.753226`
- threshold: `0.92`
- failure screenshot: `.d1/runlogs/v2-rpcs3-20260613-smoke6/003-wait_image-failure.png`
- manual screenshot: `.d1/runlogs/v2-rpcs3-20260613-smoke6/current.png`

This is not Tower validation. It does prove that the old 24-frame
pre-character-select `chicken` blocker is resolved and that the next validation
run needs a less brittle character-select detector or an updated v2 reference
image before it can exercise `0x01f8`, Director, launch, activity BAP, and
Tower entry.

Diff checks:

- `tools/diff_bap_traces.py summary` on smoke6 reports one connection with the
  early bootstrap path and no selected-account events.
- `compare --focus conn` against `tower-solo-gold` shows smoke6 now includes
  the early bootstrap `0x7b`, `0x20/0x21`, and `0x15/0x16`, then diverges into
  keepalives where the gold run continues after character selection.
- `diff-of-diffs --focus conn` against the v1 replay and gold confirms the v1
  replay has the later `0x01f8` request/ack and large context-`2` `0x7b`;
  smoke6 did not reach that point because the automation stopped at
  character-select matching.

## RPCS3 smoke: v2-rpcs3-20260613-smoke7

Run directory:

- `.d1/runlogs/v2-rpcs3-20260613-smoke7/`

Change under test: rerun the deterministic Tower flow without the brittle
full-screen screenshot path that blocked smoke6.

Result: the flow reached character selection and selected the Titan, but the
client closed/re-signed and returned to character select after `0xab`.

Diff finding: the selected-character `0x7b` was too large (`24076` bytes) and
contained an extra child, runtime key `60000019d4000001`, from a DB-only seed
item that was not present in the capture-backed Tower inventory.

## RPCS3 smoke: v2-rpcs3-20260613-smoke8

Run directory:

- `.d1/runlogs/v2-rpcs3-20260613-smoke8/`

Change under test: remove the non-capture seeded item and keep the default DB
seed to capture-backed MARSHAL-A `60000019d4484597` and KHVOSTOV
`60000019d4579372`.

Result: selected-character `0x7b` length now matched capture (`23905` bytes),
but the client still closed/re-signed after `0xab`.

Diff finding: byte-level comparison against the v1 replay showed six bytes
different: the resource sequence (`0x62` vs `0x37`) plus five bytes at
payload offsets `0x21d2..0x21d6`.

## RPCS3 smoke: v2-rpcs3-20260613-smoke9

Run directory:

- `.d1/runlogs/v2-rpcs3-20260613-smoke9/`

Changes under test:

- default selected-character resource sequence set to `0x37`
- resource projector stopped doing broad cross-child rewrites when the child
  source kind is unknown
- projector test now requires the default seeded fixture projection to match
  the capture-backed fixture with sequence `0x37`

Result: the flow passed the previous `0xab` failure and reached orbit. It did
not open selected-account/activity BAP and the final screenshot was the orbit
`SET DESTINATION` screen.

Diff finding: the selected-character `0x7b` is exact against
`tower-solo-gold`. The earlier five-byte delta was introduced by the v1 replay
server zeroing bytes, so v2 should not copy that behavior. Remaining mismatch
after orbit was that v2 answered `0x02be`/`0x0068` with compact statuses only
and did not emit the small `0x7b` resource side-effect frames around the
Director transition.

## RPCS3 smoke: v2-rpcs3-20260613-smoke10

Run directory:

- `.d1/runlogs/v2-rpcs3-20260613-smoke10/`

Change under test: first pass at generated-resource side effects for the Tower
Director path.

Result: regression. v2 sent `0x7b ctx=3`, then deferred the second `0x02be`
`0x0b` completion until after ACK-gated resource contexts `4..7`. The client
closed and re-signed.

Sequence comparison against the v1 replay showed the correct order:

- first `0x02be`: `0x7b ctx=3`, then `0x0b`
- second `0x02be`: immediate `0x0b`, then two `0x0c/0x0d` ACKs release
  resource contexts `4..7`
- third `0x02be`: repeat the same compact `0x0b` status as ordinal 2
- `0x20`/`0x12`/`0x0068` then drive the small ctx8 Director resource

## RPCS3 smoke: v2-rpcs3-20260613-smoke11

Run directory:

- `.d1/runlogs/v2-rpcs3-20260613-smoke11/`

Change under test: fix the `0x02be`/ACK resource ordering.

Result: the deterministic flow completed, but the client remained in orbit.
The final screenshot was:

- `.d1/runlogs/v2-rpcs3-20260613-smoke11/046-screenshot.png`

Trace summary:

- `.d1/runlogs/v2-rpcs3-20260613-smoke11/decrypted_bap.jsonl`
- `frames=103`
- one main BAP connection
- no selected-account events
- eight server `0x7b` pushes

Diff result: the post-selected-character flow now matches v1 through the ACK
resource burst and ctx8 resource push. The next structural mismatch is
`0x20`/`0x12` ordering. v2 replied to `0x20` immediately, which caused the
client to send `0x0068` before the `0x12` checkpoint. The v1 replay receives
`0x20` and `0x12` first, then sends `0x21`, ctx8 `0x7b`, and `0x13`.

Follow-up code change: v2 now defers the second `0x20` response after the
ACK-gated resources. When the paired `0x12` arrives, it sends `0x21`, ctx8
`0x7b`, and `0x13` in replay order.

## RPCS3 smokes: v2-rpcs3-20260613-smoke12 and smoke13

Run directories:

- `.d1/runlogs/v2-rpcs3-20260613-smoke12/`
- `.d1/runlogs/v2-rpcs3-20260613-smoke13/`

Change under test: validate the deferred `0x20`/`0x12` ordering.

Result: inconclusive environmental sign-in failure before BAP. Both runs
started from the title screen, pressed through the deterministic flow, and
failed at step 3 waiting for character select. The failure screenshot shows the
generic pre-character-select message:

- "Destiny servers are not available. Dismiss this message to try again."

Evidence:

- both `decrypted_bap.jsonl` files have `frames=0`
- v2 server logs have no SignOn HTTP and no BAP connections
- RPCS3 DNS/connect extraction reported no DNS queries, answers, or connects
- v2 server logs only show Demonware NAT/STUN probes and keepalives

This does not validate or invalidate the deferred `0x20` fix. The next clean
Tower smoke should start from a known-good RPCS3 sign-in state and re-run the
same flow against the current v2 server.

## RPCS3 smoke: v2-rpcs3-20260613-smoke14

Run directory:

- `.d1/runlogs/v2-rpcs3-20260613-smoke14/`

Change under test: rerun the deferred `0x20` validation from a known-good boot
target by explicitly launching:

- `~/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf`

Result: SignOn, local HTTP content, and main BAP were restored. This confirmed
that smoke12/smoke13 were environmental boot-target failures caused by the
default `EBOOT.BIN`, not a v2 protocol regression.

Protocol finding: the client sent `0x20` and `0x12`, and v2 sent `0x21`, but
the writer/resource-load path allowed a client `0x0068` generated request to
interleave before the ctx8 `0x7b` and `0x13` responses. v2 needed to preserve
that multi-packet response as one queued outbound batch.

## RPCS3 smoke: v2-rpcs3-20260613-smoke15

Run directory:

- `.d1/runlogs/v2-rpcs3-20260613-smoke15/`

Change under test: outbound BAP writes now use batched queue entries so related
server responses cannot be interleaved by later client frames.

Result: batching fixed the server-side write interleaving, but the client sent
`0x0068` before the paired `0x12`. v2 answered that `0x0068` immediately, then
later sent the deferred `0x20`/`0x12` batch. The client closed and re-signed.

Follow-up code change: if a Director `0x0068` arrives while a deferred
post-ACK `0x20` is pending, v2 records the request context and ordinal instead
of answering immediately.

## RPCS3 smoke: v2-rpcs3-20260613-smoke16

Run directory:

- `.d1/runlogs/v2-rpcs3-20260613-smoke16/`

Change under test: defer the Director `0x0068` completion until the paired
`0x12` status batch.

Result: the client stayed on the no-peer/gold client-order branch, but v2 sent
the deferred `0x0068` completion after `0x13`. Side-by-side packet order:

- v2: `C 0x20`, `C 0x0068`, `C 0x12`, `S 0x21`, `S 0x7b`,
  `S 0x13`, `S 0x0b token=0x0068`
- gold: `C 0x20`, `C 0x0068`, `C 0x12`, `S 0x21`, `S 0x7b`,
  `S 0x0b token=0x0068`, `S 0x13`

Follow-up code change: `handleStatus12` now appends the pending `0x0068`
completion before the `0x13` status.

## RPCS3 smoke: v2-rpcs3-20260613-smoke17

Run directory:

- `.d1/runlogs/v2-rpcs3-20260613-smoke17/`

Change under test: gold-order Director batch:

- `0x21 ctx=23`
- ctx8 `0x7b`
- `0x0b token=0x0068 ctx=24`
- `0x13 ctx=25`

Result: v2 matched the gold ordering for the deferred
`0x20`/`0x0068`/`0x12` branch and did not disconnect. The deterministic flow
completed, but it did not reach Tower. The screenshots show that pressing
`SET DESTINATION` triggers the black Director load and then returns to orbit;
later scripted launch inputs are occurring on the orbit screen:

- black Director load: `.d1/runlogs/v2-rpcs3-20260613-smoke17/012-wait_image.png`
- orbit after Director return: `.d1/runlogs/v2-rpcs3-20260613-smoke17/021-wait.png`
- final orbit screenshot: `.d1/runlogs/v2-rpcs3-20260613-smoke17/046-screenshot.png`

Trace summary after the run was stopped:

- `.d1/runlogs/v2-rpcs3-20260613-smoke17/decrypted_bap.jsonl`
- `frames=163`
- one main BAP connection
- no selected-account events
- no activity BAP connection
- eight server `0x7b` pushes

The current blocker is after the fixed Director batch. v2 remains in an orbit
keepalive/generated-`0x02be` loop and does not progress to the later gold/v1
`0x12`, `0x2a/0x2b`, `0x10/0x11`, selected-account, or activity phases. The
next diff pass should compare the repeated post-smoke17 `0x02be` request bodies
and statuses against both `tower-solo-gold` and the existing v1 replay server,
using diff-of-diffs to avoid copying v1-only hard-coded substitutions.

## RPCS3 smokes: v2-rpcs3-20260613-smoke18 and smoke19

Run directories:

- `.d1/runlogs/v2-rpcs3-20260613-smoke18/`
- `.d1/runlogs/v2-rpcs3-20260613-smoke19/`

Changes under test:

- add post-Director `0x02be` ctx9/ctx10 map-resource fixtures from
  `tower-solo-gold`
- send those resources before the post-Director `0x02be` ordinal-3 completion
- advance generated sequence state from capture-backed compact statuses

Result: v2 emitted ctx9/ctx10 and the first post-Director `0x02be` completion
in gold shape, but still returned to orbit. Smoke18 exposed an automation
problem: the `SET DESTINATION` image wait accepted the black spinner at
threshold `0.84`. The Tower flow threshold was raised to `0.93`; smoke19 then
waited for the actual orbit `SET DESTINATION` prompt before continuing.

Diff finding: after the ctx9/ctx10 fix, the next blocker was Director
`0x2a/0x2b` subtype 4. v2 answered with the compact fallback response, while
gold sends a 189-byte selection-state response:

- `00 c8 08 04 10 <token> 22 ab 01 <171-byte selection state>`

## RPCS3 smoke: v2-rpcs3-20260613-smoke20

Run directory:

- `.d1/runlogs/v2-rpcs3-20260613-smoke20/`

Change under test: capture-backed subtype-4 `0x2b` Director selection fixture
from `tower-solo-gold` frame order 227, with live raw-varint token rewrite.

Result: v2 progressed past the prior Director blocker, sent `0x10/0x11`,
opened the activity BAP connection, and sent the selected-account setup burst.
The run still ended in orbit with an `elderberry` dialog.

Diff finding: activity conn1 stopped after the initial selected-account
`0x08 kind=0x03` setup and four `0x09` setup rows. v2 was sending all setup
rows on the client request context; gold sends contexts `0,1,2,3`.

## RPCS3 smoke: v2-rpcs3-20260613-smoke22

Run directory:

- `.d1/runlogs/v2-rpcs3-20260613-smoke22/`

Change under test: selected-account fixture rows now preserve captured response
contexts instead of using the live request context.

Result: setup response contexts matched gold, but conn1 still stopped after the
setup burst and the client returned to the long main-connection retry path.

Diff finding: context was necessary but not sufficient. v2 was still doing only
service-token rewrite inside selected-account setup rows. The v1 replay has
setup request-span and derived-value rewrites for join-result, sensor-auth, and
replicate-membership rows.

## RPCS3 smoke: v2-rpcs3-20260613-smoke23

Run directory:

- `.d1/runlogs/v2-rpcs3-20260613-smoke23/`

Change under test: selected-account setup responses now rewrite:

- the envelope service token
- the six-byte service-token suffix inside response bodies
- known live setup request spans at body offsets `+0x04`, `+0x0b`, `+0x18`,
  `+0x30`, and `+0xd1`
- setup-derived packed values for response kinds `0x05` and `0x0b`

Result: major progress. Activity conn1 advanced from one selected-account
request to 31 requests during the scripted flow, then to 91 requests and 100
responses after an additional 60 seconds. The final screenshot was long
flight/loading, not the previous `elderberry` dialog:

- `.d1/runlogs/v2-rpcs3-20260613-smoke23/extra-60s.png`

Current blocker: v2 remains in a long flight/loading state and repeated
selected-account keepalive `0x0f` traffic. Gold continues into `0x24`, `0x06`,
and later large selected-account state bursts. The next step is to decode or
fixture the missing selected-account state branch rather than adding more
generic keepalive fallback rows.

## RPCS3 smoke: v2-rpcs3-20260613-smoke24

Run directory:

- `.d1/runlogs/v2-rpcs3-20260613-smoke24/`

Change under test: late selected-account `SAActivityClientKeepaliveRequest`
ordinals now suppress fallback responses after ordinal 6. This avoids
fabricating compact `0x09` statuses for the unknown late keepalive phase.

Result: the deterministic Tower flow still selected Titan, reached Director,
launched Tower, opened activity BAP, and advanced activity conn1 through the
selected-account phase. The scripted final screenshot was still long flight:

- `.d1/runlogs/v2-rpcs3-20260613-smoke24/046-screenshot.png`

After an extra 60 seconds, the client returned to orbit with `baboon`:

- `.d1/runlogs/v2-rpcs3-20260613-smoke24/extra-60s.png`

Trace summary after the extra wait:

- `.d1/runlogs/v2-rpcs3-20260613-smoke24/decrypted_bap.jsonl`
- `frames=237`
- `conn0: frames=107`
- `conn1: frames=130`
- `conn1 selected_events=59`
- `conn1 selected_client_kinds(32): 03 11 25 0c 0d 15 25 0f 0f 0f 0f 0f 25 13 15 0f 0f 15 0f 0f 15 0f 0f 0f 0f 0f 0f 0f 0f 0f 0f 15`

Current blocker: suppressing late keepalive fallback rows changed the failure
from indefinite fabricated keepalive responses to activity connection closure
and `baboon`. The next useful diff is the selected-account state branch after
the early `0x0f` keepalives, where gold continues into `0x24`, `0x06`, and
larger state bursts.

## RPCS3 smoke: v2-rpcs3-20260613-smoke25

Run directory:

- `.d1/runlogs/v2-rpcs3-20260613-smoke25/`

Changes under test:

- selected-account setup responses now mirror RPCS3's live zero-identity span
  at setup body `+0x10`
- selected-account peer-reservation probe kinds `0x0c` and `0x0d` suppress
  fallback responses instead of receiving fabricated compact `0x09 kind=0x05`
  rows

Result: smoke25 still selected Titan, reached Director, launched Tower, opened
activity BAP, and reached the black loading spinner at the scripted final
screenshot:

- `.d1/runlogs/v2-rpcs3-20260613-smoke25/046-screenshot.png`

After an extra 60 seconds, the client returned to orbit with `baboon`:

- `.d1/runlogs/v2-rpcs3-20260613-smoke25/extra-60s.png`

Trace summary after the extra wait:

- `.d1/runlogs/v2-rpcs3-20260613-smoke25/decrypted_bap.jsonl`
- `frames=245`
- `conn0: frames=111`
- `conn1: frames=134`
- `conn1 selected_events=57`
- `conn1 selected_client_kinds(32): 03 11 25 0c 0d 15 25 0f 0f 0f 0f 0f 25 13 15 0f 0f 15 0f 0f 15 0f 0f 0f 0f 0f 0f 0f 0f 0f 0f 15`

Diff finding: the non-gold fallback `0x09` rows after selected-account
`0x0c`/`0x0d` are gone, and byte diff confirms the setup response body now
uses zeroes where the captured hardware setup had identity material
`00248d7586d40000`. The client still sends the `0x0c`/`0x0d` probe branch
before the first auth-update/heartbeat pair and does not induce gold's `0x30`,
`0x24`, or `0x06` branch. This keeps the blocker at selected-account state
generation rather than simple fallback suppression.

## RPCS3 smoke: v2-rpcs3-20260613-smoke26

Run directory:

- `.d1/runlogs/v2-rpcs3-20260613-smoke26/`

Changes under test:

- selected-account setup response rewriting now carries the live zero-identity
  tail span from setup body `+0xe0`
- later heartbeat/status selected-account rows receive the same setup-derived
  identity rewrites, including packed-bit occurrences copied from v1 behavior

Result: the smoke25 peer-reservation probe branch was resolved. The conn1
selected-account kind sequence no longer sends `0x0c`/`0x0d` immediately after
the `03 11 25` prefix. The first `0x25` heartbeat/status response became:

- `S>C 0x09 kind=0x05 len=115`
- payload hash prefix `5010fba60050`, matching the v1 zero-identity response

The scripted screenshots advanced beyond the old `baboon`/retry point:

- `.d1/runlogs/v2-rpcs3-20260613-smoke26/042-screenshot.png`: ship in flight
- `.d1/runlogs/v2-rpcs3-20260613-smoke26/044-screenshot.png`: ship close to
  Earth/black geometry
- `.d1/runlogs/v2-rpcs3-20260613-smoke26/046-screenshot.png`: Tower Plaza
  title/loading dark screen

This still was not a Tower validation. The run opened a retry activity
connection and did not prove a stable in-world Tower HUD/radar state.

## RPCS3 smoke: v2-rpcs3-20260613-smoke27

Run directory:

- `.d1/runlogs/v2-rpcs3-20260613-smoke27/`

Change under test: selected-account `SAClientAuthoritativeDataUpdate` fixture
selection is now request-shape aware. The extra RPCS3/local zero-identity
`0x15` request with body length 10 is treated as retail-silent, which shifts
later response fixtures onto the gold/v1 branch:

- ordinal 2, len 10: no fixture and suppress response
- ordinal 3, len 13: `SAFixtureTowerSoloAuthUpdateTwo`
- ordinal 4, len 2: `SAFixtureTowerSoloAuthUpdate3`
- ordinal 5, len 22: `SAFixtureTowerSoloAuthUpdate4`

Result: v2 no longer emits the bogus early response to the extra local
`0x15` len-10 request. The selected-account sequence now continues through:

- `... 25 24 13 15 24 15 24 ...`
- later high-ordinal `0x06` activity/session bursts

Trace summary after the run:

- `.d1/runlogs/v2-rpcs3-20260613-smoke27/decrypted_bap.jsonl`
- `frames=303`
- `conn0: frames=107`
- `conn1: frames=196`
- `conn1 selected_events=148`
- selected-client prefix:
  `03 11 25 15 25 15 0f 0f 0f 0f 0f 25 24 13 15 24 15 24 ...`

The valid final scripted screenshot was still long flight, and RPCS3 exited
after the extra wait. The attempted `extra-60s.png` captured the desktop after
emulator exit and should be ignored. Server logs show the main and activity BAP
sessions closing at `22:41:06`.

Diff findings:

- smoke27 matches v1's `0x15` body-length sequence:
  `[13:2 155:1 10:1 2:1 22:1]`
- the early extra `0x15` len-10 request now has no response, avoiding the
  smoke26 branch regression
- v1 has several early launch-tail `0x7b` rows that gold does not require in
  that location; keep treating those as suspected replay artifacts until
  decoded or proven necessary
- v2 still logs many high-ordinal selected-account requests with no captured
  response, especially `0x06`, `0x0f`, `0x12`, and `0x24`

Current blocker: v2 now reaches the later selected-account activity branch, but
does not generate enough semantic activity/session state to hold the client
through Tower entry. The next work should decode or fixture the high-ordinal
selected-account `0x06` bursts and related keepalive/incident/high-water rows,
using packet-ID diffs, byte diffs, and diff-of-diffs against v1 replay and
gold.

## RPCS3 smoke: v2-rpcs3-20260613-smoke28

Run directory:

- `.d1/runlogs/v2-rpcs3-20260613-smoke28/`

Change under test: selected-account kind `0x06` response fixtures are now
chosen by request content before falling back to kind+ordinal. Short `0x06`
rows ignore the live service token/trailer and require exact body content.
Large no-peer rows accept the known 900..960-byte body range, compatible
`0x08`/`0x10`/`0x20` trailer classes, and a stable first 128 body bytes. The
fixture loader is cached so these content lookups do not rescan the capture
JSONL on every activity poll.

Result: the deterministic flow completed its input script and launched into
the Tower flight/loading path, but did not reach a stable Tower HUD:

- `.d1/runlogs/v2-rpcs3-20260613-smoke28/042-screenshot.png`: ship in flight
- `.d1/runlogs/v2-rpcs3-20260613-smoke28/044-screenshot.png`: ship near Earth
  with black geometry
- `.d1/runlogs/v2-rpcs3-20260613-smoke28/046-screenshot.png`: black loading
  screen/spinner, not Tower HUD

Final trace summary after RPCS3 and the v2 server were stopped:

- `.d1/runlogs/v2-rpcs3-20260613-smoke28/decrypted_bap.jsonl`
- `frames=413`
- `conn0: frames=107`
- `conn1: frames=244`, `selected_events=178`
- `conn2: frames=40`, retry activity connection after black loading
- `conn3: frames=22`, second retry activity connection
- conn1 selected-client prefix:
  `03 11 25 15 25 15 0f 0f 0f 0f 0f 25 24 13 15 24 15 24 ...`

Diff findings:

- Smoke28 vs smoke27 stayed on the same early selected-account branch, but the
  trace now records more of the post-launch/retry behavior.
- Smoke28 vs the v1 replay and `tower-solo-gold` shows the next early
  v2-specific divergence is still the missing `0x30` request and matching
  `0x09 kind=0x12` response. Gold has `... 25 30 ...`; v1 replay has the
  `0x30`/`0x12` pair even though it also has an extra local `0x15`; smoke28
  still has `... 25 15 0f ...`.
- `tools/diff_bap_traces.py diff-of-diffs` marks gold events 18/19
  (`C>S 0x08 kind=0x30` and `S>C 0x09 kind=0x12`) as exact in the v1 replay
  and replaced/missing in v2.
- Later selected-account cadence and response sizes still diverge heavily,
  especially around high-ordinal `0x06`, `0x0f`, `0x12`, `0x24`, and retry
  selected-account rows.

Current blocker: content-keyed `0x06` dispatch is useful, but not sufficient.
The next target should be the early `0x30`/`0x12` selected-account branch and
the later semantic activity state rows, while continuing to treat v1-only
launch-tail `0x7b` rows as suspected replay artifacts until decoded or proven
necessary.

## RPCS3 smoke: v2-rpcs3-20260613-smoke29

Run directory:

- `.d1/runlogs/v2-rpcs3-20260613-smoke29/`

Change under test: the default SQLite seed now uses the current
`tower-solo-gold` selected-account service token:

- `0000f1376a2dc728`

This avoids starting new v2 databases with a stale selected-account token from
older character-select/replay work.

Result: the deterministic Tower flow selected Titan, launched Tower, and kept
the activity selected-account connection alive longer than smoke28, but still
did not reach a stable Tower HUD. The scripted final screenshot remained
flight/loading geometry:

- `.d1/runlogs/v2-rpcs3-20260613-smoke29/046-screenshot.png`

Trace summary:

- `.d1/runlogs/v2-rpcs3-20260613-smoke29/decrypted_bap.jsonl`
- `frames=314`
- `conn0: frames=105`
- `conn1: frames=209`, `selected_events=161`
- conn1 selected-client prefix:
  `03 11 25 15 25 0f 0f 0f 0f 0f 25 24 13 15 24 15 24 ...`

Diff finding: the service-token seed cleanup is correct to keep, but it did
not resolve the early branch mismatch. v2 still did not emit the gold/v1
selected-account client `0x30` request and therefore still lacked the matching
`0x09 kind=0x12` refresh response.

## RPCS3 smoke: v2-rpcs3-20260613-smoke30

Run directory:

- `.d1/runlogs/v2-rpcs3-20260613-smoke30/`

Change under test: provisional pre-refresh diagnostic handling. After the
second selected-account heartbeat fixture, if RPCS3 polls with the first
`SAActivityClientKeepaliveRequest` (`0x0f`) where gold/v1 would send
`SARefreshInspirations` (`0x30`), v2 sends the captured
`SAFixtureTowerSoloRefresh30` response and decrements the keepalive ordinal so
the next real keepalive still maps to the first keepalive fixture.

Result: the response was well-formed and landed in the trace, but it did not
make the client switch to the gold/v1 branch. The scripted final screenshot was
still a dark loading/geometry state, not Tower HUD:

- `.d1/runlogs/v2-rpcs3-20260613-smoke30/046-screenshot.png`

Trace summary:

- `.d1/runlogs/v2-rpcs3-20260613-smoke30/decrypted_bap.jsonl`
- `frames=254`
- `conn0: frames=111`
- `conn1: frames=143`, `selected_events=111`
- conn1 selected-client prefix:
  `03 11 25 15 25 0f 0f 0f 0f 0f 25 24 13 15 24 15 24 ...`

Early selected-account sequence of interest:

- `C>S 0x08 kind=0x25` heartbeat two
- `C>S 0x08 kind=0x0f` first keepalive poll
- `S>C 0x09 kind=0x12 ctx=13 len=62`
- next `C>S 0x08 kind=0x0f` then receives the normal first keepalive fixture

Diff findings:

- `tools/diff_bap_traces.py compare --focus selected` now reports
  `resp:0x12` body0/body_len equal between v2 and `tower-solo-gold`.
- The first structural selected-account divergence remains client-side:
  candidate `C>S kind=0x0f` replaces gold `C>S kind=0x30`.
- `diff-of-diffs` against the v1 replay still marks gold's `0x30` as exact in
  v1 and candidate-missing in v2, while the later selected-account cadence
  continues to diverge around high-ordinal `0x06`, `0x0f`, `0x12`, and `0x24`
  rows.

Conclusion: the missing `0x12` response is not the root cause by itself. The
next target should be the setup/client-state fields that make RPCS3 decide
whether to emit `0x30` versus repeated `0x0f` polls.

## Post-smoke30 cleanup and analyzer update

The smoke30 pre-refresh handler was removed from the default v2
selected-account path after the negative result above. It was useful as a
diagnostic, but it was not a proper request/response rule: a keepalive
`0x0f` should not normally consume or receive the refresh `0x30` fixture.

`tools/analyze_selected_account.py` now accepts `--live-jsonl`, which treats
the first JSONL input as the live run side during `--compare`. This makes the
new v2 aggregate BAP traces directly usable for selected-account comparison
without relying on a text server log.

Validation command:

```sh
python3 tools/analyze_selected_account.py \
  .d1/runlogs/v2-rpcs3-20260613-smoke30/decrypted_bap.jsonl \
  captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl \
  .d1/runlogs/rpcs3-tower-20260610-live06-arm-signon8443/decrypted_bap.jsonl \
  --live-jsonl \
  --compare \
  --events \
  --limit 32
```

Key analyzer output:

- v2 conn1 selected-account prefix:
  `03 11 25 15 25 0f 0f 0f ...`
- `tower-solo-gold` prefix:
  `03 11 25 15 25 30 0f ...`
- v1 replay prefix:
  `03 11 25 15 25 15 30 0f ...`
- The direct comparison reports exact request-kind prefix `5` and shape prefix
  `3` for v2 conn1 against both gold and the v1 replay.

The full activity-connection table also showed that there are no hidden
non-selected-account activity frames before the branch. The server-controlled
selected-account response order through heartbeat two is the same as v1/gold;
the remaining divergence is the client-generated branch after those responses.

## Verification

After the latest code changes, these checks passed:

- `go test ./v2/internal/bap -run 'TestSelectedAccount(Kind06FixtureLookupUsesContent|LargeKind06FixtureLookupUsesStablePrefix|AuthUpdateShiftedRPCS3Branch|NoResponseSemantics|FixtureKindOrdinalCoverage|SetupRewriteAppliesToLaterHeartbeatStatus)' -count=1`
- `go test ./v2/internal/bap`
- `go test ./v2/...`
- `go test ./...`
- `python3 -m py_compile tools/diff_bap_traces.py tools/analyze_selected_account.py`
- `python3 tools/analyze_selected_account.py .d1/runlogs/v2-rpcs3-20260613-smoke30/decrypted_bap.jsonl captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl .d1/runlogs/rpcs3-tower-20260610-live06-arm-signon8443/decrypted_bap.jsonl --live-jsonl --compare --events --limit 32`

## RPCS3 smoke: v2-rpcs3-20260613-smoke31

Run directory:

- `.d1/runlogs/v2-rpcs3-20260613-smoke31/`

Change under test: v2's default service-select locator now matches the current
`tower-solo-gold` and v1 replay `0x07` locator:

- `Mon_06082026_200752_567300@x64@tiger.service@N15C04VM0431`

This replaced the older May 26 locator:

- `TUE_05262026_220846_351216@x64@tiger.service@N15C03VM0332`

Verification before the code change showed the mismatch directly:

- gold and v1 replay `0x07`: `Mon_06082026_200752_567300@x64@tiger.service@N15C04VM0431`
- smoke30 v2 `0x07`: `TUE_05262026_220846_351216@x64@tiger.service@N15C03VM0332`

Result: partial progress, not Tower HUD. The deterministic Tower YAML flow
completed and captured screenshots through 45 seconds after launch. The final
review screenshot was black loading with spinner:

- `.d1/runlogs/v2-rpcs3-20260613-smoke31/046-screenshot.png`

Trace summary:

- `.d1/runlogs/v2-rpcs3-20260613-smoke31/decrypted_bap.jsonl`
- two BAP connections: main `127.0.0.1:10000` and activity
  `127.0.0.1:30001`
- activity conn1 had 100 frames, including 56 selected-account requests and
  38 selected-account responses

Early selected-account comparison:

- smoke31 v2 prefix:
  `03 11 25 15 25 15 0f 0f 0f 0f 0f 25 24 13 15 24 15 24 0f 0f`
- `tower-solo-gold` prefix:
  `03 11 25 15 25 30 0f 0f 0f 25 24 13 15 24 15 24 0f 0f`
- v1 replay prefix:
  `03 11 25 15 25 15 30 0f 0f 0f 0f 0f 25 24 13 15 24 15 24 0f`

The locator fix therefore moved v2 from smoke30's
`03 11 25 15 25 0f ...` branch to the v1-style
`03 11 25 15 25 15 ...` branch. It still did not produce the following client
`0x30`, and v2 then entered repeated `0x0f` polling plus later high-ordinal
`0x06`/state traffic before the client closed the activity session.

Commands/checks run after the locator fix:

- `go test ./v2/internal/bap`
- `go test ./v2/...`
- `go test ./...`
- `python3 -m py_compile tools/analyze_selected_account.py tools/diff_bap_traces.py`
- `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir .d1/runlogs/v2-rpcs3-20260613-smoke31`
- `python3 tools/analyze_selected_account.py .d1/runlogs/v2-rpcs3-20260613-smoke31/decrypted_bap.jsonl --events --limit 30`
- `python3 tools/analyze_selected_account.py .d1/runlogs/v2-rpcs3-20260613-smoke31/decrypted_bap.jsonl captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl .d1/runlogs/rpcs3-tower-20260610-live06-arm-signon8443/decrypted_bap.jsonl --live-jsonl --compare --limit 20`
- `uv run tools/rpcs3ctl.py status`

RPCS3 and the v2 server were stopped after the run. The final RPCS3 status
reported no running emulator process.

## RPCS3 smoke: v2-rpcs3-20260613-smoke32

Run directory:

- `.d1/runlogs/v2-rpcs3-20260613-smoke32/`

Change under test: v2 now sends the missing main-session activity-prep
resource batch from `tower-solo-gold` when activity selected-account heartbeat
two lands. The pushed `0x7b` resources are:

- frame order `302`, ctx `11`, len `44`, sha `37ac9858bfa2`
- frame order `303`, ctx `12`, len `89`, sha `22f3ec24f7b8`
- frame order `305`, ctx `13`, len `71`, sha `af8c5d3040d0`
- frame order `307`, ctx `14`, len `49`, sha `20552b8e2cd0`

Result: partial progress, not Tower HUD. The deterministic Tower YAML flow
completed, the final trace had 3 BAP connections and 372 frames, and the final
screenshot remained black loading with spinner:

- `.d1/runlogs/v2-rpcs3-20260613-smoke32/046-screenshot.png`

The important protocol result is that the early selected-account branch is now
fixed. The live activity prefix includes the v1 branch:

- smoke32 v2 prefix:
  `03 11 25 15 25 15 30 0f 0f 0f 0f 0f 25 24 13 15 24 15 24 0f 0f`

The `0x30` appears at selected-account event index `006`, context `9`, and the
server response is the expected captured `0x09 kind=0x12` row:

- `S>C 0x09 kind=0x12 len=62 sha=1c525f39ee26`

Selected-account comparison against the v1 replay now reports an exact prefix
through the early `0x30`/`0x12` branch. At a wider comparison limit the next
v2-vs-v1 mismatch is later in the activity burst:

- v2: `... 11 15 06 06 06 06 24 ...`
- v1 replay: `... 11 15 06 06 24 06 ...`

The next target should therefore be late selected-account `0x06` semantic
matching and missing/suppressed responses around the first mismatch after
`... 11 15 06 06 ...`. The retry activity session still indicates the client
does not accept the current late activity state as a stable Tower entry.

Commands/checks run after the activity-prep resource change:

- `go test ./v2/internal/bap -run 'Test(LoadGeneratedResourceSideEffectFixtures|ActivityPrepResourcePushTargetsMainSessionOnce|StreamingSessionFakeClientFlow)' -count=1`
- `go test ./v2/...`
- `go test ./...`
- `python3 -m py_compile tools/analyze_selected_account.py tools/diff_bap_traces.py`
- `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir .d1/runlogs/v2-rpcs3-20260613-smoke32`
- `python3 tools/analyze_selected_account.py .d1/runlogs/v2-rpcs3-20260613-smoke32/decrypted_bap.jsonl --events --limit 36`
- `python3 tools/analyze_selected_account.py .d1/runlogs/v2-rpcs3-20260613-smoke32/decrypted_bap.jsonl .d1/runlogs/rpcs3-tower-20260610-live06-arm-signon8443/decrypted_bap.jsonl captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl --live-jsonl --compare --limit 48`
- `uv run tools/rpcs3ctl.py status`

RPCS3 and the v2 server were stopped after the run. The final RPCS3 status
reported no running emulator process.

## RPCS3 smoke: v2-rpcs3-20260613-smoke33

Run directory:

- `.d1/runlogs/v2-rpcs3-20260613-smoke33/`

Change under test: shift the fourth selected-account keepalive fixture from raw
keepalive ordinal 4 to the live RPCS3/v1 branch ordinal 6. The earlier ordinal
4 slot is now treated as retail-silent.

Result: partial progress, not Tower HUD. The deterministic Tower YAML flow
completed and the final screenshot remained black loading with spinner:

- `.d1/runlogs/v2-rpcs3-20260613-smoke33/046-screenshot.png`

Trace summary:

- `.d1/runlogs/v2-rpcs3-20260613-smoke33/decrypted_bap.jsonl`
- `frames=309`
- `conn0: frames=107`
- `conn1: frames=202`, `selected_events=150`
- selected-client prefix:
  `03 11 25 15 25 30 0f 0f 0f 0f 0f 25 24 13 15 24 15 24 0f 0f`

Diff finding: the first post-`0x30` response-cadence divergence from smoke32
was the wrong-timed keepalive-four response. With the fixture shifted to
ordinal 6, the early extra `0x0f` slot no longer receives the captured
`0x09 kind=0x05 len=22` row. The branch improves to:

- smoke33 v2: `... 11 15 06 06 06 24 ...`
- v1/gold: the next comparable request after the large `0x06` response burst
  is `0x24`

The remaining mismatch is therefore not the early `0x30`/`0x12` branch or the
keepalive-four response. v2 still sends one extra `0x06` before the expected
`0x24`, then eventually falls into black loading/retry behavior.

## RPCS3 smoke: v2-rpcs3-20260613-smoke34

Run directory:

- `.d1/runlogs/v2-rpcs3-20260613-smoke34/`

Change under test: broad per-session one-shot suppression for content-keyed
selected-account `0x06` fixtures. The goal was to prevent duplicate fixture
responses when the live branch reuses similar `0x06` bodies.

Result: regression, not Tower HUD. The deterministic Tower YAML flow completed
and the final screenshot remained black loading with spinner:

- `.d1/runlogs/v2-rpcs3-20260613-smoke34/046-screenshot.png`

Trace summary:

- `.d1/runlogs/v2-rpcs3-20260613-smoke34/decrypted_bap.jsonl`
- `frames=271`
- `conn0: frames=109`
- `conn1: frames=162`, `selected_events=120`
- selected-client prefix:
  `03 11 25 15 25 30 0f 0f 0f 0f 0f 25 24 13 15 24 15 24 0f 0f`

The one-shot rule shortened the selected-account stream and made the first
large-`0x06` mismatch worse:

- smoke33 v2: `... 11 15 06 06 06 24 ...`
- smoke34 v2: `... 11 15 06 06 06 06 24 ...`

Conclusion: broad fixture-consumption suppression is not a valid semantic rule.
Some repeated content-keyed `0x06` fixture matches still carry state the live
branch expects. The experiment was reverted; future work should use stronger
phase-aware fixture selection or decoded state generation instead of a generic
one-shot guard.

Commands/checks run after reverting the rejected one-shot experiment:

- `go test ./v2/internal/bap -run 'TestSelectedAccount(KeepaliveShiftedRPCS3Branch|NoResponseSemantics|FixtureKindOrdinalCoverage|AuthUpdateShiftedRPCS3Branch)' -count=1`
- `go test ./v2/...`
- `go test ./...`
- `python3 -m py_compile tools/analyze_selected_account.py tools/diff_bap_traces.py`

## RPCS3 smoke: v2-rpcs3-20260613-smoke35

Run directory:

- `.d1/runlogs/v2-rpcs3-20260613-smoke35/`

Change under test: selected-account kind `0x06` fixtures are now
content-gated only. A live `0x06` request body must match the named fixture
content; otherwise v2 suppresses the response instead of falling back to an
ordinal fixture captured for a different request body.

Code/test checks before the smoke:

- `go test ./v2/internal/bap -run 'TestSelectedAccount(Kind06FixtureLookupUsesContent|Kind06FixtureLookupDoesNotFallbackByOrdinal|LargeKind06FixtureLookupUsesStablePrefix|KeepaliveShiftedRPCS3Branch|NoResponseSemantics|FixtureKindOrdinalCoverage|AuthUpdateShiftedRPCS3Branch)' -count=1`
- `go test ./v2/...`
- `go test ./...`
- `python3 -m py_compile tools/analyze_selected_account.py tools/diff_bap_traces.py`

Result: partial progress, not Tower HUD. The deterministic Tower YAML flow
completed, and the final scripted screenshot reached the Tower Plaza
title/loading screen with partial geometry:

- `.d1/runlogs/v2-rpcs3-20260613-smoke35/046-screenshot.png`

After an extra 60-second wait, the client returned to orbit with:

- `ERROR Removed from the game world`
- `error code: baboon`
- `.d1/runlogs/v2-rpcs3-20260613-smoke35/extra-60s.png`

Final trace summary after the extra wait:

- `.d1/runlogs/v2-rpcs3-20260613-smoke35/decrypted_bap.jsonl`
- `frames=445`
- `conn0: frames=109 selected_events=0`
- `conn1: frames=207 selected_events=147`
- `conn2: frames=42 selected_events=24`
- `conn3: frames=39 selected_events=23`
- `conn4: frames=48 selected_events=11`

The activity connection stayed long and no longer received broad
ordinal-mismatched `0x06` response rows. The response count dropped in the
expected direction compared with smoke33, and the run reached Tower Plaza
loading instead of remaining on black spinner.

Diff finding: content-gating intentionally removes the earlier misattached
gold response after a post-burst mismatched `0x06` body. The next useful
comparison target is no longer a generic duplicate-fixture rule; it is the
later selected-account phase around gold's `0x06 decl=110 -> 0x09 kind=0x05
len=63` response and the subsequent Tower Plaza terminal/baboon rows.

Conclusion: keep content-gated `0x06` dispatch with unmatched requests silent.
The next work should be phase-aware selected-account/activity state generation
or a more precise named fixture boundary for the late Tower Plaza path.

## Selected-account a002/621094 matcher

Diffing smoke35 against `tower-solo-gold` and the v1 replay identified a late
Tower Plaza candidate near gold's selected-account context 28:

- gold: kind `0x06`, declared body length `110`, trailer `00000008`, response
  `0x09 kind=0x05 len=63`
- smoke35: kind `0x06`, declared body length `116`, trailer `00000040`, same
  25-byte `a002/621094` body prefix, no response

v2 now includes a narrow content-family matcher for this one family. It maps
the captured 110-byte/trailer-`00000008` fixture to a live
116-byte/trailer-`00000040` request only when the stable 25-byte header matches.
This keeps the content-gated rule intact and does not reintroduce ordinal
fallback for arbitrary kind-`0x06` traffic.

Code/test checks:

- `go test ./v2/internal/bap -run 'TestSelectedAccount(Kind06FixtureLookupUsesContent|Kind06FixtureLookupDoesNotFallbackByOrdinal|Kind06A002FamilyUsesStableHeader|LargeKind06FixtureLookupUsesStablePrefix|KeepaliveShiftedRPCS3Branch|NoResponseSemantics|FixtureKindOrdinalCoverage|AuthUpdateShiftedRPCS3Branch)' -count=1`
- `go test ./v2/...`
- `python3 -m py_compile tools/analyze_selected_account.py tools/diff_bap_traces.py`
- `go test ./...`

## RPCS3 smoke: v2-rpcs3-20260613-smoke36

Run directory:

- `.d1/runlogs/v2-rpcs3-20260613-smoke36/`

Result: invalid protocol evidence. The first attempt hit a missing window
bounds issue, and the retry with `--full-screen` hit shader-preload/title
timing and region mismatch problems. The run produced zero BAP frames:

- `.d1/runlogs/v2-rpcs3-20260613-smoke36/decrypted_bap.jsonl`: `frames=0`

Do not use smoke36 for packet or state conclusions.

## RPCS3 smoke: v2-rpcs3-20260613-smoke37

Run directory:

- `.d1/runlogs/v2-rpcs3-20260613-smoke37/`

Result: valid deterministic Tower flow, not Tower HUD. The flow completed all
46 scripted steps and reached the launch/loading path, but the final scripted
screenshot stayed black loading with spinner:

- `.d1/runlogs/v2-rpcs3-20260613-smoke37/046-screenshot.png`

After an extra 60-second wait, the client was still black loading with a
geometric spinner rather than a stable Tower HUD:

- `.d1/runlogs/v2-rpcs3-20260613-smoke37/extra-60s.png`

Final trace summary after the extra wait:

- `.d1/runlogs/v2-rpcs3-20260613-smoke37/decrypted_bap.jsonl`
- `frames=413`
- `conn0: frames=111 selected_events=0`
- `conn1: frames=204 selected_events=146`
- `conn2: frames=42 selected_events=24`
- `conn3: frames=40 selected_events=24`
- `conn4: frames=16 selected_events=10`

Selected-account diff finding: smoke37 did not emit the live 116-byte
`a002/621094` kind-`0x06` body seen in smoke35, so the new matcher was not
exercised. Instead it followed a v1-like late branch around the first large
kind-`0x06` response:

- `... 11 15 06 06 06 24 06 ...`

Representative rows:

- `ctx=33 kind=06 decl=950 sha=2f7da912114d` with response
  `0x0b/38 0x01/302 0x02/5`
- `ctx=34 kind=06 decl=78 sha=9f19f948ee48` with no response
- `ctx=35 kind=24`
- `ctx=36 kind=06 decl=108 sha=33a3867e4f30` with no response
- `ctx=37 kind=06 decl=115 sha=731986dc0f1e` with no response

Conclusion: the a002/621094 matcher is still useful for the smoke35-like live
branch, but it is not enough. The current blocker is late selected-account
branch variance and response generation/rewriting around large kind-`0x06`
state, follow-up `0x05`/`0x0b` rows, and retry activity sessions.

## Selected-account late poll status guard

Time: 2026-06-13 01:29 PDT

Diffing smoke37 against the v1 Tower replay showed that v2 still suppresses
all selected-account `0x0f` keepalive ordinals after ordinal 6, even after the
activity side has crossed late world-state response bursts. The old replay
server has several cursor-specific paths that answer these late polls with the
minimal status row instead of starving the selected-account/activity stream.

v2 now models only the narrow piece that is defensible without importing the
replay cursor:

- after a selected-account response burst includes a `0x0b` row with the known
  1691-byte Tower world-state body, the session enables a late-poll status
  phase flag
- later otherwise-suppressed `0x0f` keepalive requests receive minimal
  `0x05/6` status (`000000001580`)
- before that phase flag, late keepalive suppression remains unchanged
- the rule is gated by response shape, not by ordinal fallback or broad
  request-kind widening

Code changes:

- `v2/internal/bap/server.go`: added the per-session late-poll phase flag,
  minimal selected-account status helper, and response-burst note path.
- `v2/internal/bap/fixtures_test.go`: added
  `TestSelectedAccountLatePollStatusGate`.
- `v2/IMPLEMENTATION_PLAN.md` and `notes/bap-packet-map.md`: documented the
  behavior and kept the Tower blocker open pending RPCS3 validation.

Checks:

- `go test ./v2/internal/bap -run 'TestSelectedAccount(LatePollStatusGate|NoResponseSemantics|KeepaliveShiftedRPCS3Branch|Kind06A002FamilyUsesStableHeader|Kind06FixtureLookupUsesContent|Kind06FixtureLookupDoesNotFallbackByOrdinal)' -count=1`
- `go test ./v2/...`

Next validation: run another deterministic RPCS3 Tower smoke against v2 and
compare the selected-account packet sequence/diffs against smoke37, v1 replay,
and `tower-solo-gold`.

## RPCS3 smoke attempts after late-poll guard

Time: 2026-06-13 01:51 PDT

Server command shape for both attempts:

- `go run ./v2/cmd/d1-v2-server serve -db .d1/v2/server.sqlite -http 127.0.0.1:8080 -https 127.0.0.1:8443 -cert .d1/certs/capture-local/signon-wildcard.crt -key .d1/certs/capture-local/signon-wildcard.key -bap-main 127.0.0.1:10000 -bap-activity 127.0.0.1:30001 -stun 127.0.0.2:3478,127.0.0.2:3074 -world-udp 127.0.0.1:3074 -content-base-url http://127.0.0.1:8080/retail/v1 -trace-dir <run-dir> -seed tower-solo-gold`

`v2-rpcs3-20260613-smoke38`:

- Run directory: `.d1/runlogs/v2-rpcs3-20260613-smoke38/`
- First `tools/rpcs3ctl.py flow` attempt failed immediately because RPCS3
  window bounds were unavailable.
- Retried with `--full-screen` against the default game boot path. The client
  stayed on CONNECTING and the server saw only STUN/NAT traffic.
- Trace summary:
  - `.d1/runlogs/v2-rpcs3-20260613-smoke38/decrypted_bap.jsonl`
  - `frames=0`
- Verdict: invalid protocol evidence; do not use for late-poll conclusions.

`v2-rpcs3-20260613-smoke39`:

- Run directory: `.d1/runlogs/v2-rpcs3-20260613-smoke39/`
- Boot path:
  `/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf`
- SignOn, content manifest, and main BAP succeeded. The client reached visible
  character select.
- The standard YAML flow stayed stuck at the character-select image gate under
  full-screen capture. A local continuation file was written at
  `.d1/runlogs/v2-rpcs3-20260613-smoke39/continue_from_charselect.yml`, but the
  continuation and later explicit remote-pad/keyboard attempts did not select
  the Titan.
- Representative screenshots:
  - `.d1/runlogs/v2-rpcs3-20260613-smoke39/current.png`
  - `.d1/runlogs/v2-rpcs3-20260613-smoke39/current-after-clean-cross.png`
  - `.d1/runlogs/v2-rpcs3-20260613-smoke39/current-after-keyboard-cross.png`
- Trace summary:
  - `.d1/runlogs/v2-rpcs3-20260613-smoke39/decrypted_bap.jsonl`
  - `frames=273`
  - `conn0: frames=273 selected_events=0`
  - only main-connection setup/resource/keepalive traffic was observed:
    `0x1e/0x1f`, `0x19/0x1a`, `0x79/0x7a`, `0x12e/0x12f`, generated
    `0x0a/0x0b`, `0x0c/0x0d`, pre-character-select `0x7b`, `0x20/0x21`,
    `0x15/0x16`, and repeated `0xfa/0xfb`.
- Verdict: valid pre-character-select protocol evidence only. It does not
  exercise selected-account or the late-poll guard.

Current validation status: code tests passed, but the late-poll status guard
still needs a clean RPCS3 run that reaches selected-account/Tower. Stop treating
smoke38/smoke39 as Tower evidence.

## Tower flow character-select cursor click

Time: 2026-06-13 continuation

Follow-up inspection of smoke39 showed that the server reached visible
character select but never received generated request `0x01f8`. The trace was
main-connection only:

- smoke37 selected-character/Tower-flow run: after initial keepalives, conn0
  sent `0x0a` token `0x01f8` at context 14, then continued into `0x02be`,
  identity lookup, Director, and selected-account traffic.
- smoke39: conn0 remained on repeated `0xfa/0xfb` after `0x15/0x16`; there was
  no `0x01f8`, no identity lookup, no Director, and no selected-account.

Screenshot review explains the gap: the full-screen continuation skipped the
normal character-select image gate and reused the old stick deltas, which left
the Destiny cursor off the Titan card. Cross presses were being sent while the
cursor was not over the character tile.

Change:

- `tools/input_examples/select_titan_launch_tower.yml` now uses the existing
  feedback cursor action:
  `click: {x: 842, y: 390, tolerance: 35, samples: 2, click_duration: 0.30, trace: true}`
  after the character-select wait.
- This reuses the coordinate previously validated in
  `notes/rpcs3-remote-pad-control.md` as producing generated token `0x01f8`
  for the Titan.

Check:

- `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --dry-run --output-dir .d1/runlogs/v2-flow-dryrun-after-charselect-click`

Result: dry-run parsed the flow successfully and shows the character-select
`click` as step 5. The next runtime validation should use this updated
canonical flow with the known working
`EBOOT.1.24.signon8443.signedmanifest.elf` boot path.

## RPCS3 smoke: v2-rpcs3-20260613-smoke40

Time: 2026-06-13 continuation

Run directory:

- `.d1/runlogs/v2-rpcs3-20260613-smoke40/`

Command shape:

- v2 server with `-trace-dir .d1/runlogs/v2-rpcs3-20260613-smoke40` and
  `-seed tower-solo-gold`
- RPCS3 boot path:
  `/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf`
- Tower flow:
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir .d1/runlogs/v2-rpcs3-20260613-smoke40`

Result: the updated cursor click fixed the smoke39 automation failure. The
main BAP trace reached generated request `0x01f8`:

- `conn=0 ctx=4 len=47 token=0x01f7`
- `conn=0 ctx=5 len=11 token=0x00ce`
- `conn=0 ctx=60 len=11 token=0x01f8`

The server then closed the stream before inventory/Director because the client
selected live character key `0x200000000ef38648` while the seeded DB character
uses `0x200000000ef35ec8`:

- `err="character runtime key 200000000ef38648 not found"`

Conclusion: smoke40 is valid evidence that character-select input now works,
but it is not Tower evidence. The immediate server bug was overly strict
generated select-character runtime-key matching.

Fix:

- `v2/internal/bap/server.go`: generated character selection still accepts an
  exact DB runtime-key match first, then falls back to the selected DB
  character or sole local character for stale/live key drift instead of closing
  the stream.
- `v2/internal/bap/server_integration_test.go`: added
  `TestSelectCharacterFallsBackForStaleRuntimeKey` for the observed
  `0x200000000ef38648` request.

Checks:

- `go test ./v2/internal/bap`
- `go test ./v2/internal/db`
- `go test ./v2/...`

Next validation: rerun the deterministic Tower smoke with the canonical
cursor-click YAML. The run should pass character selection, push inventory, and
then re-enter the existing Director/selected-account/Tower branch where the
late-poll status change still needs RPCS3 validation.

## RPCS3 smoke: v2-rpcs3-20260613-smoke41

Time: 2026-06-13 continuation

Run directory:

- `.d1/runlogs/v2-rpcs3-20260613-smoke41/`

Result: this run validated the stale runtime-key fallback under RPCS3, but did
not reach Tower or selected-account.

Evidence:

- The canonical Tower flow reached character select and emitted generated
  request `0x01f8`:
  - `frame_order=155 conn0 ctx=77 payload=01f8200000000ef3864800`
- v2 logged the fallback instead of closing the stream:
  - `requested_runtime_key=200000000ef38648`
  - `selected_character_id=titan-light8`
  - `selected_runtime_key=200000000ef35ec8`
- v2 then pushed the selected-character inventory:
  - `0x7b ctx=2 payload_len=23905`
  - `0x0b ctx=77 payload=00c801f81800000370`
- The client continued through identity/Director setup enough to return to
  orbit and display the Tower launch UI.

Final trace summary:

- `.d1/runlogs/v2-rpcs3-20260613-smoke41/decrypted_bap.jsonl`
- `frames=503`
- `conn0: frames=503 selected_events=0`
- no `0x2a/0x2b`, no `0x10/0x11`, no activity BAP connection, and no
  selected-account `0x08/0x09`

Input/automation observations:

- The first full flow advanced to the Tower destination/launch UI but did not
  send a launch activity request before it was interrupted for inspection.
- A continuation file,
  `.d1/runlogs/v2-rpcs3-20260613-smoke41/continue_from_orbit.yml`, failed its
  initial `SET DESTINATION` image match at similarity `0.836513` against the
  current launch-confirmation/orbit crop.
- Manual Cross opened the Tower launch confirmation, but later Cross presses
  did not emit the activity request.
- A cursor-click attempt against the Launch button also failed to produce
  `0x2a/0x2b`; the cursor detector locked onto other bright UI/ship edges and
  overshot the target. Trace:
  `.d1/runlogs/v2-rpcs3-20260613-smoke41/launch-click.jsonl`

Conclusion: smoke41 is valid character-select/stale-key evidence and proves
the server no longer rejects the live `0x200000000ef38648` key. It is not Tower
evidence and does not validate the phase-gated late selected-account poll
status path. The next validation should either run the full canonical flow
without interruption or add a more reliable Launch-button feedback action before
using the run for selected-account protocol conclusions.

## RPCS3 smokes: v2-rpcs3-20260613-smoke42 through smoke44

Time: 2026-06-13 continuation

Common command shape:

- v2 server with `-seed tower-solo-gold` and per-run
  `-trace-dir .d1/runlogs/v2-rpcs3-20260613-smokeXX`
- RPCS3 boot path:
  `/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf`
- Tower flow:
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir .d1/runlogs/v2-rpcs3-20260613-smokeXX`

Smoke42 result:

- Run directory: `.d1/runlogs/v2-rpcs3-20260613-smoke42/`
- The uninterrupted canonical flow showed the old character-select click target
  could hover the Titan row and show the `Log In` overlay, then continue
  driving toward the stale center target instead of clicking.
- This run was stopped at character select. It is input-tooling evidence only,
  not Tower protocol evidence.

Input fix:

- `tools/input_examples/select_titan_launch_tower.yml` now targets the observed
  Titan hover/log-in point:
  - `x: 752`
  - `y: 320`
  - `tolerance: 45`

Smoke43 result:

- Run directory: `.d1/runlogs/v2-rpcs3-20260613-smoke43/`
- The updated click target completed character selection, but v2 sent the
  selected-character `0x7b` with resource sequence `0x38` because the local DB
  retained `resource_sequences` from prior smoke runs.
- The client skipped the expected post-selection `0x02be`/`0x00cd` bootstrap
  and hit `porpoise` after `0xab`.
- Conclusion: BAP resource sequence cursors are runtime wire state. They must
  reset per fresh activity session and should not be treated as durable
  character/item persistence.

Resource-cursor fix:

- `v2/internal/db/store.go`: `UpsertActivitySession` now deletes
  `resource_sequences` rows for the session id so a fresh `main-1` process does
  not inherit prior run wire cursors.
- `v2/internal/db/store_test.go`: `TestActivitySessionAndSequencePersistence`
  now verifies the resource sequence resets on activity-session upsert.

Checks:

- `go test ./v2/internal/db ./v2/internal/bap`

Smoke44 result:

- Run directory: `.d1/runlogs/v2-rpcs3-20260613-smoke44/`
- The canonical Tower flow completed all 40 steps.
- Post-selection resource sequence reset worked:
  - `conn0 frame_order=47 C>S 0x0a ctx=23 payload=01f8200000000ef35ec800`
  - `conn0 frame_order=48 S>C 0x7b ctx=2` with sequence `0x37`
  - `conn0 frame_order=50 C>S 0x0a ctx=24 token=0x02be`
  - `conn0 frame_order=53 C>S 0x0a ctx=25 token=0x00cd`
- Launch/activity entry worked again:
  - main conn0 includes five `0x2a/0x2b` exchanges and `0x10/0x11`
  - activity conn1 opened and carried selected-account `0x08/0x09`
- Final trace summary:
  - `frames=254`
  - `conn0: frames=127 selected_events=0`
  - `conn1: frames=127 selected_events=93`
  - selected-account client kinds:
    `03 11 25 15 25 15 30 0f 0f 0f 0f 0f 25 24 13 15 24 15 24 0f 0f 0f 0f 0f 0f 0f 0f 0f 11 15 06 06 06 06 24 06 06 06 06 06 06 06 06 06 0f 06 06 0f 06 06 06 0f 06 06 12 06 15 06 06`
- Visible result:
  - `036-screenshot.png`: flight/loading
  - `038-screenshot.png`: flight/loading geometry
  - `040-screenshot.png`: black loading screen with spinner
  - `.d1/runlogs/v2-rpcs3-20260613-smoke44/final-plus60.png` is invalid
    visual evidence because the helper captured the foreground Ghidra window
    after RPCS3 had closed.

Diff results:

- `tools/diff_bap_traces.py compare --focus selected` against
  `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl` shows
  smoke44 reaches selected-account but still has extra local `0x0f` polls and
  diverges around the later `0x06`/`0x05` state cluster.
- `tools/diff_bap_traces.py bytes --focus selected` shows early setup rows
  still differ in peer/session identity material; these are mostly shared with
  the existing replay baseline.
- `tools/diff_bap_traces.py diff-of-diffs --focus selected` against
  `.d1/runlogs/rpcs3-tower-20260610-live06-arm-signon8443/decrypted_bap.jsonl`
  and gold shows:
  - many early setup deltas are shared with v1 replay
  - smoke44 has a candidate-only one-byte body delta on the first selected
    account heartbeat `0x25`
  - late `0x06` requests diverge around gold's `decl=65/128/110` cluster
  - gold's `0x09 kind=0x05 len=63` row remains missing/shifted

Conclusion: smoke44 validates the input and resource-cursor fixes and restores
the clean launch/activity selected-account path. It still does not reach Tower
HUD. The next server work remains late selected-account state generation or
more precise fixture dispatch around `0x06`, `0x05`, `0x0b`, `0x0f`, `0x12`,
and `0x24`, with diff-of-diffs used to separate v2-specific bugs from existing
v1 replay hard-coding.

## RPCS3 smoke: v2-rpcs3-20260613-smoke45

Time: 2026-06-13 continuation

Purpose: test whether smoke44's 45-second post-launch window was too short and
whether the late A002/621094 selected-account family matcher is reachable in a
longer run.

Run directory: `.d1/runlogs/v2-rpcs3-20260613-smoke45/`

Command shape:

- v2 server:
  `go run ./v2/cmd/d1-v2-server serve -db .d1/v2/server.sqlite -http 127.0.0.1:8080 -https 127.0.0.1:8443 -cert .d1/certs/capture-local/signon-wildcard.crt -key .d1/certs/capture-local/signon-wildcard.key -bap-main 127.0.0.1:10000 -bap-activity 127.0.0.1:30001 -stun 127.0.0.2:3478,127.0.0.2:3074 -world-udp 127.0.0.1:3074 -content-base-url http://127.0.0.1:8080/retail/v1 -trace-dir .d1/runlogs/v2-rpcs3-20260613-smoke45 -seed tower-solo-gold`
- RPCS3 boot:
  `uv run tools/rpcs3ctl.py start --boot-path "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf" --log .d1/runlogs/v2-rpcs3-20260613-smoke45/rpcs3.log --wait-pine 60`
- Tower flow:
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir .d1/runlogs/v2-rpcs3-20260613-smoke45`
- Extra observation: left RPCS3 and v2 running for roughly 60 seconds after the
  flow completed before capturing a late screenshot and stopping helpers.

Flow result:

- The canonical flow completed all 40 steps.
- The character-select feedback click still worked. Step 5 found the target at
  approximately `x=752.54`, `y=311.8`, with distance `8.21`.
- The final in-flow screenshots did not show Tower HUD:
  - `038-screenshot.png`: flight/loading ship scene
  - `040-screenshot.png`: black/partial flight-loading geometry
- `extended-plus60.png` is invalid visual evidence because RPCS3 had already
  exited and the capture shows the foreground desktop/Ghidra, not the game.

Trace summary:

```text
frames=362
conn0: frames=127 selected_events=0 first=03:23:58.031 last=03:26:58.423
conn1: frames=235 selected_events=175 first=03:26:58.938 last=03:28:59.623
```

Activity selected-account client kinds:

```text
03 11 25 15 25 15 30 0f 0f 0f 0f 0f 25 24 13 15 24 15 24 0f 0f 0f 0f 0f 0f 0f 0f 0f 11 15 06 06 06 24 06 06 06 06 06 06 06 06 0f 06 06 0f 06 06 06 0f 06 06 12 06 15 06 06 06 06 0f 06 0f 06 06 06 06 12 0f 06 2f 0f 0f 0f 0f 06 06 0f 0f 06 24 06 06 0f 06 06 06 06 0f 06 0f 0f 0f 06 06 06 0f 0f 0f 06 06 12 0f 0f 0f 06 0f 0f 0f 06 06 06 06 06 0f 2f
```

Selected-account analysis:

- Smoke45 continued much farther than smoke44, then the main/activity BAP
  sessions closed by themselves.
- The existing A002/621094 family matcher was exercised successfully:
  smoke45 produced the gold `0x09 kind=0x05 len=63` response for a live
  `0x06 decl=116` request matched to the captured `0x06 decl=110` family.
- The terminal gold sequence `... 15 20 19 12 25 0e` was not reached. Smoke45
  instead entered a late branch with repeated `0x0f` polls, minimal `0x05/6`
  statuses, `0x2f` requests, and eventual close.

Diff results:

- `tools/diff_bap_traces.py compare --focus selected` against
  `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl` shows
  smoke45 has `175` selected-account events versus gold's `163`.
- The `0x09 kind=0x05 len=63` row is now an exact candidate match, not a
  missing fixture.
- The remaining mismatch is the late tail: many extra local `0x0f` polls and
  minimal statuses, only one `0x0b/1691` response where gold has multiple
  large and short `0x0b` state rows, and a `0x2f` branch that gold does not
  take in the same position.
- Diff-of-diffs against the v1 replay baseline reported:
  `both-exact=51`, `candidate-only=5`, `baseline-only=4`, `shared=57`,
  `different=46`.
- Candidate-specific areas still include the first `0x25` one-byte body delta
  and late branch behavior. The now-matched `0x05/63` row is baseline-only in
  the diff-of-diffs sense: v2 matches gold there, while the existing v1 replay
  baseline misses or replaces it.

Conclusion: smoke45 is the current best protocol evidence after the
resource-cursor fix. It proves the v2 launch/activity path is stable enough to
exercise the late selected-account branch and that the A002/621094 matcher is
not the active blocker. The next server work should focus on late
selected-account continuation/state generation or narrowly gated fixtures for
the `0x0b`, `0x0f`, `0x12`, `0x24`, `0x2f`, and related close/reconnect rows.

## Selected-account late-poll/0x2f correction

Time: 2026-06-13 continuation

Reasoning:

- Smoke45 showed repeated late `0x0f -> 0x05/6` minimal statuses after the
  `0x0b/1691` world-state marker.
- Comparing smoke45 to the v1 replay primary activity connection showed that
  v1 primary keeps the late `0x0f` polls silent and sends no response to
  primary `0x2f`.
- The repeated `0x05/6` pattern exists on retry/stalled activity branches, not
  on the primary Tower activity connection.

Code change:

- `v2/internal/bap/fixtures.go`: selected-account kind `0x2f` now suppresses
  fallback responses unconditionally.
- `v2/internal/bap/server.go`: the `0x0b/1691` world-state marker is still
  recorded in session diagnostics, but `shouldAnswerSelectedAccountLatePoll`
  now keeps default Tower late polls silent.
- `v2/internal/bap/fixtures_test.go`: coverage now asserts `0x2f` suppression
  and verifies that the world-state marker is diagnostic, not permission to
  send automatic `0x05/6` statuses.

Checks:

- `go test ./v2/internal/bap ./v2/internal/db`
- `go test ./v2/...`

## RPCS3 smoke: v2-rpcs3-20260613-smoke46

Time: 2026-06-13 continuation

Purpose: validate the `0x2f`/late-poll suppression change under the canonical
RPCS3 Tower flow.

Run directory: `.d1/runlogs/v2-rpcs3-20260613-smoke46/`

Prechecks:

- `uv run tools/rpcs3ctl.py discover` found the custom RPCS3 build under
  `.d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off/...` and installed
  Destiny `NPUB31202`.
- `uv run tools/rpcs3ctl.py status` showed RPCS3 was not running before launch.
- `uv run tools/rpcs3ctl.py network` already had the local DNS/IP redirection
  and split STUN settings needed for this repo.

Command shape:

- v2 server:
  `go run ./v2/cmd/d1-v2-server serve -db .d1/v2/server.sqlite -http 127.0.0.1:8080 -https 127.0.0.1:8443 -cert .d1/certs/capture-local/signon-wildcard.crt -key .d1/certs/capture-local/signon-wildcard.key -bap-main 127.0.0.1:10000 -bap-activity 127.0.0.1:30001 -stun 127.0.0.2:3478,127.0.0.2:3074 -world-udp 127.0.0.1:3074 -content-base-url http://127.0.0.1:8080/retail/v1 -trace-dir .d1/runlogs/v2-rpcs3-20260613-smoke46 -seed tower-solo-gold`
- RPCS3 boot:
  `uv run tools/rpcs3ctl.py start --boot-path "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf" --log .d1/runlogs/v2-rpcs3-20260613-smoke46/rpcs3.log --wait-pine 60`
- Tower flow:
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir .d1/runlogs/v2-rpcs3-20260613-smoke46`

Flow and visual result:

- The canonical flow completed all 40 steps.
- Character-select feedback found the Titan target at approximately
  `x=753.16`, `y=311.68`, distance `8.40`.
- Activity BAP opened and selected-account traffic was captured.
- Final live screenshot `final-live.png` showed orbit with Bungie error code
  `baboon`: "Removed from the game world. Please try again."
- Tower HUD was not reached.

Stopped trace summary:

```text
frames=502
conn0: frames=131 selected_events=0 first=03:39:42.439 last=03:42:54.515
conn1: frames=188 selected_events=134 first=03:42:55.025 last=03:44:33.015
conn2: frames=42 selected_events=24 first=03:44:33.461 last=03:45:00.360
conn3: frames=40 selected_events=24 first=03:45:00.777 last=03:45:27.715
conn4: frames=101 selected_events=12 first=03:45:28.131 last=03:47:26.092
```

Primary activity selected-account client kinds:

```text
03 11 25 15 25 30 0f 0f 0f 0f 0f 25 24 13 15 24 15 24 0f 0f 0f 0f 0f 0f 0f 0f 0f 11 15 06 06 06 24 06 06 06 06 06 06 06 06 0f 06 06 0f 06 06 06 0f 06 06 12 06 15 06 06 06 06 06 06 0f 06 06 06 ... +28
```

Selected-account analysis:

- The intended fix worked: the primary `0x2f` request received no v2 fallback
  response, and late `0x0f` polls after the `0x0b/1691` marker stayed silent.
- Smoke46 no longer produced the repeated candidate-only late `0x05/6` status
  spam seen in smoke45.
- The branch did not exercise the previous smoke45 A002/621094 `0x05/63`
  family match before entering the retry/error path.
- Retry activity connections continued to open after the primary activity
  stream, then the client returned to orbit with `baboon`.

Diff results:

- `tools/diff_bap_traces.py compare --focus selected` against
  `tower-solo-gold` shows the primary branch still has extra local `0x0f`
  polls and misses large stretches of gold late world-state traffic.
- Smoke46 vs v1 replay is now closer on the specific `0x2f`/late-poll behavior:
  both primary activity streams keep `0x2f` and late `0x0f` polls silent.
- Diff-of-diffs totals for smoke46/v1/gold were:
  `both-exact=53`, `candidate-only=3`, `baseline-only=4`, `shared=76`, and
  `different=27` within the selected-account focus window shown.
- The remaining gap is not direct `0x2f` handling. It is the late
  selected-account state model that makes the client take the right kind-`0x06`
  branch and receive the missing/phase-shifted gold response bursts, including
  repeated `0x05/63`, `0x0b/1691`, `0x01/302`, `0x02/5`, and short `0x0b/18`
  rows.

Cleanup:

- RPCS3 was stopped with `uv run tools/rpcs3ctl.py stop`.
- The v2 server was interrupted after the final trace was written.

## Post-smoke50 `c0a007e027/c0e009a240` matcher

Change under test: add a narrow selected-account kind-`0x06` matcher for the
smoke50 32-byte composite:

- body:
  `000000000031986286c0a007e0270000000131986286c0e009a2400000020420`
- trailer: `000000a0`

This is modeled as the response-bearing gold `c0a007e027` request plus a
silent `c0e009a240...0000020420` child. The matcher emits the existing
`SAFixtureTowerSoloKind06_24` fixture, which is a single `0x05/45` status row.
It does not widen ordinal fallback or match arbitrary `c0e009a240` requests.

Tests:

- `go test ./v2/internal/bap -run 'TestSelectedAccountKind06(CombinedC0A007E027C0E009A240UsesStatusFixture|CombinedC0A007E027C12000B4UsesTwoFixtures|C0A001E1124AWithC1200074TailUsesWorldStateFixture)' -count=1`
- `go test ./v2/...`

Both passed.

## RPCS3 smoke: v2-rpcs3-20260613-smoke51

Run directory: `.d1/runlogs/v2-rpcs3-20260613-smoke51/`

Purpose: validate the new `c0a007e027/c0e009a240` composite matcher under the
canonical RPCS3 Tower flow.

Run setup:

- `uv run tools/rpcs3ctl.py discover` found the custom RPCS3 build under
  `.d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off/...` and Destiny
  `NPUB31202`.
- `uv run tools/rpcs3ctl.py status` showed RPCS3 was not running before launch.
- RPCS3 network redirection still contained the expected local mappings,
  including split STUN on `127.0.0.2` and Destiny/Demonware/Bungie hosts on
  `127.0.0.1`.
- v2 server used the usual local SignOn/content/BAP/STUN listeners and
  `-seed tower-solo-gold`.
- RPCS3 boot:
  `~/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf`
- Tower flow:
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir .d1/runlogs/v2-rpcs3-20260613-smoke51`

Flow and visual result:

- The canonical flow completed all 40 YAML steps.
- The Titan click target was found near `x=753.75`, `y=311.54`.
- `final-live.png` showed an in-world HUD/radar/XP-bar state with partial
  geometry.
- `final-plus60.png` showed orbit with Bungie error code `baboon`.
- Stable Tower HUD was not reached.

Final trace summary after the server was stopped:

```text
frames=509
conn0 frames=115 selected_events=0
conn1 frames=227 selected_events=163
conn2 frames=42 selected_events=24
conn3 frames=39 selected_events=23
conn4 frames=86 selected_events=11
```

Primary activity selected-account client kinds:

```text
03 11 25 15 25 30 0f 0f 0f 0f 0f 25 24 13 15 24 15 24 0f 0f 0f 0f 0f 0f 0f 0f 0f 11 15 06 06 06 06 24 06 06 06 06 06 06 06 0f 06 06 0f 06 06 06 06 06 12 15 06 06 24 06 06 0f 06 06 06 0f 0f 06 0f 2f 06 06 06 12 0f 0f 06 0f 06 0f 0f 06 0f 06 06 06 06 06 06 06 06 0f 0f 06 24 0f 0f 06 0f 06 0f 06 0f 06 0f 12 25 0f 0f 06 0f 06 0f 0f 06 2f 06 0f 0f
```

Selected-account findings:

- The new 32-byte `c0a007e027/c0e009a240` composite matcher was not exercised
  by smoke51.
- This live branch split that content into separate requests:
  - ctx61 kind `0x06`, declared length `19`,
    `c0e009a240...0000020420`, trailer `000000a0`, no response
  - ctx62 kind `0x06`, declared length `15`, `c0a007e027`,
    trailer `00000100`, response `0x05/45`
- Later activity traffic still entered extra `0x0f` polling, `0x2f`
  high-water requests, and retry activity connections before the client
  returned to orbit with `baboon`.

Diff evidence:

- `tools/analyze_selected_account.py --live-jsonl --compare --events`
  confirmed the primary activity sequence above and aligned the split
  `c0e009a240`/`c0a007e027` requests against the gold branch.
- Direct selected-account compare against `tower-solo-gold`:
  `matched=109`, `replaced=49`, `deleted=21`, `inserted=30`.
- Raw selected-account byte diff against `tower-solo-gold`:
  `equal_packets=73`, `changed_packets=36`, `unmatched_packets=0`,
  `total_byte_diffs=911`.
- `tools/diff_bap_traces.py diff-of-diffs --focus selected` against the v1
  replay and gold:
  `both-exact=52`, `candidate-only=4`, `baseline-only=21`, `shared=26`, and
  `different=60`.

Conclusion:

- The run is negative Tower evidence.
- The matcher is still useful for the smoke50 branch, but smoke51 proves this
  content family is branch-dependent and can appear split rather than
  composite. The remaining blocker is still late selected-account state
  modeling around `0x06`, `0x0f`, `0x2f`, `0x12`, `0x24`, retry connections,
  and phase-shifted world-state rows.

Cleanup:

- RPCS3 was stopped with `uv run tools/rpcs3ctl.py stop`.
- The detached v2 server PIDs from this run were terminated after the final
  trace and screenshots were written.

## Post-smoke51 `c0a00620256080` trailer-phase matcher

Change under test: add phase-sensitive selected-account kind-`0x06` matching
for the exact short body:

```text
000000000031986286c0a00620256080000000
```

Evidence:

- Gold has this body with trailer `00000200` receiving `0x05/45`, and a later
  repeat with trailer `00000600` staying silent.
- The v1 replay has the same early response-bearing shape and later silent
  repeats with trailers such as `00000380` and `00000580`.
- Smoke51 showed v2 could incorrectly treat later repeated bodies as
  response-bearing when only the body was considered.

Change:

- `v2/internal/bap/fixtures.go` now keeps the existing trailer-insensitive
  behavior for other exact short kind-`0x06` body matches, but special-cases
  `c0a00620256080` so only trailers `00000180` and `00000200` match.
- `v2/internal/bap/fixtures_test.go` verifies the captured trailer, the live
  early `00000180` trailer, and silent late trailers `00000380`, `00000400`,
  and `00000600`.

Verification:

- `go test ./v2/internal/bap -run 'TestSelectedAccountKind06(C0A00620256080UsesPhaseSensitiveTrailer|FixtureLookupUsesContent|CombinedC0A007E027C0E009A240UsesStatusFixture|C0A001E1124AWithC1200074TailUsesWorldStateFixture)' -count=1`
- `go test ./v2/...`

Both passed.

## RPCS3 smoke: v2-rpcs3-20260613-smoke52

Run directory: `.d1/runlogs/v2-rpcs3-20260613-smoke52/`

Purpose: validate the `c0a00620256080` trailer-phase matcher under the
canonical RPCS3 Tower flow.

Run setup:

- `uv run tools/rpcs3ctl.py discover` found the custom RPCS3 build under
  `.d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off/...` and Destiny
  `NPUB31202`.
- `uv run tools/rpcs3ctl.py status` showed RPCS3 was not running before
  launch.
- RPCS3 network redirection still contained the expected local mappings:
  split STUN on `127.0.0.2` and Destiny/Demonware/Bungie hosts on
  `127.0.0.1`.
- v2 server used the usual local SignOn/content/BAP/STUN listeners and
  `-seed tower-solo-gold`.
- RPCS3 boot:
  `~/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf`
- Tower flow:
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir .d1/runlogs/v2-rpcs3-20260613-smoke52`

Flow and visual result:

- The canonical flow completed all 40 YAML steps.
- Step 3 waited `87.508s` for character select because RPCS3 was still working
  through initial shader/loading delay.
- The Titan click target was found near `x=753.11`, `y=311.60`.
- The scripted final screenshot
  `.d1/runlogs/v2-rpcs3-20260613-smoke52/040-screenshot.png` showed black
  loading with spinner.
- The final live screenshot
  `.d1/runlogs/v2-rpcs3-20260613-smoke52/final-live.png` showed orbit with
  Bungie error code `baboon`.
- Stable Tower HUD was not reached.

Final trace summary:

```text
frames=461
conn0 frames=129 selected_events=0
conn1 frames=194 selected_events=138
conn2 frames=40 selected_events=24
conn3 frames=41 selected_events=23
conn4 frames=57 selected_events=12
```

Primary activity selected-account client kinds:

```text
03 11 25 15 25 30 0f 0f 0f 0f 0f 25 24 13 15 24 15 24 0f 0f 0f 0f 0f 0f 0f 0f 0f 11 15 06 06 06 06 24 06 06 06 06 06 06 06 0f 06 06 0f 06 06 06 0f 06 06 12 06 15 06 06 06 06 0f 06 0f 06 06 0f 0f 2f 06 0f 0f 0f 0f 06 25 06 0f 0f 06 24 06 0f 06 06 06 06 06 06 0f 0f 0f 06 06 06 0f 0f 0f 0f 06
```

Selected-account findings:

- The early `c0a00620256080` request at conn1 ctx43 with trailer `00000200`
  still received the expected `0x05/45` response.
- The later exact-body repeat at conn1 ctx76 with trailer `00000380` stayed
  silent.
- The later exact-body repeat at conn1 ctx84 with trailer `00000600` stayed
  silent.
- This confirms the new matcher removed stale duplicate `0x05/45` rows for the
  repeated body while preserving the early response-bearing phase.

Diff evidence:

- Direct selected-account compare against `tower-solo-gold`:
  `matched=95`, `replaced=0`, `deleted=43`, `inserted=68`.
- `tools/diff_bap_traces.py diff-of-diffs --focus selected` against the v1
  replay and gold:
  `both-exact=53`, `candidate-only=3`, `baseline-only=3`, `shared=62`,
  `different=42`; candidate extras were still dominated by extra local
  `0x0f` polls and later selected-account branch drift.

Conclusion:

- The run is negative Tower evidence.
- The phase-sensitive `c0a00620256080` rule is correct and reduces stale
  response replay, but the client still returns to orbit with `baboon`.
- The remaining blocker is still late selected-account state modeling around
  kind-`0x06`/`0x0f`/`0x12`/`0x24`, missing or phase-shifted world-state rows,
  and retry activity connections.

Cleanup:

- RPCS3 was stopped with `uv run tools/rpcs3ctl.py stop`.
- The detached v2 server PIDs from this run were terminated after the final
  trace and screenshots were written.

## Post-smoke46 A002/621094 live-shape matcher

Smoke46 exposed a later selected-account kind-`0x06` request on the primary
activity connection with the same A002/621094 semantic header as the existing
late family matcher:

- Run: `.d1/runlogs/v2-rpcs3-20260613-smoke46/`
- Frame: connection `1`, context `37`, frame order `219`
- Shape: body length `115`, stable prefix `...a002621094...`, trailer
  `00000030`
- Prior matcher shape: captured `tower-solo-gold` body length `110` with
  trailer `00000008` could match live body length `116` with trailer
  `00000040` only when the stable 25-byte prefix matched.

Change:

- `v2/internal/bap/fixtures.go` now accepts both live shapes for that single
  content-family matcher: `116`/`00000040` and `115`/`00000030`.
- `v2/internal/bap/fixtures_test.go` covers both shapes and still rejects a
  mutated stable prefix and a wrong trailer.
- This remains content-family dispatch. It does not reintroduce ordinal
  fallback for unmatched kind-`0x06` requests.

Verification:

- `go test ./v2/internal/bap -run 'TestSelectedAccount(Kind06A002FamilyUsesStableHeader|Kind06FixtureLookupDoesNotFallbackByOrdinal|LargeKind06FixtureLookupUsesStablePrefix|NoResponseSemantics)' -count=1`

## Smoke47 writer-ordering regression

Run directory: `.d1/runlogs/v2-rpcs3-20260613-smoke47/`

Smoke47 tested the post-smoke46 A002/621094 matcher change under the canonical
RPCS3 Tower flow. The flow completed all 40 YAML steps and opened activity
BAP, but it regressed much earlier than smoke46:

- Final live screenshot: `.d1/runlogs/v2-rpcs3-20260613-smoke47/final-live.png`
- Visual result: Bungie error code `porpoise`, "connection to Destiny
  character servers has been lost."
- Trace summary: `192` BAP frames total; primary activity conn1 had only
  `38` frames and `25` selected-account events.
- Primary selected-account client sequence:
  `03 11 25 15 25 30 25 0e`

The key finding was not the A002 matcher. The `0x30` request did get the
captured `0x09 kind=0x12 len=62` response, but the writer goroutine flushed it
after the reader had already processed the next client `0x25`. That ordering
differs from smoke46/gold/v1, where the refresh response lands before the next
client request and the client then enters the keepalive/late activity branch.

Diff evidence:

- `tools/analyze_selected_account.py ...smoke47... --live-jsonl` showed:
  `ctx=8 kind=0x30 => []`, then `ctx=9 kind=0x25 => [12/62]`, then
  `ctx=10 kind=0x0e => [05/103 0b/1701 17/1538]`.
- `tools/diff_bap_traces.py diff-of-diffs --focus selected` showed gold's
  `0x09 kind=0x12 len=62` as candidate-missing at the correct position and as
  a candidate extra after the following request.

## Selected-account writer acknowledgement and smoke48

Change:

- `v2/internal/bap/server.go` now wraps outbound messages in an `outboundBatch`
  that can carry an optional acknowledgement channel.
- Normal writes still use the existing writer goroutine.
- Selected-account fixture response bursts use `enqueueBatchAndWait`, so the
  handler does not read the next client frame until the writer has flushed the
  full response burst.
- This targets request/response ordering without bypassing the streaming writer
  path.

Verification:

- `go test ./v2/internal/bap`
- `go test ./v2/...`

Run directory: `.d1/runlogs/v2-rpcs3-20260613-smoke48/`

Smoke48 reran the canonical Tower YAML flow with the writer-ack path:

- Flow completed all 40 steps.
- Final live screenshot:
  `.d1/runlogs/v2-rpcs3-20260613-smoke48/final-live.png`
- Visual result: in-world HUD/radar/XP-bar state with partial Tower geometry.
  This is meaningful progress beyond error/black-loading states, but not a
  stable clean Tower HUD.
- Trace summary:

```text
frames=334
conn0: frames=129 selected_events=0
conn1: frames=185 selected_events=133
conn2: frames=20 selected_events=14
```

Primary activity selected-account sequence:

```text
03 11 25 15 25 30 0f 0f 0f 0f 0f 25 24 13 15 24 15 24 0f 0f 0f 0f 0f 0f 0f 0f 0f 11 15 06 06 06 06 24 06 06 06 06 06 06 06 0f 06 06 0f 06 06 06 06 06 12 15 06 06 24 06 06 0f 06 0f 06 06 06 12 06 2f 0f 0f 0f 06 0f 25 06 0f 0f 06 06 24 06 06 06 0f 06 0f 0f 06 0f 06 0f 0f 12
```

Important selected-account evidence:

- `ctx=8 kind=0x30` now receives `[12/62]` in-order, fixing the smoke47
  writer-ordering regression.
- The A002/621094 smoke46 live shape is exercised at
  `ctx=37 kind=0x06 decl=115 trailer=00000030` and receives exact gold
  `0x09 kind=0x05 len=63`.
- The run also reaches repeated `0x0b/1691` world-state rows and a silent
  `0x2f` high-water request before closing/retrying the activity stream.

Diff evidence:

- `tools/diff_bap_traces.py compare --focus selected` against smoke46 reports
  `matched=119`, `replaced=8`, `deleted=7`, `inserted=8`.
- `tools/diff_bap_traces.py diff-of-diffs --focus selected` against v1/gold
  reports `both-exact=53`, `candidate-only=3`, `baseline-only=19`,
  `shared=14`, `different=74`.
- Diff-of-diffs marks smoke48's A002/621094 `0x05/63` response as exact
  against gold while v1 treats that area differently, confirming this was a
  v2 semantic/content-family improvement rather than a v1 hard-coded replay
  artifact.

Remaining gap:

- Stable Tower HUD is still not proven.
- The current blocker is later selected-account state after partial in-world
  entry: late `0x06`/`0x12` branch semantics, missing or phase-shifted
  `0x0b` world-state bursts, and retry activity connection behavior.

Cleanup:

- RPCS3 was stopped with `uv run tools/rpcs3ctl.py stop`.
- The v2 server was interrupted after the final trace was written.

## Late kind-06 composite family matchers

Change:

- `v2/internal/bap/fixtures.go` now supports multi-fixture selected-account
  dispatch. A single live request can map to multiple named fixture bursts,
  which are appended in order and sent as one writer-acknowledged outbound
  batch.
- Added a narrow matcher for a 35-byte kind-`0x06` body that combines the
  `c0a007e027` and `c12000b4` content keys. The response order is the
  captured `c12000b4` fixture first (`0x01/302`, `0x02/5`) followed by the
  captured `c0a007e027` fixture (`0x05/45`).
- Added a narrow content-family matcher for a live 78-byte kind-`0x06` body
  that begins with gold's 57-byte `c0a001e1124a` fixture body and appends a
  21-byte `c1200074` tail. This maps to the gold world-state fixture only when
  the captured prefix and live tail both match exactly.

Verification:

- `go test ./v2/internal/bap -run 'TestSelectedAccount(Kind06C0A001E1124AWithC1200074TailUsesWorldStateFixture|Kind06CombinedC0A007E027C12000B4UsesTwoFixtures|Kind06A002FamilyUsesStableHeader|Kind06FixtureLookupUsesContent|Kind06FixtureLookupDoesNotFallbackByOrdinal|LargeKind06FixtureLookupUsesStablePrefix)' -count=1`
- `go test ./v2/...`

## RPCS3 smoke: v2-rpcs3-20260613-smoke49

Run directory: `.d1/runlogs/v2-rpcs3-20260613-smoke49/`

Purpose: validate the new composite `c0a007e027/c12000b4` matcher and observe
the next late selected-account branch under the canonical RPCS3 Tower flow.

Command shape:

- v2 server:
  `go run ./v2/cmd/d1-v2-server serve -db .d1/v2/server.sqlite -http 127.0.0.1:8080 -https 127.0.0.1:8443 -cert .d1/certs/capture-local/signon-wildcard.crt -key .d1/certs/capture-local/signon-wildcard.key -bap-main 127.0.0.1:10000 -bap-activity 127.0.0.1:30001 -stun 127.0.0.2:3478,127.0.0.2:3074 -world-udp 127.0.0.1:3074 -content-base-url http://127.0.0.1:8080/retail/v1 -trace-dir .d1/runlogs/v2-rpcs3-20260613-smoke49 -seed tower-solo-gold`
- RPCS3 boot:
  `uv run tools/rpcs3ctl.py start --boot-path "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf" --log .d1/runlogs/v2-rpcs3-20260613-smoke49/rpcs3.log --wait-pine 60`
- Tower flow:
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir .d1/runlogs/v2-rpcs3-20260613-smoke49`

Flow and visual result:

- The canonical flow completed.
- `final-live.png` at the normal post-launch observation point showed black
  loading with spinner.
- An additional 60-second wait produced `final-plus60.png` with Bungie error
  code `baboon`.
- Tower HUD was not reached.

Trace summary:

```text
frames=478
conn0 frames=133 selected_events=0
conn1 frames=190 selected_events=136
conn2 frames=41 selected_events=23
conn3 frames=39 selected_events=23
conn4 frames=75 selected_events=12
```

Primary activity selected-account client kinds:

```text
03 11 25 15 25 30 0f 0f 0f 0f 0f 25 24 13 15 24 15 24 0f 0f 0f 0f 0f 0f 0f 0f 0f 11 15 06 06 06 06 24 06 06 06 06 06 06 06 06 0f 06 06 0f 06 06 06 0f 06 06 12 15 06 06 06 0f 06 0f 06 06 06 06 12 2f 06 0f 0f 0f 0f 06 0f 25 06 0f 06 06 24 06 0f 06 06 0f 0f 06 0f 0f 06 0f 06 0f 0f
```

Selected-account findings:

- The 35-byte composite `c0a007e027/c12000b4` matcher was not exercised.
- The branch instead sent separate requests later:
  - `c12000b4` mapped to `0x01/302` and `0x02/5`
  - `c0a007e027` mapped to `0x05/45`
- A live kind-`0x06` request with declared body length `78` was initially
  unmatched. Byte comparison showed it equals gold's 57-byte
  `c0a001e1124a` fixture body plus this 21-byte tail:

```text
0000000f1986286c1200074000000000000000000
```

Diff evidence:

- `tools/diff_bap_traces.py diff-of-diffs --focus selected` totals:
  `both-exact=52`, `candidate-only=4`, `baseline-only=13`, `shared=16`, and
  `different=78`.

Conclusion:

- The run is negative Tower evidence.
- It did produce a useful branch-specific content-family matcher for the
  `c0a001e1124a + c1200074` world-state shape.

## RPCS3 smoke: v2-rpcs3-20260613-smoke50

Run directory: `.d1/runlogs/v2-rpcs3-20260613-smoke50/`

Purpose: validate the new `c0a001e1124a + c1200074` matcher under a fresh
canonical RPCS3 Tower flow.

Run note:

- The first flow attempt failed immediately because RPCS3 window bounds were
  unavailable. This was pre-protocol and is not valid packet evidence.
- After waiting for PINE to report `running`, the flow was retried in the same
  run directory.

Flow and visual result:

- The retried canonical flow completed.
- `040-screenshot.png` showed black loading with spinner.
- `final-plus60.png` showed Bungie error code `baboon`.
- Tower HUD was not reached.

Trace summary:

```text
frames=446
conn0 frames=127 selected_events=0
conn1 frames=196 selected_events=142
conn2 frames=40 selected_events=24
conn3 frames=41 selected_events=23
conn4 frames=42 selected_events=11
```

Primary activity selected-account client kinds:

```text
03 11 25 15 25 30 0f 0f 0f 0f 0f 25 24 13 15 24 15 24 0f 0f 0f 0f 0f 0f 0f 0f 0f 11 15 06 06 06 24 06 06 06 06 06 06 06 06 06 0f 06 06 0f 06 06 06 0f 06 06 12 06 15 06 06 06 06 0f 06 0f 06 0f 06 06 12 06 2f 0f 0f 0f 06 0f 25 06 06 0f 0f 06 06 24 0f 0f 06 06 06 06 06 0f 0f 0f 06 06 06 0f 12 0f 06 0f
```

Selected-account findings:

- The smoke49 78-byte `c0a001e1124a + c1200074` matcher was not exercised.
- This branch had different late kind-`0x06` shapes:
  - declared length `182`, body starts around `c0a00161124a`
  - declared length `85`, body starts around `c0a000e1124a` and ends around
    `c0a00861044a`
  - declared length `22`, `c1200074`, still unmatched
  - declared length `22`, `c12000b4`, matched to `0x01/302` and `0x02/5`
  - declared length `32`, includes `c0a007e027` plus `c0e009a240...`, still
    unmatched

Diff evidence:

- `tools/diff_bap_traces.py diff-of-diffs --focus selected` totals:
  `both-exact=54`, `candidate-only=2`, `baseline-only=4`, `shared=57`, and
  `different=46`.

Conclusion:

- The run is negative Tower evidence.
- The next useful work is to model or narrowly fixture the alternate late
  composite kind-`0x06` shapes without reintroducing ordinal fallback,
  cross-kind replay, or automatic late-poll minimal statuses.

Cleanup:

- RPCS3 was stopped with `uv run tools/rpcs3ctl.py stop`.
- The v2 server was interrupted after the final trace was written.

## Post-smoke52 `c0a006220094` composite matcher

Change under test: add a narrow selected-account kind-`0x06` matcher for the
smoke52 composite request:

```text
000000000031986286c0a0062200940000000ac6618a1b028019882250
```

Evidence:

- `tower-solo-gold` has the captured 16-byte body
  `000000000031986286c0a00622009400` with trailer `00000800`, followed by
  a single `0x09 kind=0x05 len=62` response.
- The v1 replay has the same body later with trailer `00000a00`, also followed
  by the same `0x05/62` status.
- Smoke52 had a 29-byte live body that starts with the captured body and
  appends tail `00000ac6618a1b028019882250`, trailer `0000001c`.

Change:

- `v2/internal/bap/fixtures.go` now maps that exact live prefix-plus-tail
  request back to `SAFixtureTowerSoloKind06_28`.
- `v2/internal/bap/fixtures_test.go` verifies the captured body/trailer, the
  live 29-byte shape, the expected `0x05/62` response, and rejection for a
  mutated tail or wrong trailer.

Verification:

- `go test ./v2/internal/bap -run 'TestSelectedAccountKind06(C0A006220094WithTailUsesStatusFixture|C0A00620256080UsesPhaseSensitiveTrailer|CombinedC0A007E027C0E009A240UsesStatusFixture|C0A001E1124AWithC1200074TailUsesWorldStateFixture)' -count=1`
- `go test ./v2/...`

Both passed.

## RPCS3 smoke: v2-rpcs3-20260613-smoke53

Run directory: `.d1/runlogs/v2-rpcs3-20260613-smoke53/`

Purpose: validate the new `c0a006220094` composite matcher under the canonical
RPCS3 Tower flow.

Run setup:

- `uv run tools/rpcs3ctl.py status` showed RPCS3 was not running before
  launch.
- `uv run tools/rpcs3ctl.py network` still showed the expected local split
  STUN and Destiny/Demonware/Bungie host mappings.
- `uv run tools/rpcs3ctl.py discover` found the custom RPCS3 build under
  `.d1/rpcs3-src/build-d1-gdb-llvm19-pbfix-sdlhid-off/...` and Destiny
  `NPUB31202`.
- v2 server:
  `go run ./v2/cmd/d1-v2-server serve -db .d1/v2/server.sqlite -http 127.0.0.1:8080 -https 127.0.0.1:8443 -cert .d1/certs/capture-local/signon-wildcard.crt -key .d1/certs/capture-local/signon-wildcard.key -bap-main 127.0.0.1:10000 -bap-activity 127.0.0.1:30001 -stun 127.0.0.2:3478,127.0.0.2:3074 -world-udp 127.0.0.1:3074 -content-base-url http://127.0.0.1:8080/retail/v1 -trace-dir .d1/runlogs/v2-rpcs3-20260613-smoke53 -seed tower-solo-gold`
- RPCS3 boot:
  `uv run tools/rpcs3ctl.py start --boot-path "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf" --log .d1/runlogs/v2-rpcs3-20260613-smoke53/rpcs3.log --wait-pine 60`
- Tower flow:
  `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir .d1/runlogs/v2-rpcs3-20260613-smoke53`

Flow and visual result:

- The preflow screenshot reached the Destiny title screen and PINE reported
  the game running.
- The canonical flow completed all 40 YAML steps.
- Step 3 waited `87.851s` for character select during initial loading.
- The scripted final screenshot and `final-live.png` reached an in-world
  HUD/radar/XP-bar state with broken/incomplete geometry.
- After an additional 60-second wait, `final-plus60.png` showed orbit with
  Bungie error code `baboon`.
- Stable Tower HUD was not reached.

Final trace summary:

```text
frames=457
conn0 frames=133 selected_events=0
conn1 frames=194 selected_events=138
conn2 frames=42 selected_events=24
conn3 frames=39 selected_events=23
conn4 frames=49 selected_events=12
```

Primary activity selected-account client kinds:

```text
03 11 25 15 15 25 30 0f 0f 0f 0f 0f 0f 0f 0f 25 24 13 15 24 15 24 0f 0f 0f 0f 0f 0f 0f 0f 0f 11 15 06 06 06 06 24 06 06 06 06 06 06 06 0f 06 06 0f 06 06 06 06 06 12 06 15 06 06 06 06 06 2f 06 0f 0f 06 0f 06 0f 0f 0f 0f 06 0f 06 0f 0f 06 24 06 06 25 0f 06 06 0f 0f 06 0f 0f 06 0f 0f 06 0f 0f
```

Selected-account findings:

- The new `c0a006220094` composite matcher was not exercised in this run.
- Exact search found no `c0a006220094` request in smoke53.
- Smoke53 emitted only `c0a006220894` with trailer `00000800` at conn1
  context `83`, frame order `299`.
- Smoke52, by contrast, emitted `c0a006220094` as a 29-byte composite at the
  same frame order.
- Gold has `c0a006220894` with trailer `00000600`, then
  `c0a006220094` with trailer `00000800` and response `0x05/62`.
- The v1 replay has `c0a006220894` with trailer `00000800`, then
  `c0a006202560c0` receiving `0x05/53`, then `c0a006220094` with trailer
  `00000a00` receiving `0x05/62`.

Diff evidence:

- Direct selected-account compare against `tower-solo-gold`:
  `matched=95`, `replaced=22`, `deleted=24`, `inserted=54`.
- `tools/diff_bap_traces.py diff-of-diffs --focus selected` against the v1
  replay and gold:
  `both-exact=50`, `candidate-only=6`, `baseline-only=5`, `shared=65`,
  `different=37`.
- The current branch gap is not a missing direct response to the smoke52
  composite; smoke53 never sent that composite. The immediate RE target is the
  selected-account state condition that makes v2 skip the follow-up
  `c0a006220094` request after `c0a006220894`/`00000800`.

Conclusion:

- The run is negative Tower evidence.
- The `c0a006220094` matcher remains useful for the smoke52 branch, but smoke53
  proves it is branch-dependent and does not solve Tower.

Cleanup:

- RPCS3 was stopped with `uv run tools/rpcs3ctl.py stop`.
- Remaining v2 server PIDs `65426` and `65432` were terminated with SIGTERM.

## Fixture source guardrail

Added `TestPrimaryTowerFixtureSourcesUseNoPeerGoldCapture` in
`v2/internal/bap/fixtures_test.go`.

The test locks the primary Tower fixture path to
`captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl` through
`towerSoloGoldFixtureSource` for selected-account fixtures, generated response
fixtures, retail preface fixtures, director status fixtures, default character
inventory, bootstrap resources, and the named Tower generated-resource pushes.
It also rejects the known peerful June 4 Tower capture
`captures/ps3/traffic/20260604-192525` for the remaining explicit exception
sources, currently the 20260609 activity-state fixture and character-inventory
fallback.

Updated `v2/IMPLEMENTATION_PLAN.md` to check off the primary Tower fixture
source preference while keeping those exceptions visible until better schemas or
no-peer captures replace them.

Verification:

```text
go test ./v2/internal/bap -run TestPrimaryTowerFixtureSourcesUseNoPeerGoldCapture -count=1
go test ./v2/...
```

## 0x7b resource typed body layer

Implemented the current typed layer from
`notes/packet-structs/0x7b-resource-list.md` in `v2/internal/bap/resource.go`:

- shared high-value child token constants for `b5df2907`, `eb4b8439`,
  `e274e8af`, `30d274d2`, `0eb6ac38`, `1d7bb8f6`, and `3e3ace74`;
- `ResourceChildBody`, `OpaqueBitstream`, and `ZeroLengthUpdate`;
- token-specific raw-schema-bitstream builder structs/helpers for account
  container, selected activity, compact activity, character state, runtime item,
  and account/character link children;
- explicit `BuildZeroLengthResourceUpdate` and `ResourceChild.IsZeroLengthUpdate`
  support.

`v2/internal/bap/projector.go` now aliases the inventory projector's local
child-token constants to the shared 0x7b constants.

Added `v2/internal/bap/resource_test.go` coverage for:

- opaque child body copying so fixture-backed schema bitstreams are not aliased;
- zero-length child round-trip through `ResourceList.MarshalPayload` and
  `ParseResourceListPayload`;
- the captured 20260601 change-character teardown frames:
  `2613` p0 `30d274d2` zero-length plus `1d7bb8f6`,
  `2614` p2 `e274e8af` zero-length plus `3e3ace74`, and
  `2616` p4 `eb4b8439` zero-length, twenty `0eb6ac38` runtime-item
  tombstones, and `b5df2907`.

Updated `v2/IMPLEMENTATION_PLAN.md` to check off the current `0x7b`
parent-key/parent-sequence, zero-length tombstone, and known cross-child
reference item. Remaining child bodies are still intentionally opaque where
their schemas are not decoded.

Verification:

```text
go test ./v2/internal/bap -run 'Test(ResourceChildBuildersCopyOpaqueBodies|BuildZeroLengthResourceUpdate|ChangeCharacterZeroLengthChildrenFromCapture|ProjectCharacterInventoryUsesNamedFixtureAndDBRewrites)' -count=1
go test ./v2/...
```

## Selected-account large row fixture boundary

Added a selected-account fixture-boundary guard for the large/opaque row kinds
called out in the v2 plan.

Implementation notes:

- `v2/internal/bap/fixtures.go` now carries
  `selectedAccountLargeOpaqueRowKinds` for guarded row kinds `0x00`, `0x01`,
  `0x02`, `0x04`, `0x05`, `0x12`, `0x17`, `0x18`, `0x25`, `0x26`, and `0x27`.
- `v2/internal/bap/server.go` factors the synthetic fallback into
  `newSelectedAccountMinimalStatusResponse`, with unchanged wire behavior:
  row kind `0x05`, body length `6`.
- `TestSelectedAccountLargeOpaqueRowsStayFixtureBacked` scans every named
  selected-account fixture, verifies the active `tower-solo-gold` source, and
  proves the currently observed guarded rows `0x00`, `0x01`, `0x02`, `0x04`,
  `0x05`, `0x12`, and `0x17` are loaded from capture fixtures. The later
  listed kinds remain in the guard set so future fixture additions do not drift
  into synthetic large-row generation.

Updated `notes/packet-structs/0x08-0x09-selected-account.md` and checked the
plan item in `v2/IMPLEMENTATION_PLAN.md`.

Verification:

```text
go test ./v2/internal/bap -run 'Test(SelectedAccountLargeOpaqueRowsStayFixtureBacked|PrimaryTowerFixtureSourcesUseNoPeerGoldCapture|ResourceChildBuildersCopyOpaqueBodies|BuildZeroLengthResourceUpdate|ChangeCharacterZeroLengthChildrenFromCapture)' -count=1
go test ./v2/...
```

## 0x1c/0x1d and 0x1e/0x1f opaque packet structs

Added first-class packet structs for the remaining fixture-boundary item:

- `v2/internal/bap/packets.go` now names direct BAP ids `0x1c` and `0x1d` as
  `MsgApplicationChallenge` and `MsgApplicationResponse`.
- `ApplicationChallenge` and `ApplicationChallengeResponse` parse and marshal
  only the four-byte big-endian body length plus opaque body bytes.
- `RetailPrefaceRequest` and `RetailPrefaceResponse` parse and marshal the
  `DESTINY\x01` marker plus 120-byte opaque client/server material.
- The existing clear preface server path still prefers the captured `0x1f`
  fixture and falls back to synthetic zero material only if the fixture is
  unavailable.

Added `v2/internal/bap/packets_test.go` capture round-trip coverage:

- May 29 `0x1c/0x1d` challenge pair at frame orders `11462` and `11464`;
- June 8 clear `0x1e/0x1f` preface rows at frame orders `98` and `99`;
- malformed challenge declared-length rejection.

Updated `notes/packet-structs/0x1c-0x1d-application-challenge.md`,
`notes/packet-structs/0x1e-0x1f-retail-preface.md`, and checked the fixture
boundary item in `v2/IMPLEMENTATION_PLAN.md`.

Verification:

```text
go test ./v2/internal/bap -run 'Test(ApplicationChallengeCaptureRoundTrip|RetailPrefaceOpaqueMaterialCaptureRoundTrip|RetailPrefaceResponseShape)' -count=1
go test ./v2/...
```

## Selected-account cross-kind replay guard

Added `TestSelectedAccountFixtureResolutionRejectsCrossKindReplay` in
`v2/internal/bap/fixtures_test.go`.

The test locks down the current v2 rule that selected-account fixture
resolution must not consume broad cross-kind captured response bursts. It
checks every `selectedAccountFixtureByKindOrdinal` entry against an unmapped
request kind and also verifies that heartbeat requests do not consume kind
`0x06` payload-family fixtures and kind `0x06` requests do not consume setup
payloads. This leaves the intentional same-kind ordinal shifts and content-keyed
kind `0x06` family matching as the only fixture widening currently allowed.

Updated `notes/packet-structs/0x08-0x09-selected-account.md` and checked the
diff-of-diffs/cross-kind guardrail in `v2/IMPLEMENTATION_PLAN.md`.

Verification:

```text
go test ./v2/internal/bap -run 'TestSelectedAccountFixtureResolutionRejectsCrossKindReplay|TestSelectedAccountLargeOpaqueRowsStayFixtureBacked' -count=1
go test ./v2/...
```

## RPCS3 smoke: v2-rpcs3-20260613-smoke54

Run directory: `.d1/runlogs/v2-rpcs3-20260613-smoke54/`

Purpose: no-code rerun after smoke53 to determine whether the skipped
`c0a006220094` branch was deterministic or timing/branch-variable.

Server command:

```text
go run ./v2/cmd/d1-v2-server serve -db .d1/v2/server.sqlite -http 127.0.0.1:8080 -https 127.0.0.1:8443 -cert .d1/certs/capture-local/signon-wildcard.crt -key .d1/certs/capture-local/signon-wildcard.key -bap-main 127.0.0.1:10000 -bap-activity 127.0.0.1:30001 -stun 127.0.0.2:3478,127.0.0.2:3074 -world-udp 127.0.0.1:3074 -content-base-url http://127.0.0.1:8080/retail/v1 -trace-dir .d1/runlogs/v2-rpcs3-20260613-smoke54 -seed tower-solo-gold
```

RPCS3 command:

```text
uv run tools/rpcs3ctl.py start --boot-path "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf" --log .d1/runlogs/v2-rpcs3-20260613-smoke54/rpcs3.log --wait-pine 60
uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml --output-dir .d1/runlogs/v2-rpcs3-20260613-smoke54
```

Pre-run RPCS3 network check:

- `DNS address`: `127.0.0.1`
- `Internet enabled`: `Connected`
- `PSN status`: `RPCN`
- active swap list routed Demonware/STUN hostnames to `127.0.0.1` or
  `127.0.0.2`.

Flow result: script status `ok`; sign-on, character select, Director launch,
and activity BAP all completed from the automation perspective.

Visual result:

- `038-screenshot.png` at 25 seconds post-launch was still ship flight.
- `040-screenshot.png` at 45 seconds post-launch was black loading with
  spinner.

Trace summary:

- total BAP frames: `341`
- main conn0: `179` frames
- primary activity conn1: `144` frames, including `138` selected-account
  events
- retry activity conn2: `18` frames, including `14` selected-account events

Selected-account branch result:

- Primary conn1 client kind prefix:
  `03 11 25 15 25 15 30 0f 0f 0f 0f 0f 25 ...`
- This matches the v1 replay early ordering, unlike smoke53's
  `03 11 25 15 15 25 30 ...` branch.
- `analyze_selected_account.py` reports exact-prefix score `32` against
  `.d1/runlogs/rpcs3-tower-20260610-live06-arm-signon8443/decrypted_bap.jsonl`.
- The late `c0a006220094 -> 0x05/62` path was exercised at conn1/order `256`
  in the compact selected-account view.

Diff finding:

- `diff-of-diffs --focus selected` still marks the second selected-account
  heartbeat as candidate-only by one body byte: v2 has the `0x2e0` value where
  gold/v1 use `0x2a0`.
- Because smoke54 reached the v1-like early ordering and still black-loaded,
  the smoke53 early skip of `c0a006220094` is not a stable server regression.
  The active blocker remains late selected-account/activity state generation
  and safe fixture dispatch for later `0x06`, `0x05`, `0x0b`, `0x12`, `0x24`,
  reconnect, and state rows.

Cleanup:

- Stopped RPCS3 with `uv run tools/rpcs3ctl.py stop`.
- Stopped the v2 server with interrupt after RPCS3 closed the connections.

## Selected-account struct coverage after smoke54

Re-read the open v2 plan items and re-ran selected-account trace analysis for
smoke54 against both the current no-peer gold capture and the v1 replay
baseline.

Commands:

```text
python3 tools/diff_bap_traces.py summary .d1/runlogs/v2-rpcs3-20260613-smoke54/decrypted_bap.jsonl
python3 tools/diff_bap_traces.py summary captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl
python3 tools/diff_bap_traces.py summary .d1/runlogs/rpcs3-tower-20260610-live06-arm-signon8443/decrypted_bap.jsonl
python3 tools/analyze_selected_account.py --compare --live-jsonl --limit 130 --response-body-max 80 .d1/runlogs/v2-rpcs3-20260613-smoke54/decrypted_bap.jsonl captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl .d1/runlogs/rpcs3-tower-20260610-live06-arm-signon8443/decrypted_bap.jsonl
python3 tools/diff_bap_traces.py diff-of-diffs --focus selected --limit 140 .d1/runlogs/v2-rpcs3-20260613-smoke54/decrypted_bap.jsonl .d1/runlogs/rpcs3-tower-20260610-live06-arm-signon8443/decrypted_bap.jsonl captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl
```

The analysis did not identify a safe new late selected-account runtime mapping.
The tempting gold `0x05/63 + 0x0b/1691` world-state response near the
`c0a001e1124a` family remains branch-sensitive: smoke54 reaches a split
`c1200074`/`c12000b4` shape, and the v1 replay shows similar split/composite
traffic. Mapping that shape directly onto the nearby gold world-state burst
would be a hard-coded branch substitution rather than semantic state
generation.

Implemented a smaller schema-forward step in `v2/internal/bap/packets.go`:

- `SelectedAccountRequest.Marshal`
- `NewSelectedAccountRequest`
- `NewSelectedAccountResponse`
- `SelectedAccountUint32Body`
- `SelectedAccountPeerLeaveBody`
- `SelectedAccountStatus05Body`

Added capture-backed tests in `v2/internal/bap/packets_test.go` using June 8
no-peer Tower rows:

- frame order `310`: `0x30` refresh-inspirations request, 4-byte scalar body,
  trailer `80000000`
- frame order `518`: terminal `0x0e` peer-leave request, selector `0x0b`,
  tail key `00248d7586d40000`, trailer `141c102a`
- frame order `379`: row-kind `0x05` status response, 63-byte body with a
  selector/status word plus opaque tail

Updated `v2/IMPLEMENTATION_PLAN.md` and
`notes/packet-structs/0x08-0x09-selected-account.md` to reflect the new struct
coverage.

Verification:

```text
go test ./v2/internal/bap -run 'TestSelectedAccount(RequestCaptureRoundTrip|PeerLeaveBodyCaptureRoundTrip|Status05BodyCaptureRoundTrip)' -count=1
go test ./v2/...
```

## Selected-account setup and auth-update struct coverage

Added the next selected-account body helpers from
`notes/packet-structs/0x08-0x09-selected-account.md`:

- `SelectedAccountSetup03Body`, including the fixed 238-byte setup body and the
  currently named rewrite spans at body `+0x04`, `+0x0b`, `+0x10`, `+0x18`,
  `+0x30`, `+0xd1`, and `+0xe0`.
- `ParseSelectedAccountSetup03Request`, so code that needs setup body fields can
  validate the `0x03` envelope and body shape together.
- `SelectedAccountClientAuthoritativeDataUpdateBody`, representing `0x15`
  bodies as selector-plus-opaque-tail when at least four bytes are present, and
  as opaque short bodies otherwise.

Refactored `v2/internal/bap/selected_account_rewrite.go` so setup span rewrite,
identity extraction, and derived-field rewrite use the typed setup parser and
named offsets. This should preserve current behavior while making future Tower
state modeling less dependent on anonymous packet offsets.

Capture-backed tests added in `v2/internal/bap/packets_test.go`:

- frame order `269`: setup `0x03` request, body length `238`, account identity
  `00248d7586d40000`
- frame order `335` / context `15`: `0x15` body with selector word and
  9-byte opaque tail
- frame order `344` / context `17`: `0x15` short 2-byte body without selector

Verification:

```text
go test ./v2/internal/bap -run 'TestSelectedAccount(Setup03BodyCaptureRoundTrip|ClientAuthoritativeDataUpdateBodyCaptureRoundTrip|RequestCaptureRoundTrip|PeerLeaveBodyCaptureRoundTrip|Status05BodyCaptureRoundTrip|SetupZeroIdentityRewrite|SetupRewriteAppliesToLaterHeartbeatStatus)' -count=1
```

## Selected-account small control body helpers

Tried to spawn a read-only subagent for late selected-account divergence
analysis, but the environment still reported `agent thread limit reached`, so
continued locally.

Added more typed selected-account body helpers in `v2/internal/bap/packets.go`:

- `SelectedAccountByteBody` for one-byte `0x0f` keepalive request bodies.
- `SelectedAccountUint64Body` for eight-byte `0x11` state-refresh bodies.
- `SelectedAccountUint32PairBody` for observed 8-byte pair bodies such as
  `0x23` connectivity reports.
- `SelectedAccountClientIdentityUpdateBody` for the 40-byte `0x16`
  client-identity update shape observed in the June 9 capture.

Capture-backed tests now cover these rows:

- June 8 `20260608-231701`, frame order `316`, context `9`: `0x0f`, one-byte
  body `00`, trailer `00000000`.
- June 8 frame order `283`, context `4`: `0x11`, eight zero body bytes,
  trailer `80000003`.
- June 8 frame order `335`, context `14`: `0x13`, u32 body `0`, trailer
  `800000fb`.
- June 8 frame order `335`, context `13`: `0x24`, u32 body `0`, trailer
  `00000003`.
- June 9 `20260609-154432`, frame order `508`, context `5`: `0x16`, 40-byte
  client-identity update with selected key `00248d7586d40000`.
- June 9 frame order `2480`, context `35`: `0x23`, pair body
  `0x20/0xfc0fe6da`, trailer `c97e0000`.

Re-ran late selected-account analysis locally:

```text
python3 tools/analyze_selected_account.py --compare --live-jsonl --limit 170 --response-body-max 96 .d1/runlogs/v2-rpcs3-20260613-smoke54/decrypted_bap.jsonl captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl .d1/runlogs/rpcs3-tower-20260610-live06-arm-signon8443/decrypted_bap.jsonl
python3 tools/diff_bap_traces.py diff-of-diffs --focus selected --limit 180 .d1/runlogs/v2-rpcs3-20260613-smoke54/decrypted_bap.jsonl .d1/runlogs/rpcs3-tower-20260610-live06-arm-signon8443/decrypted_bap.jsonl captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl
```

The analysis did not identify a safe new runtime response mapping. Smoke54
still follows the v1-like early sequence through `c0a006220094 -> 0x05/62`,
but the missing or phase-shifted Tower world-state burst remains tied to
branch-sensitive kind-`0x06` request shapes and should not be filled by broad
keepalive statuses, cross-kind fixture replay, or direct gold branch
substitution.

## Selected-account heartbeat fixture guard

The Tower blocker notes and smoke54 diff-of-diffs call out a one-byte drift in
an early `0x25` heartbeat body. v1 already treated `0x25` as content-keyed with
specific dynamic spans, but v2 was still resolving heartbeat fixtures by
kind/ordinal. Tightened that path without adding a new response mapping.

Implemented in `v2/internal/bap/packets.go` and
`v2/internal/bap/fixtures.go`:

- `SelectedAccountHeartbeatBody`, preserving the opaque body while naming
  body words `0` and `1`.
- `NormalizedBody`/`StableEqual` using the known dynamic spans
  `8:16`, `526:535`, `562:576`, `981:990`, and `1279:1292`.
- `selectedAccountHeartbeatPayloadsMatch`, which ignores service-token drift
  but requires variant/body length, normalized body, and trailer equality.
- `selectedAccountFixtureNamesForRequest` now requires that normalized heartbeat
  match before returning the captured heartbeat fixture.

Added tests for:

- June 8 frame order `283`, context `5`: `0x25` heartbeat body length `1311`,
  word0 `0`, word1 `0xc04017a8`, trailer `011c9dc5`.
- Dynamic-span drift still matches.
- Stable adjacent bytes, word0, or trailer changes reject the heartbeat fixture.

Verification:

```text
go test ./v2/internal/bap -run 'TestSelectedAccount(HeartbeatBodyCaptureRoundTripAndNormalization|HeartbeatFixtureResolutionUsesNormalizedBody|FixtureLiveTokenRewrite|FixtureKindOrdinalCoverage)' -count=1
```

## Selected-account kind 0x06 body helper

Added `SelectedAccountSensorSenseUpdateBody` and
`ParseSelectedAccountSensorSenseUpdateRequest` in
`v2/internal/bap/packets.go`. The helper intentionally keeps the
`sensor_sense_update` body opaque, but names the first big-endian word and adds
safe body length, prefix, and tail accessors so future schema work does not have
to keep slicing selected-account envelopes by hand.

Refactored the existing narrow selected-account kind `0x06` fixture matchers in
`v2/internal/bap/fixtures.go` to parse through the helper. This preserved the
current content-keyed behavior: exact short bodies still use the existing
phase-sensitive trailer rules, large rows still match only on stable prefixes
and compatible trailer classes, and the A002/621094 plus C0A composite families
remain narrow branch-specific matches rather than ordinal fallback.

Added `TestSelectedAccountSensorSenseUpdateBodyCaptureRoundTrip` against the
capture-backed `tower-solo-gold-selected-account-kind-06-13` fixture. The test
covers request/body round-trip, prefix/tail accessors, immutable prefix copies,
wrong-kind rejection, and short-body rejection.

Verification:

```text
go test ./v2/internal/bap -run 'TestSelectedAccount(SensorSenseUpdateBodyCaptureRoundTrip|Kind06|LargeKind06|Heartbeat)' -count=1
go test ./v2/...
go test ./...
```

## Selected-account prefix-family analyzer

Added a repeatable prefix-family mode to
`tools/analyze_selected_account.py` for late kind-`0x06` branch work:

- Request and event summaries now retain selected-account body hex.
- `--prefix-family <hex>[,<hex>...]` finds kind-`0x06` client requests whose
  body starts with any listed prefix.
- `--prefix-before` and `--prefix-after` print nearby chronological
  selected-account request/response events, avoiding misleading inferred
  grouping when responses are delayed or released after a neighboring request.
- `--prefix-only` suppresses the normal full stream dump for focused triage.

Verification:

```text
python3 -m py_compile tools/analyze_selected_account.py
python3 tools/analyze_selected_account.py --prefix-only --prefix-family 000000000031986286c0a000e1124a,000000000031986286c0a001e1124a --prefix-before 3 --prefix-after 6 .d1/runlogs/v2-rpcs3-20260613-smoke54/decrypted_bap.jsonl captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl .d1/runlogs/rpcs3-tower-20260610-live06-arm-signon8443/decrypted_bap.jsonl
```

The focused output confirms the current world-state temptation is still
branch-sensitive, not a safe direct fixture mapping:

- smoke54/v2 primary conn1 has one `c0a000e1124a` hit at order `252`, context
  `60`, body length `85`, trailer `00000030`; the following selected-account
  responses are only the later `c12000b4` `0x01/302` and `0x02/5` burst.
- the v1 replay comparator has the same body length `85`/trailer `00000030`
  shape at order `220`, context `58`, again followed by the same
  `c12000b4` `0x01/302` and `0x02/5` burst.
- `tower-solo-gold` reaches the `0x05/63 + 0x0b/1691` world-state burst after
  an adjacent pair: `c0a000e1124a` body length `223`, trailer `0000000c`,
  followed by `c0a001e1124a` body length `57`, trailer `0000000c`.

This supports keeping the smoke54 85-byte shape silent for now rather than
mapping it directly to the nearby gold world-state fixture. The next server-side
change should model the branch condition or find a capture-backed live shape
that actually matches the response-bearing `223 + 57` neighborhood.

## Selected-account resolution trace events

Added a logging-only selected-account resolution event to v2 BAP JSONL traces.
For each selected-account request decision, the server now writes a
`state_event` named `selected_account_resolution` with the live request kind,
ordinal, request context, body length, trailer, fixture candidates, response row
kinds/body lengths/contexts when it answers, and the final decision:
`fixture_burst`, `minimal_status`, `late_poll_minimal_status`, or `silent`.

This is intended to make packet-ID diffs, byte-level diffs, and diff-of-diffs
easier to interpret without inferring fixture behavior from wire rows alone.
The change does not alter selected-account packet selection or response bytes.

Verification:

```text
go test ./v2/internal/bap -run 'TestFrameTracer|TestSelectedAccount' -count=1
```

## RPCS3 smoke: v2-rpcs3-20260613-smoke55

Run directory:

- `.d1/runlogs/v2-rpcs3-20260613-smoke55/`

Server command shape:

```text
go run ./v2/cmd/d1-v2-server serve \
  -db .d1/v2/server.sqlite \
  -http 127.0.0.1:8080 \
  -https 127.0.0.1:8443 \
  -cert .d1/certs/capture-local/signon-wildcard.crt \
  -key .d1/certs/capture-local/signon-wildcard.key \
  -bap-main 127.0.0.1:10000 \
  -bap-activity 127.0.0.1:30001 \
  -stun 127.0.0.2:3478,127.0.0.2:3074 \
  -world-udp 127.0.0.1:3074 \
  -content-base-url http://127.0.0.1:8080/retail/v1 \
  -trace-dir .d1/runlogs/v2-rpcs3-20260613-smoke55 \
  -seed tower-solo-gold
```

RPCS3 was started with the known SignOn `8443` patched ELF:

```text
python3 tools/rpcs3ctl.py start \
  --boot-path "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf" \
  --log .d1/runlogs/v2-rpcs3-20260613-smoke55/rpcs3.log \
  --wait-pine 60

uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml \
  --output-dir .d1/runlogs/v2-rpcs3-20260613-smoke55
```

Visual result: the deterministic flow reached Tower/in-world HUD briefly, then
the client went back through black loading and finally returned to orbit with
Bungie error `baboon`. Relevant screenshots include:

- `.d1/runlogs/v2-rpcs3-20260613-smoke55/036-screenshot.png`: ship/flight.
- `.d1/runlogs/v2-rpcs3-20260613-smoke55/038-screenshot.png`: in-world/Tower-ish
  HUD state with graphics corruption.
- `.d1/runlogs/v2-rpcs3-20260613-smoke55/040-screenshot.png`: partial
  in-world HUD/radar/loading spinner before loss.
- `.d1/runlogs/v2-rpcs3-20260613-smoke55/final-live-after-abort.png`: orbit
  error overlay with code `baboon`.

Protocol result: the session was terminated by activity/world connection state,
not by graphics. The primary activity BAP session closed client-side:

- `activity-2` opened at `07:28:11`.
- `activity-2` closed at `07:29:51`.
- retry activity sessions opened afterward: `activity-3`, `activity-4`, and
  `activity-5`.

The main BAP connection later sent `0xab` at context `102` with a 2364-byte
payload. Decoding strings from that payload showed both the local main/activity
endpoints and repeated no-connection status:

```text
Mon_06082026_200752_567300@x64@tiger.service@N15C04VM0431
Sat_06132026_072325_000001@ps3@User@000000000000
127.0.0.1:10000
127.0.0.1:30001
NO CONNECTION
NO CONNECTION
```

The selected-account resolution rows identify the branch that led into the
termination. Around request contexts `55..61`, v2 stayed silent on a non-gold
world-state neighborhood:

```text
ctx55 kind 0x12 body_len 83 trailer 00000000 -> silent
ctx56 kind 0x06 body_len 16 trailer 00000300 -> silent
ctx57 kind 0x15 body_len 13 trailer 00c40940 -> silent
ctx58 kind 0x06 body_len 210 trailer 00000500 -> silent
ctx59 kind 0x06 body_len 57 trailer 0000000c -> silent
ctx60 kind 0x06 body_len 22 trailer 00000008 -> silent
ctx61 kind 0x06 body_len 22 trailer 00000008 -> 0x01/302 + 0x02/5
```

The gold no-peer Tower capture at the analogous point has a different
response-bearing shape:

```text
ctx43 kind 0x12 body_len 83 trailer 00000000
ctx44 kind 0x15 body_len 13 trailer 00c40940
ctx45 kind 0x06 body_len 223 trailer 0000000c
ctx46 kind 0x06 body_len 57 trailer 0000000c
server -> 0x05/63 + 0x0b/1691
ctx47 kind 0x06 body_len 22 trailer 00000008
server -> 0x01/302 + 0x02/5
```

Smoke55 did eventually emit one `0x0b/1691`, but it was on the later
branch-shifted `c0a006210e4a` request at context `84`, after the stream had
already drained through `0x12`, silent `0x2f`, and many silent `0x0f`/`0x06`
polls. That is too late and in the wrong branch family to hold the activity
session stable.

Commands used for the diagnosis:

```text
python3 tools/diff_bap_traces.py summary .d1/runlogs/v2-rpcs3-20260613-smoke55/decrypted_bap.jsonl

python3 tools/analyze_selected_account.py --prefix-only \
  --prefix-family 000000000031986286c0a000e1124a,000000000031986286c0a001,000000000031986286c0a006210e4a,000000000031986286c0a006220094 \
  --prefix-before 5 --prefix-after 10 \
  .d1/runlogs/v2-rpcs3-20260613-smoke55/decrypted_bap.jsonl \
  captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl \
  .d1/runlogs/rpcs3-tower-20260610-live06-arm-signon8443/decrypted_bap.jsonl

jq -r 'select(.kind=="bap_frame" and .conn_index==0 and .id==171 and .context==102) | .payload_hex' \
  .d1/runlogs/v2-rpcs3-20260613-smoke55/decrypted_bap.jsonl | xxd -r -p | strings -a
```

The first trace summary taken at the failure boundary showed `462` BAP frames:
main conn0 had `137` frames, primary activity conn1 had `191` frames and `137`
selected-account events, and retry activity conns 2/3/4 opened afterward.
Because RPCS3/server were left running after the visible error, the aggregate
trace later grew to `632` frames with post-failure main keepalives and retry
traffic. For this issue, treat the root failure as the activity close at
`07:29:51` plus the main `0xab` `NO CONNECTION` status, not the later
keepalive tail.

Conclusion: Tower entry is proven, but stable Tower session retention is not.
The next fix should model the branch condition or add a capture-backed live
shape for the late `c0a000e1124a`/`c0a001...` neighborhood. Do not solve this
with broad cross-kind fixture replay, automatic late-poll minimal statuses, or
ordinal fallback for content-keyed kind-`0x06` requests.

## Selected-account `c0a00161124a` sibling matcher

Implemented a narrow kind-`0x06` world-state sibling matcher in
`v2/internal/bap/fixtures.go`.

The guarded mapping is:

- captured fixture request: `SAFixtureTowerSoloKind06_20`
- captured body: exact 57-byte `c0a001e1124a` body
- captured trailer: `0000000c`
- live sibling body: exact 57-byte `c0a00161124a` body
- live trailer: `0000000c`
- allowed live scalar variants in the `...0642xx94...` span: `0x20`, `0x24`,
  `0x28`
- fixture response burst: `0x05/63 + 0x0b/1691`

The matcher rejects mutated body bytes and wrong trailers. It does not broaden
kind-`0x06` dispatch, does not add ordinal fallback, and does not change
keepalive fallback behavior.

Verification:

```text
gofmt -w v2/internal/bap/fixtures.go v2/internal/bap/fixtures_test.go

go test ./v2/internal/bap -run 'TestSelectedAccountKind06(C0A00161124AWorldStateSibling|C0A001E1124A|C0A006220094|Combined|FixtureLookup|A002|Large|C0A00620256080)' -count=1

go test ./v2/...
go test ./...
```

## RPCS3 smoke: v2-rpcs3-20260613-smoke56

Run directory:

- `.d1/runlogs/v2-rpcs3-20260613-smoke56/`

Server command shape:

```text
go run ./v2/cmd/d1-v2-server serve \
  -db .d1/v2/server.sqlite \
  -http 127.0.0.1:8080 \
  -https 127.0.0.1:8443 \
  -cert .d1/certs/capture-local/signon-wildcard.crt \
  -key .d1/certs/capture-local/signon-wildcard.key \
  -bap-main 127.0.0.1:10000 \
  -bap-activity 127.0.0.1:30001 \
  -stun 127.0.0.2:3478,127.0.0.2:3074 \
  -world-udp 127.0.0.1:3074 \
  -content-base-url http://127.0.0.1:8080/retail/v1 \
  -trace-dir .d1/runlogs/v2-rpcs3-20260613-smoke56 \
  -seed tower-solo-gold
```

RPCS3 was started with the known SignOn `8443` patched ELF and the canonical
Tower flow:

```text
uv run tools/rpcs3ctl.py start \
  --boot-path "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf" \
  --log .d1/runlogs/v2-rpcs3-20260613-smoke56/rpcs3.log \
  --wait-pine 60

uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_launch_tower.yml \
  --output-dir .d1/runlogs/v2-rpcs3-20260613-smoke56
```

The YAML flow completed. The smoke56 flow took a gold-like 57-byte
`c0a001e1124a` branch rather than the smoke55 `c0a00161124a` sibling, so the
new sibling matcher was not exercised by this run. The important behavior did
land before the old failure window:

```text
ctx54 kind 0x12 body_len 83 trailer 00000000 -> silent
ctx55 kind 0x15 body_len 13 trailer 00c40940 -> silent
ctx56 kind 0x06 body_len 223 trailer 0000000a -> silent
ctx57 kind 0x06 body_len 57 trailer 0000000c
  -> tower-solo-gold-selected-account-kind-06-20
  -> 0x05/63 + 0x0b/1691
ctx58 kind 0x06 body_len 22 trailer 00000008
  -> tower-solo-gold-selected-account-kind-06-21
  -> 0x01/302 + 0x02/5
```

Trace summary after the run:

```text
.d1/runlogs/v2-rpcs3-20260613-smoke56/decrypted_bap.jsonl: frames=489
  conn0: frames=129 selected_events=0 first=07:50:24.914 last=07:53:31.151
  conn1: frames=201 selected_events=145 first=07:53:31.655 last=07:55:19.366
  conn2: frames=40 selected_events=24 first=07:55:19.784 last=07:55:46.651
  conn3: frames=41 selected_events=23 first=07:55:47.091 last=07:56:13.954
  conn4: frames=78 selected_events=11 first=07:56:14.383 last=07:58:18.491
```

The primary activity BAP connection therefore stayed open and active for about
108 seconds after handoff. This resolves the original 30-45 second Tower
session termination as a missing/late selected-account world-state response
problem, not a graphics corruption problem.

The later failure is still the same activity/world disconnect class, just past
the requested 60-second window. The post-wait screenshot
`.d1/runlogs/v2-rpcs3-20260613-smoke56/post-plus90.png` shows the orbit
`baboon` overlay. Main `0xab` context `99` has payload length `2383`; decoding
strings from it shows the local endpoints and repeated no-connection state:

```text
Mon_06082026_200752_567300@x64@tiger.service@N15C04VM0431
Sat_06132026_074859_000001@ps3@User@000000000000
127.0.0.1:10000
127.0.0.1:30001
NO CONNECTION
NO CONNECTION
```

Conclusion: the 30-45 second termination is explained and moved past the
60-second target. Stable long-running Tower retention still needs the next
post-`07:55:19` activity retry/state branch modeled or fixture-backed without
broad replay fallback.

## Tower activity termination after smoke56

Time: 2026-06-13 continuation

User-visible report: the client reached the Tower for a short window, then went
to a black loading screen and eventually returned `baboon`. Treat the graphics
corruption as unrelated; the protocol evidence says the selected-account
activity session is being abandoned.

Additional narrow fixture bridges were added for late kind-`0x06` sibling
requests that showed up in smoke56/smoke57:

- `c0a00621104a` with trailer `00000600` can consume the captured
  `c0a00861024a` short world-state fixture (`0x0b/18 + 0x01/302 + 0x02/5`).
- `c0a00660257fc0` with trailer `00000380` or `00000400` can consume the
  captured `c0a005210e4a` world-state fixture
  (`0x0b/1691 + 0x01/302 + 0x02/5`).
- `c0a006610e4a` with trailer `00000480` can consume the captured
  `c0a00861024a` short world-state fixture.

Verification after these matchers:

```text
go test ./v2/internal/bap -run 'TestSelectedAccountKind06(C0A00660257FC0WorldStateSibling|C0A006610E4AShortWorldStateSibling|C0A00621104ALateShortWorldStateSibling|C0A00161124AWorldStateSibling|C0A001E1124A|C0A006220094|Combined|FixtureLookup|A002|Large|C0A00620256080)' -count=1
go test ./v2/...
go test ./...
```

Smoke57 still terminated:

```text
.d1/runlogs/v2-rpcs3-20260613-smoke57/decrypted_bap.jsonl
conn1 activity: 09:19:39.181 -> 09:21:15.983, about 97s
then retry activity connections and main `0xab`
```

Smoke58 also still terminated:

```text
.d1/runlogs/v2-rpcs3-20260613-smoke58/decrypted_bap.jsonl
conn1 activity: 09:33:44.373 -> 09:35:23.107, about 99s
conn2/conn3/conn4 retry activity streams followed
main connection then sent `0xab`
```

The terminal primary-activity tail in smoke58 was:

```text
ctx90 kind 0x06 c0a00660256040 trailer 00000480 -> silent
ctx91 kind 0x06 c0a00660255fffe trailer 00000a00 -> silent
ctx92 kind 0x0f -> silent
ctx93 kind 0x06 c0e009a240...0048420 trailer 00000140 -> silent
ctx94 kind 0x0f -> silent
ctx95 kind 0x0f -> silent
ctx96 kind 0x0f -> silent
activity conn1 closes, retry activity conn2 opens
```

The main server socket did not die. It continued answering `0xfa/0xfb`
keepalives after the activity stream closed, and the eventual `0xab` on the
main connection is the client reporting the game-world connection failure.

Diffing against `tower-solo-gold` shows the missing progression. Gold continues
past this phase with late world-state/heartbeat/terminal rows such as:

```text
... kind 0x15, kind 0x20, kind 0x19, kind 0x12, kind 0x25, kind 0x0e
```

and receives late selected-account response bursts including:

```text
0x05/45 + 0x0b/18 + 0x01/302 + 0x02/5
0x05/22
0x05/103 + 0x0b/1701 + 0x17/1538
```

Smoke58 never reaches that normal tail; packet-sequence and diff-of-diffs
instead show gold's late tail replaced by repeated local `0x0f` keepalives.
That is the protocol reason for the black-loading-to-`baboon` behavior: v2 is
not yet producing the late selected-account state/heartbeat continuation that
keeps the Tower activity session valid.

This is not fixed by broad keepalive fallback. Smoke45 already tried the
automatic late `0x0f -> 0x05/6` minimal-status path and still ended in Baboon
with extra candidate-only minimal-status spam. The remaining work is to model
or narrowly fixture the late world-state family that drives the client from the
silent `c0a00660256...`/`c0e009a240...` polls into the normal
`0x15/0x20/0x19/0x12/0x25/0x0e` close/transition sequence.

## Tower activity termination after smoke59/smoke60

Time: 2026-06-13 continuation

Additional narrow selected-account bridges were added from the latest activity
tails:

- `c0a006210e4a` with trailer `00000380` now selects the captured
  `tower-solo-gold-selected-account-kind-06-37` world-state follow-up burst.
- `c0a00660257fe080000000` with trailer `00000700` can consume the captured
  `c0a00660257fe0a0400000` membership fixture
  (`tower-solo-gold-selected-account-kind-06-45`, response `0x05/74`).

Verification after these changes:

```text
go test ./v2/internal/bap -run 'TestSelectedAccountKind06(C0A006210E4A|C0A00660257FE0|C0A00660257FC0|C0A006610E4A|C0A00621104A|C0A00161124A|C0A001E1124A|C0A006220094|Combined|FixtureLookup|A002|Large|C0A00620256080)' -count=1
go test ./v2/...
```

Smoke59 still did not hold Tower:

```text
.d1/runlogs/v2-rpcs3-20260613-smoke59/decrypted_bap.jsonl
conn0 main:     09:50:54.811 -> 09:55:21.050
conn1 activity: 09:55:21.551 -> 09:56:51.069, 173 frames, 123 selected events
conn2 retry:    09:56:51.518 -> 09:57:18.399
conn3 retry:    09:57:18.831 -> 09:57:45.734
conn4 main:     09:57:46.170 -> 10:06:52.713, includes later `0xab`
```

The primary activity stream tail included silent late selected-account requests:

```text
ctx83 kind 0x06 c0a00660257fe080000000 trailer 00000700 -> silent before the new membership bridge
ctx84 kind 0x06 c0a00660254810 trailer 00000400 -> silent
ctx85 kind 0x06 c0e009a240...0040420 trailer 00000120 -> silent
ctx86-88 kind 0x0f -> silent
```

Smoke60 with the new membership bridge progressed further but still failed:

```text
.d1/runlogs/v2-rpcs3-20260613-smoke60/decrypted_bap.jsonl
conn0 main:     10:15:15.404 -> 10:18:38.002
conn1 activity: 10:18:38.460 -> 10:20:16.427, 190 frames, 138 selected events
conn2 retry:    10:20:16.861 -> 10:20:43.734
conn3 retry:    10:20:44.160 -> 10:21:11.077
conn4 main:     10:21:11.681 -> 10:21:51.916, includes later `0xab`
```

The smoke60 primary activity stream reached the later world-state branch before
going silent:

```text
ctx84 kind 0x06 c0a006210e4a trailer 00000580 -> 0x0b/1691
ctx90 kind 0x06 c0a00660257fc0 trailer 00000280 -> silent
ctx91 kind 0x06 c0a00660255050... trailer 00000600 -> silent
ctx92 kind 0x06 c0e009a240...0040420 trailer 00000140 -> silent
ctx93-95 kind 0x0f -> silent
ctx96 kind 0x06 c0a006610e4a trailer 00000380 -> silent
ctx97 kind 0x06 c0e009a240...0048420 trailer 00000160 -> silent
```

Current conclusion: the server process, TLS, STUN, and main BAP connection are
not terminating. Main BAP continues answering keepalives; the later `0xab` is
the client reporting that the activity/world connection failed. The Tower
black-loading-to-`baboon` behavior is caused by v2 leaving the late
selected-account activity state stream without the required continuation
responses. Compared with `tower-solo-gold`, v2 still fails before the normal
late `0x15/0x20/0x19/0x12/0x25/0x0e` transition tail and its response bursts.

## Tower activity termination smoke61/smoke62 continuation

Time: 2026-06-13 continuation

Smoke61 used the same RPCS3 Tower flow and showed that the previous
`c0a00660257fc0` branch had shifted again:

```text
.d1/runlogs/v2-rpcs3-20260613-smoke61/decrypted_bap.jsonl
conn0 main:     10:31:40.358 -> 10:35:02.316
conn1 activity: 10:35:02.827 -> 10:36:39.695, 185 frames, 133 selected events
conn2 retry:    10:36:40.129 -> 10:36:40.130
```

The primary activity tail reached:

```text
ctx80 kind 0x06 c0a006210e4a trailer 00000500 -> 0x0b/1691
ctx87 kind 0x06 c0a00660257fc0 trailer 00000300 -> silent
ctx88 kind 0x06 c0a00660255050... trailer 00000700 -> silent
ctx89 kind 0x06 c0e009a240...0040420 trailer 00000120 -> silent
ctx94 kind 0x06 c0e009a240...003087250 trailer 00000200 -> silent
```

The `c0a00660257fc0` body is the same exact late world-state sibling already
seen with trailers `00000280`, `00000380`, and `00000400`, so v2 now allows the
same narrow body matcher to consume trailer `00000300` as well. This still maps
only to `tower-solo-gold-selected-account-kind-06-37`, producing the captured
`0x0b/1691 + 0x01/302 + 0x02/5` burst, and does not broaden unrelated kind
`0x06` polls.

Verification:

```text
go test ./v2/internal/bap -run 'TestSelectedAccountKind06(C0A00660257FC0WorldStateSibling|C0A006610E4AShortWorldStateSibling|C0A006210E4A|C0A00660257FE0|C0A00621104A|C0A00161124A|C0A001E1124A|C0A006220094|Combined|FixtureLookup|A002|Large|C0A00620256080)' -count=1
go test ./v2/...
```

Smoke62 with that matcher no longer failed on `c0a00660257fc0/00000300`; it
walked the older replay-like late branch and answered both the late world-state
and short-world-state sibling requests:

```text
.d1/runlogs/v2-rpcs3-20260613-smoke62/decrypted_bap.jsonl
conn0 main:     10:43:06.502 -> 10:46:16.060
conn1 activity: 10:46:16.637 -> 10:48:05.653, 206 frames, 150 selected events
conn2 retry:    10:48:06.060 -> 10:48:32.939
conn3 retry:    10:48:33.372 -> 10:49:00.261
conn4 retry:    10:49:00.693 -> 10:49:58.958
```

Key smoke62 tail:

```text
ctx83 kind 0x06 c0a00660257fc0 trailer 00000380 -> 0x0b/1691 + 0x01/302 + 0x02/5
ctx84 kind 0x06 c0a00660255050... trailer 00000800 -> silent
ctx86 kind 0x06 c0a006220894 trailer 00000b00 -> silent
ctx89 kind 0x06 c0e009a240...0040420 trailer 00000120 -> silent
ctx92 kind 0x06 c0a006610e4a trailer 00000480 -> 0x0b/18 + 0x01/302 + 0x02/5
ctx95 kind 0x06 c0e009a240...0048420 trailer 00000140 -> silent
ctx99 kind 0x06 c0e009a240...0050420 trailer 00000160 -> silent
ctx101 kind 0x25 heartbeat -> silent
ctx102 kind 0x12 -> silent
ctx103 kind 0x06 c0a006620894 trailer 00000a00 -> silent
ctx105 kind 0x06 c0e009a240...0058420 trailer 00000180 -> silent
```

Visual result: smoke62 reached the Tower Plaza load/entry screen and was still
alive through the scripted 45-second post-launch checkpoint, but the manual
hold later showed orbit with `baboon` in
`.d1/runlogs/v2-rpcs3-20260613-smoke62/hold-plus-75s.png`.

Interpretation:

- The original short 30-45 second Tower activity close was the missing late
  `c0a000e1124a`/`c0a001...` world-state burst documented above and fixed by
  the guarded `c0a00161124a` sibling matcher.
- The current smoke62 failure is later. The client keeps the primary activity
  BAP stream open for about 109 seconds, then starts retry activity streams.
- Server logs and BAP summaries show main BAP continues to answer keepalives;
  the failure is still client-side activity/world invalidation, not a TLS,
  STUN, server-process, or graphics failure.
- Compared with `tower-solo-gold`, smoke62 still never reaches the normal late
  gold tail: `0x15/0x20/0x19/0x12/0x25/0x0e` followed by
  `0x05/103 + 0x0b/1701 + 0x17/1538`.
- Compared with the old replay server, smoke62 now follows the replay-like tail
  longer and fixes the `c0a006610e4a/00000480` short-world-state gap, but both
  traces still go into retry selected-account connections rather than the gold
  terminal activity transition.

Next debugging target: identify the branch condition that makes retail produce
the late gold transition tail after the silent `c0e009a240...` and
`c0a00660255...` poll family. Avoid broad responses on the `c0e009a240...`
polls for now; gold and replay comparators normally leave those silent.

## Tower activity termination diagnosis smoke63/smoke64

Time: 2026-06-13 continuation

Smoke63 tested an experimental response on the live
`c0a006610e4a/00000480` selected-account request:

```text
ctx86 kind 0x06 c0a006610e4a trailer 00000480
  -> 0x05/45 + 0x0b/18 + 0x01/302 + 0x02/5
```

This was wrong. The run reached the same activity-world failure class but took
a worse/different tail and ended at a silent `c0a006602550200/00000500` branch
before retry activity connections. Gold does contain the
`0x05/45 + 0x0b/18 + 0x01/302 + 0x02/5` burst, but it is attached to the late
terminal `kind 0x15` request at trailer `0000a140`, not the live
`kind 0x06 c0a006610e4a/00000480` poll. The experimental `0x05/45` prefix was
rolled back; `c0a006610e4a/00000380` and `/00000480` again map only to the
short-world-state fixture response:

```text
0x0b/18 + 0x01/302 + 0x02/5
```

Rollback verification:

```text
go test ./v2/internal/bap -run 'TestSelectedAccountKind06(C0A006610E4AShortWorldStateSibling|C0A00660257FC0WorldStateSibling|C0A006210E4A|C0A00660257FE0|C0A00621104A|C0A00161124A|C0A001E1124A|C0A006220094|Combined|FixtureLookup|A002|Large|C0A00620256080)' -count=1
go test ./v2/...
```

Smoke64 was started after the rollback but stalled at character select; the
trace contains only main BAP sign-on/keepalive traffic and no selected-account
activity connection:

```text
.d1/runlogs/v2-rpcs3-20260613-smoke64/decrypted_bap.jsonl: frames=39
conn0: selected_events=0
```

Current diagnosis for the user's black-loading-to-`baboon` report remains the
smoke62 trace. The server process, TLS, STUN, and main BAP connection were not
terminated. The primary Tower activity selected-account connection ran from
`10:46:16.637` to `10:48:05.653`, then the client opened retry activity
connections starting at `10:48:06.060`. Main BAP continued afterward and later
sent `0xab` with the usual local endpoints and `NO CONNECTION` state, which is
the client reporting activity/world loss.

The termination cause is still the late selected-account activity-state gap:
v2 leaves the late `c0e009a240...`, `c0a00660255...`, `0x25`, `0x12`, and
related polls silent and never reaches gold's terminal
`0x15/0x20/0x19/0x12/0x25/0x0e` tail, including the final
`0x05/103 + 0x0b/1701 + 0x17/1538` peer/world-state burst.

## Tower activity termination smoke65-smoke67

Time: 2026-06-13 continuation

The user-visible symptom was reproduced again: Tower entry worked briefly, then
the client went through black loading and eventually returned to orbit with
`baboon`. The screenshot
`.d1/runlogs/v2-rpcs3-20260613-smoke67/current.png` shows the orbit error
overlay. This remains unrelated to graphics corruption.

Smoke65 showed the clearest immediate cause:

```text
.d1/runlogs/v2-rpcs3-20260613-smoke65/decrypted_bap.jsonl
conn1 activity: 11:40:48.138 -> 11:42:31.559, about 103s
then retry activity conns 2/3/4

ctx82 kind 0x06 c0a00660257fc0 trailer 00000300
  -> 0x0b/1691 + 0x01/302 + 0x02/5
ctx87 kind 0x06 c0e009a240...0040420 trailer 00000120 -> silent
ctx90 kind 0x06 c0a006610e4a trailer 00000400 -> silent
ctx92 kind 0x06 c0e009a240...0048420 trailer 00000140 -> silent
ctx95 kind 0x12 -> silent
ctx98 kind 0x06 c0e009a240...0050420 trailer 00000160 -> silent
```

The server did not terminate the game session. Main BAP continued answering
`0xfa/0xfb` keepalives after the activity stream was abandoned, and new
activity connections opened immediately afterward. The client closed/retried
the activity world because the selected-account state stream stopped advancing.

A narrow experimental gate was added for the smoke65 branch: after a Tower
world-state response, a late exact `c0a006610e4a/00000400` request can consume
the captured short-world-state fixture (`0x0b/18 + 0x01/302 + 0x02/5`) once and
arm a delayed `AuthUpdate9` burst. The delayed burst is only released by the
exact following `c0e009a240...0048420/00000140` poll. Verification:

```text
go test ./v2/internal/bap -run 'TestSelectedAccount(DelayedAuth9ReleaseGate|LateShortWorldStateGate|LatePollStatusGate|Kind06C0A006610E4AShortWorldStateSibling|Kind06C0E009|Kind06C0A00660257FC0WorldStateSibling|Kind06C0A006210E4A|Kind06C0A00660257FE0|Kind06C0A00621104A|Kind06C0A00161124A|Kind06FixtureLookup)' -count=1
go test ./v2/...
```

Smoke66 was invalid for protocol conclusions because RPCS3 exited during the
run before reaching the late activity-state branch.

Smoke67 took a different late branch and therefore did not exercise the new
`c0a006610e4a/00000400` gate:

```text
.d1/runlogs/v2-rpcs3-20260613-smoke67/decrypted_bap.jsonl
conn1 activity: 12:06:49.908 -> 12:08:28.750, about 99s
retry activity conns opened at 12:08:29.162, 12:08:56.477, and 12:09:23.812

ctx81 kind 0x06 c0a006210e4a trailer 00000480 -> 0x0b/1691
ctx83 kind 0x06 c0a006220894 trailer 00000a00 -> silent
ctx84 kind 0x06 c0a00660257fe0 trailer 0000000e -> 0x05/74
ctx88 kind 0x06 c0e009a240...0040420 trailer 00000140 -> silent
ctx91 kind 0x06 c0a00660256040 trailer 00000480 -> silent
ctx92 kind 0x06 c0a00660255fff... trailer 00000a00 -> silent
ctx94 kind 0x06 c0e009a240...0048420 trailer 00000160 -> silent
ctx98 kind 0x12 -> silent
```

Gold no-peer Tower continues through this phase instead of opening retry
activity connections:

```text
captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl
ctx87 kind 0x15 trailer 0000a140
  -> 0x05/45 + 0x0b/18 + 0x01/302 + 0x02/5
ctx92 kind 0x06 c0e009a240...0048420 trailer 00000140 -> silent
ctx96 kind 0x25 -> 0x05/22
ctx104 kind 0x0e -> 0x05/103 + 0x0b/1701 + 0x17/1538
```

Current conclusion: the 30-45s black-loading-to-`baboon` class is caused by
missing late selected-account activity-state continuation, not TLS, STUN,
socket closure, server process exit, or graphics. The exact live branch varies
between runs, but the shared failure is that v2 answers enough selected-account
state to enter the Tower, then leaves the late `c0e009a240...` /
`c0a00660255...` / `0x12` family silent and never reaches gold's terminal
`0x15/0x20/0x19/0x12/0x25/0x0e` transition sequence.

## Tower activity termination smoke68-smoke72

Time: 2026-06-13 continuation

Additional RPCS3 runs confirmed the same termination class and narrowed the
late selected-account branches further.

Smoke68 reached corrupt Tower with HUD/radar, then produced `baboon` after the
hold. Main BAP continued; the activity selected-account stream was abandoned
and retried:

```text
.d1/runlogs/v2-rpcs3-20260613-smoke68/decrypted_bap.jsonl
conn0 main: 12:19:37.392 -> 12:22:42.663
conn1 activity: 12:22:43.160 -> 12:24:21.989
conn2 retry opened: 12:24:22.469
conn3 retry opened: 12:24:49.795
conn4 retry/main-ish opened: 12:25:17.131

ctx94 kind 0x06 c0e009a240...0048420 trailer 00000140 -> silent
ctx97 kind 0x12 -> silent, then retry
```

Smoke69 exercised the new late Auth9 release and still retried later:

```text
.d1/runlogs/v2-rpcs3-20260613-smoke69/decrypted_bap.jsonl
ctx94 kind 0x06 c0e009a240...0048420 trailer 00000140
  -> late_auth9_burst
     0x05/45 + 0x0b/18 + 0x01/302 + 0x02/5

post-Auth tail:
ctx96 kind 0x06 c0a00660256040 trailer 00000400 -> silent
ctx97 kind 0x06 c0a00660255fffe trailer 00000900 -> silent
ctx101 kind 0x06 c0e009a240...0050420 trailer 00000160 -> silent
ctx103 kind 0x06 c0a00620255040 trailer 00000500 -> silent
ctx106 kind 0x06 c0e009a240...0058420 trailer 00000180 -> silent
then retry activity connection
```

A one-shot terminal bridge was added for the observed late terminal candidates:
after Auth9, exact `c0e009a240...0050420/00000180` or
`c0e009a240...0058420/00000180` can release the captured peer/world-state burst
from gold context 104:

```text
0x05/103 + 0x0b/1701 + 0x17/1538
```

Smoke70 showed the first terminal candidate as `...0050420/00000180`; the
initial terminal predicate was too narrow and missed it. Smoke71 then proved
the widened terminal bridge fires:

```text
.d1/runlogs/v2-rpcs3-20260613-smoke71/decrypted_bap.jsonl
ctx104 kind 0x06 c0e009a240...0058420 trailer 00000180
  -> late_terminal_burst
     0x05/103 + 0x0b/1701 + 0x17/1538

post-terminal tail:
ctx105 kind 0x24 trailer 0000000c -> silent
ctx106 kind 0x06 c0a00660255020 trailer 00000600 -> silent
ctx110 kind 0x06 c0e009a240...0060420 trailer 000001a0 -> silent
ctx115 kind 0x06 c0e009a240...0068420 trailer 000001c0 -> silent
then retry activity connection
```

This moved the failure point but did not fix the session: the client still
retried after the terminal burst. The next suspected gap is that gold receives
a post-Auth `0x25` heartbeat response (`0x05/22`) before the terminal
`0x0e` peer/world-state burst, while the live branch often emits the `0x25`
earlier and later polls `c0e009a240...0050420/00000160` instead. A narrow
post-Auth heartbeat bridge was added for exact
`c0e009a240...0050420/00000160`, gated after Auth9 and before terminal, to
reuse the captured heartbeat-4 `0x05/22` status. Smoke72 did not validate this
bridge: RPCS3 exited before that candidate appeared, with no activity retry in
the captured BAP trace.

Verification after these changes:

```text
go test ./v2/internal/bap -run 'TestSelectedAccount(DelayedAuth9ReleaseGate|LateAuth9ReleaseGate|PostAuthHeartbeatGate|LateTerminalGate|LateShortWorldStateGate|Kind06C0A006610E4AShortWorldStateSibling|Kind06C0E009|Kind06C0A00660257FC0WorldStateSibling|Kind06C0A006210E4A|Kind06C0A00660257FE0|Kind06C0A00621104A|Kind06C0A00161124A|Kind06FixtureLookup)' -count=1
go test ./v2/...
```

Current diagnosis remains: the user-visible Tower-to-black-loading-to-`baboon`
is activity selected-account state starvation. The server socket and main BAP
session remain healthy; the client gives up on the activity/world stream after
late selected-account continuation diverges from gold.

## Smoke74 session-termination diagnosis

The observed Tower-to-black-loading-to-`baboon` failure was not a transport
drop, graphics corruption, STUN loss, or a main BAP problem. Smoke74 kept the
activity TLS/BAP connection open for roughly two minutes and then the client
closed/retried it after selected-account state diverged:

```text
.d1/runlogs/v2-rpcs3-20260613-smoke74/decrypted_bap.jsonl
activity-2 opened: 14:29:25.815
activity-2 closed: 14:31:27.728
activity-3/4/5 opened as retries
```

The useful diff against `tower-solo-gold`
(`captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl`) is the
late selected-account tail:

```text
gold:
ctx96 kind 0x25 -> 0x05/22
ctx97 kind 0x06 c0e009a240...0050420 trailer 00000160 -> silent
ctx98 kind 0x06 c0a006610a4a trailer 00000700 -> silent
ctx99 kind 0x15 -> silent
ctx100 kind 0x20 -> silent
ctx101 kind 0x19 -> silent
ctx102 kind 0x12 -> silent
ctx103 kind 0x25 -> silent
ctx104 kind 0x0e -> 0x05/103 + 0x0b/1701 + 0x17/1538

smoke74:
ctx86 kind 0x06 c0e009a240...0040420 trailer 00000140
  -> late_auth9_burst
ctx96 kind 0x06 c0e009a240...0050420 trailer 00000180
  -> late_terminal_burst
     0x05/103 + 0x0b/1701 + 0x17/1538
ctx110 kind 0x2f high_water trailer 004ff000 -> silent
then activity retry / baboon
```

That means the previous `late_terminal_burst` bridge was too aggressive. It
emitted the captured terminal/peer-leave burst on a live `0x06` poll, while the
gold no-peer Tower trace reserves that burst for the later `0x0e` request. The
client then continued into a high-water retry path instead of following the
captured tail.

Code change:

- `v2/internal/bap/server.go`: `shouldReleaseSelectedAccountTerminalBurst`
  now recognizes the `0x06 c0e009a240/.../00000180` candidate but suppresses
  it; the terminal burst remains tied to the actual captured `SAPeerLeaveRequest`
  (`0x0e`) fixture path.
- `v2/internal/bap/fixtures_test.go`: updated the late-terminal gate test to
  assert that the `0x06` poll stays silent even after Auth9.

Verification:

```text
go test ./v2/internal/bap -run 'TestSelectedAccountLateTerminalGate|TestSelectedAccountFixtureKindOrdinalCoverage|TestSelectedAccountNoResponseSemantics|TestSelectedAccountKind06C0A00161124AWorldStateSibling|TestSelectedAccountC0E009A240' -count=1
go test ./v2/...
```

Smoke76 was attempted after the change but did not reach an activity launch:
it booted through login and stayed on the main BAP connection for over twenty
minutes, but the GUI-mode input/cursor automation stalled around the Tower
Launch button. Treat `.d1/runlogs/v2-rpcs3-20260613-smoke76/` as an input-run
artifact only, not a protocol validation of the terminal-burst fix.

## Smoke78/79 session-termination follow-up

Smoke78 reached the corrupted Tower/HUD state briefly, then went to black
loading and eventually `baboon`. The trace shows that this was still selected-
account activity-state starvation, not graphics, TLS, STUN, or the main BAP
socket:

```text
.d1/runlogs/v2-rpcs3-20260613-smoke78/decrypted_bap.jsonl
conn1 activity: 15:29:08.942 -> 15:30:58.942
conn2 retry:    15:30:59.404 -> 15:31:26.315
conn3 retry:    15:31:26.744 -> 15:31:53.645
conn4 main-ish retry path continues with main keepalives and 0xab
```

The concrete smoke78 replay bug was that late
`0x06 c0a006610e4a/00000400` short-world-state was suppressed once Auth9 had
already been sent:

```text
ctx91 0x06 c0e009a240...0040420/00000140
  -> late_auth9_burst: 0x05/45 + 0x0b/18 + 0x01/302 + 0x02/5
ctx94 0x06 c0a006610e4a/00000400
  -> silent in smoke78, but needs the short-world-state sibling burst
```

The v2 server now tracks whether the short-world-state burst itself has been
sent, instead of suppressing it merely because Auth9 was sent. This allows the
exact late `c0a006610e4a/00000400` branch once after Tower world-state/Auth9,
without re-arming delayed Auth9 and without reopening the terminal-on-`0x06`
bridge.

Verification after the code change:

```text
go test ./v2/internal/bap -run 'TestSelectedAccount(DelayedAuth9ReleaseGate|LateAuth9ReleaseGate|PostAuthHeartbeatGate|LateTerminalGate|LateShortWorldStateGate|Kind06C0A006610E4AShortWorldStateSibling|Kind06C0E009|Kind06C0A00660257FC0WorldStateSibling|Kind06C0A006210E4A|Kind06C0A00660257FE0|Kind06C0A00621104A|Kind06C0A00161124A|Kind06FixtureLookup)' -count=1
go test ./v2/...
```

Smoke79 validated that this fixes the immediate smoke78 starvation point but
does not yet make the session stable:

```text
.d1/runlogs/v2-rpcs3-20260613-smoke79/decrypted_bap.jsonl
conn1 activity: 15:51:19.437 -> 15:53:09.210
ctx90 0x06 c0e009a240...0040420/00000140
  -> late_auth9_burst
ctx94 0x06 c0a006610e4a/00000480
  -> 0x0b/18 + 0x01/302 + 0x02/5
ctx97 0x06 c0e009a240...0048420/00000160 -> silent
ctx101 0x06 c0e009a240...0050420/00000180 -> silent
ctx105 0x06 c0a00662089400/00000a00 -> silent
ctx106 0x06 c0e009a240...0058420/000001a0 -> silent
conn2 retry starts at 15:53:09.637
```

The gold `tower-solo-gold` tail instead reaches:

```text
ctx96 kind 0x25 -> 0x05/22
ctx97 kind 0x06 c0e009a240...0050420/00000160 -> silent
ctx98 kind 0x06 c0a006610a4a/00000700 -> silent
ctx99 kind 0x15 -> silent
ctx100 kind 0x20 -> silent
ctx101 kind 0x19 -> silent
ctx102 kind 0x12 -> silent
ctx103 kind 0x25 -> silent
ctx104 kind 0x0e -> 0x05/103 + 0x0b/1701 + 0x17/1538
```

Current diagnosis: the session terminates because the live selected-account
activity stream diverges after Auth9/short-world-state. The client never emits
the late gold `0x25 -> 0x0e` continuation; it keeps polling `0x0f`/`0x06`,
opens retry activity sockets, and then displays `baboon`. The main BAP socket
and server process remain healthy throughout.

Addendum: smoke79's first post-short-world-state continuation poll is the exact
`0x06 c0e009a240...0048420/00000160` payload. Gold has the same body suffix at
`ctx92`, but with trailer `00000140`, where it is silent; gold's next non-silent
late response is the `ctx96 0x25 -> 0x05/22` heartbeat. In smoke79, the
equivalent heartbeat slot was never released because the live client stayed on
the `0x06` polling path instead of emitting that `0x25`.

The v2 server now has a narrow bridge for that live-only shape:

```text
after Auth9 sent
after short-world-state sent
payload: 0x06 c0e009a240...0048420 trailer 00000160
response: tower-solo-gold-selected-account-heartbeat-4 (0x05/22)
decision: post_short_world_state_heartbeat_burst
```

The guard intentionally leaves the gold `...0048420/00000140` poll silent and
does not re-enable terminal/peer-leave on `0x06`; the terminal burst still needs
to remain tied to the captured `0x0e` peer-leave request.

Verification:

```text
go test ./v2/internal/bap -run TestSelectedAccountPostShortWorldStateHeartbeatGate -count=1
```

Smoke80 was started but did not produce BAP traffic before this diagnosis was
recorded, so it is not a validation run. It was stopped cleanly along with the
unused v2 server processes.

## Tower activity termination smoke81

Time: 2026-06-13 continuation

Smoke81 launched Tower with the latest v2 selected-account gates and reproduced
the user-visible failure: the client entered the Tower activity for a short
period, then left through black loading and displayed `baboon`. The screenshot
`.d1/runlogs/v2-rpcs3-20260613-smoke81/current.png` shows orbit with the error
overlay.

Trace summary:

```text
.d1/runlogs/v2-rpcs3-20260613-smoke81/decrypted_bap.jsonl: frames=664
conn0 main:     16:18:07.024 -> 16:27:10.647
conn1 activity: 16:27:11.130 -> 16:28:58.546, 150 selected events
conn2 retry:    16:28:58.978 -> 16:29:25.890
conn3 retry:    16:29:26.312 -> 16:29:53.216
conn4 main:     16:29:53.644 -> 16:32:56.244, includes `0xab` and keepalives
```

This confirms the server process, TLS, STUN, and main BAP socket did not
terminate. The activity selected-account stream was abandoned and retried; the
main socket continued answering keepalives until the client reported world loss
with `0xab` and `baboon`.

Important primary activity tail:

```text
ctx78 kind 0x25 -> 0x05/22
ctx83 kind 0x06 c0a006210e4a trailer 00000480 -> 0x0b/1691
ctx87 kind 0x06 c0a00660257fe0 trailer 0000000e -> 0x05/74
ctx91 kind 0x06 c0e009a240...0040420 trailer 00000140
  -> late_auth9_burst (0x05/45 + 0x0b/18 + 0x01/302 + 0x02/5)
ctx96 kind 0x06 c0a00660254ff0 trailer 00000480 -> silent
ctx97 kind 0x06 c0e009a240... trailer 00000500 -> silent
ctx101 kind 0x12 -> silent
ctx102 kind 0x06 c0e009a240...0050420 trailer 00000180 -> silent
ctx103 kind 0x06 c0a00620255040 trailer 00000600 -> silent
activity conn1 closes and retry activity conn2 opens
```

Smoke81 did not exercise the new
`post_short_world_state_heartbeat_burst` bridge. The client sent a real late
`0x25` heartbeat at `ctx78`, so the previous smoke79 missing-heartbeat slot was
not the blocker in this run.

Diffing against `tower-solo-gold` and the v1 replay shows the remaining cause
is still the late selected-account activity-state gap. v2 answers enough state
to enter Tower and reaches the late Auth9/short-world-state region, but then
stays on the local silent `c0e009a240...`, `c0a00660254ff0`,
`c0a00620255040`, and `0x12` poll branch. Gold instead reaches the terminal
activity transition:

```text
... kind 0x15, kind 0x20, kind 0x19, kind 0x12, kind 0x25, kind 0x0e
```

ending with the final response burst:

```text
0x05/103 + 0x0b/1701 + 0x17/1538
```

Current conclusion: the session is being terminated by the client's activity
state machine because v2 never drives the late selected-account stream into
the gold terminal transition. It is not caused by graphics corruption, a server
crash, TLS teardown, or STUN/NAT failure. The next debugging target is the
branch condition after late Auth9/short-world-state that should make the client
emit the gold `0x15/0x20/0x19/0x12/0x25/0x0e` tail instead of continuing silent
`0x06`/`0x12` polls and opening retry activity sockets.

## Tower activity hold smoke82-smoke83

Time: 2026-06-13 continuation

Smoke82 tested a narrow fix for the smoke81 branch:

- `SAFixtureTowerSoloAuthUpdate9` now records that it includes the short
  `0x0b/18` world-state row.
- The post-short-state heartbeat matcher also recognizes the exact smoke81
  merged `c0e009a240...0048420 + tail / 00000500` poll.

Unit verification passed:

```text
go test ./v2/internal/bap -run 'TestSelectedAccount(DelayedAuth9ReleaseGate|LateAuth9ReleaseGate|Auth9FixtureMarksShortWorldState|PostAuthHeartbeatGate|PostShortWorldStateHeartbeatGate|LateTerminalGate|LateShortWorldStateGate|Kind06C0A006610E4AShortWorldStateSibling|Kind06C0E009|Kind06C0A00660257FC0WorldStateSibling|Kind06C0A006210E4A|Kind06C0A00660257FE0|Kind06C0A00621104A|Kind06C0A00161124A|Kind06FixtureLookup)' -count=1
go test ./v2/...
```

Smoke82 still failed with `baboon`, but moved the diagnosis forward:

```text
.d1/runlogs/v2-rpcs3-20260613-smoke82/decrypted_bap.jsonl
conn0 main:     16:47:59.798 -> 16:55:13.044, 433.2s
conn1 activity: 16:51:13.807 -> 16:53:18.021, 124.2s
conn2 retry:    16:53:19.769 -> 16:53:44.985
conn3 retry:    16:53:47.100 -> 16:54:12.320
conn4 retry:    16:54:14.417 -> 16:54:19.553

ctx96  kind 0x06 c0e009a240...0048420 / 00000140 -> late_auth9_burst
ctx101 kind 0x06 c0e009a240...0050420 / 00000160 -> post_auth_heartbeat_burst
ctx105 kind 0x06 c0e009a240...0058420 / 00000180 -> silent
ctx108 kind 0x06 c0a00620255040      / 00000680 -> silent
ctx110 kind 0x06 c0e009a240...0060420 / 000001a0 -> silent
ctx111 kind 0x2f high-water -> retry
```

Diffing against `.d1/runlogs/rpcs3-tower-20260611-currentpass/` showed the
successful old run did not reach gold's terminal `0x0e` tail either. It stayed
alive by answering late unmatched kind `0x06` selected-account polls with the
compact kind `0x05` status body length `6`, while leaving late `0x0f` polls and
high-water probes silent. That means the user-visible 30-45s termination was
not because the process or transport died. The client was abandoning the
activity session after v2 left late selected-account kind `0x06` activity-state
polls unanswered after Auth9/heartbeat.

Code change:

- `v2/internal/bap/server.go`: `shouldAnswerSelectedAccountLatePoll` now sends
  compact `0x05/6` only for unmatched kind `0x06` polls after Auth9 and the
  post-Auth heartbeat status have been sent, with pending-Auth9 and terminal
  states still suppressing it.
- `v2/internal/bap/fixtures_test.go`: updated the late-poll gate test to keep
  late keepalives silent and prove the new post-Auth/heartbeat kind `0x06`
  scope.

Verification after the late-poll change:

```text
go test ./v2/internal/bap -run 'TestSelectedAccount(LatePollStatusGate|DelayedAuth9ReleaseGate|LateAuth9ReleaseGate|Auth9FixtureMarksShortWorldState|PostAuthHeartbeatGate|PostShortWorldStateHeartbeatGate|LateTerminalGate|LateShortWorldStateGate|Kind06C0A006610E4AShortWorldStateSibling|Kind06C0E009|Kind06C0A00660257FC0WorldStateSibling|Kind06C0A006210E4A|Kind06C0A00660257FE0|Kind06C0A00621104A|Kind06C0A00161124A|Kind06FixtureLookup)' -count=1
go test ./v2/...
```

Smoke83 validated the fix with the canonical Tower RPCS3 flow and a post-flow
hold:

```text
.d1/runlogs/v2-rpcs3-20260613-smoke83/decrypted_bap.jsonl
conn0 main:     17:02:30.969 -> 17:10:36.561, 485.6s
conn1 activity: 17:05:49.606 -> 17:10:36.809, 287.2s
connections observed: main conn0 and primary activity conn1 only
no activity retry connections, no `baboon` text, no post-launch `0xab` world-loss report

selected-account decisions:
fixture_burst=22
late_auth9_burst=1
post_auth_heartbeat_burst=1
late_poll_minimal_status=25
silent=156
```

The final status check happened after RPCS3 had exited, so PINE was no longer
available, but both main and activity BAP streams stayed alive past the 180s
target with traffic still flowing. The server log closed both sessions at
`17:10:37`, after the validation window, with no retry activity socket and no
`baboon` overlay captured in the trace. Treat smoke83 as the current successful
v2 Tower-activity hold baseline.
