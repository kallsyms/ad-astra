# October 15, 2026 — shared campaign private progression

Starting source: `ae5c2f02`. This worker owned recipient rewards, combat XP,
personal statistics and quest persistence. The coordinating worker owns the
native reservation/admission, shared runtime, world replication and full-tree
validation. No native controller, account preparation, commit or push was
performed in this lane.

The earlier native failure is recorded in
`progress_logs/2026-10-15-fireteam-bubble-validation.md`: independent mission
instances and an unimplemented C0c reservation prevented arrival. This change
uses the new common campaign runtime without merging investment contexts.

Implemented boundaries:

- `game_participants` durably records the exact authenticated recipient chosen
  by native admission. Its API validates the scoped account/character and an
  unfinished original host launch. Native reservation authority remains the
  admission adapter's responsibility. A new guest award must also match a
  persisted common completion or personal combat-XP command issued after
  admission; the durable roster does not authorize arbitrary new awards.
- Completion chooses the facade's own main stream and validates its current
  selected account/character. Item runtime keys include that recipient, avoiding
  collisions when two characters share an instance and reward index. Each
  character keeps independent immutable completion, delivery and quest receipts.
- The admitted combat adapter stamps personal identity. The shared runtime
  retains aggregate counters plus `participantStats`; legacy totals migrate to
  the immutable original runtime owner even when a guest reports first. Existing
  C03 admission digests already separate identical serials from different
  characters, and canonical ambient/primary death deduplication is preserved.
- Typed `Command.Participant` carries only combat-XP ownership. Common command
  fanout skips other recipients for that award. Completion still fans out to
  each admitted recipient and uses each one's own quest baseline and receipts.
- Results boards carry both keyed personal statistic rows, local character
  first, with reward identities only on its private row. Peer inventory item
  identities never enter another account's investment resource publication.
  Reward publication sends the full counted roster, and retained rewards match
  character identity rather than row position. The test decodes actual wire
  records to catch roster truncation and private reward leakage.
- Runtime combat commits may atomically credit an admitted guest while using
  the original host's scoped runtime store. Ordinary private APIs retain their
  cross-account fence. Replay also checks the original persisted event's
  participant, including the original owner of historical untagged events.
- Departure blocks new guest awards. Already committed receipts, pending item
  delivery, and completion quest decisions can still recover after departure.
  A changed selected character or retired facade cannot redirect an award.

Focused validation was run by the coordinator on epyc2, preserving the agreed
separation between build and native-trial hosts. The initial recipient suites
passed for game, BAP and SQLite DB, and the same set passed with the isolated
PostgreSQL backend. Subsequent source hardening and regression additions are
included in the coordinator's coherent final-tree checks; those results belong
to the central repair/trial record.

The regressions cover a real host-scoped runtime commit crediting only the
guest's native combat decision; unadmitted and host-relabel negatives; duplicate
combat/death events; source-only XP; distinct item identities; duplicate
completion; separate keyed Results counters; private inventory publications;
own-receipt quest progression; departure recovery; and selection/retirement
guards. The paired completion test declares an explicit terminal fixture and
does not claim to complete a native mission.

Persistent Director checkpoint flags and encounter reward authorization remain
the existing Crota raid policies. Shared raid checkpoints, raid encounter
awards and party wipes are outside this campaign implementation. No generic
guest-award bypass was added for those separate activity families.

Static review caught two assumptions that a solo test would miss: DB ownership
had to recognize authenticated participants, and the first new reporter could
not determine who owned legacy solo counters. Native two-client Results and
settled group return remain the coordinating gameplay worker's acceptance
boundary; bulk trial evidence stays in its ignored trial directories.

## October 16 UTC addendum — existing-database migration omission

Candidate9's first mission launch on trial4 exposed `no such table:
game_participants` during departure persistence. The original implementation
added the table to `gameSchema`, which runs only in `adopt-game-schema`; it
omitted a separately named upgrade step. Fresh SQLite/PostgreSQL fixtures passed
because they executed adoption. The prepared native account fixture already had
all19 previous migrations, so ordinary startup correctly skipped adoption and
never created the new table. This was a source migration omission, independent
of the concurrently diagnosed native guest C03 admission binding.

Read-only inspection verified the actual trial4 `server.sqlite` connection's
main database, complete versions1–19 ending `quest-world-loot-decisions`, and
absence of `game_participants`. The consistent post-launch backup confirmed the
same shape when opened read-only with `immutable=1`; its WAL-mode header/root
ownership prevented an ordinary read-only open without sidecar access. Neither
database was mutated or manually repaired. Account/character data, credentials,
and bulk trial media remain in the ignored trial directory.

The correction appends migration20, `durable-game-participants`, using the normal
transactional startup migration path. Fresh-schema adoption remains intact.
`TestGameParticipantUpgradeReopensExistingStoreAndScopesBothAccounts` retains the
exact previous19 named receipts, reconstructs the pre-feature missing-table
shape, closes and reopens the store, and checks existing migration receipts,
mission state, characters and inventory are unchanged. It then verifies owned
guest admission/departure reaches the reopened root database while the host's
private view cannot depart that guest. A separate fresh-store test checks the
new named receipt and its unchanged timestamp on repeated startup. Both tests
use the same backend harness for SQLite and PostgreSQL.

The coordinator owns focused validation and the next candidate startup against
the preserved pre-feature native database. A manually created live table would
hide this upgrade defect and is not part of the fix. Future persistence work
must test a fully migrated previous database, as well as fresh creation, whenever
a new schema dependency is added.

Coordinator validation of the frozen migration fix passed both focused tests on
SQLite (`0.451s`) and isolated PostgreSQL (`2.053s`). The source snapshot combined
candidate9 with the frozen DB/world corrections; the next coherent candidate
also includes the independent guest admission fix. Production source remains
frozen pending that build and native startup qualification.

## October 16 UTC addendum — ambient allocation fixture eligibility

Candidate10's full PostgreSQL-configured validation found an intermittent
`TestQuestActualAmbientConnectionDispatchAndPickup/current` assertion: the
second measured physical-allocation publication also contained inventory state.
This BAP fixture creates its SQLite store directly, so the configured
PostgreSQL backend does not make this a PostgreSQL-specific source failure.

An ignored Go overlay on the immutable candidate10 source reproduced one
failure in20 current-cohort repetitions. Compact source observations established
that the primary's publication, scene, Ready/Started and load guards were all
valid at frames2500/2501/2504; frame2500 had committed its original fact. The
2501 receipt was allocation-only. The 2504 receipt also had one `GrantedKeys`
entry, with no quest acquisition, retirement or native-value change. A second
provenance run identified that actual item as installed raw kind37353, the
Dvalin FR002 relic in the mission bucket. Its production one-percent personal
kill roll includes the fresh random instance ID, making this unrelated grant
intermittent. A combined item grant correctly uses wider inventory publication;
this was neither the historical initializer-write race nor an asynchronous
unrelated resource packet.

The fixture now begins with a normally granted, owned FR002 relic. The existing
production eligibility rule prohibits another relic while one is held, making
the two measured reports allocation-only without choosing a random seed,
changing loot policy, adding a test mode, or relaxing any assertion. Captured
native inputs remain unchanged. Independent Dvalin behavior tests remain
intact, and the exact one-child/field10 publication invariant still applies.
The fixture-only overlay passed20 current-cohort repetitions in21.088 seconds;
full ambient control/delayed-publication cohorts under the race detector are
being checked separately. The frozen native candidate's production code was
not changed by this fixture correction.

All nine ambient dispatch/pickup cohorts then passed three repetitions under
`-race` in120.452 seconds, including delayed initializer publication and the
foreign/stale/uninitialized/withdrawn/current-scene/disconnect/later-acquisition
controls. The candidate10 source stayed immutable; both validations used an
ignored test-file overlay. The only proposed tracked source delta for the next
candidate is this fixture's explicit held-relic starting state.

## October 16 UTC addendum — candidate13 earned private publications

Read-only inspection of the paired trial7 earned database and emitted packets
confirmed private completion accounting for the real native mission. The native
host is `pair-follower` on `.22`/primary5; the native guest is `pair-leader` on
`.21`/primary6. Original container names are reversed relative to those roles.
The shared runtime reached revision43, `postgame`, with no pending commands.
Personal counters are host1kill/1death and guest2kills/1death, while aggregate
counters are3kills/2deaths. Both character receipts name the same persisted
completion command and completion time,1792140287597ms. Each character earned
3500completion XP and two distinct owned item identities. Combat XP is15 for
the host and215 for the guest. Neither character owns the campaign quest;
their separate quest receipts correctly record `quest-not-owned`. Both retain
two pending reward references for ordinary delivery after Results/return.

An ignored diagnostic Go overlay used the candidate13 production parsers on
the exact server emissions; it made no production or fixture changes. Host
frame8086 and guest frame8094 each contain a4438-bit scoreboard with two keyed
rows, the recipient's character first, correct personal counters, two own
rewards on that first row and an explicitly empty peer reward vector. The
preceding statistics boards also contain both correct rows. Each completion
inventory/status pair is1527/64bytes, with two own item resources, three own
character-summary deltas and the normal progression-world resource. No peer
reward identity appears in either private publication. The guest's preceding
larger inventory update is its own final-Wizard combat XP publication.

The host continued reporting gameplay until08:45:09.404691UTC, after the paired
08:44:47.599–47.761 completion burst, but stopped before the08:45:17.601 Results
compound arrived. The separate world-worker comparison found matching activity
controller phases and internally consistent private countdown clocks. These
observations establish no malformed private publication; they do not establish
the cause of the host's stall. Guest native Results is visible, while host
Results and settled final group Orbit remain unverified.

The consistent earned SQLite backup SHA256 is
`d6aeaedbf90cbbe614ba208a70422da1cb810ef72f8eb85d8f2259b5e279dff0`.
The ignored filtered-frame diagnostic input SHA256 is
`9dd9ce79cf4e32c64ce5cc93c3aa8a94ea62b0d3e50fdfbe82e084bc43b95220`;
the parser diagnostic passed on the immutable candidate13 source in0.371s.
Small native previews and complete build/assistance provenance are recorded in
`captures/rpcs3/analysis/20261016-fireteam-candidate13-native/`, including patch
manifest
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
Private database/transport material and the diagnostic overlay remain ignored.
The trial used guarded travel and bounded vitality assistance after actual
normal respawns, with real controller melee and a Striker Super for the final
Wizard; no completion state was injected.

## October 16 UTC addendum — isolated earned postgame continuation review

The authorized continuation restores the earned trial7 database into isolated
trial8 to validate the remaining native presentation and departure. Independent
read-only comparison found all59 tables, including `sqlite_sequence`, their
columns and the complete schema/index/trigger definitions exact before boot.
Both standalone databases passed `quick_check` with zero foreign-key issues.
This comparison includes inventory, all seven shared-runtime award receipts,
original event/receipt journals and both characters' saved counters; it is not
merely a runtime-state or selected-table comparison.

The ignored helper retains original host `pair-follower`, original active
participant `pair-leader`, the exact revision43 postgame runtime and an empty
outbox. Fresh strict authentication and each selected character bind separate
private facades. Ordinary native C03/C0c still establish replication admission.
A narrow read-only check recognizes only the original active guest row; the
production unfinished-launch admission rule remains unchanged. Fresh manager
Current/Ready/Started must settle for both participants before private Results
publication. The helper blocks gameplay, quest and collectible consumers, reads
the original owned items and receipts, and uses existing whole-write publishers
for private statistics/rewards, completed status, a frozen fresh clock, expired
countdown and Results. It dispatches no gameplay or completion event and calls
no award or quest reconciliation method.

Review corrected two draft errors: there are seven award rows, rather than
four; and authenticated connections receive distinct scoped `Server` copies,
so the disposable server identity must use their common registry. A separate
guard prevents a repeated selection under another launch context from retiring
and reassigning the same saved facade. Tests now exercise distinct authenticated
server copies, the actual native C03/reservation/bare-guest path, both Ready and
Started handshakes, private two-character Results, and failed status writes.
Neither Activated nor a Results latch can commit after that failed main write.
The presentation test compares all59 tables and permits only normal session
and resource-clock bookkeeping; original game state and receipts remain exact.

Focused earned-helper checks passed in5.302s. Related mission-group,
participant, completion and gameplay-clock cases passed under `-race` in99.034s.
The pinned staticcheckv0.8.1 BAP check passed on a separate materialized parent
plus overlay after its virtual-new-file loader refused the Go overlay form;
that failed diagnostic attempt is preserved separately. Independent source
comparison found only the three reviewed hooks and two private helper/test
files different across6506 parent/6508 materialized files. The frozen private
manifest SHA256 is
`f3563c8a0d0172a7c47efceda3d882fceda5fa05c80a406eef961f470e01bcf4`;
the built binary SHA256 is
`3cf5f6f8ca74f9680acc33ff14726700c1b3789252fcb54bfffca44c8625ef92`.
Production source was not changed.

This source/database review authorizes no claim that both clients reached
native Results or Orbit. It validates an isolated earned-presentation entry,
with fresh managers/clocks; the original elapsed gameplay duration is not
restored. The coordinator owns native GO and the subsequent before/after audit.
Ordinary deferred delivery may move the same four item identities from pending
inventory into backpack membership without another grant. Any such changes,
and normal authentication or lifecycle bookkeeping, must be recorded explicitly;
new combat, completion awards, XP or quest credit are outside this continuation.

## October 16 UTC addendum — final earned continuation database audit

The native owner reported both actual Results at10:18:36UTC, then real host
Triangle Continue held8seconds, visible host Orbit at10:19:18 and guest Orbit
at10:19:20, with paired ships/cards and responsive subsequent input. The
10:20:09 consistent settled-Orbit backup is byte-identical to the10:19:32 first
Orbit backup, SHA256
`f30f46c2a4e5ef39bdfa0ee992ee8ada6337004e5b6b8b7a8607ea200fcf3443`.
There is no separate pre-Continue database backup. The owner stopped both owned
emulators and the trial8 server after preserving final evidence.

Independent read-only comparison of all59 tables and the complete schema passed
semantic review. Both databases passed integrity and foreign-key checks. All49
unmodified tables are exact, including every original game instance/event/event
receipt, all33 award rows and seven shared-runtime receipts, characters,
progression/XP, quest data, equipment, currencies and history. The original
runtime remains revision43/postgame,43events/23event receipts, empty outbox,
host1kill/1death and guest2kills/1death. Its raw state hash is unchanged. The
participant row is also exact, retaining `active=1` in this pre-teardown
snapshot; no departure-flag change is claimed.

Every difference in the ten changed tables has a bounded explanation:

- The same four owned reward identities moved from `inventory` to `backpack`;
  all177 item identities/owners and each account's39 items are preserved. Only
  those four rows' container and update timestamp changed.
- Their existing membership moved163→96 for the primary weapon and164→66 for
  chest armor. Orders338/339 became340/341; each character's next order340→342.
  Only these four references changed, and the four pending rows were removed.
  The earlier consistent post-tower-stall snapshot already has pending0, so this
  is ordinary login recovery before final Results, without a Continue-specific
  timing or new-grant claim.
- Eight fresh login rows/keys, fourteen activity-session rows and twelve
  resource-clock rows were added for the same two owned characters. Every old
  row is exact; new resource clocks reference only new owned sessions and their
  own account parents. The two accounts changed only `updated_at`.
- Only the host's client preference state changed. The final1090-byte state
  exactly matches its captured SettingsWrite frame5381 at10:17:10.752730UTC.
  Two encoded preference flags changed; neither helmet mode nor any character
  profile changed. No unsupported individual tutorial meaning is inferred.

The compact redacted record is
`captures/rpcs3/analysis/20261016-fireteam-earned-postgame-continuation/independent-db-audit.json`,
SHA256 `b2833615c93a4b4106ebf48b8ce4b9f0ed5258de874b97508451fbdce815591b`.
It records full schema/table comparison, every allowed row-change class, native
milestones, original/continuation build pins and limits. No new gameplay,
completion reward, XP or quest credit was added. The reviewer used no native
controls, live database mutation or production source edit. This closes the
private progression/results audit of the explicitly earned continuation; the
original assisted gameplay and intervening cache-only host recovery remain
separate native provenance.
