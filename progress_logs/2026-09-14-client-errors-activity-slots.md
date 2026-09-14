# 2026-09-14 client activity-slot error-state RE

Static PS3 1.24 reverse engineering traced every catalog mapping whose source
is `activity_slot_state` from translator table entry back into the activity-slot
manager. No emulator or server was started and no executable/project mutation
was made.

## Inputs and method

- Pristine ELF:
  `.d1/ps3-dump-update/NPUB31202/USRDIR/EBOOT.elf`
- Verified SHA-256:
  `e7f100b38bbaf6c23f71b390fdb103d31b427187c38dcfbd47e09c94c4a44206`
- Existing Ghidra process: `EBOOT.1.24.elf`, used read-only with
  `GhidraDecompileFunction.java` and `-noanalysis`.
- Pristine-byte assembly: `uv run --with capstone tools/disasm_ppc_elf.py`.
- An executable-wide Capstone scan enumerated direct `stw` instructions with
  displacement `+0x4e0`. Indirect writes through the field pointer computed in
  dispatcher `0x0033aba4` were then checked in assembly.
- Jump tables at `0x012f47d0`, `0x012f4800`, `0x012f4830`, and `0x012f4860`
  were read directly from the pristine ELF to recover manager-mode cases that
  Ghidra had summarized as single-destination switches.

Local ignored working output is under
`.d1/runlogs/client-errors-activity-slots-20260914/`, including decompilations
and pristine-ELF assembly for the state handlers and upstream predicates.

## Results

The translator at `0x0035dd14` supplies 120 mappings across four tables for
states 9 through 38. Because codes `0x04d`, `0x0be`, and `0x0e5` each repeat
for states 9, 37, and 38, the family contains 114 unique numeric error codes.

Concrete producer predicates were recovered for states 12 through 14 and 17
through 36. State 14 is a defensive state-2 initializer failure branch, but its
callee `0x0048dddc` unconditionally returns success in v1.24, making the branch
statically unreachable. States 37 and 38 are two distinct 120-second
activity-client watchdogs over flags/timestamps `+0x18/+0x1c` and
`+0x20/+0x30`; the exact predicates are proven, while the callback-owned flags'
higher-level names remain unresolved.

No native producer was recovered for states 9, 10, 11, 15, or 16. The writer
audit covered the slot-manager initialization/event/state functions
`0x00334d78..0x0033ae80`, every direct executable store at displacement
`+0x4e0`, and dispatcher-indirect stores through its computed state pointer.
These five states are therefore recorded as reserved/unresolved rather than
assigned semantics from animal names.

The durable outputs are:

- `tools/data/client_error_re/activity_slots.json`: 114 code keys and 120
  per-variant entries with `meaning`, `evidence`, and `confidence`.
- `notes/client-errors-activity-slots.md`: producer model, all state meanings,
  all four code variants, and explicit gaps.

## Validation

`jq empty` accepts the JSON. Mechanical checks report 114 keys, 120 list
entries, and confidence totals of 92 proven, 8 inferred, and 20 unresolved
per-code variants. The four variants for each state match the source catalog
tables, including the repeated state-37/state-38 codes.


## Addendum: uncertainty wording and six related errors

A review correction narrows the no-writer conclusion for states 9, 10, 11, 15,
and 16. The audited slot subsystem, direct `+0x4e0` stores, and known dispatcher
indirect form yielded no writer, but a computed or aliased writer elsewhere may
evade those scans. Their reachability is unresolved; "reserved" is only a
possibility, not a recovered fact. State 36 retains the prior live Baboon
confirmation from `progress_logs/2026-08-11-patrol-plains-oasis-server-driven.md`,
run 317.

A follow-up audited Apple (`0x014`), Apricot (`0x015`), Avocado (`0x016`),
Salmon (`0x075`), Sardine (`0x0e3`), and Scorpion (`0x10a`). Apple is the
unsupported selected-account entry-state branch in world-controller worker
`0x00370020`; its direct report is at `0x003702ac..0x003702b8`. Apricot is the
domain-1 fallback at `0x0036f844..0x0036f860` after the returned embedded
activity object passes raw helper `0x00340d50` (`value >= 4`). Avocado has two
parallel cached identifier-resolution failures at `0x0036f5d8..0x0036f62c`
and `0x0036f8f4..0x0036f944`.

The three named session-bank tail codes are not in the 11-entry tables at
`0x012f9ca0`, `0x012f9ccc`, or `0x012f9cf8`. An executable-wide exact-`li`
scan and the direct error-funnel scan found no producer. Their triggers and
reachability remain unresolved, with computed/table-mediated use outside the
audited paths explicitly unexcluded. Results are in
`tools/data/client_error_re/activity_specials.json`.

Correction to the first six-code addendum: Apple is specifically the
activity-start-status outcome fallback, not a generic selected-account entry
state. Apricot tests goal member 0 (`world-controller-goal-data`) status read by
`0x00340c08(0)` at worker entry; `0x00340d50` is the exact `status >= 4` gate.
The durable note and JSON use these corrected types.
