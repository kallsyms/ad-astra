# Collectible initialization: static trace and Patrol audit

Subsequent user correction: the two assumed Steppes resource spots were not
confirmed on Xbox One after all; a new resource was found in Mothyards. Empty
views at the old endpoints therefore do not establish a spawning defect.
The static protocol findings below remain useful independently of that premise.

Historical Spinmetal visibility was verified under a sensor probe (retired on
September26 with raw Patrol injection), and a live
harvest produced C12 events `[1504,2677]`, matching the PS3 capture. The current
implementation generates authored controllers and credits validated harvests;
a Steppes pickup and inventory grant passed on October 5. See
[world collectibles](world-collectibles.md) for current coverage and policy.
The relevant Mothyards
resource is `bdf9e3c6`, family 4, authoritative schema `808007d9`; see the
current conclusion below. This is separate from the generic 0x0259 loot path.

## What the server actually initialized

`tools/compare_patrol_sensor_snapshots.py` compares the native July 30 Patrol
bootstrap with the successful September 11 U run. The reference is
`captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl`.

| Capture stream/frame | Records | Missing/extra | Identical payloads |
| --- | ---: | --- | ---: |
| Primary 10 / 13498 | 270 | None | 269 |
| Primary 10 / 13700 | 246 | None | 245 |
| World 11 / 13663 | 285 | None | 285 |

Only primary record `4786c0e0:15:0` differs in each primary snapshot. This
comparison excludes the enclosing ownership/epoch/sequence header and is
not proof that the client applied every record or that all embedded identities
are appropriate. It does rule out simply omitting records from these three
captured snapshots. Record equality also means we inherit the captured
instance's values; it does not make a freshly generated world state.

Between 3 and 120 seconds after the world snapshot, the reference contains 109
additional nonempty S05 updates across the original two streams. These include
families `d7f68da0:1/2/3`, `70c1fc84:4`, `f55c57e4:4`, and primary-side
families as well as player/time records. `patrol.go` supplies fixed bootstrap
phases and empty keepalive status afterward; it has no general controller for
these ongoing changes. Some reference changes follow travel/player actions,
so replaying them unconditionally would be incorrect. None of those family
numbers has been identified here as Spinmetal.

Durable comparison: `captures/rpcs3/analysis/20260911-collection/patrol-initial-sensor-audit.json`.

## Incoming S05 reaches locally typed state and component wiring

Addresses are for the capture-CA-patched PS3 v1.24 ELF, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.
The original static investigation used Ghidra headlessly. Subsequent live
probes are recorded in `progress_logs/2026-09-11-spinmetal-state-probes.md`.
The analyzed ELF differs from pristine stock in its capture CA bundle; see
`notes/ps3-p2p-keylog.md` for the stock hash.

The traced path is:

1. `0012f264`: selected-account sensor bridge, virtual slot `+0x198`.
2. Manager instance `01ab9d7c`, vtable `013e7cf0`, slot entry `013e7e88`
   -> OPD `018540d8` -> `002fcd10`.
3. `002fcd10` calls `0092bba4`, which copies the update into queued event 19.
   Callback `0092bc40` resolves the activity and invokes `001d9440`.
4. `001d9440` reads the 8-bit epoch and optional 65-slot ownership update.
   Record processing requires the receiving context to be active and its epoch
   to match. Otherwise it skips the record section.
5. `001df644` resolves each record identifier through `0027a1f8`. The resolved
   sensor has schema handles at `+0x0c` and `+0x08`; its payload is decoded
   using those **local type definitions**, including optional initialization
   and secondary-state blocks. Out-of-scope/unresolved identifiers can be
   skipped by their bit lengths. This explains why framing alone cannot name
   an arbitrary payload bit “visible” or “collected.”
6. A successful applicable record sets sensor `+0x42` and updates `+0x16`.
   **`+0x42` is a pending-update marker, not a visibility flag:**
   `001e0a94` checks it, calls `0027a304` with the typed state, then clears it.
7. `0027a304` follows the resolved sensor's component/non-component wiring
   through `002905d4` / `0029093c`, when its local handles are valid.

Thus a node's behavior could be controlled by a field in a particular sensor
schema or by a local graph reacting to that state. This trace does not yet
connect a sensor identifier to either measured Spinmetal position. The next
useful runtime boundary is identifier resolution in `001df644` and its typed
state handoff through `0027a304`, correlated with the actual node's local
placement/component definition—not a blind sweep of S05 bits.

## Separate loot-component eligibility and pickup path

A different static path has explicit loot strings and concrete controls:

- `00cbb6c4` checks the local object's active bit and a participating actor flag.
  It resolves player context through `002a8080(4)`, compares its 64-bit key to
  the loot component at `+0x208`, and takes a removal path on mismatch.
  Exact identity semantics and applicability to Spinmetal are not established.
- `00c43518` searches 64 records beginning at player-state `+0x3be0`, stride
  `0x38`. Matching uses a category byte and values corresponding to the
  component's loot key at `+0x1e0` (32/64/32-bit fields). A missing entry
  returns status 2. With a match, an additional check yields statuses 1/3/4.
  The pickup sender requires status 1; enum names remain unassigned.
- Component byte `+0x1c6` suppresses repeated sends. Byte `+0x1c7` and the
  value at `+0x1c8` implement a separate delay/retry gate in this path.
  These are **local component fields**, not identified packet bit offsets or
  evidence of persistent collected-state scope.
- `00472518` constructs generated request **0x0259**. This independently
  connects the loot-component path to the normal item-acquisition requests
  already described in `notes/bap-packet-map.md`. The nearby preserved string
  is `loot_component_send_pickup_message` at `013cd260`.
- `002b3fb8` allocates `investment_loot_object_manager`, size `0x1a30`, with
  a 64-entry local ring. The `loot_manager_record_client_data_from_nonce`
  paths around `002b279c`/`002b2a60` populate that local ring. This must not be
  confused with the separate 64-entry player eligibility table.

This gives us concrete checks if a visible loot object will not collect. It
does not prove that Spinmetal uses 0x0259: the previously observed Dead Ghost
uses C12 incident 1504/1777 instead. Likewise, a local duplicate-send flag does
not establish “once per load,” account persistence, or resource respawn policy.

## Verified Spinmetal activation and lifecycle

The matched PS3 Patrol run is `captures/ps3/traffic/20260911-192704/`:
primary connection 2, Steppes 3, Mothyards 4. The actual pickup is connection 4
frame 6696, followed by main frame 6697's Spinmetal stack counter 13 -> 14.
Other Tower/activity segments in that capture are not this comparison.

Mothyards' seven `bdf9e3c6:4:0..6` records start disabled in the snapshot.
Later 93-bit S05 updates activate them. They create interactables with
resource definition `80ccbef3`, component type `808034a1`, visibly labeled
**Collect Spinmetal Leaves**. The server's fixed initial snapshot omitted
these ongoing activations. Looking only at the PS3's exact pickup position
missed the nodes created at other positions during earlier broad probes.

The supported authoritative form is:

| Record payload bits | Observed meaning |
| --- | --- |
| 0..1 | Complete authoritative-state wrapper, both set |
| 2..33 | Biased int32 change counter |
| 34 | Enabled boolean |
| 35..89 | Typed reference, invalid variant/index in these records |
| 90..91 | Dynamic argument count, zero here |
| 92 | No following sensed-state block |

Live isolation on controller index 3:

- Counter 1 with enabled=true creates a node.
- Changing only enabled to false changes native state, but leaves the node.
- Counter 2 with enabled=false removes that controller's node.
- Counter 2 with enabled=true does not recreate it.
- Counter 3 with enabled=true creates a node at a different position.

Treat the integer as a change counter in this observed lifecycle, not as an
arbitrary visibility enum. Do not reuse a counter for a new state transition.
The other family-4 fields and generic use across other activities are not fully
named. Exact records and A/B observations:
`captures/ps3/analysis/20260911-spinmetal/activation-records.json` and
`captures/rpcs3/analysis/20260911-collection/spinmetal-state-toggle.json`.

The hardware trace independently contains counter 2 / false at frame 7038,
about 61.6 seconds after pickup, followed by counter 3 / true at frame 8076,
about 251.0 seconds after pickup. Before the disable response, C06 reports
state 1 / enabled=false; afterward it reports state 2 / enabled=false.
On reactivation it reports state 3 / enabled=true. The remaining sensed
integer correlates with a selected placement index, while the two uint32 words
accumulate corresponding bits (e.g. index 17 -> word 00020000; later index 10
-> word 00020400). This strongly suggests placement selection/history, not a
quest counter. These observations do not establish a universal respawn timer.
See `captures/ps3/analysis/20260911-spinmetal/activation-lifecycle.json`.

A live node at [-353.512695, -573.127686, 10.744963] was visibly collected;
C12 frame 3646 contains exactly that entity position at payload bits 460..555,
while the player root was two metres away. This establishes that position as
the interacted object's position in the observed 74-byte form. No inventory
update followed. Evidence:
`captures/rpcs3/analysis/20260911-collection/spinmetal-live-pickup.json`,
`spinmetal-visible.png`, and `spinmetal-after-interaction.png` in that directory.
The PS3 reference position is retained in
`captures/ps3/analysis/20260911-spinmetal/pickup-position.json`.

A separate descriptor defect was fixed during this investigation: shared
mission fixtures advertised the wrong activity, and a late membership update
could overwrite the crossed insertion. Patrol now retains activity index 90
and Mothyards insertion 48 / a9276ae3 after crossing. Wire evidence is
`captures/rpcs3/analysis/20260911-collection/patrol-global-projection.json`.
That fix alone did not activate collectibles.

A clean normal-bootstrap run independently created one node with only a
single 28-byte fixed S05 record body, then collected it with a six-second
Square hold. All nine Mothyards handoff checks passed, and no inventory update
appeared during the following 105 seconds. No choice-field, timing, global
probe or S12 injection was needed. Exact request and results:
`captures/rpcs3/analysis/20260911-collection/spinmetal-clean-activation.json`.

Those probes were retired. The current implementation supplies per-instance
controller state/counters, validated harvest accounting, duplicate handling,
and an explicit local respawn policy. Do not credit items merely for enabling a
sensor, or interpret an ordinary Spinmetal grant as a sword-material drop.
Experiment history and limitations are in
`progress_logs/2026-09-11-spinmetal-state-probes.md`.
