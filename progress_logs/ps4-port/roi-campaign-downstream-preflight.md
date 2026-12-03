# 2026-12-02 downstream campaign source preflight

Bounded offline review for The Plaguelands, Download Complete and The Iron
Tomb. Access retained all campaign controls, live accounts and quest
transactions. This review changed no runtime code, client state, services,
assets or live DB. Entry geometry, travel and physical door/trigger routing
were assigned separately to the geometry worker. No result below establishes
native gameplay acceptance for these three missions.

## Candidate comparison and immediate readiness

Compared 1,126 production Go/JavaScript/JSON/content files in main with
`epyc2:~/d1-ps4-lab/roi-campaign/temple-return/src`. The three downstream chapter
files, shared campaign projector/reducer, reactor/monitor handlers, normalized
catalogs/member candidates, fixed-actor input handling, films and campaign DB
and investment policy matched. Differences were confined to Walls and
unrelated raid/strike files. No missing downstream runtime sync was identified.
This is a source comparison, not a claim about the hash of the running binary.

The first exact-candidate focused check passed game (0.287s) and failed BAP
(2.110s). A filtered JSON diagnostic confirmed only seven missing evidence
fixtures under `progress_logs/ps4-port/`:

- `roi-download-cortex-start-contract.json`
- `roi-campaign-entry-inputs.json`
- `roi-king-stealth-combatant.json`
- `roi-king-fixed-combatants.json`
- `roi-plaguelands-fixed-combatants.json`
- `roi-tomb-fixed-combatants.json`
- `roi-walls-route-preflight.json`

Access copied those exact small fixtures and reported this subsequent check
passing, with no downstream runtime changes:

```text
go test ./v2/internal/bap ./v2/internal/game \
  -run 'TestROI(Campaign|Download|Plague|Tomb)' -count=1
BAP 2.117s; game 0.288s
```

Those are offline reducer/serving/source checks. They do not prove allocation,
rendering, damage, controller use, traversal, movie playback or rewards on the
client. The wider film test cohort was included in this review's initial
`TestROICampaign|TestROIDownload|TestROITombReactor|TestROIFilms` check; its listed
failures were also the omitted fixtures, not a movie producer failure.

## Evidence and source limits

The durable source summary is
[roi-campaign-source-contract.json.gz](roi-campaign-source-contract.json.gz).
The complete normalized scene/member catalogs remain under
`v2/internal/bap/content/orbis56578_roi_*`. Private source exports and extracted
tags were read remotely in `~/d1-ps4-lab/roi-campaign`; no bulk source was copied
locally.

| Private placed-source export | SHA-256 |
| --- | --- |
| `the_plaguelands-source.json.gz` | `2803a05b4287749904ee8915937175a66ef32f18ac016b7cee8a7b82e81910cd` |
| `download_complete-source.json.gz` | `9eec4b66d868c7291aa19197e852093dbcdf9f8b91661fefdd58ee50802a80bc` |
| `the_iron_tomb-source.json.gz` | `b5a31aff23387d4ef326645bb9a61d0e8b59cebc71464ecb0b5a1e543b1e6228` |

Their 25/29/25 scene closures have no missing tag dependencies. Installed
declarations identify resources and available policies; the original server's
complete activation schedule and quantities are not recovered. The current
normal reconstruction requests one dynamic member per declared category.
Alternative templates are choices, not extra requested enemies. Fixed actors
replace their corresponding dynamic category demand.

## Population and AI review

All selected AI values below resolve to an actual policy row in the respective
installed `*-routing.json.gz` export. Most select policy row 0; Cortex
`courtyard_objective` selector 4 instead resolves to row 2. This validates the
selected identity, not native pathfinding or retail wave quantities.

| Mission / map | Current encounter | Squads / requested dynamic categories | AI objective / selector |
| --- | --- | ---: | --- |
| Plaguelands / 21 | mandatory Foundry clear | 14 / 16 | `hound_foundry_int_enemy_obj` / 2 |
| Plaguelands / 4 | exterior while entering bunker | 6 / 8 | `hound_bunker_ext_enemy_obj` / 2 |
| Plaguelands / 4 | generator defenders | 6 / 8 | `hound_bunker_int_enemy_obj` / 2 |
| Plaguelands / 20 | gun defenders | 7 / 10 | `hound_bunker_trenches_enemy_obj` / 1 |
| Plaguelands / 20 | Perfected Walker | one fixed actor | `hound_bunker_sivatank_enemy_obj` / 1 |
| Download / 5 | Cortex approach | 8 / 8 | `courtyard_objective` / 4; attachment 2 |
| Download / 17 | Overwatch approach | 9 / 10 | `breadcrumbs_objective` / 4 |
| Download / 0 | mandatory archive clear | 10 / 16 | `atrium_objective` / 1 |
| Download / 0 | mandatory defense waves 1, 2, 3 | 3 / 6; 1 / 1; 2 / 2 | `atrium_waves_objective` / 1 |
| Tomb / 17 | tanker exterior, halls, engines | 5 / 7; 2 / 3; 9 / 11 | selectors 4, 2, 1 |
| Tomb / 6 | exterior, entrance | 5 / 7; 3 / 5 | `outside_objective` / 1; `thunderdome_entrance_objective` / 3 |
| Tomb / 19 | HVAC, elevator, chamber | 6 / 8; 11 / 11; 8 / 11 | selectors 2, 2, 4 |
| Tomb / 19 | boss adds, first/remnant stages | 3 / 4; 8 / 8 | `tomb_adds_objective` / 1 |
| Tomb / 19 | escape guards | 7 / 10 | `escape_objective` / 1 |

Tomb also publishes coast, Forge-interior and Warrens transit populations in
their actual maps 5/18/8, using selectors 1/1/2. Those cohorts introduce no
mandatory kill quota. Its three required lords use `tomb_iron_lord_objective`
selector 2 and fixed F2 actors; their dynamic member count is suppressed.

A definite implementation absence deserves a separate retail-parity decision:
Plaguelands map 14 declares registry `79d0106b`, objective
`hound_rocketyard_enemy_obj` and these three F1 squads:

- `hound_rocketyard_dreg_2_squad`
- `hound_rocketyard_vandal_1_squad`
- `hound_rocketyard_exterior_squad`

Neither opening stage requests them, and this chapter has no transit-population
provider. They therefore receive no mission demand. This is an omitted declared
opening cohort, not a demonstrated progression blocker: the first required
witness is the Ghost scan. Source declarations alone do not establish when
retail activates each squad or require all three. If opening combat is missing
in the native trial, qualify that cohort's scheduling before adding demand;
do not add an invented opening kill gate.

For every mandatory combat stage, native readiness still requires actual
allocation/visibility, effective attacks and the current consumed quota or
fixed-life terminal. A sent positive demand or an empty room does not establish
clear. Inspect one first allocation/kill early instead of discovering a member
or routing problem after the entire route.

## Interaction producers: no inherited Temple F4 gate failure

The Temple torches had immutable F4 definition `+a4=0`, which prevents their
GetSense producer from running. All 16 endpoints below instead have definition
root 1048, class `808007dd`, and immutable byte `+a4=1`. This was checked from
the original extracted component files using `raw_tag`, `pointer(blob,24)` and
the native `00123db0` gate documented in
[the Temple source contract](roi-iron-temple-use-source.json). No content was
modified. A true gate permits execution; it does not itself prove a prompt or
feedback.

| Purpose | Sensor(s) | Config tag(s) |
| --- | --- | --- |
| Plague two generators | `7aae6008:F4:39,40` | `817a9884,817a9885` |
| Plague three gun nodes | `56182075:F4:82,83,84` | `817a9a1b,817a9a1c,817a9a1d` |
| Download laboratory access / terminal | `88fb49f0:F4:21,22` | `80d0b34e,80d0b34f` |
| Download elevator access | `e45dbdc3:F4:29` | `80d0b203` |
| Tomb cell pickup / deposit, first | `5ea85051:F4:5,7` | `817a8b4b,817a8b4f` |
| Tomb cell pickup / deposit, second | `5ea85051:F4:9,11` | `817a8b53,817a8b57` |
| Tomb Iron Axe | `eff29b22:F4:3` | `817a8e8d` |
| Tomb optional elevator / self-destruct terminals | `eff29b22:F4:119,120,121` | `817a8ee8,817a8ee9,817a8eea` |

Plague's node tokens are the empty sentinel. Their producer is the requested
bound-entity getter, not a guessed named C12 kill. Each node needs a living
current-generation observation and its explicit bound damage-dead value.
Disappearance, unloaded false and a living observation borrowed across reconnect
cannot earn destruction. Both generators and all three gun nodes remain native
acceptance boundaries.

Download's three interactions have source tokens `1b090efc`, `324111f8` and
`f18bc8f0`, respectively. Current code supplies their F33 filters 24/25/32,
owned F12 tokens and inactive current interaction revision. It requires a newly
accepted F4 revision for the matching stage. First laboratory use should be an
early native boundary. If no prompt appears, inspect the allocated object and
its actual intrinsic interaction component/availability as well as token/filter
state; Temple proved that external authority alone can be insufficient.

Required Ghost links are Plague `cb140fae:F63:0`, Download archive
`af720cf5:F63:18`, Tomb elevator `de5cc722:F63:10` and replicator
`de5cc722:F63:26`. The reducer requires current restart/authority revision and
new sequence with normalized progress at least 1. Tomb reuses the replicator
source for initial and final self-destruct, with separate earned stages and
fresh revisions. The optional F4 terminals do not replace those mandatory
deployments.

Tomb reactor readiness is two real owned pickups followed by two distinct
deposits, not a counter: cell 1 authorizes holder filter 44/terminal 7, cell 2
filter 45/terminal 11. A current living parent must be the admitted character
and F12 player sensor. The accepted deposit retires only its held pickup, once;
retry clears incomplete stage proofs and recreates the two cells. Existing
tests exercise that authority path, but native pickup attachment, prompt,
deposit acknowledgement and consumed physical object are unaccepted.

## Final combat, movies and rewards

The fixed actor identities already use the corrected typed AI initializer,
not candidate-choice labels:

| Target | F2 sensor | Combatant / member |
| --- | --- | --- |
| Perfected Walker | `56182075:2:37` | `95e05fbd / bf231591` |
| First Iron Lord | `eff29b22:2:66` | `460a312b / cfbda243` |
| Second Iron Lord | `eff29b22:2:68` | `21d3c0a5 / cfbda243` |
| Third Iron Lord | `eff29b22:2:70` | `fdbcf085 / cfbda243` |

The source receipts are
[Walker](roi-plaguelands-fixed-combatants.json) and
[lords](roi-tomb-fixed-combatants.json). Current actor authority and the ordinary
terminal must corroborate the death in the admitted life. An actor retirement
or cold zero alone is not completion. The Walker terminal and Tomb ending have
offline serving tests. The three lord identities have independent installed
source joins; no native downstream terminal observation is established here.

- **Plaguelands:** the Walker is the final required gameplay stage. Its earned
  terminal commits the activity/owned step and the successfully written
  `SelectedActivity.Activated` edge. There is no in-mission F6 added after it.
- **Download:** the last separately earned defense wave is the terminal. The
  archive Ghost scan alone cannot complete it. Ordinary Results and the owned
  Saladin successor remain to be verified on the client.
- **Tomb:** taking the axe requires an actual owned living attachment. First
  lord precedes the other two. Their deaths still leave final replicator Ghost
  deployment and escape occupancy unpaid. The escape monitor is
  `de5cc722:F28:51`; it requires the published challenge revision, current
  admitted player and positive matched occupancy. Only then may the distinct
  same-slice black-screen `de5cc722:F6:42` retire and earn the Tomb award.

Actual axe damage, urn refill, lord emergence, escape hazard scheduling and
physical passage remain native boundaries. Six urns are enabled after initial
self-destruct; their physical behavior is not established by that command. No
escape time limit has been reconstructed. Initial always-enabled arena/debris
objects were flagged to the geometry worker for component-qualified inspection;
their labels alone establish no obstruction or need to disable them.

The next-film selection is a definite unresolved end-to-end dependency:
Plague→`cinematic_fall` (384/public `696672649`) and Tomb→`cinematic_peace`
(382/public `2839046506`) are expected, but the source/runtime implementation
does not prove the client's actual selection after the Activated edge. The
normal film bridge is implemented. Fall's unique movie is
`da1dd0e8:F6:0` in slice 1; Peace's is `badb6047:F6:0` in slice 1. Observe the
new actual activity identity and current film playback/retirement. A completed
mission snapshot or a published edge is not film admission. Do not substitute
a forced server launch or replay a film retirement to manufacture acceptance.

Tomb's own black-screen F6 grants no sword. Its once-only quest claim makes
Peace eligible; the separate ceremony freezes that prior claim during native
result preparation and grants Young Wolf's Howl `1623420384` only after the
successful whole-write commit following real Peace retirement. Early
preparation freezes an empty decision, and replays cannot farm another sword.
The chosen source variant is level 52 / required level 40 (320 Attack);
Postmaster overflow and later whole-item retrieval are separate owned paths.

The remaining ordered NPC chain must stay visible in native acceptance:
Lighting → Tyra `(121,9,0,-1)` → Shiro `(120,11,0,-1)` → Plaguelands →
Tyra `(121,7,0,-1)` → Download → Saladin `(122,1,0,-1)` → Tomb/Peace →
Shiro `(120,10,0,-1)` → Tyra `(121,2,0,-1)`. The final Tyra claim grants the
separate SIVA Cache Key `3815757277`; it is not the sword award. Confirm actual
owned inventory, once-only claims, source scalar advancement and settled exit
or successor, rather than treating offline vendor tuples as native hand-ins.

## Lessons for the next trial

Keep the first prompt/allocation probe early, verify an original source
producer before writing an adapter, and preserve native terminals separately
from movie and reward receipts. The Temple F4 error was detectable from an
immutable constructor field; checking that same field here ruled out that
specific failure without altering installed content. Keep durable source JSON
fixtures in trial source copies so their independent checks really execute.

## 2026-12-02 addendum: Plaguelands opening population and first scan

This follow-up remains source-only. The serving candidate under
`roi-campaign/temple-return/src` matches main byte-for-byte for the Plaguelands
chapter, shared campaign projector, Ghost-link state codec, campaign definition,
JavaScript reducer and Plaguelands member-candidate fixture. The chapter hash is
`0b5f81698741ea85a16cd87c77424079671243e50c98ca5597228ab89565a9e5`;
the candidate-fixture hash is
`cd2fee6f1f6d286127ca9d68dff0015cf6566c92ae5414999ba3b51ef7ac025a`.
No Go, DB, client, service or gameplay state was changed.

Map 14 / Current 112 has one F63, three F1 squads and one F3 AI objective. Its
scene catalogue contains no F2 fixed actors or F4 objects. The first scanner is
in source resource group 0; the three Rocketyard squads and their AI objective
are in group 2. That group distinction is an extracted fact, not a recovered
retail activation policy.

| F1 slot in `79d0106b` | Squad definition | Member categories | Candidate templates |
| ---: | --- | ---: | --- |
| 1, `hound_rocketyard_dreg_2_squad` | `817a9920` | 1 | `817c311b` or `817c2dff` |
| 2, `hound_rocketyard_vandal_1_squad` | `817a9921` | 1 | `817c311a` |
| 3, `hound_rocketyard_exterior_squad` | `817a9922` | 2 | `817c311b`, `817c311a` |

The Vandal template is also used by three declared Foundry combat squads.
Its placed candidate has the ordinary AI initializer/combatant `7b105d1a`;
the candidate placement UUID is the empty `ffffffffffffffff`. No source join
identifies this squad as the dead body or the physical scanner target. The
named-choice arguments in these member candidates do not establish a dead
initial actor state. The three category counts above are categories, not
recovered retail enemy quantities.

Stages 0 and 1 still have no population requests or transit-population provider.
Stage 0 requires the Ghost link alone; stage 1 requires the Foundry-route
trigger alone. Neither has a squad-death condition. Retail transcripts describe
an already dead Vandal near the old sensor Grid, its Ghost scan, and later
Foundry combat; they supply no preceding mandatory Rocketyard kill gate.
[Destinypedia's mission transcript](https://www.destinypedia.com/The_Plaguelands),
[the archived mission transcript](https://elcriptarca.com/en/archives/campana-senores-hierro/).

The supported classification is therefore **an omitted opening combat/parity
cohort, with original scheduling unresolved**, rather than an established
mandatory progression blocker. It is also too strong to claim proven
ambient-only retail behavior: no original authoritative schedule or controlled
retail skip experiment was recovered. Do not invent an opening kill quota to
compensate for the missing demand, or claim a native opening-combat pass from
the later Foundry cohort.

The first required producer is independently declared:

```text
cb140fae:F63:0
phase_rocketyard_intro.hound_rocketyard_splicer_ghost_link
config817a9918: definition808031f0@648, runtime808030de@104
authority808030cc; sense8080315e
authored target UUID a5d5606f60bb6679 at definition+104
```

The current projector initially clears F63 and then arms this exact witness at
the current positive restart revision in stage 0. Stage 1 disables it and arms
`cb140fae:F29:40`, the Foundry-route trigger. This is a Ghost-link producer,
separate from the Temple ordinary F4/C12 use path. No additional owned token,
F4 prompt object or fixed F2 actor is declared in this map's scene catalogue.

Native build 56578's F63 method table `019a7a50` resolves to `003cf900`,
`003cfa40` and `003cfb50`. The binding callback `003cfb50` requires a valid
target object and a matching physical scanner interface, calls `003d5710`
and `003d5720`, then saves its versioned physical reference at runtime `+20c`.
The sense path first resolves that reference with `00071f60`; a command alone
does not establish a physical binding or a completed scan.
The callback's interface is `8080311a`/GUID `7edc8740`, GOT `019b33e0`
and registry `019d7c60` pointing to `028fde20`. The binding function's normalized
image span `003cfb50..003cfd20` hashes to
`9a201288b42b50f972fbef919c9b5387a1f6a00782996696164beb0e9b484331`.

The exact physical target/corpse join remains unresolved in this bounded pass.
A scan of all 44 containers and 860 direct entity placements under Rocketyard
world root `817e1bee` found no direct placement with that target UUID. This
does not establish a missing actor: nested or scenario-authored instances were
not fully expanded. The target UUID likewise has no join to the three F1
candidate placements. The remaining cold-start acceptance is to observe the
actually bound F63 physical scanner/body, ordinary Ghost prompt/deployment,
and original finite normalized progress at least 1 at the current restart
revision. Adding F1 demand, seeing a corpse, or publishing Enabled alone would
not independently close that boundary.

## 2026-12-02 addendum: actual first scan and unmanaged source closure

Access's guarded native reference resolved the actual scanner at
`(361.634613,-268.294373,9.047338)`, approximately 18.7m from the old Grid
approach `(379.215,-274.735,8.994)`. An ordinary approach to feet
`(363.875,-269.293,9.083)` and held Square produced scanning and increasing
original F63 progress. The independent
[first-scan receipt](roi-plaguelands-native-first-scan.json) records sequence 32,
frame 7842, normalized progress `1.0111106634140015`, acknowledged restart
revision 1 and persisted stage 1 (`push-into-plaguelands`), with zero kills,
zero deaths and no assists. No constructor, population, codec or eligibility
change was required for that scan. The generic first sensed Boolean had been
misread as Enabled; in F63 sense it means Scanning, so its idle false value was
not proof of disabled authority.

The precise installed-source join is now closed:

```text
Map14 scene resource group2 includes object817a990d / registry79d0106b.
Its808005e9 declaration row464 has map=-1, empty phase, table817a991f.
Table817a991f row48 places entity817bcd5f, no placement overrides,
  full UUIDa5d5606f60bb6679 and the exact native scanner position above.
F63 config817a9918/definition808031f0@648+104 names that same UUID.
Entity component ordinal2 is817bcd62:
  definition80803139@824; runtime8080318f@144; initializer808031cb@104.
```

This is an unmanaged **scenario** placement. It lies outside the 860 direct
entity placements under the world-map root examined earlier. The normalized
object catalogue already declared `entity_placement_tag=817a991f`, but marked
that physical table `entity_placements_decoded=false`; the later explicit
extract closes that known coverage boundary. A logical scene catalogue with
`missing_tags=[]` does not establish that all unmanaged physical tables have
been decoded.

The scanner duration override at initializer `+24` is `-1`. Native
`003d51d0..003d5280` first copies the resolved generic interaction definition's
`+24` into physical `+288`, then applies an initializer override only when it
is nonnegative. Thus this scanner **inherits its default duration**. This
bounded export does not assign that inherited default a numeric value or
convert native scan time into wall-clock seconds. Native `003d5820` reports
Scanning from physical `+291`, progress `+294 / +288`, and acknowledged
restart revision `+28c`.

The omitted F1 demand remains an opening combat parity gap. The independent
source table and successful first scan without any F1 requests establish that
those cohorts are not needed to construct or complete this scanner. Zero
recorded kills also excludes an opening kill prerequisite in this accepted
trial. The original retail population schedule remains unrecovered; no kill
gate was added and no native opening-combat pass is claimed.

The compact source artifact is
[roi-plaguelands-first-scan-source.json](roi-plaguelands-first-scan-source.json),
generated by `tools/ps4/roi_plaguelands_scan_contract.py`. Source hashes and
bounded native fingerprints are retained separately from the optional linked
native receipt. Eight negative controls reject a wrong F63 UUID, missing
unmanaged declaration, foreign placement identity, live-Vandal substitution,
wrong physical scanner class, fabricated duration override, wrong progress
normalization and the old Grid point substituted for the scanner. The export
performs no live access or mutation; negative controls alter in-memory copies.

```sh
PYTHONPATH=tools/ps4:tools python3 tools/ps4/roi_plaguelands_scan_contract.py \
  --source <the_plaguelands-source.json.gz> \
  --tags <campaign-tags> --tags <first-scan-physical-closure> \
  --image <normalized-build56578-image> \
  --native-receipt progress_logs/ps4-port/roi-plaguelands-native-first-scan.json \
  --validate --output <normalized-source-contract.json>
```

## 2026-12-02 addendum: Foundry exit geometry and the upper Map1 connector

After the same Hunter earned the Foundry outgoing F29 and stage 5, access
requested read-only source support for ordinary travel toward Lords' Watch.
The compact [source route artifact](roi-plaguelands-foundry-exit-source-route.json)
contains 29 checked standing legs, a separately declared ledge, source hashes,
decoder fingerprints and four negative controls. Its SHA-256 is
`f1f574a7052578e495330d3eb01af527105d123af1674c3243aecce137815875`.
This worker performed no controller, guest-memory, service or progression
operation. Access retained the sole native controller.

The installed Foundry collision chain is `817e8398 -> 817e83b4 -> 817e843c`.
The old `roi-assists/foundry-route/entry-Foundry.npz` was clipped at X 560,
so it did not cover the actual exit pocket near X 604 or the upper walkway.
The bounded extension decoded 652,786 triangles without a decoder failure.
Map1's independent chain is
`817da18a -> 817da19e -> 817da199 -> 817da1a2 -> 817da1e1`; its wider
screen contains 2,719,083 triangles without a decoder failure. Both screens
contain the same upper support at `(595.5,-201,10.3681)`. Meshes, raw tags
and packages remain remote; only normalized coordinates and proof metadata
are retained here.

The lower pocket connector through `(603.5,-240.5)` and `(605,-239)` reaches
the ramp at `(610,-236)`. Access reported native ordinary traversal through
that gap and a normal ramp climb to `(620.674,-242.192,9.660)`, then to the
upper floor around `(630.658,-246.156,10.135)`. A southward source branch near
`(629,-250)` proved to be a dead end. From the actual corner toward
`(632.25,-253.5,9.019)`, all 24 center/side rays at foot heights 0.5 through
1.8m hit full-height geometry `80ce8272`/`80ce8273`. Access separately
reported that crouching had no effect and one normal jump pushed the body
north. Neither outcome establishes a low passage or a missing door.

The corrected upper branch goes east/north around the structure via
`(631.5,-244.5)`, `(633.75,-241.5)`, `(636.75,-241.5)`,
`(638.25,-239.25)` and `(643.5,-234)`, then northwest through
`(640.5,-230.25)`, `(635.5,-222.5)`, `(633.75,-220.5)`,
`(627.75,-213.75)` and `(619.5,-210)`. The artifact retains each corner and
the subsequent rubble-aware west route to the shared Map1 floor. It then
descends along the west side to `(579.5,-190,8.0623)`.

Standing checks use eight heights from 0.5 to 1.8m, each with center and
plus/minus 0.30m side rays. At intervals no greater than 0.20m they require
upward floor support, absolute floor-versus-linear-profile error below 0.5m,
and no additional surface 0.23 to 1.85m above the selected support. The
highest nearby upward support is used, so a low walkable plate is evaluated
as floor rather than mislabeled as a ceiling above the underlying terrain.
These are sampled static checks, not a native capsule solver. Access reached
`(643.496,-233.936)` and reported one normal short jump around a foot
obstruction near `(642.223,-231.719)`, settling
`(640.663,-230.595,10.143)`. That exception remains part of the native
history; the source rays do not convert it into an uninterrupted walking pass.

The next candidate is an explicit 2.686m ledge from the 8.062m upper floor
toward `(578.5,-188.5,5.3760)`. The upper horizontal air checks and eight
0.30m landing-ring columns are clear in source. This is outside ordinary
route-follow height limits and has no native landing proof in this source
artifact. After a separately observed landing, the supported lower route
uses `(572,-187,5.3482)`, `(571,-185,5.3011)`, `(570,-184,4.6721)`,
`(570,-180,3.3733)`, `(570,-175,2.2810)` and
`(570,-170,1.7610)`. The earlier coarse shortcut through
`(572.5,-182.5)` is rejected because it crosses source debris `80ce93ae`.

A coarse Map1 graph reaches `(270,60,1.2503)` inside the authored bunker
F29 bounds. Standing refinement extends to `(403.75,-28.75)` and a small
ground-gap detour there, but later rough terrain and possible hazard surfaces
remain unresolved. That coarse list is retained as a candidate, not an
executable walking route or native bunker entry. The contemporary
[SuperSoluce guide](https://www.supersoluce.com/soluce/destiny/mission-histoire-la-contree-infestee)
describes a cut opening in the metal wall toward Lords' Watch. This pass does
not identify an exact mesh instance from the guide image or establish the
native bubble boundary from an objective bounding box.

The four negative controls reject the full-height south wall, smoothing over
an unsupported side spot at the northeast corner, substituting a floor four
metres above support, and using the old X-560-clipped mesh at the current
upper point. Runtime filtering, dynamic objects, collision margins, low foot
obstacles and native landing/entry remain independent acceptance boundaries.

Later in this bounded pass, access reported the genuine Foundry-to-Map1
crossing at `(597.211,-204.379,10.135)`: native Current8, scene epoch 16,
the same player body, NAV naming Lords' Watch, and the bright outdoor scene
visible through the cut-wall opening. This closes that native passage
independently of the offline geometry. The preceding source artifact records
its earlier generation boundary; it is not a native receipt.

The completed outdoor candidate is retained separately as
[roi-plaguelands-lords-watch-bunker-source-route.json](roi-plaguelands-lords-watch-bunker-source-route.json),
SHA-256 `39f0da31e3da9a856eaeae3d82498352ff064416ba0ff02aac3744f591f24206`.
It supersedes the preceding coarse bunker candidate. Its 73 points and 72
legs connect `(570,-170,1.7610)` to `(270,60,1.2503)`, inside the authored
bunker objective region. Every leg passes the standing checks described
above against the **union** of Map1 and adjacent Map4 static geometry.
Maximum sampled floor-profile error is 0.486m, maximum endpoint height
difference is 1.791m, and every XY leg is at most 10m. Native outdoor travel,
trigger acceptance and persisted bunker progression remain separate.

The adjacent Map4 screen extends the independent Bunker collision chain
`817da493 -> 817da4a9 -> 817da4a4 -> 817da4b5 -> 817da563` eastward over
X 240–365 and Y -55–115. It decoded 111 bounded assets and 259,937 triangles
without a decoder failure. Sampled overlap agrees with Map1's entry and
valley surfaces. The union retains coincident faces; no extra geometry was
discarded to open a route. This found no demonstrated missing bridge.

The outdoor path keeps a small ground-gap detour through
`(403.75,-28.75) -> (401.5,-29.5) -> (401,-29) -> (400,-25)`. A gentler
westward continuation avoids the earlier coarse cliff near `(391,-16)`.
The final valley ramp uses `(314.25,-3.75)` and `(315.75,3.75)` before
descending to source surface `817e82bc` at z -12.853. Its coarse seed
requires upward normal Z greater than 0.7 and at most 0.65m height change
per 0.75m edge; all compressed legs then undergo the full standing/support
checks. Both maps contain the lower surface. That establishes source
geometry, without assigning runtime hazard or collision-filter behavior.

Four additional controls reject the old ground-gap shortcut, the coarse
cliff descent, the steep side-ramp shortcut and an outdoor path placed four
metres above its floor. The runnable private path handed to access is
`roi-campaign/plague-exit-geometry/lords-to-bunker-standing-source-path-private.json`
on epyc2, with the same points and checks. The source worker still performed
no native input, runtime write, service operation or quest transaction.

## 2026-12-02 addendum: actual ledge and isolated earned-state continuation

Access subsequently reported a positive ordinary ledge crossing from actual
feet `(579.325,-190.066,8.061)` to settled feet
`(577.422,-186.554,5.28125)`, with the same body alive and no assist. Natural
air momentum carried the body about four metres after release. This is the
accepted **actual** crossing; it does not claim landing on the separately
screened source ring at `(578.5,-188.5)`.

Following the later native idle boundary, root/access authorized an isolated
internal earned-state test continuation under
`roi-campaign/plaguelands-lords-watch-recovery` on epyc2. It is explicitly
not retail checkpoint/resume parity. The original snapshot SHA is
`ff1946c80c3aff68b48765bc05924582f98bbc938cb5e79859d55d811afc2b81`,
revision 11757, with the five actual stages through `leave-foundry`, current
`capture-bunker`, 30 kills, 13 deaths, all participant stats, Seen and empty
pending retained. A normal fresh runtime ID and Store compare-and-swap record
the exact source and approved version migration; the existing internal
observation restart requires fresh Ready/Started before presenting the current
objective. It supplies no native arrival, combat, interaction or reward event.

The private initial/playable slice 8 uses the installed named `default` group
`2ea8fb98` from `817da194@48 -> 817da1a1`, with nine points near
`(427,-121,16.942)`. One exact point is X 424.5066, so the approximate
425–429 description must not be used as an exact source bound. The
Plaguelands catalog's scene 8 declares `public=false`; the candidate therefore
keeps the normal private admission with an empty WorldCatalog. No Tomb
catalog or public-auxiliary assumption was substituted. Startup names only
Capture Bunker and phase 2. Physical settlement at this fixture group and the
untraversed outdoor road remain distinct native boundaries.

The root-approved generator-only r2 patch has SHA
`9cd3956b426303c3063027b0db67fa4132a86be2e59faa044e81524709efc775`.
The original snapshot script stays pinned to
`fe0d765323d6ae386b3034d04d13f5e68a8f6f355d3f52cb491812377e9fa304`;
the approved running script is separately pinned to
`efc569581824b5622266976706c9e26ac9a56c093257bc48906faad59349bc5b`.
The capability definition remains
`b7d8c1b1ca0e95c5f21feaf9f1c7c1f31fec8fd89a232c5972a3edc7ca726248`.
No arbitrary version mismatch is accepted, no gun variant was added, and
the new generator handler still needs an actual live-to-withdrawn attack
observation before it can claim native validation.

The frozen private binary is
`plaguelands-lords-watch-recovery/d1-v2-server-plaguelands-lords-watch-recovery`,
SHA `4d6634905bb6488a93eea6da28399cb814a5aba09766524d1f19d83e419f3b9c`.
Recovery/source mutation/atomic retry and generator/node regressions pass
(BAP 1.951s); the actual campaign model cohort passes (game 0.272s).
Recovery tests use an in-memory Store. Existing generator/node harness tests
use disposable test fixtures. Formatting, strict patch whitespace/apply-check
and an exact ten-file source-difference audit pass. The private manifest SHA
is `5737156b7f4f73ab1dbd81ae12612f3d2d3da19d3a1832efae080f264c3d3a75`.
Private restoration code, source snapshot and binaries remain remote and
untracked. This worker changed no shared Go source, services, client state or
prepared database; access retains the actual rollout and controller.
