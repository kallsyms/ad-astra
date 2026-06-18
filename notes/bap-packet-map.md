# BAP Packet Map

This is the concise current packet reference for the updated 1.24/Taken King
client. Detailed run history lives in `progress_logs/packet-re-20260528.md`.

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
| `0x0a/0x0b` | Generated completion request/response. Common retail `0x0b` body is `00 c8 <request-token-u16> 18 <server-sequence-u32>`. Special early responses for tokens `0x01f7`, `0x00ce`, and `0x00cd` are longer. |
| `0x0c/0x0d` | Status-like request/response around key `07bad13f`; response body is normal `00c8`. |
| `0x7b` | Main resource/record-list carrier. This is the major production-data source, not just a boot gate. |
| `0x20/0x21` | Client sends empty `0x20` immediately after first large `0x7b`; server replies `00c82000`. Gameplay meaning not fully proven. |
| `0x15/0x16` | Client sends an identity/capability protobuf-like envelope after `0x21`; server replies plain `00c8`. Retail payload includes duplicated binary identity/capability blobs with PS3/user/build strings. |
| `0xab` | BAP push/container, not Demonware 210. Handler reads an inner two-byte id, decodes through BAP tables, and inserts a simulation queue event. Retail has later client protobuf-like `0xab` payloads containing session/network/status strings. In Tower no-peer replay, the post-activity `0xab` response is branch-controlling: the May 28 tail graft can steer the client into the captured `0x0068`, `0x12`, repeated `0x2a`, and `0x10 -> 0x11` sequence. The remaining failure is after the activity selected-account terminal/post-terminal path closes, not before this main sequence. |
| `0x12/0x13` | Small binary/protobuf-like status pair. Request is an 8-byte token; response is `00c8` plus fields `1 = token`, `2 = 0`. |
| `0x17/0x18` | 40-byte binary identity/key lookup containing user/build material; response is `00c8` plus request material and runtime parent key `4000000007bad13f`. |
| `0x2a/0x2b` | Protobuf-like director/activity request/response family. Requests commonly include `1=2`, a subtype in field `2`, a qword/session token in field `3`, and subtype-specific nested fields. Responses are `00c8` plus protobuf-like fields mirroring the subtype/session token. |
| `0x10/0x11` | Activity handoff request/response family. The client request is eight bytes; the server response is `00c8`, the eight-byte request token echoed back unchanged, then the activity endpoint IPv4 and port. Retail captures with zero request tokens and endpoint `172.97.56.117:30001` therefore show `00c8 0000000000000000 ac613875 00007531`. The local v2 server should answer a zero-token localhost handoff as `00c8 0000000000000000 7f000001 00007531`; writing the captured endpoint into the token slot prevents the activity BAP connection from opening. Some no-peer Tower-load captures then send server `0x1c` and expect client `0x1d`; replaying the captured `0x1c` without the right surrounding state is rejected, and even with a May 28 tail graft the live client currently closes without sending `0x1d`. |

Current selected-account terminal examples:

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

Current v2 Cosmodrome profile note: `-destination-profile cosmodrome` uses the
May 28 first-mission capture
`captures/ps3/traffic/20260528-235922/decrypted/decrypted_bap.jsonl`.
Patched-ELF RPCS3 verification on 2026-06-14 reached the first-mission
cinematic, skipped through main-session director/handoff, and opened the
activity BAP connection on `127.0.0.1:30001`. Fresh rerun evidence is in
`.d1/runlogs/v2-cosmodrome-rerun-20260614-verify/`; it again shows the
first-mission ship cinematic, Cosmodrome Director `0x2a -> 0x2b`, local
`0x10 -> 0x11`, and activity BAP. The activity selected-account stream matched
the May 28 branch through `03 11 25 15 25 30`, then diverged into
`15 0f 25 ...` and ended in `baboon`. In the May 28 branch,
selected-account kind `0x30` is silent; v2 should not answer it with a
synthetic minimal status in the Cosmodrome profile. The remaining gap is
branch-correct `0x08/0x09` activity state, not destination selection,
pre-director resources, or the `0x10/0x11` handoff.

Director map-unlock probe note: overlaying the early May 29 level-2
`b5df2907`/`eb4b8439`/`e274e8af`/`30d274d2` resource bodies onto the current
`tower-solo-gold` v2 startup is not a destination unlock shortcut. In
`.d1/runlogs/v2-dest-unlock-may29-overlay/`, the client still opened the
Solar System and Earth detail maps, but the Earth activity markers disappeared
instead of becoming launchable; pressing Cross at the prior inactive Divide
node coordinate produced no `0x2a`, `0x2b`, `0x10`, or `0x11`. Treat this as a
negative broad-substitution result and narrow future work to specific
resource-row fields or a capture-backed route/profile, not wholesale May 29
state replacement.

A narrower 2026-06-14 probe replaced only the selected-character
`0xeb4b8439`/`0x200000000ef35ec8` body in
`tower-solo-gold-character-select-inventory` with the May 29 level-2
selected-inventory body. In `.d1/runlogs/v2-dest-unlock-eb4b-only/`, that was
enough to make the Earth/Old Russia activity markers disappear and again
prevent any `0x2a` emission on Cross. The marker visibility/admission field is
therefore in this early selected-character child, but May 29's whole body is a
bad value set for the current Tower-solo startup branch.

Director runtime tracing on 2026-06-16 corrected one stale RE assumption. The
old `EBOOT.elf` addresses (`FUN_00307544`, callsite `0x00307cec ->
FUN_00259300`, return `0x00307cf0`) and the old `selected+0xbb8` 20-entry
table model are not the active 1.24 Director materializer path. The matching
1.24 shape is `FUN_0033944c`, callsite `0x00339c00 -> FUN_0027382c`, return
`0x00339c04`, row resolver `FUN_001d585c`, and row-store globals
`DAT_01a20b78`/`DAT_01a20b7c` with rows indexed by `(row_id & 0x1fff)`. The
compact runtime Director block written by `FUN_0027382c` is at
`selected+0x770`: count at `+0x770`, then up to 20 `0x28`-byte entries at
`+0x778`. Corrected non-stopping and software-breakpoint RSP traces against
the v2 Tower/Director flow hit none of `0x0033944c`, `0x00339c00`,
`0x00339c04`, or `0x0027382c`; see
`.d1/runlogs/v2-dest-unlock-director-materializer-v124-20260616-130449/`.
Treat packet-side `root.0.3.1.125 off=0xbb8` as a progress-shaped array entry,
not this live Director table. Future init-time mutation work should trace the
`0x7b` child apply handlers into the 1.24 row store and selected row object,
instead of pushing debug events or mutating old Stage20-era progress bits.

Follow-up `0x7b` work found the better v1.24 row-apply hook: parent child
applicator `0x005b40e8`, nonzero child callsite `0x005b4210 -> 0x0047dcc8`,
decoded row-key check `0x0047df74`, new-row notification
`0x0047dfa8 -> 0x0047efb0`, and existing-row update
`0x0047dfe0 -> 0x0048024c`. At `0x0047df74`, `r28` is the decoded runtime row
and `r27` is the child key being verified against `*(u64 *)r28`. A narrow
init-time mutation replacing only the selected-character inventory
`b5df2907` child with the captured May 29 light-8 36-byte body was a clean
negative: the flow reached the Director, but the map still showed only
Tower/Earth. The 12-byte Tower body only sets selected-character key
`root.0.3`; the 36-byte May 29 bodies additionally set `root.0.8` and
`root.0.12` (`root.0.12.0` is `0xe600000000` for May 29 level-2 and
`0xf000000000` for May 29 light-8). This tail is real state, but not sufficient
by itself to unlock destinations.

Additional init-time probes on 2026-06-16 tested the May 29 level-2
second-selected branch that directly precedes the LOG's "open director" action.
Replacing the Tower selected `eb4b8439` body with that second-branch body
(`frame_order=520`, `sha=d6d41948`) was clean but negative. Transplanting the
second-branch pre-Director packet set (`0x00cd`, first `0x02be`, ack-gate
type0/type2 rows, and deferred `0x02be` rows) was also clean but negative.
Finally, setting selected `eb4b8439` top-level optional-field presence bits
`0x1ce..0x1d7` was accepted by the client, emitted the normal `0x0068` and
post-Director resources, and still left the live Director profile at
`present_mask=0x1` / `destination_mask=0x1`. Treat available
May 29/Cosmodrome selected/pre-Director body substitution and shallow `eb4b`
presence-bit setting as exhausted negative controls for destination visibility.

Further init-time destination-unlock probes narrowed one account-side hazard.
In `0x80801803 -> 0x808018c7`, account field `5` is the nested
`0x80801716` route/progression-shaped block; the current Tower bootstrap has
that field absent at bit `0x8a`. Older May 27/28 bootstrap rows sometimes have
field `5` present but both `0x80801716` children absent, while later small
captured `b5df2907` deltas set `root.0.5.0.1.0` counters such as
`0x00100000`, `0x01500000`, and `0x01700000`. Directly inserting either the
old synthetic Stage20-shaped field-5 payload or a captured counter-shaped
field-5 payload into the large Tower bootstrap body is unsafe: the known schema
walk ends near bit `0x9f` and leaves a large opaque tail, so insertion shifts
unknown account/settings data and drives the client into first-run
screen-bounds/brightness UI with only `0x00fa` polling. Sending the captured
`0x00100000` `b5df` delta as an `after-select` init fixture is also phase-unsafe
as tested; it reaches selected-character flow, queues the delta, then the client
sends `0x00ab` and disconnects with `porpoise`. Treat the `b5df` field-5
counters as real captured state transitions, but do not use bootstrap bit
insertion or unsequenced after-select injection as an unlock strategy.

Follow-up selected-row and Director-delta probes were also clean negatives.
Replacing only the normal Tower `0x0068` Director resource with either the
May 29 second-branch `0x0068` body or the Cosmodrome first-mission `0x0068`
body did not change the Solar System destination bitsets; both runs reached the
Director with `present_mask=0x1` and `destination_mask=0x1`. Splicing the
captured route/progression shape into the selected-character `b5df2907` row was
phase-safe but also negative: the `b5df-selected-route-counter` probe produced a
17-byte selected `b5df` body, and the full `b5df-selected-route-block` probe
produced a 1073-byte selected `b5df` body, but both still showed only the
baseline Tower/Earth map and the same `0x1/0x1` masks. Treat selected `b5df`
field-5 counter/block splices and late `0x0068` substitutions as exhausted
negative controls for initial destination visibility.

Moon-unlock capture probes on 2026-06-16 changed the working model. Replacing
the whole `tower-solo-gold-character-select-inventory` `0x7b` list with
`moon-unlocked-selected-character-inventory` from
`captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl` was
positive: the v2 client reached the Director and visibly showed the Moon node
beside Earth/Tower
(`.d1/runlogs/v2-dest-unlock-moon-selected-full-probe-20260616/director-after-click.png`).
The runtime Director dump still reported `present_mask=0x1` /
`destination_mask=0x1`, so those currently named fields are not a sufficient
oracle for visual destination presence.

The positive Moon selected-inventory list is a coherent snapshot, not a single
late packet. Child-level diff against the Tower selected inventory:

- Tower frame `152`: one type-4 parent, sequence `0x37`, 22 children.
- Moon-unlocked frame `153`: one type-4 parent, sequence `0x1af`, 47 children.
- Shared `b5df2907` selected/account child changes from 12 to 16 bytes.
- Shared `eb4b8439` selected-character child stays 20416 bytes but changes
  body content.
- Runtime item child `0x0eb6ac38` gains 28 Moon-only item rows, removes three
  Tower-only rows, and changes one shared item row.

Two isolation probes define the boundary:

- Moon item rows with Tower `b5df2907` and Tower `eb4b8439` restored were
  accepted but negative; the Director showed only Earth/Tower
  (`.d1/runlogs/v2-dest-unlock-moon-items-only-probe-20260616/flow/016-screenshot.png`).
- Moon `b5df2907` plus Moon `eb4b8439` with the Tower item-row set were also
  accepted but negative
  (`.d1/runlogs/v2-dest-unlock-moon-summary-bodies-probe-20260616/director-after-manual-click.png`).

Current truth: at least the Moon Director node is controlled by a coherent
selected-character inventory/state snapshot in the init-time `0x7b` selected
inventory, requiring both the Moon summary-body changes and the Moon item-row
set. The `eb4b8439` body still appears to affect last-location/orbit backdrop,
but it is not sufficient for Director visibility by itself. Earlier transition
`0x0068` `p2`/`p4` injections are phase-unsafe at login/Director time even when
their resource sequence is seeded from the captured parent sequence, so treat
them as captured state transitions, not the init-time unlock source.

The 2026-06-17 synthetic row sweep is also negative. Starting from the positive
Moon selected-inventory list, v2 cloned `0x0eb6ac38` runtime item rows and
matching `eb4b8439` references for destination package raw kinds including
Earth/Cosmo `0x80cd`, Venus `0x8100`, Mars `0x80d2`, Reef `0x811b`, Moon
`0x80d6`, Dreadnaught/Hiveship `0x8128`, and Mercury variants
`0x814d/0x8155`. Accepted chunked probes covered the high raw-kind neighborhood
`0x9700..0x9910`, but the Director still showed only Earth, Moon, and Tower.
A broader sweep adding support `0x87xx`/`0x8dxx`/`0x95xx` families plus 522
high rows was rejected with `weasel` after selected-character inventory. Do not
continue blind raw-kind cloning as the primary unlock strategy; trace
`0x0047df74` row-apply objects or statically map which selected-inventory rows
feed the Director node state.

Static v1.24 Director analysis later found the destination-bitset membership
predicate at `FUN_003891c0`: `*(r3 + 0x2c + ((id >> 5) * 4)) &
(1 << (id & 31))`. Known direct callers include `0x00387680`, `0x00387ad4`,
`0x00387e48`, `0x00388120`, `0x0038818c`, and `0x003883dc`. `FUN_00387900`
iterates a static candidate list and gates each candidate id through this
bitset at `0x00387ad4`; upstream around `0x00377308`, the selected/Director
object resolves the state row/object that feeds that bitset. This supports the
current model that `0x2b` provides candidate Director data, while
selected-inventory/progression state gates which nodes are visible.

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
| `0x00` | `0x00e2e31c` | Typed selected-account row update. |
| `0x01` | `0x00e2e54c` | Typed selected-account row update. |
| `0x02` | `0x00e2e6f4` | Typed selected-account row update. |
| `0x04` | `0x00e2e864` | Typed selected-account row update. |
| `0x05` | `0x00276300` | Small status/latch row; calls `0x0012f264` with the body, then sets bit `0x0200` in state flags at `state+0x128` if the call succeeds. |
| `0x07` | `0x00271360` | Large resource-like row update; decodes a `0x811c9dc5` sentinel-keyed body and resolves a runtime resource row. |
| `0x0a` | `0x00e2e9ac` | Compact state update via helper `0x00271224`. |
| `0x0b` | `0x00271618` -> `0x00271494` | Large profile/selected-account snapshot materializer; initializes/copies about `0x5038` bytes under the account object, calls `0x001db34c`, sets bit `0x0100` at `state+0x128`, and may update `state+0x12c`. |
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

Additional generated mutation families are identified by token and response
shape but not yet decoded enough for structured generation:

| Token | Observed role |
| --- | --- |
| `0x0192` | Use/consume treasure or reward package; creates inventory item rows and updates p4 summary rows. |
| `0x0195` | Generic item/container transfer, claim, or receive completion. Vault examples in `20260609-154432` use `u16 token`, `u16 transfer_op`, `u64 item_key`, `7-byte tail`; a postmaster claim in `20260604-192149` uses the same token with a zero item-key slot. Paired server rows update p4 `b5df2907`/`eb4b8439` container state. |
| `0x02bd` | Large settings/UI-state write. Helmet toggle pair differed by one byte in the client body and produced small p0/p4 deltas. |
| `0x02be` | Large refresh/poll-like generated request; appears during startup and often near `0x02bd`, but also independently. |
| `0x0385` | Eververse/vendor purchase path; creates item rows. |
| `0x0388` | Vendor/quest/reward acceptance path; creates and tombstones item rows. |

Static anchors in the v1.24 ELF:

- `0x0193` wrapper around runtime `0x00471c6c`: saves the selected u64 item
  key, loads token `0x0193` at `0x00471ca4`, stores the high/low key words
  around `0x00471d3c`, then submits the generated request.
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
- The same `0x0195` token appears in the postmaster claim capture
  `captures/ps3/traffic/20260604-192149`: request
  `01959495000000000000000096158000000100` produced p4 `b5df2907`/`eb4b8439`
  rows. Treat `0x0195` as a broader transfer/claim/receive operation, not as
  vault-specific.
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
  manager table `0x80a5f178`, not the older `0x80aaNNNN` correlation.
  Manager vfunc `+0xb4` (`0x001d0b68`) resolves active root `0x80a58001` and
  reads `root+0x144`; manager vfunc `+0x1fc` (`0x001cca50`) indexes the
  resulting table as `(public_hash, zero, investment_item_row_tag)` entries.
  Entry index `idx` maps to raw BAP kind `idx | 0x8000`.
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
  `0x80a5f178` table resolves `0x4bf4be3f` to raw compact kind `0x8825`.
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
- Reward/vendor flows (`0x0192`, `0x0195`, `0x0385`, `0x0388`) create and
  tombstone runtime `0x0eb6ac38` inventory rows. Later `0x0193` equip requests
  reference those newly created item keys directly.
- Character creation uses generated token `0x01f5`. The successful Warlock
  creation run `captures/ps3/traffic/20260528-235221/decrypted/decrypted_bap.jsonl`
  sends `0x01f5` at frame order `363` when the user finishes customization.
  The server replies with a p4 `0x7b` resource burst for new character key
  `0x200000000ef38648`, then a 17-byte `0x0b` success body whose final u64 is
  the compact key suffix `0x00000000ef386480`. The same run then sends a
  second `0x00ce` roster request and receives the 4177-byte one-character
  roster body used again on the next launch
  (`captures/ps3/traffic/20260528-235641/decrypted/decrypted_bap.jsonl`).
  Known `0x01f5` create-request fields are body-relative after stripping the
  two-byte token: MSB bit `16` length `2` is class
  (`0=warlock`, `1=titan`, `2=hunter`), bit `20` length `2` is race
  (`0=human`, `1=awoken`, `2=exo`), and bit `22` length `1` is gender
  (`0=masculine`, `1=feminine`). The pre-create `0x00ce` fixture currently
  used by v2 to expose the create slot is still capture-backed and includes
  visible captured roster-card material; treat it as an unknown UI boundary,
  not as a decoded empty-roster schema. Runtime validation in
  `v2-rpcs3-20260614-create3-relaunch2` showed that BAP-created Titan
  relaunches should use this 2149-byte create-flow roster boundary rather than
  the generic 4177-byte Tower-solo `0x00ce` fixture, because the Tower fixture
  exposes an extra captured Warlock row that is not present in SQLite.
- Director destination selection uses a compact protobuf-like `0x2a/0x2b`
  cluster. The launch/session transition also introduces alternate p0/p2
  parent keys such as `40000000019de606`, `4000000007b1957b`, and
  `40000000079a4ff1`, starts the second connection's `0x8/0x9` session stream,
  and includes a server `0x12d` activity-state push.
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
- Cosmodrome gameplay shows server-driven acquisition/progression deltas:
  Khvostov pickup creates item row `60000019d4579372` and p4 summary updates
  without a client `0x0193` equip request. Treat that run as a later gameplay
  and session-stream corpus, not the first generated-state implementation
  target.

The old synthetic parent key `0000000100000000` and synthetic class tokens are
not present in the retail capture.

## Character-Select Row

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
| 0 | `0x08` | u64 | - | race/species enum |
| 1 | `0x0c` | nested | `0x808017fc` | small byte fields, visible role unknown |
| 2 | `0x30` | nested | `0x8080181a` | compact appearance/customization-like block |
| 3 | `0x68` | nested | `0x80801755` | first nested u32 is visible level |
| 4 | `0x930` | nested | `0x80801855` | equipment/resource-like block |
| 5 | `0x84` | nested/ref | `0x80801923` | hash/ref or generated/repeated-like metadata |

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
