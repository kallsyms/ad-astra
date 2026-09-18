# 2026-09-18 Refinery population witness correction

This supersedes the state-only policy proposed in
`2026-09-18-devils-lair-refinery-presence.md`; that earlier receipt remains
historical. Trial G disproved raw sensed state3→2 as sufficient presence.
Before combat, squad25 reported3/2 at frames1096/1097 (sequences38/39),
and squad24 at1102/1103 (43/44). All four reports omitted field3.
The old policy advanced to1b at1103. Later live inspection found five actual
members in each initial squad; the mission still had no combat statistics.

The compact decoded receipt is
[refinery-population-witness.json](devils-lair-20260918-evidence/refinery-population-witness.json).
It retains present scalar fields, frame timestamps and per-sensor sequences
for G startup, F completion, and the hardware first group. Repeated identical
field maps are omitted; field3 absence is never normalized to zero.
Live source traces were per-run `live-f.jsonl` and `live-g.jsonl`; their ELF
provenance is
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
Hardware source is `captures/ps3/traffic/20260727-105633/traffic.pcap`.
No emulator control or memory writes were used for this audit.

## Bounded static grounding

Sensed squad schema80800357 descriptor0119225c has optional six-bit field3
at object+0x0c, mandatory biased three-bit field7 at+0x19, and Boolean field8
at+0x1a. Native20d668 starts the squad iterator with mask0xf at20d694;
20d6c0 yields member handles, 20d6c4..dc resolves each actor, and20d6e0 calls
21c20c. A true result increments r28 at20d6ec;20d6fc stores that count at
runtime+0x114. The returned sensed buffer at20d7d8 is runtime+0x108,
placing this count at field3. This establishes a filtered member count;
it does not name21c20c as a health predicate or decode state3/4 semantic names.

Disassembly source: local `.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`;
manifest `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
No new binary patch or extraction is part of this change.

## Conservative policy and integration

For Refinery only, a population witness requires an explicit positive field3
in the same admitted report as raw state3 or4. G's earlier state1/count1
must not certify a later sparse state3. Clear requires raw state2, a prior
population witness, and the latest explicit count equal to zero. Sparse
reports preserve the last count. Hardware demonstrates why: squad24 reports
count0/state4 at4394, then state2 without field3 at4403. F demonstrates
state3 population without any state4: positive count at1064 and count0/state2
at1623. Its other group clears at1340; the stage may advance only at1623.

Existing scene, epoch, phase, sequence, event-id and interruption guards remain.
Stage reuse and death discard population witnesses/counts. A newly reopened
completed group needs a fresh positive report. Already proven completed groups
may survive owned respawn exactly as before; this adds no NPC/checkpoint policy.
Walker/Sepiks keep their existing state4→2 policy. No total-kill threshold,
delay or script replay is introduced.

Root integration hook: in the admitted named-squad Dispatch in
`v2/internal/bap/devils_lair_objectives.go`, replace the inline event Data map
with `devilsSquadStateData(sceneID, epoch, name, r)`. The helper deliberately
adds `memberCount` only when `NativeFields[3]` is present. Existing role/key
admission stays in the caller. This isolated branch predates that caller;
its file is not copied over the root's newer adapter.

Validation: G fixture fails the preceding policy at frame1103, passes the
new policy; F advances once at1623, hardware once at4403. Tests cover sparse
zero, old state1 counts, stale reports, explicit positive clear, invalid counts,
reopened groups, stage/epoch/death scope, SQLite/outbox restart and duplicate
events. BAP tests decode exact small G1096/1097 and F1064/1623 C06 bodies,
including coalesced unrelated records, before checking optional field admission.
