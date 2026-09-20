# Trial Y completes all Refinery layers — 2026-09-20

Y naturally reached `reach_blast` with82 owned kills,7 primary,0 precision and
0 deaths. The third-layer completion and exit objective were delivered; no
mission-state bypass or NPC write was used. This follows the separately
[verified hive02 no-count clear](2026-09-20-refinery-y-independent-four-proof.md).
Parent owns all controller/combat actions; this audit used only existing trace
reads and one `mode=ro` SQLite connection scoped to the exact Y instance.

[Compact proof receipt](devils-lair-20260918-evidence/refinery-y-full-clear.json)
contains exact first4/final2 C06 bodies, selected population transitions,
seven outgoing authority rows, and persisted state/command-delivery receipts.
Installed server source8e4a393, reported binary prefix4d5117e0; client provenance
is `progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

The final major is **sq_objective_fallen03c**, key`4c63792c:1:44`, the gate for
script stage**3e** (the suffix03c does not mean script stage3c). It reported:

- frame5519/sequence39: state3 with filtered reference count1;
- frame5568/sequence61 at1789907324.6554372: fresh state4;
- frame5854/sequence89 at1789907430.9976664: state2/count0.

Then S05 frames5855–5858 delivered the third-layer completion effects (native
source8391/8393/8397/8400), followed by5859–5861 delivering reach_blast
(native8412/8420). These are current-clock projections, not timestamp replay.
Primary trace decoding covered2325 C06 batches with no failures.

Read-only DB at1789907497.1951926: instance
`devils-lair-39f5185c63adb74064eff8ffcb1a7daf`, revision2337,
`phase=reach_blast, stage=null, scene=refinery, sceneEpoch=1, interrupted=false`,
stats82/7/0/0 and empty pending outbox. Major state is
`active=true, cleared=true, populationWitness=false, memberCount=0, sequence=89`.
Revision2223 records the clear;2224/2225 acknowledge delivery of its two
commands. The current reconstructed final-stage gate requires this major,
not every remaining non-gating Fallen actor to disappear.

This proves Refinery completion only. It makes no Walker, Lair, Sepiks,
checkpoint or end-of-strike claim for Y.
