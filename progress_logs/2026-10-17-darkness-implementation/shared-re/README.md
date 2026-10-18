# Native Darkness control contract — October 17

The first F34 Boolean is the shared restricted-respawn enable. Native
`00391574` requires this Boolean and equality between the player's current map
and F16 `MapBubble`. `00395388` then selects
`minimum_seconds_to_respawn_darkness` (`11fec628`); `003954e8` selects the
Darkness-specific revive delay. This is consumer proof, not an inference from
the controller's name or a checkpoint table.

The exact fields, addresses, parameter hashes, lifecycle implications and
remaining limits are in [control-contract.json](control-contract.json).
Independent original PS3 changes and two reset examples are in
[hardware-f34-history.json](hardware-f34-history.json).

## Consequences for implementation

- An idle timer does not mean unrestricted. The existing `idleHardWipeState`
  sets Boolean0 true, which restricts respawns in its matching map. Timer
  state and restriction policy must be managed separately.
- Setting F16 Initial does not clear the native predicate. The new server
  reset path should explicitly publish Boolean0 false before reconstruction,
  retain that state through readmission, then evaluate the intended live
  restriction after fresh readiness/Playing. This explicit off policy is a
  server lifecycle correction requiring native acceptance; the original
  captured reset retained Boolean0 true and cleared Boolean1/timer instead.
- A retained true Boolean0 turns off when the player and lifetime maps differ,
  then turns on again if they match. Map mismatch is not terminal cleanup.
- The MapBubble accessor has two direct callers: restriction and the separate
  multi-participant/one-qualified-survivor status. Named spawn override and
  spawn-weight preference have separate fields and consumers. Specific
  mistaken Playing map publications can be corrected while preserving phase,
  objective destination and all spawn fields; broad lifetime rewriting is not
  justified by this bounded trace.

## Other recovered inputs

Boolean1 gates a separate outside-map predicate:
`Boolean0 && currentMap != lifetimeMap && Boolean1`. It reaches native
activity status and the HUD model. The matching-map restriction reaches a
different HUD field. The exact human widget label and visual transition still
need observation; Boolean1 does not alter the recovered matching-map
restriction predicate.

The native join-in-progress path also has `join_in_progress_dead` and
`join_in_progress_dead_always` activity variables. The former combines with
the restriction predicate; the latter applies independently. Normal, Darkness,
co-op and co-op Darkness respawn delays, plus normal/Darkness revive delays,
are separate typed parameters. Their hashes and native branches are retained
in the contract. Names other than the independently installed strike delay
use exact FNV1 wordlist preimages and retain that provenance qualification.

A correction to the previous audit is necessary: `00c07c54` reads component
`+0x10c`, the embedded timer's **Running Boolean**. It does not read the
standalone enum at `+0x10a`. Native schema `80800ab3` independently confirms
this layout. The standalone enum remains unqualified and should be preserved.

## Independent capture correlations

Original July 28 Ishtar Collective has two F34 countdown starts with remaining
40 ticks, samples4866/7067 and S05 clocks4867/7068. Client reset reports follow
after4.107 and4.319 seconds. This supports a four-second initiation grace for
those ordinary-story resets; it is separate from the minimum respawn delay and
does not establish one universal activity/difficulty duration.

Original June 16 Dark Within has Boolean0 true before travel, with lifetime
map8 selected. Independent client Current advances56→48→64, reaching Lunar64
at frame46214, before Ghost deployment46292/46312. The map-qualified predicate
therefore supports restriction on Lunar entry before the door interaction.
The evidence does not locate an exact collision-plane coordinate.

## Scope and reproducibility

This lane changed no production source and ran no emulator. The retained
analysis ELF SHA256 is
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`,
qualified by the existing
[TLS CA patch manifest](../../patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json).
Ghidra MCP tools were callable, but discovery found no running instance and
GUI startup was rejected by the headless environment. The existing `destiny`
project was queried with `analyzeHeadless -readOnly -noanalysis`; temporary
function/register-save normalization was discarded.

The tracked `tools/elf_ppc_refs.py`, `tools/disasm_ppc_elf.py`, native schema
reader and `tools/GhidraDecompileRanges.java` supply the reusable inspection
path. The ignored working directory is
`.d1/darkness-implementation-20261017/`; its logs are not the durable evidence.
Key bounded functions are `00391574..00391664`,
`00391980..00391b40`, `00395388..003954e8`,
`003954e8..00395594`, and `003ab578..003abcc8`.

No original server phase/volume producer was recovered from the placed
rosters. The client F34 callback copies received authority; F60 phase names
and placement hashes are not executable restriction predicates. Activity
workers must join guide/capture boundaries independently. New native trials
must verify warning presentation, death/revive behavior, explicit clear during
reset, and rearm after fresh readiness, including travel and named-spawn
behavior for the narrow lifetime-map corrections.

## October 17 addendum: already-dead retry and review tooling

The split-room party fallback requires a separate acceptance check. The native
restriction veto at `003ab8c4..003ab8d8` clears player-status `+0x14` bit0 and
calls `0071c020`. That helper reads the proved respawn/revive delay functions
and installs counters at `+0x30/+0x2c/+0x34`. The no-pending branch from
`003ab9ac` decrements the respawn counter and can dispatch native client
event `0x52` at zero, subject to other native gates. Clearing Boolean0 removes
the future request's restriction gate; it does not recompute those existing
counters or prove immediate resurrection. No new server F12 injection follows
from this bounded trace. The adjacent `003ab020` decompile truncates at an
unrecognized vector instruction, so it supplies no complete rearm proof.

The read-only [native-state probe](../../../tools/rpcs3_respawn_state.py) reports
the cached restriction, outside-map status and countdown presentation. It uses
the existing supported Linux UUID, PID/start identity, opcode/mapping/stage/root
guards, sends no inputs, and needs no actor handle while dead. Six focused
offline tests pass; the probe has not been run against an emulator by this lane.
See [tool usage](../../../tools/README.md) for the bounded invocation.
The earlier `verification.json` hashes record the initial report snapshot;
this addendum and the added contract key postdate that receipt.

The subsequent [C06 load-epoch join](c06-load-epoch-contract.json) identifies
the prefix middle byte with schema80800c93's membership-load epoch. Exact
native setter/source/builder instructions and original Ishtar epoch0→1→2
packets establish a delayed pre-reset Started discriminator. It does not
identify the high Boolean or create a same-epoch reconnect generation.

## October 17 addendum: independent implementation review

The [actual registration inventory](registered-gameplay-inventory.json) starts
at the registry roots, including bespoke inline Lair, rather than a list of
named constructors. The [coverage review](independent-coverage-review.json)
joins all53 gameplay kinds and70 strike node registrations to their concrete
checkpoint rows and script death/cancellation/retry handlers. It records the
six managed unrestricted cinematic kinds separately and leaves Crota's nil
restriction policy unmanaged.

The review found and followed fixes for precommit Oracle-window loss,
Restoration/Warmind surviving-peer witness loss, and the promoted guest's
nonzero-slot solo qualification. The last fix postdates candidate1. A further
SABER ordinary-respawn mutation was sent to its owner; current strike peer
admission is capped at one, so its false-party fixture describes a script
invariant rather than an accepted two-client strike path. These source reviews
do not replace the root's exact-tree integration checks or native trials.

Two Lair travel phases still request restriction without a registered retry
and are masked by future-map lifetime preparation. Other retained strike map
mismatches and unresolved retail writers are listed explicitly. A callback's
true result is not counted as a successful native restricted interval. The
paired [native plan](../shared-party/native-plan.json) requires real survivor,
all-dead reset, promoted-guest next-death recovery, and already-dead split-map
ordinary-respawn observations. No emulator or host was accessed by this lane.

## October 17 addendum: raw timer byte clarification

Native00392820 copies Boolean0, Timer.Running and both timer floats
independently. It supplies no conditional showing that Boolean0 is required
for a countdown widget or a forced reset. The earlier descriptive `enabled`
label for cached `+0xc10` must not be used as that proof. The read-only probe
now calls this raw output `timer_boolean0`; all addresses and guards are
unchanged. Its six offline tests include Boolean0 false while Running remains
true. The shared owner is separately preserving managed Boolean0 when it
publishes a forced-timeout countdown.

## October 17 addendum: root candidate2 review

The [candidate2 coverage receipt](independent-coverage-review-candidate2.json)
supersedes the initial implementation-review cut. It matches the exact frozen
root manifest and all30 shared /52 strike leaves, plus the15 Venus/Mars and11
TTK gameplay definitions. Across all53 registered gameplay kinds, every current
intended-on phase has registered reconstruction. Lair travel and Pits before
Ghost deployment are now explicitly off; they no longer depend on a map
mismatch to mask an unsupported intended-on phase. Remaining exact retail
writer/volume and interim boundary limits remain separate from that result.

The failed-snapshot owner remains reachable until its complete follow-up
receipts. A changed Current retires stale receipts and hands its already
accepted initializer to the existing story plan, covering legacy and generic
coupled paths without another Current request. Actual transition tests also
reject replay of the retired snapshot. The ordinary allocation path, auxiliary
close isolation, promoted guest, C06 epoch and forced-timeout countdown fixes
were reviewed. Shared focused race verification passed41.715seconds before a
documented formatting-only change. Root's full exact-tree validation and all
new native acceptance remain pending; no host was accessed by this reviewer.

## October 17 addendum: candidate2 source closure and native release

The final candidate2 coverage receipt SHA256 is
`b849cc63dfdd75e0db7d230b1df36ed07a6041ab245746d9dd4580c9031540f5`.
All36 Earth/Moon leaves match the
[current Earth/Moon receipt](../earth-moon-story/source-manifest-current.json),
including the nil guards for the terminal-clock-only fixture. Together with
the30 shared,52 strike,38 Venus/Mars and29 TTK leaves, these joins close the
independent source review without a remaining actionable blocker. They do not
resolve the separately recorded retail boundary limits.

The coordinator reports candidate2 full Go, pinned staticcheck, Python576 tests
with14 skips, formatting/diff checks and server build passing. The released
server SHA256 is
`d78ab5c93d13f59187f1c2321b423064674eee7fda04aeb2206f99ea5a7fef5e`.
Wave1 single-client Dark Within and Queen trials are released. The paired
story trial remains behind both account releases; this reviewer has only
prepared its offline evidence commands and has not accessed a host or account.

## October 17 addendum: native ordering finding and stopped pair setup

The subsequent candidate2 Queen trial found a real ordering gap: native
Started arrived2.829ms before Current, and the scene constructor made that
received sequence its freshness floor. The
[ordering review](ordering-review.json) records the shared owner's general
arrival fix and the independent seven-leaf source review. It covers repeated
seamless returns, the existing written scripted-load sequence domain, and
failed-constructor scope/replacement. No actionable source blocker was found;
owner focused/race validation and the next exact build remain required.

With separate coordinator authorization, the
[paired setup receipt](../shared-party/preparation-stopped.json) records a new
isolated a795 network and three stopped containers. The original two-account
database is preserved; only its disposable clone's external follower RPCN
binding changes. Complete container configuration, distinct MACs, profiles,
binary, ELF and probe were checked. Only the new server and one Xvfb container
were briefly started for preflight, then stopped for candidate3. No emulator
boot, account login or native gameplay was performed by this reviewer.

## October 17 addendum: candidate3 lifecycle evidence and paired staging

The coordinator released candidate3 after full Go, pinned staticcheck,
Python576/14 skips, formatting and diff checks. Its server SHA256 is
`e8bf56631a7bcdda03e7568ef5b0798b0c41d348f517463109dd267c6b7a6d32`.
The seven-leaf ordering review also passed its exact focused/race checks. Queen's
native entry now arms restriction, but its actual enemy-damage death exposed a
separate gap: the current-world incident receives historical death accounting
without entering the owned primary checkpoint lifecycle. Shared remediation
and its independent review are in progress; recovery is not accepted yet.

The independent [hardware player-lifecycle receipt](hardware-player-lifecycle-flags.json)
joins two original Warmind death/respawn cycles. Ready and Started remain true
while raw player-core flag0x0A changes at death and respawn. Both world incidents
precede the primary F12 changes, unlike Queen's F12-first death. This supports a
scoped, order-independent join of actual primary state and owned incidents; it
does not establish a standalone native death getter. Primary sensed CharacterKey
is zero in that hardware flow, so it cannot replace authenticated slot ownership.

The [candidate3 harness preflight](../shared-party/candidate3-harness-preflight.json)
records isolated paired staging and setup-only friction. After explicit account
releases, the first client reached native Tower24 with camera0, real movement
and a guarded off predicate; the second client has now booted normally. Native
fireteam formation is authorized, while mission/death acceptance waits for the
next reviewed release. Neither paired recovery nor completion is claimed.

## October 17 addendum: frozen player-lifecycle review

The [independent lifecycle review](player-lifecycle-review.json) joins the final
seven-leaf shared manifest, original hardware fixture envelopes and exact body
bytes. It closes the current-world incident routing defect and the reviewed
ordering, duplicate, replacement, failed-publication and next-life cases. The
owner's exact focused suite passed40 tests in10.017seconds; its race suite
passed21 tests in76.517seconds with identical source hashes before and after.
The combined candidate still requires its own full checks and explicit release.

Pending personal respawn evidence may survive only a shared script sceneEpoch
change when every native admission field is unchanged. The actual primary's
ordinary scene reconciliation still follows its physical Current. The paired
native split case must therefore check stable scene/epoch behavior under input
from both peers, retained earned facts and usable populations, as well as real
ordinary respawn after the previously installed delay. No native recovery pass
is inferred from the offline dead-latch assertion.

Both paired clients subsequently reached ordinary Tower on candidate3. A
mistargeted roster action opened the native Send Invite interface; no send
confirmation or accepted fireteam was observed. After cancellation, the guest
reported Baboon/Weasel and later a sign-in availability error. A clean owned
guest-only restart recovered through normal sign-in, character selection and
Tower; the other client and server remained healthy. Character OCR missed the
visible Titan card, so verified bounded pad input selected it. This is recorded
as harness friction, separate from mission behavior. No party or mission was
formed. The coordinator then required a clean paired/server restart before
formation on the next fully checked candidate.

## October 17 addendum: pending-checkpoint respawn compatibility

The subsequent combined candidate5 suite exposed one compatibility failure:
`TestCheckpointStoryHandlerRetainsRespawnBeforeCountdownRetry` received no
publication at its expected retained-countdown retry. Independent review found
that the new lifecycle bridge consumed an owned primary respawn when its
already armed checkpoint was valid but a fresh F12 participant was unavailable.
The existing checkpoint observer deliberately retains that respawn before
retrying the older countdown. The candidate remained unreleased.

The narrow follow-up keeps that exact armed primary operation's existing
respawn continuation; current-world evidence still requires primary-state
corroboration. Canonical event deduplication precedes the branch so a consumed
historical respawn cannot discard a newer pending death. The original failing
test is unchanged, and an initialized Queen regression adds failed-clear retry,
post-completion world/primary duplicates and the historical-respawn/new-death
case. Different core, generation and world-source negatives retain the owner
fences. Source review found no further actionable issue; exact validation and
the next combined release remain required.

## October 17 addendum: final runtime and expanded race release

The pending-primary follow-up passed the unchanged failing clock test and its
new lifecycle checks. An expanded race run then exposed a separate cold test
setup timeout. An8-second stack located direct `c.arm` resolving maintained
package JSON before its first publication, without reaching the lifecycle
helper. The [clock setup review](clock-fixture-setup-review.json) verifies that
real native admission loads this catalog before initialized gameplay. The
fixture now performs that error-checked setup before starting its unchanged
10-second operation context. No assertion, readiness state or production
behavior changed.

The [final validation join](armed-primary-respawn-validation.json) verifies all
eight local/candidate7 source hashes, before/after race hashes and the exact
race log. The expanded race passed28 top-level tests in81.671seconds, including
all five original clock tests. Candidate7 differs from the fully checked
candidate6 runtime only in this reviewed test setup. The coordinator released
the candidate6 executable
`ed18963741d88c57869b017392fae29452b4acff79fa157aa0f78ac1ec7f94ad`
for paired native acceptance. Both clients and the owned server were cleanly
restarted with a preserved database and new trace; the four real recovery cases
are still pending and are not implied by these offline results.

### October17 independent scene-occurrence review

The paired candidate6 capture exposed25 shared scene changes during one56→48→64 traversal per player. The [independent review](scene-observation-review.json) joins the final five source hashes to the per-manager Current-occurrence fix. Repeated unchanged peer input no longer replays an old arrival; real revisits, reset/readmission readiness and failed-publication continuation remain supported. Scene observation uses a pure readiness check so it cannot consume sparse early Started proof needed by a later constructor. Exact race and native acceptance remain separate checks.

The paired [pre-door receipt](../shared-party/candidate6-predoor-native.json) accepts both native restrictions before Ghost interaction. It records the mixed simulator/initiator Ghost rejection and does not count the supported hop beyond the still-closed door as progression. Both clients later [returned to Orbit for inactivity](../shared-party/candidate6-idle-exit.json) during the review hold; no death or recovery case passed in that attempt.

The [exact validation join](scene-observation-validation-review.json) now closes the frozen five-source manifest, focused result and15-case race result (39.413s package time). Before/after/local hashes and both raw validation logs were independently matched. This does not replace the combined build or paired native recovery checks.

### October17 independent mixed Ghost review

The [exact source review](ghost-interaction-review.json) closes Earth/Moon's five-file frozen follow-up to the paired closed-door capture. The generic incident ownership predicate remains unchanged. The bounded DarkWithin path retains the actual simulator and authored target while admitting a validated same-room interacting peer. Each player keeps its independent native load counter. Pure readiness inspection and the existing durable interaction accumulator preserve one-shot F4/incident proof through ordinary failed publications. The actual host/peer failed-writer matrix and captured sparse Started path were reviewed; exact race, combined build and a new physical-door/native recovery trial remain separate gates.

## October 17 Queen reset follow-up

The actual Queen215 death reaches native Goal3 and empty Current, then reports
sparse State3/4 without State2. The server's exact State2 acquisition predicate
leaves it repeating Load2/Goal2. The recovered State producer computes2/3/4
from time and readiness; it does not require all three to appear on the wire.
[queen-checkpoint-acquisition.json](queen-checkpoint-acquisition.json) records
the original request fixture, last command/acknowledgement, exact code-range
hashes, proposed narrow predicate and pending native recovery acceptance. The
auxiliary world-retirement error is recorded separately; its causal role is
not established. The Venus/Mars worker owns the planner fix and regression.

## October 17 final Ghost validation join

[ghost-interaction-final-validation-review.json](ghost-interaction-final-validation-review.json)
independently joins all six frozen leaves and the exact49-row,91.611-second
race pass. The extra old test leaf now holds the same activity event lock as
production and cancels its deadline before unlock; assertions are unchanged.
Native mixed-role interaction acceptance and separate shared scene regressions
remain pending.

## October 17 Queen acquisition source review

[queen-checkpoint-acquisition-review.json](queen-checkpoint-acquisition-review.json)
joins the exact three frozen Queen leaves to candidate9. The explicit2/3/4
predicate, original raw-packet tests and receipt-bound failed-write continuation
are sound. Owner validation-log joins and a new native Queen reset remain
pending; the auxiliary lease observation is outside this patch.

## October 17 Queen validation join

[queen-checkpoint-acquisition-validation-review.json](queen-checkpoint-acquisition-validation-review.json)
closes the exact three-leaf source and log join: original-planner controls fail
both native sparse variants, fixed focus passes0.858s, broader checkpoint/state
checks pass10.964s and focused race passes8.278s. Only manifest status changed
after source review. Queen native recovery on the fixed build remains pending.

## October 17 Queen9 external identity binding review

[queen9-fixture-binding-review.json](queen9-fixture-binding-review.json)
independently approves the stopped Queen9 clone: all49tables retain exact rows
except one external RPCN user ID, the runtime profile matches the reserved
account, and strict signed authentication uses the matching public-key issuer.
No earned history or native completion was invented. Root separately released
candidate9; actual admission and recovery remain native validation work.


### October 17: Queen candidate9 post-acquisition boundary

[The independent follow-up](queen9-post-acquisition-review.json) confirms that the State3 acquisition fix was delivered (primary2010 Load2/Goal3), while final native Current32/emptyRequested/State5 never arrived. Two current-world streams left and issued fresh same-map Requested before primary acquisition. Their unbound retirement and unretained early Requested are concrete serving gaps under implementation review; causality for the missing native swap remains pending. Goal0 alone is not recovery acceptance. The complete stopped prefix and native swap callback provenance are recorded without peer keys or service tokens.
