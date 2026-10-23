# Cayde's Stash — normal 238

Ordinary activity 238 (`f3a68342`, `mission_elevator`, story type
`648999f4`) is the main campaign mission; heroic 239 is separate. The
[source review](../captures/ps3/analysis/20261011-cayde-stash-source/independent-review.json)
qualifies the mission adapter, installed catalogs, physical scan → witnessed
Echo → owned cache completion policy. Gameplay completion and owned quest credit
are independently accepted. The [final exit review](../captures/ps3/analysis/20261011-cayde-stash-completed-status-exit-continuation/native-automatic-hangar-and-orbit/independent-review.json)
also accepts normal Continue, automatic Hangar226 playback/retirement, and
settled Orbit. Assistance, earned continuations and five real deaths remain
disclosed; healthy111 is retained without a full teardown claim.

The [2026-10-17 Darkness implementation](../progress_logs/2026-10-17-darkness-implementation/ttk-special-story/README.md)
adds an explicit Echo-only restricted-respawn policy and shared boss checkpoint
at installed spawn `f2714b62`. Upper-climb deaths remain ordinary recovery;
retail footage independently shows the restriction skull after the actual Echo
trigger and clears it before the cache. The existing lower, gantry and climb
named spawns remain separate. Focused actual-adapter tests cover earned ascent,
boss reset, fresh allocation, stale reports and marked revive cancellation.
Native death/reset/readiness acceptance for this new policy is pending; the
earlier full completion, quest credit and exit proofs above remain valid.

The source connection graph is Blast16 → Devil's Lair168 → Spire8. The
[two-leg independent join](../captures/ps3/analysis/20261011-cayde-stash-source/blast-lair-spire-independent-review.json)
supersedes the initial interpretation of 168 as a wrong turn. Connection vectors
are direction hints, not floors or portal planes. A reviewed player placement
permits only the original guarded resident-scene diagnostic; native support and
ordinary trigger passage remain separate evidence.

Spire's default respawn group is near boss height, approximately 490 m above its
entry. Its identity-placed player table has lower entry `bc803900`, gantry
`4fbe0667`, climb checkpoint `c591b3d6`, and boss `f2714b62`. The
[named-spawn correction](../captures/ps3/analysis/20261011-cayde-stash-spawn-recovery/independent-review.json)
preserves the earned objective and chooses the later climb group only after the
real checkpoint. Fresh lower admission and the later physical car-b ride are
qualified below. Unaided death/respawn recovery remains unvalidated; an earlier
guarded gantry relocation did not prove a ride.

The real Blast `goto-ship` trigger advances the policy phase to `spire` before
Spire admission. Consequently, phase alone cannot authorize its named spawn.
The [scene-scope review](../captures/ps3/analysis/20261011-cayde-stash-spawn-scene-scope/independent-review.json)
requires actual admitted `scene == "spire"` before adding any Spire override.
The regression exercises actual adapter reconciliation at Current16, the
ordinary policy trigger, intermediate Current168, and then Current8. Existing
phase/hash/map progression is preserved separately. Earlier normal traces
already published phase1/map1 while Current16, with no named override, before
successful 168/8 admission.

The trial that exposed this mismatch was parked with zero kills and deaths.
It emitted the foreign named override at frame692, then lost native input and
client traffic. Rendering and server heartbeat replies continued. The original
stale-traffic guard refused before another route action. The
[packet chronology](../captures/ps3/analysis/20261011-cayde-stash-spawn-scene-scope/native-lifetime-current-chronology.json)
and [parked-state addendum](../captures/ps3/analysis/20261011-cayde-stash-spawn-scene-scope/park-and-starting-addendum.json)
retain the exact evidence; the stall's cause is unassigned. The new normal clone
preserves all 49 tables and both prior instances, then re-earns the short prefix
through a new Director mission instance.

The owned active quest is raw38915/public `a0596c1e`, objective `feaf6922`, target
1, selector671. Raw38914 is the separate Talk to Cayde-6 step. The
[installed binding](../captures/ps3/analysis/20261010-story-rollout-inventory/caydes-stash-quest-binding.json)
permits once-only completion credit for an eligible owned quest. Its explicit
starting zero and baseline history914=1 are not new earned completion. No
unsupported XP, gear quantity, or NPC-chain advancement is claimed.

The [first-lift source review](../captures/ps3/analysis/20261011-cayde-stash-first-lift/independent-review.json)
qualifies a separate producer omission: the three Ball cars and their six doors
were not allocated, and the mission device's GUID did not join those wrappers.
The corrected policy allocates the exact nine objects and consumes six authored
bottom/top player monitors. A current committed revision echo and positive
matched count select one car after the real seven-member quota clear; only that
car's fresh top report earns arrival. Car b endpoint polarity and its physical ride are now qualified by the
[native boarding proof](../captures/ps3/analysis/20261011-cayde-stash-first-lift/native-boarding-and-ride/receipt.json):
fresh bottom sequence2/count1 selected b, the player rose from23m to310m
without further input, and top sequence2/count1 earned arrival. The fullphysics
reader safely refused during moving support and later qualified the same
stationary body at the top. Ordinary east movement then earned the scan phase.
Cars a/c remain native candidates. Reentry preserves the
earned bridge objective and gantry recovery without accepting old monitor data.

The complete encoded input regression also exposed a cold-constructor failure:
an initial empty player-token update had no explicit State. The initializer now
keeps the disabled cache F4 and exact F33 states and omits only that serving
update. Later phase-derived cache authorization is unchanged. This constructor
test does not establish an empty live-client token vector.

The saved instance earned seven kills and five deaths, with its seven
Thrall quota cleared. The first
[continuation package](../captures/ps3/analysis/20261011-cayde-stash-earned-lift-continuation/receipt.json)
preserves all earned facts and history; only its two root policy hashes migrate
to the reviewed lift implementation. The later
[scan continuation](../captures/ps3/analysis/20261011-cayde-stash-earned-scan-continuation/receipt.json)
also retains the accepted physical car-b ride and ordinary gantry exit.
Fresh authentication, admission, physics and actual remaining gameplay are
required independently; the power scan is not imported.

The [native power-scan proof](../captures/ps3/analysis/20261011-cayde-stash-first-lift/native-power-scan/receipt.json)
now qualifies a source-supported console landing followed by ordinary Square,
Ghost deployment and complete F63 reports through progress 1.0000039339065552.
The persisted phase became climb with bridgePowered=true at revision302;
seven kills/five deaths remain unchanged.

The [checkpoint source review](../captures/ps3/analysis/20261011-cayde-stash-first-lift/checkpoint-source-boundary/independent-source-review.json)
separates two findings. F32:21 was omitted from the objective projection. The
[checkpoint projection correction](../captures/ps3/analysis/20261011-cayde-stash-checkpoint-objective/independent-source-review.json)
now activates that separate presentation only in admitted Spire after earned
power and climb, before the checkpoint is earned. Other resident phases reset
it; source scenes receive no foreign checkpoint projection. Its regression
restores the cue through ordinary Resume and fresh Current/player readiness,
preserves gantry recovery, and rejects old checkpoint/monitor observations.
The [native checkpoint approach](../captures/ps3/analysis/20261011-cayde-stash-first-lift/native-checkpoint-approach/receipt.json)
now retains four complete authority batches proving F32 Phase3, the displayed
Ascend the Colony Ship cue, and a genuine owned F29:39 callback during ordinary
West movement from the separately settled resident player row368. Revision512
persisted climbCheckpoint=true with seven kills/five deaths unchanged. F29:39
directly names only its F58:74 volume; these retained bytes do not establish
that F32 Phase3 gates its callback. The sampled row368 foot was just
above the volume's Z maximum, and the later west step missed its actual polygon.
Those earlier samples did not establish entry or explain a native callback
failure. The later trial's owned callback during ordinary west movement is the
positive boundary; sampled foot geometry does not replace native actor overlap.

The [completed Results receipt](../captures/ps3/analysis/20261011-cayde-stash-native-completion/completed-results-owner-receipt.json)
now retains real rifle Echo terminal606 at frame2654, retired-zero frame2657,
and visible Deploy Ghost followed by ordinary Square4s and owned2805/cache token
`ff5d1914` at frame3532. The final scoreboard is9kills/5deaths/1precision.
Owned38915 advanced objective `feaf6922` from0 to1/revision2 exactly once;
history914 changed starting unlocked1 to completed3. Two distinct mission/quest
receipts and pending0 retain no new items/talents or guessed XP/gear. Empty
Results reward outlines are not retail loot evidence.

Normal Continue requested installed node226 Hangar Stakes / `cine_hangar`
(`0f0a84cb` / `833234ad`). The
[exact exit chronology](../captures/ps3/analysis/20261011-cayde-stash-native-completion/results-successor-failed-exit-chronology.json)
records activity-owner refusal followed by the unregistered main resource
identity and Weasel. Completion/credit remain persisted. This original failed
exit did not reach Orbit; the later corrected leave below does. The real
successor lifecycle was still pending at this boundary; the final proof below
closes it. Only the failed owned trial was stopped.
Duration assistance conditionally restored900000ms; retired player references
prevented a health restore before any write, and stopping the owned emulator
discarded that temporary memory. The
[teardown addendum](../captures/ps3/analysis/20261011-cayde-stash-native-completion/owned-teardown-addendum.json)
preserves the exact stopped trace. Corrected unaided death/respawn recovery and
cars a/c remain unvalidated. The
[reusable assisted route](../tools/input_examples/routes/caydes_stash_lift_climb_cache.md)
keeps genuine ride, power, checkpoint, boss and cache requirements separate.

The [Hangar source review](../captures/ps3/analysis/20261011-hangar-stakes-cinematic-source/independent-source-review.json)
qualifies exact automatic node226 independently of the City cinematic. Its
registered resource is `cine_hangar`, category `833234ad`, with the authored
`0329a724:F6:0` film on slice17/map2. The adapter activates the film only after
fresh native Started and retires through the normal whole-write lifecycle. Its
initial insertion17/default spawn/ordinal0 and terminal ordinal1 were
reconstructed candidates, now qualified by the actual film lifecycle below. The shared departure correction accepts only the final membership
receipt of an already successful leave; foreign owners and failed writes remain
refusals.

The [completed exit-only package](../captures/ps3/analysis/20261011-cayde-stash-completed-exit-continuation/receipt.json)
preserves revision693, all49 tables and both award receipts unchanged. A private
fresh cold baseline derives the saved scoreboard and an expired typed countdown
from the new manager clock. Normal Results presentation requires actual Current8,
load0, owned Ready and Started, and successful whole baseline publication. A
per-core latch commits only after the complete Results write; a replacement must
qualify again. This presents Results without repeating completion, quest credit,
history or item grants. The
[restored Results exit](../captures/ps3/analysis/20261011-cayde-stash-completed-exit-continuation/native-results-to-orbit/complete-scope-addendum.json)
now proves normal Continue4s, successful leave and settled Orbit without Weasel.
The consistent all49-table audit keeps both awards, quest, history and earned
9/5/1 counters exact; two ordinary Resume events move runtime693 to695. No
Hangar226 request or film occurred in this Results-only replay.

The [successor presentation source finding](../captures/rpcs3/analysis/20261011-cayde-completed-successor-presentation-source/findings.json)
identifies a separate transient edge: normal completion publishes the selected
character's completed-status resource and marks the exact selected activity
Activated only after that whole main-stream write. The private Results-only
path omitted this publication. A bounded state-only restoration can resend
that already-earned status under a fresh Started admission without repeating
completion, awards or quest/history changes. The [final native proof](../captures/ps3/analysis/20261011-cayde-stash-completed-status-exit-continuation/native-automatic-hangar-and-orbit/receipt.json)
qualifies this discriminator: field6 Activated=true preceded normal Continue,
automatic226 selection and actual Current17. The visible Hangar film produced
owned Started then Retired; F6 retirement and terminal ordinal1 preceded Orbit
without further input. A responsive character-preview/Orbit step confirmed the
settled UI. The consistent all49-table audit preserves both awards and prior
history; only two ordinary Cayde observation/admission events were added. The
separate Hangar instance is retired/postgame with no completion or award.

### Scan travel idle renewal, 2026-10-11

After the accepted first car-b ride and ordinary gantry exit, the instance retained scan at revision 151 with seven kills/five deaths and no power-scan or reward credit. An in-world idle-duration renewal restored 900000ms; the replacement helper then refused before its write when clock_ready changed. The client explicitly returned inactive Orbit 29.584s later. Digital, analog and combined values had advanced, but the probe reported fallback_thread_local_unobserved and no current ages. Those comparisons did not establish that contracting the threshold was safe. Preserve the original failed install and expiry in `captures/ps3/analysis/20261011-cayde-stash-first-lift/native-boarding-and-ride/idle-renewal-expiry/`; this is operational expiry, not a lift-policy finding.

Apply and independently read back a bounded protection lifetime covering the remaining session before research. Restore the shorter threshold after gameplay ends; do not perform an in-world contraction while current clock ages are unavailable. The exact earned scan continuation retains the physical ride and objective while a fresh admission invalidates monitors and requires a new real Ghost scan.

### Installed music and offline AV reconstruction

The installed music owner is1142d37d:11:31, config80cc1290, with one complete
argument word and nine declared choices (mask511). All choices share descriptor
80cc12e0/bank80cc12e6. The first predicate is null; the remaining choices retain
authored F58 predicates. Same-descriptor updates preserve the native handle;
F11 has no sequence clock. Its secondary event includes a native45s Stop, so
explicit[0] is a release request rather than a promise of immediate silence.

The [combined offline pass](../progress_logs/2026-10-22-story-av-pass/cayde-stash/README.md)
adds source-volume ground populations, nine earned narrative controllers and
best-effort music stages while preserving the accepted lift, scan, Echo and
cache gates. Earned active F1/F2 restoration uses ResumeAllocation; it retains
published generations and first-allocates missing cold authority. The report
separates reconstructed finite counts, valid client-owned music predicates,
remaining transport/blight/performance branches and eight supported VO gaps.
Its registered-runtime/projector/writer checks are offline evidence, not new
retail or RPCS3 playback acceptance.


## Unpaired required-actor recovery (October22 offline supplement)

The [Cayde/Dread recovery supplement](../progress_logs/2026-10-22-story-av-pass/unique-actor-recovery/cayde-dreadnaught/README.md)
reproduces a current live→retired-zero F2 observation without its independent
C12 terminal, followed by observer proof loss retaining the unavailable life.
Before observation/scene invalidation, the mission now remembers only that
matching current unavailable generation. A distinct durable recovery command
restarts only the unearned required Echo F2; its zero-demand parent,
live actors, earned death and cancelled checkpoint proposals remain intact.
Repeated resets without a new getter do not renew it again. Actual collector/
writer controls cover fresh terminal completion, stale reports, failed delivery
and exact frozen retry. This is offline recoverability, not a new native trial
or a change to death eligibility, AV or progression acceptance above.

### Held Echo availability (October 23 offline supplement)

A retirement first received during a pending checkpoint can commit in the core
while active actor bookkeeping is held. The older recovery selector then lost
that unavailable life on observer reset. The
[second offline pass](../progress_logs/2026-10-23-mission-second-pass/cayde-stash/README.md)
reproduces both cancellation-then-Resume and direct Resume before cancellation,
with living controls retaining their allocations.

Only the source Echo F2 binding now opts into the shared passive published-actor
collector. The mission selects its qualified unavailable proof before scene,
observer or accepted legacy-respawn observation invalidation, replacing the old
active-getter producer. Its issued receipt uses the proof's generation/epoch;
an independently published newer life can qualify before its first active
getter. Modern cancellation retains the current proof; committed retry retains
the existing fresh-attempt reset. The existing durable target-only refight
command, death/cache requirements, F1 parent, music and rewards remain intact.

Actual C06/selected-writer controls show generations 1→2→3 across two separately
qualified unavailable lives, no repeated renewal after proof-cleared resets,
and no earned Echo death. Withholding the passive opt-in reproduces the failure.
Focused tests and the plain server build pass. AV output is unchanged; no new
native gameplay or audible parity is established.
