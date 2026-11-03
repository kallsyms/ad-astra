# Runtime capture replacement

Inventory date: 2026-09-26. This is the working checklist for replacing runtime
capture replay. Static serving conversion is complete. Remote bootstrap, creation,
solo/shared Tower continuity, Moon/Mars startup, and Venus world entry/movement
have passed bounded checks. The historical mission gameplay matrix and bounded
solo checkpoint recovery now pass. Shared Tower join/rejoin/migration and bounded Moon/Mars/Ishtar destination
checks also pass. Final current-tree validation and capture-free image checks
pass. The demonstrated pre-removal parity checklist is complete; destination
results and optional checks retain their documented scope.

Acceptance clarified by the user on October 2: offline checks should establish
that prior world state and actual inputs produce the expected behavior, state
transitions and responses. Exact capture bytes are useful evidence, not a
completion requirement. Fresh serials, counters and dispatch timing may differ;
validate affected behavior in-game. Missing responses, premature state changes,
incorrect ownership and lost writes remain defects. Do not add capture-specific
scheduling or pursue retail random seeds solely to eliminate numeric differences.
The historical native mission matrix and final current-tree checks below now pass.

The [October 2 startup audit](../progress_logs/2026-10-02-startup-state-semantics.md)
restores preceding sparse objectives and timers in the offline state loader.
Dark's opening objective passes through logical Phase1, Venus and Restoration
through Phase2, before Phase3 with waypoint data; a universal intermediate gate
is not established. Native Ishtar now confirms the generated initial objective
and waypoint; native Dark J confirms the initial HUD,
real trigger/Ghost progression, combat, results and ordinary return to Orbit.
Its two omitted local Lunar phase triggers are corrected through named
first-entry policy that preserves live state across refresh/re-entry. The coincident Cosmodrome respawn timer rearms
at 300-tick intervals across both Dark and Restoration, independently of their
objectives. Its next deadline is not reached by the isolated startup audit's
declared dispatch clock, so that comparison cannot require the captured rearm.
Ambient respawn policy remains a separate encounter question.

Current completion checklist (October 3):

- [x] Restore the eight original non-City entry producers through shared typed
  events and successful membership publication.
- [x] Publish Current-driven phase notifications and scene initialization through
  the existing snapshot write receipt; validate Guardian through real combat.
- [x] Classify remaining phase-announcement differences against required
  behavior. Guardian D completes the affected intro/inside transitions without
  copying the captured false/false/true startup burst; its unknown flag remains
  unnamed. Other mission Current/scene transitions use the shared typed producer
  and remain covered by the native mission checklist below.
- [x] Allow initial scripted scene publication before an authored phase exists;
  commit its occurrence on delivery and emit phase notices only for selected
  phases. Fresh Dark/Restoration/Warmind admission, failed writes and duplicates
  pass behavioral checks. Dark J confirms the affected native path.
- [x] Retry observed scripted startup on ordinary owned traffic, and commit its
  Started flag only after ready-event dispatch and outbox delivery succeed.
- [x] Correct destination cinematic and Lair countdown/respawn delivery loss
  through existing frozen publication receipts and retained one-shot input.
- [x] Audit remaining scripted entry gates offline and restore named local
  Lair Rocketyard/Refinery and Warmind Shore enables. Actual entry, retained
  authority and companion routing checks pass; native mission checks remain below.
- [x] Share Lair's activity-wide global definitions between first admission and
  checkpoint registration while retaining live values during travel. Preserve
  failed first-heartbeat publication through existing baseline receipts.
- [x] Restore four Cosmodrome first-primary globals using verified authored
  private-area ownership, typed object tokens and retained initial timer policy.
  Restore named Ishtar ambient music on first area registration with independent
  July28/30 support; later stop/source/clock state survives travel and replacement.
  Native script producers remain unrecovered; no broad group1 or autoplay rule.
  See the October2 authored-initialization log for evidence and behavioral checks.
- [x] Classify Dark's startup timing/grouping against independent prior state
  and native J's initial HUD, real triggers and complete mission.
- [x] Finish bounded Venus/Ishtar first-HUD and music-preload checks. Native
  entry shows FIND THE RESEARCH SITE, waypoint,350 initialized sensors, movement
  and ordinary return to Orbit. Actual Requested224 produces typed map28 music
  Start0/Marker0/null-source authority. Its resource is not loaded in Current80,
  so running-component/audio output remains unclaimed. Offline handoff preserves
  all89 final sensor identities, Current, latest identity and separate ownership;
  the intermediate retail withdrawal order remains unproven, not a fitted gate.
- [x] Separate the optional strict Dark packet-window diagnostic from behavioral
  acceptance. The exact handshake, required activation set, independent resolved
  objective/tutorial state, primary ownership, retained timer/world identity,
  delivered startup and duplicate silence remain enforced. Grouping/contexts/
  absolute clock differences are diagnostics. Optional and existing behavior
  checks pass; production is unchanged. See the
  [audit cleanup](../progress_logs/2026-10-03-startup-audit-acceptance.md).
- [x] Validate Guardian combat, ship/results, ordinary Continue, both City movies,
  automatic Tower arrival and movement using complementary historical-state D/F
  trials. F isolates the City-only correction after D's completed combat.
- [x] Validate Dark Within through real triggers/Ghost, attacking enemies,
  ordinary death/respawn, actual Wizard kill, results, two delivered rewards and
  ordinary Continue to populated Orbit. J uses disclosed guarded player travel
  and bounded player vitality assistance; no NPC/progression edits.
- [x] Validate Restoration through both real Ghost scans, nine ambient kills,
  Riksis/support combat, partial-clear retention across actual death/respawn,
  results/rewards and ordinary Continue to populated Orbit. W completed with
  thirteen kills, six precision kills and three deaths using disclosed player
  travel/camera/vitality assistance. Both rewards and owned quest advancement
  persisted; owned runtime stopped and baseline restored. See the verified
  [W proof](../captures/rpcs3/analysis/20261003-native-restoration-w/proof.json).
- [x] Validate Warmind through real Sparrow/amplifier/terminal interactions,
  approach encounters, all three defense waves, rifle destruction of the Fallen
  Tap, rewards and ordinary Continue to populated Orbit. X completed with 51 kills,
  7 precision kills and 1 public death on the unchanged production build; disclosed player
  travel/camera/vitality assistance. Both rewards, history 44 and owned quest
  advancement persisted; owned runtime stopped and baseline restored. See the
  verified [X proof](../captures/rpcs3/analysis/20261003-native-warmind-x/proof.json).
- [x] Validate the historical Devils' Lair combat, results/rewards and departure.
  AC completes all three mesh layers, Walker, ten guards, two fresh health-driven
  reinforcement rounds and Sepiks through actual combat; ordinary Continue
  reaches populated Orbit. Two rewards, history71 and mission2200XP persist.
  Player travel/camera/vitality/super assistance is disclosed; owned runtime is
  stopped and baseline restored. See the verified
  [AC proof](../captures/rpcs3/analysis/20261003-native-lair-ac/proof.json).
- [x] Validate isolated-solo Lair checkpoint countdown/reload through bounded
  Refinery death/recovery and post-reset Ghost/enemy activation. AD preserves
  one actual rifle kill through automatic recovery, renews player ownership,
  and spawns ten fresh enemies after a second Ghost interaction. Its final
  incidental death is separately recorded. See the verified
  [AD proof](../captures/rpcs3/analysis/20261003-native-lair-ad/proof.json).
  Six generated entry/checkpoint bodies also pass independent native decoding;
  Blast/Lair checkpoint variants retain scoped offline coverage.
- [x] Correct Lair's stale lifetime on authored scene entry. Native Y delivered
  enabled Refinery triggers but retained Playing phase0/map20 after Current152;
  historical AC delivers phase1/map19 before local reports. Verify a typed
  Current-driven transition offline, then repeat the affected native run. Z
  confirms the phase correction on the wire; AB now reports real Refinery entry
  and barrier progression after the separate AI/filter corrections.
- [x] Correct AI array encoding to native per-entry presence plus7-bit value.
  AA initializes all four AI and all21 object controllers; independent decoding
  consumes all179 scene records through the terminator without record skips.
- [x] Initialize lazily loaded full object filters using the shared full-authority
  reset policy. AA leaves only filter67 pending: its earlier global publication
  preceded resource loading, and later reset=false updates cannot initialize it.
  Retained predicates survive refresh; AB initializes all68 local controllers,
  reports actual Refinery entry and reaches the ordinary Ghost interaction.
- [x] Exercise changed shared Tower join/rejoin/migration. Both clients render
  each other at initial entry, guest rejoin and original-host return after
  loaded-survivor migration; fresh entity allocations preserve survivors.
  Both clients have effective LLVM evidence and owned cleanup is complete.
  See the [shared Tower proof](../captures/rpcs3/analysis/20261003-native-shared-tower/proof.json).
- [x] Exercise remaining destination paths. Moon/Mars naturally retire their
  cinematics, initialize all loaded sensors, permit actual movement and return
  normally to populated Orbit; Ishtar likewise returns normally. See the
  [destination proof](../captures/rpcs3/analysis/20261003-native-destinations/proof.json).
- [x] Classify the existing Mars exit observation: present ordinary departure
  passes without a restart; the September26 stall remains historically
  unclassified. No earlier successful baseline or causal fix is invented.
- [x] Fill missing legacy explicit-demo native/account baselines through additive
  migration8 shared with fresh seed initialization. Preserve present values,
  possessions and earned receipts; skip created/imported provenance and ambiguous
  multi-character account baselines. SQLite/PostgreSQL17 and race checks pass.
  This remains separate from historical fixture reconstruction or profile replay.
- [x] Run current-tree validation and review capture-free packaging. Formatting,
  pinned staticcheck, full SQLite/PostgreSQL17 suites, Python/Node/browser checks,
  and game/auth AMD64/ARM64 build-and-smoke checks pass. Six optional Python
  schema checks require a local proprietary ELF and remain explicitly skipped.
  Source/proof manifests are durable; all owned test processes are stopped and
  baselines restored. Final source differs from the latest native build only
  in three test files. See the
  [final validation](../progress_logs/2026-10-03-final-validation.md).

Exact retail serial seeds, encrypted bytes and clock samples are diagnostic
comparisons, not extra completion requirements. Reliable server-as-peer world
replication was not part of the demonstrated pre-removal baseline.


The September29 Guardian trial B reached weapon acquisition, an attacking ship-room
NPC, departure movie retirement and results, but is not a parity pass. All final
groups cleared with only one recorded kill, and Continue reached Orbit without
automatic City selection despite a reward-delivery exchange. Repeated full-scene
C06 replies are a confirmed difference from the prior handler. The
[bounded feedback correction](../progress_logs/2026-09-29-sparse-feedback-publication.md)
removes ordinary scene echoes and orders deferred changes through actual write
receipts. Destination startup snapshots were subsequently replaced by the staged
publication described below. The relationship of prior refreshes to
the remaining group clearance is still under investigation. Matched catwalk and
rifle-pickup screenshots from current trial C and historical P show comparable
lighting; those views do not demonstrate a lighting regression.
The first inspected group clear followed a valid kill; later group clears followed
an unclassified combat event, which still needs native interpretation. The
[next static comparisons](../progress_logs/2026-09-29-native-mission-matrix.md)
cover sensed group history and the delivered ship/progression resources. B used
a freshly created character with fewer starting history flags than the successful
pre-removal run. Its native pre-City history40/41/610/673 and ship item agree with
the historical counterpart; the verified original Q database provides a separate
input baseline for the next historical-parity trial. That comparison does not
establish a fix for fresh B's missing handoff. Trial C subsequently used that
original Q baseline and also returned to shipless Orbit after Continue, so the
starting-history difference alone does not explain the missing transition.
Its combat trace records one real kill, then explicit player death followed by
remaining group cleanup and departure while Rahn was still visibly alive.
Guardian's completion predicate lacked death interruption before removal too.
The [bounded lifecycle fix](../progress_logs/2026-09-29-guardian-death-lifecycle.md)
now rejects cleanup as victory and allows fresh activity after owned respawn;
the recorded handler regression fails with the old script and passes with the
fix. October 2 trial D now confirms ordinary respawn and fresh activation of
unfinished groups after re-entry, with a subsequent real kill while the prior
earned group remains completed. Trial D then completed combat (ten kills, four precision kills, two deaths),
received the ship reward and reached City automatically through ordinary held
Continue. Both City movies retired naturally. After visible first-visit notices
were acknowledged, the client remained in ship-equipped Orbit; automatic
City-to-Tower handoff was D's remaining native gap. Hardware and successful native P
both publish City's selected-activity successor edge with history41 before the
second movie; D publishes the history but omits that edge. The City caller now
uses the shared exact-admission completion receipt. Actual-writer tests cover
partial failure, canceled waiting followed by successful delivery, retry without
duplicate history41, and withholding the second movie until delivery. This fix
is not in D's binary. The subsequent [native F proof](../captures/rpcs3/analysis/20261002-native-city-f/proof.json)
closes that gap from a legitimate post-Guardian/history41-incomplete checkpoint:
both movies retire naturally, the client automatically selects Tower, and the
rendered character walks7.630m with91.932s of connected dwell. History41 is awarded
once, the ship remains equipped, and no rewards are pending. The diagnostic
selector compiled into this test binary never activates: decoded client requests
already select City, then Tower. No gameplay assists or post-launch selection
input were used. D/F are complementary runs, not a claimed uninterrupted run of
the final binary. Both trials' owned processes are stopped and settings restored.
Neither B nor C is a full mission parity pass. The [shared activity-edge correction](../progress_logs/2026-09-29-activity-completion-edge.md)
removes a premature readiness-triggered transition that native code uses for
authored follow-on activities. Four hardware activity fields and the complete
23-byte status child from the successful old server now match independently
generated completion output. D/F now establish the affected City/Tower behavior;
full resource framing is outside those byte comparisons.

The [destination startup checkpoint](../progress_logs/2026-09-29-startup-publication-stages.md)
now gives Venus, Moon and Mars launch-owned frozen publication plans. Ready
publishes lifetime/live player; starting publishes lifetime/configured roster;
Playing starts a world-owned clock only after the complete write. Failed writes,
replacement recovery and one-shot cinematic retirement during a blocked write
have actual-handler coverage. The independent July28 oracle matches Ready 2/2
and Playing 18/19 ordered records with matching row counts and contexts, but
complete windows remain 0/2: dispatch sequences and the earlier fully populated
Venus objective differ. This is not by itself proof of early gameplay progression. The subsequent scripted checkpoint extends shared
startup stages to scripted missions and samples status/terminal clocks from the
retained world clock. A Dark Within controller response is byte-exact from prior
Playing state and a declared pending stage. The full startup window still differs,
but the October 2 audit separates earlier objective presentation from an ambient
timer deadline; neither is established as a missing startup transition. See the
[scripted checkpoint evidence](../captures/ps3/analysis/peer-parity-20260929/startup-scripted-checkpoint.json)
for exact source and scope. The subsequent
[pause checkpoint](../captures/ps3/analysis/peer-parity-20260929/gameplay-clock-pause-checkpoint.json)
adds same-world pause/resume to actual Lair checkpoint reconstruction, preserving
accumulated time and receipt ownership. Nine clock/reference spans across three
re-entries match captures, including three complete sparse scoreboard records;
complete checkpoint windows remain unproven. The
[Guardian startup checkpoint](../captures/ps3/analysis/peer-parity-20260929/guardian-startup-publication-checkpoint.json)
separates observed cinematic intent from published authority, shares startup and
clock stages, and preserves one-shot changes through failed writes/replacement.
It matches nineteen handshake records, the intro object record and one complete
movie response; complete handler windows remain 0/2. The Ready audit omits
same-frame C24/C15 inputs, so its missing companion rows are not yet a proven
serving omission. The [outro continuation checkpoint](../captures/ps3/analysis/peer-parity-20260929/guardian-outro-continuation-checkpoint.json)
now retains final retirement intent through failed/late writes and replacement,
publishes one frozen countdown, and retries results from the existing outbox.
Shared recovery can restore affected globals from preceding authored scene
history; missing locals and never-prepared globals remain blocked. Eight actual
writer/replacement scenarios pass, including failure after results dispatch.
This is same-lifetime recovery, not process-restart or complete capture parity.
The subsequent [load-publication checkpoint](../captures/ps3/analysis/peer-parity-20260929/guardian-load-publication-checkpoint.json)
separates client load observations from server load application. Ready can precede
load completion. The subsequent [compound checkpoint](../captures/ps3/analysis/peer-parity-20260929/guardian-compound-load-checkpoint.json)
corrects the overly strict separate-load-write requirement: May739 publishes
Playing before its final server-Goal0 membership row. Guardian now prepares both
inside one frozen operation in that order, retaining protection against unrelated
startup overtaking failed load work. Published authority and clock commit only
after the whole write; newer observed incidents and replacement retain their
own intent. Pending application survives failed writes and validated replacement,
and retained startup input resumes without repeated client reports. City and
Guardian ship-load consumers share that boundary. Full Ready input windows from
May and July30 match all six selected-response bodies and contexts given explicit
simulation clock inputs; immediate-dispatch diagnostics still differ only in
their sensor sequence. This is conditional state-plus-dispatch parity, not a
reconstruction of retail scheduling or encrypted framing. The earlier sensor-only
Ready audit's load0 assumption is not the actual May prior state. The
[intro chronology checkpoint](../captures/ps3/analysis/peer-parity-20260929/guardian-intro-chronology-checkpoint.json)
now makes the first movie's successful retirement receipt release second-movie
intent into a separate frozen publication. Both captures' two complete responses
match with explicit per-stage simulation samples. July's keepalive is included
as queued concurrent input; its exact processing order relative to the second
write is unconstrained and it is not an activation prerequisite. No fixed11/15-tick
wait was introduced. The compound encounter oracle restores prior globals730 and
pending actual C15 from728, then processes every request731/736/737. All nine
complete responses and contexts match with explicit simulation sample388;
immediate dispatch matches eight. The [wider queued-state audit](../captures/ps3/analysis/peer-parity-20260929/guardian-prior-global-queue-audit.json)
matches all eleven responses from cutoff728 when earlier typed globals717 are
explicitly supplied as an already prepared refresh, alongside simulation tick388.
No serving change is needed. The historical cause of that queued refresh is
unrecovered; without that extra prior-state input the diagnostic still lacks two
rows. Other captures reject a universal old-global echo on Current. The subsequent
[City checkpoint](../captures/ps3/analysis/peer-parity-20260929/city-owned-publication-checkpoint.json)
uses the same observed/published cinematic stages and whole-write receipts.
Second-movie startup now follows C24 acknowledgment of the actually published
applied-load revision, correcting the unsupported C30 trigger. History41 refresh
must finish writing before startup; its durable award remains idempotent across
failure. Ready, cinematic handshake and each movie stage have complete selected
response matches given explicit earlier pending state and dispatch samples.
The combined initial movie window still differs by one tick. The subsequent
[City event checkpoint](../captures/ps3/analysis/peer-parity-20260929/city-activity-events-checkpoint.json)
(`f75564cc`, 1268 source files) adds typed entry, phase and result events.
First retirement matches five complete selected responses and final retirement
matches three with explicit dispatch samples. The phase 1 result operation
matches all five responses without a supplied clock adjustment. Entry matches
envelope fields and the payload after its unexplained initial 32-bit serial,
from explicitly published membership. Native F now validates the City lifecycle
with its fresh initial serial; recovering the retail random seed is unnecessary.

The [shared withdrawal checkpoint](../captures/ps3/analysis/peer-parity-20260930/withdrawal-checkpoint.json)
now preserves pending globals across leave and orders the complete City unload:
ownership, membership, entity claim, then two globals. All five responses and
contexts match with explicit dispatch tick 250; immediate dispatch matches four,
with only the ownership-response clock differing. The earlier apparent extra
claim came from a comparison cutoff that misunderstood the original loader's
response floor. The claim itself was correct. Whole-write ownership, failed and
late writes, newer membership, different-source releases, same-world replacement
and repeated replacement now have behavior coverage. Recovery is an in-memory
server policy; native replacement acceptance remains queued. Exact encrypted
framing is not an acceptance requirement. Ishtar and Patrol's wider handoff
diagnostics remain open.

The [original event-site inventory](../captures/ps3/analysis/peer-parity-20260929/activity-event-original-sites.json)
finds 21 S12 rows in 19 registered replay definitions, all using the three
recovered layouts. The [direct-loader inventory](../captures/ps3/analysis/peer-parity-20260930/activity-event-direct-loaders.json)
adds Guardian's inside phase event, bringing the identified total to 22 physical
rows. Three City rows and the eight original non-City entry rows are restored
within their documented scopes; eleven captured phase rows remain under review
for their distinct lifecycle behavior. Their literal count is not an acceptance
requirement. The accepted
[shared entry checkpoint](../captures/ps3/analysis/peer-parity-20260930/shared-entry-review.json)
(`eda94b4`, 1274 source files) derives one entry occurrence from successfully
published member binding fields. Both split-field orders, failed writes, frozen
retry and immediate Tower/Lair publication have behavior coverage. All eight
entry oracles match their envelope/context and non-serial payload fields.
Unknown category fields remain explicitly bounded to the evidenced selections
after authored-data and native investigation. This is not a complete admission
or native gameplay claim. Seven outstanding true phase notices accompany owned
scene entry; Guardian's intro true notice precedes loading and is a separate
activation case. The September inventory's assertion that all eight follow
Current is superseded by this October 2 correction. Other inspected direct loaders filter sensor updates or consume
record-only data, whose full-window parity remains separate. The 23 additional
retail events in the six-source survey are outside the registered replay bursts.
Direct destination/Lair adapters and shared-guest startup also remain open.
The October 2 scene slice now emits typed phase notices through the existing
frozen snapshot owner, committing scene initialization only after the whole write.
Actual-handler tests cover failure/retry, replacement, fresh Current before
baseline completion, duplicate/ordinal-only updates, departure/re-entry and
matching versus unrelated purge. Full BAP and focused race checks pass. The
fixed native candidate is source `3552b087` (1276 files), binary `ba2e0e1f`;
Guardian trial D ran from the historical Q database and passed
scene transitions, rifle pickup, death/respawn/re-entry, actual encounter
completion and natural ship/City movies. Its missing City successor edge was
subsequently fixed and validated by F's automatic Tower arrival and movement,
as described above. Both owned trials are stopped and restored.

The shared [idle publication checkpoint](../progress_logs/2026-09-29-sensor-idle-publication.md)
now matches three complete two-row results windows (Restoration, Dark Within,
Warmind) in the June16 run, including message order, bodies, sensor clocks and
outer contexts. Inputs are earlier typed state and a successful publication
receipt, with an explicitly declared clock origin. A per-admission deadline
replaces request-driven status echoes; already-due idle work precedes a new
story/Guardian publication, and completed gameplay clocks are not resent by
idle updates. Seven independent captures support the 30-tick idle sequence
interval. Original server dispatch timing, retail ciphertext and TCP grouping
are not proven by this comparison. Full historical mission gameplay remains
required; this checkpoint is static acceptance only.
Capture-free deployment cleanup is complete. Repository/image checks passed
against the source snapshot in the [deployment record](../progress_logs/2026-09-27-capture-free-deployment.md);
the final parity tree still requires its own complete validation. See the [acceptance handoff](../progress_logs/2026-09-26-generated-bootstrap-acceptance.md)
for exact tested source versions, evidence and stopped reusable infrastructure. The eight
immediate fixes recorded in `progress_logs/2026-09-26-immediate-review-fixes.md`
are already present as uncommitted work and must be preserved.

The September27 [offline differential audit](../progress_logs/2026-09-27-offline-guardian-differential.md)
now drives actual Guardian dispatch in seconds using independent retail runs.
Static conversion is not protocol equivalence: initial scoreboard/start flags,
global inputs, message ordering, retained actor state and compound drop grouping
have explicit differences in the [reports](../captures/rpcs3/analysis/20260927-offline-guardian-audit/README.md).
The first proven shared defect was missing capacity4 for sensed schema808047ac;
the metadata/exporter and independent boundary regression are corrected. Its
relationship to the earlier unspawned troops is unproven. Subsequent offline
corrections and the staged-publication trial below supersede the gameplay pause.

The bounded [shared admission correction](../progress_logs/2026-09-27-offline-admission-parity.md)
now publishes the primary scoreboard and opens the initial sensor stream before
scene publication; auxiliary streams start empty, and ownership acquisition
omits the initialized optional count. Four independent Guardian runs plus one
Tower run support this boundary. Subsequent native analysis identifies
optional+4460 as the world-clock tick/reference pair. Shared typed clock
serialization and fresh paused clock initialization close the97-bit omission
for supported fresh mission/City/strike cases; retained/shared worlds preserve
their owner reference. Eleven complete initial records match six independent
runs. Social/occupied-world clock history and initial external clock origins
remain distinct gaps. Shared guest admission received the bounded correction
below; historical parity remains open. Duplicate admission and resumed state
retain their existing lifetimes.
No R1/R8/R9 parity or gameplay pass is inferred from these corrections.

The [cross-destination admission audit](../progress_logs/2026-09-27-offline-destination-admission.md)
compares61 admissions from eight independent retail runs. City uses explicitly
empty statistic vectors from its authored cinematic-only category; stories
starting with cinematics retain23/20 vectors. Shared Tower guest streams now
initialize from room-owned typed state/current roster and retain it across
rejoin, refresh and host promotion. Historical occupied roster/order/counters
are not reconstructed. The original ten cold-start prefixes preserve the
ordinal8 ordering mismatch and lacked companion auxiliary history; they are
not the current causal acceptance boundary. The September29 auxiliary audit
uses real issued leases and earlier admission state: eleven of twelve complete
selected-account publication rows match across three independent runs, with
one explicit one-second external wall-clock mismatch. The shared auxiliary
publisher no longer waits for a heartbeat absent from18 retail admissions.
The shared auxiliary owned-reference correction preserves the source scene
while initializing the target, supported by independent Ishtar and Patrol
handoffs. The subsequent [native Ishtar trial](../progress_logs/2026-09-29-generated-venus-world.md)
reaches Current80, visible world/HUD and measured controller movement, remaining
connected for 397 seconds after launch. Requested224 is accepted as a future
preload; transition to Current224 was not exercised. Complete target
initialization still differs in retained state and whole-window publication.
The later committed Ishtar snapshot has the correct 89-key roster and 26 exact
records, including nine typed fresh monitor records; it is not a whole-message
match. Ordinary ownership rows now share the retained world clock. Shared
roster history and pending publication demand remain incomplete in the bounded
window audit; see [owned-scene evidence](../progress_logs/2026-09-29-auxiliary-owned-scenes.md)
and [the current parity record](../progress_logs/2026-09-29-replay-parity-completion.md).
See the [auxiliary record](../progress_logs/2026-09-29-auxiliary-initial-publication.md)
and the historical [coverage matrix](../captures/rpcs3/analysis/20260927-offline-destination-admission/README.md).

The [bootstrap/resource corpus audit](../progress_logs/2026-09-27-offline-bootstrap-resource-audit.md)
compares nine independent hardware runs. It corrected social Director policy
dispatch and redundant Guardian selection investment publication. Static
summary/profile/completion fields and client-derived Director responses match
the declared comparisons; complete resource child parsing is codec coverage,
not state parity. Four actual main-handler sequences retain explicit account
history, subscription and resource timing differences in the
[evidence matrix](../captures/rpcs3/analysis/20260927-offline-bootstrap-audit/README.md).

The [encounter publication audit](../progress_logs/2026-09-27-offline-encounter-publication.md)
found and fixed retained actor command slots lost by sparse revision updates.
Independent May/July unload records omit an existing slot; native decoding
preserves it, so generated reset snapshots must publish its retained value.
The shared Guardian/story/Lair merger now also preserves inactive capacity
across shrink/regrow. Full command retransmission at equal revision alone does
not restart execution. Different retail route/cohort grouping, unresolved
initial defaults and callback timing remained explicit at that stage. The later
shared application-stage correction and dynamic acceptance below resolve the
observed first-drop spawning failure without claiming every parity gap closed.

The [shared command-delta correction](../progress_logs/2026-09-27-offline-command-deltas.md)
separates sparse publication from retained authority and batches compound effects.
Independent May/July reference comparisons support those changes; they do not
prove every runtime encounter. The [targeted current-build trial](../progress_logs/2026-09-27-targeted-current-gameplay.md)
passed a7950x bootstrap/selection/orbit and a3950x Guardian pickup, actual early
combat and Divide admission. That candidate's first Divide drop failed: native cohort
generation1 and demand[3,1] settle with zero reserved troops/members for60s.
A guarded component rebind missed86.15s of transient activation; no causal
callback conclusion is claimed. Subsequent fixes and D/F native acceptance now
cover Guardian completion, City and automatic Tower arrival; this earlier trial
is retained as diagnostic history. All owned gameplay runtimes are stopped after
cleanup.
Prior Tower/Moon/Mars passes above retain their earlier-build scope.

The subsequent [shared application stages](../progress_logs/2026-09-27-mission-application-stages.md)
candidate is now [dynamically accepted for spawning](../progress_logs/2026-09-27-spawn-stages-gameplay.md):
ordinary Vandal spawn/kill, first Divide carrier allocation of four members,
rendered ground attackers and a controller-fired kill with sensed feedback, then
second-carrier squads of two and three with independent ownership and rendered
attackers in the same session. [The current mechanism](enemy-spawning.md)
explains the shared demand/candidate/attachment/application-boundary model and
remaining native gaps. Full mission completion and unrelated destinations are
not implied. All owned runtimes and assists are stopped and the runner baseline
restored after this trial.

## Scope and acceptance

- [x] Server-generated normal and experimental responses use typed values.
  Explicit caller-supplied developer transport bytes are classified below.
  No live path opens capture traffic, extracted frame JSONL, or
  historical response-body files; no cwd/repository-root discovery is required.
- [x] Static protocol/content values use documented structs and serializers.
  Account, character, inventory, quest, activity, membership, authority, peer,
  epoch, clock and sequence fields come from the relevant current state.
- [x] No captured body is merely relocated into Go, embedded JSON, another
  binary, or a generic `SchemaRecord` dump. Generic native schema metadata is
  useful codec support; it is not a license to retain historical dynamic state.
- [x] Request ordinals, body-length variants, captured silence schedules and
  fixture-name equality do not choose historical response bursts. Decode the
  request and use the current protocol phase/state, including diagnostics.
- [x] Each unresolved field has a recorded attempt to identify its intent in
  notes/logs and Ghidra. Preserve the actual native field boundary and use the
  existing unknown-name convention; do not invent meanings or arbitrary chunks.
- [x] Repeated layouts share one codec. Every implementation task updates the
  ledger below with new names, native offsets/schema fields, RE addresses,
  evidence, remaining unknowns, and affected consumers before handing off.
- [x] Offline capture inspection, fixture generation and independent tests may
  retain captures. They must be separated from server request handling. Normal
  content catalogs, DB state, live diagnostic state and configuration remain
  legitimate supporting inputs.
- [ ] Capture-free working-directory/build tests cover bootstrap and every
  previously capture-dependent generator, including experimental switches.
  Validate non-default account/character identities, sequences, repeated and
  reordered requests, inventory deletion, progression and membership changes.
- [x] Run focused codec/state tests while implementing, then repository checks
  against the final tree. Preserve independent capture comparisons as evidence;
  round-tripping the new encoder alone is insufficient.
- [ ] Dynamically validate on a3950x/a7950x using the custom RPCS3 build and
  `tools/rpcs3ctl.py`; record screenshots plus server trace/persisted state.
  Cover title→character select→orbit, creation/selection, inventory, solo and
  shared Tower, bubble transitions, mission objectives/results/re-entry, and
  affected destination/peer experimental modes. State any unverified path.
- [x] Remove deployment capture mounts and fixture bundling requirements; the
  approved offline-first validation plan allowed packaging before all gameplay
  gaps closed. Retain only binaries and explicitly classified supporting
  content/configuration; Docker filesystems/context and compose were audited.

## Inventory summary

The following table records the original read sites; its file/function names
are historical inventory anchors, not a list of surviving runtime dependencies.
The initial inventory had **13 direct BAP capture-opening sites**: five in
`fixtures.go`, two in `projector.go`, and one each in `bubble_sensors.go`,
`guardian_projection.go`, `story_projection.go`, `devils_lair_projection.go`,
`devils_lair_bubble.go`, and `devils_lair_checkpoint_roster.go`. The shared
loaders hide many more consumers and `init()` registrations. There are **18
distinct BAP input files** (17 JSONL, one JSON), plus the manifest PB default.
At inventory time, `LoadActivityStateFixture` was already test-only and SignOn
still embedded a historical auth ticket; both boundaries are now resolved.

Five experimental file-opening sites are outside that count: Tower probe,
three Patrol probe opens (one format), and the activity-prep `.setup` sidecar.
The sidecar is serialized live input, whereas probe `body_hex` accepts raw
wire bodies. Treat the latter as a blind-injection boundary to type or retire,
not as a loophole allowing replay to survive behind an opt-in flag.

Counts do not include read-only historical source strings returned by the
Sandbox/debug API. That API nevertheless calls inventory projection and can
therefore indirectly load captures.

### Direct sites and complete consumer families

All paths below are under `v2/internal/bap/` unless qualified otherwise.
Unchecked entries are work to do, including currently test-only shared loaders
that should move behind the offline boundary or be replaced.

| ID | Read site | Consumers and required replacement |
| --- | --- | --- |
| R1 | `fixtures.go:loadSelectedAccountBurstFixture` | `LoadSelectedAccountBurstFixture`, setup/token/request matching and `ResponsesForLiveRequest`; `server.go` selected-account dispatch, all Venus paired/prelude/peer/prep paths, delayed auth/heartbeat/terminal fallbacks; `bubble.go`, `tower_shared_state.go:joinSharedTower`, `selected_sense_replay.go:towerSenseWorldCounters`; mission consumers listed below. Replace captured request+response bursts with typed phase/state generators. |
| R2 | `fixtures.go:loadGeneratedResponseFixtureDef` | `LoadGeneratedResponseFixtureForOrdinal`; `server.go` generated handling/create-summary; direct Guardian generated responses; roster helper variants for creation/Venus/Warlock. `roster.go:BuildCharacterRoster` already exists. Decode special profile/summary/participation/Director responses and serialize live state; do not replace required fields with a bare completion. |
| R3 | `fixtures.go:LoadDirectorActivityStatusFixture` | `server.go` launch subtype 4 and Venus reservation status; registrations for Tower, Moon, Mars, Cosmodrome Patrol, Venus, Guardian, City Arrival, Restoration, Dark Within, Warmind, Strike. Use `DirectorSelection` and current activity/session/peer state. |
| R4 | `fixtures.go:LoadRetailPrefaceFixture` | `auth.go:authenticateConnection` and `server.go` clear preface dispatch. `RetailPrefaceResponse`/`NewRetailPrefaceResponse` exist but leave 120 bytes opaque. Establish purpose of that material with RE before selecting generated defaults. |
| R5 | `fixtures.go:LoadActivityStateFixture` | Currently tests only; `CapturedActivityState116` has opaque prefix/middle; related live `BuildActivityStateMode4/16` use `bapwire.LocalActivityState`. Unify the understood layout, investigate unknowns, and retain historical loader only offline if useful. |
| R6 | `projector.go:loadResourceFixtureFromCapture` | `LoadNamedResourceFixture` including fallback/default sources, `ProjectCharacterInventoryWithOptions`, `ProjectCharacterResourceFixture`, created initial resources, mixed destination/Reef/World's Grave bisections, bootstrap/ack gates/activity prep/grants. `server.go` resource/bootstrap/create sends, `resourceFixtureMessages`, `capturedResourceFixtureMessages`, `liveSequenceResourceFixtureMessages`, prewarming; `created_loadout.go`, `quest_progression.go`, offline `demo_inventory_export.go`. Replace whole resource bodies with typed parent/child construction, preserving DB-backed state. |
| R7 | `projector.go:LoadMarsExclusionProgressionResourceFixtures` | `server.go:resourceFixtureMessages` and `preloadResourceFixtures`; replays **526** resource rows from frame 10848 through 37888. Generate the required progression/activity state from DB and activity lifecycle rather than maintaining a 526-row schedule. |
| R8 | `bubble_sensors.go:capturedTowerAdmission` | `towerBubbleSensorSnapshot` retains only namespaces `40aebf90` and `f2d88bd0` from frame 917, then uses content-defined scene sensors. Replace account/player admission with current player state and shared typed sensor codecs; preserve already generated NPC/device/encounter initialization. |
| R9 | `guardian_projection.go:loadGuardianRows` | `sendGuardianEffect`, `guardian_bubble.go`, `guardian_final.go`, and appended `guardianEffects` definitions. Frame/context-indexed S05 effects and related rows must become typed mission commands from current Guardian state; retain live cue semantics. |
| R10 | `story_projection.go:loadStoryProjection` | `activityInstance.project/projectStoryRows`, `warmind_travel.go`, and all `storyObjectiveRows` registrations. Restoration, Dark Within and Warmind role/frame/size selectors become typed mission sensor deltas and command builders. Shared clocks, live ownership and instance state must remain current. |
| R11 | `devils_lair_projection.go:devilsLairProjectionCache/readDevilsLairProjection` | `projectDevilsLairState`, `devils_lair_late_phase.go`. Encounter effect JSONL has raw payloads plus audit metadata. Replace bodies with typed encounter commands/records; audit records are evidence, not the implementation. |
| R12 | `devils_lair_bubble.go:devilsBlastScene` | `handleDevilsPrivateBubble`, `devilsCheckpointCompleteScene`; private-scene captured initialization must use `SensorInitialState` plus current mission state. Sepiks already has generated package initialization; share it. |
| R13 | `devils_lair_checkpoint_roster.go:devilsCheckpointGlobals` | `devilsCheckpointCompleteRoster` and checkpoint scene generation. JSON stores historical record bodies. Build global dependencies and reset state from schema/content/current checkpoint, not retained bytes. |
| E1 retired | `tower_probe.go:applyTowerProbe`; `patrol_probe.go:patrolBootstrapChoiceProbe/sendPatrolSensorProbe/patrolSceneProbe` | Tower `body_hex`, Patrol `body_hex` plus row-kind/role/bubble/phase fields. Retain only typed scoped diagnostic operations/records or remove the raw-body experiment path. Update helper producers/tests/CLI wiring if changed. |
| E2 | `server.go:loadExternalCosmodromePatrolActivitySetup` | Reads live `<ActivityPrepGateFile>.setup` and compares it to a captured Cosmodrome C03. The live file is not itself a capture dependency. Remove captured-side matching and consume typed live setup; marker gate files do not require removal simply because they are files. |
| E3 | `internal/signon/session_ticket.go:retail_auth_ticket.bin` | `internal/signon:SuccessResponse` in retail/insecure mode emits a historical 244-byte sealed ticket with a BE32 length. Authenticated mode already supplies local session material. Investigate the opaque boundary, then make the local server generate its own ticket in every serving mode; do not invent a retail internal schema. |
| E4 completed | `internal/manifest:Response` + embedded typed content | Default serializes normalized content metadata with verified RSA-PSS signature; custom files are structurally parsed, validated and reserialized. No default capture/cwd/install read. Deployment capture arguments/mounts and fixture bundling removed; compose and both-architecture image filesystems/smokes validated (September27). |
| E5 generated | `internal/peerprofile/*` → `v2/internal/stun/server.go` | Already field-serialized, but retains historical addresses, RPCN name, player/security IDs and some timing/state. Audit current peer/session projection so eliminating capture files does not preserve a frozen retail peer. Reuse `worldwire`/`stunwire`, including the uncommitted typed handshake fixes. |

Checklist: [x] R1 [x] R2 [x] R3 [x] R4 [x] R5 [x] R6 [x] R7
[x] R8 [x] R9 [x] R10 [x] R11 [x] R12 [x] R13
[x] E1 [x] E2 [x] E3 [x] E4 [x] E5 (static serving conversion; remote acceptance pending).

### Indirect registrations and consumers that must not be missed

`selectedAccountFixtureDefs`, `resourceFixtureDefs`, and
`directorActivityStatusFixtureDefs` are extended by `init()` outside their
declaring files. Reading only `fixtures.go` or grepping path resolution misses:

- `guardian.go`: Guardian Director, inventory/grant/resource prep, setup,
  ready/started/authority/gameplay/wall burst variants; direct generated-loader
  calls. `guardian_bubble.go`, `guardian_final.go` and `guardian_projection.go`
  share these layouts and effect rows.
- `city_arrival.go`: Director, resources and City arrival stages via
  `sendCityStage`; City→Tower needs full generated response behavior.
- `restoration.go`: Director/resources, primary/world/public-host setup and
  phases, `storyFixtureName`, and burst rewrites. `shore.go` adds source setup,
  cross-role setup comparison, handoffs and fixtures; `mothyards.go` and
  `mothyards_handoff.go` likewise add public-host and handoff fixtures.
- `dark_within.go` and `dark_within_lunar.go`: launch resources, world/primary
  and Lunar setup/phase bursts; share `story_projection.go` and sensor codecs.
- `warmind.go`: Director/resources and multiple socket-role registrations;
  `warmind_travel.go` also reads story rows. Already generated initialization
  and encounter helpers should become the common source of state.
- `strike.go` and `strike_world.go`: launch/guest/world admission and peer
  variants; `devils_lair_results.go:buildDevilsLairPostgameBody` extracts a
  controller baseline from `strike-player-ready` even after other Lair reads
  are removed.
- `devils_lair_travel.go`: refinery transition registrations.
  `devils_lair_checkpoint_scene.go` and `devils_lair_checkpoint_roster.go`
  call `loadSelectedAccountBurstFixture` **directly**, bypassing the named map,
  to extract refinery initialization/dependencies.
- `patrol.go`: `sendPatrolPhase`, global activity body and override paths;
  `fixtures.go:LoadMarsPatrolGlobalActivityStateBody` is another indirect burst
  reader. Venus mission, Venus world, Venus mission-host and Tower mission-host
  are distinct roles with shared row layouts, not separate schema families.
- `server.go`: all `Warm*Fixtures`, `preloadResourceFixtures`, raw/live-sequence
  resource sends, fixture-token rewrite and delayed/prelude/peer reservation
  builders. Delete obsolete prewarming when it no longer has a source to warm.
- `v2/internal/debugapi/server.go` inventory projection, exposed through the
  Sandbox adapter, calls `ProjectCharacterInventory`; this is a serving path.
  `ExportDemoInventorySeed` is only called by `d1-fixture-catalog` and may stay
  as an explicitly offline capture reader after loader separation.
- `D1_DEBUG_MOON_WORLDS_GRAVE_ITEM_PATCHES` in
  `debug_runtime_item_patch.go` overlays bytes inside R6: retire or convert to
  typed diagnostic state changes, including the environment-variable path.

### Input files

These are the concrete sources behind the loader families, not a suggestion to
package them into the final server. Capture comments and API evidence strings
are excluded.

| Source under `captures/ps3/` | Current users |
| --- | --- |
| `traffic/20260528-235221/decrypted/decrypted_bap.jsonl` | Character creation resources and generated empty/created roster/summary |
| `traffic/20260528-235641/decrypted/decrypted_bap.jsonl` | Post-create Warlock roster |
| `traffic/20260529-001245/decrypted/decrypted_bap.jsonl` | Tower mission-host burst variants |
| `traffic/20260608-231701/decrypted/decrypted_bap.jsonl` | Default Tower/login/generated/resource/selected-account baseline |
| `traffic/20260609-154432/decrypted/decrypted_bap.jsonl` | Fallback inventory and activity-state comparator |
| `traffic/20260616-161919/decrypted/decrypted_bap.jsonl` | Tower admission, Zavala, Restoration, Shore/Mothyards, Dark Within, Warmind and story effects |
| `traffic/20260616-172247/decrypted/decrypted_bap.jsonl` | Moon inventory, prep and launch |
| `traffic/20260626-112811/decrypted/decrypted_bap.jsonl` | World's Grave inventory/bisection |
| `traffic/20260728-122404/decrypted/decrypted_bap.jsonl` | Venus inventory, launch, roles, reservations and prep |
| `traffic/20260730-222358/decrypted/decrypted_bap.jsonl` | Mars/Patrol, Venus Eye authority, Reef comparator and 526 progression rows |
| `traffic/20260731-002503/decrypted/decrypted_bap.jsonl` | Reef-unlocked inventory/bisection |
| `analysis/guardian-intro/reassembled-full-mission.jsonl` | Guardian all families/effects |
| `analysis/guardian-intro/reassembled-city-arrival.jsonl` | City arrival all families |
| `analysis/20260914-strike-matchmaking/devils-lair-startup.jsonl` | Strike startup/admission/controller baseline |
| `analysis/20260918-devils-lair/refinery-transition.jsonl` | Lair travel/checkpoint/dependencies |
| `analysis/20260918-devils-lair/encounter-effects.jsonl` | Lair mission projection |
| `analysis/20260918-devils-lair/private-scenes.jsonl` | Blast private scene |
| `analysis/20260918-devils-lair/checkpoint-globals.json` | Global checkpoint initialization |
| `content/cdn-manifest-51273.pb` | Static manifest response default; separately classify content semantics |

## Shared wire-layout ledger

Initial entries below point at existing understanding; they do not establish
that every nested field is named. Task owners must append precise RE outcomes.
Use Go `Unknown04`, `Unknown1A4`, etc. for **native object offsets**, following
`internal/worldwire`; some existing byte-layout structs use `Unknown3e`.
Native descriptor fields already use `Field5`, `Field12`, or numbered
`SchemaFields`; preserve descriptor numbering when a native offset is unknown.
Protobuf unknowns should identify the field number. Do not pretend native
offsets are serialized byte offsets in variable-length bitstreams.

| Layout | Existing evidence/builders | Shared ownership and pending work |
| --- | --- | --- |
| Resource envelope | `internal/bapwire/resource.go`: parent Type/Key/Sequence/Flags; child Token/Key/Body; MSB bitstreams | Resource task owns envelope and account/character codecs; all mission/prep tasks consume them. Replace Body values with typed serializers at construction boundaries. |
| Native schema encoding | `internal/bapwire/schema.go/schema.json`, `selected_schema.go`; writer `00e44988`, reader `00bef0dc`, dynamic type writers `00e45604`, `00e458d0` | Shared infrastructure. Structural metadata is legitimate static input. A `SchemaFields` map is insufficient if known fields can be named. |
| Selected character `80801714` | Descriptor `011d7d7c`; `stored_inventory.go`, selected refs/equipment, quest/progression helpers; field 11 history, field 12 native scalar unlocks | Resource task: full live character snapshot, appearance, refs, history, unlocks, stats. Existing projector still starts from capture despite DB overlays. |
| Runtime item `80801732`, account `808018c7`, world character `808017fd` | Descriptors `0115b300`, `011e3bd8`, `01161f3c`; `RuntimeItemState`, `BuildRuntimeItemState`, account projection; account field 10 history and field 14.1 offers | Resource task provides constructors to bootstrap, missions, grants, world-player admission. Demo seed data must not become a live fallback. |
| Generated replies | `generated.go`, `generated_clock.go`, `packets.go`; tokens `01f7`, `00ce`, `00cd`, `02be`, `0068` | Bootstrap task owns reply structures and dynamic sequence; resource task owns related `7b` sends. Decode every special response, including post-create/City variants. |
| Preface / SignOn | `RetailPrefaceResponse` status/magic/version/120-byte material; `SessionTicket` length+opaque sealed value; `notes/embedded-payload-layouts.md` | Bootstrap/auth task investigates remaining material. A client pass-through ticket has no recovered retail server internals; use local authentication semantics rather than fabricated retail fields. |
| Director/activity protobuf | `DirectorSelection{ActivityHash,ActivityType}`, `DirectorActivityRequest` token/subtype; `packets.go` parsing | Bootstrap/activity task owns all destination variants and reservation. Share session/service token and peer identity with selected-account/transport task. |
| Selected-account envelope/C03 | `packets.go`: `SelectedAccountRequest/Response`, `SelectedAccountSetup03Body`, heartbeat, identity/auth update; `selected_account_rewrite.go` | Selected-account task owns phase model and request decoding. Setup slots/identities shared with all mission roles, Tower, resource prep and peer transport. |
| Membership `808009ed` | `membership_defaults.go`, Tower membership codecs; `00271618`→`00271494`, descriptor `0118983c` (near descriptor base `011897fc`); native 20 groups stride `250`, 40 members stride `d8` | Selected-account/Tower task owns canonical membership state and serializer. Native group/member/tail metadata must agree with global activity state. Preserve unresolved leading bit explicitly after RE. |
| Global activity `80800b8f` and authority | Global-activity helpers in `selected_account_rewrite.go`, `fixtures.go` prep rewrites, shared schema metadata | Activity task and selected-account task share named activity/bubble identity, target selectors, authority and epochs. Remove shifted-bit identity search. |
| S05 sensor envelope and records | `bubble_sensors.go`: epoch 8 bits, optional authority map, clock 32 bits (`001d9440`); `StorySensorKey`, `SensorInitialDefinition/State`, `encodeSensorInitial`, `readInitialSensorRecords`, package scene builders | Sensor task establishes common typed record representation; mission tasks use it. Native family/schema, auth state and sensed state are distinct; preserve presence/delta semantics. |
| Common admission/player schemas | Tower currently retains `40aebf90` and `f2d88bd0`; `guardian_admission_defaults.go`, `worldPlayerScene`, `scene_identity.go` | Selected-account/Tower task owns live player/controller records and shares them with Guardian/Strike/checkpoints. Investigate fields still rewritten by bit search. |
| Mission sensor families | `sensor_initialization.go`: Actor Generation/Enabled; Performance Task/State/Generation; Object Generation/Enabled/Source/Arguments; Trigger Enabled/ActivationTick; Squad AIObjective/member demand; AI objective vector | Sensor/mission tasks share codecs. `Squad.Field5`, `Field12/13`, AIObjective policy/trigger revisions are now named; squad routing remains partial understanding; RE must be recorded before retaining generic names in new work. |
| Peer QoS/connect/join | `internal/worldwire`, `internal/peerprofile`; native `00b47ed4`, `0093eb5c`, `008ab4a8`, `008a9f08`, connect `008c8be8`, join `008cc100`, extended `009446a0` | Transport task owns live peer values; use existing typed codecs, not new historical profiles. Tail consumer establishes three float32 values at native 1ac/1b0/1b4; retain unknown semantic names. See transport handoff below. |
| STUN/bdDTLS | `internal/stunwire/handshake.go` (uncommitted), `v2/internal/stun/server.go`; observed endpoint and 18-byte probes fixed already | Transport task preserves fixes; share token/security identity ownership with BAP. Scope is capture-derived output, not unrelated cryptanalysis cleanup. |
| Manifest/content configuration | `internal/manifest.Package`, `internal/signon/content_config.go`; tagged content stream reader `0028f254`, dispatch `00126f50`→`00e12590` | Bootstrap/content task owns static schema+normalized supporting metadata and deployment handoff. Retain semantic package catalog data, not a captured protocol envelope under a new extension. |

Current source-of-truth references: `notes/bap-schema-bitstream.md`,
`notes/bap-packet-map.md`, `notes/private-server.md`,
`notes/embedded-payload-layouts.md`, `notes/network-observations.md`,
`notes/server-auth-and-storage.md`, mission notes and the corresponding
September logs. The packet/private-server notes contain older v1 observations;
current code and latest dated corrections take precedence over stale aliases.

### Per-field RE handoff format

Append rows as work proceeds:

| Owner/task | Message/schema + native field/offset | Name/type | Static or source of live value | Evidence/Ghidra attempt | Consumers migrated | Remaining uncertainty |
| --- | --- | --- | --- | --- | --- | --- |
| Bootstrap R2 | `80801827` at `011d9788`, field 0/native `00`; field 1/native `08` | Result (4 bits, bias 1); shared `GeneratedSummaryState` | Result success; live wall clock plus explicit static parameters | Descriptor decoded; Ghidra request builder `004719ac`/body `004719b4`, descriptor-reference and offset-cluster searches below | All main/City repeat requests, create flow, Guardian direct summary | Unknown summary parameter semantics below; complete snapshot, not bare completion |
| Bootstrap R2 | `80801825` at `011779bc`, fields 0–4/native `00,08,10,14,18` | Completion result/sequence; AccountKey; Unknown10/Unknown14; shared summary | DB account key; session native sequence; static unknown parameters `98895613/9f5b1e4d`; live clock | Exact descriptor decode and full one-off hardware comparison. Profile request `00472278`, caller `002afff8`; Ghidra `002b01a4`/`002aee74` follow-up did not name scalars. Both scalars match across **two distinct accounts** in July 30 capture | Every profile request; removes outbound bit-search identity replacement | Unknown10/14 application meanings unresolved, inferred static for this client/content version |
| Bootstrap R2 | `80801941` at `0118ed9c`, fields 0/1, native `00/08` | Unknown00 uint64; ServerTime uint64 Unix seconds | `7fffffffffffffff` observed invariant; current `time.Now()` | Hardware timestamp equality; Ghidra refs to descriptor absent, native-offset search/decompilation `0028f308`, `00bb3d24` did not establish Unknown00 meaning | Summary and profile share one serializer | Unknown00 sentinel/mask intent unresolved; not named as either |
| Bootstrap R2 | `80801941` fields 2–7, native `10,3c,108,29c,2dc,2e0` | Bounded typed vectors, runtime unlock flags/values, Unknown2DC uint32 | Service availability flags derive from activity policy; scalar37=2 and Unknown2DC=14 remain bounded defaults | Native00c5b068 source1 copies +3c IDs/statuses into runtime flags and +108 IDs/values into runtime scalars. Other vector meanings remain unresolved; see [Crota findings](crotas-end.md) | Shared summary/profile state | `RuntimeUnlockFlag` (signed16 ID, biased2-bit status); `RuntimeUnlockValue` (signed16 ID/signed32 value). Unknown29C `00/04/08` remains uint32,uint32,signed16 |
| Bootstrap R2 | Generated response framing and `80801796` at `011ddfb0` | Result nibble (bias1), native signed sequence (bias `80000000`) | Current session/resource sequence; old helper API supplies sequence shifted left four | Descriptor decode; generated capture families confirm 02be and 0068 carry **only** compact completion, with separate 7b side effects. Summary/profile fill through next byte even if schema byte-aligned | All generated completion callers; capture ordinal no longer chooses response | Extra zero framing fill is outside summary schema; its native implementation was not located. Legacy compact helper's `SequenceTag` still represents packed result/bias; do not treat it as independent native field |
| Bootstrap R2 | Create completion after 36-bit result/sequence header | `CreateCharacterResponse.CharacterKey` uint64 | Newly created DB character key | May28 frame380 and native completion boundary; old padded-header splice dropped high key bits except callers accidentally including them in sequence low nibble | `handleCreateCharacter`, wrapper `NewCreateCharacterStatus` | Complete key serialized at payload bit68; result success |
| Bootstrap R2 | 00ce roster | Existing `BuildCharacterRoster` | Scoped DB account, current characters/items; no captured roster variant | Existing typed resource/card codecs and tests | Empty/create/Warlock/Venus/Guardian roster helpers are test-only now | R6 still owns resource side effects and ordinal-based resource lifecycle; those are not marked completed here |
| Bootstrap R4 | C1e/S1f material after DESTINY/version | `RandomPadding [60]uint16` | Fresh random padding per server response | Native `008c75bc–008c75f4` fills 60 upper16 LCG samples (`1664525*x+1013904223`); response decode `00478764` requires128 bytes, copies; consumer `008c7c94` checks status and discards temporary contents | Both `authenticateConnection` and session clear dispatch; loaders moved to `_test.go` | No sealed material or hidden identity fields; response random generator need not match client PRNG |
| Bootstrap E3 | SignOn success protobuf field4 → C19 field1 | Opaque 32-byte local bearer; DB hash/account/expiry | Fresh `IssueLogin` or `IssueLocalLogin` per SignOn | Ghidra body `0028d9f4` confirms field-length copy from native `param2+40`, length `+3c` into auth owner, not retail ticket decryption. Original function starts with shared save-register thunk | Shared SignOn always transports supplied bearer, HTTP and app wiring, local DB issuance, authenticated C19 | Retail sealed ticket internals are not recovered or fabricated; historical binary removed. Insecure BAP intentionally retains configured local routing/bypass |

| Director R3 | S2b field4, descriptor `013067dd`, children `01306628/013067a4` | `DirectorSelectionState`, `DirectorSearchPolicy`, `DirectorCandidateRules` | Static 1.24 policy chosen by decoded current `DirectorSelection`; Strike timeout from `strikeMatchmakingWait`; current request token | Ghidra ID/decoder `00477d94/00477d9c`, packed19-byte descriptor parser `00bfbeac/00bfb514`, dispatch `005b5358` → `00490a30` copies native policy; all eleven independent payloads matched | Every destination registration and subtype4 caller replaced; capture loaders/rewrite helpers test-only | Policy/rule scalars and floats remain `UnknownFieldN` after descriptor/reference/consumer attempts; full provenance in September26 Director log |
| Director R3 | S2b reservation field3, nested 60-byte peer record | `DirectorReservation`, `DirectorPeer`; shared `worldwire.PeerRecord` | Real Tower/strike host; fresh process-owned `worldhost.Identity` for local Venus host; BAP and STUN share the pointer | Existing `WorldJoinDataBase60` evidence + structural protobuf parse; old captured reservation reproduced one-off with typed input | Shared Tower/strike/Venus peer encoders unified; STUN resolves advertised host ID to same key | Floats field3/5 and reservation field2 remain unknown. **R1 must reconcile all host/client membership and transport records with fresh host identity; see required follow-up below** |
| Activity R5 | S12d native blocks `00/10/40/50/58`, control `78/7a`, union `68`, final `7c` | `ActivityStateCommon`, `ActivityStateIPv4`, `ActivityStateMode16`; shared `ActivityStateReport.Address` uses `worldwire.PeerAddress` | C12c current report and configured endpoint; unowned security blocks zero; explicit debug defaults retained | Rechecked `00478b80` decoder/instructions, `005b45a0`, `002a78f0`, `00becf3c`; report key exactly36 bytes excluding final short | Opaque prefix/middle and duplicate synthetic serializer removed; R5 capture loader test-only | Unknown native blocks remain explicit; mode16 `Unknown68[8]uint16`, report `Unknown26`; IPv6 interpretation unproven |

### Director handoff to R1 and R6

`bap.Server.WorldHost` and `stun.Server.WorldHost` share lifetime credentials in
`*worldhost.Identity`, created by app wiring. Use its `Record` and `Name` only
for the server-owned world host. Client and remote-host slots use their own
live records. `worldwire.PeerRecord` is SecurityID[8], PeerAddress[36],
SecurityKey[16]; `ParsePeerAddress` and `ParsePeerRecord` are common parsers.

R1 replacement must reconcile the old reservation host `36e86051aba87a95`
in Venus membership/admission/peer-prep with this new owner. In particular
`SAFixtureVenusMissionPeerPrep`, `SAFixtureVenusMissionPostPeerAuth`, and
`SAFixtureVenusWorldPostPeerAuth` currently still pass through partial/exact
capture peer rewrites. Transport constructors now use current owned state;
the historical join participant `cb270b4d732282da` was the destination session,
not the advertised host. The old STUN credential table and captured application
profiles are removed. BAP still must supply current generation-bound client
records and publish the host advertisement before reservation. See the required
transport-to-BAP handoff below. R6 owns resource preparation/lifecycle.


## Legitimate supporting data / offline boundary

`bapwire/schema.json` is descriptor metadata. `bap/content/*_sensor_catalog.json`
contains normalized authored IDs/names/schema bindings; `tower_sensor_defaults`
contains typed defaults, not raw payloads. Investment item/talent/progression,
reward, unlock, customization and API catalogs are content/policy. Embedded
mission JavaScript and web assets are ordinary implementation resources.

`investment/demo_inventory.json`, `demo_native_values.json`,
`demo_account_history.json`, and `demo_account_offers.json` are explicit DB seed
data. History/offers hex strings encode individual two-bit values in bytes,
not an opaque BAP envelope, and are bounds-checked. They may remain deliberate
research seeds, but never reset a live account or substitute for missing state.
Appearance is an existing fixed native field; expand names where relevant to
new serialization work. Demo historical identity constants are not acceptable
as default identities for unrelated live accounts.

Other readers found are legitimate configuration/key/certificate reads, package
header enumeration, trace **writes**, and gate markers. Offline commands
`d1-fixture-catalog`, `d1-p2p-decode`, `d1-sensor-inspect`, analysis scripts and
test fixtures can keep capture readers. Prefer moving capture loaders out of
the serving package when their live callers are gone; do not break independent
golden tests or delete durable evidence to make a grep quiet.

## Sequential implementation tasks

Run one repository subagent at a time per `AGENTS.md`. Parent orchestrates and
does not take an implementation lane. Use Astra/high with context as requested.
Each task may be split further by the orchestrator but must leave shared codecs
and ledger updates for the next agent.

1. **Bootstrap/auth/content/generated/Director.** R2–R5, E3–E4. Remove retail
   preface dependency, decode special generated replies, content manifest and
   destination protobuf statuses. Coordinate typed identity/context inputs with
   the subsequent resource and selected-account tasks. Keep offline-only R5
   isolated. Verify fresh/empty accounts and post-create/City variants.
2. **Resource/investment state.** R6–R7 and byte-overlay diagnostics. Construct
   account/selected/runtime/world resource rows using current DB state and typed
   static defaults. Cover all bootstrap, mission grants/prep, destination
   bisections/override modes and the 526-row Mars path. Separate offline export.
3. **Shared selected-account and Tower.** R1 core, R8 and E2; build typed
   global/activity/membership/authority/sensor/player records and live phase
   resolution. Remove request ordinal/silence and body-length burst selection;
   cover default Tower, shared Tower, patrol/Moon/Mars/Venus role variants.
   Provide shared constructors before mission-specific burst replacement.
4. **Guardian and City arrival.** R9 plus their R1 registrations/consumers;
   use shared resource, admission and sensor codecs for initial state, Ghost,
   weapon pickup, encounter effects, final mission and City→Tower.
5. **Restoration/Dark Within/Warmind/public hosts.** R10 plus Shore/Mothyards,
   Lunar and travel R1 consumers. Use current mission commands/checkpoints to
   generate effects. Share any newly decoded family fields with task 6.
6. **Strike and Devils' Lair.** R11–R13 plus strike startup/peer/result and
   refinery direct-loader consumers. Generated private scenes/checkpoint globals
   must include current progression/ownership and required dependencies.
7. **Diagnostics and final source audit.** E1 and all surviving serving-path
   readers/fixture registrations. Retype or retire raw probe formats, preserve
   live setup/config inputs, and remove historical peer values from generated
   transport state where required by the replay replacements. E5 is adjacent
   debt unless a replacement depends on it: already typed peer constants alone
   do not expand this into an unlimited transport rewrite. Re-run source/call-
   graph audit across the entire server.
8. **Integration and remote dynamic validation.** Full tests/staticcheck/current
   CI configurations and capture-free runtime; isolated custom RPCS3 trials on
   the two hosts, with no claims of gameplay success based only on tool exit.
9. **Deployment packaging.** Remove capture mounts/bundles only after task 8;
   Docker build/run smoke check with explicit legitimate supporting files,
   then update final inventory/notes/progress evidence.

## Ghidra readiness

MCP discovery (`mcp__ghidra_mcp__list_instances`) returned **no running
instances**; tool groups cannot load without one. This does not block RE:
local Ghidra **12.0.4**, Java 21 and the existing root `destiny` project work in
read-only headless mode. The following was executed successfully on September
26 and decompiled `FUN_0028d9ec` from `/EBOOT.1.24.elf`:

```sh
/opt/homebrew/opt/ghidra/libexec/support/analyzeHeadless . destiny \
  -readOnly -noanalysis -process EBOOT.1.24.elf \
  -scriptPath tools -postScript GhidraDecompileFunction.java 0x0028d9ec \
  -log /dev/null -scriptlog /dev/null
```

This readiness check returned a wrapper calling `FUN_00d98a10`; it does not
by itself confirm the historical interpretation of the ticket copy function.
Follow the actual code and callers during RE and check build/address provenance.
The installed GhidraMCP `Module.manifest` prints warnings about
`GHIDRA_MODULE_NAME`/`GHIDRA_MODULE_DESC`; headless execution nevertheless exits
successfully. No import, autoanalysis or persistent process was started, and
the project was not saved. No cleanup is needed.

`tools/README.md` under “Headless Ghidra Query Helpers” documents the Java
decompiler, references, scalar/word/address-load/offset/vtable search scripts.
`tools/ghidra_decompile_function.py` can resolve PS3 OPD descriptors when used
through PyGhidra. `notes/ps3-ghidra-workflow.md` describes binary preparation;
its old stock-RPCS3 example is not the current runtime-control policy. Existing
ignored `.d1/ghidra-*` projects are alternatives, not durable evidence. Record
build and patch-manifest provenance in new logs; preserve existing projects.

## Remote validation and deployment handoff

Read `.agents/skills/rpcs3-control/SKILL.md` before controlling RPCS3. Use the
custom GDB/PINE/remote-pad build, LLVM PPU/SPU, owned disposable DB/server/
container/network/evidence directory, and `tools/rpcs3ctl.py`. Canonical menu
flows are in `tools/input_examples`; world driving/route/assist rules are in
`notes/rpcs3-world-driving.md` and `AGENTS.md`. `tools/README.md` around the
“Live peer replication views”/shared-Tower section documents
`rpcs3_shared_tower_setup.py`; both-in-world alone is not proof of mutual
visibility or successful rejoin. Preserve screenshots, trace and DB evidence
for each affected phase, plus exact binary/revision/flags/patch provenance.

Orchestrator checked SSH BatchMode, Go and Docker on both hosts. Both report
32 logical CPUs; a3950x has about 245 GB free and a7950x about 15 GB, so prefer
a3950x for substantial builds/evidence. Existing long-lived a3950x
`d1-tower-pair-{1,2}-20260913` containers and recent a7950x Ghidra containers
are not owned by this task; preserve them. No remote process was started for
this inventory.

`Dockerfile` and `.dockerignore` exclude capture files from images. September 27
cleanup also removes the two deployment capture mounts, captured manifest
arguments and obsolete runtime-fixture bundler. The embedded typed signed
manifest supplies the default content set. Explicit validated overrides and
package directories remain supported content inputs. See
`progress_logs/2026-09-27-capture-free-deployment.md` for exact-tree checks and
image filesystem/dependency evidence; this packaging work does not claim the
remaining gameplay or protocol parity gaps are resolved.

### Bootstrap task shared API handoff (September 26)

- `bapwire.GeneratedSummaryState` owns schema `80801941`; serializers
  `GeneratedSummaryResponse.Marshal` and `GeneratedProfileResponse.Marshal`
  use it. Unknown field names use **native offsets**, including nested entries.
  Vector capacities are 20/50/50/5/50 and invalid values are rejected.
- `bap.generatedSummaryState(now)` supplies inferred static protocol parameters
  and the live server clock. `Session.generatedCompletionMessage(token, ctx)`
  chooses the response **by token**, never ordinal; 00ce reads scoped DB roster,
  01f7 reads scoped DB account and session sequence, 00cd uses the shared summary,
  02be/0068 use ordinary status. Resource/destination stages still need R6/R1.
- `GeneratedProfileResponse.Sequence` and `CreateCharacterResponse.Sequence`
  use the native integer. Existing `nextGeneratedSequence`/`NewGeneratedStatus`
  API represents this shifted left four, so callers bridge with `>>4`.
  `CreateCharacterResponse` preserves the complete new runtime key.
- `generateRetailPrefaceResponse(request)` validates the typed request and
  generates fresh padding. Pre-existing capture loaders remain only in
  `generated_capture_test.go`; no server binary exposes those read sites.
- `Store.IssueLocalLogin(ctx, expiry)` creates the deliberate local account
  only if no account exists, never a character, and issues the same random
  bearer/hash/expiry format as verified RPCN login. HTTP repeats issue new
  credentials. `Options.RetailLocalSession` and embedded retail ticket are gone.

RE program provenance: root Ghidra project `destiny`, program
`EBOOT.1.24.elf`, executable `.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.
This is the CA-only image documented by
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
All headless queries used read-only/noanalysis and discarded temporary function
boundaries. Shared save-register thunks can truncate Ghidra decompilation;
querying the body after the first two instructions and checking PPC disassembly
recovered the real code. No binary or project was modified.

### Resource snapshot stage (a) handoff (September 26)

**Snapshot stage completed; lifecycle stage is also complete (see below).** Owned resource snapshots serialize
current state through `CharacterInvestmentState`, `AccountInvestmentState`
and `WorldCharacterState` in `v2/internal/bap/resource_state.go`.
`BuildAccountInvestmentResources`, `BuildCharacterInvestmentResources` and
`BuildWorldCharacterResource` supply account bootstrap, selected inventory,
initial creation and world-character construction without captures. They use
actual DB account/character/item keys, full current references/history,
progression and quest counts; shared `loadRuntimeItemStates` and
`storedReferenceEntries` keep delta/snapshot semantics consistent. Current
client preferences remain persisted native settings validated by the schema
codec. They are not a static captured baseline.

Selected `80801714`: identity/appearance fields 0–2, references 3, equipment 5,
progression 8, history 11, native values 12 and display 17 are DB-owned. Native
offsets verified by read-only descriptor inspection: equipment +2900,
activity tuple +29a0, participation +29c0, progression +33a0, timers +3b98,
history +5000, native values +5800, display +6da4. Activity fields 6/7/9/14
belong to the session lifecycle. Account `808018c7` field 23 service bindings
is +6d48, field 24 key array +6f48, final scalar 25 +7048. Offset cluster
search found no direct consumers; intent of the last two remains unresolved.
Do not infer names from capture values. No new speculative Unknown fields
were introduced by stage (a).

Created-loadout identity/equipment projection now replaces schema fields from
current generated state, eliminating rolling bit searches and captured starter
loads. API inventory publishes actual nondefault account/character identities.
Destination inventory no longer inherits historical snapshots. Obsolete
Reef/Tower/World's Grave byte/bit bisections, raw item overlay environment hook
and `-character-inventory-fixture` were removed; supported activity launch
adapters remain pending stage (b). Sandbox metadata now states generated DB
source and pending live verification. No UI JS/TS consumer of those details
was found; persistence/dry-run/rejected-diagnostic Go checks cover the API.

Stage (b) must share **seven** resource child families: account, selected,
runtime item, world character (above); compact activity `e274e8af`/80801810;
81-byte account links `1d7bb8f6` (world) and `3e3ace74` (compact). Generate
p0/p2 acknowledgement links, coherent broad/compact participation, activity
preparation and live account service bindings. Current mission grants should
serialize actual mutations; the 526-row Mars schedule must become an activity
activation lifecycle. R1 needs this API rather than fixture-name dispatch.
Remaining loaders/callers and exact RE commands are recorded in
`progress_logs/2026-09-26-resource-snapshot-generation.md`.

Useful native consumers: selected activity tuple reader `0047f8b8`, manager
`004801c0`, world consumers `0037062c`/`003706c0`; participation/C02be builder
`00472924`, caller `002aac98`. Compact field 4 and broad selected field 7
share `808018e5` participation. Mission descriptor `808017b9.root3` means
authored mission level, not completion. Reuse these findings before choosing
unknown names or constructing a separate mission-specific wire layout.

One-off field byte parity against independently captured, DB-projected account
and selected state passed, then temporary assertions were removed. Retained
behavior checks cover capture-free cwd, fresh empty nondefault account,
empty/deleted character inventory across destinations, live API grants and
resource identities, current quest counts/restart/dedupe, and API semantics.
Focused BAP/debug API/app/command checks and staticcheck v0.8.1 passed. Full
repository and remote gameplay validation remain orchestration tasks.

### Resource lifecycle stage (b) completed (September 26)

R6/R7/E2 serving resource reads are removed. `resource_lifecycle.go` supplies
`BuildCharacterSessionResources`; `activity_resource_state.go` owns selection,
live admission, preparation and activation. `internal/bapwire/resource_lifecycle.go`
shares account links, compact activity, selected participation/activity/clocks,
and account service bindings. No fixture names, destination fixture policy or
Mars 526-row schedule controls resource emission. Quest refreshes project
persisted DB state and do not simulate captured quest grants.

Use `ParseSelectedAccountJoinRequest` for actual C08: the four-byte word at +17
belongs to the envelope, and the declared schema body starts at +21. Typed C03
provides service token, owned account/character keys, required connection
identity and sparse optional repeated identity; conflicting repeats reject.
`Session.observeResourceJoin` associates it with the current selection generation;
`publishActivityPreparation` publishes the associated main session's service
bindings. Changed connection identity supersedes old callbacks even if the service
token is unchanged. Repeated admission is idempotent, failures remain retryable,
and selection retires old readiness. `activateResourceActivity` emits one current
false-to-true activation, never historical Mars activity IDs. Native edge evidence
is established; using current prepared-service readiness as the activation policy
still requires the orchestrated emulator trials.

R1 must migrate `ParseSelectedAccountRequest` consumers off
`legacySelectedAccountRequestView`/`SelectedAccountRequest.nativeEnvelope` and
remove the Body-at-17/Trailer fiction, legacy setup spans and byte patches.
C09 has a 17-byte header and must not inherit the C08 offset change. Shared
`worldwire.JoinDescriptor` contains a typed 60-byte peer and a live-only unresolved
18-byte extension. Local world-host credentials are distinct from this client
record. R1 should reuse `participationRoster`, `fireteamTarget` and live C03,
and add admitted peer membership through owned server state rather than trusting
arbitrary account keys from client reports.

`ownedResourceMessages` explicitly marks `generatedOwnedResource`: these pages
are already built from DB/session state, so the legacy outbound scrubbers must
not remove their live service bindings. R1's remaining captured messages still
use the existing scrubbers. Retire `projectStoredAccountInventory` and the other
historical outbound projection passes once all their remaining generated callers
supply their own owned state. `resolveRepoRelativePath` moved to `fixtures.go`
and remains only for R1/R8–R13 readers and independent test evidence.

Resource fixture helpers live only in `_test.go`. The offline catalog executable
owns its explicit capture reader; BAP only exposes pure `DecodeDemoInventorySeed`.
Retired capture-delay flags and pending ordinal resource phases are removed.
Focused package tests/staticcheck passed; final full-tree and remote gameplay
validation remain with the orchestrator. Detailed RE, exact APIs and validation:
`progress_logs/2026-09-26-resource-lifecycle-generation.md`.

### R1/R8 admission codec checkpoint (September 26; R1 still in progress)

Shared typed admission families now live in `player_sensor_state.go`,
`activity_scoreboard.go`, and `activity_admission_state.go`:

- `PlayerCore` is80800540/native16 bytes; `PlayerSensorState` shares the
  identical five children of808022a5(authority)/80802c30(sense): core+00,
  adjustments/level+10, character/team/object tokens+3c, unknown flag/short+6c,
  signed `Unknown70`. `PlayerSensorRecord` separates auth reset, sensed buffer
  reset/unknown flag and sensed sequence. Character assignment is server-owned;
  live readiness only updates core/adjustments/level. No fixed bit overlay needed.
  Native `001df644` independently initializes each decode buffer through
  `001dbcbc`/`002785e4` when that buffer's reset bit is set, before applying its
  separately present payload. This establishes buffer initialization; an avatar
  unload/reload effect is unqualified, and decoded-state changes may still have
  downstream consequences. See the
  [bounded reset source proof](../progress_logs/2026-10-26-visual-semantics/environment/player-reset055/source055.json).
- `ActivityScoreboard` is808008d0; typed players, teams, the native+43d4
  float vector (`Unknown43D4`, legacy JSON `Totals`), entry list,
  definition hash and optional native+4460 reference. September27 comparison
  establishes that reference+08 equals the admitted service token in five
  independent initializations; required reference+00 remains unresolved (0 in
  Guardian,12 then13 in Tower). Fresh state still omits the whole reference,
  rather than invent the required scalar. Statistics and player vectors derive
  from live membership/current state.
- `CinematicSensorState`8080254d/native212 bytes has explicit fields and bounded
  participant vectors16/6. `ActivityTimerState`80800725 owns the28-byte timer
  child plus flag+1c and signed+20. `ActivityLifetimeState`808008a3 owns current
  lifecycle phase, bounded parameter vector50 and trailing vector6. Known
  lifecycle enum values are playing3/countdown6/results7; unknown scalars use
  native offsets. Fresh Tower lifetime starts its unresolved tick-like+4c4 at
  zero instead of replaying4432. `NewUserExperienceState`80802aef has sparse
  entry/vector capacities32/16 and a separate80802b18 sensed vector.

Metadata correction: native roots01171748(8080411e team statistics),01159c58
(80804e78 new-user entries),0117d1e0(80804c98 new-user scalar vector) are arrays
of12/32/16, with element strides4/20/4. Previous exported metadata treated each
as one element. Correcting these makes the complete Tower scoreboard1662 bits
parse exactly; the apparent763-bit unknown tail was a decoder error. Exporter
recognition and `schema.json` now agree. Consumers using arbitrary bit899 as
scoreboard end were removed from player projection; player-only deltas omit
other optional roots and never append a nonexistent sensed-state bit.

`towerAdmissionRecords` builds all common Tower controllers/player slots;
`towerBubbleSensorSnapshot` uses it plus existing authored package defaults.
The R8 file-open reader is removed entirely. Independent one-off capture
parity helpers were run and then removed. Initial R1 fixture streams still
need conversion; this checkpoint does not claim R1 complete. Mission adapters
can reuse these typed family layouts, with their own current lifecycle/players.

### Native envelope and live core checkpoint (September 26; R1 remains open)

- C08 is now represented directly by `SelectedAccountEnvelope` (schema at +21,
  `UnknownHeader` at +17, no trailer); C09 remains +17. The old inverse/legacy
  request view and `SelectedAccountSetup03Body` raw type are removed. Remaining
  mission setup rewriting is transitional and still scheduled for removal.
- Shared `SelectedAccountJoinIdentity` / `SelectedAccountJoinProfile` codecs
  own schemas `80800c2d` / `80800b1f`; world-authority storage converts its
  legacy indexed maps at that boundary, avoiding a second wire implementation.
  `SelectedAccountJoinResult` is the complete native `80800a58`, including
  variable-length sparse profile and host-owned result tail.
- `SelectedAccountStreamRole` separates primary/current-world/target-world
  admissions. Auxiliary joins can have zero connection identity and cannot
  overwrite primary resource readiness, token, or preparation bindings.
- `GlobalActivityState` serializes all of `80800b8f`, including the capacity-50
  typed variable map, optional-index vector, descriptor, and scenario.
  `ActivityGlobalDefinition` supplies authored destination metadata;
  `CharacterActivityGlobals` carries explicit per-character unknown Boolean
  inputs. No destination or another character's capture implies these values.
  Missing inputs are provisionally omitted. Native `001da7b0` replaces the
  complete map and `001d9f34` initializes it empty, so omission does not retain
  the preceding authoritative map; script lookup defaults remain unresolved.
- S02 `WorldGlobalsState` is **eight native bytes**, wrapper `80800dc1`, body
  `80800d68`: bool `Unknown00`, float32 `Unknown04`. The old 76-byte stack
  estimate was incorrect. Defaults true/100 reproduce all observed S02 rows.
- `WorldAuthorityExtra`, `WorldAuthorityGoal`, `WorldLoadReference`, and
  `MembershipLoadState` name common native load/goal tuples. Their counters
  remain operation-owned; mission agents should reuse these rather than
  copying bit sequences or capture counters.
- `joinSharedTower` now creates live admission membership, fresh-host join
  result, and owned initial allocation without opening TowerSoloSetup. Epoch
  inheritance uses native parsing, including sparse profiles.
- `selectedAccountCore` currently serves **Tower only**: native admission,
  first world publication, preparation, and pre-world authority reconciliation.
  It generates S01/S02, sensor ownership, admission scenes, and membership.
  `towerCoreSensorFeedback` / refresh use current player observations and
  authored ambient authority. These policies need dynamic validation; they
  are not a claim of captured-clock or historical-script equality.
- Tower active bubble, terminal, telemetry, and refresh handling now stays on
  the owned stream; late requests cannot reach capture dispatch. Still
  outstanding in R1: destination/auxiliary variants,
  obsolete setup/identity scrubbers, and Venus STUN host/client identity.
  R9–R13 mission-specific effects/scenes remain separate later lanes.


### Shared/Tower handoff (September 26; R8 complete, R1 partial)

`selectedAccountCore` is now the serving path for owned normal Tower streams,
including live C06, refresh, authority/bubble transitions, C24 acknowledgement,
C2f telemetry, C30 bookkeeping and departure. `selectedCoreOwned` latches stream
ownership across a Director selection change or departure, so old requests
cannot restart a fixture phase. Shared guest refresh uses the same non-reset
`towerCurrentSensorSnapshot` plus current `towerInstance` membership/senses;
player-only deltas also clear the reset flag. Refresh preserves current epoch.
Unknown request kinds on an owned Tower stream have no phase side effects.
C25 currently acts as an idempotent publication trigger; its unused telemetry
body still needs native structural validation during the remaining R1 work.

Remaining runtime dependencies for the **next destination/STUN agent**:

- `fixtures.go` still implements `LoadSelectedAccountBurstFixture`, Venus
  primary/world/host selectors, linked-token rewrites, request matching, ordinal
  suppression, Mars/Patrol globals, and both prewarm helpers. Tower-named
  baseline definitions also support legacy mission streams; owned Tower never
  reaches those selectors. Remove these dependencies as each remaining role
  becomes generated, not by renaming or retaining a hidden fallback.
- `server.go` retains Venus paired/prelude/peer/prep/post-auth/late-sensor and
  deadline paths, `noteWorldMissionActivityPhase`, old setup storage/mirroring,
  and default fixture dispatch. `tower_bootstrap.go` and
  `selected_sense_replay.go:towerSenseWorldCounters` remain reachable from
  legacy dispatch, not the owned Tower handler. Patrol/Moon/Mars/Venus and
  auxiliary activity roles must be converted before removing that dispatch.
- `app/server.go` still eagerly calls `WarmVenusMissionPeerReservationFixtures`
  when Venus/remote-host sequencing is enabled and
  `WarmPatrolPlainsOasisActivityAuthorityFixture` for the four Oasis overrides.
  These must disappear with their generators; final startup must not open an
  unused capture variant. The default content manifest under `captures/ps3/content`
  is supporting content, not a BAP replay; Docker relocation is separately owned.
- `selectedAccountResponseMessages` runs activity-key, activity-authority,
  solo-identity and initial-sensor projectors only for rows without the owned
  `generated` marker. Legacy setup/client-peer/host-mirror rewrites remain on
  captured destination/mission rows. The raw native-join rewrite adapter's
  `fieldD1` still slices a serialized join and must be removed with those callers.
  Resource-owned bypass is separately scoped by `generatedOwnedResource`.
- R9 `city_arrival.go` and Guardian registration sites, R10 story projection/
  travel registrations, R11 Devils projection/results, R12 Blast private
  scenes, R13 checkpoint dependencies remain assigned to later mission tasks.
  Mission-native player/controller layouts should reuse the shared admission
  codecs and `WorldAuthorityExtra/Goal`, not reconstruct fixed bit offsets.

Destination definitions/codecs exist as a handoff, not converted serving paths.
`publishSelectedAccountCore` currently publishes Tower admission scenes and
must be generalized before enabling it for another selection. Moon world-role
checksum is unresolved (zero is not a valid recovered default); Patrol variable
policy needs an activity-specific audit. Unknown common globals remain explicit
per-character inputs; native map replacement is proven, script missing-value
semantics are not. Remote regression checks must resolve any resulting failure.

The shared/Tower stage left transport reconciliation for the following stage.
That transport stage is now implemented as described below; destination BAP
serving conversion remains pending and R1 is not complete.

## Transport generation handoff (September 26)

E5 transport constructors and STUN control handling now generate owned values.
`worldhost.Identity.Record/Name` remain lifetime host credentials; synchronized
`PublishAdvertisement(peerprofile.Advertisement) error` and `Advertisement()`
manage cloned current state. `peerprofile.EmptyAdvertisement(activityHash,
playerCapacity, groupCapacity)` creates a headless host. `UnpartitionedCapacity`
derives histogram/free capacity from current party sizes and rejects overcapacity.
An unpublished identity has empty-definition activity and zero capacity.

**Required first R1 integration fix:** replace the legacy account-only dial claim
with a current admission generation and cancellation check. Current path:
`Session.noteDirectorPeerSetup` and `recordWorldMissionClientPeer` →
`Registry.noteWorldMissionClientPeerRecord` → `claimWorldMissionPeerDial` →
`Session.notifyVenusPeerDial` → app `VenusPeerDial` → `stun.VenusPeerSetup`.
The registry currently stores 60 bytes per `registryAccountID()` and a sticky
notified flag. Updating the record neither resets that flag nor invalidates a
queued callback. The app structurally parses the claimed record but cannot
prove it still belongs to the current admission. Bind the claim and dispatch to
current authenticated account/character, activity generation and full endpoint,
SecurityID, SecurityKey tuple; reject stale callbacks, not merely stale IPs.
`currentResourceActivity()` supplies the selection/generation;
`activityResourceState.admit`, `observeResourceJoin`,
`publishResourcePreparation`, and `activateResourceActivity` own the current
resource admission. Do not create another independent generation counter.

**Publish before reservation:** derive the host advertisement from the actual
hosted selection/membership and call `PublishAdvertisement` before exposing
`WorldHost.Record/Name` in `venusPeerReservationStatus` or membership. Refresh
on activity or membership change and withdraw capacity/retire admission on
leave/reselection. A single identity represents one hosted world; separate
worlds require separate identities, not merged account populations. Keep local
headless player rows empty; client/remote-host slots use their own live records.
Remaining consumers include Venus paired/prelude/peer-prep/post-auth fixtures,
`SAFixtureVenusMissionPeerPrep`, `SAFixtureVenusMissionPostPeerAuth`, and
`SAFixtureVenusWorldPostPeerAuth`; all must lose captured host 36e86051aba87a95.

STUN outgoing `newPeerConnectionAttempt` snapshots that advertisement, targets
the live destination SecurityID, uses its live key, and advertises the sender's
host address. Connect and join transaction IDs are fresh and distinct. Same
endpoint/session with a new key retires the old session/tag/pending queue;
identical current credentials are idempotent. Full BAP cancellation remains
mandatory because transport cannot independently detect an obsolete registry
publication. Matching native refuse kinds 6/13 are terminal; sequence2 has no
special application response. No control response marks gameplay ready.

Native tail fields are now three unknown floats, not an opaque 96-bit blob.
Capacity/build/session evidence and focused validation are recorded in
[the transport log](../progress_logs/2026-09-26-peer-transport-generation.md).
Existing pacing/cryptographic diagnostic assumptions remain; no remote acceptance
or gameplay pass is claimed. Historical Venus HUD evidence included refusals.

### Destination task: peer publication integration checkpoint

`worldhost.Directory` is now shared by BAP and world UDP. Use
`Session.ownedPeerWorld` for reservation, `publishClientPeer` for a structurally
decoded current client record, and `notifyVenusPeerDial` for retryable delivery.
`worldhost.PeerAdmission` carries cancellation through the app queue and STUN;
do not send a detached raw record callback. `peerPublicationScope` owns current
account/character/main-session/selection generation and admission identity.
World credentials remain stable across reservation→first C03 binding; dial
claims have the finer reconnect/credential lifetime. The directory resolves
QoS/DTLS per actual world and removes retired owners. Headless local-player
state remains empty, and current party capacity is explicitly server policy.

R1 destination readers are still pending; this prerequisite does not mark R1 or
all E5 complete. See `progress_logs/2026-09-26-destination-core-generation.md`.

### Destination core/catalog handoff (September 26; R1 remains open)

The prior “destination readers pending” checkpoint is superseded for normal
Moon/Mars/Venus core serving. `selectedAccountCore` generates admission/global/
world/membership/entity/sensor output using six authored primary/ambient catalogs.
`activityServiceLease` owns role/token/generation before C03; zero identity is not
used as a universal role test. Old and new world leases cannot replace primary
resource bindings or borrow a newer selected activity. Current/target auxiliary
publication remains the same **provisional** policy, not decoded equivalence.

Core generic capture dispatch, Venus paired/prelude/peer-prep/post-auth/deadline
scheduling, Tower replay heartbeat fallback and both app prewarms are removed.
The runtime fixture map contains only explicit mission registrations. Keep their
handlers reachable until conversion; never restore generic fallback. Exact callers:

- Guardian/City: `guardian.go`, `city_arrival.go`.
- Story/Patrol: `patrol.go`, `restoration.go`, `dark_within_lunar.go`, `shore.go`,
  `mothyards.go`, `mothyards_handoff.go`; sibling files register phase bursts.
- Strike/Lair: `strike_world.go`, `devils_lair_results.go`; `strike.go` and
  `devils_lair_travel.go` register phase bursts.

`ParseClientHeartbeat` fully validates80800d06's optional80802f50 telemetry with
native schema bounds; no captured report comparison or body-length schedule.
Moon world checksum is recovered4776b394. `CharacterActivityGlobalInputs` provides
only explicitly persisted values for42cf25b4/039c3505/8d2661a5/3f6557c9. Omission
versus script initialization still requires regression validation. Experimental
Plains/Oasis globals now serialize typed state without loading Mars bytes.

**Startup requirement (implemented by the following handoff):** destination
state machines bounded to coherent admission/load/cinematic/first-objective setup.
Constructor sensor resets alone are not equivalent to script authority.
`ActivityGlobalDefinition.InitialLoad` explicitly models cinematic initial loads:
Moon9/hash87875158 and Mars145/hash811c9dc5 begin GoalPhase2. Matching C15 phase3
commits host3; matching client0 returns host0. Repeated/reordered/unrelated goals
cannot restart it. Tower and Venus remain initial idle/index-1. Fresh-admission
behavior tests cover this without forcing loaded state. Destination lifetime is
initial phase0; Tower remains playing3. Typed `ActivityLifetimeState`,
`CinematicSensorState`, `WorldAuthorityGoal`, `MembershipLoadState`, and named
catalogs are the shared foundations for subsequent policy.

Exact startup evidence and native consumers are in
[the destination log](../progress_logs/2026-09-26-destination-core-generation.md).
Moon cinematic7029bd3d/6/0 and Marsc1799e02/6/0 transition states1→2→3→4;
lifetime0→1→4→3; playable insertions8/144 follow. Venus lifetime0→1→3 activates
objective6d4a34f4/32/7. Cinematic +00 values242/295 are **not established operation
IDs**, and historical counters are not defaults. Use live event/state identity;
the corrected interpretation and clock-policy limits are below. Later complete
mission gameplay is separate.
Historical baseline correction: at HEAD69fe05b Moon/Mars had no selected-account
bootstrap family and fell through Tower selection; their sequences are retail
requirements. Venus did have a dedicated generic replay branch, so its startup
is proven removed behavior to replace. Do not inherit the earlier broader claim.

Patrol/Cosmodrome catalog recovery is **resolved** by the manifest-selected
package view; see the source-selection handoff below. The earlier all-installed
union combined unregistered025c_5/0265_5 tables with registered patch2 data.
The historical mismatch report remains valid for that union, but does not prove
the active install is corrupt or needs replacement.

Six Moon/Mars/Venus catalogs passed independent compressed SHA1 validation for
10,269 tags/152 blocks. `tools/package_sensor_catalog.py --runtime-output` now
preserves state-array index and normalized provenance. No capture wire blobs
were relocated as content. Full BAP/STUN/app/worldhost tests, focused admission/
publication race checks and staticcheck v0.8.1 passed for this stage. No remote
emulator validation or gameplay equivalence is claimed; R1 remains open.

### Destination startup handoff (September 26)

`destination_startup.go` now implements the bounded Moon/Mars/Venus startup
requirement. Primary admission, matching C15 initial-load completion and owned
C06 player ready/started state drive lifetime progression. Typed cinematic
incidents drive end/skip and playable insertion; only that insertion's completed
load activates the first objective. Venus publishes its authored first-objective
waypoint directly. Refresh and repeated observations preserve live state.
`lockDestinationAdmission` validates the live service lease under the owner's
publication lock, rejecting obsolete generations before mutation.

Reusable APIs for the next mission tasks are `SensorIncidentContext`,
`DecodeCinematicIncident`, `CinematicRevision`, `ActivityLifetimeState`,
`initialActivityLifetimeState`, and `PlayerObjectiveState`. The trigger2665
decoder now uses the same structural incident prefix. Subject and nested player
must both match the admitted character; sensor identity, service/generation and
monotonic client event serial provide independent scope. Foreign participants
do not satisfy readiness or cinematic completion for this admission. No fixed
operation-ID comparison is justified. Native +48 and cinematic-state +00 retain
`Unknown48`/`Unknown00` names.

Both fresh cinematic-start samples have +00 = outer S05 clock minus one. The
generator uses the live pre-publication sensor clock under an explicitly
provisional timing policy; native family-6 clock units/source remain unresolved.
Fresh core admission anchors the existing elapsed 100-ms sensor clock once;
retransmitted admission and refresh retain it, while a fresh core gets a fresh
anchor. A seek, premature end or stalled cinematic during remote validation
requires investigating class80802286's native consumer, not replaying captured
clock values. Family-5 sequence-clock evidence does not establish family-6 units.

Full BAP tests, focused race tests and pinned staticcheck passed. A temporary
parity test matched twelve retail cinematic/lifetime/objective records and was
removed. Meaningful behavior tests cover fresh setup, load ordering, skip,
foreign/stale events, malformed input and refresh retention. See
[the startup log](../progress_logs/2026-09-26-destination-startup-generation.md)
for native descriptors, corrected historical interpretation, authored waypoint
provenance and remote acceptance criteria. No emulator pass is claimed. Later
mission readers and final remote validation remain open; this does not mark the
overall capture-replacement task complete.

### Manifest-selected source recovery (September 26)

`tools/prepare_manifest_package_view.py` constructs a new offline symlink view
from exact manifest registrations, checking namespace, package ID, header64 ID
and filename/header patch agreement. Native00366b88 enumerates manifest entries
through00c658dc/00c65a74, then0035c704→000e660c queues explicit registrations.
000eaf6c sorts those registered packages by header revision; it does not scan
all installed filenames to choose the highest one. All855 registrations in the
current signed manifest match available installed sources on a3950x.

The active025c_2/0265_2 sources yield named `patrol_sensor_catalog.json` and
`patrol_world_sensor_catalog.json`: primary scenario80cb8807 checksums
6a556a7f/e354f1ea; ambient80cca6a0 checksums3a934c71/e354f1ea. Each has22 authored
scenes with actual state-array indices. Runtime Patrol handlers still require
conversion; these files are authored content, not captured wire authority.

All six existing Moon/Mars/Venus catalogs were regenerated from the same
registered view. Their complete normalized scene/sensor contents are unchanged,
including startup indices, schemas and names; source provenance is corrected.
Mars primary/ambient raw scenarios each differ at offsets643/647 only: native
state-entry+10/+14 in state7883faf0 have values6/2 instead of unregistered9/3.
The intent of these unmodeled scenario fields is not established; they are not
the startup insertion index. Moon9→8, Mars145→144 and Venus first-objective
placement remain unchanged. Compressed-block verification passed14979 source
tags/199 blocks for all eight catalogs. Tests and exact hashes are recorded in
[the source-recovery log](../progress_logs/2026-09-26-cosmodrome-source-recovery.md)
and [integrity report](../progress_logs/2026-09-26-manifest-selected-content-integrity.json).

E4 must preserve the semantic registration set when replacing the signed capture
with normalized supporting data; do not auto-register every installed revision.
Additional experimental manifests are distinct content selections and require
their own catalogs/provenance. No alternate game install is needed for this
source blocker, and no installed package was changed.

### E4 structured content manifest completed (September 26)

`internal/manifest.Document` serializes the embedded normalized PS3 catalog,
including all 35 entitlements, 855 ordered package registrations and GUID.
Its named 256-byte signature and PEM public key are cryptographic support
metadata. Native `00c65c80`/`00c05174` establish the wrapper and RSA-PSS/SHA256
verification with a 16-byte salt; independent verification succeeded. The default
and typed parser each reproduced all 52,344 original bytes in a one-off parity
check, removed afterward. Signed edits fail cryptographic verification.

Custom JSON/protobuf inputs are decoded, bounded, validated and serialized;
unsupported extensions are rejected rather than replayed. Normal app startup
no longer discovers the captured manifest or a local RPCS3 package directory.
Explicit unsigned package synthesis remains opt-in and requires the existing
client signature-bypass configuration. It now retains locale patch dependencies
and uses correct namespace IDs. HTTP returns 500 for invalid content configuration.

Current semantics and unknown native fields are documented in
[content-manifest.md](content-manifest.md); full RE and validation are in
[the E4 log](../progress_logs/2026-09-26-content-manifest-generation.md).
Focused manifest/HTTP/SignOn/app tests and staticcheck v0.8.1 pass. Default serving
was checked from an empty working directory. No emulator acceptance is claimed.
Deployment must still remove the two explicit captured-manifest arguments,
capture mounts and legacy runtime bundle after remote validation. Removing the
manifest-file argument selects the embedded default with no external support file.


### R9 Guardian and City generation completed (September 26)

Guardian's `loadGuardianRows`/`guardianEffects` and all Guardian/City R1 burst
registrations/callers are removed. City stage replay, Guardian bubble/final
snapshot readers and broad identity/clock/goal rewrites are gone. Their current
admission/resources/common state use the existing shared generators; cues map
to named typed mission commands and current `MissionAuthority` overlays.

Shared handoff:
- `SequenceSensorState`, `PerformanceSensorState` (up-to4 pairs of two hashes),
  `ActorSensorState`, `SquadSensorState`, holder/filter/trigger-group/wipe codecs.
  Type38 selector5 is two5-bit fields. Actor route+00 remains Unknown00;
  command+04 and performance/hash-predicate semantics remain unknown after
  descriptor/consumer scans. Lair wrappers/decoder share corrected codecs.
- `selectedAccountCore.MissionAuthority` overlays only current scene keys.
  `resumeGeneratedMission` transfers in-memory phase/effects/clocks/seed/state
  from a closed primary under the validated same-generation lease **before**
  initial membership. It revokes the old lease, resets connection sensing and
  incident serial windows, and preserves the mission. New selection resets.
- `ActivityScoreboard` owns retained live counters and committed reward vectors;
  story/Lair use the same statistics/reward writers. NUX refresh omits the
  independent sensed reset (also affects Tower/destinations).
- `EntityAuthorityMask`/`EntityAuthorityClaim`/`EntityAuthorityPurge` replace
  manually copied release bodies. Merge per source group, share the live epoch.
- Guardian full24-state scenario80cb800d, City6-state80c3e00a and ambient
  City4-state80c4e003 are extracted from exact manifest registrations;876 source
  tags/32 blocks pass SHA1. Guardian ambient links justify reusing
  `patrol_world`80cca6a0. City primary checksum14cda256 is captured; its former
  duplicate auxiliary default had no capture evidence. Both authored headers
  give world checksumd56dca6e, now used with the actual ambient catalog.

Temporary237 full-record parity and complete mask parity checks were removed;
behavior tests retain ownership, ordering, refresh/reentry, reconnect, ship
readiness and City/Tower persistence coverage. Full BAP, staticcheckv0.8.1 and
focused race validation are recorded in
[the R9 log](../progress_logs/2026-09-26-guardian-city-generation.md).
No emulator acceptance is claimed. R11–R13, remaining R1 callers and Docker cleanup
remain open; shared optional admission fields/native clock policy/unknown actor
arguments/City auxiliary acceptance require the planned remote trials.


### R10 story generation completed (September 26; R1 remains open)

All runtime `loadStoryProjection` reads and frame/size effect selectors are gone.
Restoration/Dark Within/Warmind use typed named commands and shared generated
admission, private travel and scene snapshots. `projectStoryCommands` prepares
all target authority on clones before commit, uses live clocks/seeds, preserves
current player observations during token changes, and retains command identity
across same-selection replacement. Existing durable reward transactions remain
responsible for item identity/grants; new family35 authority is not a grant codec.

Shared codecs: `LootSensorState` (80802317) bool+00, SensorReference+04,
**Unknown0C** signed32; no item/seed semantics established. `PlayerObjectiveState`
adds optional Completed+30, Required+34 and **Unknown38** reference (80802a1b),
and supports omitted phase for sparse progress updates. Ghidra descriptor and
consumer attempts and temporary249 complete-record parity are documented in
[the story log](../progress_logs/2026-09-26-story-generation.md).

Catalog `resource_groups` preserves the three scene resource arrays. Shared
`sensorResourceScopeAllows` applies capture-backed group0+2 primary / group0+1
auxiliary scope before retained overlays; missing metadata is an explicit error.
Native array layout is proven; native role-name interpretation remains unresolved.
All currently generated destination/story catalogs are enriched. Tower's separate
snapshot path is unchanged. Lair now has the same manifest-selected resource-group provenance.
This fixes excess primary authority in Guardian side scenes and Moon/Mars/Venus;
exact counts/source arrays are in
[the content evidence](../progress_logs/2026-09-26-story-generation-content.json).

Cosmodrome/Venus public-world entry and population now use retained owned
controllers; see [public-world-generation.md](public-world-generation.md).
Candidate alternatives are authored metadata, not demand. Configurable actor
budget16/first objective row are reconstructed local policy, with live population
and delivery acceptance still pending. Initial static objects/filters, approach
volumes and stopped sequences are generated once; progressed state survives
refresh/replacement. Moon/Mars had no prior dedicated auxiliary replay, so their
population remains a separate acceptance question.

Warmind Shore event2665 forwards only to the same admitted map/current-generation
primary authored binding;79d97fdd/29/20 is never added to ambient authority.
Source hosts keep Current when advertising Requested; new target hosts without
Current admit Requested. Map6 binds Mothyards; map0/Skywatch cannot claim it.

`publicWorldState` is normally per-main selection/character state. Admitted Lair
guests share the host's world, retaining one ambient population controller and
one observation owner per scene.
`publicPeerSelection` separately tracks full world references and live owner
services: the primary chooses Current/Requested transport, auxiliaries supply
live78-byte descriptors. Both target-C03/preload orderings are supported; late
source reports cannot replace the staged target, and closing the target cancels
its queued dial without replacing reservation credentials. This is required
shared infrastructure for the Lair host/guest migration.

Raw Patrol probe implementations/producer/flag are removed. Cross-catalog
Dreadnaught/Plains/Oasis/Venus-portable authority overrides and the Patrol/Venus
carrier are explicitly rejected. Direct generated Mars/Patrol selectors remain.
Exact parity scope, retired modes and remaining Lair registrations are in
[the public-world log](../progress_logs/2026-09-26-public-world-generation.md).

The remaining Lair R1/R11–R13 readers and legacy Restoration/Lunar/Mothyards/
Shore phase adapters are now removed. Their useful independent capture readers
and registrations are test-only. Tower E1, the final serving audit, remote
acceptance and Docker capture removal remain open.

## Lair generation and shared lifecycle additions (September 26)

`devils_lair_effect_commands.go` expresses Refinery and Walker effects as named
typed commands. Activation clocks, spawn seeds, generations, player identity and
statistics belong to the retained mission. `devils_lair_entry_commands.go` adds
named first-entry bindings; private scenes include every authored local
controller, including scenario-registry dependencies. Historical AI/player
observations are not constructor defaults. Existing conservative encounter gates
and reconstructed Sepiks/reward policy are unchanged.

- Family 37 authority `80802213`, root `011efa68`, is `PassengerSensorState`:
  31-bit `Unknown00` at native +00 and `Actor` sensor reference at +04. Sensed
  `8080228d` has the same shape. The scalar changes on attach/release, but its
  consumer was not recovered by Ghidra descriptor-xref/BE32/immediate searches.
  It is not identified with the actor passenger-cohort counter.
  September29 fixes the absent-state/null-constructor comparison: fresh0,
  attach1 and release2 now agree with the preceding-world audit. Complete
  passenger commands carry authority reset; fresh sensed initialization is a
  separate typed buffer, retired by validated C06 for the mission lifetime.
  Fourteen complete fresh records across three runs and two89-bit command
  records match literally. Whole selected-account command windows remain0/2.
  See `progress_logs/2026-09-29-passenger-state-lifetime.md`.
- Full `PlayerObjectiveState` (`80802a1b`, root `011b88bc`) adds optional signed
  +0c, timer core +10, `ShowTimer` bool +2c, `ProgressSource` reference +38,
  `PlayerMask` +2c0, `ObjectiveCount` +2c4,
  float +2c8, uint64 +2cc,
  reference +2d4, float +2dc and hash +2e0. The large offsets follow the native
  ten-waypoint array at +40. Shared `ActivityTimerState.writeCore` serializes
  `80800ab3`; the family 17 extensions are not part of this child. Descriptor
  and reference searches did not establish semantic names for the remaining
  unknown fields. `PlayerMask` keeps the signed32-bit representation and legacy
  JSON key `Unknown2C0`; its bits name reserved membership GROUPs resolved by
  HardwareID, independently of family12 ordinals. Categories1/5 additionally
  require the derived current-player eligibility gate. See
  [objective countdown presentation](mission-objective-markers.md#objective-countdown-presentation).
  `ObjectiveCount` retains signed32-bit values and legacy JSON `Unknown2C4`.
  It has an independent typed-integer HUD property; the adjacent+2c8 float
  remains separate. Simple+2c4 updates did not refresh the native Warsat
  Guardians Linked digits. `ProgressSource` retains legacy JSON `Unknown38`;
  null uses Completed/Required, while the Warsat object interface supplies its
  dynamic filtered-contact count. All 13 installed spawners now bind that source;
  one solo Moon native check displayed Guardians Linked 0→1→0→1 against
  actual ring crossings while +2c4 stayed 0 and the original countdown deadline
  remained unchanged. The other 12 shared bindings have installed-source/static
  coverage; cooperative public-world transport is not established. See the
  [native counter acceptance](../captures/rpcs3/analysis/20261015-warsat-linked-players/counter-native-positive.json)
  and the
  [integer-property evidence](../captures/ps3/analysis/20261015-guardians-linked/native-evidence.json).
  Native consumers `003a6e38`/`003a72a4` establish that `ShowTimer`
  requests timer presentation independently of core `Running`; false suppresses
  the HUD value with -1, while an expired visible timer remains 0. See the
  [countdown consumer evidence](../captures/ps3/analysis/20261015-hud-countdown/native-evidence.json)
  and [visible Shadow check](../captures/rpcs3/analysis/20261015-hud-countdown-shadow/receipt.json).
  Sparse commands retain omitted fields; checkpoint constructors explicitly
  clear all of them. The serialized JSON key remains `Unknown2C` for compatibility.
- Ghidra `001df644` reads the stream-start bit first. False with manager +614
  unset returns before the records; true sets that gate. Shared
  `marshalSensorRecords` now opens it for admission/new-scene/reset snapshots
  across Guardian, City, story, Moon/Mars/Venus, Patrol/public and Lair.
  Refreshes on an active stream and ordinary deltas keep it false. A guest's
  first snapshot has its own initialization/reset flags.
- Checkpoints generate the complete 106 global-slot roster (88 non-player
  globals plus 18 owned player/scoreboard/timer records), independent authority
  and sensed player resets, and current counters. Their accepted load,
  membership, reset and resumed player states are committed into the generated
  core. Refresh cannot restore pre-reset objectives, demand or death metadata.
- Strike guests bind by admitted service role and a structurally parsed C03
  identity in the matching reservation/cohort. Generated join results preserve
  private activity identity; grants are disjoint and duplicate C03 does not
  allocate again. Reserved and connected remain separate. Live revisions replace
  captured acknowledgement mapping; an ack cannot invent a peer reference,
  readiness or startup publication. Guest refresh reads current host authority,
  not a cached first-entry scene.

One-off comparisons passed for 155 complete encounter records and all 88 global
reset layouts. For the latter, 87 records match directly; the lifetime record
matches after substituting its captured +4c4 solely in the temporary comparison.
Serving uses the shared fresh-lifetime zero policy for that unresolved tick-like
field. Four stopped sequences retain their explicit zero argument (`cue1`,
`cue2`, `cue3`, `music_intro01`). Historical sensed AI observations and clocks are
intentionally not replayed. Full-payload parity tests were removed after passing.

Source groups and checksums are in
[the Lair content evidence](../progress_logs/2026-09-26-lair-generation-content.json),
with RE, changed behavior and validation in
[the Lair stage log](../progress_logs/2026-09-26-lair-generation.md).
No new emulator acceptance is claimed by this implementation stage.

The common Tower/Strike player-list overlay now accepts a typed absent scoreboard
authority on active refresh without supplying zero statistics or clearing rewards.
Its bounded reward decoder preserves committed `808019a8` item vectors during
membership updates. Full admission/reset scenes still initialize the scoreboard.
Live player observation overlays preserve the starting snapshot's reset flag.


## Diagnostic and final serving closure (September 26)

All R1–R13 and E1–E5 code conversions are complete. This is a static audit and
local test result, not an emulator pass. Pending acceptance checkboxes above
remain required, followed by Docker/compose cleanup. The preceding staged
handoffs retain their chronology; this section supersedes their provisional
"still pending" lists.

`BuildInventoryMutationResources` shares `BuildCharacterInvestmentResources`,
`AccountInvestmentState` and `RuntimeItemState` with the resource generation
stage. Rahool, item-received and quest-update events identify committed owned
mutations; serializers load actual owner/selected-character identities, current
inventory, equipment, XP, quest counters, history, preferences and account
state. They emit an explicit removed-item tombstone, reject stale created-item
claims and refuse tombstoning an item that still exists. Gameplay publication
omits selected-character preparation/participation initialization (fields 6/7).
No 0x98b9 → 0x98ba historical branch remains.

The five generic investment snapshot recipes were deleted. Only Rahool,
item-received and quest-update recipes had live callers. Xander pre-selector,
"offer materializer", quest-accept and Sterling container-claim constructors
were test-only trial injections and were retired, together with their
implementation-only tests. Native `00271618` identifies ordinary replicated
membership, not an established vendor operation. No replacement vendor sensing
or unrelated membership is invented. The old Venus memory-challenge sample
likewise had only a test caller; its recipe/wrapper test is gone, while shared
cryptographic and structural challenge codecs remain.

E1 is retired: all Tower/Patrol body-file probes and their CLI/config/state
wiring are removed. The `.setup` E2 input remains explicitly live, structurally
parsed and generation checked. Generic debug events `raw_bap`,
`selected_account_response`, `app_wrapper` and `set_activity_state` remain
explicit caller-supplied developer transport operations. None discovers files,
loads a template, substitutes captured identities or selects a captured burst;
no checked-in automatic capture producer was found. They are not normal
server-owned generators or implied gameplay operations.

The automatic outbound capture alias/appearance/inventory projection chain,
setup bit-pattern/token substitutions, dead activity transition rewriters and
captured sequence-clock adapters were removed. Real mission/API producers now
construct the owner account and selected character keys before serialization.
Enqueue observes the resulting resources without rewriting sibling identities.
Independent tests preserve a legitimate sibling and item whose keys equal old
captured aliases, and verify current-state diagnostics after enqueue.

E5 is statically closed: peerprofile advertises current capacity/activity,
worldhost owns random lifetime credentials and configured endpoints, and current
BAP admission scopes cancel stale STUN publications. Destination/public/Lair
serving callers now use that integration. No historical RPCN name, address,
player/security ID or packet body is restored by a serving consumer. Build
compatibility constants and unresolved named static fields retain their
transport RE evidence; they are not frozen session identities.

Remaining serving inputs are embedded authored package catalogs, schema/content
metadata, mission scripts, current DB values, explicit account-binding/public
key configuration, structurally parsed manifest overrides and live `.setup`
input. Demo inventory/history/offers/native values are explicitly selected seed
data materialized once in DB, never runtime fallback snapshots. Trace files are
output. Capture loaders and registrations survive only in independent tests or
offline commands. Docker capture mounts and the runtime-fixture bundler were retired after the
offline multi-capture audit stages. Images use the embedded signed manifest;
optional validated overrides and explicit package directories remain supported.

### Shared field ledger additions

| Layout or owner | Interpretation / consumers | Evidence and remaining uncertainty |
| --- | --- | --- |
| Investment diagnostic mutation | Current owner parent, selected character, created item and absent old item; current account/character/item generators | Reuses R6/R7 native fields and DB ownership. Selected 80801714 fields 6/7 omitted during gameplay to preserve participation. No new opaque fields. |
| Membership row 0x0b | Replicated world membership, not a vendor offer marker | Read-only Ghidra `00271618` calls decoded membership application. Xander recipe retired; no speculative field names added. |
| Sensor stream start | First bit activates manager +0x614; false while inactive skips all records | Rechecked `001df644`. Tower full admission/new scene starts stream; active player deltas keep it open without resetting senses. Shared destination lifecycle was already corrected. |
| Resource identities at enqueue | Already generated full keys; no captured-key alias search | Nondefault selection plus legitimate old-alias sibling/item regression passes after actual enqueue. |

One-off independent runtime-item serialization comparisons matched all 155 bytes
in June 16 frames 78639, 83595, 85773 and 85521. Full account snapshots now
intentionally differ with current owned state. The temporary golden assertion
was removed. See `progress_logs/2026-09-26-diagnostic-generation-audit.md` for
checks, API request examples and remaining gameplay requirements.

### September27 bounded R9–R13 offline coverage

The authored scene audit now compares ten selected snapshots from six retail
runs: story Dock/Lunar/Terrestrial (one June16 run), two independent Steppes
runs, Mothyards, Venus (one run), two independent Refinery entries and Blast
(one run). Public authored rosters match completely. Explicit native-default,
sensed-state, retained-global and mission-progress differences remain reported;
this is not complete scene parity. Eighteen actual common Lair projector effects
emit all113 expected per-effect targets and preserve wave progress1/3,2/3,3/3
in emitted refresh and reset re-entry. A family37 initial-null serial discrepancy
(1→2→3 versus retail0→1→2/checkpoint template0) remains unresolved because its
consumer is unknown. No production changes were inferred from raw mismatch
counts. Evidence and remaining scope:
`captures/rpcs3/analysis/20260927-offline-mission-scenes/README.md`.
