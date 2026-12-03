# Rise of Iron Director checkpoints, 2026-12-02 UTC

The installed Orbis 56578 Director defines no saved checkpoint array for the
five main Rise of Iron campaign chapters or The Wretched Eye. A fresh ordinary
Director launch of The Plaguelands is expected to start at Rocketyard. The
Hunter's earned arrival at Lords’ Watch is an in-instance scene transition.
The private trial can continue from its exact earned snapshot under the
separate test admission. Wrath of the Machine defines eight Director checkpoints
per variant. Its full checkpoint landing policy remains unresolved.

This review used the private installed CUSA00219 01.33 data on epyc2 and
retained native receipts. It sent no client input and changed no trial state
or serving source. The result concerns the installed Director mechanism. A
retail rejoin to a surviving fireteam activity, or a separate retail-server
recovery mechanism after a disconnect, is outside this evidence.

## Installed Director mechanism

The active client root `80a58001+0x48` selects `80a63a73`, class `80801915`,
from `ps4_investment_globals_0131_6.pkg`. The Director data SHA-256 is
`836a893a42b2b9f5cf10bd3678b7c12116bfe6077d70cce61a160d715a26ab29`.
The indexed entries are `808018a7` records that point to `8080181e`
descriptors. Descriptor `+0x50` is a nullable signed relative reference.
When nonzero it points to a counted array whose data class `808017f8` has
stride eight and row layout `u32 selector, u16 primaryFlag, u16 alternateFlag`.
Decode the reference from its own field address, then check the counted array
and repeated typed header with `tools/ps4/activity_index.py:array` before reading
the rows. PS3 1.24 stores its corresponding reference at `+0x28`. Applying
that old offset to 56578 would read an unrelated populated table.

In normalized ELF SHA-256
`672f03411c0503dfbcda804cbb9fb27cdd9a8d73a8bcb71bf0c4f688073b0833`,
native `26b7f0` reads descriptor `+0x50` at `26b822`. A null descriptor,
null reference or empty array returns signed byte `−1`. Otherwise it walks
the rows in order and retains the last index for which `28cfb0` finds an
enabled primary or non-`ffff` alternate flag. Its `798758` and `7a17fa`
callers put the returned byte in descriptor `+4` before calling the ordinary
activity publisher `574dc0`. This is one preferred resume ordinal derived
from the selected character and variant. The array alone supplies no UI for
choosing individual earlier checkpoints. `26b720` resolves the enabled
selector and alternate status. `26b8b0` joins an incoming selector to its
current activity, permits a later row or qualified upgrade to the same row's
alternate, calls `26ba40` to clear that variant's flags, and sets the chosen
flag. This qualifies the client-side history rule. The original retail server
event or schedule that earns each selector was not captured here.

Positive controls from the same 56578 table are Crota's End `15/16` and
story activity `184`. Both Crota arrays have the six known selectors and
matching runtime history IDs and source slots from the PS3 comparison. On
retail PS3 hardware, activity `184` was captured with ordinal `0` and later
ordinal `−1` on separate BAP0006 host requests. Its PS4 descriptor at `0x120d8`
has two typed rows, `ff204fef` and `bec96897`. The PS4 Wretched rows and PS3
strike census provide independent negative controls across the two layouts.
[Crota comparison](../../notes/crotas-end.md#director-checkpoint-launch-contract-october-7) ·
[Retail hardware request survey](../../captures/ps3/analysis/20261007-encounter-workflow/director-service-select-survey.json) ·
[PS3 strike census](../../notes/strike-reconstruction.md#checkpoint-scope)

| Activity | Normal Director index, public hash, descriptor offset | Other installed entries checked | Director checkpoint array |
| --- | --- | --- | --- |
| King of the Mountain | 387, `062b2eb8`, `0x23448` | 388, 601, opening film 386 | Absent in each |
| The Walls Come Down | 389, `bff1ca66`, `0x237b8` | 390, 602 | Absent in each |
| The Plaguelands | 391, `91d27fae`, `0x23ad8` | 392, 603 | Absent in each |
| Download Complete | 393, `6a480e60`, `0x23df8` | 394, 604 | Absent in each |
| The Iron Tomb | 395, `096a9722`, `0x24118` | 396, 605 | Absent in each |
| The Wretched Eye | 426, `b8e131b2`, `0x260b0` | `strike_oath` entries 90, 427, 428, 480, 502, 517, 646 | Absent in each |
| Wrath of the Machine | 380, `0f8af752`, `0x22c78` | 381, 622, 626 | Eight rows in each |

The even campaign indices are Heroic and `601–605` are placeholder PGCR
variants. The presence of an installed variant does not establish ordinary
availability. Active Earth book group `cb140fae` contains Plaguelands 391 and
392. Its Normal member expression is empty and its Heroic member requires
main RoI scalar1473 `==−1`. The group's quest and computed predicates govern
visibility. Wretched's group `f58ad78e` contains 426/428; 427 is an installed
same-scenario row outside that group. Those member/group predicates are
independent of the zero checkpoint reference. [Campaign source notes](roi-campaign.md) ·
[Native Director groups and gates](roi-native-director-gates.md)

## The Plaguelands and Lords’ Watch

- **Ordinary Director start.** `mission_hound` Normal index 391 uses
  initial/playable Current112, the slice for Map14/Rocketyard. Native normal
  admission reached that map on two separate launches. A real held Square on
  the dead Vandal earned the first scan on the second run. The empty `+0x50`
  on both launchable variants means the built-in selector has no Lords’ Watch
  ordinal to publish. [First scan](roi-plaguelands-native-first-scan.json)
- **In-instance travel and recovery.** The Hunter cleared all fourteen Foundry
  groups and sixteen required members, earned the outgoing trigger, and
  reached actual native Current8 under `5a53c1c5` with Capture the Bunker at
  stage 5. This destination/connection hash identifies travel into Lords’
  Watch. Its authored Map1 `default` group `2ea8fb98` has nine points from
  placement `817da194+0x30` and spawn table `817da1a1`. This group is available
  as source evidence for a landing, and Ordinary Iron Tomb also starts on
  Map1. Neither data point grants The Plaguelands a Director resume. The
  serving campaign script and F16/F34 retry machinery retain and restore
  the owned phase inside a live activity. [Foundry clear](roi-plaguelands-native-foundry-cleared.json) ·
  [Map1 groups](lords-watch-spawns.json) ·
  [Campaign checkpoint policy](../../v2/internal/bap/roi_campaign.go)
- **Exact earned snapshot.** Native inactivity returned the player to Orbit
  at 18:27:56 UTC. The preserved immutable DB at revision11757 has stage5,
  slice8/epoch16, five earned stages, 30 kills/13 deaths and no pending
  commands. A disclosed trial helper can restore that same journal prefix on
  a new connection. Its stage, selected insertion and saved combat belong to
  the recovery trial, and any downstream interactions require fresh native
  evidence. No exact post-inactivity ordinary retail reload comparison was
  observed. [Idle receipt](roi-plaguelands-native-idle-return.json) ·
  [Campaign journal](roi-campaign.md)

The campaign's and Wretched's serving definitions have separate scene/wipe
policies without `DirectorScenes`. Wretched has native bridge death, ordinary
Square and a new body inside the same strike. Its trial subsequently used an
exact-earned Bunker continuation. Those two observations exercise distinct
lifecycles. [Strike journal](roi-strike.md) ·
[Strike checkpoint policy](../../v2/internal/bap/roi_strike.go)

## Wrath of the Machine

Variant 380 points to count/relative header `0x3d210` and first row `0x3db50`.
Variant 381 (`52bb19d0`, descriptor `0x22d80`) points to `0x3d220` and
`0x3dbb0`. Featured variant 626 (`c80c4bbf`, descriptor `0x3a5e0`) points to
`0x3d260` and `0x3dd30`. Installed alias 622 (`19a3bc56`, descriptor
`0x39ca0`) references that same `0x3d260` array and is absent from the
Director groups checked through the installed group index. All eight selectors
are present in the three independent arrays and each alternate is `ffff`.
The eight Normal history public hashes in
ordinal order are `08fc8204`, `08fc8205`, `08fc8206`, `08fc8207`, `08fc8200`,
`08fc8201`, `08fc8202`, `08fc8203`. Their joins use the active character
history resource `80a5ffcc`, SHA-256
`5e7ce8d69cf984c8a5a7e3db6ae158b2a88ffa7ac33c0f915cdec120e147956e`.
Heroic uses runtime5920–5927/slots1373–1380. Featured uses
runtime7011–7018/slots1679–1686. These are independent flag sets.

All eight selectors join the exact `8080073f` scenario hashes in `8179e00b`,
SHA-256 `6fad49368daa0a3ee0a84c100ce6ccb5c4a05929b0a6826e6a94ff7553b84dba`.
The compiled selector order excludes `horizon_cinematic_phase` and
`guard_caves_phase`, although those are authored playable-sequence phases.
The table gives the phase map from the corresponding installed controllers and
scene records. [Wrath scenario and source ownership](roi-raid-identities.json)

| Resume ordinal | Selector and native phase | Lifetime phase index | Map / slice | Normal runtime flag / source slot |
| ---: | --- | ---: | --- | --- |
| 0 | `a6f56bf0` `foundry_phase` | 0 | 21 / 168 | 5928 / 1381 |
| 1 | `dbecb617` `nest_phase` | 1 | 24 / 192 | 5929 / 1382 |
| 2 | `e7a4a31d` `nest_boss_phase` | 2 | 24 / 192 | 5930 / 1383 |
| 3 | `e9899032` `nest_exit_phase` | 3 | 24 / 192 | 5931 / 1384 |
| 4 | `7ef2d836` `horizon_phase` | 5 | 23 / 184 | 5932 / 1385 |
| 5 | `4debda47` `horizon_trench_phase` | 6 | 23 / 184 | 5933 / 1386 |
| 6 | `471ad214` `guard_phase` | 8 | 9 / 72 | 5934 / 1387 |
| 7 | `ecd98d98` `guard_boss_phase` | 9 | 9 / 72 | 5935 / 1388 |

Normal 380 must still pass its own member flag 5889 in active Earth
group `2abaeb83`, plus the group's ordinary visibility and launch
requirements. Heroic 381 has its own 5890/5910 and NOT 6924 check, and
Featured 626 requires 6924 in the Earth group and also occurs in raid
group `45a0eb50` in `80a60001`. The last Earth group state suppresses Wrath while
main scalar1473 is nonnegative. Bungie separately documents that 390 Light
Wrath is available as a Featured Raid and that raid reward lockouts reset
weekly per character, checkpoint and difficulty. A reward-lockout entry is
distinct from an actual stage save and from the exact server-side reset rule.
[Active Director group](roi-native-director-gates.md) ·
[Bungie Age of Triumph availability](https://www.bungie.net/ga/Forums/Post/223815629?page=9&sort=0) ·
[Bungie raid reward rules](https://help.bungie.net/hc/en-us/articles/360049201951-Legacy-Support-for-Destiny-1-Activities)

### Player landing evidence

The `817da002` destination map array and `tools/ps4/map_spawns.py` resolved all
player-spawn placement arguments in the five raid map roots. The new private
extraction closed after missing-resource passes of 13, 114, 4 and 0. Counts
below are points per group. Connection groups often appear in two maps.

| Map root | Main spawn table | Installed groups |
| --- | --- | --- |
| 21 `817e8398` Foundry | `817e83b3` | `58d91a3a` (6), `04eb550b` (6), `a711310d` (3), `7a84b838` (3), empty `811c9dc5` (16 across the map) |
| 24 `817eb352` Nest | `817eb374` | `7892b07e` (6), `94da5263` (6), `daff91c5` (6), `6327c016` (6), separate empty `811c9dc5` (12) |
| 23 `817ea376` Horizon | `817ea39f` | `ae5e79e3` (6), `f257177b` (6), `34167400` (6), `1a227115` (6), `6327c016` (6) |
| 22 `817e989e` Caves | `817e98bb` | `7ef23278` (6), `1a227115` (6) |
| 9 `817dbf9e` Guard | `817dbfbc` | `7ef23278` (6), `16fcd284` (6), `471ad214` (6) |

Guard ordinal 6 has a direct selector/group match, `471ad214`, in map9 spawn
table `817dbfbc`, placement `817dbfa8+0x30`. The six points center near
`(−424.83,207.54,−265.88)`. The other seven selectors have no exact match
in the decoded map groups. In particular the other two map9 groups center
near z−172 and the five map23 groups span both sides of the Siege route.
Installed `817da003` joins `58d91a3a`, `7892b07e`, `6327c016`, `1a227115`,
and `7ef23278` to connection rows 79, 72, 78, 76 and 74 respectively. Those
rows identify connected resources. The source did not connect those groups to
saved Director ordinals. Siege's authored F30 `to_spawn_override`
(`89ee93a7:30:116`, descriptor `8179f5da+0x228`) supplies no decoded landing
group in this analysis. None of these candidate coordinates was used as a
spawn or claimed to be safe floor.

The accepted ordinary Crota Resume5 shows how a separate group can matter.
The native BAP0006 requests activity `15` / ordinal `5` with an empty
identifier. The server sets reference/initial insertion32 and leaves its
global reference hash empty. Initial F16 explicitly carries slice32 and the
authored `lens_finale_spawn` group from `crotasEndPhaseLifetime(5)`. The native
body landed at `(−704.05798,782.25104,−1134.21851)` and could start the
encounter. The controlled Council Resume4 test kept activity15, ordinal4,
phase4 and Current/override32 fixed and changed only F16 group
`73253222` → `0c76999d` → `73253222`. Native landings switched Council → Hall
→ Council. Initial defaults can also work, as in the first Crota phases.
A correct default for one map does not prove a landing for another saved
phase with multiple separated point groups. [Native Resume5](../../captures/rpcs3/analysis/20261007-crota-review/director-finale-resume.json) ·
[Crota admission code](../../v2/internal/bap/crotas_end.go) ·
[Controlled Council/Hall comparison](../2026-10-26-visual-semantics/environment/spawn-group-result-review.md)

Current raid retry supports in-instance combat phases `nest-boss`, `horizon`,
`guard` and `guard-boss`. It does not expose Director checkpoints, and its
candidate remains outside the current ordinary registration. Enabling this
requires a source-backed or native-checked landing for each advertised phase,
exact earned entry/authority tests, and build-qualified history publication.
The shared persistence code currently writes canonical legacy history
positions and Orbis separately projects public-hash matches. Directly writing
native slots 1381–1388 into that legacy policy would affect unrelated flags.
Route scope, progression credit and same-instance wipe testing can continue
without making a Director re-entry claim. [Raid checkpoint policy](../../v2/internal/bap/roi_raid_checkpoint.go) ·
[Shared persistence](../../v2/internal/bap/activity_checkpoint_persistence.go) ·
[Legacy history mutation](../../v2/internal/db/activity_checkpoints.go) ·
[Orbis projection](../../v2/internal/investment/orbis_index.go)
