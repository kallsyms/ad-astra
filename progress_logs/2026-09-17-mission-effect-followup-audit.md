# Mission effect and startup follow-up audit — 2026-09-17

Read-only native source throughout:
`captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`.
No emulator input, profile mutation, or event injection was performed.

## Restoration Archon activation is already represented

Native Dock3640 has field3 `[0]` and field5 `0` on Archon squads
`b41e2f1d:1:{2,4,6,8}`. There is no later field3 change on these four squads
through frame5200. Their activation is also carried by explicit actor records:

| Selected effect row | Squad update | Actor update in the same row |
| --- | --- | --- |
|4103 /95 bytes|squad2 field5=1, field6=133456, fields12/13=1/2|actor `:2:3`, generation1, enabled=true|
|4133 /64|squad4 fields12/13=4/3|actor `:2:5`, generation1, enabled=true|
|4146 /122|squad6 fields12/13=4/3|actor `:2:7`, generation1, enabled=true|
|4155 /64|squad8 fields12/13=4/3|actor `:2:9`, generation1, enabled=true|

All four actor records have reset=false and decoded mandatory enums0/0.
Current `restoration_archon` and `restoration_archon_wave` effects already
include these exact rows. Therefore treating their squad routing deltas in
isolation would incorrectly imply a missing spawn command. No missing row was
identified for this initial Archon/support activation; do not synthesize member
demand from a presumed need to change `[0]`.

Warmind wave1 is different: its existing rows59206/44,59212/68,59228/402 already
set squad30 field3 `[4,0]`, squad31 `[2,0]`, and squad32 `[3,0,1]`, respectively.
These rows also carry their captured field6 values. No missing member-demand
row was found for that wave either.

## Warmind split startup handoff

Successful trial F primary frame786/context33 sends a130-byte C15 containing
identity field4, Current56/hash`ae62b01b` with role2/78-byte peer, empty Requested,
and state0. Trial G instead sends the same reference/state in frame6075/context32
as121 bytes, then identity field4 separately in frame6077/context33 as10 bytes.
The length-only130-byte classifier ignored both G updates, omitting the primary
5098-byte scene and1886-byte membership response; sense-start/player-ready never
followed. This was reported to the Warmind owner, who implemented a typed
identity/peer rendezvous separately in `b9d29b3`. The secondary admission mismatch
occurred in both successful and failed trials, so it is not established as the
cause of this divergence. No startup code was edited by this audit.

## Restoration Ghost controller close is omitted

Native world-stream controller `d7f68da0:4:0`, schema`808007d9`:

| Native frame /body | Reset | Generation | Enabled |
| --- | --- | --- | --- |
|2644 /69|true|1|true|
|2843 /69|true|2|false|

The reference and sole dynamic`8080279a` argument are identical between these
two records. Current ship completion installs2644 but omits2843.
Live Restoration H corroborates the gap: frame224/connection2 starts this
controller at generation0/disabled; frame745 at`1789701544.186` changes it to
generation1/enabled, with no later authoritative controller update in the
inspected trace. The agent observed the network Deploy Ghost prompt but no
completed Ghost interaction report after holds.

The narrow next candidate is the native world-stream row2843/69 at the
ship→network transition, preserving normal event-driven progression. This is
an evidence-backed missing close, not a claim that a live fix has passed.

Endpoint52's omitted rows2823/84 and2873/84 are distinct: both retain
generation1/enabled=true and filter reference`d7f68da0:33:71`. Their dynamic
`8080279a` fields6/8 change from1/1.0 to2/0.0. Those argument semantics are not
established, so the initial recommendation does not copy them as a guessed
controller release. No player-pose interpretation of Ghost incident2805's
58-byte payload was established; owner bits alone do not justify a waypoint.


## 2026-09-17 addendum: cage identity and bounded argument evidence

The earlier heading “Ghost controller” overstates the object identity. The
scoped package catalog identifies `d7f68da0:4:0` as
`o_m1_crash_ship_cage_1`, a non-global placement with sense schema `80800387`
and authoritative schema `808007d9`. Endpoint `:4:52` is
`obj_placement_m0_5_o1._object`; endpoint `:4:53` is
`obj_placement_m0_5_o2._object`. These names come from
`v2/internal/bap/content/restoration_sensor_catalog.json`.

The omitted frame 2843 generation/enabled transition remains established,
but releasing Ghost or restoring the second interaction is a causal hypothesis
pending the live trial. Do not describe this object as a global Ghost controller.

Static descriptor `8080279a` is at `0x011787cc`, token `97403a95`, and has
nine mandatory fields in a 36-byte object: three repeated groups of two
32-bit integer fields followed by one float32. Field 6 occupies object offset
`0x18`, field 7 `0x1c`, and field 8 `0x20`. Thus endpoint 52 frames 2823→2873
change the third group from `(1, 0, 1.0)` to `(2, 0, 0.0)`. The descriptor
provides no property names, and this bounded inspection did not establish a
consumer meaning such as Ghost release, interaction enable, animation, or
progress. No additional row is recommended solely from these values.

Analysis ELF: local `.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.
This exactly matches `output_sha256` in
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`:
the documented patch replaces the TLS CA bundle. It is not the later
SignOn-8443/signed-manifest output. The same ELF supplied static descriptors
for the marker extraction in `notes/mission-objective-markers.md`.


## 2026-09-17 addendum: Warmind amplifier incident deduplication

The two native amplifier interactions on connection 16 do not collide under
`phase + incident ID + payload[:4]`:

| Frame | Incident 2934 prefix | Incident 2805 prefix |
| --- | --- | --- |
| 57287 | `2ed4d68c` | `2ed4d68d` |
| 57907 | `2ed4d69a` | `2ed4d69b` |

All four have zero incident arguments and the expected 13/58-byte payloads.
The first four bytes vary; consecutive pairs are consistent with a sequence
identifier, but its exact semantics are not established. This comparison does
not justify a deduplication change. The same capture's Sparrow pair at 55811
uses `2ed4d676`/`2ed4d677`; the terminal pair at 59162 uses
`2ed4d6c4`/`2ed4d6c5`.


## 2026-09-17 addendum: ship interaction closure test offsets

Full traversal of connection 3 frames 2823/84 and 2873/84 confirms their
537-bit endpoint-52 records. Bit offsets below start at the record reset bit:
reset/auth present are true at 0/1; generation is biased32 at 2 (decoded 1),
enabled=true at 34, and source reference at 35 is `811c9dc5:-1:-1`.
Argument count at 90 (2 bits) is 2. First selector at 92 selects `80802140`
at 93; its enum at 125 is raw2/decoded1, filter reference at 127 is
`d7f68da0:33:71`, integer at 182 is biased32 zero, and boolean at 214 is false.
Second selector at 215 selects `8080279a` at 216. Its nine 32-bit values start
at 248. Common first six values are `[0,0,1.0,0,0,0.0]`; field 6 at 440
changes raw `80000001`→`80000002`, field 7 at 472 remains raw `80000000`,
and float field 8 at 504 changes `3f800000`→`00000000`. Authority ends at 536;
sensed-present at 536 is false. These offsets are for this exact two-argument
record shape, not a generic family-4 field parser.

The subsequent native network object update at 3268/84 uses endpoint 53,
filter 72, and final triplet `[1,0,0.1]`. It confirms that these argument
updates target the respective objective-placement objects. It does not name
their client-side property semantics. The Restoration owner received these
invariants for a scoped capture-row closure-chain trial; no live result is
asserted here.


## 2026-09-17 addendum: missing mirrored world player object token

Full `808022a5` decoding shows native primary 2646→2840 and world 2654→2851
make the same sole state change: `root.2.3`, a counted u32 array, changes from
empty to `[de0933db]`. Primary `root.4` is 0; world `root.4` is -1, so the
primary payload must not be substituted verbatim. Native world 2851/51 bytes
contains only `eaaf16e2:12:0`. In this exact 276-bit record, owner key begins
at bit 112, array count at 190 (4 bits), its value at 194 (32 bits), and
sensed-present=false at 275. Owner identities require the normal live rewrite.

Package descriptor matching resolves the value to the network interaction
object: `de0933db` is descriptor+0x34 in `80ccab42`, the `d7f68da0:4:53`
object named `obj_placement_m0_5_o2._object`, and in `80cc3a33`, its mission
slot-reference alias `1200a031:61:41`. Earlier primary value `6607d3fa`
similarly matches ship object52 and alias61:40. Exact tags, hashes and offsets:
`progress_logs/mission-player-state-20260917-evidence/restoration-object-tokens.json`.
These are interaction-object identity tokens; the list's exact client-side
consumer semantics have not been established.

Read-only trial J inspection corroborated the stream mismatch: primary frame
364 carried `[6607d3fa]`, frame710 cleared it, and frame714 carried
`[de0933db]`. All inspected role2 world player updates retained the empty list.
This establishes a missing mirrored state update, not a passed live fix.
The scoped candidate is native world2851 under the owned ship→network command;
no unrelated player flags or rows are recommended by this finding.
