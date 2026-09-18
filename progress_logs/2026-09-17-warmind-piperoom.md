# Warmind pipe-room annotation and terminal audit

Read-only native audit used June16 primary connection13, frames57910..60910,
with existing full-schema decoder. Analysis ELF was
`.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`;
its TLS CA patch provenance is
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
No live emulator inputs, writes or process changes were performed.

The source table and limits are preserved in
`progress_logs/mission-player-state-20260917-evidence/warmind-piperoom-terminal.json`
and `notes/mission-player-interaction-state.md`. Parent approved the narrow
squad11 active-to-clear door policy explicitly as an intelligent mission
annotation for empirical validation, not as recovered retail script logic.
Warmind owner temporarily delegated the input/script files during this work.

Added a package-name binding, role/phase/key admission before event dedup,
persisted monotonic-sequence active witness and one-time door command, and
native58520 projection. Tests cover native58476/58514 sensed reports, the exact
door dynamic argument, premature clear, wrong role/key/phase, stale/equal
sequence, duplicate/repeated activation, and reopening before and after clear.
No music, extra array authority, squad12 prerequisite or field3 population
interpretation was added. Live validation remains with the Warmind owner.

Validation: focused `TestWarmindPipeRoom` tests and full
`go test ./v2/internal/bap ./v2/internal/game` passed; `git diff --check` passed.

Follow-up review: every present three-bit state from the admitted named squad
now advances the persisted observation sequence. Only4 and2 have action
semantics. This prevents a delayed clear older than an intervening state3 from
opening the door. A reopen-between-observations test covers the case; focused
pipe-room tests pass.


Navigation follow-up: read existing package extracts only, with no new archive
extraction, ELF use, or live emulator access. Resolved the basement door and
terminal's single-entry transform arrays, and sent those object landmark
coordinates to Warmind. Did not label them safe player poses or an exterior
entrance. Trigger52/53 geometry references remain unresolved. Durable evidence:
`progress_logs/mission-markers-20260917-evidence/warmind-private-landmarks.json`.

## September 18: authored trigger geometry resolved

The previously unresolved guard volumes are in config80cb89b6, already present
in the coherent package extracts. Its80800937 component contains an array of
six8080082a records, each240 bytes; validated relative array headers expose
named references, bounds and floor polygons. The compact result is
`progress_logs/mission-markers-20260917-evidence/warmind-trigger-volumes.json`.
Guard triggers52/53 reference geometric volumes134/135. Their elevation is
approximately70–76, above the basement door and pipe-room at61–66. This is a
navigation and trigger-diagnosis aid, not proof of a safe landing or admission.
No runtime state was changed. The optional entity-placement extraction is not
needed to recover these particular volumes.

## 2026-09-18 second-room and reinforcement implementation

The previously recorded missing13/15/16 content now has bounded input evidence.
Full native decoding identifies monitor49 `pm_fallen_piperoom_spawn02` at58532,
then squad13/15 activation58536/80. Both squads report clear at58581, followed
by reinforcement16 activation58597/50. Monitor50 enters only afterward58611
and therefore cannot be the initial reinforcement trigger. Squad15 reports3
then2 without4 in this encounter; the new policy requires observed3 or4 before
newer2 after its owned activation, instead of copying the strict first-room gate.

Added strict family28 schema metadata/decoding, package-named phase/role-scoped
input, two explicit command capabilities, selected native effect rows and
persisted sequence/activation/clear latches. No timer or kill-count rule was
added. Current rules and limits are in `notes/warmind-pipe-encounters.md`; exact
native/static evidence is in
`progress_logs/mission-player-state-20260917-evidence/warmind-pipe-encounters.json`.

Static descriptor inspection used local `.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8, with tracked
provenance `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
No emulator controls or live mission interruption occurred.

Validation passed: real native58532-through58623 inputs produce exactly one
room02 and reinforcement command; selected effect tests retain only named
squads13/15 and16. Decoder tests verify native entry/exit, truncation, absent
state and coalesced monitor records. SQLite-backed script tests reopen between
activation/presence/clear stages and verify stale, duplicate, wrong-phase,
missing-presence and reappearance behavior. Full
`go test ./v2/internal/bap ./v2/internal/game -count=1` passed (BAP16.9s).
The next live trial remains owned by the Warmind agent; this is not spawn proof.

September 18 integration review found a separate historical-clear hazard in
both the pipe reinforcement gate and the defense waves: after a group reported
clear2, some newer nonclear reports advanced the sequence watermark but left
its `cleared` boolean true. Another group's clear could then advance the wave
using that stale result. Clear now derives from the latest accepted state2 and
its prior presence/active witness. Each other raw state0/1/3/4/5/6/7 invalidates
the old clear without discarding the historical witness. Existing stale/equal
sequence rejection remains. Expanded SQLite reopen and full mission tests fail
before this correction and pass afterward; full BAP and game suites passed.
This is a reducer correctness fix, not a new interpretation of the raw enums.
