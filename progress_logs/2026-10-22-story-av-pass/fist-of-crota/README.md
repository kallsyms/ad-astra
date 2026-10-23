# Fist of Crota ordinary204 — combined offline reconstruction

This pass corrects ritual admission, the later tunnel warning and retained
mission music. It preserves the qualified Blade/Sardon lifetime terminals,
native sword producer, ordinary selection, finite squad categories, optional
Omnigul bypass, completion/reward policy and existing unmatched outro.

The installed contract is scenario `80cb8036` (`quest_bonzo_dlc01`), ordinary
node204, activity `cf0e39ac`, checksums `4db96993/e354f1ea`, and installed level10.
Original2014 guides/recordings describe level24; they corroborate encounter
ordering, not byte-exact1.24 counts, difficulty or callbacks. Heroic205 is not
silently admitted as this ordinary mission.

## Reviewed evidence

The full [IGN Guides recording](https://www.youtube.com/watch?v=MpdMuswhCN4)
(655s, uploaded2014-12-10) was reviewed through complete15s frame sampling,
then dense ritual, Blast, tunnel, approach and terminal windows. It is solo and
shows level24 enemies, but lacks the selected mission menu. The independent
[SelectButton recording](https://www.youtube.com/watch?v=zEhQK8G1PeE)
(442s, uploaded2014-12-11) received the same full survey plus dense ritual,
tunnel and boss windows. Its three-player/harder selection is a deliberate
scope limitation: its order is useful; its populations and elapsed times are
not ordinary204 ground truth. This is sampled visual review plus full-PCM
fingerprint analysis, not a claim of continuous real-time watching/listening.

The [SelectButton source page](https://selectbutton.com/videos/destiny-the-dark-below-the-fist-of-crota-walkthrough/),
[Prima guide](https://primagames.com/news/destiny-dark-below-fist-crota-siege-warmind-and-wakening-quests),
[Gamer Guides mission](https://www.gamerguides.com/destiny/guide/dlc-the-dark-below/missions/fist-of-crota),
and [CheatCC walkthrough](https://www.cheatcc.com/guides/destiny-guide-walkthrough/expansion-i-the-dark-below-26/story-01-fist-of-crota/)
were compared. The [Ishtar transcript](https://www.ishtar-collective.net/transcripts/fist-of-crota)
was used for identity/context; its97s embedded clip `X6nVL6vPUlc` was metadata
only, and is not counted as a reviewed complete playthrough.

The existing October11 custom-server native acceptance covers cold admission,
real ritual kills, the Blade's native dropped sword and Square pickup/swing,
ordinary travel, qualified Sardon death, Results and Orbit. It remains useful
implementation evidence under `notes/fist-of-crota-mission.md`; it is not an
original retail204 input capture. No RPCS3 or new native gameplay trial ran here.

All bulk media/PCM/frames/packages/XML stay on a3950x under
`/mnt/nas/srv/tmp/d1-story-av-20261022/{media,assets}/fist-of-crota/`.
`recordings-receipt.json` pins source metadata/media and frame-window hashes.
The primary and secondary full-query match reports retain every weak/null
candidate. The matching pipeline is the existing `audio_landmark_match.py`,
audfprint density60, verified vgmstream WAVs and retained shuffled-time controls.

## Event and spatial reconstruction

| Event | IGN source seconds | SelectButton source seconds | Production judgement |
|---|---:|---:|---|
| Blast optional wizard encounter |45–290, dense176–236 |90–230 | Existing optional passage retained; exact Omnigul retreat is unresolved. |
| Ritual announcement / approach |313–320 |236–240 | An authored local occupancy monitor is a useful earned alternative to quota exhaustion. |
| Blade first visible |324–326 |252–256 | First sighting is later than ritual admission; no fitted delay is added. |
| Nearby Acolyte survives with Blade |328–330 | Off-camera teammates limit inference | Exact Acolyte cohort is uncertain; full clear is retained as a sufficient fallback, not the only route. |
| Native sword / passage combat |~350–420 |~270–310 | Existing sword and five finite passage cohorts retained. |
| Tunnel warning waveform |431.682–440.390 |311.310–320.273 | Move off Blade death to current-earned travel into the Grottos; retain native4s delay. |
| Grotto area title / approach |448–468 |320–328 | Area-title time does not establish BAP Current time. |
| Bonzo branch1 waveform |442.387–467.557 | No strong independent music peak | Earned Grotto approach allows choice1; exact audible onset remains unknown. |
| Actual boss engagement / Dark Burden |By472 |By332 | Existing armed `pt_intro` activation allows base1+conditional2. |
| Sardon terminal / ending voice |~608–613 /611.683–621.946 |~374 /374.770–385.057 | Qualified current-life terminal invokes authored secondary music release and preserves final VO. |

`478ee338:28:19`, config `80cc0538`, names local volume
`478ee338:58:42` through the complete reference at config offset420. It is
different from whole-scene `pm_refinery` (`F28:17`). The local AABB spans
`[0.169,-198.440,-0.528]` to `[38.818,-161.716,12.288]` and encloses the three
ritual placements and Blade placement. The new source fixture retains complete
hashed monitor/volume bytes and the independent reference join. The native
spawner `F4:13`/entity `80cc3326` still owns its authored local FX graph. Its
recovered component delays do not establish a server Blade-spawn timer.

Passage candidates are spatially distinct: wave01 is near y−138; wave02 spans
y−108..−134; wave03 spans y−81..−123; wave04/05 lie near y−98/−105. Authored
`pt_ramp`, `pt_ramp_1`, `pt_ramp_2` and `pt_knights` are plausible demand
boundaries. The recordings show later groups only as the camera advances, but
do not distinguish early native allocation/AI movement from staged demand.
Consequently this pass does not invent new wave-clear or traversal gates for
those five squads. The mission's similarly named `pt_grotto_start` lives in
map11, not accepted Refinery map19, so it is not added as an unreachable gate.

The complete493-row population roster is categorized in
`population-inventory.json.gz`:20 used,89 ambient-source,64 variant-only,
320 unresolved. Ambient describes source scope, not proven automatic playback
or automatic population. Nested Crota Thrall prefab groups remain unresolved
native-prefab candidates; they are not all enabled. All families were enumerated
independently of names: the selected primary catalogue has15 F5 and no F11.
`producer-inventory.json` also records the two objective-owned wrappers and six
Blast/nested-spawn SFX sequences; no duplicate server sequence is invented for
their unresolved native dispatch. The two objective wrappers have null
resource words (`ffffffff`) at offset472 of configs `80cc05e3/e4`; their retained
hash/word receipt rules out them reaching the new Intro resource in this source.
The separate full fallback graph contains
public/world/other-variant content and is not flattened into the ordinary owner.

## Implemented policy

1. A fresh positive report from the exact ritual-local monitor can release
   Blade without fabricating Acolyte exhaustion. Full current finite quota
   exhaustion remains a sufficient alternative. The monitor requires the owned
   Started Refinery scene, settled load/publication, accepted C06 epoch/sequence
   and fields, current echoed authority challenge, and the ritual phase. The
   existing committed-publication helper selects written monitor authority;
   a prepared but withheld monitor cannot qualify, while unrelated pending
   voice publication does not become a gameplay prerequisite.
   The existing positive actor witness + owned terminal + later zero/retirement
   conditions still own the Blade's defeat and native sword progression.
2. The matched tunnel warning is earned at the current Blade terminal and held
   pending until Grottos admission. Old progress without a pending occurrence
   cannot invent historic speech. Duplicates/observer restart do not replay it;
   failed output retains the ordinary runtime outbox ownership. A late Refinery
   volume remains the strongest alternate original producer.
3. Fresh first Blast admission starts `da7309d3:5:4` intro choice1. Departure
   retires this finite introduction; returning to Blast or restoring a legacy
   snapshot does not replay it. Earned Grotto approach starts Bonzo (`F5:5`)
   with mask1; actual armed boss activation updates the same controller to3,
   allowing authored conditional choice2 while keeping1 as native fallback.
   The parameter-only update retains StartTick. No bit4 is invented.
4. Qualified terminal/departure and accepted retry release Bonzo. Proposed
   modern wipe cancellation retains its active age. A legacy interruption that
   already stopped it resumes the current selection after a qualified same-
   encounter cancellation/respawn; stale or duplicate respawns do not restart.
   Accepted retry publishes stop and the next start in distinct increasing
   native S05 application headers. Temporary empty observer state does not stop
   music. Same-activity primary replacement transfers the existing typed music
   authority to the new constructor, preserving selection and age.

Intro bank `81656e11` secondary is a native Stop_E_O with70s delay/5s transition.
Bonzo descriptor `80cc0602`, bank `80cc0604`, primary `186f0414` plays the music
tree and sets State `d72f1b3f=6277173e`; secondary `d4e12908` selects Switch
`a26a34dd=2f056c5d`, authors Stop_E_O after30s and resets the shared State.
Those delays are client-owned. The server does not fit their duration or claim
immediate silence at marker255. The existing outro bank `80ac2625` has two empty
events; its existing dispatch is preserved without an invented audible ending.
The other State `556e3739` producer and exact conditional eligibility remain
unrecovered.

## Runtime checks and limits

The focused permanent tests execute registered JavaScript, source adapters,
typed effects and the real selected writer. The occupancy and boss approach use
encoded C06/C12; fixed-actor terminal tests explicitly translate the existing
decoder boundary and source identity, rather than claiming an original input
capture. The full ordinary driver reaches Results and preserves one completion
and one Results command. Existing native-sword, cold-start, finite-cohort,
checkpoint, stale-life and completion-XP tests remain in the focused cohort.

Before the final recovery review,23 top-level/68 total cases passed. That exact
production/test snapshot and receipt remain archived as
`pre-recovery-source-receipt.json`; the three presentation controls use that
snapshot. The review then reproduced a new-branch defect: restoring Blade with
live ritual Acolytes requested a fresh F1 generation. The narrow recovery
consumer preserves published generation/seed and native partial consumption,
while cold authority still allocates. It applies only to this newly introduced
active-Acolyte restoration branch; cleared zero demand does not opt in. Final
source/check receipts identify the completed recovery check separately. Final
checks pass24 top-level/69 total cases; the actual retained cohort remains
generation1→1 with partial depletion `[1,0,0]`, and cold reconstruction allocates.
The final ordinary runtime JSON is exactly equal to the pre-recovery normal
route. `final-recovery-focused.log.gz` and `tested-source-hashes.json` pin this
completed source rather than the earlier68-case snapshot.

The immutable intake script, a music-removal control and an early-tunnel control
run the identical driver and test expectations. `controls-validation.json` and
the final source receipt record exact commands, outcomes and source hashes.
Four direct VO primary Event→Play→Sound→sourceID paths are independently audited
against raw bank offsets in `audit-voice-paths.py`/`voice-primary-paths.json`.
Music action roles remain conservative in generic feedback. Synthetic step
clocks are never graded against video time; waveform support does not prove
native eligibility, a causal callback or audible gameplay acceptance.

The frozen audio ledger has200 observations:9 reviewed supported identities,
191 weak/unmatched/unreviewed candidates. Both intake and final retain eight
qualified VO controller compatibilities. Final music adds one possible source
binding, while its action role and two argument/selection comparisons remain
unknown. The unchanged generic grade cannot distinguish early from correctly
earned VO; the independent event-relative runtime assertions and early-warning
control expose that ordering defect. Missing fingerprints do not delete cues.

The first control attempt hit host-root linker space pressure; two subsequent
cache migrations were aborted by the coordinator before producing BAP results.
Those logs/receipts are retained and are not counted as completed controls.
After coordinator cleanup, the completed four-variant run used the warm shared
cache with an owned local Go temp directory. Media/evidence stayed on NAS.

One source-tool defect was independently reproduced: common Switch/value alone
previously joined the Intro controller to Bonzo's bank. Root fixed the shared
tool to require reached descriptor and matching bank hash. The minimal repro is
retained in `cross-bank-join-repro.json`; the raw tree/event facts did not change.

The mission-local monitor adapter consumes only the final accepted observation
of that monitor in one packet. Positive then empty in a single batch does not
admit the ritual; an earlier transient crossing is an explicit coverage limit.
Generic shared F28 ingress freshness remains separate future hardening. Music
restoration covers same-activity retained authority; a cold server restart that
loses that authority cannot reconstruct native elapsed playback age from VM
phase alone.

Omnigul's existing invulnerability/retreat reconstruction is still incomplete.
The guide and video support optional damage/retreat, and source-owned start/leave
volumes are plausible alternatives, but the reviewed evidence does not establish
an exact quantized BODY14 threshold. No `<=11` threshold or fitted timer was
invented. First visible enemy, group allocation, exact ordinary counts, boss add
thresholds and the unexplained ritual admission-to-appearance interval remain
qualified rather than being advertised as complete retail parity.
