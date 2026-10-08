# Crota implementation review — 2026-10-07

Requested a fresh Astra/high subagent review of the implemented raid logic,
then reproduced and fixed the actionable findings. The reviewer worked read-only
except for extracting compact reconnect evidence. Existing unrelated workspace
changes were retained. No commit or push was requested.

Scope remains entrance, Abyss and the initial Lens bridge mechanics. Lens
completion, repeated sword cycles, the hallway, Ir Yût, Crota and durable
Director/party checkpoint support remain incomplete. The review did not treat
those declared omissions as newly discovered defects. The original 2015 guide
linked in `notes/crotas-end.md` was used for retail context; no Destiny 2 mechanics
were substituted. No confirmed mutex deadlock was found.

## Findings and fixes

1. **Positive population accepted as defeat.** The shared population helper
   reset its count-witness condition on native state4. State4/count1 followed
   by state2/count1 consequently spawned a Gatekeeper or replenished an Abyss
   squad. New behavioral cases failed before the fix. Missions retaining all
   population counts now veto depletion while a positive count remains, even
   across sparse feedback and state reopen. Zero-count native4 followed by
   sparse state2 still clears exactly once. Cases cover roaming Thrall, defense
   Thrall, Swordbearer and Gatekeeper; existing state3 and sparse-native4 mission
   coverage remains in place.

2. **Failed deadline delivery lost its wakeup.** The shared timer cleared
   itself before durable dispatch/publication and only logged errors. It now
   retries the same durable event/outbox with 1–30 second exponential backoff.
   Generation checks preserve cancellation and replacement; required streams
   must remain available. Synthetic-clock tests inject one store failure and
   one publication failure, then require exactly one progression without later
   input. Retirement and socket closure prevent continued delivery.

3. **Native sequence restart after transport replacement.** This started as a
   hypothesis, then raw saved AF/AH/AJ traces confirmed it. AF's Swordbearer
   sequence56 and Gatekeeper19 restart at1 following only an activity-socket
   disconnect in the same encounter. AH has27/17→1; AJ has2/2→1. The new durable
   `raid.observation.restarted` event separates observer lifetime from scene
   attempt, clears stale population/occupancy witnesses, and preserves progress
   and earned defeats. All native Crota squad and monitor event IDs include
   the observation epoch. The new manager's empty occupancy baseline retracts an unheld bridge after
   scene initialization, even if no empty monitor report arrives; old sockets
   are rejected. A second review caught and corrected indefinite suspension
   when waiting for a fresh monitor report that native code need not send. A real replacement-admission regression checks sequence1
   receipt reuse, initial empty feedback, an actual subsequent defeat, progress
   retention and duplicate admission.

4. **Resurrection could cancel a terminal wipe's reset.** Totem expiry followed
   by solo death and same-epoch respawn cleared `interrupted` while retaining
   `wipeIssued`, leaving every bridge input ignored. The mission now latches
   `checkpointRequired`; both script resume and the shared checkpoint controller
   honor it until fresh checkpoint admission. The full checkpoint lifecycle
   regression exercises a terminal wipe followed by individual resurrection.
   Native resurrection within the reset countdown remains unobserved; this fix
   protects a server event path, not a newly claimed gameplay result.

Compact reconnect evidence, including trace hashes, connection metadata,
timestamps and twelve raw squad records with independently checked decoding:
`captures/rpcs3/analysis/20261007-crota-review/reconnect-sequence-reset.json`.
The original large traces remain on the research host; the extracted records
are sufficient to inspect the reported sequence discontinuities and omit
service tokens and unrelated player state.

## Validation

Local game tests passed. Local BAP linking exhausted free disk, so the current
source and fixture tree was copied to an isolated directory on a3950x for
server checks; no live trial workspace or emulator was modified. Initial
remote checkpoint failures were missing copied fixtures, resolved by copying
the complete nonignored source/fixture tree.

The synthetic-clock deadline test also exposed a race in its own result
collection during an extended race run; collection is now synchronized.
Final checks against the updated source on a3950x all passed:

- `go test ./...` (SQLite configuration).
- `go run honnef.co/go/tools/cmd/staticcheck@v0.8.1 ./...`.
- `go test -race ./v2/internal/bap -run
  'TestCrotasDefense|TestCheckpointSessionNativeFlow|TestCrotasReconnect' -count=1`.
- Focused Crota, checkpoint and reconnect tests, changed-file formatting and
  local `git diff --check`.

No RPCS3 run was performed for these static logic and failure-recovery fixes.
