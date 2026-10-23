# Native Family 11 music contract — 2026-10-22

The five newer strike music controllers use component `808031e2`, initializer
`8080307e`, and authority schema `80803116`. The wire value is a complete vector
of at most three allowed-choice masks. It has no sequence marker, activation
clock or lifecycle enum. The [independent schema fixture](authority-schema.json)
preserves all field metadata and raw array headers from the original 1.24 ELF.

The [native contract](native-contract.json) pins exact function bytes, type
metadata, configuration/runtime offsets, decompilation and instruction evidence.
Constructor `00c8a078` zeroes a vector of the configured parameter count.
Authority callback `00c8a93c` copies all 16 native bytes and requests selection
recomputation. `00c8ead4` admits allowed choices through the shared native
predicate helper and selects the highest admitted bit. Parameter 0 indexes the
music row; further parameters update the same playing audio event.

The native filter reads each configured argument word even when the incoming
vector count is shorter. Production helpers must send the complete configured
vector. A safe one-parameter stop is `[0]`; an empty vector is not a proven stop.
Explicit zero clears admitted bits, selects row `-1`, and releases the existing
native playing handle. Repeating the same arguments does not restart audio.
Changing rows that share an audio descriptor updates its Switch while retaining
the playing handle. A different descriptor releases the old handle and starts
the new one. No server playback clock is required.

The configuration's row bitset at initializer `+54` controls active State.
Inactive-to-active uses group `+58` and value `+5c`; active-to-inactive uses that
group with native constant `2ca33bdb`. The five current definitions use group
`d72f1b3f` and active value `6277173e`. This differs from the older F5 bank's
secondary reset value and is client-owned.

The F11 and F5 paths create independent audio handles. No arbitration or duplicate
suppression between them was recovered. Per-mission branch/media evidence must
choose the intended owner before emitting both. Shared banks or parameter names
alone do not transfer a controller table between strikes.

All inspection used ELF SHA `c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`
with the recorded CA-only patch manifest. Headless Ghidra was read-only with
analysis disabled; temporary function normalization was discarded. No RPCS3,
live process or guest writes were used. The earlier broad nearby-function
search in `music-native-authority.log.gz` contains unrelated helpers; only the
bounded functions listed in the final contract support its conclusions.
