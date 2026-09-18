# 2026-09-18: authored late controller phases and reconstructed end index

This implements the inference established in
[controller phase boundaries](2026-09-18-devils-lair-controller-phase-boundary.md).
It supersedes the older `postgameControllerSerial=5` preservation choice without
claiming a captured Sepiks ending. No live emulator controls were used.

## End index

`devilsLairPostgamePhaseIndex` derives the count from distinct, contiguous
phase00..phase07 prefixes on package-bound global family32 objectives. It checks
the registry, objective schemas, global placement and naming; missing/gapped
lists fail closed. Tests compare these eight phases against the independently
extracted family60 authored phase list, then decode the actual Restoration and
Warmind countdown/results records demonstrating end-index=phase-count with
empty phase hash and map field=-1.

`buildDevilsLairPostgameBody(stage)` no longer accepts a caller-invented index.
It derives8; the underlying writer rejects any other end index, including5.
Its remaining106-bit prefix follows the captured completed-story pattern and
its tail remains the validated strike admission baseline, as before. This tail
is not claimed to be the native Sepiks final state.

The integration replaces the numeric script serial with persisted semantic
`postgameControllerPhase="complete"`, written with the owned boss completion.
The projector requires this marker; Go owns the package-derived wire index.
This does not migrate a completed old instance carrying only the former serial.

## Late active phases

[Exact placement evidence](devils-lair-20260918-evidence/late-controller-placements.json)
retains the package object tags, hashes, phase hashes and non-global placement
rows. Object80cb930d places both phase05 and phase06 in map bubble21. The same
mapping is corroborated before the capture boundary: phase00 object80cb9307
maps to20, phase01/03 object80cb8f44 to19, phase04 object80cb9d23 to2; these
match native controller field5. Warmind's analogous6/11/9 values also match its
phase scene map indices. This is stronger evidence than guessing a map slot
from a network generation or assuming the player's current slot is the target.

| Owned objective command | Authored objective | Controller phase/hash/map |
| --- | --- | --- |
| activate/reach_lair | phase05m1, Find Sepiks Prime | 5 /45bc13ab /21 |
| activate/sepiks_guards | phase05m2, Decimate the Fallen | 5 /45bc13ab /21 |
| activate/sepiks | phase06m1, Destroy Sepiks Prime | 6 /45bc13a8 /21 |

Command IDs carry the existing `devils_lair_` prefix. The helper resolves their
exact named objectives from the current Lair catalog. It retains the captured
Walker8735 controller's bits106..340 and changes only the typed active-phase
prefix (root0=3, root1=-1, root2=true, phase index/hash/map). The source is the
already minimized, validated89-byte Walker effect. Missing/wrong controller
layout, phase or source fails before publication. An exact native regression
reconstructs phase04/hash45bc13aa/map2 and compares every bit except the intended
reset=false. Late effects contain only global controller16:3, no player or NPC
sensed state. Identity and final clock remain the normal projection's job.

There is no inferred phase07 activation: its authored objective has empty
localized text and no captured trigger/order. After the boss clears, the end
controller goes directly to the inferred phase-count sentinel8. No native
Lair checkpoint baseline, controller-tail semantics, or full strike ending is
proved by these builders. Existing checkpoint support remains separate.

## Integration and verification

Apply the small
[integration patch](devils-lair-20260918-evidence/controller-phase-integration.patch)
after cherry-picking this commit. It modifies only the relevant hunks in the
root's newer projector/game/test files: persists the completion marker, derives
the postgame index, and includes the late controller beside the owned objective
in the existing preflighted effect batch. The patch passed `git apply --check`
on current root; this branch deliberately does not overwrite those newer files.

Focused tests cover native prefix equivalence, opaque-tail preservation,
phase-count derivation, package placement matches, unsupported layouts and
indices, unrelated command exclusion, and absence of a fabricated phase07.
Static source provenance is unchanged: schema808008a3 root011ce8e8, analysis ELF
SHA256 `c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`,
manifest `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Package placement decoding uses array808005e9 at object+0x1c with24-byte rows,
map index at row+0 and phase hash at row+4. Raw game tags are not committed.
