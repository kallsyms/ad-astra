# Dread Patrol 234 — offline combined pass

This pass adds the missing fresh landing line and the three source-owned F11
music policies, qualifies the scouting/arena monitor input against committed
publication, and preserves surviving scouting allocations on observer recovery.
The existing beacon, charge, hunt, quest and completion rules remain in place.
No RPCS3 run, client patch, commit or push was performed.

Normal activity `7c3c011b`, type `6b5d0665`, scenario `812700e8` is the sole scope.
This is an offline reconstruction with explicit causal alternatives, not a claim
of complete retail parity. Root owns final coherent integration and acceptance.

## Recording and guide coverage

Two independent launch-week recordings were acquired, metadata/hash pinned, and
reviewed with broad mission-wide frame sampling, denser event windows, and full
PCM fingerprint scans. This does not claim continuous real-time watching or
listening. Source frames/window manifests are retained separately from the bulk
NAS recordings. Exact PS3 patch/platform parity is unproven.

| Source | Qualification and coverage |
| --- | --- |
| [ZackScottGames B2OVGD81NqI](https://www.youtube.com/watch?v=B2OVGD81NqI) | Published 2015-09-19; full 2721s recording; Dread segment approximately 60–1290s. Later unrelated gameplay excluded. Menus, falls/deaths and commentary complicate matching; another Guardian may be visible at the hunt arena, so this is not an exclusive solo population count. |
| [Ninja Pups wEOM_0PUGac](https://www.youtube.com/watch?v=wEOM_0PUGac) | Independent 2015-09-22 metadata, 609s; full mission through the completion countdown. Faster traversal and less music fingerprint support remain independent observations, not a shared timer calibration. |
| [Launch-week firsthand guide](https://blog.rebosoku.com/archives/Destiny_q_tower_vanguardhand1.html) | Scouting is continuous ledge occupancy, not an ambient-kill quota; race charging precedes the final Taken hunt. A multiple-race-failure auto-advance claim remains uncorroborated and is not implemented. |
| [Ishtar transcript](https://www.ishtar-collective.net/transcripts/dread-patrol), [Vanguard's Hand quest](https://www.destinygamewiki.com/mediawiki/index.php?mobileaction=toggle_view_desktop&title=The_Vanguard%27s_Hand) | Dialogue/quest ordering context only. Ishtar's embedded recording was unavailable and is not counted as a second reviewed video. The later Cayde hand-in is separate from mission outro. |

Approximate recording times below describe observed event neighborhoods. Audio
reference sample-zero estimates are not audible onset times or server callbacks.
The detailed immutable observations are in `reviews.json.gz` and
`audio-ledger.json.gz`.

| Event | Primary seconds | Independent seconds | Policy and alternatives |
| --- | --- | --- | --- |
| Hull landing / incoming line | 58–62; line 61.6–71.2 | 26–30; line 27.1–37 | Fresh admitted Hull earns F5 `2fe3797f:5:6` once. Loading/first-control/native arrival could be the original callback. |
| First physical beacon | 80–90; response about 89 | 39–45 | Preserve existing cue7, current interaction challenge and scouting objective. |
| Scouting completed | 270–274; response about 273.2 | 80–85; response about 83.6 | Preserve cue4 and continuous source occupancy default. No ambient-kill prerequisite. |
| Race beacon | 472–477; response 476.7–488.7 | 141–146; response about 145.3 | Preserve cue15; race F11 mask1 starts at earned beacon. A later response/native race callback is a viable alternative. |
| Race reaches 100% | 590–595; response 594.3–604.2 | 201–207; response about 205.8 | Preserve cue16; mask2 ending requires actual earned charge, never maximum duration. |
| Last beacon / hunt travel | 645–653; response 652.6–661.2 | 254–259; response about 257.6 | Preserve cue44; hunt mask1 is the source's silent baseline. |
| Trench admission versus arena | Travel 929–945, first arena/blights 1030–1045 | Arena 385–401 | Broad scene admission is too early. Exact source arena F28 occupancy earns hunt mask2, including a fresh echo when already inside after re-arm. First blight/encounter activity remains an alternative original producer. |
| Champion / qualified ending | 1155–1271; outro 1270.8–1283.4 | 449–578; outro 580–591.6 | Preserve source quota plus independent current-life terminal, cue0 and native internal delay. Hunt mask4 only at that earned boundary; Results explicitly releases it. |

Primary density60 fingerprint evidence identifies the general stem
`151663957.wav` (20 landmarks, 7 bins, null2), race `523054196.wav`
(22/12, null2), and hunt `166662502.wav` (29/15, null3). Hunt sample-zero
estimate is about1041s, with actual matching support1062.92–1265.32s. That
contradicts a music activation policy at Trench admission around930s; it does not
prove that the selected monitor is the original mission callback. Independent
recording music matches remain weak/unresolved. No delay is fitted to these times.

## Installed source and complete population census

Manifest-selected source packages and compressed blocks were verified before
extraction. The manifest excludes later unregistered `0538_2/3/4` files;
scenario comes from `ps3_hiveship_activities_activ_0538_1`, initializer from
`ps3_investment_globals_012f_4`. All35 scoped object tables were followed.
The final graph has1345 scoped controller entries and3281 extracted definitions.
The remaining depth limit is tag `816e62fe`; this is not described as a fully
resolved executable retail graph.

The all-family catalogue has1200 unique controllers. Population is419 unique
controllers:383 F1 and36 F2. Nineteen are used by the existing mission policy
(17 hunt squads, 2 minimal scouting squads);400 are individually retained as
unresolved, with their source definitions, squad alternatives and candidate
placements. This includes separate trooper/wizard summoning candidates. They
are not silently treated as used groups or enabled wholesale. See
`population-spatial-inventory.json.gz`; candidate placements do not establish
safe floor or retail actor counts.

The six/six/five hunt squad stages, nine blights, independent final boss terminal,
and two opposing minimal scouting groups are preserved. Exact native population
quantities and the scout ten-second duration remain reconstructed defaults.
The old `source-contract.json.gz` is retained for source/history: its embedded
race10/1 default table predates the already accepted HUD calibration. Current
production remains target100, blue30, gold25, decay2.25/s, as pinned in the
definition and existing race-policy tests. This pass does not revert those values.

Fourteen F5 producers and three F11 producers were enumerated without a name
filter; no F6/F40 exists in the scoped census. Two F5 incoming placeholders have
null sequences and remain inactive. Existing six speech cues are retained;
scouting enter/attract, local alarms and other unresolved producers are not
started merely from names or an absent match. Their unknown status is preserved.

The exact arena producer is `9eb9d975:28:40`,
`taken_hunt_shroud._blight_group[0].pm_blight_group_trigger`, config `8127cbb0`,
referencing volume `9eb9d975:58:46` in `8127cba6`. Bounds are
x204.3217..351.9981, y−577.1403..−513.1663, z13.428..28.428. Null participant
filter and echoed Unknown08 are source/native facts; Unknown08 is not asserted
to be a retail mission-policy opcode. Exact accepted current occupancy supplies
a bounded best-effort audio event and adds no gameplay prerequisite.

## F11 policy and bank semantics

| Exact primary controller | Installed config | Policy |
| --- | --- | --- |
| `2fe3797f:11:1` music | `8127ccb9`, one argument, allowed1, flags0 | Fresh landing1; retirement0. Finite107.142s stem stays native. |
| `2fe3797f:11:39` race | `8127ccb1`, one argument, allowed3, flags1 | Earned race1; actual100% completion2; release0. |
| `2fe3797f:11:46` hunt | `8127ccb3`, one argument, allowed7, flags3 | Earned last beacon silent1; qualified arena2; whole final cohort plus independent terminal4; Results0. |

All choice predicates are null `811c9dc5/ff00ffff`, not wave ordinals. Descriptors
are respectively `8127cccc`, `8165744b`, `8165744c`; their matching banks are
`8127cccd`, `81657450`, `81657452`. Their same Switch group does not merge bank
ownership. Every publication has the complete one-word vector, with `[0]` the
explicit release. Source flags classify selected active/inactive State rather
than disabling a choice. The separate State `556e3739` producer is unresolved.
Raw source/controller joins and bank-local trees are retained.

Different owners release in a separate effect/publication before the new start;
the actual selected-writer S05 headers verify the boundary. Same-descriptor
argument changes and refresh retain the native handle; authored playlists,
finite segments and secondary-stop behavior remain client-owned. Initial
landing and race callback alternatives remain qualified hypotheses. A fresh
client cannot reconstruct historical native playback age from the script alone.

## Publication, recovery and population corrections

The owned F28 wrapper now reuses settled selected-player readiness and checks
actual mission selection, scene, role, load epoch, exact accepted retained record,
current echoed challenge, and that specific controller's committed published
authority. A prepared relevant monitor cannot admit; an unrelated pending or
failed presentation write does not invalidate an already committed monitor.
The final retained record is required: a transient positive followed by a final
negative in one batch is not credited. Stale, foreign, unaccepted and old-load
reports remain refused. Re-arm inside the arena does not require another
physical crossing. No global `MissionPublishing` fence is used.

Modern proposed wipe/cancellation preserves the current music handle and
allocations. Legacy immediate interruption stops it; a valid cancellation
restores sustained earned intent. Committed retry starts a new scout life and
retires finite intro intent. Fresh arrival/VO and earned endings do not appear
from legacy snapshots lacking their presentation flags. Observer/VM and
same-activity replacement retain current earned vectors. Results clears all
three controllers.

Scouting has individually durable group-clear proofs. Its observer restore now
uses released `ResumeAllocation` only for live surviving F1 groups: generation
and seed remain; a whole cleared group stays retired; a cold core allocates;
explicit committed retry gets a new life. Hunt partial cohort proofs intentionally
reset together and retain the previous fresh-cohort recovery policy. Applying
ResumeAllocation there would retain survivors without their corresponding
terminal ledger and could soft-lock completion; no count or wave rule changes.

## Actual feedback and controls

The registered driver goes through actual adapters, projector and selected
writer, completes once, rejects quota-only boss completion, and reaches Results
once before and after. Native-shaped C06 F28 scout/arena and four independent
C12 race pickups exercise actual input admission. Beacon, blight, quota and boss
events in the whole-flow scaffold explicitly use current published generations
and intrinsic revisions at the decoder boundary; they are not represented as a
complete native retail trace. Existing native re-arm/scout/race regressions are
included in the final focused cohort. Quest transactions are independently tested.

Final focused results:76 Dread tests/subcases plus the shared cancellation case
pass;29 database quest/reward cases pass, including38889. The actual cancellation
test checks every hunt F11 write stays `[2]` and all F1/F2 allocation authority
remains byte-equal. The narrowly leased shared cancellation assertion preserves
all state and the complete old pending prefix, allowing only exact Dread
`encounter.activate/music/intro` with its real event identity/emission envelope.

`controls-validation-v2.json.gz` uses the same nonasserting export driver under
intake script/definition and final source. Three independent damaging controls
fail: premature scene-only arena music, restored global pending fence, and
surviving-scout Restart. Final source was restored byte-for-byte. The original
control run is retained: removing a proposed ordinary-error exception also
passed, disproving that exception's necessity. The wrapper remains strict.
The pending-delivery error came after durable dispatch during drain, not from
the ordinary adapter. No analogous Fist defect is claimed.

Audio preparation verified71 payloads,15 banks,44 decoded stream tags,43 unique
WAVs (one source alias). Independent bank-local Event→ActionPlay→Sound→sourceID
paths qualify11 voice paths; a non-Play SetSwitch negative is retained. The
385-observation ledger has17 supported assets:14 voice observations across the
two videos,3 primary-recording music observations. Trusted coverage uses the
CLI's required JSON list. An earlier envelope-shaped input remained safely
unknown and is retained with a separate correction receipt.

The final qualified evaluation improves12→14 compatible voice observations by
adding landing VO twice. Missing compatible outputs2→0. All three supported F11
observations remain `unknown_runtime_controller_semantics`;368 unresolved
identity rows remain unscored. No F11 acoustic grade or video-to-driver timing
score is claimed. No-match never justifies deleting existing speech or music.

## Receipts and remaining limits

`final-tested-source-hashes.json` pins owned changes, two narrowly leased shared
files, coherent released dependencies, unchanged regressions and actual tools;
`validation.json` records exact checks. `final-artifact-manifest.json` hashes this
durable report set. Bulk media, decoded WAVs and extracted source stay on the NAS
paths in the receipts. The accepted source will be archived and restore-verified
before owned regenerable scratch cleanup, in a separate receipt after acceptance.

Remaining native boundaries include exact original callback/timing, weak second
recording music identity, unjoined State556 producer, ambient/summoned population
quantities, exact scout default and race failure alternatives, complete native
combat/interaction trace and rendered ending audibility. Patrol unlock and the
later Cayde hand-in remain the existing investment/quest policy, not new retail
validation. No timer, world/ambient kill gate, variant expansion or new reward
policy is inferred from these gaps.
