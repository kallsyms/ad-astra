# Parallel early mission implementation

The user authorized parallel Astra mission agents with isolated worktrees,
servers and emulator ownership. This supersedes the older one-agent-at-a-time
repository guidance for this task. All live runs must use PPU LLVM and SPU
LLVM; configuration and runtime logs must agree.

Assignments:

- Restoration: work/restoration-20260917; a7950x container2; private server
  on Mac192.168.1.196 TCP8080/8443/10000/30001, UDP3074/3478.
- The Warmind: work/warmind-20260917; a3950x container2; isolated remote server.
- Shared scripting runtime: work/mission-runtime-20260917; no emulator access.
- Parent: integration, scoped package bindings and private provisioning.

Each agent has a sparse worktree. Existing captures are shared read-only;
new evidence has a mission-specific directory. Databases are cloned, original
profiles backed up, and only owned processes can be stopped. Distinct public
RPCN users prevent account-session interference. Credentials remain private.
The custom cycle-l RPCS3 build was copied to a3950x and verified SHA256
be149eae651d4452aded249d8ae6616685a533536fd37be1ffb90e134b6e733a.
The existing structural EBOOT provenance is
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

Shared runtime now supports per-mission command definitions without expanding
an activity-specific allowlist in the JavaScript host. Names and commands are
explicitly bounded, capability changes are detected on persisted-state reopen,
and replay/outbox validation remains transactional. See notes/mission-scripting.md.

Package catalog loading now discovers embedded activity catalogs automatically.
Named initialization binds registry/name/family within one scenario state and
rejects missing/ambiguous names, duplicate annotations and wrong schema types.
Current instance records take precedence over first-visit annotations. This is
initialization support, not a generic live sensor-delta writer. Tests exercise
real Guardian trigger names and state boundaries, constructor defaults, retained
values, schema mismatch and new activity catalog discovery.

Live mission outcomes will be appended after the agents complete their trials.

### Shared completion policies

Restoration and Warmind now use the same receipt/publication/Continue delivery
path as Dark Within and Guardian. Item metadata and destination buckets are
resolved through the package-backed inventory catalog. The observed Titan
pairs are explicitly preservation policies; this does not infer retail RNG.
Restoration: Scoutmail + Calcutta-LR1, history42, activity status163/value2.
Warmind: Gatewatch Type3 + Marshal-A1, history44, activity status167/value4.
Unrelated captured history flags are not copied.

June16 retail Restoration main5332 advances the quest with500XP; main5341
separately awards1800XP. Warmind main60760 advances the quest with500XP after
the last combat update; main60772 separately awards3700XP. The Warmind policy
now uses that observed completion amount instead of the1800 guide fallback.
The exact retail bonus/scaling formula remains unresolved. Quest advancement
is separate work from the mission completion receipt.

Focused BAP completion/reward and DB activity-award tests pass. Both new
missions are tested for receipt idempotence, pending results membership,
correct inventory buckets after Continue, and refusal to deliver on a summary
request or during active gameplay. These tests exercise the shared delivery
lifecycle, not proof of live mission completion.

### Shared admission investigation and quest persistence

The mission completion receipt now advances an owned campaign quest through
its package-backed successor and applies the separately observed500XP award.
The Dark Within/Warmind step retains its two distinct objectives and refuses
to infer an absent baseline. See2026-09-17-mission-quests.md. Scoped combat XP
policies account for850XP across22 Restoration kills and1685XP across63
Warmind kills; the scripts cannot choose arbitrary grant amounts.

Both remote clients passed login with PPU/SPU LLVM, but initially encountered
an undismissed Level Up tutorial and then an Earth map without selectable
mission nodes. Dismissing the tutorial through the native Flashbang purchase
did not resolve selection. No mission has reached in-world verification at
this point. The old Dark Within trial DB and a new tower-solo-gold DB both
reproduce the symptom.

The Sept10 story survey previously solved a similar selection symptom through
explicit diagnostic Amanda/Zavala bundles. Structural decoding of their sparse
selected-character history shows only slot154 becoming3 (Amanda) and slot691
becoming3 (Zavala), relative to the demo baseline. The current retired debug
HTTP route returns404; no bundle was sent in the current run. Restoration is
performing a backed-up isolated DB trial of those two historical prerequisites.
These are test setup changes, not proof of normal vendor quest completion.

A separate likely regression is the account projection dropping all fields7+
including account history at root10. Native account history is a distinct
2560-entry two-bit array, not character history. The Amanda bundle sets account
slots378 and1981. The active80a5f249 table has2352 records in its first array
(start0x30), a253-record account-offer array, and the previously mapped1628
character-source records at0x51d0. The first array maps account378 to public
70a306d7/runtime02fa and1981 to e1c59f0d/runtime1412. These mappings are an
inference from the table scopes; restoring account history still needs a live
A/B before attributing the Director failure to it. Durable storage/projection
is being implemented separately from the mission adapters.

### Sparse mission publication correction

Review found that quest advancement sent a full login inventory projection into
an active mission. It now sends sparse current inventory/equipment plus persisted
XP counters. An actual outbound-batch test then caught a second shared issue:
ProjectStoredProgression treated any membership field3 as a full snapshot and
injected initial participation at field7, including into otherwise sparse API
updates. Requiring the identity field0 as well preserves the existing full-init
sanitization without resetting membership-only updates. The retry/publication
test now checks post-enqueue wire fields6/7 remain absent and XP is present.
Focused mission, API inventory and participation tests pass.

The full Go suite passed at392451d. Staticcheck subsequently found two obsolete
single-mission wrappers; they were removed, and staticcheck passed atf51d7d9.
Further account-state and Sparrow changes require the final combined rerun.

### Coherent trial profiles and first live objective

The Director investigation was confounded by the test harness. Restoration's
local-account still used display name User_1 with RPCN identity
RPCS3_7KCJ0UIUcU. Correcting that name restored orbit level40/light8, ship and
subclass display. The same launch also used an explicitly owned Restoration
quest, so the earlier individual flag trials do not prove which prerequisites
were necessary. See the mission-specific setup receipts. Restoration then
launched through its normal Director card, and a real Ghost interaction at the
ship advanced both the visible objective and persisted script phase to
access_cosmodrome_network. This is the first live objective, not mission-end
verification.

Warmind's separate test profile used level40 with level-XP below that threshold.
Its backed-up identity/XP correction made Earth nodes selectable without
changing character history or adding scalar values. The actual Warmind card
is at the Forgotten Shore; an earlier Mothyards hover was not sufficient to
establish mission eligibility. It now selects normally through the controller.

Stored scalar unlock arrays were integrated from exact native demo baselines.
They are account-owned character state, not values inferred from quest counts.
Integration review caught membership-only updates receiving the entire array;
addition now requires the full identity/inventory snapshot, while existing
scalar deltas still project owned values. The actual outbound quest retry test
checks that sparse publication neither resets participation nor adds scalars.

The complete Go suite passed at623c8b9. Focused scalar/publication tests passed
after8d7e274. Staticcheck passed after03df5a3 corrected six capitalized error
strings in the Sparrow helpers. Read-only initialization review267d0a1 confirms
complete scoped package rosters but identifies missing squad AI-objective
references and object arguments in constructor-reset candidates; it does not
claim that roster completeness produces playable encounters.

### Combined checks after the first live interactions

Both isolated missions now have a real first Ghost interaction and visible next
objective. Warmind additionally persisted exactly one Sparrow grant/equip
receipt. Neither mission has reached end-to-end completion yet. A later Warmind
Patrol-derived teleport produced a black view; the Shore audit found complete
native host/source rosters and a subsequent empty bubble reference, without a
death incident. That endpoint is excluded from the next route. Apparent empty
armor slots were transient menu loading; the actual selected-character update
and settled menu both contain the equipment. See the mission-specific evidence.

At c6e6989, `go test -p 1 ./...` and `.d1/bin/staticcheck ./...` passed, as did
all26 `test_mission*.py` tests. These checks cover the combined implementation;
they do not replace the remaining live encounter and results-screen trials.

### Amplifier progress follows owned scan state

Review found a reverse-order UI issue before the live amplifier trial. The
script permits either terminal order, but the original per-terminal primary
rows implicitly encoded retail's ship-first order:57291 carries count1 and
remaining target45;57910 carries count2 and no remaining marker. Projection now
chooses primary objective/controller state by owned completed count, while world
object updates remain tied to the scanned terminal (44/cage1 or43/cage0).
A typed2510-bit objective delta synthesizes count and remaining family61 target;
coast-first retains target46. Native first-scan and completion records match
byte-for-byte, and tests cover either order and monotonic retries. A read-only
independent review confirmed every empty marker default and the separation of
stage-specific primary state from terminal-specific world state.

Outbox recovery uses the latest owned snapshot, as other progress projections
do. If both scans accumulated before successful delivery, both commands show
count2; an intermediate dialogue can be skipped. This intentionally avoids
restoring stale partial progress. Live reverse-order verification is pending.

### Per-player object state across mission streams

The Restoration investigation exposed omitted world player token updates. The
same bounded audit found Warmind omissions at amplifier initialization, each
scan, and terminal activation. Added the native mirrors and terminal primary
activation/clear rows; no world terminal-clear fixture exists in the audited
interval. The new typed token replacement preserves all unrelated authoritative
fields. Both the HUD marker and remaining player tokens now derive from owned
amplifier progress, including reverse order and retry after both scans.

The packed character binding previously used only by strikes now also applies
to Restoration and Warmind S05 state. Their membership mapping is unchanged.
Tests use a different live C03 character key and compare native entire bodies
for ordinary scan order. Reverse-order checks preserve unassigned players and
unrelated records. This is offline validation; neither current live trial had
yet established the causal effect of these mirrored token updates.

### Restoration K and the next controlled comparison

K delivered the owned world player token correctly, but the actual network
prompt still produced no second Ghost incident after Square. Thus the token
omission alone does not explain the blocker. The next matched trial adds native
primary2832/82 before2840: it starts two authored network sequences that were
previously omitted, while3265 already carried a later stop for one of them.
The sequence activation clock is native outer clock minus one. Current fast
navigation reaches this command below that clock, allowing the existing outer
clock lower bound to preserve the relationship. Slower runs still need explicit
embedded-clock rebasing; no arbitrary enum meaning is assigned to the value.

Native ship-completion to next-objective publication spans30.5seconds; the
adapter currently emits those commands together. This remains a separate
animation/timing hypothesis if the missing sequence starts do not resolve L.
The post-network3273 player clear and3403 named object/map-marker state are
also projected in native relative order, but occur after the current blocker.

Full `go test -p 1 ./...` and staticcheck passed at0a05572 before these final
Restoration rows. Focused native/player/Restoration tests cover the new rows.

## September 18 integration checkpoint

The owner worktrees and server endpoints stayed isolated: Restoration on
`a7950x`, Warmind on `a3950x`; each uses its own database, trace directory,
container and persistent Luna driver conversation. Both PPU and SPU LLVM are
verified in the live run records. The integration agent does not drive either
emulator. Runtime/codec work lands through independent commits and is picked
into a fresh owner binary only between trials.

Restoration Q completed the capture-backed mission, including actual combat,
owned quest advancement, mission/quest XP, rewards display and inventory delivery
on the established four-second Triangle hold. Its evidence and exact scope are
in `restoration-20260917-evidence/live-q-completion.json` and the Restoration
mission log. A short Continue press had appeared unresponsive; it was not a
server-side missing request. The real server defect was primary-stream liveness
after private entry; Q verified the generalized private-scene response path.

Q exposed two additional presentation defects. The gameplay character cache
needed an owned sparse level update alongside persisted XP; commit f6c0ced
supplies it. The private scene also overwrote cleared player statistics with
reference values. Commit e6b6bd3 persists primary-weapon kills from validated
incident2396 and republishes the whole23-value owned vector after subsequent
scene resets. The separate level/statistics logs preserve native evidence and
limits; fresh live display checks remain required.

Warmind M crossed the former Loading boundary with corrected private/public
member generations, produced actual first-room kills and emitted the pipe-room
door effect. The admission and combat receipts are under
`warmind-20260917-evidence/`. Completion remains a separate live milestone.

Typed local object authority now covers schemas80802140,8080279a and808014e4;
exact native-prefix tests exclude client-sensed suffixes. Warmind's opt-in
`objects` mode layers terminal/filter, door and destructible-array annotations
onto generated member initialization. Default admission stays capture-backed.
This is an empirical candidate, not a claim that package names recover mission
policy or that every subsequent encounter already works.

At e613380 the combined full `go test -p 1 ./...` and staticcheck suites passed.
Subsequent object-codec/mode integration has focused BAP/app checks; fresh live
outcomes are recorded by each owner as they occur.

### September18: death handling, publication and expanded live encounters

Restoration T exposed false advancement when player death produced late active
reports followed by squad cleanup clears. The adapter now persists an
interruption and requires an owned primary respawn plus fresh active/clear
witnesses. U verified that deaths retain the encounter, normal respawn resumes
observation, and the surviving enemies can be fought again. Its nine ambient
kills then correctly activated Archon. This is ordinary respawn recovery, not
a reconstructed darkness-zone checkpoint rollback. Final U results are still
pending at this checkpoint.

U also directly measured the same player's boosted vitality limits reverting
to baseline after XP even with the same-level integer omitted. Conditional
integer publication matches native rank crossings; it is not a health-assist
fix. The opt-in test helper now maintains a fixed100x limit from exact known
baselines without compounding, stops on identity changes, and journals writes.
The owner is hardening its pre-write compaction handling separately. No NPC
health, mission events or progression were injected.

Warmind N2 verified private admission, the first room, monitor49, both room02
squads13/15, and reinforcement16 through real combat. A quiet room was not
accepted as clear: the last Dreg was found and killed, then native squad16
sequence51 reportedraw2 after sequence50/raw4. The measured upper landing and
ordinary strafe produced both guard triggers. Defense and mission completion
remain pending. Evidence is in `warmind-20260917-evidence/n2-lower-encounters.json`.

A rejected N2 initialization batch exposed sensed schema808014b3 on array48.
Its descriptor defines one mandatory six-bit scalar with bias3. Exact decoding
now retains all38 records, including unrelated earlier inputs, and supports
native pre-destruction updates. No meaning or completion predicate was guessed;
the already-supported final destruction report has no dynamic values.
See `2026-09-18-warmind-array-sensed-schema.md`.

At fdba973, full `go test -p 1 ./...` and `.d1/bin/staticcheck ./...` passed.
All12 vitality helper tests also passed before the subsequent compaction change.
Logs remain local under the mission-parallel run directory; tracked receipts
and current notes preserve the relevant wire and live evidence.

### September18: generated Restoration recovery and Warmind inactivity exit

Fresh Restoration V completed with33 generated local records and67 retained
records. Actual combat produced13 kills,13 primary kills,4 precision kills and
one deliberate ordinary enemy death. The completed support witness survived
that death; the remaining groups supplied fresh active/clear evidence after
normal respawn. Actual results, Orbit and Character confirmed corrected counts
and level15. The two same reward identities moved from pending slots163/164 to
ordinary55/103 after Continue, with no pending rewards. XP increased by2865
(565 combat,1800 mission,500 owned quest). The dedicated V receipt and six
screenshots are under `restoration-20260917-evidence/`. This remains the first
supporting-wave implementation, not full retail reinforcement or checkpoint
parity.

Warmind N2 verified the first defense wave and four of the five second-wave
groups, reaching43 actual kills and zero deaths. The client then returned to
Orbit with the real STILL THERE dialog, controller stage36/error0x012. The
established gameplay watchdog uses the older digital/analog input timestamp;
continued firing and memory-based aim do not refresh ordinary stick activity.
This is an incomplete trial, not mission completion or a server liveness
regression. The survey instructions now require purposeful ordinary controller
movement between combat bursts. A fresh matched baseline replay and the
independent generated `objects` comparison continue on separate machines.

Full `go test -p 1 ./...` and `.d1/bin/staticcheck ./...` passed at9e9831a after
the partial-clear guards. Subsequent integrated changes throughb4a907b are
receipts/documentation only. The Linux next-trial binary built at9e9831a has
SHA256 `5952d76aadf96f1c9f66245d342e86bec8fb62681de9f029f6543ad5cb52513f`.
The native Mac listener equivalent built at3ec7d71 has SHA256
`e2543795e2f1d605256feb2f561819973d103e1a7b9142f2c9b934348b7dca56`.
These share runtime code; no running baseline binary was replaced in place.

### September18: sensor inspection tooling and bounded completion review

The read-only `d1-sensor-inspect` command now decodes live/native C06 traces,
retains connection and sensor identity, reports complete-batch failures and
partial trailing JSON, and optionally emits changed-record history. It does
not use the largest sensor sequence as a substitute for chronology. Explicit
server directions are excluded; legacy rows without a direction remain
accepted. Full `go test -p 1 ./...` and staticcheck passed after the direction
follow-up atd421087. Subsequent changes through190bd79 are documentation and
small evidence artifacts only.

A separate bounded read-only review through46905f4 found no new actionable
regression in owned encounter admission, phase and sequence guards, durable
command delivery, mission/quest receipts, deferred inventory delivery or
countdown retry. This is code review, not new failure-injection or live proof.
Known limits remain: reconnect recovery is not implemented, missing trusted
multi-objective quest baselines defer quest credit, and Warmind's new death
guard covers defense waves rather than the earlier pipe-room policy.

Both live owners continue on their exclusive hosts with PPU/SPU LLVM. The
generated Warmind trial has now cleared all three defense waves with51 owned
kills and reached the actual array objective. The captured N3 comparison has
cleared wave1 with28 total kills and continues wave2. Final array/results and
cleanup receipts will be appended after observation, not inferred from script
state or the earlier successful Restoration result.

### September18: generated Warmind complete through Continue

The independent a7950x `objects` trial completed all lower encounters, upper
guards, actual terminal deployment and three defense waves. Ordinary rifle
fire destroyed the exposed array; owned `warmind/array/3` was delivered at
12:14:09.550Z. Actual Mission End, Activity Rewards, Mission Summary and Orbit
screenshots were preserved and reviewed after integration.

Final state is51 kills/31 primary/4 precision/1 earlier public Shore death.
XP346095→351595 reconciles exactly:1300 combat+3700 mission+500 owned quest.
Secrets of the Fallen98b7 advanced to98b8. The same Gatewatch67c27e00aa774ff7
and Marshal677c28f159a36f2f identities moved pending163/164→ordinary55/99
after real Triangle4s Continue, leaving zero pending rewards. Root independently
read the live completion and quest receipts before Continue, then reviewed the
owner's final delivery receipt and screenshots.

This is53 generated local records plus71 retained records and later
capture-backed effects. Wave1 credited9 kills versus10 in the captured N2/N3
comparison; all required squads were active then clear. No cause is assigned
to that discrepancy. The final receipt also distinguishes initial player
vitality scaling from later refused ambiguous-component maintenance attempts.
No NPC writes or synthetic objective/combat completion were used.

Durable proof is
`restoration-20260917-evidence/warmind-objects-a7950x-completion.json` with
matching screenshots and wave-owner observations. The new measured array route
passes offline validation but has not yet been replayed; its notes require
the actual destroy-array phase and retain ordinary controller shooting.
The owner stopped its RPCS3/server/helpers and restored config.yml/rpcn.yml
exactly to its private backups. The a3950x captured comparison continues.

### September18: captured comparison complete and both hosts cleaned up

Fresh captured-initialization N3 also completed all three defense waves and
destroyed the array with ordinary rifle fire. Its replay of the array firing
route measured in the generated run passed in15.77 seconds. Actual results
showed52 kills/9 precision/0 deaths; the owned primary counter is46. A continuous
four-second Triangle hold left results and returned to Orbit; shorter inputs
were insufficient. Root reviewed the results and Orbit screenshots.

Root independently decoded the full primary trace through destruction: all1879
C06 batches passed, with array sequence3 disabled/no values at frame13416,
12:29:46.143885Z, then acknowledged sequence4/state2 at13432. Consistent database
backups establish XP347230→352765 =1335 combat+3700 mission+500 owned quest.
The owned98b7 step advanced to98b8. Continue delivered the same Gatewatch
6fafec38835fe1bb and Marshal6ca274c6bcaa3d3b from pending163/164 to backpack55/99,
pending2→0, without repeating XP. The audit is
`warmind-20260917-evidence/n3-independent-completion-audit.json`; the owner
receipt and screenshots are alongside it.

The combat award histograms differ between N3 and generated objects only by
one35XP credit: both have37×20XP,4×55XP and2×30XP; N3 has9×35XP versus8.
This bounds the earlier wave1 difference but does not identify the actor or
explain its missing player credit. N3 retained earned character XP from N2,
so this was not an identical-profile comparison. Each delta is checked against
its own explicit baseline; both owned the same Dark1/Warmind0 quest step.

The a3950x owner stopped its emulator, server, sampler and trace mirrors, then
restored config.yml/rpcn.yml/ipc.yml byte-identically to private backups. Both
owners report zero remaining owned live processes. Main integrates their exact
commits; README conflicts were resolved by retaining both route sets and the
new successful replay status. Offline array-route validation and `git diff
--check` pass. The full Go suite and staticcheck passed after the final Go code
change; later integration contains only routes, documentation and evidence.
No push or deployment was performed.
