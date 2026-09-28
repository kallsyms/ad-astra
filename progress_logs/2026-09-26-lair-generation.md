# 2026-09-26: generated Strike and Devils' Lair state

Work in progress. This log does not establish emulator acceptance.

The replacement preserves the existing mission script's encounter gates and the
explicit reconstructed late Sepiks policy. Admission, reset and transport are
being moved onto the shared generated ownership model.

## Source and schema work

Read current protocol, mission, Strike admission, runtime and reward notes first.
Extracted scenario `80cb80a8` through the exact manifest-selected package view on
`a3950x`, using `tools/package_sensor_catalog.py`. All 22 scene sensor identity
sets match the previous catalog. The updated catalog retains the three authored
resource groups. Compressed-block verification passed for 4,204 tags in 56
blocks, with no hash mismatches. Temporary extraction lives under ignored `.d1`.

Passenger authority family 37 is `80802213`, descriptor `011efa68`: a 31-bit
scalar at native `+00` and sensor reference at `+04`. Sensed `8080228d` has the
same two-field shape. The observed attach/release values advance independently
of the actor's passenger-cohort field. Read-only Ghidra searches for descriptor
references and schema immediates `2213`/`228d` did not recover a specific scalar
consumer. `PassengerSensorState.Unknown00` therefore retains the native offset;
no claim is made that it is an actor-cohort generation or path counter.

RE used the existing CA-only ELF and manifest
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
No client patch was added.

## One-off parity

A temporary independent test compared all 155 supported non-player encounter
authority records against `encounter-effects.jsonl`, using typed serializers.
Every complete record matched its meaningful bit length and bytes. Coverage
includes the Refinery commands, Walker routes/type-38 actor commands, passenger
attach/release, objectives, sequences and activity lifetime. The test was removed
after passing. Dynamic generations, spawn seeds and clocks in serving policy now
belong to current retained mission state; player tokens update the owned player
without restoring captured progress.

The captured private-scene initializers contain historical sensed payloads,
including 4,374 trailing bits on each AI-objective record. Those observations
must not become server defaults. Generated initializers must retain the complete
authored reset roster and stream-start gate while leaving observations to their
live owner.

## Completed serving migration

The R1, R11, R12 and R13 Lair sites now generate state without opening capture
files. This includes private and public admission, travel, the Refinery and
Blast complete scene initializers, Sepiks, checkpoint globals and local
dependencies, encounter commands, and the postgame controller baseline.
`devils_lair_effect_commands.go` names the mission commands with shared typed
sensor values; common null references, inactive timers and lifetime defaults
use the shared constructors. The existing mission gates, counters, reward
transaction and explicitly reconstructed late Sepiks policy remain in place.
Static bindings come from authored sensor names and typed initialization;
current generation, seed, clocks, player identities and progress come from the
retained mission owner.

The legacy Lair projection, Mothyards/Shore bootstrap/handoff, lunar dispatcher,
private scene stripping, captured clock/token rebasing and checkpoint resume
projection adapters were deleted. Shared initial player helpers were renamed
for their mission role instead of Guardian provenance. Capture readers and
fixture registrations still useful to independent codec tests now live only in
`_test.go` files. Tests whose only purpose was replay ordinal/revision mapping,
opaque token replacement or removed adapter selection were removed. Meaningful
mission gates, typed codecs, ownership, reset delivery and reward tests remain.

The updated authored catalog and exact manifest selection are documented in
`progress_logs/2026-09-26-lair-generation-content.json`. The file contains scene
entry/resource-group metadata and source hashes, not source package contents or
captured wire bodies. It records the 4,204-tag, 56-block integrity check.

## Complete reset and sparse state

Objective authority `80802a1b`, root `011b88bc`, now covers optional signed
native `+0C`, timer core `80800ab3` at `+10`, boolean `+2C`, and fields after the
ten-waypoint array: signed `+2C0`/`+2C4`, float `+2C8`, uint64 `+2CC`, sensor
reference `+2D4`, float `+2DC`, and definition hash `+2E0`. Descriptor/reference
searches in read-only Ghidra did not recover semantic consumers for these
fields; they retain offset names. The timer reuses the existing core codec,
also used by hard-wipe state. Sparse objective commands retain omitted fields;
a full checkpoint deliberately supplies every optional reset value.

Checkpoint generation rebuilds the complete 106-record global roster: 88
non-player globals plus 18 current player/scoreboard/timer/lifecycle records.
It independently resets authority and sensed player state, preserves current
mission counters, gives the re-entry fresh ownership, and clears connection
observations and serial windows. Generated checkpoint delivery commits the new
load, membership and retained core state only after successful publication.
Existing tests cover repeated reset and interrupted-delivery retries in
Refinery, Blast and Lair.

A second temporary independent comparison covered all 88 non-player checkpoint
globals. It exposed missing explicit zero argument arrays for `cue1`, `cue2`,
`cue3` and `music_intro01`; the named neutral definitions now retain those
arguments. Eighty-seven records matched directly. The shared fresh activity
lifetime uses zero for unresolved native `+4C4`, rather than a historical
value; substituting only that field in the temporary comparison established
byte parity for the remaining lifetime layout, giving 88 layout matches.
This is an intentional constructor policy difference, not a claim that the
serving lifetime is byte-identical or that `+4C4` has proven clock semantics.
The final one-off encounter/global comparisons passed together in 0.930 s and
were removed. The previous native checkpoint player whole-record comparison
also passed during conversion and was removed; retained behavioral tests cover
independent authority/sense reset and live player statistics.

## Shared stream lifecycle correction

Read-only Ghidra at `001df644` establishes a shared initialization gate: the
first decoded bit sets manager native `+614`; a false bit with that gate clear
returns before consuming any records. A newly admitted or reset stream therefore
needs the start bit independently of its individual record reset flags.
`marshalSensorRecords` now takes that lifecycle decision explicitly;
`destinationSensorSnapshot` sets it for admission/new scene/reset and leaves it
clear for an active refresh. Command deltas remain non-starting updates.

This fix applies to all callers of the shared destination generator: Guardian,
City, Restoration, Dark Within, Warmind, Moon/Mars/Venus story and patrol,
Cosmodrome public entry and Lair private/public scenes. It is not a Lair-only
exception. Tests run without a captures working directory, cover all ten
registered destination definitions, and distinguish initial publication from
refresh. Strike late guests get a full starting scene with player reset records;
subsequent refreshes use the host's current retained authority without resetting
players or resurrecting cleared squads. Tower has a separate generator and
remains a later audit lane.

## Generated Strike admission

Strike services use issued roles and validated selected-account identities;
socket count/arrival order no longer selects replay stages. Host membership
updates preserve reservation and connection masks independently. A guest gets a
disjoint entity grant and its own validated service, while its ambient
`PublicWorld` pointer is the host's lifetime. Duplicate C03 admission cannot
allocate twice. The private activity association is preserved structurally
from the join profile. Host publication retains already connected guest slots.

Cumulative, duplicate and reordered acknowledgements can only acknowledge
actually sent revisions; unsent revisions cannot advance startup, publish a
peer or create readiness. The live-to-captured revision translation is gone.
Guests wait for authority readiness before receiving scenes. Guest peer
references must name authored scenes and a live admitted auxiliary in the same
world lifetime; primary, unrelated, closed and revoked owners cannot supply
that authority. Full 78-byte join descriptors use the shared structural parser.

This preserves the earlier experimental two-player admission/visibility scope.
It does not establish three-player insertion, shared wipes, process-restart
checkpoints, host migration or complete cooperative gameplay. No emulator was
run or remote server deployed by this stage. The parent must run fresh solo and
experimental pair trials on `a3950x`/`a7950x` after the final integration audit.

## Final integration findings

The new guest first-scene/refresh test exposed an old shared scoreboard
assumption: `worldPlayerScene` expected a full authority body even when the
current generated refresh intentionally omitted unchanged scoreboard fields.
The typed scoreboard parser now accepts a structurally complete absent body,
and the shared player-list overlay supplies only character identities in that
case. It does not reset statistics, rewards or controller fields. This applies
to the common Tower and Strike callers, including partial player observations.

The same parser previously rejected nonempty committed reward vectors. It now
uses a bounded decoder matching the existing schema `808019a8` item writer,
with shared item validation. A regression covers membership updates with
nonzero statistics and committed rewards, for both full and partial overlays;
a separate regression verifies absent authority cannot invent a zero-stat or
clear-rewards update. Starting/reset scenes still use complete initialization.
The live player observation overlay also retains the caller's reset decision,
so reusing current observed appearance cannot accidentally remove a newly
admitted guest's player reset flag.

The final peer regression also exercises a private primary without an ambient
pointer. Its cohort anchor is exactly `strikeAdmission[1].host`, which must be
the admitted `mission.sockets[1]`, have the same mission binding, an auxiliary
role and a current service lease. Only then can cohort auxiliaries sharing its
world be owners. A live same-destination auxiliary outside that cohort is
rejected, even if supplied the same world pointer in the test. This is an
explicit experimental Strike exception to solo same-account/character peer
validation; it does not relax the solo destination ownership rules.

## Stage validation and handoff

Implementation and the shared lifecycle integration are complete for this lane.
Checks against the final Go tree passed:

- `go test ./v2/internal/bap ./v2/internal/app ./v2/internal/game -count=1`:
  BAP 13.200 s, app 1.534 s, game 6.465 s.
- `go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 ./...`: passed.
- Focused BAP race run covering Strike admission/references, retained Lair state,
  sparse objectives, checkpoint sessions, generated leases, destination startup,
  public ownership/population, scoreboard refresh and committed rewards:
  passed in 11.119 s.
- Python package/sensor extractor tests (15), manifest package view (3), public
  world catalog (2): all 20 passed.
- Formatting of all present repository Go files: clean. `git diff --check`:
  passed. Temporary parity tests are absent.

No serving BAP caller of `LoadSelectedAccountBurstFixture` or its private reader
remains. Remaining BAP file reads are the separately assigned Tower raw probe,
typed live activity `.setup` input, and trace output. The final audit must still
handle Tower probe removal, API embedded historical snapshot recipes and
broader dead setup/token/activity-key rewrite helpers in
`selected_account_rewrite.go`, `internal/bapwire/setup_rewrite.go` and server
wrappers. There is no remaining Lair legacy replay adapter or generated-to-replay
fallback. The parent owns full exact-tree repository/PG/UI/image checks, remote
gameplay acceptance and subsequent deployment capture cleanup.

No commit or push was made. The dirty tree and prior stage evidence were
preserved. Local free space was approximately 4.7 GiB at handoff.
