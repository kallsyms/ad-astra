# Typed Family11 music authority — 2026-10-22

Implemented shared typed Family11 authority, source-qualified commands and
selected-writer observations for the five newer strike controllers. Final17
focused tests/subcases pass. This pass changes no mission trigger policy and
adds no parallel Family5 producer.

The independent [native contract](../shared-f11-native/native-contract.json)
and [schema export](../shared-f11-native/authority-schema.json) pin the original
1.24 ELF, patch manifest, exact descriptor/header bytes, native consumer code
hashes and limitations. The [asset specification](../shared-f11-audio/controller-runtime-spec.json)
pins five block-verified configurations and their authored parameter tables.
[Input hashes](input-hashes.json) freeze the sources used here. Source/bank
reconstruction remains distinct from mission timing and acoustic acceptance.

## Shared API

```
primaryMusicCommand(registry, name, arguments...) (storySensorCommand, error)
stoppedMusicInitialCommands(scene, registry, names...) ([]storySensorCommand, error)
```

Both use the embedded `content/music_controllers.json` source bindings. The
command helper validates the exact configured argument count, every declared
choice bit, controller name/index, Family11/schema80803116, primary resource
ownership and absence of sensed authority. It copies the caller's argument
slice. Unknown controllers, independent F5 names, empty/wrong-sized vectors
and undeclared masks are errors. Constructor commands explicitly zero every
configured argument and rely on the ordinary retained scene-initialization
path to preserve already-owned state.

Current configured controllers each have one argument:

| Catalog | Controller | Allowed choice mask |
| --- | --- | --- |
| Blighted Chalice |0234f6c3:11:10 music|63|
| Echo Chamber |de6a20d5:11:11 ms_music|63|
| FALLEN SABER |43d0e587:11:45 music|1023|
| Sunless Cell |822c64ec:11:16 ms_pandora|1023|
| Shield Brothers |d1edbe7a:11:18 ms_overlord|8191|

`MusicSensorState` encodes a mandatory two-bit count plus one to three mandatory
unsigned32-bit argument words, with the ordinary reset/body envelope. There is
no lifecycle enum, sequence marker, StartTick or server playback clock. The
native consumer reads configured argument slots regardless of received count;
empty vectors cannot reliably clear retained backing storage. The safe stop
for all current controllers is explicit `[0]`. Serialization rejects empty
and oversized vectors, while the helper additionally enforces configured arity.

Allowed bits permit authored choices; the native predicate/highest-admitted
selector determines a row. Already admitted allowed bits can retain predicate
admission. The comparison is the audio DESCRIPTOR RESOURCE HANDLE, not the
Wwise bank hash or media identity. Changing rows that share the descriptor
updates its Switch/named parameters on the retained playing handle. Different
descriptors release/start even if banks or WAVs alias. Native row active-State
flags, transitions, music timelines and release behavior remain client-owned.
No sparse merge or clock rebinding is introduced in the projector.

## Reset and observation boundaries

Complete music commands join the existing full-authority reset policy. This is
supported by the same-ELF, family-independent dispatcher
[disassembly](../../../captures/ps3/analysis/sensor-catalog-20260917/native-reset-excerpts.txt):
001df7c4 reads the resource's auth schema, and001df820–830 redirects a non-reset
first authority for an initial_pending sensor to throwaway storage. There is
no Family11 special case. This is a common dispatch inference, not a newly
observed retail F11 envelope. Schema reset reconstructs the authority buffer;
it does not reset the separate native playing handle. The recovered descriptor
comparison still controls continuity. Sparse other families keep their policy.

The shared test recorder exposes `MusicMark()` and `MusicObservations()` with
separate `retailPresentationMusicObservation` values containing Role, At,
Header, Key, State.Arguments and Refresh. Existing F5 Mark/Observations remain
separate and unchanged. `readMusicSensorRecord` is test-only. Constructor-only
records are absent observations; a historical body with count zero remains
`[]`, never an explicit stop `[0]`. Observational vectors are copied before
returning them. Runtime exports must not reinterpret a F11 vector as an F5
marker/clock or infer audible playback from delivery.

## Verification and handoff

The independent schema fixture is copied into
`v2/internal/bap/testdata/music-family11-schema.json`, preserving ELF identity,
field types, presence flags and the raw capacity3/stride4 array wrapper. Tests
check its actual widths/nesting against unsigned boundary vectors, malformed
record extents, explicit zero versus unsafe empty, and mask/arity/source/lease
negatives. Cold initialization preserves an existing nonzero vector on reentry.

Real registered session admission, normal projector, selected writer and refresh
exercise complete F11 publications with required reset and no fabricated clock.
A failed write retains the exact frozen vector across later-clock retry; an
already delivered intent does not replay. An explicit stop survives a full
reset snapshot. The new observation recorder is exercised through the real
successful writer and refresh path. These are offline protocol/runtime checks,
not a native audio player or inferred timeline simulator.

[Final log](codec-recorder-tests.jsonl.gz) passes17 tests/subcases, including
existing complete-authority/publication controls. Earlier layout2, publication10
and reset16 stages remain archived as executed; [validation](validation.json)
contains exact commands/results. The initial layout-only test allowed schema
count zero; native consumer proof correctly tightened production serialization
before integration. [Source receipt](source-receipt.json) and
[implementation patch](implementation.patch) pin the final files. Scratch:
`a3950x:/tmp/d1-shared-f11-codec-20261022`.

Sync the eight files in the source receipt; shared Go changes are limited to
mission_sensor_state.go and retail_presentation_harness_test.go. No guardian
merge, general schema scanner, live emulator or unrelated mission edits were
needed. Root owns final combined build/tests/staticcheck and mission-owner
integration. No RPCS3, commit or push.
