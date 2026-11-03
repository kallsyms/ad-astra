# Spawn override applicability and initial slice pair — 2026-10-27

This is a bounded source-consumer review, not a new native visual result.
`SpawnOverrideSlice` remains independently unverified. The accepted Council →
Hall → Council result concerns only the group hash, with slice 32 held.

The current Go field is now `SpawnGroupName`. Its previous name,
`SpawnPointName`, remains in frozen source IDs, runtime case IDs and original
evidence. All three renamed struct members retain the original JSON key through
an explicit tag. No retail field spelling was recovered: the better name follows
the native equality filter and the six-row authored Council/Hall candidate sets.
The rename changes neither the wire layout nor serving values.

## Exact native branch

The reviewed executable is the existing PS3 1.24 boot ELF, SHA256
`81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`.
Its patch provenance is
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
The [receipt](spawn-slice-native-receipt.json) hashes the original disassembly and
query outputs retained on epyc2/NAS. No emulator, guest memory, source or Ghidra
program was changed during this review. The read-only Ghidra query found
incomplete existing function boundaries; the findings below use original-byte
Capstone disassembly rather than those truncated decompilations.

1. `00c0849c` resolves the family-16 component. It copies component `+5d0/+5d4`
   (authority `+4c8/+4cc`) to its slice/group outputs at `00c08540..50`. It returns
   true only when the group differs from `811c9dc5` and the slice differs from
   `-1` (`00c08554..68`). An absent component returns false.
2. `003a9c00..38` reads that pair and compares its slice with the current slice.
   `0014dce4` reads manager `+110c`; `000dfa98` returns whether two u32 values
   differ. A valid equal-slice override retains its group. An absent/disabled or
   unequal-slice override instead reads the per-player group at `+580`
   (`003a9c3c..50`).
3. An empty selected group skips the named-group path. Otherwise `003a9c70..8c`
   constructs an iterator and passes **only the group hash** to `00c16b04`.
   The slice is not passed as a table index. Mode 2 compares the iterator's hash
   with each point row's `+20` group key at `00c168c0..dc`.
4. `00c16468` advances through the registered table collection and each table's
   row count; `00c16740` resolves its current 48-byte row. Candidate fitness
   (`00216a20`) and the normal safety check (`003a8c50`) remain active. A nonempty
   named group with no acceptable point suppresses the generic fallback in this
   branch (`003a9d60..78`); it is unsafe to invent a group.

The fallback is per-player mutable state, not a universal activity-default hash.
`003a8740` resolves the same player data through `0071d75c` and writes `+580`.
Its sole direct call is the argument-forwarding script adapter `002fbe70`.
`003abcd8..3c` independently clears the local player's value to `811c9dc5`.
The exact authored script/initial value of this state in a new Council admission
was not qualified. A mismatch therefore does not predict a particular Bridge,
Council or other landing merely from these bytes.

## Table scope and experiment decision

The accepted raid binding remains registered placement `810b06ff` argument
`808003de` at `a0`, pointing at table `810b0724` (`80800701`, 45 rows). Its raw
bytes are independently preserved in `tools/tests/fixtures/crota-spawn-points.json`.

The older destination-map export
`captures/ps3/analysis/20261008-strike-inventory/map-80d6e002-spawns.json`
separately maps Moon map 4 / full slice 32 to one nonempty base table
`80d6f19b` (28 rows) and five resource bindings to the empty table `80d77385`.
Those are package membership observations; they do not establish which layers
the current raid registered. They supply no second independently selectable
table through this field. This is not a claim that only one table can exist.

No blind slice-mismatch or `32 → -1` trial is proposed. The source role is an
eligibility guard for a group override in the current slice. A later independent
visual contrast needs a qualified per-player fallback value and a safe ordinary
admission, with the group hash held. The current source closure does not prove
that native visual contrast.

## S01 pair: immediate next consumer boundary

The exact bootstrap reads global native `+54/+58` at `00352678/7c`, corresponding
to current Go `GlobalActivityState.InsertionPoint` and `SpawnHash`. It can replace
the pair from controller `+368`, or from the launch-intent getters `00c07a04` /
`00c07a68`, before calling `00352138` with transition mode 2. The setter stores
the chosen index at controller `+130` (`00352294`) and the key at `+134`
(`003522dc..e0`). This confirms their paired baseline role; the emitted S01 pair
is not always the effective pair after local overrides.

The prior hardware/native runs in `notes/global-activity-state.md` independently
qualify the index reaching resource selection/loading. This review does not
transplant those historical results into a current isolated visual contrast.
The downstream hash binding into actual spawn selection, any connection to
per-player `+580`, and the applicable current admission are still open. The pair
must remain distinct from F16 override eligibility, F16 group selection, S0B
Goal/Current, and content table identity. No S01 rename or packet mutation is
made on the strength of the field names.
