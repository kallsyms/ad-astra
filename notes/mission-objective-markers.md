# Native Restoration and Warmind objective markers

These are **stored marker vectors**, not observed player poses or validated
landing positions. A typed target reference accompanies every entry and may
resolve independently; neither a waypoint nor its vector proves safe terrain,
an interaction volume, or an enemy location.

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
