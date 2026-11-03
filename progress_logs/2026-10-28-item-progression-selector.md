# Item progression selector

Root review 205 accepts the received `TalentState.Progression` selector's scoped
effect on the Unwilling Upgrade editor. With XP held at 10,000, selector
232 → 214 → 232 changes a partial progress ring to a full ring with additional
green node markers, then restores the original presentation. The native source
evaluator gives ranks 3 → 8 → 3. No numeric rank label was displayed, and the
unchanged insufficient materials prevented a literal Select prompt or purchase
availability result. No purchase, switch or equip input was sent.

The sole preparation changed the existing owned item's XP[0] from 0 to 10,000
before baseline. Curve 214 comes from an installed Thunderlord definition and
is deliberately paired with held Unwilling identity/grid 338 for this diagnostic
control; this is not an authored retail tuple or earned XP claim.

Original target item frames 46/184/315/336 decode completely with the pristine
native schemas. Measured frames 184/315/336 differ only at `/4/0/3`, encoded
33000 → 32982 → 33000, and A2 exactly restores the complete 155-byte A body.
World frame 64 stays held. All five selected publications precede A. Seven DB
tables hold exactly across A-before, B-before, A2-before and final snapshots;
only session and resource-sequence records differ.

Both owned containers are stopped, all five baseline global hashes restored,
and the a7950x GPU handed back to presentation. The immutable archive is
`a3950x:/mnt/nas/srv/tmp/d1-visual-semantics-20261026/equipment/trial-026/talent-progression001`.
Its manifest SHA256 is
`4db3072c69eec6f90261ef521d38b6beb740372dec8792ff0242b116dfaae73c`;
all 121 files and 34,260,029 bytes were rehashed on NAS without discrepancies.

See the [owner result](2026-10-26-visual-semantics/equipment/eq-talent-progression-001-result.json),
[independent review](2026-10-26-visual-semantics/equipment/talent-progression-root-independent-review001.json),
and [compact receipt](2026-10-26-visual-semantics/equipment/re-talent-progression-001/compact-review-receipt001.json).
The field comment now identifies the XP-to-rank selector. Production values,
persistence and purchase behavior are unchanged. The private build passed two
focused checks and complete native-output decoding before runtime. Its actual
compiler is Go 1.26.3; a separate addendum preserves and corrects the original
receipt's confusion with the module's Go 1.22.2 directive.
