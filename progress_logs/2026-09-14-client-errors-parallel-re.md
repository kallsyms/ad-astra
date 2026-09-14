# 2026-09-14 parallel client-error investigation

The user requested GPT-5.6 Sol / high subagents to trace the complete numeric
client-error catalog, then clarified that static agents can run in parallel;
only live experiments need serialization.

Three Sol/high agents traced activity-slot states, controller predicates, and
session/public-transition failures concurrently. Root traced direct startup,
content, profile, and departure transitions, audited the remaining dialog
slots, reviewed findings, and integrated the annotations into the offline
catalog tool. Headless Ghidra's project lock still required serializing project
opens, while raw pristine-ELF disassembly and report work continued in parallel.
No emulator or server was started, no client patch was made, and no persistent
Ghidra project edits were saved.

## Inputs and reproducibility

The pristine PS3 1.24 input is the same ELF used by the first catalog pass:
SHA256 `e7f100b38bbaf6c23f71b390fdb103d31b427187c38dcfbd47e09c94c4a44206`.
Local Ghidra output and exploratory disassembly remain ignored under
`.d1/runlogs/client-errors-root-20260914/`; they are not durable evidence
anchors. Relevant addresses, predicate expressions, and diagnostic table
contents are preserved in the tracked family notes and JSON files.

The root pass used direct-branch scans for `0x00355d54`, `0x00356494`, and
`0x003564bc`, then reviewed caller register flow. The true subsystem mapper
entry is `0x00535cc8`, not the old Ghidra label at its second instruction
`0x00535ccc`; this correction recovered the direct callers at `0x00362238`
and `0x003684bc`. The two normal/error wrappers likewise start at
`0x00356494` and `0x003564bc`, not neighboring epilogue instructions.

Configuration-download diagnostic strings at `0x013c47c0` provide unusually
clear meanings: Termite = missing URL, Toad = HTTP 404, Turkey = GUID
mismatch, Turtle = signature failure. Nightingale covers the other download
results and an additional configuration-dialog failure path.

A broad immediate-value scan also produced false matches that were rejected:
serialization methods return values matching some error numbers, and
`0x115..0x117` appear as assertion source-line arguments. Numeric equality
alone was not used to claim an error producer.

The root direct-transition review was checked independently by the activity
agent. It caught a threshold wording issue: Rabbit fires at elapsed **at
least** 10000 timer units, not strictly greater. The condition and JSON were
corrected before integration.

## Durable results

- `notes/client-error-codes.md`: entry point, evidence limits, useful diagnoses.
- `notes/client-errors-activity-slots.md`: 30 slot states, 120 table mappings,
  plus six launch/matchmaking specials.
- `notes/client-errors-controller.md`: all 38 default predicates and incoming
  character-data failure results.
- `notes/client-errors-session-public.md`: replicated reason provenance,
  public-transition phases, and Mantis's prerequisite-mask condition.
- `notes/client-errors-startup-transitions.md`: content and direct transitions.
- `tools/data/client_error_re/`: per-family annotations with confidence and
  native evidence. This supersedes the first pass's partial monolithic file.

The string-name parser now recognizes `search for` and bare `search` as well
as `searching for`. This recovers 20 names, including Newt, Mongoose, Oyster,
Canary, Cat, Cattle, Walrus, and the Whale-through-Banjo group. The catalog now
has **238 named codes**, with **284 total numeric slots**. No package assets
or full dialog strings were added to the repository.

The tool validates family annotation schemas, combines independent findings
for the same code, displays confidence in lookup output, and exposes a
`coverage` report. Its summary uses the strongest annotation per code; this
is explicitly not a count of fully understood root causes. For example, the
route carrying Bee's reason 7 is proven while the meaning of reason 7 is
still unresolved.

The final authentication follow-up recovered the SignOn producer chain:
`0x0028e2c4` (HTTP completion) / `0x0028dbd4` (payload parser) /
`0x0028d8f8` (decoded failure reason) -> state-2 handler `0x00c62b40` ->
manager conversion `0x00c61528` -> UI mapper `0x00535cc8`. Root independently
checked the HTTP branch: 500 sets raw result 11 (Tapir), 503/509 set retry
result 4, and payload-parser false sets raw result 6 (Squirrel).

Root also checked the Porpoise producer in pristine assembly. The ordinal
check is specifically on descriptor state 3 with incoming flag bit 0 clear;
the flag-set branch installs data and stores the ordinal without the same
increment check. This guard was sent back to the controller agent for the
final annotation, avoiding an overbroad claim about every incoming update.

## Final validation

Regenerated `tools/data/client_errors_124.json` from the pinned pristine ELF
and the same local package extracts as the first catalog pass. Every one of
284 slots has an annotation. The strongest-annotation report is 226 proven,
13 inferred, and 45 unresolved; these categories include internal reasons,
defensive/unreachable branches, and proven routes with unresolved deeper
semantics, so they are not a count of fully explained root causes.

`python3 -m unittest discover -s tools/tests -p test_client_error_catalog.py`
passes all **10 tests**, including family-source/catalog consistency,
confidence reporting, name wording variants, duplicate names, malformed data,
and safe trace filtering. Regenerated the reduced Cockatoo/Olive JSONL from
the tracked native hits and checked both original names, stage 25, and LR
`0x0035fa80` are preserved. `git diff --check` passes. No Go behavior changed.
