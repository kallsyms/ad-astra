# 2026-12-01 Rise of Iron campaign reconstruction

Private `ps4` checkout; no push. Installed source is CUSA00219 patch 01.33,
Orbis build 56578. Extraction and Go checks run in the isolated epyc2 workspace
`~/d1-ps4-lab/roi-campaign`. This log records offline implementation and source
qualification. No campaign chapter has native gameplay acceptance yet.

## Source boundary

All five campaign scenario closures were exported with the shared
`tools/ps4/scene_catalog.py` exporter, preserving native registry names, complete
scene rosters, private/public placement groups, and native schema identifiers.
There are no unresolved tag dependencies. Normalized runtime artifacts live in
`v2/internal/bap/content/orbis56578_roi_*_sensor_catalog.json.gz`; their companion
`*_mission_candidates.json.gz` files retain the actual squad member categories
and candidate alternatives. The compact durable source receipt is
[roi-campaign-source-contract.json.gz](roi-campaign-source-contract.json.gz).
The full extracted binary tags remain ignored and remote.

| Chapter | Symbol | Normal Director index | Public hash | Checksums private/public | Scene states |
| --- | --- | ---: | ---: | --- | ---: |
| King of the Mountain | mission_pug | 387 | 103493304 | a4029fc2 / f656dbb7 | 4 |
| The Walls Come Down | mission_beagle | 389 | 3220294246 | 05a2621f / 6f6109d6 | 26 |
| The Plaguelands | mission_hound | 391 | 2446491566 | 03ab28c1 / 6f6109d6 | 25 |
| Download Complete | mission_pitbull | 393 | 1783107168 | 45bae8bc / 325c4bed | 29 |
| The Iron Tomb | mission_mutt | 395 | 157980450 | 864cad38 / 6f6109d6 | 25 |

These normal definitions have activity type 1686739444, tier 1 and native
activity level 42. Guardian entry level 40 is a separate condition. Adjacent
indices 388/390/392/394/396 are tier 2 Heroic variants; indices 601–605 have
placeholder PGCR treatment. Neither set is silently treated as the normal
policy. King index 386/public18715720 instead has cinematic type1299744814,
no scenario symbol at descriptor+0x58 and a different completion identity. The
ordinary King registration uses 387. This does not resolve first-launch 386
eligibility or ordinary initial/daily Director availability.

`roi_campaign_sources.py` follows squad component 808007bc to definition
808012d9, member array 808014d6 and alternatives 80801348. It also extracts
80800560 objective selector/policy rows. A candidate alternative is never a
requested population count: current normal-mode reconstruction requests one
member per authored category, and handles mandatory fixed actors independently.
The source establishes exact squads and route selectors; retail scheduling and
population quantities are reconstruction policy, requiring native tuning.

## Retail intent and insertion inference

Objective order was compared against the five Destinypedia mission transcripts,
2016 walkthroughs and independent guides. Relevant references:

- [King of the Mountain](https://www.destinypedia.com/King_of_the_Mountain)
- [The Walls Come Down](https://www.destinypedia.com/The_Walls_Come_Down)
- [The Plaguelands](https://www.destinypedia.com/The_Plaguelands)
- [Download Complete](https://www.destinypedia.com/Download_Complete)
- [The Iron Tomb](https://www.destinypedia.com/The_Iron_Tomb)
- [2016 story walkthrough](https://www.neoseeker.com/destiny/faqs/2970770-story.html)
- [2016 SIVA route including Lords' Watch landing](https://jumbleofgamesandguides.home.blog/2016/09/30/dormant-siva-cluster-locations-destiny-rise-of-iron/)
- [Iron Axe operation and refills](https://gameranx.com/features/id/76416/article/destiny-rise-of-iron-everything-you-need-to-know-about-the-iron-axe/)

The source-qualified startup candidates are King slice9 (unique landing F6,
then adjacent playable slice8), Walls slice88 (outside-wall opening), Plaguelands
slice112 (Rocketyard, dead Vandal scan), Download slice136 (top of Cortex), and
Tomb slice8 (Lords' Watch landing). These are explicitly inferred joins, not a
captured initial-insertion packet. Default spawn settlement and the first
objective still need observation. In Tomb, an early candidate slice40 was
rejected: map5 is Doomed Sea, reached after the reactor; map17/Giant's Husk is
the first objective, not the documented landing region. The published patrol
bubble-name receipt independently maps Lords' Watch to map1/slice8.

## Implemented chapter boundaries

King allocates the opening defense, power/start Ghost links, gondola motion,
escape/ascend triggers, mountaintop defense, temple gate, four fixed worshippers
and fixed final Sepiks. The six stealth Vandals share one combatant/member
identity and therefore use the existing finite cohort proof. Their quotas are
not substituted for fixed deaths. Completion waits for the distinct native
ending F6 on slice10 to retire.

Walls spans outside wall, Breach, Divide and Rocketyard, with the source ketch
opening, Ghost scan, Hive clear, sensor grid and final Fallen quotas. The ketch
and laser barrier projections use earned stages even when the next objective
belongs to another map. This avoids dropping an opening command immediately
after a cross-map stage transition.

Download begins on map17 and joins the laboratory terminals to map0 archive
combat. The physical door and upper/lower elevator placements are allocated
alongside their source motion channels. Terminal filters use installed object
tokens and a current interaction revision. Three separately earned waves guard
the archive end state.

Plaguelands includes the dead Vandal scan, Foundry, Bunker Triglav, two shield
generators, Splicer Battery's three gun nodes and fixed Perfected Walker. The
node templates have empty object tokens, so they cannot support named C12 kill
credit. Their source-bound F4 getter instead requests the bound entity: a
current-generation live observation must precede an explicit native damage-dead
report. Missing/unloaded false, cold dead, stale generations and borrowed
pre-reconnect living observations do not earn node credit. Gun motion and the
bunker shield are earned independently. The separate Fall movie is owned by
the catalog worker's common cinematic bridge.

Iron Tomb is being wired against the complete source roster. Its contract
requires each reactor cell's held-player restricted deposit, vault access,
current Ghost deployments, an actual owned axe attachment, Felwinter before the
other two Remnants, final self-destruct, escape occupancy, then the ending F6
retirement. The reactor producer is delegated to the catalog worker. No timed
escape duration has been invented; source explosion scheduling is still an
unresolved native detail.

## Checkpoints and guards

The first constructor phase for each map remains that map's first authored
stage, not its last. A later-map retry constructs that map and its phase hash;
the retained script restores the exact current objective/phase afterward.
`DirectorScenes` remains empty because saved Director ordinals and named
stage-specific spawn groups are not reconstructed. This is a declared limit,
not a claim of persistent Director checkpoint parity.

The new mission-local player-monitor ingress requires the selected primary
owner, settled current scene and player, successfully published null-filter
challenge, exact native echoed revision, applied record sequence and positive
occupancy. Generic monitor count alone does not earn escape. Axe pickup likewise
requires a living, current-generation native object attached to the selected
character/player sensor.

## Verification and remaining native work

Focused epyc2 game/BAP tests passed for complete source closures, all King/Walls/
Download/Plaguelands binding resolution, every cold scene constructor and every
stage projection; stale scan/quota/death controls, current fixed boss death,
ending retirement and later-map checkpoint construction passed. Later Tomb,
monitor and carry additions are still under verification; subsequent addenda
will record the final check result.

Native gaps remain startup/spawn, actual enemy allocation/visibility/damage,
gondola travel and physical gate endpoints, Ghost interaction UX, reactor
pickup/deposit, axe damage/refill, environmental escape behavior, delivered
ending/results, once-only inventory rewards, real NPC hand-ins and successors.
The access worker owns quest/NPC/reward persistence. The catalog worker owns
Orbis completion/results and cinematic successors. No source fixture, sent
command or script-completed snapshot is claimed as a gameplay pass.

Static preflight caught three useful failures before a trial: an int index
mismatch, SIVA nodes with empty named-kill tokens, and later-map checkpoint
metadata borrowing the opening map. Future preflight should keep cold
constructors, actual source token checks and multi-map retry coverage mandatory.

### Addendum: source-qualified monitor and axe checks

The epyc2 focused command `go test ./v2/internal/game ./v2/internal/bap -run
"TestROICampaign|TestROIKing" -count=1` passed after adding the monitor adapter.
It includes thirteen independent applied/current occupancy controls and a game
contract that rejects an unowned/nonliving axe, a future movie retirement,
generic monitor reports, missing trusted source qualification and old escape
revisions. Escape remains unpaid until the ending fade retires. The installed
source receipt now records the corrected Tomb insertion candidate slice8.

Peace export is complete with no missing tags. Native root8180a005 references
scenario8180a01a at+0x40 and flight8181c002 at+0x44. The only movie is map0/state1,
slice1, entry8180a01c, registrybadb6047:F6:0,
`cine_250_pce_phase.cine_250_pce._cinematic`, phase57f87be7 (also explicitly in
the native phase array). Checksums62e70883/f656dbb7; two map bubbles. The complete
normalized catalog is checked into the owned content path and handed to the
catalog worker. Common-only map0/state0 and public map1/state0 were checked as
negative candidates. Node382/public2839046506 is the separate sword ceremony;
Tomb's own global black-screen F6 is not that ceremony.

### Addendum: five chapters and production terminals

All five normal chapters are now returned by `roiCampaignActivityDefinitions()`
with Orbis-only build/scenario metadata. The complete source binding, every cold
scene constructor and every authored stage projection cohort passed on epyc2.
The first Tomb pass rejected two logical aliases for the same replicator F63;
both deployments now share one source binding and retain independent stage and
current-revision gates. Optional transit encounters are projected only in the
actual Doomed Sea, Forge or Warrens map; King's source gondola-attack skiff is
allocated as an optional actor, not a mandatory kill quota.

`TestROICampaignWallsTerminalCommitsOwnedQuestOnce` now sends native Orbis player
feedback and a real encoded final source F1 quota through the outer serving
handler, adapter and durable outbox. Stale-generation and unexhausted quota
reports award nothing. The current final quota commits the normal Walls activity
award, claims the owned native Walls quest once and retains its actual Saladin
hand-in successor (public2555403513). It delivers native Results and ordinary
return; duplicate terminals leave both activity and quest receipts unchanged.
Earlier objectives, computed level40 XP, completed prior King quest and its
explicit claim are disclosed offline fixture prerequisites. No platform offers
or production eligibility logic changed. The first fixture attempt correctly
failed to advance the quest because generic objective mutation alone does not
claim a mission-gated step; a cached roster level also cannot replace computed
progression eligibility.

`TestROICampaignTombSameSliceEndingRequiresFreshPlaybackAndRetirement` supplies an
explicit earned-escape cutoff, then restores it through ordinary player
admission. The actual script outbox requests the global native ending F6 on the
same slice152. Predecessor Started, premature retirement, Ready-only, foreign
owner and stale serials cannot grant completion. Fresh Current/Ready/Started and
published playback followed by current owned retirement commit the normal Tomb
award once. Duplicate retirement preserves the receipt. This tests the serving
boundary, not the earlier escape route or a native gameplay session.

That test review caught another preflight error: player monitor content ordinal
must be derived from the selected map (`index >> 3`, Tomb19), not copied from a
single-map lift's ordinal1. The positive source fixture and negative wrong-map
control were corrected with the production guard. The focused game/BAP cohort
passed at 0.280s/0.933s after these serving additions; the final snapshot run also
includes later optional transit projections and the shared scenario-symbol fix.

The independent controller worker's current Director viability evidence is
[the King requirement tooltip](roi-assists-king-blocked.png), with
[fixture/crop provenance](roi-assists-king-blocked.json) and
[trial record](roi-assists.md). A level40 returning-history sandbox fixture
(not earned gameplay) still displays Requires Rise of Iron and opens the retail
purchase UI. Offers and quests were unchanged, no launch occurred and no
entitlement bypass was introduced. Campaign native acceptance therefore remains
unestablished. Neither this screen nor the ordinary 387 definition proves the
first-launch 386 route or daily-source eligibility.

### Addendum: outer entry and earned successor publication

The native descriptor receipt
[roi-campaign-entry-inputs.json](roi-campaign-entry-inputs.json) pins source tag
80a63a73, SHA256, record offsets and each descriptor's+a4 value. All five normal
chapters use1686739444, Temple398 uses1589650888, and Fall384/Peace382
use1299744814. These match the existing story/social/cinematic entry defaults.
The real omission was `admittedEntrySelection`'s legacy whitelist. The catalog
worker added an exact registered Orbis source/build validation gate, keeping
PS3 and unknown-alias negatives intact.

The campaign entry cohort now checks both production prepare/publisher methods
and the actual outer selected-account writer for all five chapters and Temple.
Fall/Peace actual writers are covered by the catalog worker. The fixture sends
the ordinary C15 player/service binding (kind3 and its owned service token);
entry eligibility waits for that membership write. Written native incidents
retain the installed scenario symbol, public activity, descriptor-backed category
and owned character. Premature entry, duplicates, PS3 borrowing and unknown
aliases are rejected. A first actual-writer fixture omitted C15 and correctly
produced no entry; the production publisher did not need an eligibility bypass.

Plaguelands' Perfected Walker now has a production outer-input terminal fixture,
with an explicit offline prior-route/node cutoff. Its exact source actor and
ordinary C12 terminal, current-life getter and whole native completion write
must earn the `SelectedActivity.Activated` edge. Tomb's same-slice F6 fixture
also explicitly checks that edge remains false before current movie retirement
and becomes true only after the completion write. A retired zero is the unbound
actor default; a nonretired zero is independently a bound native damage getter
and legitimately supports a one-shot kill with the owned terminal report. The
negative fixture was corrected to represent that native distinction; production
actor semantics were preserved.

The edge asks the client to resolve an authored successor. Expected Plague→Fall
and Tomb→Peace order is supported by independent retail transcripts and the
unique source-qualified movie scenes. The understood 72-byte activity roots
8179e006 and8179e005 each declare exactly two typed80800014 references: their
own scenario and common flight8179e00a. Their declared arrays do not name a film.
The fixed native Director descriptors (size0xa8) have no literal Fall/Peace
public/root/scenario identity, but several relative fields remain undecoded;
this bounded check does not establish global absence. Public activity JSON has
no successor field. Exact client consumption/selection after Activated remains
a native-observation or consumer-RE boundary. No forced server launch or guessed
successor pointer was introduced.

Final focused snapshot result: `go test ./v2/internal/game ./v2/internal/bap -run
"TestROICampaign|TestROIKing|TestROITombReactor|TestROIFilms" -count=1` passed on
epyc2: game0.272s, BAP2.157s. This includes five complete source closures,
constructors/stages/transit/retry, outer native chapter/Temple entry writers,
Walls owned quest and Results/return, Plague's actual Walker terminal and earned
Activated edge, Tomb's same-slice native ending and earned Activated edge, and
the coordinated reactor/film/vendor source controls present in that snapshot.

### 2026-12-01 native opening and authored landing group

The ordinary verified offer refresh cleared the ownership gate; its independent
record is [roi-campaign-offer-refresh.md](roi-campaign-offer-refresh.md). The
controller/access workers then observed actual King opening9 → completed load
→ owned movie retirement → playable8 → Playing/idle, including real controller
movement. See [first admission](roi-king-first-admission.json). This qualifies
the existing cinematic/playable/common handshake but does not qualify the old
empty spawn hash: the body appeared at the upper Temple near
`(-98.7358,-79.2260,0.4464)` while the first objective was Capture Vostok
Observatory.

The installed destination root `81822018` names map1 `818220fe`. Following its
typed placement/container references reaches placement `81822107`, spawn
resource `8182213d`, and seven authored spawn groups. The old observed location
matches the `default` group `2ea8fb98`. In contrast, source group `9f973f52`
has three points at the lower landing. Its nearest point is1.873 units from the
opening F6's independently placed entity (`8180b252`, entry48, template
`8180b253`, position approximately `(-154.109,665.065,-126.535)`). Every other
group is at least167.071 units away. The full small receipt, original source
hashes and all negative candidates are
[roi-king-spawn-contract.json](roi-king-spawn-contract.json).

This is an explicitly inferred spatial association between authored resources,
corroborated by the opening landing and retail lower-observatory route. It does
not recover the spawn group's original string name or a retail insertion packet.
King now selects this existing native group in both initial entry and the earned
post-movie playable reference, retaining scene9→8. No coordinates are written.
The other four chapter defaults are unchanged. The actual outer native writer
test exercises load/Ready/Started/owned F6 retirement and confirms a written
playable8/global hash `9f973f52`. Focused King/source/entry tests passed1.395s.
Corrected landing collision, HUD and subsequent combat still require the native
controller owner's next run.

### 2026-12-01 corrected native landing and downstream preflight

The controller owner confirmed the combined equipment/landing build
`bdc4fda5214e12782c2f03eea479504ed0754106ad799fb8b3fd0e1e1467a926`
lands at approximately `(-154.0343,663.1931,-126.5517)`, matching the first
authored `9f973f52` point. A visible weapon/HUD and ordinary trigger input
consuming ammunition were also observed. This closes the corrected native
landing/control boundary; no enemy kill or later objective is implied.

Read-only current trial DB inspection found the normal King acquisition
receipt for parent408185636, policy `orbis-56578-rise-of-iron-admission`.
The character has no `orbis_native_values` baseline. Owned item progression
still works, while scalar159/runtime1473 remains omitted; no1024-entry vector
is invented or copied from PS3. Whether native next-node/vendor conditions
derive the stage from owned items or require that fixed cache remains a
consumer/native-validation boundary. Catalog has no qualified default vector.

The exact downstream sequence remains King → Walls item581887669; Walls →
Saladin step2555403513 (vendor122/event4/action0/sale-1); three distinct Temple
torch interactions → Tyra step3345400587 (121/9/0/-1); then Shiro step3021092578
(120/11/0/-1), which produces the Plaguelands step. This agrees with the
[quest transcript](https://www.destinypedia.com/Rise_of_Iron_(Quest)).
An added production serving test starts with the owned initial King step and
an explicit offline pre-ending route cutoff, requests source ending F6:91 on
slice10, rejects an unplayed retirement, then consumes actual Current/load/
Ready/Started/retirement. Its one committed King claim retains the Walls item
and earns Activated; duplicate retirement leaves the immutable claim unchanged.
The absent native scalar baseline remains absent.

Temple initialization previously constructed only its three torches; generic
social defaults support Reef only. The new bounded initializer allocates the
three source campaign NPC fixed actors (F2:23/25/27) and Postmaster F2:43 with
generation1/enabled, matching the independently qualified ordinary Reef F2
constructor. Original80800904 descriptors bind these actors to their adjacent
F1 squads; exact source offsets/hashes are preserved in
[roi-iron-temple-npc-source.json](roi-iron-temple-npc-source.json). There is no
dynamic squad demand, guessed AI/performance command or dialog credit.
Native scene serialization, retained-generation refresh, foreign-role/map
negatives, vendor tuple controls and campaign tests pass. Real NPC rendering,
held use and idle performances remain native validation boundaries.

The complete focused campaign/Temple/vendor cohort passed BAP2.193s, DB0.758s,
investment0.105s. The final added ending/Temple checks passed BAP0.828s and
pinned Staticcheckv0.8.1 passed BAP. No controller or game-memory mutation was
performed by this worker.

### 2026-12-01 separately authorized gondola reachability fixture

The normal landing/control trial was preserved. After the controller could not
establish the lower trail within its bounded exploration, the coordinator
explicitly authorized a separate source-group reachability fixture. The native
map's `c42d3345` group has three points near `(-21,564,-99)` and matches the FNV1
preimage `gondola`; it also occurs in the mission AI source. These are authored
spawn choices, not safe memory-hop coordinates.

A private copy of the catalog worker's combined equipment/landing source changes
only `roiKingLandingSpawn` from `9f973f52` to `c42d3345`. This retains the source
opening9 → playable8 handshake and all original objective/kill requirements.
The shared production source remains `9f973f52`. No mission, quest, inventory,
offer or client cache state was edited. The exact overlay is
[roi-gondola-reachability-fixture.patch](roi-gondola-reachability-fixture.patch),
and [its manifest](roi-gondola-reachability-fixture.json) records base/fixture
source hashes, source-file hashes, compiler and binary provenance. Unregistered
Vosik source changes had been synced into the catalog snapshot after the
earlier `bdc4...` build; the complete snapshot hashes identify that difference.

Dedicated private binary:
`~/d1-ps4-lab/roi-campaign/king-gondola-fixture/d1-v2-server-gondola-reachability`,
SHA256 `9c0240401aaad9edd24bada342702190bf353a23c3246dafb1918a6e606fbd44`.
The actual native outer opening/retirement/playable publication test passed
0.626s with this selected group. No new runtime flag is needed. The controller
owner receives it for a separate copied DB/profile. This fixture deliberately
bypasses the landing-to-gondola walk; it cannot establish that route or full
normal chapter acceptance. Native combat, interactions and earned progression
still require their ordinary actual inputs.

The access worker later qualified the retained Arekkz first-minute excerpt as
[Young Wolf's Howl guide footage](https://www.youtube.com/watch?v=1eYMs0auRV8),
0:00–1:00, with snowy B-roll. Its contact sheet was shared only as visual terrain
aid. It is not an independently labeled uninterrupted King route and supplies
no normal-route acceptance evidence.
Owned Go files are gofmt-clean; owned diff whitespace review and exporter Python
syntax check passed. Full repository/CI validation is coordinated separately;
no push occurred. No emulator or console process was controlled by this worker.

### 2026-12-01 King station approach and power-box separation

The reachability-only gondola run settled at the installed `c42d3345` point and
ordinary controller movement reached the platform. At approximately
`(-24.08,555.40,-98.83)`, the driver was near the installed introductory power
navigation point `(-23.43,556.54,-97.17)` but saw no Scan prompt. Ordinary use did
not advance anything. The server remained at `capture-observatory`; its prior
policy required consumption of all six introductory F1 quotas before enabling
the F63 power box. No source proof of that all-six condition had been recovered.

The installed source now has a compact independent receipt:
[roi-king-gondola-approach-contract.json](roi-king-gondola-approach-contract.json).
`8180a0d9` descriptor552, component `808007e8`, is registry `898e3eb8` F29:92
`phase_intro_to_gondola.pt_gondola`. The typed `808004b1` array at descriptor+104
contains exactly `898e3eb8:F58:228`, named `phase_intro_to_gondola.tv_gondola` in
registry object `8180a038`. The distinct F63:8 power-box controller comes from
`8180a0d8` descriptor648. The active player objective itself is named
`obj_goto_gondola`. Native module `8180af3c` independently joins the three
station/power navigation names to their authored F44 points; these coordinates
are guidance, not safe landing floors or reportable sensor resources.

The retail transcript describes reaching the guarded station followed by Ghost
powering the gondola. It does not establish depletion of all four study-Dreg
squads, introductory Shanks and gondola defense as a universal prerequisite.
The coordinator authorized replacing that unsupported gate with the installed
approach trigger while retaining a separate actual power interaction. This is
reconstructed progression policy supported by the installed identities and
retail sequence; the original server event graph remains unavailable. The six
nearby combat populations remain allocated with their existing generations.
The trigger is the first stage witness, so the objective waypoint targets the
station approach rather than an optional nearby Shank.

Source AI analysis also recovered selector hashes `intro_shanks`, `vandals`,
`attack`, `melee` and `ranged` on F3:1 `obj_gondola`. The existing generic
selector1 routes all six groups to the `intro_shanks` policy. This does not prove
the original per-squad selector assignment. No guessed assignment was introduced
with the independent station-gate correction. Private geometry/trace extracts
retain this open routing boundary. F1 generation echoes, consumed counters and
changing small cached fields alone were not counted as actual actors or kills.

Later ordinary exploration descended the station ramp and rendered a Level42
Shank and Dregs. Their projectiles dealt real player damage. The first outgoing
shot attempt ended in a RADV GPUVM fault, so no outgoing hit or kill was accepted.
The controller owner preserved the screenshot and crash evidence in the private
`roi-king-gondola` run. This confirms actual population existence while leaving
combat completion and the ordinary landing-to-station route open.

Focused tests passed (BAP0.680s). They independently join F29:92/F58:228 and
F63:8, show that the former six quota reports cannot replace approach, and run
the native incident through the real Orbis adapter and successful publication.
Only the owned enabled current trigger advances to `restart-gondola`; unowned,
unrelated and duplicate incidents do not earn the power scan, ride, award or
successor activation. All six squad generations remain unchanged. The focused
lock-order build also passed (BAP1.280s). Native controller approach/re-entry and
the actual subsequent power scan still require the corrected build trial.

The corrected combined source snapshot is recorded in
[roi-king-station-build.json](roi-king-station-build.json), including the full
source-scope hashes and binary SHAs. The normal binary is
`~/d1-ps4-lab/roi-campaign/king-station-gate/d1-v2-server-king-station-normal`,
SHA256 `6847530411240914158888fe0c25c988cd293eeabc4ddbe4e44278b33f6ecb49`.
Its distinct gondola reachability binary ends in `d1-v2-server-king-station-gondola`,
SHA256 `58e075df5c087551e4f86bb8843dc62430e0b60d6cec64e60b59e030c34d52a9`.
The [one-line fixture overlay](roi-king-station-gondola-fixture.patch) changes
only the source spawn group. Both retain opening9 → playable8 and the new
independent approach/scan gates. No new runtime option is needed. The snapshot
also includes the catalog worker's ten individually qualified equipment visual
joins and the four source Temple NPC constructors, with their existing limits.

Combined normal King/Temple tests passed0.932s, the exact installed owned
weapon/Temple cohort passed0.750s, and fixture outer-entry/approach tests
passed0.834s. The broader campaign/King/Temple/Tomb BAP cohort then passed2.329s
against the same normal snapshot. Pinned staticcheck0.8.1 passed for the owned
BAP snapshot. Binaries were handed directly to the coordinator/controller owner;
this worker neither started them nor controlled the emulator.

### 2026-12-01 downstream authored spawn preflight

The next bounded extraction follows destination root `817da002`'s typed map
array to map1 `817da18a`, map11 `817e0656` and map14 `817e1bee`, then their
actual player-spawn placement arguments. The compact metadata and all authored
group points are retained in
[roi-campaign-downstream-spawns.json](roi-campaign-downstream-spawns.json).
The package closure stayed in the private campaign directory.

Walls' map11 directly declares three points under group `e2277a66`, the exact
FNV1 hash of its installed `mission_beagle` scenario symbol and mission registry.
The first point is approximately `(232.13,-917.49,5.91)`. The empty `811c9dc5`
group has two points: one in this same vicinity and another approximately
`(383.05,-961.77,11.84)`. Walls now explicitly selects the mission-named group
for both initial global reference and playable startup. This is source-backed
selection policy; no retail packet or native physical settlement is claimed.
It will enter a future combined build, not the already frozen station-gate
binaries. The independent source/group test and actual outer Orbis entry writer
cohort passed BAP0.988s.

Plaguelands' map14 contains five `default` group points near `(410,-402,6.59)`.
Tomb's map1 contains nine near `(428,-122,16.94)`, consistent with the previously
retained Lords' Watch source. This preflight does not establish native selection
or supported collision floors. Their current empty/default policy remains
unchanged; no speculative group was substituted. Download Complete/Mars remains
outside this bounded spawn extraction.

### 2026-12-01 native station, cabin and escape inputs

On corrected reachability binary `58e075...`, ordinary controller approach
produced actual F29:92 feedback and earned `capture-observatory`. Ordinary power
use deployed Ghost, then actual F63:8 progress reached sequence43 and earned
`restart-gondola`. The separate in-car F63:24 start interaction earned the ride;
the same owned body traveled to the upper endpoint. This qualifies the current
`d_gondola` target1 polarity and passenger motion in that fixture.

No skiff attack or damaged-window presentation was observed. An opposite-side
open door allowed normal forward/double jump and air steering to enter the
escape trigger, earning `ascend-mountain`. The reported `(44,305,-89)` sample
was subsequently disproven as a stable floor: further movement caused a normal
Misadventure. The source navigation points are only route guidance. Ordinary
revive returned to the fixture's gondola group, with the Ascend objective
retained and automatic car travel repeating. There were zero kills; the trial
used a disclosed isolated64MiB emulator copy arena and bounded vitalityscale100.
This worker supplied no emulator controls, coordinate writes or mission inputs.

The native observation exposed missing same-map respawn overrides. Exact FNV1
names identify installed `pug`, `pug_mountaintop` and `pug_end` groups adjacent
to the escape, ascent and Temple-door source navigation points. Their source
metadata and earned-stage associations are retained in
[roi-king-respawn-groups.json](roi-king-respawn-groups.json). Current-stage
lifetime publication now selects those groups only after the actual preceding
route earns. The named-group/stage association is reconstructed checkpoint
policy; native revive settlement still needs the next corrected trial. Initial
landing and Director checkpoint ordinal policies remain separate.

### 2026-12-01 native scalar consumer and fresh default

[roi-campaign-scalar-consumer.json](roi-campaign-scalar-consumer.json) closes the
main quest stage's native consumer. Selected-profile field12 decodes at `5dc0`;
source slot159 in installed `80a5ffce` maps public parent408185636 to scalar1473.
The category7 context copy reaches `28c095` through vtable+2c8/`25fc30`, using
clientroot+548. Requirement opcode10 ultimately reads that mapped integer through
`28d160`. Retaining the quest item does not directly replace this profile source.

The fresh default is independently qualified in
[roi-native-scalar-defaults.json](roi-native-scalar-defaults.json), reproducible
with `tools/ps4/roi_campaign_scalar_defaults.py`. Fresh selected-resource allocation
`56cc40` calls `2ca4a0`/`2c8840`. That constructor clears the decoded29560-byte
profile. Its complete1060-byte default program at `1528d08` has247 expanded copy
writes; none overlaps field12's `[5dc0,6dc0)` span. The generic copy/nested/root
initializer IDs are joined to their native GUID registrations, and the scalar
array has no separate nontrivial initializer. Fresh native scalar values are
therefore zero. Optional field12 contains a complete fixed1024 signed32 array;
there is no recovered sparse-element publication.

The coordinator authorized source defaults for native server-created characters
and an explicitly attested current local Store fixture. Ordinary native creation
now persists its own complete native vector and build-routes the initial profile
publication. Default/API/PS3 creation keeps its existing policy. The explicit
offline Store adoption path preserves every existing native vector, rejects
imported profiles, requires retained local provenance and derives implemented
quest stages only from owned active steps or final committed claims. It does
not run on login or subscription, and does not grant any quest, offer, reward
or activity completion.

The current Hunter's provenance was independently confirmed by access/assists:
actual native class/race/gender creation persisted and restarted atlevel1 through
C01f5/Store.CreateCharacter. Later Store XP/talent40, local routing flags,
`native_history` from the tower-solo-gold sandbox and ordinary Store equipment
remain disclosed fixture changes. That history is not earned progress. The
current live profile has not been changed by this worker; adoption is reserved
for an offline copied earned-step NPC trial. Initial focused DB/native baseline
and legacy-creation checks passed DB1.085s/BAP0.589s; expanded publication and
respawn checks are being run before a combined handoff.

### 2026-12-01 qualified native defaults and selection fixtures

The frozen combined build and its two offline helpers are recorded in
[roi-king-profile-build.json](roi-king-profile-build.json). Rebuilding all four
artifacts from their preserved private source produced identical binary hashes.
Normal server `294821708d1a...` retains landing group `9f973f52`; controller
fixture `2b4a04e550cc...` changes only the initial/post-F6 group to `c42d3345`.
Both contain the earned ridge/mountaintop/Temple groups, native creation
defaults, Walls' mission-named insertion, Temple NPC constructors, installed
equipment visuals and catalog's corrected native inventory reference/reserve
projection. The retained fixture patch documents the one constant difference.
There are no additional server flags.

Assists adopted the qualified baseline only in the stopped `roi-king-ridge`
copy of the proven native-UI Hunter. Its all-table audit found changes only to
the selected character's profile/timestamp: the new native array has1024 values
and slot159=100 from the owned King step, while legacy slot159=0 and every item,
activity and other table remain unchanged. This is an explicit local adoption,
not automatic treatment of an unknown/imported profile. Normal fresh native
creation and its actual generated initial-resource writer are separately
covered offline; a new native UI creation run on this revision is not claimed.

The shared `d1-roi-campaign-fixture` helper requires an explicit local Store
attestation, stopped copy, exact account/character and retained evidence. It
supplies the13 ordered source quest claims using Store objective mutations and
the exact vendor APIs. Vendor steps do not receive prefilled objectives.
Its receipt marks all supplied steps, terminal source159=−1 and the declared
SIVA Cache Key. It creates no mission instance, activity award, native brazier
or film event, or Young Wolf's Howl. Replaying it supplies no additional key.
It preserves unrelated owned Wretched progress and existing scalar values.
The coordinator authorized this disclosed prerequisite fixture for the isolated
strike and raid trials. Both owners applied the pinned `aff06cf287ea...` helper
to their stopped copies and retained independent table audits; their ordinary
Director trials then exposed the previously hidden activity groups. This is
fixture selection evidence, not earned campaign gameplay.

Frozen combined checks passed BAP2.882s/DB1.035s/investment0.109s and the native
fixture cohort BAP0.750s. The actual ordered Store fixture test passed0.449s.
Later source hardening rejects null profile objects and requires active quest
references, matching canonical kind and same account owner during adoption.
Focused current checks passed BAP0.926s/DB0.542s and the full fixture-command
test0.430s. Pinned staticcheck0.8.1 passed BAP, DB, investment and both helpers.
These are focused checks, not a full repository validation claim.

### 2026-12-01 earned ridge revive and wipe publication

On `2b4a...`, assists replayed the short station prefix with ordinary controls.
The new profile baseline did not regress the distinct power and car-start
interactions. Actual owned escape F29:99 appears at frame4950; delivered F16
at4951 sets phase3/hash `79ca3cce`, spawn slice8/group `367749bf`. After a normal
death and Cross revive, the replacement body settled at
`(50.1966248,309.6722717,-89.6563034)`, beside the source `pug` point
`(50.250610,309.644531,-88.360435)`. This qualifies that named group as a
usable earned ridge respawn. It is not a coordinate write or a Director
checkpoint restore. The compact source-qualified wire prefix and controller
observation are retained in
[roi-king-native-ridge-receipt.json](roi-king-native-ridge-receipt.json).
At that receipt the script retains four earned stages, `ascend-mountain`,
completedfalse, three deaths and zero kills. Skiff attack remains unobserved;
combat clear and the remaining objectives still require native validation.

The same trace confirms a separate transient in the old wipe lifecycle:
frames5052/5084 publish the reconstructed scene's opening phase1/default group,
then5085 restores the retained phase3/`pug` objective. A bounded optional
checkpoint encounter policy now restores the current phase index/hash and
same-map named group before either Initial or Playing publication. It still
validates the original generated entry controller and retains the shared
membership/readiness/generation checks. Activities without this policy keep
their existing lifetime. Transit maps never borrow a target map's group.
The complete checkpoint test cohort passed BAP40.827s; focused lockorder checks
passed0.817s. This later wipe change is absent from the frozen native binary;
its next native publication remains an explicit boundary. Earned Director
checkpoint ordinals remain unadvertised.

### 2026-12-01 independent purchased-offer receipt for Wretched

The read-only Wretched trace independently confirms that its current selection
gate is not missing RoI/TTK field14 publication. C15 frame14 reports the public
offer keys; S7B frame15 publishes source slots219/220/249/254 with wire3, which
the qualified bias1 decoder maps to owned2; ordinary empty S16 follows at16.
Initial and later full account publications agree and match the selected DB
account. The durable, credential-free receipt is
[roi-wretched-native-offer-receipt.json](roi-wretched-native-offer-receipt.json).
No absent offer is inferred or granted. Access/strike own the separate
cooperative membership gate investigation; no live state was changed here.

### 2026-12-01 ascent geometry and bounded upper continuation

Assists' ordinary-input floor checks showed that individually observed ridge
positions do not define safe straight segments: the direct line from roughly
`(59,293)` toward `(71,285)` crosses a drop. That route was not repeated.
Installed map1 contains no intermediate player group between `pug` and
`pug_mountaintop`, and the F44 module has only the escape and ascent goal points
in that interval. The source is therefore insufficient to manufacture a safe
player corridor.

The campaign source exporter now optionally joins all fields of squad
`808012d9`, point `8080132b` and region `80801465` against native56578 and the
qualified PS3 metadata ELF. The squad point-array pointer moves40→56, giving
the native header48; complete point/region layouts and48/144-byte strides are
unchanged. The scoped result is
[roi-king-ascent-spatial.json](roi-king-ascent-spatial.json). Seven campfire
actor candidates cluster around `(25,231,-61)` through `(25,188,-57)`, confirming
intermediate encounter space. These are actor placement candidates, not player
floors or safe paths; external placement overrides remain separate. The legacy
metadata input is the CA-source ELF qualified by
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
No game image was modified for this extraction.

The coordinator authorized a separate upper combat continuation from the exact
earned stage4 snapshot. The immutable source is revision1041, SHA
`690493594873566fcb5ed95fe7a598b1bf8c33be4a3b545d3ae0a1b0963100fb`,
with exactly four earned stages, deaths4/kills0 and completedfalse. Assists'
stopped SQLite backup is `a0cea0fd74f74ab5c13c9f8d2dd79db7f56980b719ac1d8088f0a3305bd90b30`.
The fresh `roi-king-upper` DB copy was not edited offline by this worker.

A private source overlay creates the ordinary fresh selected King instance,
then imports only that exact earned mission state under matching owner, activity,
script and capability hashes. It retains fresh instance identity/receipts and
uses the existing adapter to reset observation lifetimes. Both initial and
current-stage4 spawn select the installed `pug_mountaintop` player group
`8c8553cc`. Production retains landing `9f973f52` and earned ridge `367749bf`.
The fixture deliberately bypasses the unresolved ascent travel; no trigger,
kill, quest claim, activity award or cinematic retirement is supplied. Ready
and scene admission alone retain stage4. Any next advance must have an actual
native physical trigger or combat witness.

Binary `aecc6ea5a774e9fbca61f36540c22bbdea678a44f4fabb8520bfa4d14575f6d4`
and its source-bound snapshot file were handed to assists. The file requires
one explicit read-only container mount at its guarded absolute path; it is not
embedded. The exact overlay, source hashes, required mount and tests are retained
in [roi-king-upper-fixture.json](roi-king-upper-fixture.json) and its adjacent
patch. Actual copied-owner selection and cold-constructor checks passed0.467s;
the final native-entry-input/owner-negative cohort passed with lockorder.
The generic outer-entry synthetic King account is correctly rejected by the
fixture's immutable owner guard and is not a positive admission test for this
overlay. Pinned staticcheck reports only two pre-existing capitalized error
strings in this older frozen tree's unregistered `roi_raid_siege_carry.go:66/69`;
the current shared tree had passed earlier. Native upper admission/combat is
pending and remains separate from ordinary ascent-route acceptance.

The subsequent native upper admission is positive: body `1ffacad7` settled at
`(-36.1969,119.5540,-23.5556)`, matching the first authored group point. The
new instance at revision3 still held stage4, the exact four prior earnings,
deaths4/kills0 and completedfalse before movement. Restoration/spawn therefore
did not automatically advance the objective. Assists owns the ordinary next
trigger and combat controls; no whole encounter result is claimed here.

King-to-Walls baseline preflight was also expanded. The actual source F6
retirement/adapter/drain path now runs with both unknown/absent native scalar
state and the explicitly qualified local baseline. The former remains absent;
the latter advances source159 to200 and serializes the complete preserved1024
native values into current profile field12. Both retain the owned Walls
successor once, reject unplayed retirement and tolerate duplicate retirement.
This focused serving/serializer cohort passed BAP0.794s. It is an offline
handoff preflight, not evidence of an earned native mission clear or NPC visit.

### 2026-12-01 upper continuation admission negative and correction

The authored ascent target is F29:101, directly referencing F58:121. Its full
source hull is retained in
[roi-king-ascent-volume.json](roi-king-ascent-volume.json): identity transform,
Z`[-34.969,-4.141]`, and four XY vertices approximately
`(-53.591,146.103),(-66.179,121.503),(-18.587,96.666),(-0.472,115.502)`.
The authored upper insertion is inside that hull. Assists used ordinary visible
floor to leave and re-enter, retaining actual outside and inside samples, but
the objective did not advance. No trigger was supplied to conceal this negative.

The trace independently establishes the cause in the private fixture: F29:101
was published only disabled, current lifetime remained the opening phase1 and
the copied script still had observationEpoch0. Fresh selection does not call
the adapter's replacement-transport Resume. Importing the old scene with
needsRestorefalse therefore made first scene-ready look already handled.
The initial offline test manually dispatched that reset after selection and
missed the actual hook timing. The compact negative is
[roi-king-native-upper-initial-negative.json](roi-king-native-upper-initial-negative.json).
This is a fixture-only gap; production fresh activity creation still starts
from loading and has the earlier native approach/scan/ride/escape positives.

The corrected private setup explicitly dispatches the existing
`strike.observation.restarted` event before fresh admission. This resets
transport observations, preserves the exact actual stage/earnings/stats, and
requires actual fresh scene readiness to publish current phase3/hash`79ca3cce`
and enabled F29:101. It supplies no native trigger or objective progress.
The revised test uses the actual selected-instance path and no longer performs
a manual reset; selection, source guards, Ready/current projection and native
entry-input checks passed with lockorder BAP1.033s. The new binary is
`0ca17fffbd2daadd1b5054fc00494d0666ab69a4467957d078956db7d26ac038`.
Its complete private overlay and required read-only snapshot mount are retained
in [roi-king-upper-restore-fixture.json](roi-king-upper-restore-fixture.json)
and the adjacent patch. Assists prepared a fresh `roi-king-upper2` copy from
the same immutable earned source; the original negative was preserved.

### 2026-12-01 corrected current-phase publication and ascent witness

The corrected `upper2` trace now publishes phase3/hash`79ca3cce` with the authored
upper group at frame303 and enables F29:101 at304, activation clock335. An actual
owned ascent C12 follows at308; the server publishes phase4/hash`ddbb0394` at309.
The duplicate native reports at312/314 do not advance again. The script has
observationEpoch1, stage5 and exactly the one new earned ascent, preserving
deaths4/kills0. This physically triggered on loading the disclosed upper group
inside its source hull before further controller movement; it is not an
ordinary ridge-to-mountaintop traversal pass. The compact wire proof is
[roi-king-native-upper-restored-receipt.json](roi-king-native-upper-restored-receipt.json).

### 2026-12-01 bounded Defend combat policy correction

The independent [retail transcript](https://www.destinypedia.com/King_of_the_Mountain)
permits avoiding the stealth ambush before encountering the guarded landing pad.
The typed source geometry in
[roi-king-mountaintop-spatial.json](roi-king-mountaintop-spatial.json) places the
six stealth Vandals near X−33..−3/Y54..82 and four reinforce/top guard regions
near X28..45/Y31..57. The other four `mountain_mid` regions lie farther along
the route, including three at approximately `(−125.45,−64.85,−0.15)`.
Their shared phase4 covers several later Temple objectives and does not establish
a mandatory quota before opening that route.

Production source now retains all14 populations but makes the stealth cohort
and four distant mid groups optional for Defend. The four landing-pad squads
remain required current quota depletions. This removes an unsupported stealth
kill gate and a possible circular physical gate without replacing combat with
a trigger. Exact wave scheduling remains reconstruction; actual actors, kills,
quota depletion and physical gate passage are native boundaries. The full
source/policy split is retained in
[roi-king-defend-contract.json](roi-king-defend-contract.json).
Independent spatial/source closure checks passed BAP0.965s; the actual reducer
gate test passed0.368s, requiring all four landing-pad quotas and rejecting
optional/incomplete quota progress. The policy is not in frozen `upper2`; that
trial is first qualifying real enemy allocation and damage.

### 2026-12-01 first live mountaintop enemies and native wipe blocker

Assists observed multiple level42 Stealth Vandals chasing from their source
cluster onto the measured upper floor near `(-57,105..111)`, with native incoming
melee/damage effects. Ordinary R2 consumed7→6 ammunition. The outgoing hit and
any kill remain unconfirmed. The GPU stayed alive through contact on the
isolated64MiB copy profile. A subsequent death/full wipe left the client at
Restarting From Last Checkpoint with no live body for several minutes. Further
Cross attempts were stopped. A possible fall/knockback means this death does
not establish failure of a damage-resistance assist.

The checkpoint-only server log contains the exact error at21:39:38.851Z:
`unsupported checkpoint controller for slice8: <nil>`. The resume path called
`ownedGenerator`, which had already applied Initial lifecycle and restored
phase4, then passed that body through Playing lifecycle and tried to validate
it against original entryphase1 again. This failed before resume publication
and closed the activity connection. The existing native-F12 normalization was
verified present; no speculative decoder change was made.

The shared checkpoint session now generates/validates its owned raw source
body separately for Initial and Playing, applying each lifecycle once. Original
entry-controller validation and all membership, ownership, fresh-player and
write-receipt guards remain. The serving generator test now exercises those
same production helpers, instead of applying lifecycle directly only to raw
test input. The focused session/restore cohort passed BAP1.079s/game0.253s;
the complete checkpoint cohort passed BAP41.367s/game1.480s.

Five subsequent observation resets exposed a second campaign recovery edge:
the first clears `scene`, then a repeated reset overwrote `sceneToRestore` with
that empty value. The campaign script now retains an already pending restore
target across repeated resets. The new test checks four consecutive resets,
actual fresh scene readiness, retained phase/earnings and no unwitnessed
objective advancement. The preserved failure, exact stopped state and source
correction are summarized in
[roi-king-native-wipe-failure.json](roi-king-native-wipe-failure.json).
No native wipe correction pass is claimed yet.

## 2026-12-01 — owned fresh life, native hits and incident union

The exact upper2 five-stage cutoff could not finish upper3 restoration even
though the client admitted a living, controllable player. The source snapshot
retained `interrupted=true`; the ordinary authored adapter correctly refuses
scene observations during that hold. The private upper4 fixture therefore uses
only the newly admitted native player Ready/Started proof to deliver the normal
`player.respawned` cancellation once, under exact immutable source/owner/stats/
observation guards. It does not alter the production interruption guard or
supply combat/objective credit. Reviewable private differences are in
`roi-king-top-fresh-life-fixture.patch`; the prior 86e negative is preserved in
`roi-king-top-recovery-fixture.json`.

Combined upper4 binary 26700bf7 restored native slice 8 / phase 4 / hash ddbb0394 and
spawn group 8c8553cc, retaining five genuine prior stages / deaths 5 / kills 0. The
actual lifetime/retained-state receipt is
`roi-king-native-upper4-recovery-receipt.json`. Assists then observed ordinary
kinetic 1193 and Golden Gun 19326 damage/empty enemy bar, with bounded vitality
and owned super refill disclosed. The immutable source is still the upper2
cutoff; unresolved ordinary ascent travel remains bypassed explicitly.

Two actual C12 bodies independently decode as selected-owned kills, serials
3b22ed13/3b22ed16. Current server ingress rejected their entire ordered event
lists because native-only companions 2920/1864/3336/970 were missing from the
legacy hash join. `roi-king-native-upper-combat.json` preserves this negative;
it labels the diagnostic projection used only to inspect the unchanged payload.
The new reversible incident union retains all 820 native-only identities in
unused internal canonical slots after the 3083 legacy indices. These indices are
not claimed to be legacy client IDs. All 3902 installed native events now retain
event order, arguments and payload bytes; unknown indices still reject. No
companion is dropped or assigned an understood gameplay meaning. Source/count/
checksum evidence is `roi-native-incident-union.json`, with anonymized complete
terminal fixtures under `v2/internal/bap/testdata/roi-native-combat-incidents.json`.

The six fixed stealth actors have a separate unresolved binding mismatch:
828e782b was a placed entity name; the actual terminal combatant is 3152fa45,
member 74bdfeeb. Personal kill statistics and optional cohort completion remain
separate. No source alias or actor kill credit has been fabricated. Native
acceptance of new server kill statistics and a full Defend clear remain pending.

Focused production tests include actual outer `handleSelectedAccount` ingress,
selected native player readiness and current world publication: the two genuine
terminal fixtures count twice total, replay stays idempotent, a foreign subject
earns nothing, and objective progress stays unchanged (BAP 0.705s). The expanded
native/legacy combat cohort passed `-race -count=5` (12.562s), and workflow-pinned
staticcheck v0.8.1 passed for BAP. Catalog built upper5 SHA
1116bd6e55fa8e07991add117aee96204aecf19e4e9c4cb397bd3c103a134baa by
appending exactly four incident files to the preserved upper4 source. Native
acceptance requires a new ordinary attack; the earlier rejected reports are not
replayed and the private snapshot supplies no kill credit.

The fixed stealth identity mismatch was then closed through the installed
entity/AI closure. Template 8180a1ce has one AI component, ordinal 33 / tag
8180a21d / schema 80801308. Its complete native/legacy typed order matches;
field 57 is the existing AI interface reference, at legacy +400 and native
+632. It selects interface 8180a295 / schema 808013f3, whose first typed name
hash at +8 is 3152fa45. This matches both actual selected-owned terminal bodies
and member 74bdfeeb. The six King bindings now use that combatant identity;
placement name 828e782b is retained only as a separate source fact. The exporter
and checksum contract are `tools/ps4/roi_campaign_sources.py --actor-output`
and `roi-king-stealth-combatant.json`. No per-actor terminal, cohort clear or
Defend completion is supplied by this source correction.

The same preflight now resolves every campaign fixed actor through all authored
candidate tiers, including explicit initializer overrides. The preserved PS3
producer contract in `notes/fixed-actor-combat-identity.md` selects initializer
+0x10 (native +28) and falls back to the base AI interface name (native +8).
Complete old/native typed joins confirm those offsets. King worshippers use
54cfab9c; final Sepiks uses explicit override 274e79db; Plague's Walker uses
95e05fbd; Tomb lords use distinct overrides 460a312b, 21d3c0a5 and fdbcf085.
The shared Tomb base interface therefore does not make the final two lords
indistinguishable. The prior values were candidate choice names, not report
combatant identities. All fixed bindings and the declared synthetic Walker
terminal fixture have been corrected. Source contracts are
`roi-king-fixed-combatants.json`, `roi-plaguelands-fixed-combatants.json` and
`roi-tomb-fixed-combatants.json`. Native override acceptance for these unplayed
bosses remains pending; current-generation terminal fences are unchanged.

The metadata comparison uses the qualified legacy ELF recorded by
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`;
exported contracts retain exact image and resource hashes. The expanded source
exporter records component ordinals, all candidate placement arguments, complete
typed joins and resolved combatants without copying game resource bodies.

Upper5 then accepted two new genuinely owned Golden Gun terminal reports,
serials 3210eea4 and 3210eea5, frames 1048 and 1058. Both complete native
14-event compounds retain their companions. Persisted native session state now
has deaths5/kills2/primary0 at Defend; earlier upper4 reports are not replayed.
`roi-king-native-upper5-combat.json` preserves the accepted-boundary metadata.
The run starts from the original five-stage c53759/c09b72 disclosed travel
cutoff, not upper4's defeated actors. No full Defend/mission clear is claimed.

The complete campaign/ROITomb source/serving cohort passes after all fixed
identity corrections (BAP 2.043s/game 0.280s); the focused identity/native combat
cohort passes race five times (9.598s), and workflow-pinned staticcheck v0.8.1
passes BAP. No broad full-repository CI result is claimed.

Download Complete's remaining insertion preflight now follows named Mars root
80d24002 through map 17 / 80d2b2ef into the complete player-spawn closure. Scenario
and map directory agree on map hash 4a8c5926, and the root has 29 maps. The map
contains 24 authored points in seven groups; it has no empty 811c9dc5 group and no
recovered exact mission-named group. The English bank names map 17 / bubble 2abd91b6
`Overwatch `, map 0 `Dust Palace ` and map 5 `The Cortex `. The
[retail description](https://www.destinypedia.com/Download_Complete) calls the
start atop Cortex, so its exact initial-placement/name join remains unresolved.
`roi-download-spawn-preflight.json` retains all transforms, source hashes and
that boundary. No initial map/spawn group or player position was changed.

Upper5 continued to seven owned kills while the replacement sole controller
traversed real mountain shelves. The four required squad generations remain 1
and consumed quota remains [0] at the sampled prefix; field 3 count 1 is a
reference predicate and is not named a total living population. A brief 0→1
alone does not establish respawning. New owned Dreg terminals 3210eeab/eeac and
stealth terminal 3210eeae are accepted, but a direct squad controller sentinel
cannot assign those Dreg kills to a particular required quota. Current Defend
completion remains unproved. The controller handoff included exact live trial,
immutable source, body guards, assist expiry/restoration and pending binding
build; this lane retained no emulator ownership.

Upper5 then demonstrated same-session solo checkpoint recovery after the
controller's actual death near the concrete passage. The death receipt at
revision2441 records checkpointWipe=true, solo=true and teamWipe=false. The
ordinary retry at revision2461 targets slice8/epoch7. Actual F16 frames3569 and
3601 transition lifetime phase0→3 while retaining source phase4/ddbb0394 and
spawn group8c8553cc. A fresh native body5eface91 settles at the authored upper
point, and state returns to needsRestore=false/interrupted=false. Filtered
server logs since22:56Z contain no unsupported-checkpoint-controller error.
`roi-king-native-upper5-life-receipt.json` preserves the source and committed
event hashes. This validates the earlier generation/lifecycle correction for
solo retry; team Darkness wipes, full restarts and Director reentry remain
separate. The prior assist correctly refused restoration after its old body
ceased to be living and did not adopt the replacement body.

## 2026-12-01 late native continuation and Cortex opening review

Upper5's replacement controller preserved a living stopped cutoff at revision6446,
Defend stage5, source scene8/epoch9, five genuinely earned prefix stages and
16kills/8deaths. The exact source JSON is7c8c5146… and SQLite backup039f5382…;
full checksums and immutable source hashes are retained in
`roi-king-upper6-earned-identities-fixture.json`. Upper6 server413687da… clones
upper5 and changes only the living cutoff/importer, removal of the obsolete
interrupted-cutoff classifier hook, and three qualified King combatant constants.
Ordinary native Ready/Started restores phase4/ddbb0394 and group8c8553cc while
preserving the exact source stats before attacks. Focused source/native/weapon
checks, race five times and lock-order checks pass. The two staticcheck findings
belong to inherited old Siege capitalization in that frozen private base; no
upper6 finding is concealed and the shared production tree already fixes them.

After the prior native driver's agent session terminated, this campaign lane
briefly took the sole controller lease. Ordinary movement reached the fenced
platform at41.5839,57.0897,-14.2219 and the second guard's source region near
38.7334,33.1389,-10.8521. Four new selected-owned stealth terminals in the sampled
upper6 prefix increased the preserved kill total16→20; all four required squad
quotas remained uncleared. Source spawn coordinates were therefore insufficient
route guidance for the live guards. No empty-platform or reference-predicate
observation was converted into a clear.

Catalog's exact native F1 contract enabled a read-only live allocation join.
Resource resolution needs guest image base400000; the first attempt without
that base stopped at its pointer guard and did not dereference the invalid value.
The source config runtimes have allocation handleffffffff and are defaults,
not evidence of absent live populations. Enumerating the bounded56-byte native
allocation records and resolving their TagRef at+20 finds the four actual
runtime objects. Their first24-byte definition references bind source configs
8180a188/189/18e/18f to898e3eb8/F1:57/58/67/68/map1. Each has desired[1],
consumed[0] and one retained member. Member refs pass the native serial check;
self, squad association and alternate-link=-1 match. Component self/owner checks
then qualify template ordinal0, and physical entity full-handle checks qualify
finite type9 positions. The guards have moved to(-32.15,95.81,-9.57),
(-25.81,93.93,-9.29),(-29.17,86.71,-7.69),(-14.86,76.65,-7.28).
`roi-king-native-upper6-required-squads.json` preserves this normalized evidence
and links Catalog's source contract. No actor, sensor, quota or mission writes
were made. Later native member retirement remains distinct from a C12 kill.

The lane used two bounded maximum-vitality scaling journals and one owned-super
refill while driving real attacks. Both scaling helpers verified same-body
restoration to65/65/85/85 before the controller lease was released to king_play;
all keys were released and the live body remained16.0400,37.2281,-11.4490.
`roi-king-native-upper6-controller-handoff.json` records the journals and bounds.
The new driver received actual required-actor positions, observed floor routes,
exact trial/process identity and assist restoration. The late Golden burst
showed an Orb, but that observation alone does not supply another kill count.
No complete Defend, mission or NPC hand-in is claimed.

Download's earlier Overwatch-only insertion was then superseded by independent
retail footage: the2016 `sjxejw7yLPE` playthrough visibly launches Download
Complete, displays NEW MISSION/The Cortex/Enter Clovis Bray, fights Cabal in the
courtyard and later enters Overwatch/Access Laboratory. The compact three-frame
artifact is `roi-download-retail-cortex-overwatch.jpg`; the full video remains
private. Installed named Mars root80d24002 joins scenario map hash4a8c5926,
map5/The Cortex80d24b33 and map17/Overwatch80d2b2ef. The Cortex's five complete
spawn groups have one unique three-player group before the recovered first-
contact line: d84ee8ad. Named default2ea8fb98 and all other candidates are beyond
that line. `roi-download-cortex-start-contract.json` preserves the source hashes,
all candidate transforms, facing projection and explicit inference boundary.

The implementation now starts at slice40/groupd84ee8ad and publishes eight
installed courtyard Cabal groups with source F3:2 selector4/policy-row2 while
travelling toward stage0's real Overwatch arrival trigger. No courtyard kill
gate is invented. A map-scoped initial respawn group retains Cortex's admitted
entry on retry without borrowing the target map. All later earned King groups
keep their existing prerequisite and map semantics. Source insertion rendering,
collision settlement and full Download play remain native-validation gaps.

The actual outer native-format serving test covers Current/Ready/Started on
Cortex, unchanged stage0/no earned credit, a rejected wrong-map trigger, ordinary
Current/Ready/Started transition to Overwatch, rejected foreign trigger and the
owned source arrival advancing only to laboratory access. This stronger test
found a real pre-existing serving error: campaign F4 commands incorrectly used
ResumeAllocation, which the shared projector correctly permits only for F1/F2.
Removing the invalid F4 flag lets the existing managed-object enable/generation
logic publish the laboratory interaction. Repeated arrival does not restart it.
The shared resume contract is unchanged.

The final Cortex/campaign cohort passes BAP2.345s/game0.298s. Download/current-map
hard-wipe tests pass race five times13.154s and lock-order0.943s; pinned
staticcheck v0.8.1 passes BAP. Formatting and scoped diff review pass. These
checks validate source closure and server publication, not rendered Download
playability. The future native trial still needs its named initial placement,
ordinary courtyard travel, Overwatch interaction and complete archives sequence.

## 2026-12-02 UTC: native Defend clear and worshipper recovery

The replacement driver returned to the measured live guard positions and earned
all four required native quotas. Installed candidate identity joins now resolve
57→54cfab9c,58→fe72dfc2,67→be5ed7cd,68→6606e99c across all source tiers;
`roi-king-required-squad-combatants.json` records the producer metadata. Each
matching selected-owned C12 is immediately followed by its exact F1 consumed[1]
report: frames8840→8842,8930→8933,9074→9076,9126→9129. Independent guarded runtime
reads then show each retained-member list empty. No C12 is substituted for quota
consumption, and the packet itself does not directly name the F1: identity plus
the adjacent exact-controller retirement and runtime state form the source and
temporal corroboration. `roi-king-native-defend-clear.json` preserves the compact
receipt. Defend reached stage6 at observed revision6768 with33kills/9deaths.
The real selected-owned Temple trigger898e3eb8/F29:107 then fired in frame9461,
serial2fa7e6cd, advancing to eliminate-worshippers without a state write.

The actual first worshipper kill exposed two remaining serving errors. Upper6
frame9924 is a selected-owned Golden C12 for source combatant54cfab9c/member
19c57e67. It commits combat.report revision7126 and strike.actor.killed7128.
Frame9927 then contains parent F1 and worshipper F2:34 retirement, sequence59,
after lifetime sequence58, committing strike.actor revision7129 at00:07:57.239Z.
The encounter refresh5ms later wrongly asked the shared F1/F2 resume helper to
resume an intentionally disabled F2 actor. Reconnect7130 then cleared the scene
through the normal observation-reset reducer while retaining the failed current
command, so projection failed again before fresh readiness. No death occurred
in this failure window; stats remained34kills/9deaths.

Campaign population refresh now marks only F1 and enabled F2 commands for resume;
an earned disabled fixed actor publishes its ordinary disabled authority.
A pending current command with needsRestore=true and no admitted scene publishes
nothing; the normal fresh scene-ready event then regenerates the retained stage.
Arbitrary unadmitted current/retry effects still reject. Existing object/actor
allocation fences and native generation/load-epoch checks are unchanged.

The regression uses the actual frame9924 incident and frame9927 parent/actor
report in `v2/internal/bap/testdata/roi-king-worshipper-retirement.json`. Only the
two typed selected subject/attacker identities are anonymized; ordered native
events, vitality values and retirement flags are not synthesized. The captured
C06 belongs to load epoch1; the test's native admission and constructed live
witness use that same epoch instead of relaxing admission. It proves the first
kill leaves three survivors without restarting generations. A second branch
injects publication failure at the real outbox boundary, performs ordinary
transport Resume, drains the pending refresh while unadmitted, and restores the
same proof through fresh native readiness. Both branches pass on normal source
(BAP0.725s).

The next private continuation pins the exact stopped stage7 source rev7167,
JSON0ec21e3125d1a3a6566fc45a83c6c4e504aa12a854a5436355d6376fdcc926e2 and
SQLite4abc75327c3bb69bc24422a3e5b227110bc13284da494b6a4431a0178a70ef57.
It preserves all seven real earnings,34kills/9deaths, worshipper-3 proof and the
actual failed pending command. It uses the already earned authored pug_end
player group351e4961, not an AI position. Fresh readiness must allocate only the
three survivors; no kill, trigger, quest claim or award is supplied. Catalog's
private recovery plus actual native replay/Download cohort passes BAP0.957s;
weapon/incident/PS3 checks pass BAP0.739s/investment0.030s before the new build.
The original upper6 run and all60table contents remain preserved at this cutoff.

## 2026-12-02 UTC: stage7 native recovery accepted, Sepiks in progress

The e3d99219 native continuation admitted the exact interrupted source through
normal Director launch and fresh scene readiness. The guarded parent runtime
allocated only the three surviving worshippers; the already earned ordinal2
remained absent. Ordinary Golden and primary attacks killed all three survivors,
advancing to defeat-sepiks with37kills/9deaths. The old F2-resume/current errors
did not recur. The delivered common lifetime changed from source phase4/hash
ddbb0394 to boss phase5/hash148751b9, retaining authored pug_end351e4961.

Sepiks is present and ordinarily damageable. Actual primary1102 and Golden9292
hits were observed. Two later genuine deaths after bounded vitality restoration
returned through the normal checkpoint to the authored pug_end floor, preserving
stage8 and the completed worshipper proof; no worshippers were reallocated.
Current stats are37kills/11deaths. This qualifies the same-activity checkpoint,
not ordinary cold Director reentry. No boss terminal, ending, Results, reward or
Walls quest transition is claimed yet. Player-only maximum-vitality scaling and
one-shot owned Golden refills are disclosed in private write journals; enemy
health, sensors and mission state have not been written.

## 2026-12-02 UTC: Sepiks and ending accepted; isolated tempdir blocked award

The genuine selected-owned Sepiks terminal arrived in native frame5522,
serial7363a663, combatant274e79db/member624249b2. Its full16-event compound pack
translated without dropping companions and committed combat.report172,
actor.killed175 and actual retired/body0 F2 state176. Stats reached38kills and
11deaths, then the native Temple ending started through F6:91 in frame5568.
It played without a skip and retired in frame5641 at00:57:09.381Z. No award had
been inserted before retirement. The script earned temple-cinematic and emitted
its normal activity.complete command at revision178.

The ordinary award transaction then failed with SQLite extended error6410,
SQLITE_IOERR_GETTEMPPATH. The isolated server wrapper had --read-only but omitted
a writable /tmp; deploy/vm/compose.yml already supplies a tmpfs. Disk/inode
capacity was ample. A64MiB rw,nosuid,nodev,noexec tmpfs was mounted only in the
verified owned server PID532388 namespace, leaving the root read-only. By then
the native retry had reached Anteater/Orbit. No activity award, claim, successor
item, Results or native159 transition is claimed: all remain absent/100.

Both owned containers were stopped cleanly exit0 and the exact failed-completion
DB passed quick_check. Original completed backup SHA is
c039b10bf4e9f6be08a38eba05b4cdf7f21ad6efdd2135db9bad5bb94df6d623. The actual218-event
journal was replayed only in an isolated memory store, including one recorded
command acknowledgement at a time. Its final State, Pending and Seen match the
original completed snapshot exactly. Prefix177 is therefore the genuine earned
post-Sepiks/pre-retirement state: nine earned stages,38kills/11deaths, pending
empty, completedfalse. SHA ce210c69a28e8fbfdf8a5f17bc948594d1daacecd18b9c4adecf58b4793830bb.
The approved next disposable continuation replays only the native ending and
ordinary award with the corrected tmpfs. No quest or combat facts are supplied.
`roi-king-native-sepiks-ending.json` preserves compact terminal/cinematic and
reconstruction receipts; private identities/raw journals remain ignored.

## 2026-12-02 UTC: King native award, Results and earned Walls eligibility

The corrected temporary-directory continuation used d9b81f595431d75645ab5f7057cd030d1f5c641e4b81d0c78a3bc94649d8e78d,
with the same authenticated character and exact reconstructed prefix177.
UID1000 successfully created/read/deleted a temporary file before native startup;
the container root remained read-only. Normal Director admission preserved all
nine earlier earnings and38kills/11deaths, with no award or claim before the
ending. Actual selected-owned F6:91 started in frame357 and retired in frame427.
The ordinary completion then committed exactly one King award, claimed owned
step3731538857 and retained successor581887669. Main resource frames430/432
actually publish the complete native scalar vector with159=200, following the
initial159=100 in frame24. Their identical profile body SHA with distinct parent
sequences is ordinary duplicate publication; the award/claim counts remain one.

The rendered Activity Rewards screen shows38kills,0precision,11deaths.
`roi-king-native-results.png` preserves that compact visual. Following the normal
subclass Details tutorial cleared its obstructing overlay without a talent or
settings change. Results Continue requires the documented full four-second
Triangle hold; after release the client departed and reached setup:orbit.
`roi-king-native-completion.json` combines the native ending, delivered F16
completion/results phases, durable receipt hashes, actual159 publication and exit
receipt. This is a segmented assisted native King acceptance: original approach,
gondola/escape, Defend, Temple/worshippers and Sepiks are genuine observations;
the ordinary full mountain-ascent route remains a separately disclosed gap.

Walls became ordinarily selectable at source node389, Level42/Normal/Light290.
Its cold native world used slice88 and the exact mission_beagle group, settling
at(232.13155,-917.48242,5.99748), close to the authored first point. Actual
movement, incoming combat and one ordinary melee kill were accepted. Failed
navigation/idle-under-fire retries remained unearned: the final original attempt
has11deaths/1kill, no stage earnings, no Walls award or claim. All bounded player
assists restored their original limits; both owned containers stopped exit0.
The consistent pre-navigation-fix backup SHA is
cb2a6f6a6d4fd75016e3ae3a0b259170ec0381776273e43650121c1f4797c3de.

Independent review confirmed a real HUD reconstruction omission: the generic
first progression witness was being used as a zero-position waypoint. Authored
Walls navigation instead uses F44 targets with explicit point and owning map,
including outgoing-map points during transitions. The coordinator implemented
that separate projection correction without changing gates or JS state.
Independent SDL3/Sway tests also rejected my speculative foreign-wtype-key
explanation; the actual game Settings show Default Look/Move and button layouts,
and no setting was changed. Those diagnostic hypotheses are not production
findings. A fresh ordinary Walls trial now uses the tested ddac49d3 navigation
binary, same earned King claim/native159=200, and no supplied Walls progress.

### 2026-12-01 — Walls approach and personnel entry

The fresh navigation build earned the actual opening F29 approach using ordinary
movement with zero kills. The owned reducer reached `cross-breach`; two ordinary
deaths retained that first earned stage. The last maximum-vitality scale restored
65/65/85/85 at1796179001.433, before the eventual personnel-entry route.

The route detour was a visual mistake: I headed toward the separately lit broad
orange wall across the grated span and into the snow/fragment area below it.
Independent retail comparison identified the close rounded buttress instead.
Rounding its tip at327.48,-846.01 exposes the real yellow personnel entrance and
sloped green panel. The correct narrow path keeps the close orange-banded wall
on the left and the broad grated span on the right. Ordinary movement climbed
the panel to328.70,-823.12,3.72, entered at328.77,-819.64,3.79, then turned left
and climbed the first stair flight to317.03,-820.81,6.01. No hop or supplied
Walls progress was used. The measured poses and limits are retained in
`roi-walls-native-entrance.json`; the two visually different wall surfaces must
not be conflated in a future route.

The interior first-person view is almost fully black, including the weapon,
while the ordinary navigation HUD/Ghost and player movement remain responsive.
No graphics/brightness changes were applied. The Breach boundary, remaining
objectives, Walls reward and next NPC handoff remain unverified at this point.

### 2026-12-02 UTC — Earned Breach replay, short stairs and visible population

The original ordinary run subsequently crossed the actual Breach boundary:
native frame4309 reports owned F29:25/event3403, serial1259987392, matching
revision25 and installed F55:49 in Map2. The consistent revision27 cutoff keeps
both genuine stage earnings, two deaths and zero kills. The first attempt then
entered the wrong far corner of the blue catwalk. Independent source camera
observation showed a low eye height there, but did not establish its cause.

The authorized segmented replay uses installed blue-catwalk player group68935472,
before the short stairs. The private importer preserves the earned state and
supplies no objective, combat, quest or reward credit. Native admission settled
at324.50009,-795.71222,13.06211, approximately .01 above the authored point. The
original trial, cutoff and binary remain preserved. The replay's source and tests
are recorded separately in `roi-walls-breach-replay-build.json`.

Ordinary movement turned slightly right before the catwalk's old far corner and
climbed the first short flight to392.06,-799.22,15.60. Ordinary left/north movement
then climbed the second flight and reached391.70,-785.31,17.37. The independent
upper player group was not used. After an actual later death, a fresh body
repeated both flights. Source-qualified camera observation makes these turns
measurable despite the mostly black interior. Walking samples do not qualify
interpolated memory hops.

The new binary includes the coordinator's Breach transit population fix. Actual
outbound frame282 publishes fourteen F1 groups with sixteen member slots under
e5211e7b, generation1. The native snow bay now visibly contains attacking Dregs,
Vandals and Shanks alongside the retail's two snow-capped vents, red diagonal
duct and orange grated ramp. This closes appearance for the observed population,
not a full per-cohort census. A northward cargo-pocket detour physically stopped
under the upper deck; the next ordinary approach passed east around the cargo
structures and reached the visible ramp bay. The ramp itself remains untraversed.

All three bounded vitality scales restored65/65/85/85 on their owned lifetime;
the last was stopped explicitly at1796185421.213. There were no super-refill,
enemy-health, completion-counter or sensor writes. An ordinary Golden Gun cast,
primary shots and melee were attempted, but no new kill was credited. The latest
observed quest state remains159=200, two genuinely earned Walls stages, no Walls
award and no new claim. During close combat the source camera observer began
rejecting its near-body distance check. Movement stopped for independent
read-only review without weakening that guard. A passive J500 witness contains
only the requested right-stick-left pulse and clean release; unusual yaw
endpoints do not establish an unsolicited-input fault.

`roi-walls-breach-native.json` and its small population image preserve this native
boundary, measured stairs, genuine respawn and assist restoration receipts.

After the last helper restored, a fourth actual death returned a fresh body to
the blue-catwalk group and normal camera attachment. The genuine revision19
cutoff preserves both earnings, four deaths, zero kills and no pending commands
or award. Both owned containers stopped cleanly. A separately authorized
continuation now uses source-authored Map2 player group10ff7418 near411.84,-684.58,
9.37 to test downstream gates and rewards. This explicitly skips the unverified
yard-to-exit travel segment. Its exact source, native Ready regression, race5,
lock-order and pinned staticcheck passes are retained in
`roi-walls-exit-replay-build.json`; initial native settlement is a separate check.

### 2026-12-02 UTC — Actual Divide arrival and SIVA scan

The exit continuation admitted normally through Current16/group10ff7418 and
settled at411.67,-684.58,8.40 before world input. Both genuine prior earnings and
four deaths/zero kills were preserved. Ordinary westward travel followed the
snow corridor near y-680, then used the passage near x361 to leave the tunnel.
The actual Current56 in frame728 was followed by owned F29:26 reports in
frames746/750/751. The first committed `graveyard` once at revision11, matching
serial1282312101 and the native timestamp; duplicates added no earning.

Ordinary movement crossed the visible snowy yard, went around the fallen pipe
and climbed the short concrete steps to the red SIVA growth. At316.56,-611.94,
8.82 the native Square Scan prompt appeared. A normal V2500 hold deployed Ghost.
Actual F63:8 sequence3 began at0; sequence33 reached1; sequence34 retired at
1.011111. The durable scan event committed at revision46/time1796187012112, then
the stage transition reset the native sequence to35/progress0. The mission now
has four genuinely earned stages and `find-sensor-grid`, still four deaths and
zero kills. There were no assists or diagnostic memory writes in this trial.

`roi-walls-native-exit-scan.json` preserves the source/actual admission boundary,
measured corridor, exact native arrival and complete F63 sequence. Its prompt
image demonstrates the ordinary interaction UI; the trace and durable event
establish completion. The subsequent route passed west off the scan, north by
the red-X crate and between the concrete supports. The exact Rocketyard gap is
being compared to the retail recording; no Rocketyard arrival or reward is
claimed yet. The earlier yard-to-exit travel segment remains explicitly skipped.

### 2026-12-02 UTC — Native inactivity and exact post-SIVA recovery

The route continued by the red-X crate and concrete supports to the warm-lamp
hut. Actual controller movement cleared the birch beside its left channel and
reached360.72,-538.89,8.30. The next movement ended at the native STILL THERE
modal and Orbit, without a Rocketyard arrival. Access independently correlated
`error.inactivity_timed_out`, cleanup and activity socket closure at05:10:19.902Z;
main BAP keepalives remained healthy. Same-body movement of more than six units
was measured roughly21.5seconds before departure. Actual postscan jumping also
occurred, so the interval was not button-free. The exact Orbis idle criteria
remain unresolved; no watchdog or server timeout was changed.

The genuine revision48 cutoff retains all four earnings, four deaths, zero
kills and no pending command or award. Both owned containers stopped with exit0.
The authorized successor uses installed Map7 player groupc6a5ac08 near341.02,
-553.17,8.61, beside the prior measured warm-hut approach. Native readiness tests
preserve the scan, stats, quest, inventory and offers while rejecting changed
cutoffs and stale Breach populations. This is an exact earned-state recovery
after inactivity, with native admission and downstream route still required.
`roi-walls-native-idle.json` records the independent timing and preserved hashes.

The new isolated buildd8f621e2 passed focused native restoration0.544s, race5
7.180s, lock-order0.758s and pinned staticcheck0.8.1. Actual native admission
settled body2dfac05c at341.0195,-553.1736,8.6218. Current slice56 completed
restoration without changing any of the four earnings, stats or quest state.
The north channel past the РОБА wall was walked to364.59,-497.66,6.02. An
incorrect bank detour then reached390.60,-537.81,13.00 before the accepted
emulator exited139/non-OOM on GpuComm `ClampRangeSize` at05:30:02.240Z.

After preserving the original console and consistent SQLite backup, an ordinary
owned emulator restart repeated the same native group and earned state. A stale
owned XDG socket caused one startup-only SDL failure; retaining that directory
and replacing only the runtime directory allowed normal startup, with no game
cache, renderer or profile change. New body6dfac05c repeated the north route,
then passed left of the red-edged barricade to354.31,-486.45,6.54 and farther to
351.23,-475.45,7.55. The same graphics assertion ended this second actual route
attempt at05:39:34.339Z. No new gate, death, kill or reward was recorded. Actual
input processes and same-life camera observations are journaled privately.

Both graphics failures remain separate from the successful source-group
admission and genuine earlier SIVA scan. No assists or memory writes were used.
Access owns isolated renderer investigation; another unchanged run is held.
The retail comparison places the next bend at the red-edged barricade, keeping
it on the right before rounding the building and turning left into Rocketyard.
`roi-walls-divide-native-reentry.json` preserves the actual route and first
failure; the second console, input journal and consistent backup remain private
on the agreed host. There is no closer installed Map7 player group beyond the
channel mouth, so no source-only insertion near the untraversed corner is
claimed.

### 2026-12-02 — Rocketyard operator continuation, incomplete

After the campaign operator session ended, access took exclusive control of the
existing Rocketyard trial. The accepted `9a5b1f07` emulator stayed unchanged and
did not reproduce the earlier Map7 renderer failure during this episode. The
already earned first five stages were retained. Initial observation found three
kills and nine deaths; further genuine deaths occurred while the current source
squads and ordinary controls were qualified.

Two additional Golden Gun kills were independently visible and consumed current
source F1:8 members: Acolyte ordinal0 on body `77fac2a8` (kills3→4), then Wizard
ordinal1 on the later body `18fac3c9` (kills4→5). Approved assistance was limited
to guarded local-player max-vitality scaling and qualified recharge-only super
refills. Casts, shots, movement and jumps were ordinary controller input. Neither
cohort reached all seven Hive before a later genuine death reset it; the current
handoff therefore remains clear-Hive, five total kills, fifteen deaths, no final
scan, Fallen wave, completion or award.

The targeting negative was useful: source-bound actor positions and converged
camera angles did not establish a clear reticle or line of fire. A large
compressor and crate stopped ordinary travel and covered several shots. Tight
correction loops also chased incoming flinch and the Wizard's vertical motion.
The copied profile temporarily adds the emulator's supported
`rightjoystick_halfmode = h` binding, with its original input file retained for
restoration; no camera or target memory was changed. Bounded max-vitality helpers
restored on timeout or native stat changes, and normal death remained possible.

The next episode hands exclusive ordinary controls to the skill's Luna visual
driver while access retains helpers, deadlines and source/DB verification.
`roi-walls-native-hive-takeover.json` preserves the scoped source quota receipts,
private journals' hashes and explicit incomplete acceptance boundary.

### 2026-12-02 — Rocketyard seven-Hive acceptance

The exact earned cutoff was recovered privately after the native inactivity
departure, preserving the actual five prior earnings, kills 5/deaths 25 and all
quest, inventory and offer state. The isolated importer and native readiness
controls are recorded in `roi-walls-hive-reentry-build.json`; this remains an
earned Map14 continuation, not an uninterrupted Map7 route pass. The copied
input profile was restored to its original bytes before the new episode.

Source-qualified local-player current-meter0 refresh replaced the unreliable
max-only experiment. Its narrow four-byte heal, native death guard, same-life
identity and write/readback controls are recorded in
`roi-player-current-meter-refresh.json`. Each helper window remains bounded;
sequential windows begin only after the previous clean stop and retain the
original life. Native damage, poison, death and cohort resets were observed.
One expired window caused a genuine death before renewal, retained as deaths 28.

On the next life, ordinary pursuit and melee cleared five ground enemies. A
source-guided Golden Gun cast waited for the actual third-person animation to
return and the weapon to settle before a genuine shot retired the remaining
Knight. A persistent ordinary keyboard session then kept reticle corrections
and fire close enough together to hit the vertically moving Wizard. Earlier
obstructed shots, late primary fire and bounded movement refusals remain in the
private journals; camera convergence alone was never accepted as a kill.

The same live body completed all seven current Hive members with kills 9→16 and
deaths unchanged at28. Native F1 groups 5/6/7/8 show consumed quotas 2/2/1/2 and no
remaining members. The durable mission advanced to `activate-sensors`, stage 6,
and earned `clear-hive`. No final scan, Fallen wave, activity award or successor
quest claim is included in this boundary. `roi-walls-native-hive7.json` preserves
the reduced source receipt, exact build hashes and journal fingerprints.

### 2026-12-02 — Monitoring-room route and real sensor scan

The seven-Hive cutoff was copied consistently before extended navigation;
`roi-walls-hive7-checkpoint.json` records its hashes and clean database check.
The direct north/east approaches climbed snow banks against solid yard walls.
Ordinary backward movement and a jump escaped a wedge; no position write or
admission change was used. Ghost navigation mode independently displayed
Rocketyard and the active sensor objective.

The actual route used the lower floor near 332.85,-382.79,4.25, the northwest
doorway near 325.16,-378.07,6.14, its inner column near 320.89,-368.35,6.71 and
the west exit near 306.58,-365.20,6.38. The outer lane then led north through
312,-349 and312,-339, northeast past the broken cylinder and around its left
side to the monitoring stairs. The player reached 338.18,-285.94,8.44, then
walked east through the source laser-gate landmark to 345.08,-282.94,9.00. These
are actual ordinary-travel observations, not newly qualified memory-hop points.
Dark interior rendering remains visible on the unchanged accepted emulator.

The source console marker became visible inside. Ordinary approach and Square
use near 380.19,-274.88,8.99 produced the real Ghost scan. Its animation briefly
caused the strict near-body camera guard to refuse a turn; the guard was not
bypassed. Native scan sequence 153 is retained in the durable state. The mission
earned `activate-sensors`, advanced to `eliminate-fallen` stage 7 and spawned all
eight intended current Fallen members. The actual postscan cutoff, still with
kills16/deaths 28 and no award, is preserved in
`roi-walls-sensor-scan-checkpoint.json`. Final combat and awards remain pending
at this recorded boundary.

The independent visual comparison was IGN Guides' normal retail walkthrough,
published 2016-09-20, video `AV5CJit9kFk`, especially 240–272s. Its private
360p source and contact sheets stay on the agreed remote host; no video is
tracked. Source: https://www.youtube.com/watch?v=AV5CJit9kFk .

### 2026-12-02 — Actual Walls completion, reward receipt and orbit return

All eight final Fallen were defeated by ordinary attacks on the same player
life. Seven source-bound targets retired after melee; the final Splicer Dreg
retired after a naturally ready Golden Gun cast and shot. The aiming helper
stopped when that exact target lifetime disappeared, before extra shots.
The final state earned `eliminate-fallen`, reached stage 8 and completed with
kills 24/deaths 28. The current life therefore supplied all seven Hive and eight
final Fallen; the displayed total also retains genuine earlier checkpoint kills.

Exactly one `mission-complete` award for 3220294246 committed. The owned Walls
step 581887669 was claimed once, Saladin successor 2555403513 appeared and native
quest source slot 159 advanced 200→300. The receipt contains no item grant;
retail loot or XP amount parity is not asserted. Native Activity Rewards
independently displayed Hunter 40/Light 300, kills 24 and deaths 28. Short Triangle
holds did not exit; the fully awaited five-second hold produced normal native
`activity:in_world`→`setup:orbit_loading`→`setup:orbit`. The award and quest
state stayed unchanged after return.

The source-qualified player heal stopped cleanly before departure, with no next
window or automatic new-life adoption. No enemy health, mission state, terminal
or admission memory was written. The unchanged accepted emulator still shows
dark interior rendering. This is a successful earned Map14 continuation; the
earlier interrupted Map7 route remains a separate limitation.

`roi-walls-native-completion.json` records the consistent completed database
backup and reduced receipt. `roi-walls-native-results.jpg` and
`roi-walls-native-orbit.jpg` preserve the small native UI proofs. The next
ordinary Director selection is Iron Temple for the real Saladin interaction;
that interaction and later chapters are not included in this completion claim.

### 2026-12-02 — Native Temple admission and Saladin hand-in

The first normal Temple selection on the older campaign server reached
`in_world` with a black frame and no live body. Its original native Ready
report carried assignment0 while the delivered F12 authority retained−1;
there was no subsequent Started report. The original completed Walls DB and
profile were preserved and the owned client/server stopped.

A separate copied trial used the exact earlier native-positive party server
SHA0d8420da… with the same character, private grants, accepted renderer and
Temple slice8/default811c9dc5 spawn. Historical source comparison retained
the campaign DB/vendor fixes; its assignment handler echoes only the actual
current source-qualified request word. The repeated native Ready body was
byte-identical. The server then published assignment0 and the native client
reported Started. A live Temple body rendered and ordinary W1200 moved it
from(−98.736,−79.226,0.446) to(−102.213,−78.967,0.817).

Read-only managed squad/member binding located all three campaign NPCs.
The source-bound Saladin was visibly rendered. Ordinary approach, held Square
and Continue opened and consumed the actual Rise of Iron dialog. The genuine
vendor122/event4/action0/sale−1 transaction claimed Saladin2555403513 once,
created Lighting Our Way1484598280 and changed native source159300→400.
The consistent copied DB passed quick_check and is retained privately. No
player assist, quest edit or synthesized vendor request was used.

`roi-iron-temple-native-startup-before.json` and
`roi-iron-temple-native-startup-after.json` preserve the reduced wire comparison.
`roi-iron-temple-native-saladin.json` and the small native dialog image preserve
the real hand-in. This historical-server A/B is not an isolated one-line patch
comparison; it establishes the native admission and transaction boundaries.
The three braziers and later hand-ins are not included in this recorded claim.

### 2026-12-02 — Lighting availability and first actual use producer

Persisted Lighting ownership was projected only to the three installed
per-character availability sources1499..1501, preserving all unrelated values.
The unchanged native client then showed Light Brazier at the first placed torch.
Ordinary Square accepted the use, changed its native interaction active bit and
accepted-use counters, and removed the prompt. No player assist was active.

That first actual use did not advance the quest. Source review falsified the
previous F4-getter assumption: all three installed F4 definitions set immutable
GetSense gate+a4 to0. Each actual interaction instead emits a distinct selector3
accepted-use incident with the saved initiating player. The first original C12
was native2884/BC3294BF with38bytes/303bits; subject and player match the selected
character. No replay or disabled-getter patch is used to recover its credit.
The owned trial was paused in ordinary Orbit for the consumer correction.

`roi-iron-temple-native-first-use.json` preserves the reduced observation.
`roi-iron-temple-use-source.json` and its reproducible exporter preserve the
saved Use handle→player adaptor→normal incident dispatch proof and nine source
mutation controls. Upstream generic dynamic Use callers remain outside that
static closure; the actual normal Square observation independently supplies
the public gameplay action. Persisted native credit remains the next boundary.

The bounded consumer correction passed exact-candidate native admission, three
distinct uses, dead/foreign/stale/invalid-shape controls and failed inventory
publication followed by ordinary retry. Race3 passed BAP87.610s/DB32.845s; pinned
staticcheckv0.8.1 exited0. The sanitized actual native303-bit packet also passed
count3, retaining its original source hash while replacing player identities and
zeroing opaque fields. The original raw packet remains private and is not
replayed for gameplay.

Server12872cb1… was built from the exact current Temple source plus the bounded
producer/typed-receipt change. A new DB copy was byte-identical to the stopped
earned Lighting0 state (SHAba857130…). Original DB/container, profile, renderer,
private entitlement configuration and shared provider/catalog were preserved.
`roi-iron-temple-use-build.json` records hashes and rollback boundaries. Native
repeat acceptance is being tested separately.

### 2026-12-02 — All three native braziers and Lighting completion

On server12872cb1… the first fresh Square accepted source event2884 and
persisted slot9, without replaying the older lost-use packet. The native profile
changed availability sources1499..1501 from[3,3,3] to[1,3,3]. A failed bridge
approach caused ordinary body loss and automatic return to spawn; the durable
credit stayed present. Source collision review found the entrance switchback:
from Shiro go north nearx−102, bend left tox−104,y−51, then enter the diagonal
wooden bridge. The subsequent actual crossing reached the tower torch.

Genuine Light Brazier prompts and held Square produced native2882(slot10) and
2883(slot11). All three original38-byte/303-bit player payloads independently
identify the selected character, with serials431340190/194/196. The DB retains
three distinct receipts, Lighting1484598280 was claimed exactly once, and
She Who Watches3345400587 became owned. Original native profile writes complete
the sequence[3,3,3]→[1,3,3]→[1,1,3]→[1,1,1]. The completed SQLite backup passed
quick_check, SHA256f022251b18c4d5810367784fb1e9126710c04aa2921ad087c29b6d3768a34a5d.
No player health/super assistance, teleport, quest-memory edit, packet replay or
disabled-getter change was used.

Existing route_follow guarded short ordinary floor legs; it stopped an alignment
overshoot and short ramp stalls instead of weakening its corridor checks. One
following goal was dispatched before a prior ramp stop was reviewed; subsequent
workflow now awaits and inspects every control result before selecting another
goal. The west parapet was crossed with one ordinary forward jump. This is an
actual walking/interaction acceptance, not a source-coordinate landing claim.

`roi-iron-temple-native-lighting.json` preserves the reduced original incident,
profile and persisted receipt correlation; `roi-iron-temple-native-lighting.jpg`
preserves the native scene after the third use. Raw player payloads, full traces,
controller journals and consistent earned backups remain private on epyc2.
The next actual boundary is Tyra followed by Shiro; those transactions are not
included in this Lighting completion claim.

The native Progress tab independently displays Rise of Iron step5, She Who
Watches, with QUESTS3/32. This confirms successor publication in the actual
journal, beyond the DB receipt. The small screenshot is
`roi-iron-temple-native-tyra-step.jpg`. NPC-route source work corrected an
initially clipped Tyra collision query before it was used; extended source
geometry and actual traversal remain separate evidence.

### 2026-12-02 — Tyra doorway and bounded social-door candidate

After genuine Lighting completion, ordinary walking toward Tyra stopped at a
physical barrier. Static mesh rays had omitted two dynamic door instances.
The independently resolved NPC is behind the pair: F22:58/59 bind exact world
identities `95332c7e10895b62` and `4895be47836147a4`. Their centres lie on
`y + 0.7x = −203.228`, parallel to the observed capsule stop about 0.68 m away.
Both source templates have no ordinary interaction component. F4:20 and
F22:60 instead belong to the distant Isenfyre gate and are outside this change.

A source-qualified, read-only native component lookup matched both exact full
world identities. Each physical component had current/target 0, applied revision
0, immediate revision −1 and initialized state 1. Five independently hashed
consumer spans and the process/body/current-scene binding passed. No device,
character position, ownership flag or account state was written. The normalized
proof is `roi-iron-temple-door-source.json`; private raw process receipts remain
on epyc2. The generic constructor/new-group default is 0. This does not by itself
prove endpoint polarity or an original retail server rule.

Normal arrival guides describe going through the doorway to Tyra after Walls,
without a separate door interaction. See the contemporary
[bell route](https://www.dtgre.com/2016/09/destiny-rise-of-iron-guide-to-solve.html?m=1)
and the [quest order](https://www.destinypedia.com/Rise_of_Iron_(Quest)).
A bounded candidate initializes only this normal social pair through ordinary
F22 channel-0 authority at target 1/revision 1. This is explicitly reconstructed
hub policy; it is not an extracted Lighting condition or an ownership grant.
Retained independent controller states win on refresh. Native motion, separate
endpoint acknowledgements, passage and the actual Tyra transaction remain pending.

The original run returned normally to Orbit and only its owned client/server
were stopped. The shared provider/catalog remained unchanged. A consistent
post-audit earned backup passed quick_check with SHA-256
`051f026c9c23554e2e7ee51d35763469465c1e12b380cee15f566960c3e44605`.

The isolated candidate subsequently applied revision 1 to both exact devices.
Original C06 frame 188 contains each separate applied-revision value; their
final current reports reach 1 independently. A source-bound O_RDONLY component
lookup also measured current/target 1 and applied revision 1 on both instances.
Ordinary movement then crossed the previously blocked line and settled at
(−159.576, −93.828, 9.568), behind the door centres. The unchanged native client
showed Tyra Karn / Archivist / Square Approach. This establishes actual open
endpoint and passage for this pair, while the initial hub assignment remains
explicitly reconstructed. No player assistance or character-position write was
used. See `roi-iron-temple-native-doors.json` and its small prompt image.
The actual vendor transaction is being checked separately.

### 2026-12-02 — Actual Tyra hand-in after native door passage

The first Tyra face target reused an older native NPC position. A fresh
source-bound F1/member/entity lookup found her about 2.3 m away from that pose;
the stale target was about 61 degrees off from the current player. The cause of
that pose change is not inferred. Facing the actual current NPC and ordinary
Square opened the real Rise of Iron dialog. No callback, availability flag or
other interaction code was changed to make it open.

Ordinary cursor/Cross Continue produced vendor 121/event 9/action 0/sale −1.
She Who Watches3345400587 was claimed once and Eyes Up3021092578 became owned.
The selected Hunter's qualified 1,024-element native vector has source159=600.
A consistent earned backup passed quick_check, SHA-256
`a323ca7e2aa21e9c9f485f047faccecc352245e15bf567442a897350e9e3d338`.
No player assistance or quest/profile-memory edit was used. The native dialog
and transaction are reduced in `roi-iron-temple-native-tyra.json`; Shiro and
later missions are not included in this hand-in claim.

During the subsequent Tyra-to-Shiro return, a controller batch was dispatched
before the preceding helper's near-arrival error had been reviewed. The next
batch's own start guard accepted the already reached landing and no controllers
overlapped, but this repeated a sequencing mistake. Further controls now use
one controller operation per dispatch, await its final exit, and inspect any
stop plus settled native pose before choosing a new goal. The following down-step
correctly stopped when ordinary gravity moved the body between pulses; it was
not treated as quest or interaction completion. Tyra's earned receipt and backup
were already preserved independently.

### 2026-12-02 — Actual Shiro hand-in and Plaguelands ownership

The ordinary return through the open paired doorway and down the extracted
switchback reached Shiro. Fresh source-bound NPC position/facing and held Square
opened his actual Rise of Iron dialog about the Fallen occupation. Ordinary
Continue produced vendor 120/event 11/action 0/sale −1. Eyes Up3021092578 was
claimed once and The Plaguelands991959023 became owned; the selected character's
qualified native source159 advanced 600→700. The earned backup passed quick_check,
SHA-256`c1fa02567fedc6985dbde0a5975ffcf09c20eaf4f6844bee775056384265f820`.
No player assistance, position write or test progression grant was used.
`roi-iron-temple-native-shiro.json` and its small dialog image preserve the
boundary. Plaguelands gameplay is next and is not claimed by this conversation.

The route helper had a reproducible near-arrival false failure: it tested
minimum forward progress before recognizing an already valid goal position.
The coordinator corrected that ordering and reported eleven focused tests.
Only this trial's wrapper switched to a separate private driver copy; the shared
original stayed unchanged. All identity, corridor, height, stop, progress-away
from-goal and pulse-budget guards remain. Native gravity and budget stops were
reviewed at settled poses before selecting subsequent travel.

### 2026-12-02 — Plaguelands actual first scan

The first normal Plaguelands entry reached Current112/Rocketyard Map14, with an
open adjacent Map7 request56/hash f2131e8b. Installed destination817da003 joins
that shared connection in both map7 and map14. A bounded stationary yaw and
ordinary walk proved the existing primary body remained controllable; this did
not establish completion or ownership of the secondary request. The generic
measured-floor driver retained its stricter pending-request stop. Investigation
outlasted the native idle watchdog on the first attempt; no scan was credited.

A second ordinary Director launch created a fresh body. A Collection upsell
overlay initially consumed input; normal Circle dismissed it without purchase
or entitlement changes. Ordinary turns and walking then traversed the source
floor route and the actual cut-wall hole. The old Grid computer was a useful
landmark, but held Square there was too far from the corpse. O_RDONLY resolution
of exact F63 source817a9918 and its current generation-qualified target interface
joined the actual owned object at (361.6346,−268.2944,9.0473), with the installed
placement identity a5d5606f60bb6679. Its runtime placement is817a991f.

Normal walking to (363.875,−269.2927,9.0834) and held Square started the actual
Ghost scan. Original F63 cb140fae:63:0 reached sequence32, scanning=false,
normalized progress1.011110663, restart revision1 at frame7842. The persisted
instance earned scan-dead-vandal and advanced to push-into-plaguelands/stage1;
no pending commands or kills/deaths were added. The following idle revision2
reset is separate from that completed native scan. Generic sensed `enabled`
was not used as authority: F63 field0 means scanning.

The consistent earned backup on epyc2 is
roi-campaign/plaguelands-native/earned-dead-vandal-scan.sqlite, SHA-256
9db90628566ca52b5802af23e097daae0387303fb57c6f2caefc62fe35bccd6c,
quick_check OK. Compact evidence is
[roi-plaguelands-native-first-scan.json](roi-plaguelands-native-first-scan.json).
The world renderer was very dark, but HUD, weapon, Ghost effects, owned camera,
real movement and original scan feedback remained observable. No assistance,
teleport, enemy mutation, synthetic sensor or progression grant was used. This
accepts only the opening scan; later Plaguelands combat remains unverified.

### 2026-12-02 — Plaguelands actual Foundry admission and population

The original outgoing trigger committed `foundry-route` at1796225094007 and
advanced to enter-foundry. A static low-platform route stopped below an upper
deck. Several ordinary jumps failed under the overhang; a proposed fine stair
route also did not produce a settled climb. The source review identified clear
air farther west. O_RDONLY trajectory sampling confirmed the unchanged
Hunter's double jump: a second Cross while the first jump was still ascending
raised feet more than4m. A stationary boost lacked horizontal speed; the final
bounded running double jump preserved ordinary forward input and reached an
actual settled upper deck at(374.538,−194.688,10.184). There were no ability,
position, physics, mission or enemy writes.

The subsequent ordinary route and short obstruction jump crossed into native
Current168/hash58d91a3a at frame9619. The persisted scene became slice-168/epoch2.
Normal walking climbed the actual interior stair flight and crossed the real
Foundry entry trigger at(389.544,−197.691,13.273). Its `foundry-entry` fact committed
at1796226782539; stage3 is clear-foundry. All14 required F1 groups have current
native allocations and16 generation-qualified physical members. No Foundry
kills or completion are included in this entry acceptance. The consistent earned
backup SHA-256 is06311bb5acb46924b6ac476c69905efb6984ec8f5a94c89f66f5a7e8e373ea14,
quick_check OK. Compact evidence is
[roi-plaguelands-native-foundry-entry.json](roi-plaguelands-native-foundry-entry.json).

Lighting changed spatially without any renderer, profile or server change:
the Grid and early upper passage were nearly black, but the factory view near
(409.49,−197.24,12.89) became clearly visible under the same Current168. Ordinary
jumping and sprinting then reached the lower floor and the independently known
Foundry lane around(466.98,−216.51,4.82). This is actual native traversal, not an
inferred safe teleport destination. The active enemies had moved farther east
by the next source-bound read.

The first authorized player-only100x vitality window ran for300s and restored
all original values on the same component. A second bounded600s window was
started for the combat approach. Each uses the existing ownership-checked helper
and private write journal. No enemy health, death flags, objectives, admission
or account state was changed. Actual combat acceptance remains outstanding.

### 2026-12-02 — Plaguelands Foundry combat and normal exit accepted

The same Hunter genuinely cleared all fourteen current native F1 groups and
their sixteen required members. The persisted phase advanced to leave-foundry,
stage 4, with each group's consumed-by-template quota complete. Aggregate stats
were 30 kills/13 deaths; those totals include earlier failed lives and are not the
oracle for this current wave. Failed lives reset normally. Actual grenades,
Golden Gun casts and attacks supplied the combat; the final covered enemies
required ordinary repositioning, primary fire and melee rather than repeating
the obstructed firing angle.

The explicitly authorized player-only assistance scaled the existing four
maxima from 65/65/85/85 to 6500/6500/8500/8500. A bounded supervisor performed a
clean restore and same-living-body/original-maxima check before its second 540 s
window, and stopped/restored on the actual native Foundry phase change. The
existing super helper only refilled after observed native recharge; ordinary
buttons still cast and fired. No current-fraction, enemy-health, death-flag,
mission-sensor or progression writes supplied completion. Compact provenance,
all squad quotas and the consistent earned backup are recorded in
[roi-plaguelands-native-foundry-cleared.json](roi-plaguelands-native-foundry-cleared.json).
The backup SHA-256 is 48b81d369f70cfdc2a60914711207693ad896b5ea7ef3a137c53bd3e6d12a277,
quick_check OK.

Ordinary movement then found the far-east bypass around the platform:
(572.47,−220.76,6.70) → (575.31,−226.17,5.83) →
(582.63,−232.02,6.48) → (594.78,−234.87,4.84). The real outgoing
Foundry F29 committed leave-foundry, advancing to capture-bunker/stage 5.
The same body and Current168 remained valid. This accepts Foundry combat and
its outgoing trigger; Bunker, guns, Walker and the mission award remain pending.

### 2026-12-02 — Native Lords’ Watch arrival and later idle departure

Ordinary controller travel followed the independently extracted upper walkway
around the Foundry structure and through the cut metal wall. The unchanged
Hunter actually reached Current8/hash5a53c1c5, scene epoch16, with the five
earned stages and 30 kills/13 deaths preserved. Nav Mode displayed Lords’ Watch
and Capture the Bunker. The exterior background became visible, although nearby
shadowed floor surfaces remained almost black; this was not a renderer fix.
No WorldCatalog change was needed for the actual connection. The consistent
arrival backup SHA-256 is 843255da47fc7317b0e2f7340b08d3f0226ce9f5d26105cb57d7eead5da5c4ae,
quick_check OK.

The source upper and lower roads are retained in the
[Foundry exit proof](roi-plaguelands-foundry-exit-source-route.json) and
[bunker approach](roi-plaguelands-lords-watch-bunker-source-route.json).
The separately declared ledge was tested by ordinary forward input: feet moved
from (579.325,−190.066,8.061) to an actual settled
(577.422,−186.554,5.281), on the same living body with no active assistance.
Natural air momentum carried it farther than the selected source landing ring;
the actual landing is recorded separately, rather than claimed as that exact
ring’s native validation.

At 18:27:56 UTC the client displayed Still There? and returned to Orbit. The last
successful post-input pose was (574.228,−187.010,5.479). The following ordinary
W 400 ms process exited, but its post-input body guard refused because no local
player remained; the input was not replayed. No additional death or objective
was recorded. This followed genuine walking, turns, jumps, Nav Mode and Square
attempts; later ADS/R2 inputs are not independently proven fire. No watchdog
or server timeout setting was changed. Variable emulation rate prevents deriving
an exact native idle interval from wall time. The compact
[idle receipt](roi-plaguelands-native-idle-return.json) and
[native screen](roi-plaguelands-native-idle-return.jpg) retain this boundary.

The exact earned snapshot is revision 11757, SHA-256
ff1946c80c3aff68b48765bc05924582f98bbc938cb5e79859d55d811afc2b81:
capture-bunker/stage 5, slice8/epoch16, five actual prior earnings, 30 kills/13 deaths
and no pending commands. The owned client and game server were stopped after
preservation; the borrowed provider and catalog remained running. An explicitly
authorized private earned-state continuation is being prepared. It supplies no
retail Director checkpoint claim, downstream arrival, combat, hand-in or reward.


### 2026-12-02 — earned Bunker arrival and third ordinary idle return

The same Hunter genuinely crossed into Bunker Triglav, earning `capture-bunker` as the sixth Plaguelands stage, then killed one current exterior Dreg-labelled member through ordinary R1 attacks (31 kills/13 deaths). `enter-bunker` and both generators remained unearned. [Bunker entry receipt](roi-plaguelands-native-bunker-entry.json) preserves the actual Current32 boundary.

The third native “STILL THERE?” departure happened899.405 seconds after the last real Golden Gun R2 and3.274 seconds after the last measured ordinary W movement. [Compact timing receipt](roi-plaguelands-native-third-idle.json) links the [independently qualified native input-clock rule](roi-input-liveness.md). This is expected separate digital/analog idle accounting; no watchdog, SDK or server timer was changed. A fresh exact-earned continuation preserves all six stage receipts and31/13 stats and uses installed Map4 Default outside the still-unearned entry trigger. This is a private recovery fixture, not a retail saved Director checkpoint.


### 2026-12-02 — genuine Bunker entry, combat and both generators

The same Hunter earned `enter-bunker` through ordinary pad travel, then cleared the ramp attackers through actual R1 attacks, a grenade (four kills), and three awaited Golden Gun shots against the Reaver Captain. Runtime stats reached37 kills/13 deaths. The source-screened interior stairs and loft route were then walked natively. Player max-health scaling and bounded Golden charge refills were active for combat; generator health, positions, objectives and terminal flags were never written.

Both exact native generators were destroyed by ordinary rifle shots. Generator39 independently measured100→66.667→33.334 before retirement; it took four rounds for three hits. Generator40 exploded after a three-round ADS burst. Each original C06 reported requested bound-live sequence1, then hasLiveEntity=false/Values=null sequence2 without an explicit bound-dead value. The private generator-only r2 bridge credited them separately and advanced to `reach-trenches` only after both. [Native proof and terminal record exports](roi-plaguelands-native-generators.json) retain exact frames/times and the preserved eight-stage DB hash. Physical trench passage, gun variants, Walker and final rewards remain unearned at this boundary.
