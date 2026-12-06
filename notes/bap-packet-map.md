# BAP Packet Map

> Historical PS3 research. For the PS4 build and current service configuration, see the [PS4 port notes](ps4-port.md).

This is the concise current packet reference for the updated 1.24/Taken King
client. Detailed run history lives in `progress_logs/packet-re-20260528.md`.

For the captured Tower/Hangar round trip and v2 handling of selected-account
`0x15/0x20/0x19/0x1a`, membership, and destination sensor snapshots, see
`notes/bubble-transitions.md`.

## Capture Baseline

Current replay baseline:

```text
captures/ps3/traffic/20260529-003132/decrypted/decrypted_bap_with_20260527_login.jsonl
```

Important source facts:

- Hardware PS3 selected the Titan at level 2/light 8 after the first-run
  cinematics had already been played.
- The decrypted stream has 128 BAP frames, 17 server `0x7b` resource pushes,
  and 12 generated `0x0a`/`0x0b` pairs.
- The built-in server replay alias is `-bap-replay-capture titan-light8`.
- The alias uses May 27 clear BAP preface/login records with May 29 encrypted
  character/inventory traffic; the raw May 29 capture is still available as
  `-bap-replay-capture titan-light8-raw-20260529`.
- The older `20260527-002932` capture remains useful as the first
  character-select and Cosmodrome replay comparison point. It has 267 BAP
  frames across two connections, 21 server `0x7b` pushes, and 13 generated
  pairs.

## Encoding Families

There are at least two Bungie schema wire modes:

- Protobuf-like tagged-field messages: varint tags, protobuf wire types, nested
  length-delimited fields. Seen in `0x15/0x16`, `0xab`, `0x12/0x13`, and
  `0x2a/0x2b`.
- BAP `0x7b` schema bitstream: parent/child record framing, child schema
  tokens, keyed rows, and dense schema-directed bit payloads. See
  `notes/bap-schema-bitstream.md`.

Do not infer that `0x7b` row payloads are protobuf because the content manifest
uses a `.pb` extension.

## Packet IDs

| IDs | Current understanding |
| --- | --- |
| `0x08/0x09` | Selected-account/session stream used heavily on the second activity BAP connection. Requests include small kind bytes such as `0x03`, `0x0c`, `0x0d`, `0x0e`, `0x0f`, `0x11`, `0x15`, `0x23`, `0x24`, `0x25`, `0x2f`, and `0x30`. Tower no-peer replay handles `0x0c`/`0x0d` with synthetic minimal statuses and now keeps fallback replay kind-strict by default: a live request should only consume a future captured response burst when the captured request kind matches. The broader live `0x25 -> captured 0x23` substitution is diagnostic-only behind `-bap-replay-selected-account-allow-25-to-23` and defaults to off. The post-`0x2f` live `0x0f` drain of captured `0x15`/`0x2d` continuation rows is also diagnostic-only behind `-bap-replay-selected-account-allow-post-2f-poll-continuation` and defaults to off. Kind `0x2f` is a real continuation boundary: if an exact captured match has no immediate server frames, replay may promote a later captured `0x2f` burst, but the strict Tower baseline does not keep widening the following poll stream across captured request kinds. May 29 activity traffic remains the best corpus, but the local no-peer branch still diverges after the initial `03 11 25` prefix into `0x0c`/`0x0d` probes and repeated `0x0f` polling. This needs field-level selected-account state generation rather than more blind status replay. |
| `0x0a/0x0b` | Generated completion request/response. Common `80801796` response has transport status u16, request token u16, application result4 biased1, signed self-family version32 biased`80000000`, then zero padding4 (9 bytes). Retail success result0 appears as `00 c8 <token> 18 <shifted-version>`. The old `NewGeneratedStatus(token,1)` pseudo-denial still encoded success and invalid padding; normal mutation denials now encode explicit nonzero1/version0 as a preservation policy. Exact D1 failure enum labels remain unrecovered. Token `0x0259` additionally requires a full zero nonce (25 bytes); early `0x01f7`, `0x00ce`, and `0x00cd` responses also have separate typed bodies. See `captures/ps3/analysis/20261014-scattered-pack-loot-producer/followup/0259-completion-contract.json`. |
| `0x0c/0x0d` | Status-like request/response around key `07bad13f`; response body is normal `00c8`. |
| `0x7b` | Main resource/record-list carrier. This is the major production-data source, not just a boot gate. |
| `0x20/0x21` | Notice query / server-supplied dialog response. Empty client request; reply is `00c8` plus protobuf fields: optional UTF-8 body (1), title (2), unused-by-consumer string (3), required dialog-record selector (4). `00c82000` means no strings and default template, so no dialog. Native illustrated Title/Body contrasts and the held `bdd0284e` selector association are verified within the scopes in `notes/server-announcements.md`. |
| `0x15/0x16` | Orbis56578 uses the purchased-offers refresh: protobuf field2 is a packed offer-number list and field3 is an opaque private platform credential. A separately authorized native account-field14 update precedes ordinary `00c8`; that acknowledgement alone grants nothing. Legacy PS3 captures carry an opaque envelope with PS3/user/build blobs and retain their existing status-only handling. [Source and authority contract](../progress_logs/ps4-port/roi-campaign-offer-refresh.md) |
| `0xab` | BAP push/container, not Demonware 210. Handler reads an inner two-byte id, decodes through BAP tables, and inserts a simulation queue event. Retail has later client protobuf-like `0xab` payloads containing session/network/status strings. In Tower no-peer replay, the post-activity `0xab` response is branch-controlling: the May 28 tail graft can steer the client into the captured `0x0068`, `0x12`, repeated `0x2a`, and `0x10 -> 0x11` sequence. The remaining failure is after the activity selected-account terminal/post-terminal path closes, not before this main sequence. |
| `0x12/0x13` | Client-configuration request/response, named by native `0x008c7f48`. Request is the eight-byte token from SignOn content-envelope field 1; the observed unchanged response is `00c8` plus fields `1 = token`, `2 = 0`. Token internals and field 2 semantics remain unresolved. See [client configuration](packet-structs/0x12-0x13-token-status.md). |
| `0x17/0x18` | 40-byte binary identity/key lookup containing user/build material; response is `00c8` plus request material and runtime parent key `4000000007bad13f`. |
| `0x2a/0x2b` | Protobuf-like director/activity request/response family. Requests commonly include `1=2`, a subtype in field `2`, a qword/session token in field `3`, and subtype-specific nested fields. Responses are `00c8` plus protobuf-like fields mirroring the subtype/session token. Do not treat this pair as the Director-open destination-options fetch: a clean hardware Director-open/no-launch capture (`20260626-112811`) contains no `0x2a/0x2b`. Observed subtype-4 traffic is launch/activity-selection bootstrap state. |
| `0x10/0x11` | Eight-byte request family. Retail `0x10` sends zeros; `0x11` is `00c8` plus eight zero bytes plus qword `ac61387500007531`. Some no-peer Tower-load captures then send server `0x1c` and expect client `0x1d`; replaying the captured `0x1c` without the right surrounding state is rejected, and even with a May 28 tail graft the live client currently closes without sending `0x1d`. |

Current selected-account terminal examples:

- Xander's current NPC offer-path signature in
  `captures/ps3/traffic/20260616-161919` is selected-account, not a
  selected-character quest row. The final pre-selector server row is
  `0x09 kind=0x05` (`sensor_auth_update`), len `62`, frame `79684`, with
  `body+0x24 = 0x20000082` resolving through the current ELF to descriptor
  index `0x82`/schema `actions`, plus late-state word
  `body+0x2c = 0x20da0575` and tail `029418000347e0`. Across current durable
  captures there are three len-62 `kind=0x05` rows with descriptor
  `0x20000082`, all in the Xander capture; only frame `79684` has the
  `0x20da0575`/`...347e0` final-row state and it leads 25.2 ms later to the
  unique client `0x08 kind=0x15` body suffix `000000c80200000000000000`.
  Treat this as a corpus-unique Xander offer-path classifier, not a proven
  visible overhead-marker toggle.
- The June Xander window also contains selected-account membership row
  `0x09 kind=0x0b`, frame `79696`, context `223`, len `1701`, and quest
  acceptance token `0x0388`, request `83593`, resource frame `83595`, completion
  `83599`. Native `00271618` dispatches ordinary replicated membership; the
  timing does not establish an "offer materializer" operation. The unused
  `BuildXanderPreSelectorState`, `BuildXanderOfferMaterializer` and
  `BuildXanderQuestAcceptBundle` trial constructors were removed on September
  26. No current vendor operation fabricates their sensing or membership.
- May 28 Tower-load activity terminal kind `0x0e` body:
  `00000000000000000000001400248d7586d40000`, trailer `03cfbb27`.
- May 29 Tower-launch activity terminal kind `0x0e` body:
  `00000003000000000000004500248d7586d40000`, trailer `37cfafb9`.
- Local no-peer activity terminal bodies observed during Tower-load attempts:
  `0000000000000000000000040000000000000000`,
  `0000000000000000000000050000000000000000`,
  `0000000000000000000000060000000000000000`, and
  `0000000000000000000000080000000000000000`, trailer `ca9e9751`.
  May 29 connection-3 retests also produced
  `00000000000000000000004e0000000000000000`,
  `00000000000000000000004d0000000000000000`, and
  `00000000000000000000004b0000000000000000`, trailer `ca9e9751`.
  Hardware run `captures/ps3/traffic/20260601-223345`, using raw
  `20260601-195044` activity connection 1, produced
  `00000000000000000000000d00248d7586d40000`, trailer `ca9e9751`.
  Replay matched this against a captured terminal prototype whose selector was
  `0x1f`, then reduced the response to minimal kind `0x05/6`.

The differing terminal fields and trailer do not appear verbatim in the
captured terminal response burst, so captured terminal replay cannot currently
be repaired with a simple byte substitution.

Current `0x30` activity note: May 29 connection `3` sends selected-account
kind `0x30` with body selector `00000003`, while the local no-peer run sends
selector `00000000`. Replay now allows the semantic selector rewrite only for
response kind `0x12`; the large kind-`0x05` state body contains many
incidental `00000003` words and should not be globally rewritten. A scripted
Tower retest with this narrowed rewrite still ended in the local
`0x30 -> 0x25 -> 0x0e -> 0x15 -> 0x25 -> close` shape, not the captured
`0x30 -> 0x12/0x06/0x23/...` follow-up.

Current v2 `0x30`/`0x12` diagnostic note: smoke30 sent the captured
`0x09 kind=0x12` refresh response when RPCS3 polled with the first
selected-account `0x0f` where `tower-solo-gold` and the v1 replay send
`0x30`. The response was well-formed and byte-diffed as the expected 62-byte
`0x12` row, but the client still did not emit `0x30` and remained in repeated
`0x0f` polling/loading. That cross-kind diagnostic has been removed from the
normal v2 path; keep selected-account fixture dispatch kind-strict unless a
debug-only experiment explicitly asks otherwise. At smoke30, the evidence meant
the blocker was the earlier client branch condition that decides whether to
send `0x30`, not a simply missing direct `0x12` row.

Smoke31 corrected v2's default service-select locator from the older May 26
`TUE_05262026_220846_351216@x64@tiger.service@N15C03VM0332` value to the
current no-peer Tower baseline
`Mon_06082026_200752_567300@x64@tiger.service@N15C04VM0431`. This changed the
early v2 activity selected-account prefix from smoke30's
`03 11 25 15 25 0f ...` to `03 11 25 15 25 15 0f ...`, matching the v1 replay
through its extra local `0x15`. It still did not make RPCS3 send the following
v1/gold `0x30`, so keep investigating setup/client-state fields before adding
more cross-kind response replay.

Smoke32 added the missing main-session activity-prep `0x7b` resource pushes
from `tower-solo-gold` frame orders `302`, `303`, `305`, and `307` as contexts
`11..14`, sent when activity selected-account heartbeat two lands. That changed
v2's activity prefix to `03 11 25 15 25 15 30 ...`, and the `0x30` request now
receives the exact 62-byte captured `0x09 kind=0x12` response. Treat the early
`0x30` branch as solved for v2. The current blocker is later selected-account
activity state: v2 and v1 align through the first two high-ordinal `0x06`
requests, then v2 repeats `0x06` where v1 sends `0x24`, and the run still
falls into black loading plus a retry activity session.

Smoke33 corrected the first post-`0x30` response-cadence divergence by moving
the fourth captured keepalive fixture from raw keepalive ordinal 4 to the live
RPCS3/v1-aligned ordinal 6. Ordinal 4 is now retail-silent in v2, and the
captured `0x09 kind=0x05 len=22` response lands after the membership/auth
cluster instead of during the earlier extra `0x0f` slot. This improves the
branch to `... 11 15 06 06 06 24 ...`, but still leaves one extra `0x06`
before the expected `0x24`. Smoke34 tested broad per-session one-shot
suppression for reused content-keyed `0x06` fixtures and rejected it: the stream
shortened/regressed back to `... 11 15 06 06 06 06 24 ...`. Do not use generic
one-shot fixture consumption as a rule; the remaining issue needs phase-aware
selected-account/activity state generation or more precise fixture selection.

Smoke35 changed v2 selected-account kind `0x06` fixture dispatch to be
content-gated only: matched known bodies still receive the named fixture, but
unmatched live `0x06` requests stay silent instead of falling back to ordinal
fixtures captured for different request bodies. This is the current rule; do
not reintroduce ordinal fallback for content-keyed `0x06` traffic. The run
reached the Tower Plaza title/loading screen with partial geometry, then an
extra 60-second wait returned to orbit with `baboon`. Treat the current blocker
as later Tower Plaza selected-account/activity state, not the early `0x30`
branch, keepalive-four cadence, or a broad duplicate-fixture suppression issue.

The next v2 change added a narrow content-family match for smoke35's late
kind-`0x06` candidate near gold's `0x06 decl=110 -> 0x09 kind=0x05 len=63`
boundary: captured body length `110` plus trailer `00000008` can match a live
body length `116` plus trailer `00000040` only when the stable 25-byte
`a002/621094` semantic header matches. This is not ordinal fallback. Smoke37
did not exercise that matcher; the valid Tower flow followed a v1-like late
branch instead, stayed on black loading with retry activity sessions, and never
reached Tower HUD. Current truth: late selected-account branch variance remains
the blocker, so do not treat the matcher as solving Tower.

The v2 late-poll phase flag is now diagnostic only. Smoke45 compared against
the v1 primary activity connection showed that automatic `0x0f -> 0x05/6`
minimal statuses were candidate-only in v2; the v1 primary activity stream
kept those late polls silent, while the visible `0x05/6` spam belongs to retry
or stalled branches. v2 still records when it sends the known `0x0b/1691`
Tower world-state response, but it no longer uses that marker to answer
otherwise-suppressed late polls in the default Tower path. Do not reintroduce
broad late-poll or kind-`0x06` ordinal fallback without a branch-specific
debug/RE reason.

Current `0x16` branch note: selected-account kind `0x16` is a normal retail
branch packet, not inherently an error. The raw
`captures/ps3/traffic/20260601-195044/decrypted/decrypted_bap.jsonl` first
Tower activity connection starts `03 11 25 16 15 ...`, and earlier/later Tower
captures show similar `0x16` branches. The derived `tower-solo-20260601`
activity corpus intentionally keeps the later no-external-UDP branch, whose
selected-account stream starts `03 11 25 15 25 30 ...`. Local hardware run
`captures/ps3/traffic/20260601-213956` also starts `03 11 25 16 15 ...`, but
it receives the derived solo response burst for the first `0x25`
(`0x01`, `0x02`, `0x05/115`) instead of the raw `conn1` branch response
(`0x01`, `0x02`). The local `0x16` body carries live selected-account/resource
keys, for example
`0000000000248d7586d40000e397cf994ae9e8e84000000007bad13f200000000ef35ec8a55363e1`;
retail shows no direct server response to `0x16`. Treat current local
divergence as crossed selected-account branch state, not as a missing direct
reply to `0x16`.

Current Tower branch note: do not use
`captures/ps3/traffic/20260604-192525/decrypted/decrypted_bap.jsonl` as a solo
baseline. Later pcap review showed sustained UDP to two public `:3074` peers
before and during the selected-account activity stream, so this capture is a
peer/world branch comparator despite the historical
`tower-solo-gold-20260604` alias name. The early selected-account `0x16` branch
and `body0=00000002/00000003` phase should be interpreted as peerful branch
state unless another confirmed solo capture shows the same behavior. For
no-peer Tower analysis, prefer `tower-solo-gold`
(`captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl`) or the
same-day comparison aliases `tower-solo-20260608-231100` and
`tower-solo-20260608-231354`. `20260608-231100` is confirmed no-peer, but it
partitions the selected-account `0x12` state response onto the post-`0x15`
large `0x25` burst rather than the following `0x30`, so it should be treated as
comparison evidence rather than the active replay base. Keep
`tower-solo-20260601` as an older derived comparison corpus.

The current post-terminal local tail after targeted branch replay varies
slightly by run but still ends in activity close. In
`captures/ps3/traffic/20260601-223345`, the default
`minimal-poll-post15-state` mode answered terminal `0x0e` with minimal
kind `0x05/6`, then live sent post-terminal `0x15` and `0x25`. Replay now also
treats a successful selected-account `0x25` promotion as enough to generate the
compact post-terminal `0x15` state row, while still accepting the following
post-terminal `0x25` without draining stale captured rows. In rebuilt hardware
run `captures/ps3/traffic/20260601-225012`, the second Tower attempt did not
send post-terminal `0x15`; it went terminal `0x0e` to post-terminal `0x25` and
closed. That run should not be read as a verdict on the generated `0x15` state
row. The cleaner conclusion is that the selected-account branch is reaching
terminal too early; the successful solo Tower corpus continues into long
`0x24`/`0x06`/`0x12` traffic instead of `0x0e`.

Current post-`0x2f` note: a later scripted no-peer Tower run reached live
selected-account kind `0x2f` and replayed the captured burst containing several
kind-`0x05` rows plus large kind-`0x0b` rows. Diagnostic post-`0x2f` runs that
allowed live `0x0f` polls to drain captured `0x15`/`0x2d` continuation rows did
not load Tower, and that widening is now opt-in only. The strict baseline falls
back to minimal poll statuses instead of consuming captured rows from other
request kinds. Treat this as a semantic selected-account continuation gap, not
an input automation problem.

Strict `0x25`/`0x23` replay note: after moving the `0x25 -> captured 0x23`
substitution behind an off-by-default diagnostic flag, a clean YAML-driven Tower
rerun still black-screened and `weasel`ed. The activity selected-account stream
shared only `03 11 25` with the nearest May 29 hardware branches, then sent
local `0x0c`/`0x0d` probes and a long sequence of `0x0f` polls. That run is the
cleaner baseline because it avoids fake cross-kind progress into captured
`0x23` rows.

Current RPCS3 zero-identity note: hardware no-peer solo captures all carry
nonzero selected-account setup identity material in the first activity `0x03`
request, including `00248d7586d40000` at setup body offset `0x10`. RPCS3 sends
zeros in that span. Preserving the captured PS3 setup identity in replay
responses (`request-spans-zero-identity-preserve-setup-identity`) makes RPCS3
regress into the local `0x0c`/`0x0d` probe branch and a short `baboon` run. The
current best RPCS3 profile still uses
`request-spans-zero-identity`, which reflects the live zero identity into early
selected-account responses and gets much farther into the activity stream. Do
not assume the fix is to echo the captured PS3 account identity back to RPCS3.

Current v2 smoke44 note: after resetting per-activity resource sequence cursors
instead of persisting them across fresh sessions, v2 again follows the clean
launch path through character selection, post-selection `0x02be`/`0x00cd`,
Director `0x2a/0x2b`, `0x10/0x11`, activity BAP, and selected-account
`0x08/0x09`. The run still ends on black loading/spinner. Diffing smoke44
against `tower-solo-gold` shows extra local `0x0f` polls, a later kind-`0x06`
cluster divergence near gold's `decl=65/128/110` branch, and a missing or
shifted `0x09 kind=0x05 len=63` row. Diff-of-diffs against the v1 replay shows
many early setup byte deltas are shared replay-vs-gold behavior; current
candidate-specific areas include the first `0x25` heartbeat one-byte body
delta and late selected-account branch selection.

Current v2 smoke45 note: leaving the same v2/RPCS3 run alive beyond the normal
45-second post-launch screenshot window continued activity selected-account to
175 events before the main and activity BAP sessions closed. The existing
narrow A002/621094 family matcher did produce gold's
`0x09 kind=0x05 len=63` row, so do not treat that row as the active missing
fixture. The active gap is later continuation/state: many extra `0x0f` polls
and minimal `0x05/6` statuses, only one `0x0b/1691` world-state row where gold
has several large/short `0x0b` rows, transition into a `0x2f` request branch,
and close without Tower HUD.

Current v2 smoke46 note: v2 now treats selected-account `0x2f` as a silent
high-water boundary and no longer converts the diagnostic `0x0b/1691`
world-state marker into automatic late `0x0f -> 0x05/6` statuses. The canonical
RPCS3 Tower flow completed and opened activity BAP, but final live visual
evidence was orbit with error code `baboon`, not Tower HUD. The stopped run
produced 502 BAP frames; primary activity conn1 had 188 frames and 134
selected-account events, followed by retry selected-account connections.
Diffing shows the candidate-only `0x05/6` spam from smoke45 is gone and `0x2f`
is silent like the v1 primary activity connection. The active gap is still late
selected-account state/fixture semantics, especially the branch-producing
kind-`0x06` family and missing/phase-shifted gold world-state rows, not a
direct response to `0x2f` or generic late `0x0f` polls.

Post-smoke46 v2 matcher note: the narrow A002/621094 kind-`0x06`
content-family matcher now also accepts the smoke46 live shape, body length
`115` plus trailer `00000030`, when matching the captured `tower-solo-gold`
body length `110` plus trailer `00000008`. The stable 25-byte
`a002/621094` body prefix is still required, and unmatched content-keyed
`0x06` requests remain silent. This is a targeted branch probe, not evidence
that Tower is solved.

Current v2 smoke48 note: smoke47 showed that selected-account fixture responses
must be flushed before the reader processes the next client frame. In smoke47,
the `0x30` request's `0x09 kind=0x12 len=62` response was written only after a
following `0x25`, and the client terminaled through `0x0e` to `porpoise`. v2
now sends selected-account fixture bursts through the writer goroutine with an
acknowledgement, so the request handler waits until the burst is written before
reading onward. Smoke48 validated this: the `0x30` response is back in-order,
the primary activity stream reaches 133 selected-account events, the
A002/621094 `115`/`00000030` live shape emits the exact gold `0x05/63` row,
and the final visual evidence reaches an in-world HUD/radar/XP-bar state with
partial geometry instead of a `porpoise`/`baboon` error. Stable Tower HUD is
still not proven; the remaining gap is later selected-account state,
especially late `0x06`/`0x12` branch semantics and phase-shifted `0x0b`
world-state rows.

Post-smoke48 v2 matcher note: v2 now supports multi-fixture selected-account
dispatch for a narrow 35-byte kind-`0x06` live body that combines
`c0a007e027` with `c12000b4`; the intended response order is the captured
`c12000b4` burst (`0x01/302`, `0x02/5`) followed by `c0a007e027`
(`0x05/45`). Smoke49 did not exercise that branch. Instead it proved that one
78-byte live request body is the gold 57-byte `c0a001e1124a` world-state
prefix plus a 21-byte `c1200074` tail, so v2 added that exact content-family
matcher for the gold `0x05/63` plus `0x0b/1691` fixture. Smoke49 still stayed
on black loading and then `baboon`. Smoke50 followed another late branch and
did not exercise the new 78-byte matcher either; it produced larger composite
kind-`0x06` shapes around declared lengths `182`, `85`, `22`, and `32`,
including separate `c1200074`, `c12000b4`, and
`c0a007e027/c0e009a240` content, then also ended in black loading plus
`baboon`. Current truth: these matchers are targeted probes for branch-specific
late state, not Tower completion evidence.

Post-smoke51 v2 matcher note: v2 now has a unit-tested narrow matcher for the
smoke50 32-byte `c0a007e027/c0e009a240` composite shape, but smoke51 did not
exercise it. That run split the family into a silent `c0e009a240...0000020420`
kind-`0x06` request followed by an exact `c0a007e027` request that still
received the expected `0x05/45` response. The canonical flow briefly reached
an in-world HUD/radar/XP-bar state with partial geometry, then returned to
orbit with `baboon`; stable Tower HUD remains unproven. Treat this as more
evidence that late kind-`0x06` dispatch needs phase/state modeling instead of
broader ordinal fallback or cross-kind replay.

Post-smoke52 v2 matcher note: the exact short kind-`0x06`
`c0a00620256080` body is phase-sensitive. Gold and v1 show early trailers such
as `00000200` should receive `0x05/45`, while later repeats such as
`00000380` or `00000600` are silent. v2 now special-cases only this body so
known early trailers `00000180` and `00000200` match, while later repeated
bodies stay silent. Smoke52 confirmed the duplicate late status rows were
suppressed, but the canonical flow still returned to orbit with `baboon`;
stable Tower HUD remains unproven.

Post-smoke53 v2 matcher note: v2 also has a unit-tested narrow matcher for the
smoke52 `c0a006220094` composite selected-account kind-`0x06` request. It maps
gold's captured 16-byte `c0a006220094` body/trailer `00000800` to the live
29-byte prefix-plus-tail body
`000000000031986286c0a0062200940000000ac6618a1b028019882250` only when the
live trailer is `0000001c`, then emits the gold `0x05/62` row. Smoke53 did
not exercise this matcher: it emitted `c0a006220894` with trailer `00000800`
at the comparable point, then branched away without sending the follow-up
`c0a006220094` request. Gold sends `c0a006220894`/`00000600` followed by
`c0a006220094`/`00000800 -> 0x05/62`; the v1 replay sends
`c0a006220894`/`00000800`, then `c0a006202560c0 -> 0x05/53`, then
`c0a006220094`/`00000a00 -> 0x05/62`. Treat this as a selected-account branch
state problem, not as evidence for broader ordinal fallback. Smoke54 was a
no-code rerun that took the v1-like early selected-account ordering
`03 11 25 15 25 15 30 ...`, exercised `c0a006220094 -> 0x05/62`, and still
ended in black loading by the 45-second post-launch screenshot. That makes the
active blocker late selected-account/activity state generation rather than the
existence of the `c0a006220094` matcher or the smoke53 early ordering.

Current v1.24 selected-account trace caveat:

- Use `.d1/ps3-capture/EBOOT.1.24.elf` for current tracing. The older
  `.d1/ps3-capture/EBOOT.elf` is not the booted 1.24 image and its
  selected-account addresses are stale.
- The Ghidra MCP program currently named `EBOOT.elf` matches the stale
  `.d1/ps3-capture/EBOOT.elf` byte layout, not
  `.d1/ps3-capture/EBOOT.1.24.elf`. Use Ghidra for structural analogies only
  unless the current ELF is loaded into the Ghidra project.
- Current ELF static disassembly puts the BAP `0x09` selected-account envelope
  handler at `0x005b3ca0`. It accepts only envelope variant byte `1`, then
  calls `0x00336d54`.
- The selected-account row helper at `0x0048e93c` matches the capture parser:
  `payload+0x09` is the inner response kind, `payload+0x0d` is the declared
  body length, and `payload+0x11` is the body pointer. Kinds outside
  `0..0x31` are rejected before dispatch.
- `0x00272ca4` is a 17-entry response-kind dispatch helper keyed by a static
  table at `0x018980e0`. The current exact table is:

| Response kind | Handler | Current side-effect name |
| --- | --- | --- |
| `0x00` | `0x00e2e31c` | `entity_slots_allocated`: decodes exactly `0x600` bytes and ORs `0x180` words into persistent state. This is structurally three 4096-bit masks; their individual roles remain unknown. |
| `0x01` | `0x00e2e54c` | `global_activity_state`: schema-decodes a large state object, forwards it through activity-client virtual slot `+0x1ac`, and sets readiness bit `0x40`. |
| `0x02` | `0x00e2e6f4` | `world_globals_state`: schema-decodes a 76-byte state object, forwards it through adjacent activity-client slot `+0x1b0`, and sets readiness bit `0x80`. |
| `0x04` | `0x00e2e864` | `join_result`: decodes a 424-byte object; the apply path correlates the outstanding join, persists a host/session snapshot, updates fireteam/current/target-group telemetry, and calls activity-client slot `+0x1b4`. See `notes/client-world-architecture-static-re.md`. |
| `0x05` | `0x00276300` | `sensor_auth_update`: forwards the raw body pointer and length through activity-client slot `+0x198`; if that bridge fails, it sets bit `0x0200` in state flags at `state+0x128`. |
| `0x07` | `0x00271360` | Large resource-like row update; decodes a `0x811c9dc5` sentinel-keyed body and resolves a runtime resource row. |
| `0x0a` | `0x00e2e9ac` | Compact state update via helper `0x00271224`. |
| `0x0b` | `0x00271618` -> `0x00271494` | `replicate_membership`: copies the exact `0x5038`-byte persistent membership object, schema-applies the incoming delta through the descriptor behind `0x018ded98`, commits it, calls activity-client bridge `0x0012f474`, and sets readiness bit `0x0100`. The object contains 20 records at stride `0x250` and 40 records at stride `0xd8`. A load-critical consumer at `0x00351df0` scans the 40 member-like records, matches each record's leading word to world-controller primary/secondary identity, checks a dynamically indexed record byte, and copies a coherent secondary record into controller `+0x490`. Decoded `root.3.2` at object `+0x5010` is a separate 16-byte state/flag/ordinal/key load event controlled by a 53-bit wire leaf; valid Run427 receives Mars `(2,1,0x91,0x811c9dc5)` in three rows. Run429 projected target ordinal `0x48` through all four reachable carriers and every instrumented native consumer, proving this leaf is load-branch active. See `notes/packet-structs/0x08-0x09-selected-account.md`. |
| `0x12` | `0x00e2e9ec` | Typed selected-account row update. |
| `0x17` | `0x00e2eb90` | Typed selected-account row update. |
| `0x18` | `0x00e2eda0` | Typed selected-account row update. |
| `0x1b` | `0x00e2efa8` | Typed selected-account row update. |
| `0x1d` | `0x00e2f0ec` | Typed selected-account row update. |
| `0x26` | `0x00276390` | Bounded dynamic list/vector update; validates a count/size not above `0x1f40`, transfers `count*8` bytes, then notifies through the account object vtable. |
| `0x27` | `0x00e2f230` | Typed selected-account row update. |
| `0x2a` | `0x00e2f390` | Typed selected-account row update. |
| `0x2b` | `0x00e2f52c` | Typed selected-account row update. |

Most `0x00e2...` handlers share the same shape: construct/clear a temporary
schema object from a global descriptor under `0x018dedxx`, decode the body,
then apply it to the selected-account/account state. They are not simple ACKs.
The tiny kind-`0x05` row is also not a full state install; it is closer to a
one-shot status/latch around a previously selected account object.

Hardware Tower interaction note from
`captures/ps3/traffic/20260609-145012`: after the physical client loaded into
Tower, the three observed user interactions, postmaster twice then vault once,
aligned with the only three activity selected-account request kind `0x12`
(`incident`) packets on activity BAP remote `192.168.1.195:58226`:

| Interaction | Context | Declared body length | Trailer | Body head |
| --- | ---: | ---: | --- | --- |
| Postmaster #1 | `44` | `83` | `00000000` | `0000000018ead8cb2b898174b41a8880` |
| Postmaster #2 | `56` | `57` | `d6cccd00` | `000000000c2406a174b41aa880000000` |
| Vault | `112` | `57` | `00000000` | `00000000096f06a174b41ac880000000` |

All three were replay-deferred rather than answered by an immediate
kind-matched selected-account response. The empty postmaster/vault UI therefore
appears to come from existing replayed state plus no subsequent item/container
rows, not from a dedicated explicit "empty container" response we currently
understand. The BAP `0x08` selected-account request envelope remains:
8-byte selected-account token, 1-byte variant, 4-byte inner kind, 4-byte body
length, body, then any trailer bytes.

Despite the label caveat, the replay evidence still shows that tiny kind-`0x05`
statuses such as `000000001580` are not enough to complete Tower activity
setup. The current RE target is to identify which larger typed rows, especially
kind `0x0b` snapshot/materializer rows and nearby typed updates, install the
activity/session state needed by the no-peer branch.

This means the current Tower failure is not caused by terminal selected-account
responses failing to reach the v1.24 parser. The client parses and dispatches
the replayed rows, then closes later because the selected-account/activity
session semantics are still wrong for the no-peer branch.

## Generated Request Tokens

May 29 capture differentials and v1.24 static RE identify these generated
`0x0a` request bodies:

| Token | Request body | Current meaning |
| --- | --- | --- |
| `0x0193` | `u16 token`, `u64 item_key`, `u8 tail` | Equip/apply item by runtime inventory item instance key. The observed tail byte is `0x00`; the slot is not explicit in the request and appears to be inferred from item metadata. |
| `0x01f8` | `u16 token`, `u64 character_key`, `u8 tail` | Select/load character by runtime character row key. The observed tail byte is `0x00`. |
| `0x01f9` | `01 f9 00` | Change character / selected-character teardown. Server replies invalidate the selected character/account rows and item rows before the normal reload flow. |

Additional generated mutation families have the following current source
qualifications; unresolved rows remain explicit:

| Token | Observed role |
| --- | --- |
| `0x0192` | Shared item-use request: bounty/package consumption, weapon dismantle, and material Discard use the same 17-byte layout. `UseItemRequest` retains presence, runtime item key, raw kind and biased count. Supported dispatch is separate: weapon dismantling retires the exact item and publishes salvage; generic material discard remains unsupported. Current controlled evidence and the naming-only correction are recorded in `progress_logs/2026-10-26-visual-semantics/equipment/eq-weapon-dismantle-001-result.json` and `progress_logs/2026-10-26-visual-semantics/equipment/0192-rename-provenance.json`. |
| `0x0194` | Current v1.24 item-action dispatcher maps action code `6` at row `+0x64` to this wrapper, adjacent to action code `5` -> observed `0x0193 <runtime-key> 00`. Static wrapper-template comparison confirms `0x0194` has the same normalized serializer shape as `0x0193` and stages the same u64 runtime-key argument, so the likely body shape is `0x0194 <runtime-key> 00`. The jump table sits after `cui::c_item_progression_reward_item_container`; unlike `0x0193`, no direct caller outside that action table is currently known. Treat it as a progression/reward item-container action candidate rather than a proven ordinary hover/seen clear. No durable decrypted capture currently sends this token. |
| `0x0195` | Generic item/container transfer, claim, or receive completion. Vault examples in `20260609-154432` use `u16 token`, `u16 transfer_op`, `u64 item_key`, `7-byte tail`; a postmaster claim in `20260604-192149` uses the same token with a zero item-key slot. Paired server rows update p4 `b5df2907`/`eb4b8439` container state. |
| `0x0196` | Observed Lock/quest Track form: 17 bytes containing `u16 token`, presence bit, `u64 item_key`, raw `u16 kind`, biased signed32 reference flags, and seven zero padding bits. Native `007e12fc` actions8/9 set/clear Lock bit0 and11/12 set/clear Track bit1 from the32-byte reference at `+0x18`. Actual R3 Lock/Unlock and incomplete-quest Track/Untrack requests now use existing owned API mutations and publish current inventory before success. Padlock/green tracking markers persist through ordinary reopen and same-character reselection; both states restore through ordinary actions. Explicit tracking preference wins over the legacy quest-reference fallback in API and native projection. See `progress_logs/2026-10-26-visual-semantics/equipment/track001/result008.json`. Older reward-timed hardware occurrences do not establish a general acknowledgement meaning or authorize unknown flag/target operations. |
| `0x0259` | Generic physical world-loot pickup, 19 bytes: token16, category+1 (4 bits), biased source serial32, source character64, biased allocation ID32, zero padding4. Selected-character field10/schema `80801701` holds64 source-bound records (`80801829`); the client matches a local death/source-position ring and creates physical categories3/5. Hardware shows an ordinary kill, two allocations, two real pickups and two slot clears. This mechanism is independent of mission scripting. Scattered Pack uses a separately declared Shiplink drop/consumption policy; a live Shiplink trial and retail RNG are separate limits. See `captures/ps3/analysis/20261014-scattered-pack-loot-producer/`. |
| `0x02bd` | Large settings/UI-state write. Helmet toggle pair differed by one byte in the client body and produced small p0/p4 deltas. |
| `0x02be` | Large refresh/poll-like generated request; appears during startup and often near `0x02bd`, but also independently. |
| `0x0321` | Native talent-node purchase, 12 bytes: token u16, owned runtime item key u64, sign-biased node index i8, zero tail. June16 request54811 on Striker item `60000019d42416a9` / node20 causes response54813 to change `Nodes[20]`0→1 and ability slot1 to node20/step0. This is not a quest-objective or step-replacement operation. Six source-qualified free Super nodes require owned itemXP0≥10000 and the actual acquired jump prerequisite; the jump requires any acquired member of its grenade set. The bounded catalog includes30 free deterministic nodes across these six prerequisite closures. Native purchases remain explicit, with no automatic node grant. The Striker Path grant precedes Super purchase, so purchased-Super state is not its first-offer gate. The original request-layout artifact remains valid, but its activation prerequisite interpretation is superseded by `captures/ps3/analysis/20261014-talent-upgrade-prerequisite-correction/source-contract.json`. |
| `0x0322` | Native transceiver UI sends this token when swapping an existing code choice. Layout is the same owned item key, sign-biased node index, and zero tail as `0x0321`. Server support is limited to qualified relic mutual-exclusion nodes; other talent switching remains unrecovered. See `v2/testdata/research/ps3/analysis/20261015-sleeper/native-transceiver-inputs.json`. |
| `0x0385` | Eververse/vendor purchase path; creates item rows. |
| `0x0387` | Static v1.24 generated-request wrapper exists, but no durable decrypted capture currently sends this token. |
| `0x0388` | Vendor/quest/reward acceptance path and the common June 16 quest-step replacement trigger. The state update itself is the server p4 `0x7b` resource-list bundle under key `0x4000000007bad13f`: it tombstones an old `0x0eb6ac38` quest runtime row when advancing an existing step, creates a new 155-byte `0x0eb6ac38` row whose `root.3` compact kind is the new step, updates selected-character `0xeb4b8439/0x200000000ef35ec8` so the same quest slot points at the new `(kind,key,metadata)`, and often updates objective row `0x60000019d42416a9`; p0 `0x30d274d2` companion rows and `0x0b` generated completions are cadence/ack pieces, not the durable step state. June 16 `0x0388` examples include `0x975b -> 0x98b4` at frame `1280`, `0x98b4 -> 0x98b5` at frame `1614`, `0x97c1 -> 0x97c2` at frame `85171`, `0x98b9 -> 0x98ba` at frame `85521`, plus quest accepts that create `0x972c`, `0x98f3`, `0x9775`, and `0x9887`. The same p4 `0x7b` step replacement can also be sent outside a generated `0x0388` exchange, e.g. activity-driven `0x98c0` at frame `46570` and `0x98c1` at frame `61594`. The historical marker `initial_975b_to_98b4` remains accepted by `/debug/quest_progression`, but now publishes persisted owned state; it no longer replays this turn-in. |
| `0x0389` | Static current-ELF progression reward item-container action code `2`; no durable decrypted capture currently sends this token. |
| `0x0709` | Static current-ELF progression reward item-container action codes `13`/`14`; no durable decrypted capture currently sends this token. |

Static anchors in the v1.24 ELF:

- `0x0193` wrapper around runtime `0x00471c6c`: saves the selected u64 item
  key, loads token `0x0193` at `0x00471ca4`, stores the high/low key words
  around `0x00471d3c`, then submits the generated request.
- Current boot-ELF item-action table: component string
  `cui::c_item_progression_reward_item_container` at `0x0133ec0c`, jump table
  at `0x0133ec40`, switch key `lwz r7,0x64(r27)` at `0x007e1394`. The table
  maps case `0` -> `0x0385`, `1` -> `0x0387`, `2` -> `0x0389`, `3`/`4` ->
  `0x0192`, `5` -> `0x0193`, `6` -> `0x0194`, `7` -> `0x0195`, `8`/`9`/`11`/`12`
  -> `0x0196`, `10` -> `0x0388`, and `13`/`14` -> `0x0709`. Reproduce with
  `python3 tools/analyze_item_action_dispatch.py`. The same script reports
  wrapper callers outside that action table: `0x0193` has extra caller
  `0x007755d4`, `0x0196` has `0x008537dc`, `0x0388` has `0x007fae48`,
  `0x0709` has `0x0077acc8`, while `0x0194` still has none. Its normalized
  wrapper-template grouping places `0x0193` and `0x0194` together and reports
  `u64_arg_from_r27_r28` for that group.
- `0x01f8` wrapper loads token `0x01f8` at runtime `0x00472420`; captured
  bodies carry the selected character row key.
- `0x01f9` wrapper around runtime `0x00472e0c`: loads token `0x01f9` at
  `0x00472e58`; captured body remains the compact three-byte form above.

High-confidence capture examples:

```text
019360000019d457937200  item_key=60000019d4579372
019360000019d448459700  item_key=60000019d4484597
019360000019d42416a600  item_key=60000019d42416a6
019360000019d457a78900  item_key=60000019d457a789
01f8200000000ef35ec800  character_key=200000000ef35ec8
01f900                  change-character teardown
```

## Live `0x7b` Shape

Current `titan-light8` run `20260529-003132`:

- 17 `0x7b` pushes
- 17 parent records
- 40 child records
- Selected-character `0x01f8` response has 22 children and includes the
  expanded inventory item set for the level 2/light 8 Titan.
- The initial roster response for token `0x00ce` is 4177 bytes, compared with
  2149 bytes in the May 27 level 1 baseline.

Retail run `20260527-002932`:

- 21 `0x7b` pushes
- 21 parent records
- 37 child records

Parent shape:

- Parent type `4`, key `4000000007bad13f`: 16 pushes, sequences `0x12..0x21`.
  Sequence `0x12` is the type-4 snapshot; later records are deltas.
- Parent type `0`, same key: one snapshot at sequence `0x6`.
- Parent type `2`, same key: one snapshot at sequence `0xd`, then deltas
  through `0x10`.

Important child keys:

```text
4000000007bad13f
200000000ef35ec8
60000019d42416a4..60000019d42416af
60000019d424127f
60000019d424152a
```

Observed child tokens:

```text
b5df2907, key 4000000007bad13f
eb4b8439, key 200000000ef35ec8
e274e8af, key 200000000ef35ec8
0eb6ac38, keys 60000019d424....
1d7bb8f6, key 4000000007bad13f
30d274d2, key 200000000ef35ec8
3e3ace74, key 4000000007bad13f
```

Current inventory item-row model:

- Runtime item rows are `0x7b` parent type `4`, parent key
  `0x4000000007bad13f`, child token `0x0eb6ac38`, and 155-byte child bodies in
  the captured inventory snapshot.
- The selected-character companion/resource row commonly uses child token
  `0xeb4b8439` and key `0x200000000ef35ec8` under the same parent type/key.
  Do not use the selected-character key as the parent for standalone item rows.
- Vault UI membership is not driven by new item rows alone. In
  `captures/ps3/traffic/20260609-154432`, deposit/withdraw operations did not
  send any new `0x0eb6ac38` rows; the moved item rows were already present in
  the initial inventory snapshot. Each vault transfer used the generic
  generated `0x0195` item/container mutation, and the immediate server response
  was a p4 `0x7b` containing `b5df2907` plus `eb4b8439`
  summary/container deltas.
- The four observed `0x0195` transfer requests in `20260609-154432` were:
  `9a89/60000019d42416a6/80c88000000100` for armor deposit,
  `9a82/60000019d4579372/8e0e8000000100` for gun deposit,
  `9a98/60000019d4579372/8e0e8000000100` for gun withdrawal, and
  `9a96/60000019d42416a6/80c88000000100` for armor withdrawal. Deposits carry
  the moved item key in the `b5df2907` delta; withdrawals carry it in the
  `eb4b8439` delta.
- Ordinary General Vault actions on Weapon Parts emit `0x0195` selectors
  `0x9a97` for Take and `0x9a85` for Store. The reconstructed server's Take
  and Store paths were verified with one owned stack: account reference 128
  and selected material reference 0 moved in opposite directions before each
  successful completion. Ordinary drawer refresh showed the stored item with
  Take; withdrawal produced its acquisition notice and carried Materials icon.
  Immediate counters/tooltips remained cached in this run. Neighboring selectors
  are not inferred. See
  `progress_logs/2026-10-26-visual-semantics/equipment/categories001/general-and-temporary-native-proof006.json`.
- Special weapon Store uses the distinct selector `0x9a83`; Special Take uses
  `0x9a98`, shared with the observed Primary withdrawal. Both directions were
  verified on one disclosed Preacher Mk. 11 fixture after the source-qualified
  discovery prerequisite, with its previous discovery override restored afterward.
  The current Go constant is `InventoryWithdrawWeapon`; this does not establish
  a Heavy weapon consumer. See
  `progress_logs/2026-10-26-visual-semantics/equipment/categories001/special-vault-native-proof007.json`.
- The same `0x0195` token appears in the postmaster claim capture
  `captures/ps3/traffic/20260604-192149`: request
  `01959495000000000000000096158000000100` produced p4 `b5df2907`/`eb4b8439`
  rows. Treat `0x0195` as a broader transfer/claim/receive operation, not as
  vault-specific. v2 now has a narrow in-flow handler for this zero-key claim
  shape (`operation=0x9495`, `item_key=0`, tail `96158000000100`) that sends
  the captured-style p4 container delta and generated completion instead of
  trying to move runtime item key `0`.
- The best current schema handle for those child bodies is `0x80801732`.
  `tools/decode_bap_schema_bits.py --handle 0x80801732` decodes the first
  bit-packed field as the runtime item instance key, matching the child header
  key such as `0x60000019d42416a4`.
- In the captured Khvostov row, decoded `root.3 = 3598` from raw `0x8e0e`.
  `tiger-pkg` also finds a matching candidate globals row `0x80aa8e0e`
  (`ps3_globals_0154_0.pkg`, package `0x0154`, entry `0x0e0e`/`3598`), so the
  raw wire field plus decoded/package-entry value remain the best
  item-kind/static-definition candidates in the runtime row. Later static RE
  shows the hot item-card tables consume smaller normalized selectors, not raw
  `0x8e0e`/decoded `0x0e0e` directly. The same raw `0x8e0e` appears in the gun
  vault-transfer request tail.
  `tools/item_kind_catalog.py` regenerates the observed compact-kind catalog
  from tracked captures; the 2026-06-11 run found 23 distinct runtime item
  compact values. `0x8e17` is the UI-proven `MARSHAL-A` equipped primary and
  has candidate globals row `0x80aa8e17`; `0x8e0e` is the UI-proven
  `KHVOSTOV 7G-02`.
- A 2026-06-10 scan of the `20260609-154432` BAP/Demonware/HTTPS artifacts did
  not find the public/API Khvostov hash `0x1cba8a98`, the likely investment row
  tag `0x80a5e02f`, or full Tiger tag `0x80aa8e0e` in the wire data in
  byte-aligned, endian-swapped, varint, or bit-packed forms. The wire-visible
  identifier remains the compact raw `0x8e0e`.
- The compact `0x8e0e` is not isolated to the `0x0eb6ac38` runtime item row.
  It also appears in `eb4b8439` and `b5df2907` container/summary deltas
  immediately before the same runtime item key `0x60000019d4579372` in
  bit-packed item references. Mutating only the runtime item row can produce an
  internally inconsistent item that still renders as Khvostov but lacks normal
  stats.
- The public/API Khvostov hash `481987224`/`0x1cba8a98` maps separately to
  likely investment item definition row `0x80a5e02f`
  (`ps3_investment_globals_012f_0.pkg`, ref/class `0x80801806`, size `0x1da`).
  In the base package set, index row `0x80a58051` has the tuple
  `1cba8a98 00000000 80a5e02f` at offset `0x9434`; public-hash list row
  `0x80a58060` has `1cba8a98` at offset `0x2a60`/index `0x0a90`; investment
  row `0x80a5e02f` carries that packed index as `0a901600` at offset `0x9c`.
  Its tail carries stat-like key/value pairs including `20`, `80`, `30`, and
  `50`, which supports the model that visible weapon stats come from package
  investment data rather than the BAP runtime item row.
- Static RE identifies the compact-kind resolver as the active investment
  manager table `0x80a5f241`, not the older `0x80aaNNNN` correlation.
  The named wrapper `0x80a58000` selects inner root `0x80a58001` at raw `+0x08`;
  the manager's virtual slot `+0x04` resolves that inner root. Manager vfunc
  `+0xb4` (`0x001d0b68`) reads its `+0x144`; manager vfunc `+0x1fc`
  (`0x001cca50`) indexes the
  resulting table as `(public_hash, zero, investment_item_row_tag)` entries.
  Entry index `idx` maps to raw BAP kind `idx | 0x8000`.
  Exact wrapper/inner extraction and native-hop provenance are retained in
  `progress_logs/2026-10-26-visual-semantics/infrastructure/equipment-inner-globals-receipt.json`
  and `progress_logs/2026-10-26-visual-semantics/equipment/re-world-stats-001/source-review.json`.
- Important active-table controls: Khvostov is decoded index `0x0e0e` / raw
  `0x8e0e` / public hash `0x1cba8a98`; Gjallarhorn is decoded index `0x0825`
  / raw `0x8825` / public hash `0x4bf4be3f`; public hash `0x6873ae9c` maps to
  decoded `0x07e1` / raw `0x87e1`, which should be reconciled with the older
  empirical `0x8e17` Marshal-A label.
- The D1 Year-1 Gjallarhorn public item definition hash is currently tracked as
  `1274330687`/`0x4bf4be3f`, not the earlier speculative
  `3559987652`/`0xd43119c4` value. Local base package scans find
  `0x4bf4be3f` in `0x80a58051`, which maps it to investment tag
  `0x80a5dbf3`; the stale `0xd43119c4` value is absent from the same base
  public-index row and from bounded item/investment package scans. The active
  `0x80a5f241` table resolves `0x4bf4be3f` to raw compact kind `0x8825`.
- The current denied resolver hypotheses are concrete:
  `0x80a58051` tuple index equals investment same-reference ordinal
  (`Marshal-A=2008`, `Gjallarhorn=2075`, `Khvostov=3159`), not packet compact
  kind; investment row offset `0x9c` is public-list/presentation data
  (`Khvostov 0a901600`, `Gjallarhorn 04eb2a00`, Marshal-A does not directly
  hit its public hash through the same list rule); and known Khvostov/Marshal-A
  investment rows contain neither the raw compact kind nor full `0x80aa....`
  compact tag in either endian. Investment descriptor pairs at offsets
  `0x100/0x104` (`Gjallarhorn 05000fd3/06000fd4`) and stat tails at `0x150`
  are also descriptors only: control co-occurrence scans did not link those
  fields to compact tags.
- Runtime RPCS3 probes using the coherent selected-character rewrite path have
  rejected `0x9fb7`, `0x9fd3`, `0x9fd4`, `0x8fd3`, `0x8fd4`, `0x92dc`,
  `0x8e5a`, `0xbd57`, and `0x84eb` as Gjallarhorn compact IDs. These used the
  same path that positively changed the equipped primary from Marshal-A
  `0x8e17` to Khvostov `0x8e0e`, so the failures are candidate-ID failures, not
  packet-field failures.
- `-bap-demo-vault-gjallarhorn` is a legacy-named opt-in demo scaffold. It now
  replays the captured weapon deposit container update from
  `captures/ps3/traffic/20260609-154432`: p4 parent
  `4/0x4000000007bad13f`, child tokens `b5df2907` and `eb4b8439`, and captured
  weapon runtime key `0x60000019d4579372`. On real generated `0x0195` transfer
  requests it sends that p4 update followed by the matching `0x0b` completion;
  on the configured activity selected-account kind-`0x12` ordinal, default `3`,
  it uses the marker only to send the same p4 update over the registered main
  BAP connection. The scaffold intentionally does not synthesize a new
  `0x0eb6ac38` item row because the captured weapon row is already present in
  the baseline inventory snapshot.
- Hardware testing on 2026-06-10 confirmed this captured-container replay makes
  the weapon visible in the vault UI. The visible item is the captured
  Khvostov 7G-02. The successful demo frame is a 544-byte p4 `0x7b` body with
  only the `b5df2907` and `eb4b8439` children; adding a speculative
  `0x0eb6ac38` row was not necessary and previously failed to render.
- The demo item-kind mutation now rewrites both the primary
  `0x0eb6ac38/0x60000019d4579372` row field and any compact `0x8e0e` value
  found 17 bits before the same runtime key inside p4 child bodies. This keeps
  the captured item row and container references coherent for the next physical
  probe.
- The 2026-06-11 RPCS3 selected-character inventory probe confirmed the same
  compact-kind field controls visible equipped item identity. Rewriting the
  equipped primary runtime key `0x60000019d4484597` from compact kind `0x8e17`
  to `0x8e0e`, and rewriting the matching `eb4b8439` reference at bit `0x43e2`,
  changed the visible primary slot from `MARSHAL-A` to `KHVOSTOV 7G-02` with a
  full item detail card. Rewriting only the backpack Khvostov key
  `0x60000019d4579372` did not change the equipped icon, which confirms those
  runtime keys are distinct inventory instances.
- Raw disassembly of the v1.24 item-card path names the late lookup/materialize
  shape behind that proof, but not the public-hash resolver. The code around
  `0x0046bae8` is item-card/details work that materializes package descriptors
  from fields already present on the item object and then calls generic
  descriptor/UI helpers. The separate `0x002a2fcc -> 0x002a3174` path likewise
  materializes descriptors and invokes a virtual/helper call. By those points
  the compact item kind has already been selected; these paths explain why a
  coherent `0x8e17 -> 0x8e0e` packet rewrite renders Khvostov, but they do not
  explain how a public hash/name becomes a compact kind. Therefore raw
  `0x8e0e` should be modeled as the BAP wire representation whose decoded value
  is `0x0e0e`; the `0x80aa8e0e` row is a useful package correlation but not yet
  the public-hash/name resolver.

The derived solo Tower branch from
`captures/ps3/traffic/20260601-195044/decrypted/decrypted_bap_solo_tower_branch.jsonl`
adds a useful local-server failure boundary. The first deferred post-`0x11`
main-tail frame, replay `ctx32`, is:

- parent type `2`, key `4000000007bad13f`, sequence `0x35`, flags `0`
- child `e274e8af`, key `200000000ef35ec8`
- child body `600040`

Hardware custom-server run `captures/ps3/traffic/20260601-214219` reproduced
early porpoise by sending only this frame; run
`captures/ps3/traffic/20260601-213956` avoided the early porpoise by dropping
the whole deferred tail. Follow-up run
`captures/ps3/traffic/20260601-215237` skipped `ctx32` but replayed
`ctx33`-`ctx35` and still early-porpoised, so `ctx32` is sufficient but not
exclusive. Treat the whole non-empty deferred launch tail as a high-priority RE
target before replaying it blindly.

Field-level decode of the deferred tail makes the failure mode more concrete:

| Context | Child | Schema | Decoded effect |
| --- | --- | --- | --- |
| `ctx32` | `0xe274e8af`, key `0x200000000ef35ec8` | `0x80801810` | Compact type-2 row flips signed field at offset `0x0a` to value `1`. Earlier/later siblings flip the same field to `-1` or update a small nested state vector. |
| `ctx33` | `0xeb4b8439`, key `0x200000000ef35ec8` | `0x80801743 -> 0x80801714` | Broad selected-character/activity row updates field `6` with values `1`, `-1`, `-1`, `0`, `0xf1346a31cbca`, then field `10` with value `0x1399`. |
| `ctx34` | `0xb5df2907`, key `0x4000000007bad13f` | `0x80801803 -> 0x808018c7` | Broad account/root row updates high-offset fields `23`, `24`, and `25`, including nested u64 state values and field `25=0xca000000`. |
| `ctx35` | `0xb5df2907`, key `0x4000000007bad13f` | `0x80801803 -> 0x808018c7` | Same account/root row, only field `25=0x0f9cb8d7`. |

Ghidra RE of the v1.24 child-apply path supports treating these as semantic
transitions rather than parse failures. `FUN_0047dc04` decodes the schema row,
verifies the keyed row near `0x0047df74`, then emits internal notification
events `0x0a` and sometimes `0x0b`. The `NO CONNECTION` literal is referenced
from the status-report path at `0x00414650`. The current model is that the
client accepts the tail rows, then a resource notification causes connection
state validation to fail because the expected activity/world state has not
been established in the local no-peer branch.

May 29 equipment captures add useful delta semantics:

- Clean `0x0193` equipment swaps reply with a p0 `0x30d274d2` row delta and a
  p4 `0xeb4b8439` row delta, then the compact `0x0b` generated status.
- A June 19 corpus audit with `tools/analyze_inventory_action_responses.py`
  found 17 durable `0x0193` responses. Every response had a p0 `0x30d274d2`
  delta, none carried a `0x0eb6ac38` runtime item child, and none of the p0
  deltas contained the compact item kind. Some p0 deltas contain the full item
  key, but the June 16 newly created gear controls
  `0x60000019d5aac2d8` and `0x60000019d5b19e20` do not. Treat these p0 rows
  as equipment/character-state response deltas, not a proven seen-clear row.
- The clean p4 `0xeb4b8439` 388-byte row includes currently equipped
  inventory item instance keys at stable byte offsets. Observed so far:
  - offset `0xe9`: chest armor
  - offset `0x101`: primary weapon
  - offset `0x141`: Eververse/cosmetic slot in `20260529-002037`
- Reward/vendor side effects can add or tombstone `0x0eb6ac38` item rows and
  grow the `0xeb4b8439` row to about 4.8 KB, so generated response bodies
  should remain capture-backed until the schema payloads are decoded further.
- `0x01f9` change-character replies use zero-length child bodies across
  p0/p2/p4 rows. In this path, treat zero-length children as row
  delete/tombstone/invalidate operations for selected-character teardown.

May 29 settings/economy/activity captures add these boundaries:

- Helmet toggle requests in `20260529-002037` are `0x02bd` generated requests
  with 1092-byte bodies. The first on/off pair differs at client-body offset
  `0x0436` (`e6 -> e5`). The corresponding server deltas are small p0
  `0x30d274d2` and p4 `0xb5df2907`/`0xeb4b8439` rows; p4 `0xb5df2907` changed
  from `05403000000000` to `05402800000000`.
- Reward/vendor/acquisition flows (`0x0192`, `0x0195`, `0x0196`, `0x0259`,
  `0x0385`, `0x0388`) mutate inventory/container state. `0x0192`, `0x0196`,
  `0x0259`, `0x0385`, and `0x0388` examples can create or tombstone runtime
  `0x0eb6ac38` inventory rows; observed `0x0195` examples instead update
  `b5df2907`/`eb4b8439` container deltas without necessarily creating a
  runtime row. Later `0x0193` equip requests reference newly created item keys
  directly when the action produced a concrete item row.
- Independent June 16 item-admission evidence remains frame `85773` for
  Sterling (`0x0192`, kind `0x954b`) and frame `78639` for Rahool (`0x0385`,
  kind `0x8149`). Each new runtime item is a 155-byte `0x0eb6ac38` child;
  Rahool also tombstones the consumed item. These historical whole-account
  snapshots are not server templates. September 26 diagnostics serialize
  current owned account and character state with an explicit tombstone,
  preserving progression/history and omitting participation initialization.
  The same `RuntimeItemState` codec independently reproduced the individual
  item rows in frames `78639`, `83595`, `85773` and `85521` byte for byte.
  New whole snapshots intentionally differ with current identities and state.
  API previews describe state loaded at dispatch, without a captured length
  or hash. Native package-use/vendor notification behavior still needs its
  own request semantics and generated-server gameplay acceptance.
- The live-proven `0x0388` quest progression bundle is a p4 `0x7b` update, not
  an isolated selected-account notification packet. The embedded v2 debug
  fixture for `initial_975b_to_98b4` is source-derived from
  `captures/ps3/traffic/20260616-161919` frame `1280`, default rewritten
  sequence `0x107`, payload len `5630`, SHA-256
  `5d336b12d019b904d4c6b9f366a5060c9652714182388a28876c179b6e47e8b3`.
  Parser-backed child headers are:
  `0x0eb6ac38/0x60000019d4579597` len `0`,
  `0x0eb6ac38/0x60000019d45798ec` len `0`,
  `0x0eb6ac38/0x60000019d42416a9` len `15`,
  `0x0eb6ac38/0x60000019d5b18090` len `155`,
  `0x0eb6ac38/0x60000019d5b1808f` len `155`,
  `0xb5df2907/0x4000000007bad13f` len `324`, and
  `0xeb4b8439/0x200000000ef35ec8` len `4844`. The raw 2026-06-18 push proof
  remains positive. v2 now has a narrow in-flow handler for the exact captured
  generated `0x0388` request `038896800180008000004400`: it sends the frame
  `1279` p0 `0x30d274d2` companion row first, sends the frame `1280` p4 quest
  bundle second, then sends generated completion on the original request
  context with sequence `p4_sequence << 4`. Current v2
  `/debug/quest_progression` endpoint retests still fail out-of-band:
  `.d1/runlogs/v2-debug-live-20260620-quest-progress/` sent p4-only context
  `89`, sequence `0x107`, received client `0x00ab`, and ended in `porpoise`;
  `.d1/runlogs/v2-debug-live-20260620-quest-p0p4/` sent p0 context `62` then
  p4 context `63`, received client `0x00ab` on context `62`, and also ended in
  `porpoise`; `.d1/runlogs/v2-debug-live-20260620-quest-p4only-signon8443/`
  sent p4-only context `41` with live sequence `0x38`, received client
  `0x00ab` on context `41`, and showed `porpoise` within one second. Later
  trace comparison showed the p4-only run sent a stale sequence: the same
  session had already seen replayed fixture p4 sequences `0x39`, `0x3a`, and
  `0x3b`. v2 now observes outbound p4 `0x7b` fixture payloads and makes
  `NextResourceSequence` honor higher seeds. The fixed retest
  `.d1/runlogs/v2-debug-live-20260620-quest-p4only-seqfix/` allocated
  p4-only context `51`, sequence `0x3c`, payload SHA-256
  `d333dc45c2c33faa0657e3500b61966dda32f4f0b2cab2f3eb5e838db9887d09`;
  the client answered with a normal `0x02be` poll instead of `0x00ab`, stayed
  connected, and the Quest page advanced to `Nothing Left but the Fall / Talk
  to Zavala` with the visible progression notification. This verifies the
  endpoint for `initial_975b_to_98b4`; Black Garden remains unsolved. The
  generic constructed `/debug/quests` `0x98b9 -> 0x98ba` p4-only push is a
  negative live control as of `.d1/runlogs/v2-debug-quests-live-20260625-130250/`:
  context `58`, sequence `0x3c`, payload len `453`, client `0x00ab`, then
  `pony`. The failure was structural: the server sent a zero-filled generic
  runtime row and a 225-byte sparse selected-reference body instead of the
  capture's real quest runtime row and full 4368-byte selected-character body.
  `.d1/runlogs/v2-runtime-quest-update-capturebacked-20260625-150103/` fixes
  that exact case with an embedded June 16 frame-85521 template: live context
  `46`, sequence `0x3c`, payload len `4596`, only bytes `0x12..0x13`
  differing from the capture (`0x0184 -> 0x003c`), RPCS3 stayed connected, and
  the Quest tab advanced to `Nothing Left but the Fall / The Last Array`.
  Persisted DB-backed quest rows also work for login/load projection:
  `.d1/runlogs/v2-prelogin-quest-bump-20260625-143844/` mutated runtime key
  `0x60000019d45798ec` to raw kind `0x98ba` plus selected slot `278` before
  RPCS3 boot, the selected-character init `0x7b` carried kind `0x98ba` and
  tail selector `0x1b6b`, and the Quest tab showed `Nothing Left but the Fall /
  The Last Array`.
- Character creation uses generated token `0x01f5`. The successful Warlock
  creation run `captures/ps3/traffic/20260528-235221/decrypted/decrypted_bap.jsonl`
  sends `0x01f5` at frame order `363` when the user finishes customization.
  The server replies with a p4 `0x7b` resource burst for new character key
  `0x200000000ef38648`, then a 17-byte `0x0b` success body whose final u64 is
  the compact key suffix `0x00000000ef386480`. The same run then sends a
  second `0x00ce` roster request and receives the 4177-byte one-character
  roster body used again on the next launch
  (`captures/ps3/traffic/20260528-235641/decrypted/decrypted_bap.jsonl`).
  The create body begins with `808017fc`: three presence-tagged,
  128-biased u8 values for race, gender and class (9 bits each). Values are
  Human/Awoken/Exo 0/1/2, masculine/feminine 0/1, Titan/Hunter/Warlock 0/1/2.
  The old overlapping bit16/20/22 interpretation was incorrect: it mistook
  gender for class and decoded a female Awoken Titan as a male Human.
  At body bit27, fixed schema `8080181a` carries 234 appearance bits. Hardware
  frame364 copies those bits verbatim into selected-character root2 at bit94.
  See `notes/character-roster.md` for persistence/projection. Both pre-create
  and post-create `0x00ce` rosters are synthesized from the authenticated DB
  account; historical captured-roster workarounds are obsolete.
- Director destination selection uses a compact protobuf-like `0x2a/0x2b`
  cluster. The launch/session transition also introduces alternate p0/p2
  parent keys such as `40000000019de606`, `4000000007b1957b`, and
  `40000000079a4ff1`, starts the second connection's `0x8/0x9` session stream,
  and includes a server `0x12d` activity-state push. Current evidence points to
  the initial selected-character progression snapshot (`0xeb4b8439` high-slot
  quest/progression refs plus matching `0x0eb6ac38` runtime rows) as the state
  the client uses to compute available destinations. The interpretation is
  destination-specific rather than a universal quest-log rule: exact
  quest/runtime-reference pairs are sufficient for the proven first Moon and
  Venus gates, while the 2026-07-31 Reef A/B shows that the Reef's durable
  control lives elsewhere in the selected-character snapshot. Reverting all
  visible quest slots `278..284` in a Reef-unlocked snapshot to the
  same-character earlier-capture rows leaves Reef exposed/selectable; copying the
  post-unlock quest block, or exact `0x98e6`, onto the Tower baseline leaves
  Reef absent. The pre/post selected-account `0xb5df2907` child is identical.
  Subsequent live bisection isolates a packed three-bit status in the
  `0xeb4b8439/0x200000000ef35ec8` selected-character body. The historically
  named diagnostic entry `57` is actual source slot `62`: `3` is the
  Tower/Moon value and `7` is the Venus/Reef value. In 20,416-byte bodies its
  first bit is body bit `0x1c18b`, byte `0x3831`, MSB-first mask `0x10`.
  Flipping only that bit on the untouched Tower fixture exposes Venus and Reef;
  reverting only it on the complete 2026-07-31 Reef fixture removes Venus and
  Reef while other destinations and all other state remain. The 20,338-byte
  Venus/2026-07-30 layout shifts the packed sequence 78 bytes earlier, so the
  aligned field begins at bit `0x1bf1b`, byte `0x37e3`, with the same mask and
  value `7`. The existing schema walker leaves this full-snapshot tail without
  a `root.*` path, but active table `0x80a5f249` resolves the source-slot
  numbering. The true source-slot-zero anchors are long bit `0x1c0d1` and
  short bit `0x1be61`; the old diagnostic anchors begin at source slot `5`, so
  diagnostic entry `N` is source slot `N+5`. The wire layout contains exactly
  `2048` source slots and the active 1.24 map contains `1628` records.

  Mars is old diagnostic entry `65`, actual source slot `70`, beginning at bit
  `0x1c1a3` (byte `0x3834`, mask `0x10`) in the long layout. Tower plus only
  that bit at `7` exposes a selectable Meridian Bay; reverting it to `3`
  removes Mars. Source slot `70` maps to public flag `0xc08af40b` and runtime
  ID `0x00b9`, which is consumed by the active Director compound-expression
  table.

  The source-slot correction withdrew the original Dreadnaught negative: the
  mode named entry `879` had changed actual source slot `884`, not the
  requirement's slot `879`. A corrected live retry used old entry `874` /
  body bit `0x1cb1e` to set actual source slot `879=7`; the 23,905-byte
  selected-character projection loaded cleanly, but the Director remained
  Earth+Tower. Slot `879` is insufficient by itself. A corrected live retry
  set all known Taken King campaign direct-requirement source slots
  `469,470,871..880` to `7`; that projection also loaded cleanly and left the
  Director at Earth+Tower. The known direct simple gates are therefore
  insufficient together. The
  old-anchor `2048=7` run also overwrote five fields after the real array, so
  its intro-cinematic/Urchin result is invalid. Ghidra shows that node models
  evaluate simple requirements plus postfix compound child expressions before
  setting hidden bit `0x8000`. The optional six-short array consulted by one
  refresh path was empty in live baseline and Mars-positive Directors, so it
  is not the authoritative top-level destination list. Crucible nodes have no
  simple requirement rows and their remaining materialization path is still
  unresolved. A 2026-06-25 clean
  Moon-unlocked login
  had no `0x2a/0x2b`
  during login/select bootstrap, but likely did not open the Director. A clean
  open-no-launch hardware Director capture is still useful, but a 2026-06-26
  v2 live run opened the Director after projecting the Venus quest unlock and
  saw no standalone destination-options exchange beyond the normal selected
  input/status traffic. Timing review of old locked Tower launches
  (`20260601-192730`, `20260601-195044`, `20260604-192149`,
  `20260608-231100`, `20260608-231354`, `20260608-231701`) shows the stable
  `0x2a subtype=4` packet is not a separated open-time options fetch: it appears
  about `9-12s` after the post-select `0x0068`, with only keepalive/status
  traffic in between, and immediately starts the launch cluster
  (`subtype 4`, then `2` at about `+0.2s`, then `1` at about `+0.43s`, with
  later `0x10` handoff). The locked subtype-4 values are stable:
  request selection `f1=0xfbf5a0f90d`, `f2=0xc8cb80f605`,
  response `state_sha=d3e69c9f` / header `0x94fae7d50f`.
- The June 1 retail capture `captures/ps3/traffic/20260601-195044` contains a
  later Tower launch branch with no external UDP and no `0x12d` activity-state
  endpoint. In that branch, subtype-1 `0x2b` replies are short
  endpoint-free statuses, the main BAP `0x10` activity handoff request is eight
  zero bytes, and the activity connection begins with `0x06/0x07` before the
  selected-account `0x08/0x09` stream. The alias `tower-solo-20260601` is a
  derived replay that removes the earlier peerful Tower attempt so this branch
  is reached directly. Keep it as an older no-peer comparison corpus. The
  current gold no-peer replay is `tower-solo-gold`, backed by
  `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl`, with
  `tower-solo-20260608-231100` and `tower-solo-20260608-231354` as additional
  confirmed solo comparisons. The June 4 `20260604-192525` capture is now
  classified as peerful.
- The Venus Ishtar Collective launch corpus is
  `captures/ps3/traffic/20260728-122404/decrypted/decrypted_bap.jsonl`, with the
  relevant setup starting at frame `13812`. After the second activity
  selected-account heartbeat, hardware sends activity rows `0..2`, main
  resources `1..3`, activity rows `3..5`, main resource `4`, then activity row
  `6`. The resource frame lengths are `44`, `112`, `71`, and `49` bytes. v2
  preserves this cross-session ordering with write-completion barriers and
  explicitly sends no response to the first Venus refresh-inspirations
  selected-account kind `0x30`, matching hardware. Setup-body field `E0[2:8]`,
  previously described as a peer/session identity, is the console MAC; v2
  preserves RPCS3's live value rather than copying the captured hardware MAC.
  The first activity handoff is recognized by its `130/c2` or `121/b1`
  authoritative body shape and releases the first 53-byte world incident.
  The second socket is a distinct world phase. Its frame-`13939` join burst is
  `04/398, 05/43, 00/1536, 0b/7297, 01/195, 02/5, 05/339`, and frame `13960`
  releases `05/6, 0b/117, 01/195, 02/5, 05/29108`. Live RPCS3 now advances
  through later membership, authoritative, and kind-`0x06` world traffic.
  A third socket is the mission-host phase; v2 has separate setup, state,
  authorization, membership, and later state-sync fixtures for it. Hardware
  host authority requests have `377/100`-byte bodies and later membership
  trailers `3/4`; local RPCS3 sends `163/10/13` (or retry `171/13`) and begins
  membership at trailer `2`. Those local shapes are now explicitly isolated
  instead of consuming the hardware fixtures by ordinal. Projecting the live
  world peer record into host response rows did not cause kind `0x20` or world
  UDP. A May 29 Tower host family with the same `163/10/13` lengths was also
  live-negative because its selector/key bytes differ; that diagnostic branch
  was superseded by bit-level mirror projection. The local 10-byte authority
  tail/trailer maps into kind-`0x05` state bits `4249/4281` and 26-byte
  membership bits `72/120`; the local 13-byte authority maps into the
  1691-byte membership row at bits `72/144`. A retry's merged 171-byte body
  contains the same 55-bit fragment at bit `1140`. Projecting those fields can
  advance the client to a heartbeat, but it then deliberately sends kind
  `0x0e`. The June 8 native 171+heartbeat response family
  (`05/10800,01/302,02/5` then `0b/26,01/302,02/5`) was also live-negative both
  as a full burst and split at the local causal boundary; the active 171-byte
  mapping was removed. Releasing hardware's frame-`14094` peer-prep burst on
  local world kind-`0x06` ordinal 35 was likewise live-negative and removed.
  No tested branch sends host kind `0x20`, refresh `0x30`, or world UDP, and
  the client eventually returns `baboon`. EBOOT function `0x002743fc` and its
  kind argument at `0x002745b0` confirm `0x0e` is an intentional
  `activity_client_send_message`, not a server-side label for socket closure.
  The recovered native peer-prep path supersedes the old ordinal-only
  frame-`14094` experiment: fresh RPCS3 emits the exact 13-byte kind-`0x15`
  authority on both existing activity sockets. The paired world kind-`0x06`
  body varies in live runs, so the world-authority latch plus the next
  kind-`0x06` is the semantic trigger. With full live-token and exact 60-byte
  peer-record projection, `resume169` successfully received the primary head,
  primary `01/02` tail, and four-row world batch in role order. It nevertheless
  sent primary `0x20`, heartbeat `0x25`, and peer-leave `0x0e` immediately
  after the primary tail, before the world batch, then world `0x20/0x19` after
  that batch. No fourth activity socket or world UDP followed; the UI returned
  `porpoise`. This makes earlier peer/reservation state the next boundary, not
  peer-prep response length, routing, token/peer projection, or captured
  pacing. The 2026-08-10 continuation resolved that boundary: v2 now publishes
  the live reservation to the UDP listener and initiates the retail Venus
  intro/probe/bdDTLS flow. With NUL-suffix/Tiger-derived crypto, duplicate
  CookieAck suppression, and a 33 ms initial-data gap, RPCS3 visibly entered
  the Ishtar Collective world and rendered its HUD. The session remains
  transient and returns `baboon`; the next boundary is no longer BAP. It is the
  missing 56-byte third peer `bdConnection` plaintext and the later encrypted
  replication stream. Evidence:
  `captures/rpcs3/venus/20260810-ishtar-venus-world-hud.png` and
  `progress_logs/2026-08-06-venus-mission-load-resume.md`.
  A 2026-08-11 control established that a late membership field is writable,
  but later visual and flow review withdrew its classification as a sufficient
  destination selector. The captured Ishtar activity key `0x0385bdb2` occurs in
  selected-account membership bitstreams both at bit offset 1 and on byte
  boundaries. The historical `-activity-key` projector replaced a requested
  32-bit value across those rows; nonzero overrides are now rejected by generated
  admission. With target `0x07c2bdb2`
  (`patrol_plains_com01`), five server rows carried the replacement; the
  offset-1 packed window was `83e15ed940`. The client subsequently rendered the
  same transient Venus flow: Director selection, launch resources, service
  locator, socket/peer topology, package opens, and bdDTLS traffic all remained
  Ishtar-native. Treat that legacy field as membership metadata, not proof of
  arbitrary content selection. Evidence and correction:
  `captures/rpcs3/venus/20260811-patrol-plains-com01-server-driven-world-hud.png`,
  `progress_logs/2026-08-11-patrol-plains-oasis-server-driven.md`, and
  `progress_logs/2026-08-14-moon-solo-replay-resume.md`.
  The later `patrol-plains-oasis` activity-authority projection is a distinct,
  stronger experiment: it sends a full named global-activity descriptor for
  `patrol_plains_com01` (raw descriptor control `2`, active index `92`, FNV1
  `0x07c2bdb2`) plus activity-local insertion `46`, spawn hash `0x198b9b1f`,
  Plains activity checksum `0x3997675b`, and 29 bubbles. The FNV of the
  requested slice-set name (`oasis = 0x299009a8`) is not the checksum field at
  bit `0x28d`. Older notes and experiments that put `0x299009a8` there were
  mislabeling or corrupting the checksum. The Venus/Ishtar selector family
  opens activity TCP for this projection; Tower-to-Mars substitution uses a
  different multi-request `0x2a` family and did not. Full rendering of an
  arbitrary named activity plus activity-local slice remains unproven.
- The clean Moon/The Dark Beyond corpus is
  `captures/ps3/traffic/20260616-172247`. Launch selection frame `245` carries
  `f1=0xa4e2dee90d`, `f2=0xf4b3a6a406`; response frame `246` uses state family
  `465a24eb`. The launch has one activity connection (`conn=1`) and no
  peer/world UDP. `captures/ps3/traffic/20260616-161919` independently shows
  the same selector and TCP-only topology. Moon therefore shares the
  world/story selection-state family with Venus but follows the solo/local
  authority topology of Tower. Destination/content selection and instance-host
  topology are separate protocol axes; do not route every non-Tower selector
  through the Venus peer-reservation sequence. A live server-driven replay now
  reaches the Moon fly-in without a destination EBOOT patch. Zeroing the
  captured selected-account identity in replayed request spans removes a false
  local `0x0c/0x0d` peer-reservation branch. Separately, publishing the four
  main-BAP Moon activity-prep `0x7b` rows at the captured +3.1-second boundary
  restores activity kind `0x30` and later `0x24/0x06/0x12/0x2f` transitions.
  This is direct evidence that world initialization couples the Director
  selector, authority identity, and cross-session resource timing. Evidence:
  `captures/rpcs3/moon/20260814-dark-beyond-local-authority/` and
  `progress_logs/2026-08-14-moon-solo-replay-resume.md`.
- Cosmodrome gameplay shows server-driven acquisition/progression deltas:
  Khvostov pickup creates item row `60000019d4579372` and p4 summary updates
  without a client `0x0193` equip request. Treat that run as a later gameplay
  and session-stream corpus, not the first generated-state implementation
  target.

The old synthetic parent key `0000000100000000` and synthetic class tokens are
not present in the retail capture.

## Character-Select Row

V2 now generates roster membership and card identity/level/light from the DB.
See `notes/character-roster.md` for the envelope, account-snapshot projection,
and corrected cached-stat mapping.

The visible roster card is backed by decoded row schema `0x80801954`, key
`200000000ef35ec8`. In observed local replay runs, its row base was stable at
`0x600dded8` after generated response `0x0b ctx5`.

Mapped visible fields:

| Offset | Meaning | Observed values |
| --- | --- | --- |
| `0x08` | race/species enum | `0=Human`, `1=Awoken`, `2=Exo` |
| `0x68` | visible level | baseline `1`; live mutation to `40` updated card |
| `0x734` and `0x73c` | duplicated visible light/power | baseline `5`; mutating both to `42` updated card and summary |

Static schema `0x80801954` resolves to root `0x011c99b0`:

```text
fields=6, stride=0x940, bit_span=0x93a, tag_span=0x2ac
```

Top-level schema fields:

| Field | Row offset | Type | Nested handle | Meaning |
| --- | --- | --- | --- | --- |
| 0 | `0x00` | u64 | - | character key |
| 1 | `0x08` | nested | `0x808017fc` | identity byte fields |
| 2 | `0x0c` | nested | `0x8080181a` | appearance/customization block |
| 3 | `0x30` | nested | `0x80801755` | optional resource scalars; native meanings unqualified |
| 4 | `0x68` | nested | `0x80801855` | build: level, effective rank, Light and equipment/stats |
| 5 | `0x930` | nested | `0x80801923` | separate trailing metadata |

[The exact descriptor correction](../progress_logs/2026-10-26-visual-semantics/environment/activity-times-source020/source-path020.json)
places `80801755` separately at selected `80801714.field9/+3b98`. The current
server writes elapsed counters and Unix seconds, with no recovered native clock,
playtime/history, level or UI meaning. The earlier mutation addresses above
remain observations of that run, not evidence assigning a role to this block.

The visible power offsets do not appear as direct fixed fields in this root;
they likely arrive through generated/repeated substructure handling or cached
decoded children.

## Current Productive Direction

Use the capture replay as ground truth, then minimize and replace captured data
with generated data one family at a time:

1. Preserve timed replay of the retail `0x7b` corpus and compact `0x0b`
   sequence references.
2. Minimize the 21 `0x7b` frames and 13 generated responses while watching
   generated-response queue state and row binding.
3. Use protobuf-like tooling for `0x15`, `0xab`, `0x2a`, and `0x2b`.
4. Use schema-bitstream tooling for `0x7b`.
5. Avoid returning to blind synthetic Stage20 key/row guessing unless a
   capture-driven minimizer proves a missing semantic transform.

For May 28/29 capture differential work, use `tools/diff_bap_capture.py` over
decrypted BAP JSONL outputs. Prefer row key/token fingerprints over exact
packet positions, because baseline runs have stable generated-token and
resource-row identities even when heartbeats, async packets, context ids, and
same-shape payload hashes drift.

## Run430 Post-Admission Boundary

Run430 confirmed exact frame-`38034` membership-acknowledgement admission
(`7 -> 8`) and its `0x01/0x02/0x0b` response burst. The next capture
transaction groups four client frames before responding:
`0x24(seq8), 0x11(state9/trailer18), 0x24(seq9), 0x15(body33)`. The target
client instead produced `0x11(state8/trailer9), 0x15(body22), 0x24(seq9),
0x15(body12)`.

Because every capture response in this group is selected-account id `0x09`,
replay associates the full `0x05/0x0b/0x01/0x02/0x0b` burst with the final
captured `0x15`. A future adapter should retain the live split-update stages
and release that burst only on the second live `0x15`, rather than promoting
it on the first mismatch.

The Run431 derivative now does exactly that. Its staged state machine is
dormant until exact frame-38034 `7 -> 8` admission, rejects out-of-order or
wrong-shape requests, and leaves the Run430 mode unchanged. Offline
connection-20 replay proves that the exact live sequence releases raw capture
response kinds `05/0b/01/02/0b` with body lengths
`8704/1711/342/5/1679` and advances the cursor to captured sequence 10.

Run431 validly exercised this path. The projected live kind-`0x01` body grew
from raw 342 to 351 bytes, so the sent lengths were
`8704/1711/351/5/1679`. Membership acknowledgement sequence 10 arrived 144 ms
after release, followed by sequence 11 and later selected-account requests.
The adaptation therefore crosses the cluster rather than merely sending a
terminal burst.

Every emitted membership event carrier and both downstream producer phases
retained target ordinal `0x48`. Absence of request kind `0x06` is not a replay
gap at this point: valid native Mars Run391 also has no kind `0x06` in its
complete 45-request sequence. Do not infer or fabricate a sensor-sense update
at this boundary without new capture or client-consumer evidence.

Run432 shows that the same v62/v42 configuration can take a different live
request branch. Its projected carriers were `7297/58189`, `1704/13554`, and
`1680/13381`; none of the four split-update stage logs fired, and activity TCP
eventually reset. This does not invalidate Run431's exact staged adapter, but
it means configuration equality is not branch equality. Future matched
experiments must gate on the actual admission/stage logs rather than assume
the cluster will recur.

The alternate branch still drove two ordinal-`0x48`
`TransitionActivitySliceSet` calls through successful nested instantiation
with no rollback, and all four target Mars 0280 packages opened. The first
call resolved against the Plains definition (`0x80d00042`), but by the second
call the same live resolver allocation contained the source Deltas definition
(`0x80b52003`). This proves successful target content instantiation followed
by a late definition rebound; it is not evidence that both calls were target
commits or that a new BAP continuation is required. A raw decode subsequently showed the
actual Run431 row still carried bootstrap insertion `0x48` and key
`0x811c9dc5`; it did not carry insertion `46` or spawn `0x198b9b1f`. The next
experiment therefore stages the real local pair only after the exact split
cluster completes, while keeping checksum `0x3997675b`. It must establish
wire carriage before interpreting any insertion-46 consumer.

Run433 established that carriage. Seven early global rows carried
`0x48/0x811c9dc5/0x3997675b`, and the exact post-split row carried
`46/0x198b9b1f/0x3997675b`. The client still produced only `0x48` native
transitions and nested successes. The event/global mismatch is now explicit:
the last tuple-bearing `root.3.2` row (1713 bytes, bit 13642) still carried
`2/1/0x48/0x811c9dc5`, then the local-pair global arrived without another
typed load event. The next server-only comparator changes that final event and
the post-membership globals together while preserving all earlier scenario
bootstrap rows.

Run434 shows that “post-membership” is not itself the safe switch point. The
server emitted the 1680-byte scenario event and immediately emitted a local
global; the client then never generated the later 1713-byte event path. Thus a
session milestone set before a response batch is rewritten cannot stand in
for proof that a later typed carrier was sent.

The corrected comparator uses the emitted 1713-byte carrier as the state-
machine edge. Before that exact rewrite, globals remain
`0x48/0x811c9dc5/0x3997675b`. The carrier itself becomes
`2/1/46/0x198b9b1f`; only following globals become
`46/0x198b9b1f/0x3997675b`. This ordering preserves the known branch far
enough to exercise the local event rather than preempting it.

Run435 exposed an earlier equivalent-encoding problem. At the primary local-
host membership boundary the responding capture uses kind-`0x15` body 13 and
returns `0x0b(1704)/0x01/0x02`. Successful live runs reach it through a split
12-byte `0x15`, `0x24`, 13-byte `0x15` sequence. Runs424 and 435 instead sent
one body-24 kind-`0x15`; because replay matched only body 13, no 1704-byte row
was released and the later 1713-byte path never formed.

The two body-24 observations share exact bytes 0..17 and 20..23; only the
two-byte activity-local fragment at 18..19 differs. The new derivative
matches that prefix/suffix only after primary continuation and the required
post-`0x30` phase, then maps it to the same captured body-13 response burst.
It deliberately rejects the later unrelated body-24 update observed in
Run435.

Run436 then exercised the normal split form and emitted all four carriers.
Actual typed wire was scenario `72/0x811c9dc5` at body lengths
7297/1704/1680 and local `46/0x198b9b1f` at 1713. The final event correctly
gated two later local globals, but the one-shot native adapter still copied
scenario `0x48` and both scenario transitions succeeded. The 1713-byte row is
therefore too late to author that copy in this lifecycle.

The pre-copy derivative changes the 1680-byte row to the local pair as well,
while preserving the 7297/1704 scenario rows and every global before actual
1713-byte emission. This is a typed-event-only change at the earlier boundary;
it does not repeat Run434's early global switch. Combined and split membership
request encodings remain accepted under the same exact phase guards.

Run437 carried the local tuple in the 1680-byte event while the immediately
following global stayed scenario. The native adapter source nevertheless
remained scenario `0x48`, and the scenario nested transition succeeded. No
1713-byte event followed; the local third event changed later request flow but
did not replace the already-consumed source. The next derivative therefore
projects the 1704-byte primary-host membership event to local as well, while
leaving the initial 7297-byte snapshot and all pre-final globals on scenario.

Run438 emitted 1704 and 1680 with the local tuple, retained every global on
scenario, and still produced a scenario `0x48` adapter source followed by a
successful scenario transition. The 1704-byte response is therefore not the
sufficient one-shot author. The remaining all-local-events derivative changes
the initial 7297-byte snapshot too; later rows remain local when emitted, and
globals retain the existing final-event gate.

Run439 changed that initial 7297-byte snapshot to
`2/1/46/0x198b9b1f`. It was the only typed carrier emitted; three globals
remained scenario and the client disconnected before primary membership.
Only ingress `0x00338f80` hit. The native source/adapter and every downstream
slice transition tracepoint were absent, followed by `PORPOISE`. Thus the
initial snapshot is an early branch input, but the local insertion/spawn pair
is not a valid drop-in value for its scenario-shaped field. This result is
`VALID_RUN439_SHORT_BRANCH_NO_SOURCE`, not Outcome C.

The event-carrier sequence should no longer be treated as four interchangeable
homes for the desired insertion. Runs436--438 move later carriers after the
one-shot copy; Run439 moves the first carrier before source construction but
changes the lifecycle incompatibly. Before another server rewrite, identify
the actual slice-set/insertion producer consumed by the annotated world-
controller slice-set manager.

### Researched quest vendor execution (2026-09-15)

Native `0x0388` now dispatches nine package-bound quest reward events to stored
transactions. Its 12-byte payload contains sign-biased vendor i8, event i16,
action i16 and sale i32 followed by zero. Dialog requests use sale -1; inventory
reward selection uses the native sale index. Unsupported tuples still reject.
See [quest-reward-execution.md](quest-reward-execution.md) for package layouts,
request examples, authorized bindings and evidence limits. Quest reward claims
filter stale captured rows and send one live deletion after inventory projection;
retries do not emit a second deletion of the absent quest item.

The October 28 ordinary Zavala observation recorded one `0x0388` tuple
`9/28/0/113` after the **Talk to Zavala / Accept Titan Gear** dialog. The
inventory publication and success completion preceded a later activity-stream
cleanup rejection. An ordinary reconnect then showed the committed **Mark of
Lost Charge** in the carried inventory, without repeating the action. This is
an exact-value EventIndex/source association, with no independent selector
contrast or immediate completed-reward UI claim. See the
[scoped result](../progress_logs/2026-10-26-visual-semantics/equipment/eq-zavala-vendor-event-001-result.json).

That Tower leave also sent a kind-5 `C1a` purge matching the preceding
whole-written kind-4 `S17` claim. The shared departure handler now preserves
copied claims only from the departing source's committed release and attaches
them only after successful leave. A matching terminal purge is consumed without
output or restored authority, under the existing owner, token, generation and
replacement-admission guards. The separate Results cleanup path is retained.
[Fixture and race checks](../progress_logs/2026-10-26-visual-semantics/equipment/re-zavala-vendor-event-001/departure-cleanup-build-receipt001.json)
cover the correction; the inventory reconnect did not exercise that fixed tail.
