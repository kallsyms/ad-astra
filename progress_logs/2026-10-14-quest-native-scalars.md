# Quest scalar and computed flag source research, October 14

Finite read-only analysis used pristine PS3 1.24 ELF SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.
The existing Ghidra project matched that executable hash. Headless exports used
`-readOnly -noanalysis`; temporary decompiler normalization was discarded.
No emulator, controller, runtime memory or database mutation occurred.

The durable
[`native-contract.json`](../captures/ps3/analysis/20261014-quest-native-scalars/native-contract.json)
records the explicit native zero initializer, generic scalar assignment and
merged-state consumers, all 24 package-checked parent scalar/source-slot joins,
and the existing hardware ordinal-stage/terminal-minus-one observations.
The adjacent parent runtime flag is deliberately unnamed: completion,
abandonment and reacquisition semantics were not recovered. Native zero
initialization does not authorize backfilling an existing unknown baseline.

A separate bounded extension found the missing level flag producer in active
`80a60da5 / 80801779`, package `ps3_investment_globals_0130_4`. Native unlock
source8 floors each owned progression rank and enables non-sentinel flags in
the preceding ordered steps. The
[`computed proof`](../captures/ps3/analysis/20261014-quest-native-scalars/computed-flag-proof.json)
pins its instructions and table hash. The
[`complete export`](../captures/ps3/analysis/20261014-quest-native-scalars/progression-flags.json)
contains 191 rules for 148 flags across 80 of the 246 definitions.
`tools/package_progression_flags.py` reproduces it and preserves all producer
alternatives. Multiple producers combine with OR.

Character-level runtime117/public1716568313 supplies flags2564/2565/2566 at
ranks37/38/39, flags2567/2568/2569 at ranks4/40/5, and flag2540 at rank15.
Its 40 package XP steps exactly match the independently sourced embedded
character-level curve. These are computed rank predicates, with no history
grant. Flags435 and2511 are absent from this producer table and remain open.
All 89 available standard hardware summary snapshots have empty runtime flag
vectors; 23 selected snapshots with present sparse vectors are also empty.
Those negative observations are qualified in the computed proof.

The generic export also qualifies runtime flag2551 as character-level rank25
(definition117, ordered step24, source step offset`0x5f30`). Here117 is the
progression **definition index**, distinct from persistent source slot5.
The normalized read-only export independently confirmed `00c46818` floors the
rank float; `00c34478` uses that same helper to compare rebuilt ranks against
cached ranks. This does not change the unknown status of flags435 and2511.
