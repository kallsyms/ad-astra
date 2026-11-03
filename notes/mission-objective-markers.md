# Native Restoration and Warmind objective markers

These are **stored marker vectors**, not observed player poses or validated
landing positions. A typed target reference accompanies every entry and may
resolve independently; neither a waypoint nor its vector proves safe terrain,
an interaction volume, or an enemy location.

## Typed target registration

In the qualified Restoration opening/NavMode context, waypoint 0 retains Kind 9,
source, map 7 and vector while Target `1200a031:44:42` → explicit native-null →
captured target renders the white diamond present → absent → present.
Native 0057a7d8 calls 00155f60 on entry+0x20: its syntactic predicate requires signed
family and index different from −1, and registration separately requires nonzero
Kind. Registry is not checked by that predicate. A false predicate removes the
exact registered entry through 0057a70c.

This is a scoped compound Target witness, not an independent registry/family/index
or coordinate-precedence result. Original 2481-bit A/B/A2 records 398/619/630 differ
only inside Target; A and restored A are byte-identical. See the
[target receipt](../progress_logs/2026-10-26-visual-semantics/presentation/P01-target001-result.json)
and its root 174 independent review.

## Waypoint glyph selection

With the same valid opening F44 target, Kind 9 → 3 → captured 9 changes the
marker from a nested outlined diamond to a filled center diamond and back.
Original records 510/929/941 differ only in the five-bit Kind value, with exact
authority and UI-record restoration. Owner, camera, map, source and target hold;
Ghost particles and scene animation remain ordinary covariates. This adds a
nonzero glyph contrast to the earlier scoped Kind 0/9 visibility witness. It
does not establish a universal area or route meaning for Kind 3, or meanings
for other codes. See the
[root 197 result](../progress_logs/2026-10-26-visual-semantics/presentation/P01-kind009-result.json)
and its independent review.

## Map and vector eligibility

The qualified opening's effective authored mode is 0. A guarded native read joins
its registered waypoint to the selected singleton and the exact marker UI array
returned by 0039318c and consumed through 00810dc8. Changing only MapBubble
7 → 13 → captured 7 changes the candidate/selected destination and current-map
equality 1 → 0 → 1, while all six sampled UI records remain byte-identical. The
three original NavMode frames retain the white diamond in the same place. This
mode-0 result remains visually inconclusive; it does not establish that map
metadata is irrelevant in other authored modes. See the
[root 178 result](../progress_logs/2026-10-26-visual-semantics/presentation/P01-map004-result.json).

The Moon Warsat objective `25211add:32:0` has a different authored mode, 3,
confirmed in the loaded `80d5e2b8` definition. With effective Source null and
current map 1, MapBubble 2 → 1 → captured 2 renders the center white shield
marker present → absent → present. The exact owned candidate/selected/UI path
changes 1 → 0 → 1. Full 3160-bit records differ only in MapBubble; separate
cleanup restores the captured original map 1. This qualifies current-map
suppression for this mode-3 marker, while the mode-0 result above remains
inconclusive. Ghost, timer digits, camera sway and the joining banner animate
normally. See the
[root 180 result](../progress_logs/2026-10-26-visual-semantics/presentation/P01-map-mode3-006-result.json).

Native candidate creation first asks Target for entities or a transform; stored
Position is a fallback when those paths fail. A resolving target therefore does
not independently qualify Position. During F32 application, 003a6ca8 also copies
the parent reference into each effective child Source, while the authored text
row supplies the mode byte. Those derived values are not independent child
controls on this path; no receipt or client-report meaning is inferred. Exact
source windows and limits are in the
[source review](../progress_logs/2026-10-26-visual-semantics/presentation/P01-waypoint-ui-source002.json).

A separate Moon fallback fixture qualifies **Position.X**. After disclosed
Map2/F4 lifecycle preparation, the initialized target has no entity or transform.
Changing only X from −297.29290771484375 to −293.29290771484375 and back moves
the shield marker center → left → center. Native candidate XYZ matches the
source; selected/UI XY follows X, while selected/UI Z stays observed +0 instead
of source Z−0.5. That Z relationship remains unverified. Full 3160-bit records
374/380/382 differ only in X, and restored A is byte-identical. Body pose and
commanded angles hold; actual camera forward/up animate by about1.02° A-to-B,
with ordinary Ghost, banner, outline and countdown changes. The separate
original Map1/F4 g+2 cleanup is retained. This establishes this X fallback effect,
not Y/Z semantics, general units or safe terrain. See the
[root209 result](../progress_logs/2026-10-26-visual-semantics/presentation/P01-position017r3-result.json)
and its independent review.

An authored Restoration family-61 alias offers a possible Position fallback,
since the transform dispatcher has no family-61 branch. It still needs a loaded,
initialized alias with an empty entity list. In the scoped Current-56 test, the
correct registry's initialized placement span contained 26 entries, excluding
authored alias 46. The reader refused before Target preparation or a Position
change. This is a separate fixture prerequisite failure; that trial did not run Position;
see [the qualification](../progress_logs/2026-10-26-visual-semantics/presentation/P01-position008-result.json).

## Objective countdown presentation

F32/schema80802a1b contains two independent timer controls: the80800ab3 core at
native+10 and the Boolean at+2c, now identified as the `ShowTimer` presentation
request. A running core alone does not request HUD digits. Native sensor
authority begins at runtime+110, so these fields are+120/+13c there.

Read-only1.24 native analysis establishes:

- 003a6e38 updates qualified waypoint timer outputs only with nonzero Phase,
  ShowTimer and an owning scene.
- 003a72a4/003a7bf0 emits objective HUD remaining=-1 when ShowTimer is false or
  no scene is available. Otherwise it samples the core through00c15654/
  00c15198, converts scene ticks to milliseconds and clamps negative values to0.
- Running=false preserves sampled remaining and can still present a paused
  timer. Expiry does not itself hide the request; the server must retire or
  change the objective when policy requires it.
- 003a7dac excludes Phase0. Source config+4c values1/3/5 share the third HUD
  slot; other values share the first two. Values1/5 also have a separate runtime
  eligibility gate at+404. Their broader source-category meanings remain unnamed.
- 007659c8 copies HUD+110 into objective-provider+e0;00814edc copies that value
  into objective-widget+180. 00815bf4 sets a timer-present bit4000 exactly when
  the value is not-1. The exact digit formatter/rounding remains unqualified.

The controlled F32 zero-rate trial confirms that the bounds clamp accumulated
elapsed ticks before subtracting their difference from stored `ElapsedTicks`.
With `ElapsedTicks=500` and `RemainingTicks=1200`, the display is 2:00 within the
bounds, 2:40 with `MaxElapsedTicks=100`, and 1:10 with `MinElapsedTicks=1000`.
Under a fixed maximum of 100, elapsed ticks 500 → 0 → 500 render 2:40 → 2:00 → 2:40.
The fixture uses 100 ms ticks and keeps `Running=true`; other timer consumers and
mission duration policies remain separate. Exact one-field records, restorations
and frame hashes are in the
[native receipt](../progress_logs/2026-10-26-visual-semantics/presentation/P02-clamp010-result.json).

Authority+04 supplies a reference copied into every waypoint Source by
003a6c28; +0c selects a20-byte authored objective text record through003a67ac.
Neither is a countdown gate. Their complete semantics remain unnamed.

Authority+2c0 (`PlayerMask`, legacy JSON `Unknown2C0`) is a signed32-bit wire
mask whose bits select reserved membership GROUPs. Native player construction
and identity refresh set player+04 from001dac78: it matches the first8 identity
bytes (`HardwareID`) against reserved membership slots, using counter1 at+502c.
The native search scans GROUP0..18 despite the schema's20-slot capacity. F12
sensor ordinals, native player-pool indices and GROUP indices are distinct.

On each category1/5 authority application,003a68c0 clears runtime+400/+404,
projects selected GROUPs through native player+04 into the16-slot player-pool
mask, then tests the current player's+4c through a PPC shift to establish+404.
Only the low6 shift bits are consumed; the raw+4c field is not a qualified F12
ordinal. A false result suppresses the sampled timer to-1 for HUD phases1/3;
other phases clear the HUD record. ShowTimer and the clock can therefore be
valid while these source categories still hide the digits. The Moon Archer's
Line Warsat source80d5e2b8/80802993 has category1.

The server's local selection helper requires the current admitted identity and
both connected/reserved membership bits. Duplicate reserved HardwareIDs, absent
or replaced ownership and GROUP19 select zero. This is stricter than native's
first-match search and does not claim recovered retail participation policy.
Patrol Warsat deploy/defend publishes the current publication owner's mask,
including before Ghost interaction; scheduled/terminal states clear it. Changes
to selection publish independently of progress, and failed writes retain their
original selection until the frozen output succeeds. These updates require a
currently owned, committed scene; loss of that authority refuses publication.
Clock deadlines and event reward eligibility are independent of this decision.

These findings are separate from F17 lifetime/activity clocks, the object timer
argument808027e9's separate+20 accessor, native actor-effect timers such as
Liturgy, and the world-controller `countdown-timer` member. A visible countdown
in one family does not establish presentation requirements in another.

Exact bytes, source ELF hash, TLS-only patch provenance, normalized Ghidra
decompilation and its decode limits are in
`captures/ps3/analysis/20261015-hud-countdown/`, including the reserved-GROUP
join in `category-eligibility-evidence.json`; the research chronology is
`progress_logs/2026-10-15-hud-countdown-research.md`. The targeted Shadow native
receipt at `captures/rpcs3/analysis/20261015-hud-countdown-shadow/receipt.json`
shows3:46 then3:28 over17.871 seconds with an unchanged deadline and ordinary
connected Orbit exit. Shadow's source category0 bypasses the GROUP eligibility
gate. Its earlier timeout, retry and completion pass remains separately accepted.

## Independent objective HUD count

F32 authority+2c4 is an optional signed32 **ObjectiveCount** HUD argument;
its legacy persisted JSON key is `Unknown2C4`. It is independent of the
Completed/Required progress fields at+30/+34, the PlayerMask at+2c0 and the
adjacent unresolved float at+2c8. This name identifies a typed display value,
not a universal objective progress counter or recovered retail participant
policy.

Native003a7528/003a7530 copies runtime+3d4 to objective HUD+34. The third-slot
provider copies it to+1d4, equivalent selected-slot+e4, then00814fe4/00814fec
copies it to objective widget+184. Class
`cui::c_thud_objective_display_widget` registers property token
`93d7d8134e000359`: its callback00fd6c64 resolves the member pointer through
018afcc8/01870938 to00311280, which reads and sign-extends+184 and returns a
typed integer. Its dirty flag is independent of the adjacent float, but its
value is copied only during objective replacement, selected text-row change or
some phase transitions. Stable phase-three updates refresh progress and timer
without copying+184/+188. Its engine property name is not recovered.

Moon Warsat config80d5e2b8's20-byte text row at1264 begins with hash1268ddff,
whose installed English text is **Guardians Linked:**; the other row strings
are Defend the Warsat and Stay near the Warsat to prepare it for transmat.
Source category1 does not perform the provider's category5-only popcount
substitution. The count field can therefore remain0 while PlayerMask1 permits
the timer to render. A targeted ordinary0→1→0→1 ring crossing published the
qualified F28 MatchedCount in ObjectiveCount and independently decoded all four
F32 values, but **all four native captions remained Guardians Linked:0**. That
trial falsifies the claim that changing+2c4 alone updates this caption; it does
not distinguish a different UI binding from the latched initial+184 value.
See `captures/rpcs3/analysis/20261015-warsat-linked-players/counter-publication-negative.json`.
Authority+0c is a plain20-byte authored text-row index, not a free revision
counter; Moon's config contains only one row.

Warsat's live count instead has a qualified native progress producer. F32+38
is a typed **ProgressSource** reference, retaining legacy JSON `Unknown38`.
Null uses Completed/Required as float progress and leaves the dynamic integer
argument at0. A type4 object reference asks its entity for interface
`d868ec81`/80802183. All13 installed Warsat site spawners export this interface
through component80aa856a/runtime808026f4 and metadata80aaaa6d, selecting
method19. The native registry joins method19 to00399120, which writes mode6,
maximum1.0, capture fraction and **popcount of the component's effective
participant mask** to HUD+30. The provider carries that integer into widget+dc,
which refreshes during stable phase3. It is separate from the latched+184
ObjectiveCount and the membership GROUP eligibility mask.

The component derives its effective+24 mask from contact mask+4c and an optional
player filter, then excludes missing players and a separate native
associated-object condition. Add/remove methods9/10 update the contact mask;
their source interface views are known, while the complete self-listener
subscription is not rederived here. The source-derived repair binds
ProgressSource to the existing site spawner.

The fresh Moon native trial accepts the specific ring/caption association:
ordinary crossings displayed **Guardians Linked0→1→0→1**, matching fresh F28
reports while ProgressSource remained25211add:4:41 and+2c4 stayed0. Phase3,
the original deadline and countdown3:53→3:46→3:39→3:32 remained intact. Ordinary
Orbit exit and unchanged earned state were verified. See
`captures/rpcs3/analysis/20261015-warsat-linked-players/counter-native-positive.json`.
The run used the saved guarded travel route and a bounded vitality assist;
the count changes came from ordinary ring crossings. This accepts the solo
owned-current0/1 count, with no multiplayer or full-defense/reward replay claim.
The complete listener subscription and exact UI property string remain static
RE limits, without blocking this source/native/visible association. The earlier
count-field trial remains a negative.

Exact native bytes, OPD joins, schema metadata, source/text hashes and limits
are under `captures/ps3/analysis/20261015-guardians-linked/`; research history
is `progress_logs/2026-10-15-guardians-linked.md`. The earlier direct F32 live
metadata read was excluded, and the subsequent proposed runtime header guard
failed closed. Neither provides a direct memory observation of this count or
runtime+404; use qualified wire observations and screenshots for acceptance.

## Hardware marker evidence

Source: June16 hardware capture
`captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`.
Exact float values, marker kind/mode/value, source/target references, objective
names and record extents are in
`progress_logs/mission-markers-20260917-evidence/markers.json`.

| Mission / native frame | Objective sensor | Authored purpose | Stored XYZ | Typed target |
| --- | --- | --- | --- | --- |
|Restoration3325|`1200a031:32:10`|goto_hangar|`81.0043, -558.5115, 6.3806`|`1200a031:44:47`|
|Restoration4158|`1200a031:32:13`|loot|`81.0086, -558.4729, 6.4070`|`1200a031:61:46`|
|Warmind55641|`79d97fdd:32:0`|delta_n /o1 (Sparrow link)|`-259.1518, -828.9092, 8.0886`|`79d97fdd:44:29`|
|Warmind55924|`79d97fdd:32:3`|dry_sea /o2a (reach Shore)|`-330.0112, -105.9932, -2.2459`|`79d97fdd:44:30`|
|Warmind56706|`79d97fdd:32:6`|dry_sea /o2b (amplifiers), two slots|`-353.7460, -114.5578, 0.7858`|`79d97fdd:61:45` and`:61:46`|
|Warmind57291|`79d97fdd:32:6`|remaining amplifier marker|`-353.7460, -114.5578, 0.7858`|`79d97fdd:61:45`|
|Warmind57962|`79d97fdd:32:9`|dome_c /o3 (Skywatch terminal)|`-613.6581, -335.0032, 74.5898`|`79d97fdd:44:52`|
|Warmind59228|`79d97fdd:32:12`|dome_c /o4a (defend)|`-612.1503, -335.5802, 75.5894`|`79d97fdd:44:27`|
|Warmind60664|`79d97fdd:32:15`|dome_c /o4b (array)|`-612.0385, -335.6969, 76.8964`|`79d97fdd:44:35`|

The identical amplifier vectors do **not** establish two co-located amplifiers:
their family61 target identities differ. Likewise Restoration's loot vector is
near its earlier hangar vector but carries a different target family/identity.
Names in the table are package-authored objective names with brief mission
context, not an inferred coordinate-to-trigger mapping.

## Structural decoding

`tools/analyze_story_waypoints.py` accepts only the field8-only delta and rejects
records with additional present root fields. These rows instead used the full
static schema walker in `tools/decode_bap_schema_bits.py` with array decoding:

`80802a1b.field8 → 80804fa3 fixed10 → 8080293c.field4 vector3`.

For each family32 record, read reset and auth-present, traverse the complete
authoritative schema, and require the reader to finish at the record's exact
bit extent. All selected records in primary Restoration connection2 frames
3317..5352 and Warmind connection13 frames55224..60748 consumed exactly; none
was unsupported. The JSON contains changed nonzero vectors only, preserving
separate array slots. For example Restoration3317 changes objective state but
has no field8 coordinates;3325 supplies the vector with an additional field1
reference. No arbitrary payload float scanning was used.


Descriptor provenance: analysis used local `.d1/ps3-capture/EBOOT.1.24.elf`,
SHA256 `c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`,
matching the output of
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`
(TLS CA bundle only).


For order-independent amplifier projection, the native `79d97fdd:32:6`
records at 57291 and 57910 both contain 2510 bits. Starting at the record's
reset bit: reset=0, authoritative-present=1; fields 0–4 are absent at bits
2–6; field 5 is present at bit 7, followed by its biased 32-bit value (1 or 2)
at bit 8. Fields 6/7 are absent at bits 40/41. Field 8 is present at bit 42;
its data occupies bits `[43,2503)`: ten fixed 246-bit entries. Fields 9–15
are absent at bits 2503–2509. There is no sensed-state tail.

Each marker entry has widths `[5,3,55,32,96,55]`: kind, mode, source typed
reference, integer value, XYZ float32 vector, target typed reference. There
is no entry count or per-entry presence bit. Native 56706 also includes the
3-bit field 0 state and carries field 6 instead of field 5, moving field 8's
presence/data starts to 45/46 and total length to 2513 bits. Fixed raw offsets
must therefore be validated against the exact root presence shape.


Package navigation follow-up: Shore entry `80cb9573` uses object table
`80ccb30e`. Global slot-reference aliases `79d97fdd:61:45/46` resolve via
object identity tokens `c9a2ca78`/`9742d95d` to world objects
`96268dc5:4:43/44`, respectively. Configurations `80ccaf24/25` both contain
the same validated two-entry `80800406` array at field `0x378`, stride 128.
Their transform-shaped values include positions
`(-353.453094, -112.964790, -0.757266)` and
`(-249.091415, 5.798523, 6.668775)`, with unit-length quaternion-shaped values
and scale 1. These are authored object-location candidates, never player
landing coordinates. Because both configs contain both entries, array order
alone does not identify the endpoint.

The Warmind owner reported a real first interaction at player position
`(-359.07,-115.69,-2.35)` yielding object44, near the first package position.
Do not infer “antenna1/2” → “ship/coast” correspondence from naming alone.
Exact source hashes, structural offsets, alias tokens and the separately
attributed live observation are in
[`amplifier-placements.json`](../progress_logs/mission-markers-20260917-evidence/amplifier-placements.json).

Warmind trial I resolved that ambiguity with read-only live memory. Object43
(`80ccaf24`) owns the entity at `(-249.091415,5.798523,6.668775)`; object44
(`80ccaf25`) owns `(-353.453094,-112.964790,-0.757266)`. For the validated
`808007dd` runtime component, resource+0x2e4 holds an entity handle; the current
0xc0-stride entity row has that same owner at+0x0c and its position at+0x90.
`tools/rpcs3_interaction_target.py` checks the component, sensor identity,
entity owner and references again after reading. It never moves the player.
Both actual positions exactly match the package candidates. This establishes
the endpoint association, not the correct side of a wall or a safe player pose.
See [`amplifier-live-positions.json`](../progress_logs/mission-markers-20260917-evidence/amplifier-live-positions.json)
for normalized observations and executable provenance.

The same live entity rows hold unit quaternions at+0x80 (duplicated at+0xa0),
matching the packages exactly: object43 `[0,0,0,-1]`, object44
`[0,0,-0.583792329,0.811903]`. The read-only helper returns and validates these.
Rotating the first successful player-to-object offset into object44's local
frame puts it mostly on local−Y. Applying that relation to object43 suggests
approaching from the south; that is a navigation inference, not a verified
landing point or proof of which model axis is the interaction face.


A bounded private-Terrestrial package lookup found single-entry `80800406`
transform arrays (field0x378, stride128) in the following configs:

| Authored object | Sensor | Config | Object XYZ |
| --- | --- | --- | --- |
| o_basement_door01 |85639451:4:0|80cb8a1d|(-590.265,-283.783,61.494)|
| obj_placement_m2_o3a._object |85639451:4:47|80cb8a87|(-613.822,-334.911,74.768)|

These are object landmarks, not player poses or a verified exterior entrance
route. Unlike the shared amplifier arrays, each config has exactly one entity
entry. The guards_spawn01/02 triggers52/53 point to geometry references
`85639451:58:134/135`; their configs have no direct XYZ. Referenced entity
placement80cb94ec was unavailable in the inspected extracts, so no trigger
volume bounds are claimed. Source hashes and structural offsets:
[`warmind-private-landmarks.json`](../progress_logs/mission-markers-20260917-evidence/warmind-private-landmarks.json).


F32 objective countdown presentation requires ShowTimer separately from the
running scene-clock core. Category 1 Warsat additionally requires the owned
player's actual reserved membership GROUP in PlayerMask. Native comparison
with zero versus selected mask qualifies deployment 0:31→0:21 and actual Ghost
defense 3:58→3:47 while preserving original deadlines and earned rewards. See
`captures/rpcs3/analysis/20261015-hud-countdown-warsats/positive-observations.json`
and its negative sibling. Guardians Linked is separately accepted through the
native spawner ProgressSource: ordinary Moon ring crossings displayed0→1→0→1
while+2c4 stayed0; see the counter-native-positive receipt above. No full HUD
parity or direct live runtime+404 read is claimed.

## Last Rites survival heading

Last Rites F32 `6828d1a7:32:36`, configuration `8109604a`, has category 0 and
one authored text row: title `68646dce` resolves to **Stay Alive**, with description
`4e99b2df`, “Survive the Taken onslaught long enough to escape Crota's realm.”
Production selects row 0 / Phase 3 during survival and extraction, with ShowTimer
false. The retained retail comparison does not establish a numeric survival
clock requirement.

A targeted authorized earned3459 restoration entry displays STAY ALIVE within
the 4.05–5.27-second capture bracket after actual native Started. The heading
naturally hides by 28.05–29.35 seconds; Phase 3, survival revision and deadline
remain unchanged. Ordinary Select shows the authored description, then a real
Triangle hold returns to Orbit. Exact objective packets, source/text hashes,
unchanged earned state and owned teardown are retained in
`captures/rpcs3/analysis/20261015-last-rites-heading/receipt.json`.

No Last Rites production repair was needed. This native observation uses the
audited retained restoration binary with qualified equivalent objective paths;
it is not a newly earned live coffin transition or an entire-current-build
validation. Current authenticated captured-ACK/projector and script regressions
separately cover real transition, duplicates, extraction continuity and
readmission. The earlier 31-second image therefore remains compatible with
normal fading, rather than evidence of a missing entry heading.

## Wolves' Gambit Oracle fraction

The installed Oracle objective `38ad3280:32:20`, configuration80fe7bad, uses
category0 and authored progress mode1. With null ProgressSource, native
003a7b9c converts signed Completed/Required to float HUD+28/+2c. The provider
and stable-phase widget update carry these to widget+d4/+d8; registered
getters00fd5ef8/00fd5f00 return those floats. The separate dynamic integer+dc
and latched ObjectiveCount+184 are independent arguments.

Mode1's008154d8 update detects integer increases in float+d4, accumulates the
delta at+1a8 and arms a4000ms effect at+1a4. This is not an independently
recovered exact caption delay. A settled native sample six seconds after a
genuine current Oracle44 rifle terminal displays **1 of 6**, following0 of6,
with the existing Completed/Required and null ProgressSource. The immediate0
sample does not justify another field, producer or phase/text-row change.
Read-only bytes, OPD/property joins and limits are in
`captures/ps3/analysis/20261015-wolves-oracle-count-native/native-evidence.json`;
the gameplay owner's packet/state/exit evidence is under
`captures/rpcs3/analysis/20261015-mission-hud-fixes/wolves/`.

## SABER capture and deadline

Retail SABER capture reaches 100% while DEFEND THE WARSAT still displays 0:53,
then advances to OPEN THE BUNKER. The objective countdown is therefore separate
from successful capture. The first readable 3:25 follows an expanded objective
that hides the digits; it does not establish the initial duration. Empty-ring
deadline behavior also remains unqualified. See
`captures/rpcs3/analysis/20261015-saber-hud-fix/retail-independent-deadline.json`.

The SABER spawner `3e36929d:4:121`, template `80cc25d6`, exports the shared
`808026f4` capture receiver `80aa856a`. Its method 12 at `003981c8` appends
`8080244d` only when the current F4 argument list contains typed `808029fe`;
`00398234–00398244` performs that schema check. An absent Capture argument
permits an intrinsic ring while suppressing capture sensing. The existing
`ObjectCaptureArgument` is the qualified request and reset mechanism.

Capture timer zero selects the capturing-team ownership callback at `00397d64`
for this source's flags 0. Callback `003983d0` resets fraction while storing
OwnerTeam, so fraction 100%/code 15 is not a success witness. The independent
F32 timer presentation path can remain at zero without retiring the objective.
The correct private objective is `3e36929d:32:87`, config `80cc24fa`, category 3,
mode 6. The receiver's installed 180-second default has an optional global
override that was not sampled live in SABER.

The repaired server enables that typed capture request and advances on a
qualified nonlocal-to-player-team ownership transition. It checks the actually
published receiver arguments and player roster, current generation, attempt
reset revision and original observation time. The separate 205,000 ms occupied
maximum remains reconstructed policy; it no longer grants successful capture.
Expiry retires the waves and starts a fresh ordinary Ghost attempt. This is a
recoverable fallback, not a recovered retail failure sequence.

Neither that maximum nor the receiver default establishes the authored initial
deadline, empty-ring pause rule or timeout action. Source sequence names
separate time, progress and failure presentation but do not recover the server
script. Exact binding, request gate, terminal PPC and limits are retained in
`captures/ps3/analysis/20261015-saber-capture-contract/native-source-contract.json`;
the chronology is `progress_logs/2026-10-15-saber-capture-deadline-contract.md`.
