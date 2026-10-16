# October 15, 2026 — generated mission fireteam repair

## Scope and starting evidence

Requested: fix native two-player campaign launch and verify synchronized travel
through mission bubbles, real encounter completion, rewards, and group exit.
Starting revision: `ae5c2f02`.

The prior failure is documented in
`progress_logs/2026-10-15-fireteam-bubble-validation.md`: native Tower fireteam
formation, replicated movement and group orbit succeeded; The Dark Within
launch generated two independent mission instances and rejected the leader’s
`SARequestPeerReservation` (`0x0c`), producing honeydew on both clients.

## Ownership and acceptance plan

- `fireteam_mission_impl`: authenticated shared mission admission, gameplay and
  replication lifecycle, source implementation and behavioral regressions.
- `fireteam_native`: both paired clients/controllers, recovered isolated a7950x
  trial, staggered Steppes56 → Mothyards48 → Lunar Complex64 crossings, real
  Ghost interaction and final encounter, both results/awards and group orbit.
- Coordinator: shared builds on epyc2, interface/security review, integration
  checks and evidence acceptance. No commit/push is requested in this task.

Retain separate private inventories and admitted identities while sharing the
encounter; matching activity selections alone do not authorize membership.
Use the established custom LLVM RPCS3 profiles and signed RPCN authentication.
Travel and player health/ammo/Super assists are authorized, with guard/write
journals and actual input for boundaries and combat. Earned-snapshot recovery
is authorized with explicit provenance. Mission-state edits are not gameplay
proof. Bulk private trial evidence remains ignored.

The preserved two-client trial has been located; unrelated active containers
are left untouched. Initial native launch waits for the complete offline fix.

## Initial architecture review

Preserve a per-character `activityInstance` projection facade (private owner and
four replication-role sockets), with authenticated shared encounter grouping.
Do not reinterpret those four role sockets as four players. A third worker,
`fireteam_rewards_stats`, owns private completion/XP/statistics/quest projection
and durable participant authorization, coordinated with the admission worker.

The original trace establishes reservation-first ordering for this failed run:
leader Director selection 12:42:02.608782 UTC, follower selection 02.680454,
leader primary C03 05.664479, leader C0c 05.825865, then immediate rejection.
No follower mission C03 or mission C15 appears before rejection. Other valid
orderings still require explicit lifecycle checks; this trace alone is not a
universal ordering contract.

Review caught two additional boundaries before native iteration: global reward
runtime-key derivation must distinguish characters in one shared instance, and
durable awards/quest credit currently authorize only the original runtime owner.
Authenticated participant admission must authorize private receipts without
allowing matching activity selections to merge unrelated players. Personal
statistics and combat XP must retain their source character independently of
shared mission progress.

The previous trial network also contains an unrelated Sleeper client. The
native owner will place only the two stopped paired clients on a fresh private
network; the prior server/failure artifacts and unrelated client remain intact.

A fourth worker, `fireteam_world`, now owns shared auxiliary-world sensor
ownership/residency and crossing integration, coordinating exact room identity
with the admission worker. Catalog names alone cannot distinguish concurrent
native world managers. There remains one native controller owner for both
paired clients. Builds and coherent final validation stay with the coordinator.

The prepared live matrix deliberately staggers crossings (leader56→48, follower
catch-up, follower48→64, leader catch-up), checks each endpoint’s own traffic and
mutual movement, earns kills on both characters, and requires shared objectives
with private statistics/rewards and settled group orbit. No native candidate has
launched yet.

## Shared world and native-manager ownership implementation

The world lane retains ambient encounter state once per authenticated launch and
catalog, while each exact native manager retains its own membership, entity pool
and entity epoch. Existing solo public-world state is adopted on an in-progress
join rather than rerolled. Scene claims retain exact core identity through
source/target overlap and late retirement; transport ownership is validated
against admitted auxiliary service tokens across the authenticated group.

The writer projects typed sensor ownership before framing and preserves ordered
sensor records, source sequences and per-stream sensor epochs. A cold guest
cannot acquire a duplicate simulator. Residency follows each player's Current;
Requested preload does not evict an existing resident. Transfer first completes
all previous-owner revocations or retires the exact failed manager, then commits
new authority only after the new owner's whole-write receipt. A held-revocation
regression exercises a concurrent natural acquire to prevent grant-before-revoke.
Authored queued observations from a previous simulator cannot advance progress.
Entity claims remain private, with exact next-epoch barriers for every other
recipient in that native manager. Source release and reentry preserve a remaining
resident's owner and generation.

Focused regressions cover cold guest projection, staggered residency, overlapping
claims, old-core cleanup, foreign auxiliary admission, failed ownership/epoch
writes, private interleaved claims/purges and byte-epoch wrap, solo defaults,
forwarded-row guards, concurrent publication during revocation, and source
reentry. The coordinator owns the coherent remote test results. These are
protocol/lifecycle checks; native mutual visibility, combat, completion and
per-character rewards remain separate acceptance evidence.

## First integrated offline checks

Coordinator’s first coherent snapshot passed `go test ./...` (BAP117.466s,
DB28.662s, game25.350s) and pinned staticcheckv0.8.1. It is retained privately as
`source-integration1` on the isolated build host; manifest SHA256
`32219c6a0a1fcbd9719e08e02eff1390e24bf8e74f18242292cde21c3bea3a7c`.
Focused participant regressions also passed PostgreSQL (DB3.483s, game0.451s).
These checks precede the final world-ownership write fence, keyed Results reward
preservation, and per-recipient membership wire revision changes; they are not
substitutes for the final coherent rerun or native acceptance.

Coordinator review identified the grant-before-withdrawal race: publishing a
new desired canonical sensor owner before the old owner’s whole-write receipt
could let a concurrent natural publication grant ownership prematurely. The
world implementation now separates that sequence and adds a held-writer test.
The equivalent membership review requires current peer content, preserved own
frozen load state, ordered wire revisions, and acknowledgements bounded by
successful writes rather than prepared revisions.

## Campaign admission, projection and membership implementation

The admission lane adds a separate `missionGroup` around each account's existing
`activityInstance` facade. A host C0c must come from its exact admitted native
manager and current membership generation. Stable reservation identity is joined
to a live authenticated account and selected character. All recipients and their
investment generations are validated before any facade adopts the common
runtime; an already admitted/progressed solo activity cannot be displaced.
Mutex rebinding waits for prior holders/waiters and leaves every stream role
private to its account. C0c creates only pending membership; the guest's own
normal leased C03 establishes durable participation. Non-story cooperative
requests remain explicitly unsupported.

One serialized durable game outbox fans commands through each active facade's
existing projector and receipt tracker. All participants mark projection context
before entering the runtime's locked drain, avoiding recursive Snapshot calls.
Common deadline scheduling has one coordinator; private Results delivery remains
per participant. Shared primary membership assigns separate authored player
sensors and retains the same mission seed. Auxiliary rooms identify exact native
managers, so equal WorldCatalog strings do not collapse source/target worlds.
Entity grants allocate from the corresponding common manager pool.

Membership has a writer-owned serial per exact admitted core. A queued forwarded
snapshot refreshes current peer content immediately before encryption and omits
the recipient's independently ordered own authority. An older or equal own
prepared publication receives the next successful wire serial while preserving
its frozen authority and load payload. The whole-write callback associates that
actual serial with its exact load receipt; a partial write cannot consume it.
Shared C11 acknowledgements are bounded by successful wire writes, never a
prepared high-water mark. Exact-core departure removes room authority without
retiring surviving facades; the native host's typed C0d releases a retired slot.

Focused regressions include the independently redacted native C03/C0c ordering
fixture under `captures/rpcs3/analysis/20261016-fireteam-launch-order/`, cold
account selection/service lease/C03, pending versus admitted guests, source
nonce changes, foreign character/account and stale-generation rejections,
occupied solo admission, serializer rebinding, and follower departure with host
reservation release. A held encrypted-writer regression records actual outgoing
membership bytes while peer state advances, rejects ahead-of-write C11, then
checks both older/equal own prepared serials and exact load-receipt association.
The failed-prefix control retains the previous acknowledged/written revision.
The coordinator owns the exact coherent-tree test and native results below.

Remaining boundaries: native paired launch and all gameplay acceptance are still
pending at this entry. Group wipe/reset and reconnect checkpoint parity are not
implemented by this repair; the shared roster deliberately continues to veto the
existing solo-only recovery path. The authorized native trial uses bounded
player assists, real interactions/attacks, and ordinary boundary input.

## 2026-10-16 coherent validation before native launch

The coordinator retained separate immutable source snapshots while integration
review corrected publication ordering and participant initialization. Candidate2
passed the full SQLite and PostgreSQL suites, focused group race checks and
staticcheckv0.8.1. Candidate3 then passed `go test ./...` (BAP116.793s), PostgreSQL
BAP (116.518s), focused group/participant/Tower race checks (33.161s), and the same
staticcheck version. Its selected-source manifest SHA256 is
`2953ef303ca7ac755ab6223586c676d6367e0008b4917511547450c267a1782d`; binary SHA256
`19dd409d69c7a25baa4edbb0bc0eb66d452ef71728f4bc09f7cabb49a1ff60b0`.
Neither binary was deployed to gameplay. A final bounded review found remaining
slot-zero readiness assumptions and a late-join entity-epoch baseline race; the
next snapshot will include their corrections and focused regressions. These
offline results do not constitute native launch or bubble-transition acceptance.

The paired native trial is isolated from the previous Sleeper work. Its two
client containers are parked with only virtual displays, awaiting the qualified
binary. The disposable DB matches its immutable prepared baseline across all58
tables, including account inventories; integrity and foreign-key checks pass.

## Bounded scene/player slot audit

A complete production-code scan of `FirstPlayer`, `players[0]`,
`MissionGroupSlot`, `localGroup`, first membership slots, and fixed common-player
indices found two scene/publication reads requiring correction. Primary refresh
looked up the authored base player instead of the admitted guest offset; legacy
Moon/Mars/Venus startup did the same when its startup definition was implicit.
Both now use `primaryPlayerSensorKey()`. New regressions ingest guest feedback
before refresh, retain Ready/Started and shared fields without changing identity
or authoritative tokens, preserve the host slot, and reject another player's
Ready as a legacy startup signal.

Other matches were reviewed as authored base/layout discovery, complete roster
iteration, character-derived ambient assignment, unique admitted membership
selection, and central per-facade remapping of policy `players[0]` commands.
Legacy Tower paths remain behind the separate Tower multiplayer handlers.
Checkpoint first-player constructors are explicitly gated by solo membership
masks; Guardian/City direct-player paths remain outside grouped StoryProtocol
admission. Replacement-slot inheritance is covered by the admission lane.
The coordinator owns final coherent validation of these corrections.

## Bounded admission and story identity audit

The remaining admission, binding, story projection/generation/delivery, and
startup publication reads were reviewed for single-player assumptions. A
same-selection guest primary replacement now retains its validated participant
slot before resetting player readiness, preserving the other player's F12
state. The cold admission regression also checks the connected guest profile,
its explicit native host binding, and localGroup before any C15. Authored roster
iteration and the central per-facade remapping of `players[0]` remain distinct
from per-account replication roles.

A cold or late native manager samples the room's entity replication epoch for
S04. Its exact core becomes eligible for next-only S2a/S18 barriers when S04
enters its serial writer, atomically with that room-epoch sample. Crossing
reserves the next epoch and freezes eligible recipients under the same lock:
S04 either precedes the next barrier or begins at the already reserved epoch.
Repeated C03 uses the manager's last successfully written epoch; partial writes
commit neither the baseline nor initial eligibility. Regressions exercise both
orderings, a reserved future epoch, and a failed transport prefix.

Entity replication epoch and sensor-stream epoch remain independent. Existing
shared Tower admission samples the host entity epoch for S04 while its initial
S05 sensor header begins at epoch zero; entity claims and purges do not imply a
sensor reset. The new writer changes S04 only and preserves S05's original
sensor epoch, sequence, ownership header and records. The regression explicitly
checks that distinction. Candidate5 contains this final bounded correction;
its exact-tree validation and native acceptance belong to the coordinator.

## Candidate5 qualified for native paired trial

After the bounded audit, selected source manifest SHA256
`54e843ce01ac7a005d64cb1db327069f56372e67ebad12a73c0faf3413c97468`
verified every selected file in the immutable build snapshot. Candidate5 binary
SHA256 `af5fd6d948308874fc65e8e17dc5106e6f378f48c9a1cdc2a4cd004ee50f5857`
was copied directly to the isolated native trial host and verified there.
Validation: all packages in `go test ./...` passed (BAP119.936s, DB29.761s,
game26.962s); PostgreSQL BAP passed119.633s; focused group, mutex rebinding,
participant and Tower tests under `-race` passed35.313s. Pinned staticcheckv0.8.1
passed, all1598 tracked/new Go source files were already formatted, and
`git diff --check` passed. The unchanged DB/runtime source had also passed the
full PostgreSQL suite in candidate2.

Some test launcher wrappers used zsh's read-only `status` name after the Go
commands finished, so their shell exits were not test exits. The coordinator
inspected the complete retained Go logs (all packages `ok`, no failure) and
reran staticcheck directly with a successful exit. The wrapper mistake did not
change the source or candidate binary. Native launch acceptance remains to be
recorded separately by the paired-trial worker.

## 2026-10-16 native Tower staging: guest C03 before host

Candidate5's first paired trial exposed a startup ordering failure before
campaign selection. Both accounts launched Tower through Director within
27 milliseconds. The follower activity C03 arrived at 05:28:05.809750 UTC;
the advertised host's C03 followed at 05:28:05.881633 UTC. The follower was
rejected with `shared Tower has no admitted room scoreboard` and disconnected;
the original host admitted normally and reached Current24. This guard and the
underlying assumption also exist at the starting revision, so this is a
preexisting Tower race exposed by the simultaneous native trial.

Director may advertise a room before its original host activity manager has
created the typed scoreboard and submitted the guest's C0c reservation. The
focused correction waits for those exact prerequisites before taking the room
gameplay event lock. It retains the original host and its typed scoreboard;
it never admits an unreserved identity or synthesizes a replacement board.
Explicit room-change notifications wake the waiting C03 on host bootstrap,
reservation, or retirement. Existing publication timeout, operation and
connection cancellation bound the wait without a polling goroutine.

The new behavior test starts the authenticated guest lease/C03 first, confirms
host gameplay and both investment locks remain available, then runs the real
host lease/C03 and exact C0c with encrypted writers. Bootstrap alone cannot
release the guest; the reservation completes admission at its proper slot
while retaining the original host and scoreboard. Separate cancellation and
retirement controls verify the waiter returns without manufacturing admission
state. The coordinator owns candidate6's exact checks and the fresh native run;
this entry does not claim native acceptance of the correction.

## Tower startup correction qualified for trial2

The paired trial exposed a preexisting Tower guest-before-host admission race
before campaign launch. Its bounded prerequisite wait was qualified separately.
Candidate7 source manifest SHA256
`2851f534c0f538da46356846414d8a38f794c28a2f88fae18f766b163a07c22d`; binary
`286c99b1524f7f478aaaafeeeb48be6f2b1035ad855b7cba42023fd84c81f457`, verified
at the new trial2 path. Focused race tests including real guest-first Tower
admission, cancellation/retirement, campaign groups and participant rewards
passed38.320s; full BAP passed118.742s; pinned staticcheck passed. The new test
fixture initially tried to register Tower as a scripted mission; it now follows
Director's non-scripted Tower selection. This was a fixture correction, not a
production-policy relaxation.

The trial1 binary, original traces and DB remain preserved. Trial2 begins from
the immutable prepared baseline (37items per account); neither trial has earned
mission progress or completion rewards at this point. The native worker retains
exclusive ownership of both controllers and restarted the same custom game
binaries against the isolated trial2 server.

## 2026-10-16 native public Director admission distinction

Candidate7 clarified the startup model. The original host's C03/S04 at
05:45:26.950013/26.956914 UTC preceded the guest's C03 at 05:45:27.048360;
the host scoreboard already existed. No C0c occurred anywhere in this ordinary
public Director staging attempt. The guest's fifteen-second prerequisite wait
therefore expired while requiring a reservation that this path never sent.
The host reached Current24 at 05:45:44.033584. Extending the write deadline would
not correct that protocol distinction.

The corrected model records server-authorized public Director membership
separately from direct fireteam binding. An authenticated public member's own
validated C03 supplies its native identity; the existing typed Tower reservation
helper allocates its slot and publishes it to the original host before live
recipient admission. Direct fireteam guests continue to require native C0c.
Successful public reservation visibility records the stable identity and exact
host receipt, so a logical premerge after a cancelled write cannot silently
substitute for host publication on retry.

Host bootstrap readiness retains the typed scoreboard and global/world rows.
If these are pending, C03 returns immediately to the connection reader and one
pending operation waits on room changes. Existing service leases have a
selection/connection lifetime, not a wall-clock expiration; the pending operation
captures the original bound main under the registry lock, revalidates that lease
before admission, and cancels on connection EOF, selection exit, or room
retirement. This removes the incorrect coupling to the fifteen-second outbound
write budget without blocking EOF processing or introducing a guessed loading
deadline. Actual network writes retain their existing bounded receipts.

Regressions separate public/no-C0c from direct-fireteam/exact-C0c behavior,
exercise pending retransmission, cancellation, selection exit and concurrent
departure, and hold the real encrypted host writer while checking the guest
remains invisible. The failed-publication retry requires a new successful host
receipt despite an existing logical reservation. Candidate8 validation and
native acceptance remain with the coordinator.

## Public Tower admission correction qualified for trial3

Candidate8 selected-source manifest SHA256
`e7d2c43b624bcc9c3ffb0cc309c265c2e98d81cba61194847354c20c03e18056`
and binary SHA256
`31fb91c0451379aef2177258bce2a99383f66342d9e426ddea65a4533d3c4704`
were verified before deployment to trial3. The focused public/direct Tower
admission, cancellation and host-publication retry tests passed under the race
detector (23.055s); the full BAP suite passed117.846s; staticcheckv0.8.1 passed.
The native worker preserved trial2 and began trial3 from the original disposable
account baseline, sequencing the first Tower host before the second public
Director guest. Guest-before-host ordering remains covered by focused offline
tests; native campaign acceptance is still pending at this entry.

## 2026-10-16 native group Orbit teardown ordering

Candidate8 passed fresh public Tower admission: both clients reached Current24,
and the follower rendered the leader avatar/name. Native roster Join also
completed. Group Go To Orbit then exposed a separate teardown ordering bug:
leader Current=-1 at 06:19:10.201190 UTC, follower Current=-1 at
06:19:10.231449, then leader C0e at 06:19:10.234529. With no loaded survivor,
the room retired. The native leave path preserved only the caller's main and
closed the follower's activity and authenticated investment/main, producing
Weasel while the leader reached Orbit.

The focused correction preserves every member investment connection when an
explicit native leave retires its room, and detaches each exact old-room main
binding. Another activity manager already reporting Current<0 receives the
same opportunity as the caller to finish its own C0e/EOF. Its old departure
callbacks cannot retire a new destination. Loaded survivor promotion remains
unchanged; unexpected host transport loss retains the existing fail-closed
policy for an unready generation.

Regressions send real owned C15 withdrawals and C0e in both orders: both players
withdraw before host leave, or a loaded survivor is promoted and withdraws
later. They check investment connections remain open, the withdrawing peer's
transport survives until its own leave, and late old callbacks preserve the
next destination. An unexpected transport-loss control still closes the
unready generation. Exact candidate checks and native group Orbit acceptance
remain with the coordinator; campaign launch has not yet occurred.

## Candidate9 departure qualification and bounded roster-stall triage

Candidate9 source manifest SHA256
`18d8a3314dd21a91ffa22ca14d2e01e87aaefe63a8beb6bfd5f0a1b313823bce`,
binary SHA256
`7b818b14b97143a2c28fca1aa716ed7d15002a82b71e7d943990d3c99a105880`.
All SharedTower tests passed under `-race` (22.857s), including both group Orbit
orders and old-generation cleanup; full BAP passed117.175s and staticcheckv0.8.1
passed. The binary was verified at the trial4 destination before native startup.

Trial4 reached both Tower players, but one native game stopped advancing in its
privacy overlay. Bounded server triage found79/79 expected main request/status
pairs answered, including the last resource request in2.035ms and final heartbeat
in0.114ms. Activity status writes continued and the other player's input traffic
remained fresh; no protocol/write error preceded the owned client restart. This
window supplies no evidence of an unanswered server UI request or shared lock
stall. Only the stalled game was restarted; the healthy player survived actual
host EOF/promotion and then selected Public natively. The server stayed running.

Public privacy was observed through C02be/live session participation state, not
a C02bd account-settings write. Trial3 and trial4 account_preferences rows were
identical, and native profiles/savedata had been retained. There was therefore no
proven durable earned Public setting to restore. Preserving the healthy Public
session and making that player fireteam leader avoids inventing a persisted
setting or changing production defaults. Campaign acceptance remains pending.

## 2026-10-16 bounded roster stall triage and group Orbit acceptance

During candidate9 trial4, opening the privacy overlay stalled one native client
before choosing Public. Read-only server triage paired all 79 expected main
requests with replies. Its final participation/resource update received status
in 2.035 milliseconds, and its final main keepalive in 0.114 milliseconds. The
activity writer continued successful three-second S05 status writes until the
owned restart; the other client retained fresh main/activity traffic. There was
no server protocol/write error before the intentional connection reset. This
rules out an unanswered server UI request or shared server lock in that window;
it does not diagnose the native/emulator stall.

Trial3 and trial4 account preference rows are byte-identical, and neither trace
contains a C02bd settings write. Public joinability is retained in the live
C02be participation/session view. The original client profiles, savedata,
configuration and caches were retained across trials; no earned durable Public
snapshot was reset or identified for restoration. The healthy client selected
Public through native UI and became leader, preserving that live earned state.

Candidate9 subsequently passed native group Go To Orbit at 06:45:43 UTC: both
clients rendered Orbit/two ships, the guest displayed Waiting for Fireteam
Leader and the joined notification, and neither investment connection closed or
reported Weasel. Director campaign launch then began; campaign traversal and
completion remain pending.

## 2026-10-16 first campaign launch and direct peer C03 admission

Candidate9's normal paired Director launch passed the original C0c boundary.
The host primary admitted and reserved the follower; both native primaries then
sent C03. The host reached Current56 at 06:48:28.993092 UTC and first failed on
C06 at 06:48:29.326 with `unsupported sensor sense word 00000002`. The sensor
lane owns that independent envelope-metadata correction. Departure also exposed
a missing-table upgrade path for `game_participants`; the persistence lane owns
its new additive migration.

Secondary request-order analysis found an independent guest admission bug. The
native follower primary opens C03 directly, without outer C06 service selection;
its ServiceToken is exactly the host primary's server-issued manager token and
its full identity matches the host's C0c, including the connection nonce. The
old unleased fallback skipped shared admission entirely. The follower's next
outer C06 therefore became its first recorded service lease and incorrectly
claimed Primary, which the intact replacement guard correctly refused to
transfer from the still-live guest primary.

The correction claims a generation-bound primary lease only for that exact
reserved peer path. The signed C19 connection resolves its own authenticated
main and account-scoped Store independently of the claimed C03 identity. Its
selected character, current launch, complete reservation nonce and current
host's validated issued token must all agree, with no other live own primary
lease. The shared host token proves manager provenance; it is not treated as a
private guest identity credential. Normal shared admission then assigns slot1
and durably admits that guest. Subsequent outer C06 opens CurrentWorld rather
than replacing its live Primary. No replacement or host/generation guard was
relaxed.

The independent synthetic native request order is retained at
`captures/rpcs3/analysis/20261016-fireteam-launch-order/candidate9-bare-guest-request-order.json`.
Regressions use its bare C03 then auxiliary service order, verify independent
authenticated main resolution, primary retention, guest slot1 and persisted
participation, and reject unreserved, stale-selection, foreign-token,
wrong-main and nonce-mismatch inputs. The later follower C0c occurs after the
host's decoder failure and bad guest admission, and retains generation1; it is
not evidence that primary-host authorization should be bypassed. Exact checks
and the fresh native retry remain with the coordinator.

## 2026-10-16 bare auxiliary manager admission

Candidate10 admitted the follower's bare primary C03 and the host reached
Steppes with native movement. Its next failure was the follower's auxiliary
C03 at 07:16:25.785578 UTC. This connection also omitted outer C06 service
selection: its token identifies the host auxiliary manager, and its complete
identity matches that manager's C0c reservation. The primary-only direct-claim
path correctly rejected that different token but did not implement this native
auxiliary sequence. The independent synthetic sequence is retained at
`captures/rpcs3/analysis/20261016-fireteam-launch-order/candidate10-bare-auxiliary-request-order.json`.

Direct claims now retain the exact reserved manager key and generation through
admission. Both ordinary service selection and bare claims use the same
per-account live-service role allocator. The manager token selects the native
room; it does not select an account role or replace the guest's live primary.
Admission checks the room token, complete reservation, live authenticated host,
generation and occupancy again before installing the core. Regressions cover
two same-catalog source/target managers reserving the same guest identity,
target-first admission, primary/runtime retention, and retired, occupied or
generation-changed manager rejection. Candidate qualification and native
continuation remain with the coordinator.

Read-only trial5 persistence checks distinguish prepared state from active
simulation. The host shared runtime was revision3 in `reach_skywatch` with two
seen events; the follower's original prepared instance remained revision1 in
`loading` with only its creation event. The one guest participation row points
to the host runtime. The earlier snapshot's active membership predates the
guest stop. The live row became inactive after the guest primary EOF at
07:18:26.170 UTC and main EOF at 07:18:54.450 UTC, without a departure persistence
warning in the inspected log. These observations do not demonstrate duplicate
simulation or a bare-stream departure leak. Paired traversal, combat, results
and private rewards remain unvalidated.

## 2026-10-16 bounded source/target/reverse lease review

While candidate11 native admission was running, a read-only review found that
campaign C0d was deferred for connected peers but never consumed on their later
departure. Ordinary C0e retained the reservation bit and full identity, leaving
an old source manager authorized to admit the same bare peer without renewed
C0c. The focused correction captures the host, manager generation, reservation
revision and complete identity using the existing typed deferred-release record.
Only an exact-core departure consumes that matching lifetime after clearing the
connected bit. A renewed reservation or new host generation retains its own
authorization, and an old core cannot retire a replacement.

Behavior regressions drive real C0d and C0e handlers with authenticated paired
auxiliary admissions. They check revoked-source return rejection, C0c renewal
before departure, same-service replacement protection, and host-generation
fencing. The overlay was formatted and frozen for the coordinator's independent
normal/race qualification; it is not claimed as part of candidate11's running
native binary. The bounded review found no other demonstrated forward/reverse
lease defect and made no unrelated production changes.

## 2026-10-16 native idle withdrawal and terminal cleanup

Candidate11 trial6 reached guest Current64 while the host remained in48, then
both clients displayed the native inactivity return-to-Orbit message. This
corrects the initial inference that a staggered transition itself lost admission.
Normal stick and camera actions alone had not satisfied the native idle policy;
the next same-candidate attempt retains purposeful digital input on both clients.

The teardown nevertheless exposed two independent terminal-tail gaps. Guest
auxiliary C0e frame6245 at 07:56:43.315794 UTC committed leave, then C20 frame6253
at 07:56:43.319330 carried source map8 and an entirely empty entity mask. The
reader attempted ordinary destination admission after its join had already been
retired and failed `destination lost its admitted owner`. Primary C0e frame6265
was followed by C15 frame6266 with both normalized empty references, flags0 and
state0; the older auxiliary-only terminal helper rejected that primary cleanup.
Neither error establishes a spontaneous live world/lease failure, and the
deferred-reservation overlay does not address these request shapes.

The focused terminal correction retains the pre-retirement Current map in the
successful leave receipt. Only an empty auxiliary C20 in that exact namespace
is consumed, with no claim, epoch, world or gameplay mutation. Primary C15 uses
a separate strict predicate for the observed empty-reference/zero-flag shape;
the earlier auxiliary withdrawal predicate remains unchanged. Existing receipt
checks still bind token, authenticated investment owner, selection generation
and the absence of a replacement core. Live references, nonempty masks,
identity/control operations, foreign source/token and uncommitted leaves remain
ineligible. The compact fixture
`v2/internal/bap/testdata/fireteam-idle-departure-tail.json` strips all C08 tokens
and redacts C0e tail keys while preserving the inert C20/C15 bodies, original
hashes and private-slice provenance. Behavior tests establish the source through
real authenticated C03/C15, then execute native-ordered leave and cleanup through
the outer dispatcher. This correction was frozen for independent qualification;
no running native server was changed.

## 2026-10-16 bounded Mission End emulator wait diagnosis

Candidate13's Mission End host stopped advancing while its game PPU threads
waited in emulated semaphore/event APIs. The native owner's first symbolized
host snapshot sampled SPUs in RSX IO-map reservation locks, `vm::writer_lock`,
DMA processing and JIT execution. Those samples alone do not establish a lock
cycle. The exact deployed emulator is SHA256
`be149eae651d4452aded249d8ae6616685a533536fd37be1ffb90e134b6e733a`, GNU build ID
`ed85da0e8c43d59bfff1fa5112dd8df86f0df4df`. Its cycle-L provenance and incomplete
compile-input-manifest limit are documented in
`notes/winters-run-presentation-fence.md`; the tracked surface dependency patch
does not directly modify the sampled VM or IO-map lock implementations.

Exact executable disassembly places the RSX saved PC at offset `04755c98`,
immediately after `run_FIFO`, consistent with its idle-FIFO tail yield. A second
bounded owner-run capture detached cleanly in under one second and found VM
exclusive-lock bits0, all64 active range values0, registered reader-slot mask
`3f`, configured PPU count2 with both active CPU pointers0, and RSX state0.
The sampled SPU2 CPU state was also0. SPU0 and SPU3 had moved into JIT execution;
SPU2 had moved out of its earlier lock frame into DMA processing. The raw capture
is retained privately as trial7
`server/evidence/mission-end-host-stall-vm-locks.txt`, SHA256
`e4fca7d66af07b5aa573db9b2b5b61ce25725fe7c7a6e4619946cf526aef4923`.

This excludes interpreting those earlier sampled frames as a demonstrated
persistent host VM/RSX lock deadlock. It does not identify the missing game
semaphore/event producer, prove a game scheduling cycle, or exonerate all prior
protocol behavior. No direct custom-patch cause or evidence-based configuration
change was established. The coordinator chose ordinary owned emulator restart
with a separately reviewed earned postgame continuation, preserving the binary
and configuration. No lock words, CPU flags, game completion or runtime events
were forced, and no further live capture was requested.

## 2026-10-16 client environment and cache isolation audit

The recurring `.22` client stall also occurred during ordinary public Tower
fly-in, before fireteam formation or campaign selection, while `.21` remained
healthy. Read-only comparison found identical emulator SHA256 `be149eae…733a`,
ELF SHA256 `81d64ef7…ee1c`, complete active config SHA256 `475f0c1d…55ba`, launch
script SHA256 `7aef621e…4fa5`, container image, NVIDIA ICD, selected GPU, and
diagnostic environment. Both used LLVM PPU/SPU, Safe SPU blocks, OS scheduling,
CPU affinity0–31,16GiB memory without swap and2GiB shared memory. Both had the
same DNS/network redirection and public RPCN service settings; account
credentials were omitted. Neither had custom-config or patch files, nor active
diagnostic marker files in its private `/tmp`. The identical executable makes
its versioned custom-patch set identical between these clients, subject to the
existing incomplete source-input provenance limit.

Actual profile/cache/log mounts were writable. Their common backing filesystem
had about59.6GB available and54.2million available inodes. Both containers'
memory-limit/OOM event counters were zero, and the inspected client logs had no
storage-permission, no-space, device-lost or out-of-memory matches. These checks
found no concrete resource, binary or setting asymmetry explaining the stall.

The separately writable cache trees differed. `.22` also contained an unused
nested `cache/cache` copy. Comparing active matching ELF cache directories found
52,517 common files, with1,913 differences confined to shader/pipeline files and
two mutable `spu-safe-v1-tane.dat` files; common published CPU object archives
were byte-identical. This is a concrete cache difference, not proof of corruption
or of a cache-caused stall.

The coordinator authorized one diagnostic isolation owned by the native worker:
preserve stopped `.22` cache contents in a dated sibling while retaining the
Docker bind-mount root, then reuse only published immutable `*.obj.gz` artifacts
through an exact path/hash manifest. Mutable shader/pipeline databases, SPU
index data, inherited temporary files, old logs and the nested cache copy are
excluded. Native compilation creates fresh shader/pipeline state. RPCN/MAC/save
identity, emulator/ELF/config/network, healthy `.21`, and earned server state stay
unchanged. No cache, emulator or server mutation was performed by this reviewer;
the isolation outcome belongs to the native evidence log.

### 2026-10-16 — Candidate 11 qualification and paired trial handoff

Candidate 10 passed the full SQLite Go suite and PostgreSQL DB suite (318.763s),
but its PostgreSQL-configured BAP suite exposed an ambient inventory test
fixture that allowed an unrelated, legitimate Dvalin FR002 drop. The isolated
diagnostic witnessed raw item 37353 with readiness guards satisfied. Holding
that relic in the fixture excludes another drop through ordinary production
eligibility; production loot behavior and strict wire assertions are unchanged.
The corrected case passed 20 repetitions, and all nine ambient cohorts passed
three repetitions under the race detector (120.452s).

Candidate 11 includes exact auxiliary-manager admission and that fixture fix.
The immutable remote source snapshot verified all 3,024 manifest entries before
checks. Manifest SHA-256:
`10b7021f8d9354f0cbe83943bfbc1f40d9911b7466933286172d765a52efe66a`.
Full `go test ./...` passed (BAP 121.857s, DB 30.042s); focused mission-group,
sense, resource-service, and Tower tests passed under `-race` (57.878s).
PostgreSQL-configured BAP passed (120.306s); pinned staticcheck v0.8.1 and the
server build passed. The production DB source is unchanged from candidate 10's
passing full PostgreSQL DB run.

Server SHA-256
`5144187d44a988b0c0a8abaac5889e325a03c05123516217987e52061a1ac1c7`
was verified at build and deployment destinations. Native worker authorized to
start isolated trial 6 with the preserved starting DB and normal migration.
Both-player mission load, staggered bubble transitions, completion, private
results/rewards, and group orbit remain pending native evidence at this point.

### 2026-10-16 — Candidate 11 paired mission load; candidate 12 cleanup qualification

Native trial 6 passed public Tower load, native Join Fireteam, and the group
return to orbit. Normal Director launch of The Dark Within then produced owned
Current 56 for both characters: host primary frame 1426 at 07:44:08.533892 and
auxiliary frame 1414 at 07:44:08.499719; guest primary frame 1514 at
07:44:11.525363 and auxiliary frame 1504 at 07:44:11.456516. Both rendered the
Steppes and initial objective, with four fresh activity streams and no repeated
admission, sense-envelope, or participant-persistence error. This establishes
paired load, not yet staggered transitions or mission completion.

A separate bounded review found deferred mission C0d reservation releases were
not consumed on exact-core departure. Candidate 12 fixes that lifecycle with
host, generation, reservation revision, and complete identity fencing. Renewed
reservations and replacement cores remain protected. Its 3,025-entry source
manifest verified before checks, SHA-256
`55a3077de5c67dfc6037b4caaf193e7eafcb40ec9e0cdd67d41cfb090a5c7a0e`.
Full Go tests passed (BAP 118.536s), focused group/resource/Tower race checks
passed (62.940s), and staticcheck v0.8.1 plus build passed. Server SHA-256
`132c6641a3a502c7b31f7534aeb5a0e32a6b4d4ddb9c699800a3fa5d3ef78ad0`.
Candidate 12 is qualified offline but not deployed; the active native trial
continues on candidate 11 to preserve its useful paired mission state.

### 2026-10-16 — Staggered crossings and corrected idle-departure diagnosis

Candidate 11 trial 6 established host-only 56→48 (primary frame 2998 at
07:48:37.519442) while the guest stayed 56. Guest catchup reached 48 (primary
4230 at 07:51:15.939744); both rendered each other and controller movement.
Guest-only 48→64 then passed (primary 5299 at 07:53:55.788952), while host
remained 48. Host subsequently reached 64 (07:57:08.713869). Bounded reverse
movement did not cross back, so no reverse-bubble acceptance is claimed.

The later departure initially appeared to be a transition lifecycle failure,
but native screenshots corrected that interpretation: **both clients displayed
Still There? and returned to orbit for inactivity**. Many stick/camera inputs
had occurred without enough digital gameplay input. Native auxiliary C0e frame
6245 preceded the backend error. Its following C20 frame 6253 carried map 8
and three entirely empty entity masks; the server rejected it after clearing
admission. Primary C0e was followed by an inert C15 with normalized empty
Current/Requested references and explicit zero flags/state. These are genuine
cleanup robustness gaps, not evidence that replication triggered the departure.
The lifecycle owner is adding narrow successful-leave-receipt handling; no
world sensor/epoch changes are indicated by this error chain.

Normal idle dismissal showed the party had dissolved. Main sessions remained
healthy; the native worker is reforming through Tower and relaunching normally
on the same server, with purposeful digital and stick actions for both players
between measurements and hops. No Ghost interaction, combat, or rewards had
been earned before idle withdrawal. Mission completion acceptance remains open.

### 2026-10-16 — Candidate 13 cleanup qualification

The receipt-bound terminal cleanup correction is included with candidate 12's
deferred reservation release in immutable candidate 13. All 3,027 source
manifest entries verified before checks; manifest SHA-256
`02ab7d968d239944af0382e43d38bae07e4341342ca41e048e63a371b67b5fef`.
Full `go test ./...` passed (BAP 122.688s, DB 29.561s); focused departure tails,
mission groups, resource service, and Tower cases passed under `-race`
(133.900s). PostgreSQL-configured BAP passed (123.674s), pinned staticcheck
v0.8.1 and the build passed. Server SHA-256:
`3be562879559a8e44d06500d552fa14b00e12f35439ee4427ea3719a3cf1d3fb`.
No deployment/restart of the ongoing candidate 11 native trial was performed.

Formatting check passed for all 1,609 tracked and new implementation Go files
before the additional cleanup files; later final formatting remains required.
A broader sweep also encountered a pre-existing untracked captured diagnostic
Go snippet under `captures/rpcs3/analysis/20261011-siege-warmind-normal-composition/`.
That unrelated artifact was not edited or included in implementation staging.

### 2026-10-16 — Earned postgame presentation continuation authorized

The ordinary candidate 13 trial completed real gameplay for both authenticated
characters: both staggered forward boundaries, Ghost deployment, actual deaths
and normal respawn, individual kills, and the guest's real Super kill of the
final Wizard. Shared countdown and private receipts reached both; the guest
rendered Results. The host stalled eight seconds before Results, with the exact
cause unresolved. Symbolized native sampling and a later lock-state sample did
not demonstrate a persistent VM/RSX lock deadlock. No emulator/configuration
change or lock/game-state forcing was justified.

A separately reviewed, ignored continuation harness was built from immutable
candidate 13 plus five pinned overlay leaves. It binds only the two original
authenticated participants to the exact completed runtime and presents the
committed personal scoreboards/reward receipts after fresh native admission.
It does not replay gameplay, completion awards, or quest consumers. A fresh
frozen presentation clock is used; original elapsed duration is not restored.
This is an earned presentation continuation, not a fresh full gameplay pass.

Independent preboot comparison verified all 59 tables (including sqlite_sequence)
and complete schema/index/trigger SQL. Trial 8 DB SHA-256 equals the earned
backup: `d6aeaedbf90cbbe614ba208a70422da1cb810ef72f8eb85d8f2259b5e279dff0`.
The runtime remains revision 43/postgame with empty outbox and all seven existing
award receipts. Normal delivery may relocate the four existing reward items
and clear pending references; it may not create new items, XP or quest credit.

Focused real-admission/whole-writer tests passed (5.302s), related cases under
`-race` passed (99.034s), pinned staticcheck v0.8.1 passed on a separate materialized
copy, and the isolated build passed. Binary SHA-256
`3cf5f6f8ca74f9680acc33ff14726700c1b3789252fcb54bfffca44c8625ef92`
was verified at deployment. Overlay source-manifest SHA-256:
`f3563c8a0d0172a7c47efceda3d882fceda5fa05c80a406eef961f470e01bcf4`.
The native owner was authorized to restart only the owned pair/server with
normal strict authentication, seed none, and the exact earned-instance guard.
Paired visual Results and group orbit remain pending this continuation.


### 2026-10-16 — Paired Results and shared orbit accepted

The separately reviewed earned continuation displayed native Results on both
clients at 10:18:36 UTC: host one kill/one death, guest two kills/one death,
each with two private item icons and the peer's personal statistics. Normal
host Triangle Continue began at 10:19:00.667221. Both clients returned to shared
orbit, retained both ships/account cards and the original leader, and responded
to bounded cursor input at 10:19:40–41. The guest displayed Waiting for Fireteam
Leader. Root independently inspected the host Results and guest orbit previews;
the world reviewer inspected all four retained previews against their sidecars.

This closes the requested paired launch, forward bubble-transition, shared
objective/combat, private completion, Results and group-exit checks across the
ordinary candidate 13 gameplay run and the explicit earned presentation
continuation. It is not an uninterrupted paired completion: the original host
stalled before Results. Reverse crossings and cooperative checkpoint wipe/rejoin
were not established by this trial.

The repeated client stall also occurred during orbit/Tower staging before the
earned mission hooks ran. Inspection found no concrete malformed packet or
persistent native lock deadlock. The affected client's mutable cache was
reversibly isolated, preserving its original cache and retaining only verified
immutable CPU objects. The subsequent successful staging and continuation are
an association, not proof of cache corruption or a causal emulator fix. No
production workaround for this unresolved stall was added.

The independent final persistence review compares the original earned snapshot
with consistent post-orbit backups: all 59 tables and complete schema are
accounted for, original gameplay/events/award receipts/XP/quest state/item
identities remain unchanged, and only normal bookkeeping and delivery of four
existing pending items differ. Its detailed classification and hashes are in
`progress_logs/2026-10-15-fireteam-private-progression.md`. Compact native proof
is in `captures/rpcs3/analysis/20261016-fireteam-earned-postgame-native/`; the
isolated launcher provenance is in
`captures/rpcs3/analysis/20261016-fireteam-earned-postgame-continuation/`.

The production tree still matches all 3,027 candidate 13 source-manifest hashes.
Full Go tests, focused race checks, PostgreSQL checks and pinned staticcheck
passed as recorded above; final implementation formatting covered 1,610 Go
files without violations. Later edits are documentation/evidence only. Both
owned emulators, bounded helpers and the diagnostic trial 8 server stopped at
10:20:33; unrelated trials were untouched. Root also stopped its owned ephemeral
PostgreSQL test container. The original earned DB and preserved cache remain
available privately; the earned launcher remains isolated from production.
No commit or push was performed for this task.
