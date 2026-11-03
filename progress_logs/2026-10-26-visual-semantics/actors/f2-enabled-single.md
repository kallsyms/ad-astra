# Fixed-actor Enabled contrast, 2026-10-27

This trial separates allocation from the behavior of an already allocated
actor. In the qualified Refinery Shank route, Enabled permits allocation;
setting it false at the same generation leaves the existing actor visible and
firing. This is a scoped fixed-actor result, not a universal despawn, visibility,
AI, or death flag.

The disclosed setup publishes the ordinary two source parents and eight fixed
controllers, preserving their source order and Restart instructions while
overriding all eight Enabled values to false. Actual C06 acknowledges generation
1 for every controller. All eight remain unbound through four coupled samples.
Only source 28 is then enabled. It allocates actor handle `17f58007`, entity owner
`20fb804e`, approaches the measured room, and appears as the lone firing Shank.
The native unit list, source headers, controller handles, and player identity
are retained separately from the images.

Four samples per phase then observe true → false → true at generation 1.
The exact same actor and entity remain bound in all native brackets, and the
Shank remains visible and fires while false. The seven peers remain unbound.
Independent retained authority snapshots show unchanged parent and peer states;
the complete original S05 audit finds no incidental publication to those ten
source controllers after setup.

| Publication | Original frame | Sequence | Actual authority |
| --- | ---: | ---: | --- |
| Disclosed disabled setup | 1314 | 3773 | Eight actor records: generation 1, Enabled false |
| Cold enable | 1341 | 3996 | Source 28 Enabled true |
| Warm disable | 1445 | 4393 | Source 28 Enabled false |
| Warm restore | 1470 | 4601 | Source 28 Enabled true |
| Fixture Boolean restore | 1496 | 4811 | Source 28 Enabled false |

The four changes are actual 14-bit sparse records (`4980`, `4900`, `4980`,
`4900`): generation is omitted, authority reset is false, sensed state is
absent, and the two unknown enum values stay at zero. The probe's 45-bit
retained-state reconstruction is explicitly not their original wire witness.
The setup itself supplies the complete generation-1 authority.

The observer was aimed after cold allocation. The cold result therefore
qualifies an indirect allocation mechanism with rendered output; it is not a
pure same-camera visibility comparison. The warm controls retain the same
observer view. A few original frames contain rectangular bright render/capture
regions. All originals remain preserved; clean representatives in every phase
show the scoped behavior. No lighting meaning is inferred from those regions.

The original source actor states and the disclosed setup states are journaled
separately. The original game snapshot remains unchanged. The final actual
update restores the source Boolean to false; it does not force the retained
actor to disappear. Player limits were restored to 65/85, both owned processes
stopped, and the launcher returned to the unchanged original DB. There was no
earned mission completion or Generation/Restart experiment.

The sealed NAS bundle is
`a3950x:/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001/bundles/b7-single-shank-enabled001/`.
Its ledger covers 441 artifacts, including 16 original PNGs, the native
eight-controller brackets, 44 original C06 joins, five publication joins, the
closed trace, setup journals, and private build provenance.

- [Scoped manifest](f2-enabled-single-manifest.json)
- [Artifact hashes](f2-enabled-single-artifact-hashes.json)
- [Current native source identity](f2-enabled-current-source-identity.json)
- [Private build receipt](private-build-receipt-007.json)
- [Runtime case boundaries](runtime-semantic-cases.json)
