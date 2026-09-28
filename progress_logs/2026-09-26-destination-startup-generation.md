# Generated destination startup — September 26, 2026

This stage completes the bounded startup policy missing from the preceding
destination core/catalog conversion. Moon, Mars and Venus now generate admission,
initial loading, cinematic state where applicable, playable insertion and the
first objective. It does not implement later encounters or establish a gameplay
pass. No commit, push or emulator run was performed in this stage.

## State and ownership

`destination_startup.go` attaches one startup instance to a primary
`selectedAccountCore`. Auxiliary worlds do not acquire one. Named sensors are
resolved from the authored catalogs; cinematic names come from the initial
scene, whereas Moon/Mars first objectives come from the playable scene.

- Moon: `phase_intro_cin.pf_cine_109_mnr._cinematic`, then
  `phase_1_accelerator.pf_gen_obj_explore._player_objective`; insertion 9 → 8.
- Mars: `phase_plains_cinematic.sp_cinematic_bookend._cinematic`, then
  `phase_plains_intro.sp_objective_vent._player_objective`; insertion 145 → 144.
  The playable definition hash is the recovered `4398aad3`, independently of
  the initial cinematic hash `811c9dc5`.
- Venus: `phase_goto_tides.southern_tides_objective._player_objective`, without
  an initial cinematic. The objective's marker belongs to map 21, while the
  admitted initial insertion is in map 10.

Startup requires world publication, the existing matching C15 load handshake,
and the admitted player's C06 family-12/index-5 ready/started state in the
initial map. Moon/Mars lifetime advances 0 → 1 → 4 → 3; Venus 0 → 1 → 3.
Ready and started arriving together can publish the resulting phase directly;
no artificial inter-packet delay reproduces a retail intermediate frame.

Cinematic started/ended/retired incidents are decoded structurally. The service
lease, current selection generation, event subject, player character, sensor
identity and monotonic reporting-client serial scope an observation. Foreign
characters/sensors and stale serials cannot advance it. Ended adds the current
owned character to the participant array. Retired also works directly for a
skip, moves to the playable load goal, and publishes matching global insertion
and membership state. Only that playable load's 3 → 0 completion activates the
first objective. Repeated admission, readiness, load events, retirement and
sensor refresh retain the current state. This is per admitted participant;
it does not invent a fireteam-wide cinematic quorum from another player's report.

`lockDestinationAdmission` holds the owning main session's publication lock
through lease validation and mutation, then the destination session lock. It
prevents an obsolete selection from updating a retained world. Callers release
both before transport sends or investment publication.

`PlayerObjectiveState` owns phase and the optional ten-entry waypoint array;
other optional fields are absent. Moon/Mars start at objective phase 1. Venus
publishes its phase-3 full marker state atomically, rather than replaying the
retail phase-2 transient before phase 3. This is a reconstructed presentation
policy that still needs client validation.

The Venus waypoint comes from authored package configuration, not copied wire
state. See [destination-startup-content.json](2026-09-26-destination-startup-content.json)
for exact tag/hash, array indices, position, registry/family/index and source
provenance. The position is HUD geometry, not a safe player landing point.

## Native layout work and corrected interpretation

Read-only Ghidra analysis used the CA-only 1.24 ELF, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.
Patch provenance:
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
The command shape was:

```sh
/opt/homebrew/opt/ghidra/libexec/support/analyzeHeadless . destiny \
  -readOnly -noanalysis -process EBOOT.1.24.elf \
  -scriptPath .d1/resource-re-scripts \
  -postScript GhidraDecompileFunction.java 0xADDR \
  -log /dev/null -scriptlog /dev/null
```

Native descriptors and retail observations establish these reusable types:

| Type | Descriptor | Fields used |
| --- | --- | --- |
| `IncidentSubject` / 808009b8 | 0118f814 | kind, 64-bit subject key |
| `SensorIncidentHeader` / 8080056f | 011905c0 | reporting-client serial, subject at +08 |
| `SensorIncidentPlayer` / 80800d28 | 01189b5c | character, team, unknown +10/+18/+20/+21/+22 |
| `CinematicIncident` / 80800792 | 0117f9a8 | common header/player, sensor at +40, signed +48, float +4c |
| Trigger incident / 808008b6 | 011f59e0 | same prefix/sensor, uint32 at +48 |
| `CinematicSensorState` / 8080254d | 0116ac04 | signed +00, phase +04, flags, source, team, participant arrays, +d0 |
| `PlayerObjectiveState` / 80802a1b | 011b88bc | optional phase and waypoint array +40 |
| `ActivityLifetimeState` / 808008a3 | 011ce8e8 | phase, phase index/hash, map bubble |

The cinematic incident is 422 wire bits plus zero padding; the trigger incident
is 390 bits plus padding. The latter now uses the common structural reader in
`DecodeSensorIncident2665`, replacing fixed bit-offset extraction. Decoders
reject truncation, extra bytes and nonzero padding. Cinematic decoding also
requires the expected event shape, family 6, a valid index and finite float.

Lifetime +04/+08/+0c are named `PhaseIndex`, `PhaseHash`, `MapBubble`. The phase
hash agrees with FNV-1 of the authored phase prefix and the existing mission
phase model. Cinematic +04 is named `Phase`; unresolved fields retain the
existing `UnknownXX` native-offset convention. `PlayerCore.Ready/Started`
expose the established +08/+09 flags without renaming unrelated unknown fields.

**Correction to the earlier destination handoff:** cinematic state +00 values
242 (Moon) and 295 (Mars) have not been established as operation IDs. Moon's
started incident reports +48 = 243, ended = 408 and retired = 419 for the same
activation. It is incorrect to require equality with a fixed command ID. The
code retains `Unknown00` and `Unknown48`; identity/generation correlation comes
from the independently decoded fields described above.

Ghidra `00293da8` initializes the native event registration table at `01aa95e0`:
734 → `018e0b70`, 1393 → `018e1fb0`, 2120 → `018e3628`,
2426 → `018e3f60`, 2665 → `018e46a8`. This establishes registration identity,
not event 2426's intent or an association with C30. Earlier false C30-response
interpretations remain superseded by the Tower investigation.

Bounded descriptor/string/address-reference and field-offset consumer searches
did not recover the family-6 callback semantics. `002e8a78` was an unrelated
optional copy; `001d55c0` was an activity registry initializer, not the proposed
cinematic consumer (the apparent address reference involved an overwritten
register). Neither justifies semantic field names. The authored Moon component
class `80802286` with schema `8080254d` is the next precise consumer-search anchor.
No intent was inferred from neighbouring captured values.

## Clock policy and remaining uncertainty

Both available fresh-start samples have cinematic authority +00 equal to outer
S05 clock minus one: Moon frame 446 has 242/243; Mars frame 38106 has 295/296.
This relation is established for these two starts, not for every cinematic or
arbitrary refresh. The new policy uses the current admitted sensor clock before
the outgoing S05 increments it. It never allocates a fictional operation ID or
replaces this value on refresh.

Fresh generated core admission now initializes `sensorClockAt` and
`sensorClockFrame` once. Retransmitted admission and refresh retain that anchor.
A genuinely new admitted core receives a new anchor; retirement of a selected
core clears its bubble state. The existing monotonic 100-ms sensor-clock policy
allows sparse reports to advance with elapsed time instead of packet count.

Native family-5 sequence work (`2026-09-17-sequence-clock-consumer.md`) proves
elapsed time uses activity clock and frequency: `c8d988`, `20fb58 → 1da668`,
and `20fc00` (frequency derived from the activity tick interval, fallback 30).
That does **not** prove the family-6 cinematic field's source, units or the
universality of 10 Hz. This remains an explicit provisional timing policy.
Lifetime's unresolved +4c4 tick field remains zero for a fresh generated
instance; the earlier NUX/scoreboard and optional-state limitations also remain.

## Verification

An untracked one-off corpus test instantiated typed values and matched twelve
complete records byte-for-byte, then was removed:

- Moon `captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl`:
  cinematic 446/486/489, lifetime 557, first objective 572.
- Mars `captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl`:
  cinematic 38106/38123/38128, lifetime 38190, first objective 38204.
- Venus `captures/ps3/traffic/20260728-122404/decrypted/decrypted_bap.jsonl`:
  lifetime 14081 and objective 14121.

Permanent tests exercise fresh admission through first objective, load ordering,
ready/started gates, foreign participant/sensor/service rejection, skip, stale
selection generation, duplicate/reordered incidents, refresh retention and
malformed inputs. Clock behavior checks cover fresh anchoring, advancement
without outgoing packets and preservation across repeated admission/refresh.
Full BAP tests passed; focused startup/admission/lease checks passed under the
race detector; pinned staticcheck v0.8.1 passed. The clock-anchor follow-up was
checked again with the focused race suite. No remote gameplay claim is made.

## Next-agent handoff and remote acceptance

Guardian/City can reuse `SensorIncidentContext`, `DecodeCinematicIncident`,
`CinematicPhase`, `ActivityLifetimeState`, `initialActivityLifetimeState`, and
`PlayerObjectiveState`. The common trigger decoder is already structural.
Broader mission handlers still need their assigned conversion; do not infer
an operation identifier from +00/+48 or correlate by byte searches. The common
incident subject and nested player must both match the admitted character;
sensor key and lease generation provide the remaining scope. Client event
serial is independent of the server sensor clock. Mission policies should use
their own lifecycle/load gates and preserve progress across snapshots.

After all readers are removed, remote trials must show fresh Moon/Mars admission,
visible cinematic start, natural end and a separate skip run, playable loading
and spawn, and the first objective. Venus must show a playable initial spawn and
the correct first objective HUD/marker. Check traces for real C06/C15/C12 causes,
retained state on refresh, and no stale-world activation. These are startup
acceptance criteria, not complete-mission acceptance.

An immediate seek, premature end, frozen cinematic, or a client that remains in
cinematic state despite owned load/readiness events is a timing-policy failure
candidate. Inspect the family-6 `80802286` resource callback/registration and
its actual clock consumer before changing units or adding a client patch.
An absent Venus marker with a live objective is separately evidence to revisit
atomic phase-3 presentation or waypoint semantics. Do not restore capture
chronology to hide either failure.
