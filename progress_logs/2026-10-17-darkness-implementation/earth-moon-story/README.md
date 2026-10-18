# Earth/Moon Darkness implementation — 2026-10-17

All 13 ordinary activities now have an explicit restriction policy. Eight
previously missing recovery paths have real cold-scene builders, reset adapters
and qualified retry handlers. Guardian stays unrestricted. The four existing
recovery policies retain their earned stage behavior. No native gameplay has
run on this tree yet.

| Activity | Restricted interval | True-wipe recovery |
| --- | --- | --- |
| A Guardian Rises | None; original hardware B0 remains false | Ordinary tutorial respawn |
| Restoration | Owned Dock104, Warp Drive/Dock/Archon | Restart Hangar entry; keep earlier scans |
| The Dark Within | Owned Lunar64 entry, before Ghost, through Hive combat | Restore cold gate and require Ghost again |
| The Warmind | Terrestrial72 infiltration and defense | Restore pipes/guards/door/terminal and first defense |
| The Last Array | Array72 station, terminal and defense | Existing current-stage retry; keep public Ghost pickups |
| The Dark Beyond | Temple24 after Guardian movie, Hive/court/final Ghost | Restart Temple combat; retain scans/movie |
| The World's Grave | Circle40 Kranox/key and Grave88 console/defense | Restart current area; retain earlier area's earned key |
| The Sword of Crota | Gatehouse96 combat, relic and Princes | Restart Gatehouse; keep Banuk; require fresh relic |
| Chamber of Night | Temple24 after movie; Grave88 ritual through shard | Restart current area; retain crack scans/movie |
| Shrine of Oryx | Wisdom104 and Shrine72 after Baron | Restart current area; retain Baron; reset local boss/core facts |
| Fist of Crota | Grotto120 approach and boss | Existing Grotto retry; retain Blade |
| Siege of the Warmind | Vault136 hall through boss | Existing earned-stage retry |
| The Wakening | Chamber80 only | Existing Chamber retry; early recovery registrations do not establish restriction |

[contracts.json](contracts.json) joins the phase boundaries to guides and the
[recovered native control](../shared-re/control-contract.json). Native F34
`RespawnRestricted` is map-qualified against F16 `MapBubble`; Initial lifetime
alone does not turn it off. Shared runtime owns publication, current admission,
party proof, clear-before-reset, fresh readiness and transport/write fences.
No activity introduces guessed bit literals. The four-second grace remains a
reconstructed server policy; original Ishtar countdowns independently support
four seconds there, without proving every activity's retail grace.

Original Dark Within capture now resolves the earlier guide disagreement:
F34 is prearmed, but Current64 entry46214 makes the native map predicate true
before Ghost46292/46312. Both `reach_skywatch` and later Ghost/combat phases are
eligible only in the owned Lunar scene. Public travel stays unrestricted.
Terminal phases, departure and the explicitly selected off intervals clear the
managed restriction; unsupported retail off-volume coordinates are not invented.

The three legacy Earth adapters retain their original cold constructors,
input and projection paths. Added scene/observation epochs distinguish new
attempts from reconnects. Exact committed F1/F4 records now fence the private
Dock, pipe, Ghost-door and terminal callbacks; rejected raw reports cannot
borrow a newly cleared interaction witness. Public auxiliary scan routes remain
intact. Dark Within retry restores only the original startup lifetime command,
without replaying opening cues.

Restoration's three original support parents still omit native generation.
Their initial-constructor classification requires fresh active-to-clear evidence
in the current observed admission; it is not an invented received generation0.
After an explicit Restart, strict received matching-generation proof applies.
The original omitted fields cannot establish an absent native lifetime identity;
future-generation raw highwater behavior remains a separate shared limitation.

New retry handlers and newly added eligible phases require explicit
`checkpointWipe:true`. Historical undefined-field fallback remains limited to
originally supported retry phases. `checkpointWipe:false` always blocks a true
wipe, while ordinary personal respawn/reconnect preserves surviving enemies and
earned progress. Whole-area reset deliberately clears local enemies, quotas,
doors, interactions and attempt facts while preserving earlier public/scenario
progress and personal statistics.

Focused actual-builder and script checks pass, including all managed cold/reset
packets, rejected/duplicate retries, fresh local progression, Restoration's full
original3664–4391 omitted-generation sequence after Reset, strict post-Restart
sparse negatives, and original Dark Within/Warmind C06 through the real core
commit and input path after Reset. Three older whole-write tests now construct
actual cold common controllers with `initializeClient:true`; their identical
retry/generation assertions are retained. Exact check receipts and file hashes
are recorded in `validation.json` and `source-manifest.json` at offline handoff.

[native-plan.json](native-plan.json) reserves an isolated a3950x trial. Its
copied profile/DB passes read-only identity, progression and equipment preflight.
Containers, network, server and emulator remain stopped pending the reviewed
combined artifact. The targeted proof is actual Lunar entry before Ghost,
restricted death, reset-off, cold gate recovery and fresh-readiness rearm, paired
with the read-only native restriction probe, HUD and traffic. No new native
restriction, refill or checkpoint acceptance is claimed. No commit or push.

2026-10-17 cancellation integration addendum: all12 checkpoint-capable scripts
now distinguish an exact `checkpointCancelled:true` precommit revive from an
unmarked personal respawn. Cancellation clears only the owned interruption;
it does not restart observation epochs, cohorts, doors, objectives or actors.
Restoration/Warmind preserve their live active/clear witnesses during the pending
wipe and keep accepting a surviving party member's final clear after another
member's ordinary death. Historical and solo personal cleanup behavior remains
covered. Guardian admission is explicitly solo (`StoryProtocol:false`, player
limit1, cooperative reservations rejected), so its existing personal hold stays.
The expanded focused suite passed699 test/subtest rows with no failures. See
[cancellation-addendum.json](cancellation-addendum.json) and the exact36-file
[source-manifest-cancellation.json](source-manifest-cancellation.json).

Read-only active identity checks supersede the proposed native account choice:
the assigned profile and proposed replacement are both in use by live unowned
a3950x emulators. [native-identity-addendum.json](native-identity-addendum.json)
records usernames and liveness only. No unowned process was changed, and this
trial remains stopped pending an unused identity and the combined artifact.

2026-10-17 final source review addendum: independent review closed the survivor
and cancellation finding with no further scoped issue. A broad shared check also
found an intentional terminal-clock-only runtime has no game script; the legacy
adapter now skips Resume/ReconcileScene for nil activity/game. The exact clock
regression plus owned adapter checks passed25 rows. The final36-file current
receipt is [source-manifest-current.json](source-manifest-current.json); earlier
receipts remain as dated evidence.

2026-10-17 retail strike support addendum: the separate source-only
[strike-retail-support.json](strike-retail-support.json) retains12 full-frame
stills (under1MB) with public footage provenance. Standard matchmade Year1
Devils' Lair shows shield-bar skull removal during both inter-encounter travel
segments, then explicit Darkness banners at The Blast and Devils' Lair entries.
Will has a positive Jovian banner before its roller door opens; its inspected
Skywatch HUD is hidden, so the off boundary remains unresolved. Taken King
SABER footage retains skull positives after Warsat completion through the hatch,
during coolant and at final arena entry; unsampled gaps remain unresolved.
No strike production edit or native acceptance is implied.

The replacement reserved native identity is now `RPCS3_vzMFq3fIFZ` (423109),
with source game/auth SQLite backups from the stopped verified Earth-strike
fixture. The public-only [native-identity-reassignment.json](native-identity-reassignment.json)
records provenance and successful account/equipment checks. Credentials remain
host-only. The earlier collision record is retained; no unowned instance was
changed. The trial still awaits the combined reviewed binary before launch.

2026-10-17 masked-travel source addendum: the retail support JSON now includes
seven additional full-resolution stills at old-scene completion boundaries.
SABER has decisive post-delivery evidence: “Arc energy discharged” followed by
“Locate the Breach Site,” both with a restriction skull in the Mine. The strike
owner added a narrow Map16 lifetime override for that earned travel window.
Will has an ordinary shield bar without skull in the Terrestrial return corridor;
its exact objective-switch frame is still bounded. Pits supplies post-open-gate
restriction in the original room, and code inspection corrects the initial mask
premise: reach-phogoth is phase2/Map12; phase3/Map5 belongs to reach-pits only
after route-5 admission. Existing Pits behavior is corroborated, with no map edit
needed. Numerical retail C15/volume thresholds remain unmeasured. This worker
made no strike production edit or native run.

2026-10-17 candidate2 native addendum: **Dark Within targeted boundary accepted**.
The actual ordinary165 client crossed56→48→64 and showed a restriction skull
plus the closed Ghost gate before any interaction. A real incoming-combat death
started the four-second countdown, published explicit off before the new epoch,
then rearmed after fresh actual Ready/Started. Exactly one retry restored the
zone entrance, control and closed gate. A new real Ghost interaction reopened
the door. No combat protection, Super, enemy health or mission sensor assist
was used; guarded measured travel was used. Both owned containers and the
emulator are stopped, and the assigned account was released for the paired
trial. See [native-dark-within-candidate2.json](native-dark-within-candidate2.json)
and its compact wire/probe/readiness/route evidence. Reverse64→48, party reset,
full mission completion and Restoration native refill remain outside this pass.

2026-10-17 paired Ghost correction addendum: the native pair exposed host
reporting Subject plus a distinct guest initiator in2805. The strict generic
ownership check rejected that valid mixed-role report. The bounded Dark Within
fix preserves the reporting simulator and committed privateF4, then qualifies
the guest through exact admitted primary/current-life membership and the
source-qualified target token. A reusable mission-only participant primitive
keeps readiness inspection pure. Valid one-shot proofs survive ordinary failed
publication through the existing durable journal/outbox; both writer failures
and both proof orders are covered. Generic ownership and other callers were
not migrated. See [ghost-candidate8.json](ghost-candidate8.json),
[source-manifest-ghost-candidate8.json](source-manifest-ghost-candidate8.json) and
the final validation receipt. This corrects an observed paired native blocker;
new native gate-opening acceptance remains pending ordinary relaunch.

2026-10-17 final Ghost validation addendum:49 focused test/subtest rows pass.
The first broader race run exposed an older Warmind direct-call fixture missing
the production activity lock; its assertions were preserved while matching
that lock and cancelling its timer before release. The corrected exact scoped
race run passes49 rows with zero race reports (91.611s). A source-preserving
Go overlay restores the old busy rejection and fails all four one-shot
writer/order cases, demonstrating the negative control. The original five-file
freeze remains unchanged; [source-manifest-ghost-final.json](source-manifest-ghost-final.json)
adds the sixth test-only leaf and joins [ghost-candidate8-validation.json](ghost-candidate8-validation.json).

2026-10-17 paired restriction and local recovery addendum: the accepted pair9
trace exposed a separate applicability bug. One player remained in Lunar64
while the other visited public Skywatch48; the shared script scene changed and
incorrectly cleared the first player's restriction. Policies now receive the
receiver's actual admitted scene index separately from shared earned state.
The script snapshot remains shared and is never rewritten to imitate a player's
location. Existing phase, completion, native map, delivered authority, reset and
fresh readiness requirements remain in force.

Recovery required the same separation. A server-qualified death selects one
unambiguous existing checkpoint scene for the player's exact Current and shared
phase, then journals that immutable target with the accepted interruption.
Qualification, arm, actual retry and cancellation use that target. Shared
traversal is preserved until the completed native reload performs its real retry.
Ordinary reconnect retires obsolete native-life target metadata while preserving
earned progress; independently earned forced failure remains retry-required.
Lair reconnect retires only that metadata and retains surviving squad witnesses,
counts, sequences and pending earned commands. Historical events without target
metadata keep their earlier behavior; unmanaged Crota remains outside this path.

When an entirely dead admitted party occupies incompatible maps, the shared
fallback component delivers restriction off and permits ordinary respawn. Its
suppression lasts until off is received, a real respawn is accepted and a newer
matching live player report proves readiness. Same-room parties retain one
shared retry. Actual Current occurrence distinguishes an out-and-back visit
from the earlier lifetime, including failed frozen publications.

The retained solo reset prefix also exposed release routing before group
crossing: an active checkpoint's owned C19/C20 must reach its controller first.
An exact operation/core/generation/source classifier preserves ordinary foreign
C19/C20 and all C1a crossing traffic before pending cancellation or write retry.
The negative control fails all three unrelated packet kinds on the earlier
source. No native reset payload, allocation mask or generation was changed to
make the test pass. See [the final source manifest](participant-local-recovery-source-manifest-final.json)
and [the preserved initial race receipt](participant-local-recovery-race-initial.json).
These are offline reconstruction and transport checks. New paired native
same-room reset, split ordinary respawn and survivor recovery remain pending.

2026-10-17 local recovery validation addendum: the stable migrated game suite
passes (29.130s). Exact93-source focused protocol checks pass (4.356s), and its
race run passes38 rows across21 top-level tests with zero race reports (55.334s).
The final two-leaf routing correction passes its normal controls (2.633s) and
race run11 rows across4 top-level tests, zero race reports (28.175s). All94 final
owned hashes match before and after the narrow race. See
[participant-local-recovery-validation.json](participant-local-recovery-validation.json)
for commands, source joins, independent reviews and the distinction from root's
whole-repository integration and future native acceptance.
