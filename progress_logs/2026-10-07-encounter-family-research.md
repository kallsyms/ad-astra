# Encounter family and pattern coverage — 2026-10-07

Investigated whether `notes/static-encounter-reconstruction.md` is a complete
catalogue. It is not: some families were omitted despite existing server
support, and supported controller relationships cover only part of the
installed component/pattern graph. No server behavior, emulator configuration
or mission state was changed in this pass.

## Package survey

Used the registered Crota extracts already validated during the raid work:
`/home/nickgregory/d1-crota-end-20261006/tags` and scenario catalog `8108e004`.
A local ignored copy was used for repeatable analysis. There are2,596 extracted
tags, including 11 pattern tags and 109 distinct most-derived component classes.
These are the available extracts, not all installed content. The family count
preserves object-table occurrences; shared globals repeat and must not be
mistaken for distinct runtime sensors.

The workflow note omitted family 5 sequences, 6 cinematics, 37 passengers and 40
performances, already described in `notes/package-sensor-state.md` and existing
typed codecs. Crota itself contains families 5 and 40. Family 59 has scoped names
for objectives, crystal/barriers and compound assemblies, but no accepted
sensor bindings in this catalog; its exact meaning remains unresolved.

Recovered and added these structural relationships to the research exporter:

- Performance component `808003c0` has a resource reference at descriptor +0x44.
  Config `8108e095` binds its performance controller to `f72adf7f:1:34`. This does
  not decode task/state graphs or the two-hash argument semantics.
- Pattern containers `80802157`,8080286a and `808024cf` have child `808007d2` lists at
  payload +0x0c; +08; and +14/+20/+2c respectively. Keep lists separate and keep
  `unresolved: true`: target selection, repetition, timing and list ordering
  were not recovered. This follows typed arrays, not arbitrary aligned words.
- Darkness `8108e111` now exposes 19 action nodes and dependencies on both
  movement/sprint effect entities `8108e114`/8108e115. Previously its entire
  contents were hidden behind one unsupported action. Bridge `8108e544` and
  lantern `810b0135` independently exercise the nested container layout.
- Relic component `8109635c`/80802b8f contains a typed relative binding at root +0x38.
  Binding `808026da` has an unknown word followed by the explicit pattern tag at
  +04, reaching `810963c1` and its already-decoded countdown rate switches. The
  two component identifiers at root +0x30/+34 remain unnamed. A different binding
  schema remains opaque and must not be followed as the same layout.

With these containers exposed, the visible action/predicate schema count rises
from 12 to 15. Six remain fully or partially unresolved:80802157,8080286a,
808024cf,8080292c,8080247d and `80802761`. Diagnostic expressions in the package
show Darkness/light comparisons and clamped variable updates; the expression
VM and variable binding are not decoded. The identifier `8b87fa8a` appears in
relic action `8109640f` and binding `8109635c`, but matching identifiers alone does
not prove the event is equip/pickup or establish a server timer.

Durable survey and decoded examples:
`captures/ps3/analysis/20261007-encounter-families/package-survey.json`.
Small independent package fixtures, including hashes, were added to
`tools/tests/fixtures/encounter-patterns.json`.

## Ghidra investigation and limits

No Ghidra MCP instance was running. Used the existing headless project in
read-only mode, with isolated Java scripts to avoid the tools-directory OSGi
loading failure. Program metadata reports `EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`,
PowerPC big-endian. This is the existing analyzed ELF, not the distinct
hardware-original `e7f100…` ELF cited by some earlier evidence. No patch was
created or applied. Analysis normalization was discarded on close.

Confirmed action dispatcher `00285e78` reads registry `01aa4838`, searches 44-byte
records by payload class and calls action object vtable +0x04. A registry flag
selects an alternate path that partitions targets and may queue work through
002137e8. The exact target-bitset semantics were not assigned. Registry
initialization `00286184` resets the pointer and capacity fields. The known
80802afd dispatch resolves through OPD `0185d720` → code `00e62a80` →005dd204;
its vtable entry is `013ecb80`. This reinforces the need to distinguish OPD
addresses from actual code and recover registration before naming a payload.

Scalar and literal searches for the newly exposed schema IDs did not resolve
their native registrations. Nearby action consumers `005dcff4`/005dd35c/005dd6a0
were inspected with read-only register-save normalization, but no reliable
class-to-consumer mapping was established for them. They were not used to
invent meanings for the new containers. In particular, identifier coincidence
and structurally compatible native functions are insufficient evidence.

Useful next targets: resolve those action registrations; decode expression
bytecode/variables; trace identifier event bindings and parent components;
recover placement overlays, performance task invocation, contact callbacks
and damage/death gates. The current family list is a guide to known mechanisms,
not a completeness criterion for rebuilding a raid.

## Validation

Behavioral fixture tests check nested Darkness dependencies, malformed nested
arrays, the relic-to-timer-pattern link, and refusal to traverse an unknown
binding schema. All 25 tests passed across `test_package_encounter_graph`,
`test_package_map_approaches`, `test_package_sensor_catalog`, and
`test_package_tag_blocks`. Python compilation and `git diff --check` passed.

A full export with roots `8109635c` and `8108e111`, depth 4, and scenario
`8108e004` completed: 475 controllers, 943 definitions, and 211 unresolved
references. Unresolved references remain explicit; the graph is not complete.
No emulator validation was needed for this offline extraction change.
