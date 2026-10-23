# The Dreadnaught272 — combined offline AV and population pass

The ordinary mission now uses earned source inputs for cave/Hall/Hull populations,
ten additional narrative sequences, two environmental sequences and the installed
F11 music controller. Physical core scans/deaths, the beacon, current Goliath
terminal, owned dustoff retirement, traversal and quest/completion gates remain.
This is an offline reconstruction with explicit timing and variant limits, not a
new RPCS3 or retail gameplay pass.

The exact tested overlay is [final-source-hashes.json](final-source-hashes.json):
61 files. [Focused validation](focused-validation.json) passes53 top-level tests,
163 including subcases, across game/BAP, prior Coming War/Cayde AV and the shared
TTK source cohort. The tested harness remains released `f19f703e…`; root's later
PopulationMark extension was still WIP and is the single recorded integration
variance. Root owns final coherent-tree/full checks. No commit or push occurred.

## Recordings and spatial review

- [A: Shacknews, TKlBlBl3S4Y](https://www.youtube.com/watch?v=TKlBlBl3S4Y),
  2015-09-15,957s, ordinary level28. Platform unconfirmed. Opening film is
  abridged; the playable route and one visible Goliath wipe/retry are covered.
- [B: theRadBrad, w1dgdQORcUs](https://www.youtube.com/watch?v=w1dgdQORcUs),
  2015-09-18,1754s, explicitlyPS4. Its first897s are Cayde's Stash and the
  preceding Hangar film. Dreadnaught film is about900–995s and playable coverage
  about1000–1750s. The prefix is excluded from playable audio grading.

All543 five-second overview frames were viewed:192A and351B, including the
prefix qualification. This is complete sampled timeline coverage, not continuous
playback. [Frame manifest](overview-frame-manifest.json.gz),
[recording hashes/qualification](media-receipt.json) and
[reviewed event intervals](reviews.json) retain the exact scope. Both recordings
show three physical core scans and shooting. Both destroy the white/breech core
first; they reverse the final yellow/passage versus red/wall order. Taken appear
after the first death, rather than on initial Hall entry. Both show Hive/Cabal
combat in Hull Breach before the beacon, then Goliath and a first-person ending
conversation. A has an actual Goliath wipe; no Dreadnaught death is sampled inB.

The independent [Prima walkthrough](https://primagames.com/news/destiny-taken-king-dreadnaught-story-mission)
supports the Nav crossings, three scan/shoot cores, later Taken/Wizards and
Hull/beacon/tank route. The [Ishtar transcript](https://www.ishtar-collective.net/transcripts/the-dreadnaught)
corroborates narrative order; neither is a native callback/timer specification.
[Authored volumes](authored-volumes.json) retain source geometry and transforms.
New bindings use exact F29→F58 joins, including near-platform, cave entry, Hall
view/defend, three core captures, earned core exit, Hull view/investigation.
No volume or coordinate becomes a new gameplay prerequisite.

## Source closure and population policy

The [complete census](presentation-family-inventory-final.json.gz) has56F5,
2F6 and1F11. The [full group inventory](group-inventory-final.json.gz) classifies
all243 unique F1/F2 controllers:13 used,50 unresolved alternative/later groups,
11 transport/fixed-native candidates,23 optional/ambient candidates and146
outside the three owned route contexts. None are silently omitted from review.

| Earned boundary | Population intent | Evidence and limit |
| --- | --- | --- |
| Source cave1 entry | Preserved cave groups3/3/(3+1) | Both recordings cross Nav before combat. Coarse combined cave request retained; finer cave subdivision unresolved. |
| Hall defend kickoff | Source intro group3 | Installed distinct member/template/placement; finite count and policy route reconstructed. |
| First uniquely credited physical core death | Preserved three Taken groups3/3/3 | Strong A/B order; these previously appeared on Hall entry. Core absence or quota consumption cannot substitute. |
| Earned Hull investigate-Cabal input | Two Cabal and two Hive groups3/2/3/2 | Regional ground placements and valid assault AI policies; cutter pilots and fixed intro troopers remain separate. Counts reconstructed. |
| Owned beacon | Existing fixed Goliath/zero-demand parent | Current-generation witness and terminal requirement retained. |

This requests32 finite ground members plus the existing tank. It is not a claim
of32 retail kills. [Selected spatial sources](mission-squad-spatial-final.json.gz)
and [AI routes](route-ai-source-final.json.gz) preserve source members, placements,
selectors and policy rows. Other Wizard/major/summon and later Hull wave choices
remain concrete alternatives; no unexplained video interval becomes a server
wave timer. Public/optional Hall prefabs and transport passengers are not emitted
as ordinary ground cohorts.

Observer recovery uses reviewed `ResumeAllocation`: retain already published
survivor generations, first-allocate cold missing authority, and preserve durable
optional clears. The fixed tank's zero-demand parent also gets its first cold
allocation. A committed retry still owns restart. Pending wipe/cancellation
retains music; committed retry writes an explicit release followed by earned
restoration. No gameplay guard was weakened to admit presentation.

## Presentation and music

Existing narrative core1/2/3 remains. Added F5 indices are0/1/2/3/8/18/19/22/27/28:
fresh playable briefing, orb, vanished bridge, Hall arrival, first core approach,
post-core exit directions, Cabal ship view, beacon/tank exchange, qualified tank
death and owned dustoff retirement. Source rows and extraction provenance are in
[shared-map-entries.json](shared-map-entries.json). All46 prior TTK fixture rows
and the complete prior map reconstruct byte-for-byte to the accepted Cayde hashes;
only these ten rows and the cohort count46→56 changed.

Zavala's ending27 uses current qualified Goliath death. Cayde's ending28 uses
owned dustoff retirement, **later than the roughly13s spacing heard in the
recordings**. No fitted delay or independent VO FIFO was invented. Dustoff's
hash06545404 joins81271141 and entity roots81271161/162. Their complete direct
component lists contain no80800610 event component or exact ending identity.
This supports a separate reconstructed producer; deeper animation behavior is
not proved audio-free. [Ownership review](native-presentation-owner-review.json)
retains the bounded proof. Native film skipping can change the spacing.

Environmental `9e7d3c02:5:61 core_destroyed_sequence` uses markers0/1/2 for the
three unique physical credits; repeated marker0 would retain the first play.
Only the third acoustic occurrence is positively matched, so the repeated rule
is source/mechanical inference. `0c6ea3a4:5:40 cabal_alarm_sequence` follows the
owned beacon. The native core object's four different audio banks lack this
core-destroyed media ID; the beacon's direct entity has no event component.
Indirect native audio dispatch is not universally decoded.

F11 identity is `5476e5b1:11:30 music`, config8127111d, descriptor8127115f,
bank81271163. One complete argument word declares bits0–9/mask1023. The native
active-State mask1007 is a **classification**, not an eligibility mask: bit16
still selects its ending branch while requesting inactive State. Predicates for
bits32/64 are source F58:32/31 and remain native/client-owned. All choices retain
the same descriptor handle; no server playback clock exists.

| Reconstructed event | Complete allowed mask |
| --- | --- |
| First fresh playable admission | 1 |
| Source orb/near-platform entry | 2 |
| First / second current physical core death | 4 /8 |
| Third current physical death | 112 =16+32+64 |
| Legacy/later all-core re-entry | 96 =32+64, without historical finite16 |
| Owned beacon / qualified live Goliath | 128 /256 |
| Qualified Goliath death / owned dustoff retirement or committed departure | 512 /0 |

These are evidence-ranked event policies. Music fingerprints are weak; they do
not uniquely identify the selected branches. The separate bank State556e3739
producer remains unresolved. [Raw branch map](branch-media-map.json.gz),
[independent bank verification](f11-bank-verified.json),
[source metadata](f11-controller-integrated.json) and raw test fixture retain
all branches, transitions and predicates. Native24s/45s structure is not a
server delay or audible-onset proof. No competing legacy F5 music owner was added.

## Actual behavior and feedback

The unchanged [registered contract driver](../../../v2/internal/bap/the_dreadnaught_av_runtime_test.go)
ran before and after through the real mission definition/adapters. Step clocks
are deliberately unregistered to either video. Separate joined tests exercise
actual encoded F29 C12, F4 bound-core getters, F63 scans, current Goliath getter,
selected writer/refresh, F6 Current/load/Started/Retired and completion drain.
The Goliath terminal itself remains an explicitly source/member-qualified
contract event; this pass did not create a new native terminal recording.
Population assertions inspect successful writer/retained authority and independent
source rows, not the later unreleased raw-population recorder.

- [Audio feedback/control receipt](before-after-control-receipt.json):4→27 of28
  supported observations have compatible output. Removing the ten new VO and
  two environmental calls restores exactly4. The independent early-Taken mutant
  fails the Hall-entry-before-core-death invariant.
- [Identity summary](controller-identity-summary.json):15 unique F5 controllers
  are emitted,14 with supported matches. Shared shield8/9 and alarm aliases are
  retained as competing candidates, not extra emitted identities. Existing core3
  narration remains preserved despite no qualified fingerprint.
- [Full original peaks/nulls](raw-audio-matches.json.gz),
  [frozen reviewed ledger](reviewed-audio-ledger.json.gz) and
  [null screen](null-screen-receipt.json) preserve529 unresolved observations.
  Each positive exceeds its shuffled-time control. These controls are not
  calibrated false-positive probabilities. F11 is separate and ungraded.
- Current/unpublished/unstarted/foreign-selection/stale-load/pending-load and
  prepared-but-unwritten trigger negatives pass. No mission-specific readiness
  wrapper was added. Cold/retained survivors and tank parent stay generation1;
  duplicate input does not allocate another cohort.
- Ending28 survives Results at the same age. Replayed retirement does not start
  it again. Foreign retirement cannot complete the mission. Existing scan/core,
  traversal, checkpoint, owned quest38916→38917/history936 and no-invented-reward
  cases pass with prior Coming War/Cayde controls.

Remaining supported missing output is index25 ammo-crate advice, including A's
retry. A reasonable future producer is qualified current crate availability
after the ship arrives. Heavy-cache allocation/transport ownership and its
separation from the long beacon exchange are not closed here; immediate
co-dispatch or a footage-fitted delay would obscure that concrete gap. Other
unsupported/optional speech and wave alternatives are classified in the full
inventories and [hypotheses](hypotheses.json).

## Reproduction and provenance

Use [focused-validation.json](focused-validation.json) for the exact remote
command/environment and [shared-lease-closure.json](shared-lease-closure.json) for
shared paths/hashes. Source66tags/8compressed blocks and audio158payload tags/
346blocks verify without issues. Audio preparation parses44banks without parser
anomalies and decodes70stream tags to64unique WAVs. Direct primary Event→Play→
Sound→media paths are independently checked against raw BE offsets for47joins;
[bank review](voice-bank-review.json) and
[audio receipt](audio-receipt.json.gz) retain hashes and dependency provenance.
No full subtitle text, banks or recordings are tracked.

Bulk media/assets remain under the a3950x NAS story root; the exact own source is
`/tmp/d1-story-av-20261022/the-dreadnaught/source`. Report-only `.py.txt` helpers
retain acquisition/review/export/control shapes. Earlier failed fixture attempts
and extraction/build logs remain on NAS; none count as acceptance. The final
writer fixture was corrected to follow normal feedback commitment, cinematic
observation and drain order; production admission/completion was preserved.
