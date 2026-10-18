# Mission and strike population review

Work started after the October 16 ambient/Nexus/Pits pass. The requested scope
is the remaining implemented story missions and strikes: review independent
authored populations, compare real generator capabilities, and repair omissions
whose ordinary-mode membership and activation conditions can be supported.

The serving inventory has 36 main-story gameplay kinds, three additional
special gameplay kinds, and 14 ordinary strikes. Nexus and Summoning Pits carry
their October 16 review, leaving 51 new reviews. Taken and quest strike policies
remain separately classified. Crota, cinematics, and patrol beacons are listed
for scope accounting, not included in a new implementation campaign here.

## Ownership

| Lane | Scope |
| --- | --- |
| Shared audit | Independent raw extraction, production-builder probes, comparison tooling, shared ambient policy |
| Earth/Moon strikes | Devils' Lair, Will of Crota, Fallen S.A.B.E.R., Shadow Thief, Blighted Chalice |
| Outer strikes | Winter's Run, Echo Chamber, Dust Palace, Cerberus Vae III, Undying Mind, Sunless Cell, Shield Brothers |
| Earth/Moon story | Thirteen original/Dark Below campaign missions |
| Venus/Mars story | Fifteen original/House of Wolves campaign missions |
| TTK/special story | Eight Taken King campaign missions, First Firewall, Shadow Call, Dread Patrol |

Root owns integration, review, and the shared build/native-validation queue.
Workers own their implementations and supporting activity reports. Existing
uncommitted October 16 changes are preserved; no commit or push was requested.

## Evidence and acceptance rules

- Raw scenario resource groups, dynamic squad descriptors, and fixed-actor
  parent joins form the source roster. Retained runtime catalogs alone are not
  a complete independent denominator.
- Positive generator output establishes a capability, not script reachability,
  actor allocation, or retail timing. Missing sources and unprobed custom
  adapters remain unresolved rather than being counted as zero.
- Contemporary guides establish encounter ordering and mechanics. Package
  identities and native consumers establish numeric bindings; names alone do
  not prove ordinary-mode membership or a spawn schedule.
- Optional additions do not become new mandatory kill gates. Each change needs
  explicit prerequisites, finite/recurring behavior, retirement, and restoration
  handling. Reconstructed quantities or timing remain identified as such.
- Existing full-mission completion proofs carry forward. Gameplay checks target
  new physical/population boundaries after offline review, not repeated full
  clears of every activity.

## Initial integration observations

The first proposals already distinguish three different cases: a previously
missing optional group at an existing earned combat phase, a group released by
an authored travel trigger inside a scene, and an existing group that is being
released too early. Shrine of Oryx falls into the last case: its previous
implementation enabled reinforcement groups together, whereas the guide
describes boss-health thresholds.

Shrine's wire BODY quantization is not linear `code/15`. Interior code `k`
decodes as `(k - 0.5)/14`; codes 10 and 6 are the first representable observations
below 70% and 40%. Historical snapshots also lack optional-minion observations,
so their former clear state cannot honestly be reconstructed. New tracking
must not invent a historical clear or respawn all such troops on restoration.

Local disk space fell below 1 GiB. Compilation moved to independent remote
checkouts based on the preserved October 16 clean validation tree. Clearing the
regenerable local Go build cache recovered about 5 GiB; captures and development
artifacts were not removed. Worker test copies are distinct from the immutable
baseline and from the final integrated validation tree.

## Offline review and implementation

All 51 newly assigned activities have individual reviews. The shared extraction
independently closes 62 scenario/world catalogs against the verified installed
manifest. This establishes the supported resource, squad and fixed-parent
inventory; it does not recover every original activation script.

| Activity | Bounded correction |
| --- | --- |
| The Last Array | Seven optional Lunar upper controllers during the search stage |
| Restoration | Captured Riksis damage thresholds drive two finite support refills after the current supports clear |
| Shrine of Oryx | Existing optional reinforcements split into initial, 70% and 40% boss-health stages |
| Scourge of Winter | Two optional lower-lair cohorts after the authored entry trigger |
| Eye of a Gate Lord | Two ascent cohorts earned independently by overlapping stair/hill volumes |
| Enemy of My Enemy | Two ordinary Taken-Thrall cohorts after containment clears start the Echo fight |
| Dread Patrol | Opposing private Hull cohorts after the first physical beacon interaction |
| Shadow Thief | One finite optional Captain during the Walker encounter |
| Fallen S.A.B.E.R. | Existing Exploder cohorts moved from coolant completion to actual arc-charge pickup |
| Will of Crota | Six fixed Cursed Thralls after Ghost, first hill and final-hillside entry |
| The Sunless Cell | Two ordinary battery Wizards in the earned Asylum stage before the Runes |
| Winter's Run | Two ordinary sniper cohorts in the existing late Aksor phase |

These corrections preserve mandatory progression gates and separate ordinary
content from difficulty/quest alternatives. Counts and trigger assignments that
are reconstructed rather than recovered remain identified in the lane reports.
The prior October 16 ambient, Nexus and Pits changes remain intact.

Review caught several important distinctions: zero dynamic demand can still
enable a fixed actor; candidate alternatives are not an enemy count; overlapping
travel volumes cannot require one delivery order; omitted zero commands can
leave old demand alive; and group1 resources in private scenes need primary
mission admission. World-catalog retention alone does not supply those private
actors. Concrete unresolved registration and timing gaps remain in the reports.

## Integration follow-up

The first frozen integrated candidate passed pinned staticcheck, server build
and all 563 Python tests (14 skipped). The full Go run exposed one intermittent
departure test failure, also reproduced against the unchanged October 16
baseline. An asynchronous membership publication could reserve a response or
observe state after its recipient's mission admission had retired.

The fix binds peer publication to the exact captured core and generation,
rechecks before reserving output, and defers observation to the successful
serial write. A stale standalone peer snapshot is dropped before encryption or
I/O without closing a replacement admission's connection. Other output and
receipt failures retain their normal handling. The original regression was not
weakened; it and deterministic retirement/replacement/queued-write cases passed
100 repetitions. This is an existing lifecycle bug found by integration, not a
population activation rule.

Final integration and targeted native checks remain in progress. New trials
are isolated from earlier runs and reuse qualified earned prefixes where
needed; unchanged full-mission completion checks are not being replayed.

Candidate2 passed the complete Go suite, pinned staticcheck and 570 Python tests
(14 skipped). A fresh independent review then found an optional-effect side
effect in Gate Lord: its common projector disabled the mandatory summit trigger
whenever an optional ascent effect ran. The fix derives summit arming from
earned approach state rather than the effect name. A new real-adapter regression
passes admission, reordered optional C12 reports, retained serving snapshots and
actual summit entry; the old projector fails that same test. Independent
re-review confirmed closure. The isolated `candidate2gatelord` build differs in
only this projector and its test; its source manifest is preserved beside the
ignored candidate2 evidence. Final integration will include this correction.

The Restoration follow-up also corrected stale research: current shared
observations already expose qualified Riksis health, and the original hardware
stream contains the required generation seed. The original absence claim had
come from scalar-only inspection of that stream. Current implementation work
uses those independent observations and preserves the initial completion quota;
it does not infer two new waves merely from unused squad names.

## Checks learned from this pass

- Review optional effects through their full serving projector. A correct
  script transition can still disable an unrelated mandatory trigger when its
  effect shares a broader packet generator.
- Build lifetime tests from the actual cold constructor and original effects.
  Manually supplying a generation hides absent retained authority. Restoration
  review caught this before release: its initial fixed-support parents had no
  retained generation, while the new input bridge required one.
- A transport replacement may retain the activity's join generation. Observation
  identity needs the transport identity too; reset sequence and active witnesses
  for unfinished original groups as well as new optional rounds, while retaining
  genuinely earned clears.
- Revisit old unknowns against newer shared decoding. The original Riksis seed
  was inside a mixed sensor update omitted by a scalar-only investigation.
- Distinguish source resource-group numbers from public/private ownership, and
  join fixed actors to their own scene-scoped parents. Neither a world-catalog
  row nor a positive isolated builder call proves a mission admits that group.
- Reproduce the complete known-working container configuration before launching
  a trial. Partial copies lost GPU/Qt settings, resource limits or the API
  origin and delayed validation without revealing a gameplay defect.

Native evidence now closes Dread Patrol's physical first-beacon activation,
S.A.B.E.R.'s real charge pickup, and Scourge's exact lower-lair trigger. Each
observed empty source squads before the prerequisite and owned moving actors
afterward. These trials stop at their changed boundary; they do not claim a new
full mission clear, additional rewards or validation of every optional cohort.


### Final review and candidate3

Independent re-review closed Restoration's three startup/reentry findings. The
original three support constructors omit generation; they continue to do so.
Their exact source-qualified, fresh initial observations are classified
separately from received generation evidence. After a restart, the existing
strict native-seed requirement still applies. The regression uses the actual
cold constructor, original effects and complete original hardware messages,
rather than injecting a generation into the fixture. Scope resets clear
unfinished initial and optional witnesses, preserve earned clears, and include
the transport identity even when the activity generation is retained.

Candidate3 freezes 2,989 source/tool files, including this correction and the
Gate Lord summit fix. Its archive SHA-256 is
`5be67db5f98e7b721542da295d1ac715e7befc707f8eb8ca6338c2c18655d039`.
The full suite, pinned staticcheck and Python tool checks are running against
this exact isolated tree. Restoration's new refill allocation and same-session
native reentry remain outside this pass's gameplay acceptance.

Candidate3's full `go test ./...`, `staticcheck@v0.8.1 ./...`, server build,
all tracked/candidate Go formatting and `git diff --check` passed. Python
reported 570 tests, 14 skipped. The built server SHA-256 is
`f305a916b8bc88b168d7af9761781cc39a8322fb00160a79d03dbf1b6891c1e8`.
All 2,989 frozen source files still matched the working tree at verification.


### Native acceptance and remaining limits

The finite changed-boundary trials ended as follows:

| Activity | New gameplay evidence | Limit |
| --- | --- | --- |
| Dread Patrol | Real first beacon changed two squads from empty to one owned moving actor each | No later scouts or full mission replay |
| Fallen S.A.B.E.R. | Actual arc-charge pickup changed two squads from empty to four owned moving actors each; held pickup did not refill | No deposit, self-explosion, reconnect or full strike replay |
| Scourge of Winter | Authored lower-lair trigger produced two owned moving actors and retained mandatory Guards | No new support kills or full clear |
| Eye of a Gate Lord | Qualified teleport-assisted Top entry produced one owned moving actor; the mandatory summit callback then advanced to summon phase | Direct earned Steps continuation; Mid remained unearned, pillar occupancy/summon unverified |
| Will of Crota | Fresh earned pursuit admission and absence of all six fixed actors before prerequisites | Bounded navigation did not reach first hill; positive allocation remains unverified |

Gate Lord's actual Top callback preceded the mandatory summit callback by 8 ms,
providing native evidence for the optional-projector regression fix. The
qualified hop does not prove independent ordinary Mid/Top crossings, their
ordering, or Campus-to-Steps traversal. Its earlier bounded passage attempts
remain navigation evidence, not gameplay failures. Will likewise retains an
explicit positive-spawn validation gap; no prerequisite was injected to claim
success. Both trials use isolated earned continuations and record their limits.

The other seven changed activities—Last Array, Restoration, Shrine of Oryx,
Enemy of My Enemy, Shadow Thief, Sunless Cell and Winter's Run—have source,
behavioral and static-review coverage for these changes without new native
population trials. The complete source inventory still contains unresolved
activation schedules and private-group admission questions; this pass does not
claim that every authored enemy is now spawned or that retail quantities and
schedulers have been fully recovered. Difficulty and quest alternatives remain
separately classified rather than enabled in ordinary missions.

All owned trials are stopped and temporary assists restored. The final native
receipts and validation limits are indexed in `integration-validation.json`.
The two post-freeze Gate Lord route JSONs pass the standard route validator;
only route documentation changed after the exact production/test source freeze.
No commit or push was performed.
