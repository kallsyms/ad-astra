# 2026-06-25 Destination Unlock (Director map) — static packet research

Goal: find what part of the initial login packet state controls which Director
destinations are unlocked. Prior work (notes/v2-debug-api-tower-items-...:807)
reproduced a Moon orbit/Director by projecting the *whole* Moon selected-
inventory fixture but could not isolate the control (all single-field/partial
live isolation probes were negative). Could not test live (RPCS3 in use), so
this is static.

## Captures compared (3-way triangulation)

- `20260616-161919` ctx2 login = Earth+Tower (session START, pre-Moon).
- `20260616-172247` ctx2 login = Moon unlocked (post-gameplay re-login).
- `20260625-215732` ctx2 login = fresh hardware capture, also Moon-unlocked.
  Decrypted with `tools/ps3_decrypt_capture.py` to `/tmp/d1_fresh_decrypted/`
  (capture dir is root-owned; rerun decrypt to regenerate). 55 BAP frames.

Triangulation logic: the destination-unlock field must satisfy
`Moon == Fresh != Earth` (both unlocked states agree, differ from locked).

## Binary context (EBOOT.elf, Ghidra)

D1 content-definition type-name clusters at `0x011c98e0` and `0x011dd340`
include adjacent `director book`, `director pane`, `destination`, `place`,
`region`, `unlock mapping`, `unlock`, and `unlock flags`. So the Director map is
built from director-book/pane/destination/place/region definitions and gated by
the D1 **unlock-flag** system. (Strings have no direct xrefs; the EBOOT is
stripped of game symbol names, so name/xref tracing of the director-build code
is not available.)

## Findings

1. **The selected-character summary scalars do NOT control it.** Decoding the
   `0xeb4b8439` body (`0x80801743 -> 0x80801714`, 18 fields) for all three is
   near-identical. The only differing decoded scalar is `root.0.6.2`:
   Earth `0x3be`, Moon `0x70e`, Fresh `0x77e`. All three differ even though
   Fresh and Moon are BOTH unlocked, so `root.0.6.2` is last-location/session
   state = the **orbit backdrop** control (the thing already solved), NOT the
   destination unlock. (`root.0.6` = the ctx33 "field 6" last-location state.)
   This is a useful side result: it pins the backdrop to one scalar field.

2. **The unlock correlate is the character story-quest/item array.** The only
   consistent `Moon == Fresh != Earth` signal is the selected-character item
   reference array (`root.0.3.1` + the matching `0x0eb6ac38` runtime rows):
   Earth has 20 runtime kinds; Moon and Fresh have the SAME 45 kinds
   (byte-identical kind set). The 24 added kinds include the campaign quest
   steps `0x972c/0x9775/0x97c2/0x9887/0x98ba/0x98c1/0x98f3` — notably
   `0x98c1 = "The Dark Beyond"`, the first Moon mission — plus Moon gear; the
   early steps `0x975b`/`0x9773` (Retrieve Your Ship / Early Days) are gone.

3. So destination unlock tracks **campaign/story-quest progression** carried in
   the selected-character inventory snapshot, gated through the unlock-flag
   system — not a standalone summary-body scalar. This explains every prior
   negative isolation: swapping summary bodies or item rows alone fails because
   the client cross-validates `root.0.3.1` references against the actual
   `0x0eb6ac38` rows, so only a COHERENT story-progression snapshot takes
   (matching the one positive: the full-fixture projection, which DID show the
   Moon node). The current v2 projector only sets the backdrop/last_destination,
   not the full story-progression item set — hence destinations stay locked.

4. Secondary candidate, not confirmed: the account row `0xb5df2907`
   (`0x80801803 -> 0x808018c7`) `root.0.6.0` count is 18 (Earth) vs 21 (Fresh);
   `root.0.6` is a `0x808016e0` reference array (same schema as the item array).
   Confounded by the 9-day gap (also `root.0.7`/`root.0.22` present->absent),
   and the array decodes sparse, so this is a "check live" lead, not a result.
   The Moon capture (`172247`) ctx2 account row is only a 16-byte delta, so a
   full Earth-vs-Moon account diff was only possible via the fresh capture.

## Update: unlock is NOT in the 0x7b snapshot (triangulation)

Added the fresh `20260625-215732` capture (decrypt via `tools/ps3_decrypt_capture.py`
to `/tmp/d1_fresh_decrypted/`). It is the PS3 talking to the LOCAL v2 server, so
its state is whatever v2 serves (the projected `172247` Moon fixture); its char
inventory is byte-identical to `172247` (45 kinds). Key points refining the
earlier findings:

- `root.0.6` (account `0xb5df2907 -> 0x80801803 -> 0x808018c7`) is a sparse
  `0x808016e0` reference array with ONE populated entry (kind `0x9615`); the
  `root.0.6.0` count `18->21` is a high-water/sequence, NOT a destination count.
  Ruled out.
- `0x30d274d2` (char settings/gameplay deltas) and `0x1d7bb8f6` (account
  Type0Link row) recur throughout; the periodic ~2092B pushes are settings/
  gameplay bundles, not activity/destination availability. Ruled out.
- FULL real-hardware account body diff (`ctx1`, len 17285, both June 16 ~1h
  apart): decoded SCALAR fields are identical Earth vs Moon. The raw bodies
  differ only in a large bit-packed region the v1.24 schema decoder cannot parse
  (~byte 1109+). Triangulating that region Earth/Moon/Fresh: Fresh == Moon (not
  Earth), and a value there increments `0x010e -> 0x013d -> 0x014d`
  (Earth->Moon->Fresh) = account PROGRESSION/counters, not destination flags.
- DECISIVE: v2 replays the full Moon `0x7b` fixture (char inventory = Moon AND
  account region = Moon) yet destinations stay LOCKED. So the persistent
  destination-unlock state is NOT carried in the `0x7b` char/account login
  snapshot at all. It must be delivered elsewhere (a non-`0x7b` BAP packet id,
  or the SignOn/HTTPS character data) that v2 does not replicate.

This redirects the search away from the `0x7b` inventory/progression bodies that
prior work (and this log's first pass) focused on.

## RESOLVED: destinations come from the 0x2b subtype-4 director response

After proving the unlock is NOT in the 0x7b char/account snapshot (above) and
NOT in the 0xb profile snapshot either (triangulation: Fresh==Moon in all of
char inventory, account body, AND the 0xb selected-account/profile snapshot —
112/117 differing words match Moon, 0 match Earth — yet destinations are
locked), the carrier is the DIRECTOR QUERY RESPONSE, not a state snapshot.

Structural enumeration (clean Tower `20260608-231701` vs Earth login vs Moon
`172247` vs Fresh `0625`) shows NO Moon-specific 0x7b row token or BAP id, and
identical non-0x7b response size profiles. The one response that differs by
unlock state is the `0x2b` subtype-4 director-selection bootstrap (the orbit
director state), specifically its field-4 header (field 4.1):

| field | Earth+Tower (Tower-0608 AND Earth-161919) | Moon (172247) |
| --- | --- | --- |
| f1 (director-state/book ref) | `0x94fae7d50f` | `0x99a293e709` |
| f2 | 1 | 6 |
| f3 | 15 | 30 |
| f6 | absent | 20 |
| f7 | absent | 5 |

The field-4.2 candidates list (5 activity-template entries) is byte-identical
across all; only the header discriminator + counts change. So the server
selects a director-book/activity-graph reference (and node counts) from the
character's progression and returns it in `0x2b` subtype 4; the client renders
available destinations from that referenced director-book definition (matches
the EBOOT `director book`/`director pane`/`destination`/`region` definition-type
cluster at `0x011c98e0`/`0x011dd340`, gated by `unlock flags`).

Why v2 leaves destinations locked: per `notes/packet-structs/0x2a-0x2b-director-activity.md`,
v2 names `0x2a/0x2b` `unknown-*` and REPLAYS captured `0x2b` statuses by subtype
with live token/context. If the captured/replayed subtype-4 status is an
Earth+Tower one (`f1=0x94fae7d50f`, `f2=1`, `f3=15`), the Director shows only
Earth+Tower regardless of how complete the projected inventory/profile is.

Confirmed vs inferred: CONFIRMED that the subtype-4 header discriminator + counts
differ locked-vs-unlocked across 3 independent real captures and are the only
unlock-correlated response. INFERRED (needs confirmation) that f1 is the
director-book/activity-graph hash and f2/f3/f6/f7 are pane/node counts; the
exact subfield semantics and whether the client also consults `unlock flags`
when expanding the book are not yet pinned (EBOOT is stripped of game symbols).

v2 fix direction: compute/emit the Moon subtype-4 `0x2b` header
(`f1=0x99a293e709`, `f2=6`, `f3=30`, `f6=20`, `f7=5`) for the Moon-unlocked
character instead of replaying the Earth status.

## Live test of the 0x2b hypothesis: REFUTED (and why)

Pointed the v2 subtype-4 director fixture at the Moon frame (172247 frame_order
246; verified via `go test` that the loaded payload had the Moon header
f1=0x99a293e709/f2=6/f3=30/f6=20/f7=5), rebuilt, ran the server, drove RPCS3 to
the orbit destinations screen. Result (user-verified manually): Moon still
greyed/locked.

Root cause of the misfire: the server traces for that session contain ZERO
`0x2a` director requests (frame ids seen: 0xfa/0xfb x37, 0xa/0xb x14, 0x7b x10,
0xc/0xd, 0x20/0x21, 0x1e/0x1f, 0x15/0x16, 0x12e/0x12f), and neither director-book
id (Moon `99a293e709` nor Earth `94fae7d50f`) appears on the wire. So OPENING the
destinations screen does not send a `0x2a/0x2b` subtype-4 exchange at all — that
exchange is LAUNCH-time only (selecting a destination to launch). The Director
greyout is therefore computed CLIENT-SIDE from the login state, with no director
query. The `0x2b` subtype-4 header differs by progression but is a symptom, not
the greyout control.

Open tension to resolve next: the greyout is login-state-derived, yet the user's
fresh v2 capture served Moon-looking login state (inventory + account region +
0xb profile all triangulated == Moon) and destinations were still locked. So
either (a) the specific greyout field is a part of the login state v2 does NOT
faithfully serve from the tower-solo-gold seed (it stayed Earth+Tower), or (b)
it is not in the captured BAP login state at all (client-side cache / content
manifest). Decisive disambiguation: seed the v2 server with the FULL real Moon
capture (172247) so every served login response is real Moon state, then check
greyout. v2 fixture change reverted; running moontest binary still has the (now
inert) Moon `0x2b` and can be discarded.

## Next definitive step

The `20260616-161919` capture is one continuous session that starts Earth+Tower
and crosses the Moon unlock (~17:18, "The Dark Beyond"). Diffing the in-session
character/account delta immediately before vs after ~17:18 pinpoints the exact
state change at unlock time (story-quest item add vs a dedicated unlock field),
without the 9-day account noise. Live A/B then needs a COHERENT story-
progression projection (full Moon item set + matching references), not a single
scalar.

## 2026-06-26 addendum: clean June 25 unlocked-login diff

Decrypted the user's fresh clean login/select-Titan capture
`captures/ps3/traffic/20260625-215732/` into ignored scratch
`.d1/runlogs/destination-unlock-20260625-215732-decrypted/decrypted_bap.jsonl`
with `tools/ps3_decrypt_capture.py`. The decrypted flow has 55 BAP frames, nine
server `0x7b` resource-list frames, and no `0x2a/0x2b` Director/activity
request/response at all. The user later noted this capture likely did not open
the Director, so this only rules out an eager Director/unlock fetch during
login/select-Titan bootstrap. It does NOT by itself rule out lazy fetching on
first Director open; an open-no-launch capture is still needed for that. The
separate v2 live test that opened the destinations screen and logged zero
`0x2a` requests remains evidence against an open-time fetch in that server
path, but clean hardware confirmation is still missing.

Selected-character init comparison across locked and unlocked logins:

| capture | state | selected-load order/context | children | runtime rows | selected body |
| --- | --- | --- | --- | --- | --- |
| `20260529-003132` + 20260527 login | Earth+Tower | `291 / ctx2` | 22 | 20 | `len=20416 sha=00713f39` |
| `20260608-231701` | Earth+Tower | `152 / ctx2` | 22 | 20 | `len=20416 sha=63c23a97` |
| `20260616-161919` initial | Earth+Tower | `703 / ctx2` | 22 | 20 | `len=20338 sha=647b865a` |
| `20260616-172247` | Moon unlocked | `153 / ctx2` | 47 | 45 | `len=20416 sha=0839fcb1` |
| `20260625-215732` clean login | Moon unlocked | `606 / ctx2` | 47 | 45 | `len=20338 sha=16d87a7d` |

The old locked captures have the same 20 unique runtime compact kinds:

`80c6 80c8 80ca 80cc 80ce 80d3 82c6 82c7 833a 835e 8d70 8dbd 8e0e 8e17 9176 94f5 954b 95ba 975b 9773`

The Moon-unlocked captures have the same 41 unique runtime compact kinds:

`80c6 80c8 80ca 80cc 80ce 80cf 80d0 80d3 80e2 80e5 80e8 8145 8149 8164 82c6 82c7 833a 835e 87e2 87e7 87ea 87ee 87f0 87f1 8d70 8dbe 8dc9 8e0e 8e17 9176 94f5 954b 954f 95ba 972c 9775 97c2 9887 98ba 98c1 98f3`

Unlocked-common minus locked-union:

`80cf 80d0 80e2 80e5 80e8 8145 8149 8164 87e2 87e7 87ea 87ee 87f0 87f1 8dbe 8dc9 954f 972c 9775 97c2 9887 98ba 98c1 98f3`

Locked-only kinds:

`8dbd 975b 9773`

The clean June 25 unlocked flow and the June 16 unlocked flow also share the
same high-slot quest/progression selected-reference cluster in the
`0xeb4b8439/0x200000000ef35ec8` selected-character body. The locked captures
carry only the early quest refs:

- `0x975b`, key `0x60000019d45798ec`, meta `(1,31,0)`, label
  `A Titan Rises / Retrieve Your Ship`.
- `0x9773`, key `0x60000019d457a51a`, meta `(1,20,0)`, label
  `Legend of the Titan / Early Days`.

Both Moon-unlocked captures replace that area with the seven-entry story/
progression cluster:

- `0x98ba`, key `0x60000019d5b19243`, meta `(1,100,2)`, selected slot `278`,
  label `Nothing Left but the Fall / The Last Array`.
- `0x9775`, key `0x60000019d5b19e1f`, meta `(1,95,0)`, selected slot `279`,
  label `Front Lines`.
- `0x98c1`, key `0x60000019d5b18597`, meta `(1,90,0)`, selected slot `280`,
  label `The Dark Beyond`.
- `0x97c2`, key `0x60000019d5b19b57`, meta `(1,94,0)`, selected slot `281`,
  label `Slay Enemies`.
- `0x972c`, key `0x60000019d5b18973`, meta `(1,92,0)`, selected slot `282`,
  label `Bounty Hunter / Complete a Bounty`.
- `0x98f3`, key `0x60000019d5aac2d9`, meta `(1,93,0)`, selected slot `283`,
  label `Staking a Claim`.
- `0x9887`, key `0x60000019d5b17f56`, meta `(1,99,0)`, selected slot `284`,
  label `A Lay of the Land`.

Byte-level check: in selected-body region `0x18b0..0x1970`, the three locked
captures are byte-identical, the two Moon-unlocked captures are byte-identical,
and the locked-to-unlocked replacement is exactly the same 27 spans / 73 bytes
for `20260608 -> 20260616 Moon` and `20260616 initial -> 20260625 clean`. This
is the strongest packet-level evidence that the destination unlock is tied to a
coherent selected-character story/progression snapshot, not a broad capture-age
or account-noise artifact.

Other carriers checked:

- `0x2b` subtype 4 is still progression-correlated at launch/activity-selection
  time. The clean June 25 unlocked login has zero `0x2a` requests and zero
  `0x2b` responses, but because that capture likely did not open the Director,
  that zero only covers login/select bootstrap. Older launch captures still show
  `0x2a/0x2b` near destination/activity selection.
- The post-generated-token-`0x0068` p4 `0xeb4b8439` row is not unlock-correlated:
  the locked `20260616-161919` initial flow and clean unlocked June 25 flow both
  have a 276-byte row, while the June 16 unlocked launch flow has a 20-byte row.
- HTTPS/SignOn carries no obvious destination state. The fresh capture only has
  SignOn posts, and scans for the relevant quest/runtime ids and Director-book
  ids were negative.
- Account settings p0/p2 rows are byte-identical across locked and unlocked
  captures. The `0x30d274d2` p0 character row has a strict split
  (`root.3.4` decodes as `0x1c9dc5780000002a` locked vs
  `0x1c9dc5780000006a` unlocked), and generated token `0x00ce` roster has a
  strict split too. Treat these as secondary summary/last-location or roster
  projections for now; prior live tests already showed scalar/summary-only
  projection is not enough.

Current model after this addendum: destination availability is most likely
derived client-side from the coherent selected-character progression snapshot
loaded during character selection. The practical server fix should project the
matching Moon-unlocked runtime rows, high-slot selected refs, and companion
summary bodies together. A standalone Director `0x2b` fixture, post-`0x0068`
row, or single summary scalar is not sufficient. Still-open question: whether a
clean retail open-no-launch Director visit performs a lazy fetch that was absent
from the June 25 login-only capture.

## 2026-06-26 addendum: old Tower launch timing vs lazy-fetch hypothesis

Rechecked pre-June-16 locked Tower launch captures by anchoring on:

- selected-character request `0x0a/0x01f8`;
- the first large post-`0x01f8` selected-character `0x7b` init burst;
- the nearest preceding generated `0x0068` request before the first
  `0x2a subtype=4`;
- first `0x2a subtype=4`, first post-subtype-4 `0x10`, and activity connection
  `0x1e`.

Comparable old locked Tower launches do not show the expected lazy pattern of
"open Director -> 2-3 seconds -> standalone destination-options req/resp ->
6-7 seconds -> launch packet burst". Instead, after post-select `0x0068`, the
wire is immediate status/state (`0x12/0x13`, `0x21`, small `0x7b`, generated
`0x0b`) plus keepalives, then the first `0x2a subtype=4` starts the launch
cluster directly.

| capture | selected init | nearest prior `0x0068` | first `0x2a subtype=4` | `0x0068 -> subtype4` | `subtype4 -> 0x10` | first-second `0x2a` subtypes |
| --- | --- | --- | --- | ---: | ---: | --- |
| `20260601-192730` | `19:29:12.430` | `19:29:17.775` | `19:29:27.884` | `10.109s` | `7.442s` | `4,2,1` |
| `20260601-195044` | `19:51:59.389` | `19:52:04.739` | `19:52:15.147` | `10.408s` | `4.372s` | `4,2,1` |
| `20260604-192149` | `19:23:31.542` | `19:23:37.121` | `19:23:46.262` | `9.141s` | `15.549s` | `4,2,1` |
| `20260604-192525` | `19:26:43.819` | `19:26:48.550` | `19:26:58.209` | `9.658s` | `4.939s` | `4,2,1` |
| `20260608-231100` | `23:12:16.285` | `23:12:20.883` | `23:12:32.076` | `11.193s` | `15.549s` | `4,2,1` |
| `20260608-231354` | `23:15:09.828` | `23:15:14.344` | `23:15:23.401` | `9.057s` | `15.550s` | `4,2,1` |
| `20260608-231701` | `23:18:21.024` | `23:18:25.573` | `23:18:37.900` | `12.328s` | `15.549s` | `4,2,1` |
| `20260609-154432` | `15:45:46.766` | `15:45:51.980` | `15:46:03.189` | `11.209s` | `5.439s` | `4,2,1` |

The first-second packet values are stable across the locked Tower launches:

- `0x2a subtype=4` request selection body has
  `f1=0xfbf5a0f90d`, `f2=0xc8cb80f605`,
  `selection_sha=be05547c`.
- Matching `0x2b subtype=4` response has `state_sha=d3e69c9f` and the locked
  Director header beginning with `0x94fae7d50f`.
- `0x2a subtype=2` follows at about `+0.200s`.
- `0x2a subtype=1` follows at about `+0.434s`.
- In the no-peer June 4/8 branch, additional subtype-1 polls follow at
  `+5.539s` and `+10.644s`, then `0x10` at `+15.55s`.
- In peerful/alternate branches, subtype-3 and `0x10` can occur around
  `+4-5s`, but still inside the same launch-start cluster.

Outliers:

- `20260528-235641` / `20260528-235922` are create/relaunch-shaped and go from
  `0x0068` to subtype-4 in about `0.1s`, then `0x10` within `0.5-1.3s`; not a
  normal orbit-to-Tower manual launch comparator.
- `20260529-001245` has long user idle (`latest 0x0068 -> subtype4` about
  `55s`), but the traffic between them is keepalive/poll material, not a
  standalone `0x2a/0x2b` destination-options fetch.
- `20260601-195044` full vs `decrypted_bap_solo_tower_branch.jsonl` contains
  multiple attempts/branch extraction. Both actual launch attempts still enter
  the same `4,2,1` burst.

Static timing conclusion: old locked Tower launch captures strongly argue
against a visible lazy "destination options" fetch that occurs on Director open
and is separated from launch by several seconds. The first Director/activity
packet seen in the normal old Tower flows is already the beginning of the
launch-start sequence. This does not fully eliminate a lazy open-time fetch
without a clean open-no-launch hardware capture, but it narrows the live
question: if such a fetch exists, it is not the stable old Tower
`0x2a subtype=4` / `0x2b subtype=4` packet family currently used by launch.

## 2026-06-26 addendum: pre-0x2a state deltas, locked vs Moon-unlocked launch

Re-examined all server state before the first launch `0x2a subtype=4`, comparing
old Earth+Tower-locked launches
`20260601-195044`, `20260604-192149`, `20260608-231100`,
`20260608-231354`, and `20260608-231701` against the Moon-unlocked launch
`20260616-172247`.

High-level result: no separate pre-`0x2a` "destination options" row appears.
The unexplained deltas are state mirrors around the selected-character bootstrap,
not a new packet family. Ranked candidates:

1. **Primary state: selected-character init `0x7b` p4.**
   - Locked launches: 22 children, 20 runtime `0x0eb6ac38` rows.
   - Moon-unlocked launch: 47 children, 45 runtime rows.
   - The selected `0xeb4b8439` body has 450 bytes that are stable across the
     locked launch group and different in the Moon-unlocked launch. These
     stable split bytes are not confined to the quest tail:
     - 108 bytes in early/additional equipment/progression reference ranges
       (`~0x01f0..0x0620`).
     - 79 bytes in mid equipment/activity reference ranges
       (`~0x0860..0x0980`).
     - 73 bytes in the known high-slot quest cluster
       (`~0x18b0..0x1970`).
   - Selected refs confirm this is a coherent larger progression snapshot, not
     only `0x975b/0x9773 -> 0x98ba/...`. Moon adds/replaces the expected
     runtime refs for kinds including `0x80cf`, `0x80d0`, `0x80e2`,
     `0x80e5`, `0x80e8`, `0x8145`, `0x8149`, `0x8164`, `0x87e2`,
     `0x87e7`, `0x87ea`, `0x87ee`, `0x87f0`, `0x87f1`, `0x8dbe`,
     `0x8dc9`, `0x954f`, and the seven quest/progression rows
     `0x98ba`, `0x9775`, `0x98c1`, `0x97c2`, `0x972c`, `0x98f3`,
     `0x9887`.

2. **Best unexplained stable companion row: p0 `0x30d274d2`.**
   - Every checked locked launch sends the same 1954-byte p0 character row
     before first `0x2a`: `sha=46a8b3ba`.
   - The Moon-unlocked launch sends `sha=5705c9ab`.
   - Current schema decode only reaches the prefix, but the decoded difference
     is clean:
     - locked `root.3.4 = 0x1c9dc5780000002a`;
     - Moon `root.3.4 = 0x1c9dc5780000006a`.
   - The rest of the decoded prefix matches. This remains the cleanest
     unexplained scalar/summary delta before launch, but prior live tests showed
     scalar/summary-only projection is insufficient, so treat it as a companion
     mirror of the coherent progression state rather than the root unlock flag.

3. **p2 `0xe274e8af` compact character/activity row.**
   - The 39-byte p2 row differs in Moon (`sha=018e01f2`), but locked launches
     vary among themselves, so it is not as clean as p0 `0x30d274d2`.
   - Decode example, `20260608-231701` vs `20260616-172247`:
     - locked `root.3.0 decoded=2`, `root.3.1 decoded=8`;
     - Moon `root.3.0 decoded=6`, `root.3.1 decoded=23`;
     - nested `root.4.0.*` also changes.
   - This looks like compact selected-character/activity/session state. Keep it
     in any coherent projection, but do not treat it as a standalone unlock
     candidate yet.

4. **Small post-init p4 `0xeb4b8439` deltas.**
   - The first 138-byte p4 row after a `0x02be` poll is byte-identical between
     the locked June 8 branch and Moon (`sha=967eef75`), so that one is ruled
     out.
   - Later p4 rows vary by branch and timing (`len=87`, `len=143`, etc.).
   - The post-`0x0068` 20-byte p4 row differs. Decode example:
     - locked `root.0.9.2 decoded=2950`, `root.0.9.3 decoded=4`,
       `root.0.9.4=0x6a27b031`;
     - Moon `root.0.9.2 decoded=6979`, `root.0.9.3 decoded=5`,
       `root.0.9.4=0x6a31e927`.
   - Because locked captures vary here and the row tracks current orbit/session
     cadence, this is likely a summary/progress mirror, not the root flag.

5. **Pre-select roster `0x00ce` and account-full `b5df2907`.**
   - `0x00ce` roster response differs in Moon (`sha=bc711527`), but locked
     launches also all have different shas. Strict locked-stable/Moon-different
     bytes: 209 bytes / 82 spans.
   - The strict roster split includes the same item/runtime key substitutions
     seen in selected init, e.g. old `0x60000019d42416a4` vs Moon
     `0x60000019d5aac2d8`, and the tail changes from
     `...03000000f1833d00` to `...0300000213833d00`.
   - Account-full `b5df2907` also varies across locked launches; strict
     locked-stable/Moon-different bytes: 89 bytes / 66 spans. These look like
     account/progression counters and roster/card projections rather than a
     clean destination-unlock field.

6. **Client request deltas before `0x2a`.**
   - `0x00cd`, `0x17`, `0xc`, `0x12`, keepalives, and status responses are
     structurally identical or session-only.
   - Client `0x02be` request bodies differ: locked June 8 starts with
     `02be e7e566839000...`, while Moon starts with
     `02be e7e563d253f44b0b880...`. This is client-derived state, useful as a
     symptom, but not server-sent unlock state.

Working interpretation after this pass: if v2 projects only the large Moon
selected init but still uses locked companion summaries, the client may have
enough state for orbit/backdrop but not enough for Director availability. The
next practical A/B should project the Moon set coherently before login:
`0x00ce` roster/card, account-full if feasible, selected init p4, p0
`0x30d274d2`, p2 `0xe274e8af`, and post-`0x0068` p4 summary. Then remove pieces
one at a time. If forced to choose one missing companion first, test p0
`0x30d274d2` because it is the only stable locked-vs-Moon post-init server row.

## 2026-06-26 addendum: live bisection identifies the Moon unlock row/ref

The user manually confirmed that the broad full Moon selected-inventory
projection makes the Moon selectable in the Director, despite the local screen
layout looking different from the automation references. I added coherent
selected-reference slot-copy projection modes so the selected-character body
can copy only specific reference-array entries from the Moon fixture instead of
replacing the whole `0xeb4b8439` body.

Static in-session ordering in `20260616-161919` then narrowed the candidate:
`0x8dbe` appears in the live-proven quest progression bundle at frame `1280`,
well before Moon is unlocked, so it cannot be the Moon unlock by itself. The
first very narrow Moon-mission candidate is frame/context `607`, which adds
selected-reference slot `280`:

- selected ref slot `280`, kind `0x98c1`, key
  `0x60000019d5b18597`, meta `(1,90,0)`;
- matching `0x0eb6ac38` runtime row, kind `0x98c1`,
  tail selector `0x1ba3`;
- label from prior item/quest mapping: `The Dark Beyond`, the first Moon
  mission.

Live RPCS3 bisection used the 1.24 Taken King signed-manifest EBOOT:

```text
/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf
```

The macOS screen-recording prompt for `tmux` remained over the window, so I did
not click it; PINE pad input still worked, and screenshots were sufficient for
manual visual checks.

Positive run: `.d1/runlogs/destination-bisect-20260626-98c1/`

- Server mode: `POST /debug/last_destination` with
  `{"destination":"moon","projection_mode":"moon_selected_98c1"}`.
- The post-select selected init was `0x7b` context `2`, seq `0x37`, payload len
  `24076`.
- `tools/summarize_runtime_rows.py` found exactly the candidate runtime row
  among the tested Moon unlock/progression kinds:
  `kind=0x98c1`, key `0x60000019d5b18597`, child `22`, len `155`.
- `tools/summarize_selected_refs.py --context 2 --raw-scan-runtime-keys --kind
  0x98c1` found one selected-reference hit:
  `bit=0xc775..0xc818`, kind `0x98c1`, key `0x60000019d5b18597`,
  `kind_present=1`, `key_present=1`, meta `1,90,0`.
- Director result: the Solar System showed an active purple Moon node; moving
  the cursor onto it showed the tooltip `OCEAN OF STORMS, MOON` with `Select`.
  Screenshot artifact:
  `.d1/runlogs/destination-bisect-20260626-98c1/director-cursor-near-moon.png`.

Negative control: `.d1/runlogs/destination-bisect-20260626-destrows/`

- Server mode: `POST /debug/last_destination` with
  `{"destination":"moon","projection_mode":"moon_selected_destrows"}`.
- The post-select selected init was `0x7b` context `2`, seq `0x37`, payload len
  `25273`.
- Runtime rows and selected refs included the support/destination-looking
  cluster `0x87e2`, `0x87e7`, `0x87ea`, `0x87ee` (two rows), `0x87f0`,
  `0x87f1`, `0x8dbe`, and `0x8dc9`.
- `tools/summarize_selected_refs.py --context 2 --raw-scan-runtime-keys --kind
  0x98c1` found `raw_hits=0`.
- Director result: the Moon label remained on the Solar System map but the
  active purple Moon destination node was absent/locked. Screenshot artifact:
  `.d1/runlogs/destination-bisect-20260626-destrows/director-map-after-click.png`.

Conclusion: the specific Director Moon-unlock control is the coherent selected-
character quest/progression pair for `0x98c1` / `The Dark Beyond`: the
`0x0eb6ac38` runtime row keyed by `0x60000019d5b18597` plus the matching
selected-character `0xeb4b8439` reference entry at slot `280`. The earlier
`0x87e*`, `0x8dbe`, and `0x8dc9` support/destination-looking rows are not
sufficient. The narrow `0x98c1` projection unlocks the Moon node even though it
does not repaint orbit to the Moon backdrop; keep those two effects separate in
debug endpoint reporting.

## 2026-06-26 addendum: `A Stranger's Call` unlocks Venus

Question tested: if v2 adds `A Stranger's Call` to the selected-character quest
state, does the client unlock Venus?

Manifest/API lookup corrected the quest identity:

- Official D1 manifest `DestinyInventoryItemDefinition` name
  `A Stranger's Call` has public hash `0x077b61aa` (`125526442`).
- The active runtime kind table maps that public hash to raw/compact BAP kind
  `0x98dc` and row tag `0x80a62fc4`.
- The package support-row analysis places `0x98dc` in the same support family
  as the observed Venus-adjacent `0x98f3` row; both use tail candidate
  `0x1d8b`.
- I added this to `v2/internal/bap/quest_update.go` as known quest
  `RawBAPKind=0x98dc`, `PublicHash=0x077b61aa`, `Name="A Stranger's Call"`,
  `TailSelector=0x1d8b`, `SelectedSlot=280`.

Live run directory:

```text
.d1/runlogs/venus-stranger-call-20260626-094722/
```

Setup:

- v2 server used a fresh SQLite DB, seed `tower-solo-gold`, and persisted the
  quest before login through `POST /debug/quests` with character
  `titan-light8`, quest `A Stranger's Call`, selected slot `280`,
  selected reference count `91`, metadata `(1,90,0)`, and `dispatch=false`.
- The server created quest runtime key `0x60000019d457b198` and projected it in
  the large selected-character init `0x7b` response. The run trace contains
  that key in `.d1/runlogs/venus-stranger-call-20260626-094722/traces/decrypted_bap.jsonl`.
- RPCS3 was launched with the 1.24 Taken King signed-manifest EBOOT:
  `/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf`.
- Local RPCS3 input initially ignored PINE pad state because
  `Pad handler mode` was `Single-threaded`; changing the local RPCS3 config to
  `Multi-threaded` kept the custom D1 remote-pad overlay active. The macOS
  screen-recording prompt for `tmux` stayed over the window; I did not click it.

Evidence:

- After selecting the Titan, the server saw the selected-character request
  `id=0x0a`, context `111`, payload `01f8200000000ef35ec800`, followed by the
  selected-character init/resource responses.
- On arriving in orbit, the client immediately displayed a Venus card; the
  visible title behind the macOS prompt was `VENUS, ISHTAR SINK`.
  Screenshot:
  `.d1/runlogs/venus-stranger-call-20260626-094722/screen-014-orbit-check.png`.
- After dismissing the card and opening `SET DESTINATION`, the Solar System
  Director showed an active Venus destination node/marker. Screenshot:
  `.d1/runlogs/venus-stranger-call-20260626-094722/screen-018-after-setdest-select.png`.
- Opening the Director did not produce a separate `0x2a/0x2b` destination
  options exchange in the v2 trace; the observed post-open traffic was normal
  selected input/status cadence. This matches the current model that the client
  computes available destinations from selected-character quest/progression
  rows already received during init.
- Focused tests passed after adding the known quest mapping:
  `go test ./v2/internal/bap ./v2/internal/debugapi`.

Conclusion: yes. A coherent selected-character quest/progression projection for
`0x98dc` / `A Stranger's Call`, with matching runtime row and selected slot
`280`, unlocks Venus in the Director. This is the Venus analogue of the
`0x98c1` / `The Dark Beyond` Moon unlock.

## 2026-06-26 addendum: hardware Director-open post-Dark-Beyond capture

The user clarified that the clean post-Moon-mission hardware capture
`captures/ps3/traffic/20260626-112811` did open the Director. I decrypted it
locally with `tools/ps3_decrypt_capture.py`; the scratch output is under
`.d1/runlogs/ps3-decrypt-20260626-112811/`, but the durable source is the
capture directory.

Frame summary:

- 61 decrypted BAP frames.
- No client `0x2a` requests and no server `0x2b` responses.
- The selected-character init is server `0x7b`, frame/order `152`, context `2`,
  sequence `0xa5`, parent p4 key `0x4000000007bad13f`, 42 children, payload
  len `27329`.
- The selected body `0xeb4b8439` is len `20416`, sha prefix `91f9cb85`, with
  40 matching `0x0eb6ac38` runtime rows.
- The only late post-open-looking packet is client `0xab`, context `26`, len
  `536`, and its payload contains repeated `NO CONNECTION` status strings. That
  looks like client connectivity/report telemetry, not a server options
  response and not destination availability state.

This is the clean hardware correction to the earlier `0x2a/0x2b` uncertainty:
opening the Director and seeing a Moon node does not require a lazy
`0x2a/0x2b` destination-options exchange. The `0x2a subtype=4` /
`0x2b subtype=4` family remains launch/activity-selection bootstrap state, not
the source of map availability.

Selected-character diff against the older locked and Moon-unlocked captures:

| Capture | Runtime rows | Selected body |
| --- | ---: | --- |
| `20260608-231701` locked Earth/Tower | 20 | `len=19849 sha=63c23a97` |
| `20260616-172247` first Moon unlock snapshot | 45 | `len=20416 sha=0839fcb1` |
| `20260626-112811` post-`The Dark Beyond` | 40 | `len=20416 sha=91f9cb85` |

The post-Dark-Beyond capture keeps the same broad Moon progression/support
cluster seen in `20260616-172247`: `0x87e2`, `0x87e7`, `0x87ea`, `0x87ee`,
`0x87f0`, `0x87f1`, `0x8dbe`, `0x8dc9`, and the high story/progression family
`0x972c`, `0x9775`, `0x97c2`, `0x9887`, `0x98ba`, `0x98f3`. The important
step-forward delta is at the same high selected-ref bit that the live bisection
identified for the Moon unlock:

| State | Kind | Runtime key | Selected ref | Manifest label |
| --- | --- | --- | --- | --- |
| First Moon unlock | `0x98c1` | `0x60000019d5b18597` | bit `0xc775`, meta `(1,90,0)` | `The Dark Beyond` |
| Post-Dark-Beyond | `0x98c3` | `0x60000019d60feaba` | bit `0xc775`, meta `(1,133,0)` | `The World's Grave` |

Kind-table and manifest lookups resolve `0x98c3` to public hash
`0x986ee4a1`, `The World's Grave`; the prior `0x98c1` row resolves to public
hash `0x986ee4a3`, `The Dark Beyond`. The scalar selected-character field
`root.0.6.2` also changes (`0x70e` in `172247`, `0x90e` here), but prior
triangulation already showed that field tracks last-location/backdrop/session
state rather than destination availability.

Current interpretation: the client computes available Director destinations
from resident selected-character quest/progression state. `0x98c1` is
sufficient to unlock the Moon node; after completing it, the character advances
the same slot to `0x98c3`, which likely explains why the Director now shows the
normal next Moon landing/mission state instead of only the first quest node.

## 2026-06-26 addendum: World's Grave v2 projection trial

I added `The World's Grave` to the known active quest table:

- raw kind `0x98c3`
- public hash `0x986ee4a1`
- runtime key in the post-Dark-Beyond capture `0x60000019d60feaba`
- selected-reference slot `280`
- metadata `(1,133,0)`
- tail selector `0x1bb3`

I first tried a narrow synthetic projection on top of the Tower baseline:
Moon support/destination rows plus the old `0x98c1` selected reference rewritten
in place to `0x98c3`. Server run:
`.d1/runlogs/worldsgrave-20260626-live2/`. The selected-character init did reach
the client (`0x7b` payload len `25444`), but the Director stayed in the
Earth/Tower-only state. Screenshots:

- `.d1/runlogs/worldsgrave-20260626-live2/director-map-after-cross.png`
- `.d1/runlogs/worldsgrave-20260626-live2/after-moon-fine.png`

Conclusion for that narrow state: replacing the proven `0x98c1` unlock row with
a hand-built `0x98c3` row is not sufficient to expose the Moon destination.
This is a useful negative control and should not be called the normal
`worlds_grave` projection.

I then moved the decrypted post-Dark-Beyond hardware BAP output into a durable
tracked location:

- `captures/ps3/traffic/20260626-112811/decrypted/decrypted_bap.jsonl`

and added a full fixture-backed projection mode:

- `moon_worldsgrave_inventory`
- aliases: `worlds_grave`, `world's_grave`, `post_dark_beyond`
- fixture: `moon-worldsgrave-selected-character-inventory`
- source frame: `20260626-112811`, frame/order `152`, context `2`, payload len
  `27329`

The old synthetic probe remains available under explicit names like
`moon_selected_destrows_98c3` / `destrows_98c3`.

The first full-fixture live RPCS3 run was invalid. RPCS3 reached character
select and kept rendering, but stopped accepting effective cursor/stick/Cross
input from both the YAML remote-pad flow and the `.d1script` keyboard mapping.
The cursor helper trace at
`.d1/runlogs/worldsgrave-20260626-fullfixture/charselect-cursor-click.jsonl`
shows repeated stick commands with the detected cursor unmoved around
`(641,390)`; the user then quit the frozen emulator. No selected-character
request was sent in that full-fixture run, so it is not evidence for or against
the full `0x98c3` post-Dark-Beyond state.

A retry with the same v2 state did reach selected-character init after manual
character selection. Setup:

- run dir: `.d1/runlogs/worldsgrave-20260626-fullfixture-retry2/`
- debug state:
  `{"character_id":"titan-light8","destination":"moon","projection_mode":"moon_worldsgrave_inventory"}`
- DB progression only:
  `last_destination=moon`, `orbit_background=moon`,
  `destination_projection_mode=moon_worldsgrave_inventory`
- selected-character init observed by server:
  `0x007b context=2 payload_len=27500`

The client opened the Moon as a destination, and the Moon detail map showed both
the general patrol landing zone and a quest/mission landing zone. Durable
screenshot:

- `captures/rpcs3/destinations/20260626-worldsgrave/moon-lz-confirmed.png`

Important isolation caveat: this positive used the full post-Dark-Beyond
selected-character inventory fixture, not a minimal persisted quest-only DB
mutation. The earlier narrow synthetic projection that only rewrote the proven
`0x98c1` selected reference to a hand-built `0x98c3` row remained negative.
Therefore the confirmed statement is: the full captured World's Grave
selected-character state unlocks Moon with both the patrol and quest LZs
visible. It is not yet proven that the `0x98c3` quest row alone is sufficient.

Focused verification after the code changes:

```text
go test ./v2/internal/bap ./v2/internal/debugapi
```

passed.

## 2026-06-26 addendum: World's Grave selected-inventory bisection

I added temporary v2 projection modes to bisect the post-Dark-Beyond
selected-character inventory fixture against the older Moon-unlocked fixture.
The useful modes replace only groups of selected-character `0xeb4b8439` slots
and matching `0x0eb6ac38` runtime rows.

Live RPCS3 results:

- `moon_worldsgrave_dest_quest`: negative. The Moon stayed entirely greyed out.
- `moon_worldsgrave_with_stale_other`: positive. Keeping the old unrelated rows
  did not poison the unlock; Moon opened with LZs.
- `moon_worldsgrave_revert_other`: corrupt. Tower was not accessible; Moon was
  visible/openable, but the Moon detail map had no LZ/activity icons.
- `moon_worldsgrave_revert_other_add_95xx`: corrupt like above. The pair
  `0x954e`/`0x9558` is not sufficient.
- `moon_worldsgrave_revert_other_add_81xx`: positive. The pair
  `0x8150`/`0x8158` restored the full Director: Tower back, Moon available, and
  Moon LZ/activity icons visible.
- `moon_worldsgrave_revert_other_add_8150`: partial/corrupt. Moon detail opened
  but no LZ/activity icons appeared, including after a delayed screenshot.
- `moon_worldsgrave_revert_other_add_8158`: partial/corrupt in the same way.
  Moon detail opened, but no LZ/activity icons appeared.

Durable screenshots copied from the run:

- `captures/rpcs3/destinations/20260626-worldsgrave-bisect/add-81xx-full-director.png`
- `captures/rpcs3/destinations/20260626-worldsgrave-bisect/add-8150-blank-moon-map.png`
- `captures/rpcs3/destinations/20260626-worldsgrave-bisect/add-8158-blank-moon-map.png`
- `captures/rpcs3/destinations/20260626-worldsgrave-bisect/add-95xx-corrupt-director.png`
- `captures/rpcs3/destinations/20260626-worldsgrave-bisect/with-stale-other-moon-lzs.png`

The key pair in the post-Dark-Beyond fixture:

| selected slot | runtime key | `0x0eb6ac38.root.3` | selected meta |
| --- | --- | --- | --- |
| `46` | `0x60000019d616da15` | `0x8158` | `(1,1,0)` |
| `67` | `0x60000019d616e836` | `0x8150` | `(1,3,0)` |

`tools/item_kind_catalog.py --lookup-compact-kind` does not resolve either
`0x8150` or `0x8158` to a public hash or investment row. Both report
`resolver_status=observed_capture_kind_only` with legacy candidate globals tags
`0x80aa8150` / `0x80aa8158`. Treat these as opaque selected-character runtime
state rows for now, not public-hash inventory definitions.

Schema decode with handle `0x80801732` shows the `81xx` rows share a distinct
state shape: `root.2.0 decoded=6`, `root.2.1 decoded=6`, and
`root.4.0.3 decoded=7`. The negative `95xx` pair instead has
`root.2.0 decoded=0`, `root.2.1 decoded=40`, and `root.4.0.3 decoded=8`.

Current conclusion: the minimal live-proven Moon LZ/Director unlock delta within
the full World's Grave selected-character fixture is the coherent two-row pair
`0x8158` at selected slot `46` plus `0x8150` at selected slot `67`, along with
the existing destination/quest rows in the `revert_other` baseline. Neither
member of the pair is sufficient by itself.

## 2026-06-26 addendum: Regicide quest-only destination negative

Question tested: if adding a mid-campaign Taken King quest is enough to drive
Director availability, does `Regicide` unlock a broader set of destinations?

Lookup results:

- Bungie manifest `DestinyInventoryItemDefinition`: `Regicide` public hash
  `0x3b110443` (`990970947`), questline item hash `4195482834`.
- Active merged kind table `0x80a5f241`: public hash `0x3b110443` resolves to
  raw/wire kind `0x980e`, decoded index `0x180e`, third word `0x80a62ef6`.
- No extracted `0x80aa980e` support row was present locally, so the debug seed
  used no derived tail selector.

Live setup:

- run dir: `.d1/runlogs/regicide-director-20260626/`
- server seed: `tower-solo-gold`
- debug mutation before login:
  `POST /debug/quests` with `character_id=titan-light8`, `action=add`,
  `name=Regicide`, `public_hash=0x3b110443`, `raw_bap_kind=0x980e`,
  `selected_slot=280`, `meta2=0`, `dispatch=false`
- persisted runtime key: `0x60000019d457b198`
- selected-reference metadata: `(1,0,0)` at selected slot `280`
- RPCS3 boot: patched Taken King 1.24 ELF
  `EBOOT.1.24.signon8443.signedmanifest.elf`

User-observed result after manually driving the UI:

- The quest showed up correctly in the client, so the active kind/public-hash
  identity was sufficient for quest presentation.
- No additional destination availability appeared in the Director.

Interpretation: active quest presence by itself is not a universal Director
unlock signal. This negative fits the World's Grave bisection: later map/LZ
availability also depends on other selected-character progression rows, notably
the opaque `0x8158`/`0x8150` pair in the post-Dark-Beyond fixture. Treat
`Regicide` quest-only seeding as a quest-list/presentation proof, not as a
destination-unlock proof.
