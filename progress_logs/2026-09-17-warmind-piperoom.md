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
