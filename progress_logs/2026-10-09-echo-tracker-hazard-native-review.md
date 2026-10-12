# 2026-10-09 Echo Tracker hazard native review

Resumed the bounded Echo9 review after the daemon interruption, retaining the
earlier floor binding, failed readers, native exports and static package
artifacts. No surviving headless Ghidra process remained. Subsequent exports
used the existing Destiny project with `pyghidraRun --headless`, `-readOnly`,
`-noanalysis`; changes were discarded and the lease was released afterward.

The native trial used the ELF identified by
[the existing trial patch manifest](patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json).
Decoder ELF c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8
provided type metadata and code bytes. Every retained native span was checked
against the trial patch ranges; none overlaps a patch. The code/descriptor
claims are bounded to this relationship, rather than an assumed universal
client build.

The new [baseline contract](../captures/ps3/analysis/20261009-echo-initial-harpy-review/tracker-hazard-baseline-contract.json)
preserves30 code/table/OPD spans,11 complete type descriptors,87 reset-only
Family30 records from three S05 bodies, three canonical player C12 bodies,
and the owner’s exact null-source/operation0 read. Independent framing,
record-bit hashes, canonical C12 consumption/zero padding, package initializer
extent and prior artifact hash checks passed. The earlier100322-byte
initial cleanup/floor contract remains unchanged.

Recovered explicit runtime registration for Family30 and the added
8080061a contact component through the separate0028f300 registry bootstrap
bank; GUID/TOC correspondence alone was not used as method proof. Family30
validates its source before operation: a null source exits without create or
remove. The constructor’s operation−1 and the owner’s reset-state operation0
were retained separately after the live read corrected the initial default
assumption.

All31 authored kill primitives have exact12-byte80800449 initializers with
value0 at+8. The contact constructor copies this to runtime+20, registration
adds the component’s intrusive node to manager01c177b0, and the contact
callback queues empty message80800f3f for a validated active AI/player unit.
The nonzero alternative branch is retained without an interpretation.

A final bounded003b5400/003c5958 receiver-candidate export established only a
living-unit callback setting flag+5dd bit3. It did not establish an80800f3f
message association or the flag’s consumer. This candidate remains explicitly
unjoined. A TOC-load search false positive and incorrect callback-order
inference were rejected; neither became a semantic claim.

The review stopped at that receiver boundary. Current contact-manager
membership, actual contact and retail radial-sector lifecycle are not proved.
The observed player terminal positions do not establish a deep fall, and
numeric1165 remains unnamed. No live runtime control or state writes were
performed. Root subsequently authorized Venus to prepare a separately
isolated, single exact kv80 Family30 removal diagnostic for independent
publication-byte review; that experiment and any result are outside this
baseline proof.

The owner subsequently captured only the guarded16-byte manager root,
without following nodes. The new
[class/root addendum](../captures/ps3/analysis/20261009-echo-initial-harpy-review/message-class-and-manager-root-addendum.json)
retains this nonempty head/tail snapshot and the exact01aaf6b0/83f5f403 static
class-object/GUID pair, completing the typed message identity. It does not
complete the receiver, source-volume or current contact membership join.

## Default volume lifetime and source-binding addendum

Root authorized a bounded F58 creation/removal and map-volume constructor
export while Venus prepared the isolated kv80 diagnostic. Three short
read-only/noanalysis batches retained exact function bounds; the initial tiny
Ghidra bodies were corrected against native instructions without saving the
project. All owned headless processes exited and the lease was released.

The new [default-lifetime contract](../captures/ps3/analysis/20261009-echo-initial-harpy-review/tracker-volume-default-lifetime.json)
joins runtime80800937 through its class/GUID pair, TOC load, actual bootstrap
store, method registry and OPDs. Context setup00158f30 selects matching rows,
retains their F58 contexts and invokes entity creation when row+128 is nonzero.
All35 Tracker rows select context25 and have creation byte1, including all31
kill-primitive templates. Creation is idempotent while a retained entity exists;
removal clears both retained handle words. This explains why a null F30 source
does not establish inactive authored volumes. It does not prove each current
allocation or recover the containing high-level callback schedule.

All29 F30 configurations lacked an authored initial-state block and contained
only their own encoded F30 references. A bounded421-resource cached Tracker
prefix scan found no additional encoded F30 references. Source80feaa57 is a
Havok packfile; the shape initializer's leading32 is its linked-initializer
offset. No additional authored controller→volume source or boss-rotation
schedule was recovered. The repeated-guide check retained conflicting initial
boss timing, and neither guide supplied a sector activation schedule.

[Offline validation](../captures/ps3/analysis/20261009-echo-initial-harpy-review/tracker-volume-default-lifetime-validation.json)
checked15 retained native spans, two complete type descriptors, eight method
rows/OPDs, all35 creation bytes and29 F30 configurations, the bounded cache
inventory and absence of overlap with trial patches. Current understanding is
recorded in [the hazard note](../notes/echo-tracker-hazards.md). Prior baseline
and authored containment artifacts remain byte-identical. No production,
mission, controller or runtime writes were made in this lane. Venus's fresh
single-volume removal experiment remains a separate causal test.
