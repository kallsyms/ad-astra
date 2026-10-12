# Shadow requested Ketch admission audit — 2026-10-09

Reviewed the two native Requested56/f307194c/State2 reports from Moon's
ordinary 305 trial, without changing server source or the active emulator.
The runtime is `3dbf9ac86cb88e4fb647cce8a43382fa9c6ad6172037c510632295b7ae893076`,
source `eb83a2406fd34e27e22b33c627a054f527f957ce86b25bb32378f10781fc6180`.

The server accepted both requests and replicated target 56 with group 0/count 1,
Ready=false, while retaining Current64 Ready=true. All 69 archived S0b/S02
responses decoded completely, with correct body lengths and zero padding errors.
The selected world tick replies are byte-identical 100ms states. The independent
successful 64 control began with its target Ready=false, then native State3 at
frame 1587 produced Ready=true at 1588; Current64 followed at 1931 and first local
authority b4046ff3 at 1940. Thus missing local 9f24395b authority before Current56
does not by itself establish a preload omission.

Two read-only Go audit tests overlaid the exact immutable active source and
passed in 0.806s. They decode eight preserved response bodies with the production
codecs, check the successful/readiness contrast, verify private destination 56
metadata, retain the primary's committed 64 scene on Requested56, and verify all
six authored lift-enable commands. The active C15/publication branch matches
current source; the later first-C03 combat identity field and initializer are
the only changes in that leaf. Two preliminary command invocations failed
before compilation because they used `-p2`; the corrected `-p 2` run passed.

Compact safe bodies, source hashes, exact check scope and remaining limits are
in [the independent review](../captures/rpcs3/analysis/20261009-shadow-admission-audit/review.json).
The test source and JSON check receipt are siblings. Moon's native evidence is
[upper-floor-death-and-admission.json](../captures/rpcs3/analysis/20261009-shadow-replay/upper-floor-death-and-admission.json).

No server admission defect is established by this bounded review. Ketch never
reports State3 or Current56 in the retained chronology. The native loader/boundary
condition and receiver collision remain unresolved; the navigation triples are
not qualified floors, and unnamed death subtype values must not be called fall
or impact causes. No readiness force, future-map authority, pose bypass, or
speculative device toggle was applied. Moon owns the separate native death and
receiver investigation.
