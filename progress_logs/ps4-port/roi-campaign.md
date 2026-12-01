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
Owned Go files are gofmt-clean; owned diff whitespace review and exporter Python
syntax check passed. Full repository/CI validation is coordinated separately;
no push occurred. No emulator or console process was controlled by this worker.
