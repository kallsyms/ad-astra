# Devils' Lair Blast checkpoint planner and session adapter — 2026-09-18

This adds a **Blast-only, solo, same-session experiment**. It is not a claim of
retail checkpoint equivalence or party wipe support. No live emulator controls
or profile changes were performed. Refinery/Sepiks remain rejected.

Evidence: `progress_logs/mission-player-state-20260917-evidence/devils-lair-checkpoint.json`
is a compact extraction from July27 connection1, sourced from
`captures/ps3/traffic/20260727-105633/traffic.pcap`. It preserves exact C15 bodies,
nonzero release-mask bytes, clocks, and the small controller/timer authorities;
no foreign player snapshots or full entity masks are replay fixtures.

## Native lifecycle

- Owned death9769 precedes cleanup9772 and hard-wipe authority9774. No client
  checkpoint request was found before server initiation. Family34 has no sensed
  schema. Its 808004a4/80800ab3 timer is enabled, remaining40, sample14842;
  outer S05 clock14843. The established sensor clock is100ms/tick. The policy
  schedules4s; packet9774→9794 is3.810061s, not exactly4s wall time.
- 9794 starts membership load epoch1/state1. 9799 installs the new sensor
  lifetime before any client load report. 9808 selects kind1/index16/hashf70c9918.
- 9818 reports Extra1 then Extra2+Goal1, and C20 source2. C19 follows9820.
  9823 withdraws ownership and current ordinal, then emits S18. S18 is exactly
  sourcekind2 (3 bits), epoch3 (8 bits), OR(C20 mask,C19 mask), padding0.
  **There is no S17 or C1a in this checkpoint path.**
- 9826 requests current scene16 with generation18/state2/Goal3. 9827 reacquires
  sensor ownership with generation2; 9829 installs live membership not-ready.
- 9837 State4 is followed by Current16/state5/Goal0. 9839 repeats the initial
  scene; 9848 marks the member ready. 9855 Extra3 advances server load2→3,
  followed by controller resume9866 and encounter effects9870. Extra4/0 at
  9874/9879 finish load4→0. A sparse State4 is not checkpoint completion.

Controller808008a3 reset9799/9839 and resume9866 differ **only** in root0:
raw1(decoded0) → raw4(decoded3). Root3 remains4. The helper preserves the
supplied current-scene controller's opaque tail; it does not substitute another
mission's variable map. Hard-wipe inactive199-bit authority is installed during
reset, restored to its ready form at resume. These globals are generated from
validated schema fields, while local scene construction remains a callback.

Static decoding used local `.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`, with provenance
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Descriptor anchors:808004a4→011aabc8,80800ab3→011622c8,
808008a3→011ce8e8. No new client patch was made.

## Integration hooks (parent owns shared files)

1. Add `devilsCheckpoint devilsCheckpointSession` to `activityInstance`.
2. After an **already validated owned primary death** is durably dispatched and
   drained, and only for verified solo `scene=blast`, `phase=walker`, call under
   `a.mu`:

   ```go
   err := a.devilsCheckpoint.arm(ctx, a, primary, deathEvent.ID, verifySolo,
       func(scene string, epoch byte) ([]byte, error) {
           return devilsBlastScene()
       })
   ```

   The callback must verify actual solo admission/participant ownership, not
   merely `restorationSocket==1`. It runs under `a.mu` and must not reacquire it;
   it is checked again before Begin and every active report. Arm verifies interrupted game state, matching
   live current16/f70c9918, sensor owner, and a nonempty scene generator. Duplicate
   death IDs do not reschedule. No party/all-dead predicate is inferred.
3. Before the ordinary private-bubble handler, call
   `a.devilsCheckpoint.handle(ctx,a,s,req)` under `a.mu`; return when handled.
   The helper owns only its active primary reload. It handles Extra/Goal with
   `decodeWorldAuthority`, C20/C19 masks, typed membership, S18, ownership, and
   scene installation. Ordinary travel stays with the existing handler.
4. Before dispatching ordinary owned `player.respawned`, call
   `consume,err := a.devilsCheckpoint.respawn(ctx,a,primary)` under `a.mu`.
   Before Begin it cancels the timer and clears the wipe UI. During a reload it
   consumes the ordinary same-epoch resume: only the verified ready lifecycle
   may dispatch `strike.checkpoint.retry`. After completion normal respawn
   handling continues. Call `.cancel()` under `a.mu` on retirement/close.
5. The game retry event is emitted after Current-ready plus Extra3, with stable
   ID `checkpoint/<owned-death-event-id>/<new-scene-epoch>` and `{scene,epoch}`.
   It increments the persisted game scene epoch only after the new sensor
   lifetime and member readiness. Game outbox replay retains idempotence.

The adapter uses live member records/revision/owner and slot generation. Sparse
membership identity/mask fields are **absent (retain)**; it does not manufacture
zero recipients or insert captured peers/accounts. The pure planner accepts a
full live membership and preserves masks/unrelated groups byte-for-byte. Scene
callbacks must omit ownership headers and any family12/15/17 player/stats/timer
records. Existing `devilsBlastScene()` satisfies the source boundary; native
first-entry local actor state remains capture-backed, not generated proof.

Begin failures retry with bounded1→2→4→…30s backoff while the same owned context
remains valid. A failed prepared batch stays pending and retries identical
contexts/clocks; it does not increment generations a second time. A retry event
that persisted before drain failure keeps the same event ID. No process-restart
checkpoint reconstruction is implemented. Mid-reload transport loss is not a
proven recovery path. The shared transport currently observes outgoing state
before write completion; this adapter follows that existing reservation model
and retains the exact pending batch rather than attempting an unsafe rollback.

Tests cover exact native C15 order, C20/C19→S18 masks, timer/controller bytes,
foreign/truncated/out-of-order reports, missing/foreign scene state, unchanged
members/masks, epoch/revision overflow, duplicate Begin, explicit cancellation,
and a full session outbound roundtrip with injected failed Begin delivery.
No live checkpoint has been claimed tested.

One retained uncertainty: controller root7 differs between first-entry8770
(20946) and checkpoint9799 (19850); its meaning is unresolved. The adapter
preserves the callback controller's root7 rather than replaying the checkpoint
capture value. A retained live controller would be a stronger callback source
than first-entry8770 for this field. Full native checkpoint snapshot9799 also
contains other scene/global and per-player records; this adapter intentionally
restores only its supplied current-scene roster and generated lifecycle globals.
That reduced restoration still needs a live wipe trial.

## Same-day solo-proof follow-up

The validator is a callback, rechecked before countdown expiry and every active
checkpoint report. Disappearing solo proof prevents Begin and cancels handling;
there is no assumption that absent experimental membership means solo. A server
without ExperimentalStrikePeers needs its own positive authenticated-main,
matchmaker and fireteam proof. Experimental party admission can simply reject
checkpoint recovery until an all-dead policy exists. Tests flip the proof after
Arm and verify no batch/epoch advance, then also reject later handling.

### Root integration

Hooks now connect owned combat death/respawn, primary reload traffic, launch
retirement and owned-stream close. Solo proof requires exactly the owning main
session in the current matchmaking cohort, no reservations/guests, and both
shared Tower and experimental strike-peer modes disabled. This intentionally
restricts the first live experiment to isolated admission; it is not a party
wipe implementation. The callback rechecks that proof through recovery.
