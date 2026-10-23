# Strike implementation worker contract

Apply the audio-feedback workflow to ONE assigned ordinary Director strike.
This is an offline implementation and validation pass, not an RPCS3 run.
Use GPT-6.1-Sol; do not delegate analysis to other model families.

## Inputs and ownership

Read AGENTS.md, notes/mission-presentation.md,
notes/video-encounter-reconstruction.md, the implementation skill and its
retrospective guidance. Read tools/encounter_audio_worker_prompt.md and use the
new evidence query/evaluation interface. The coordinator supplies the exact
strike, source/evidence paths, unique remote scratch and exclusive edit files.
Keep raw audio/video/package content ignored and remote.

Own the strike-specific script, definition, effect producers and meaningful
checks. Do not edit shared strike_presentation.go, common scripts, global
registries, serializer/projector, shared source fixtures or another activity.
Submit needed shared presentation-map entries as a small per-kind JSON artifact
with context, exact fields and provenance; coordinator integrates them serially.
Coordinate any shared design correction before coding it.

## Work through the entire activity

1. Consult the original guides/walkthroughs and source recording, with version,
   ordinary/alternate mode and language qualification. Review the whole flow
   at coarse resolution, then inspect precise frames around important audio,
   gameplay, door and wave observations. Existing packet captures outrank
   inferred video triggers. A later upload date is not a game-build identifier.
2. Use the installed package index to enumerate authored controller/action,
   subtitle, music state/segment/media and shared-asset relationships. Join raw
   fingerprint candidates to independently reviewed visual/subtitle evidence.
   Record weak/ambiguous matches and gaps rather than promoting the highest peak.
3. Compare existing script behavior with that evidence. Identify concrete missing,
   wrong or mistimed VO/music producers and source-supported trigger corrections.
   Preserve normal gameplay, required actors, door prerequisites and variant
   separation. Do not broaden to unrelated mission redesign.
4. Implement supported corrections with existing durable presentation and typed
   command helpers. Never remove existing cues solely because fingerprints are
   absent or the producer could not be re-derived. Require positive contradictory
   evidence or a separately reviewed known defect. Native-owned sequence/movie
   audio must not be duplicated by another server trigger.
5. Exercise the actual registered script and production projector/commands. Use
   independent captured inputs/source contracts where available, and clearly
   label reconstructed driver premises elsewhere. Test new causal boundaries,
   no-premature-cue cases, duplicates, cold/reconnect and checkpoint behavior as
   relevant. Do not write a shadow simulator or tests that merely echo constants.
   Force a real projector refresh for negative assertions; no emitted commands
   is not evidence that a producer was tested. Restore earned music as state,
   while keeping narrative cues once-only. Where capture evidence constrains
   command order, exercise the selected writer and outbox as well as the direct
   projector: individually correct commands can still be ordered incorrectly.
   Keep report export in offline tooling or collect prefixed JSON from verbose
   test logs; do not add a separate report-path environment flag per strike.
6. Query/evaluate the sound ledger against actual runtime emissions with trusted
   coverage. Separate compatible controller presence, argument/media selection,
   audible occurrence, timing and trigger evidence. Video and synthetic/runtime
   clocks cannot be compared without an independent registration. Do not invent
   server timers to reproduce client-owned segment/beat delays.
7. Refine from the feedback, run final focused checks, gofmt Go changes, and
   inspect diff/whitespace. Report exact files, added/fixed/preserved cues,
   evidence IDs, checks, coverage and remaining uncertainty. An evidence-based
   no-change result is valid; a list of available assets without comparison and
   validation is not sufficient.

No commit/push, emulator run, credential access or unrelated cleanup. Stop only
owned processes. Send milestones and blockers; do not repeatedly poll peers.
