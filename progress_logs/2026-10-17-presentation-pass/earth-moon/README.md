# Earth/Moon presentation implementation — 2026-10-17

Offline implementation at baseline `4e7477728ec64e38763280a72814762070f498fe`.
The 13 ordinary PS3 1.24 activities and 71 narrative/event groups from
[the prior audit](../../2026-10-17-dialogue-darkness-audit/earth-moon-story/activities.json)
were reviewed again for speech/subtitles, music, environmental effects, actor
animation and movie handoffs. This is source/behavior validation; no new audio or
native gameplay acceptance is claimed.

The implementation adds 45 event-to-sequence policies to the nine later
activities and nine earned outro stingers, starts Restoration's previously unissued landing narration, moves
Dark Within's motion-ahead warning from startup to its earned post-door crossing,
and removes the tutorial loot-cache remark from the unrelated Khvostov grant.
The cache's own producer remains unresolved. No complete transcript, media or
installed resource bodies are retained here.

## Installed evidence and event policy

The independent compact
[source fixture](../../../v2/internal/bap/testdata/earth-moon-presentation-source.json)
joins scoped controller/configuration, sequence entity, event component,
`808007aa` primary audio action, English bank and subtitle hash. It retains
source hashes and the original trigger/action timeline without subtitle text.
The [asset closure](../assets/README.md) supplies the complete shared metadata.
The [full binding review](full-binding-review.json) checks every F5 in all 13
catalogs, rather than just the audit's sample/core registry. All resolved speech
outside those core registries belongs to `pf_event_` / `pf_patrol_` prefabs;
these are not extra campaign narration. Counts are controller inventories,
never a spoken-line denominator.

The mission's existing admitted pickup/interaction/cohort/terminal predicates
issue named presentation intents through `AuthoredStrikeCommon.presentation`.
Shared persistence and source-scene publication guards own duplication,
replacement and retired-scene cancellation. The exact original server scheduling
predicate is not recovered merely by selecting a sensible earned mission event;
these are explicit preservation policies grounded in the installed line and
retail beat. The asset retains its own internal delay, random/alternate branches
and multiple lines. No per-line timers or global voice priority queue were added.

For example Fist's installed four sequences retain delays 2/0/4/1 seconds for
landing, Blast-to-Refinery, post-Blade travel and Sardon defeat. Wakening's
crystal instruction is the exact installed `9eb27782` action under sequence
`80d569ca`; only the trusted four-Waker cohort releases it. Kranox destruction
alone cannot announce a recovered World's Grave key. Three distinct qualified
Last Array pickup serials select the three different installed remarks.

All owned narration remains stopped in the actual cold adapter constructor.
Ordinary scene refresh preserves existing authority. The once-only narrative
journal is activity-scoped, not a per-player heard-history service. Cancellation
of an obsolete pending cue does not manufacture a successful write or an audible
line. The ordinary completion path keeps its existing receipt-based 30-second
countdown; the new outro assets fit inside that interval, but actual audible
handoff/timing still needs targeted native observation.

## Per-activity review

| Activity | Implemented in this pass | Existing automatic/issued mechanisms reviewed | Remaining limits |
| --- | --- | --- | --- |
| A Guardian Rises | Remove loot-cache speech from first rifle grant | Existing Wall/weapon/Divide/ship F5; lights, drones, Fallen sequences, Ghost F40; owned opening/escape F6 | Actual cache producer, delay warnings, overlapping existing cue timing and exact audio acceptance |
| Restoration | Exact landing speech at opening objective | Existing crash/network/Dock/Archon F5; crash flare, scan devices, Archon native actor presentation | Existing multiple-cue timing/alternative paths and final drive audio need listening |
| The Dark Within | Motion-ahead warning on earned opened-gate crossing | Ghost deployment/device motion, Hive reveal and encounter F5, existing music parameters | Three other startup travel cues still need their exact route producers; Wizard warning and timing not newly claimed |
| The Warmind | Existing supported paths preserved | Sparrow/amplifier/terminal speech; endpoint-specific cage/scan motion; pipe door; wave music updates and final Rasputin cue | Hardware59104 early music argument1 has no qualified exact predicate; no guessed timer/guard clear |
| The Last Array | Landing, Lunar travel, recovery search, three real pickup remarks, station arrival, controls, deployment, defense clear guidance and final return narration | Existing real pickup/terminal/finish producer and door motion | Array deployment animation, ships, activation sub-lines and exact music parameters need further joins |
| The Dark Beyond | Accelerator and camp scan results, earned post-gate Ghost detection, final Ghost narration | Existing intro/dead-Guardian F6 ownership and gate/actor mechanics | Movie-embedded vs separate Hive warning, intermediate travel/Pike comments and music scheduling |
| The World's Grave | Paired key result, actual Grave arrival, console warning and earned defense outro | Real key producer and Kranox terminal remain distinct; native enemies/console objects | Intermediate navigation lines and library/music animation timing |
| The Sword of Crota | Banuk result, earned Sword prompt, actual owned relic equip, final prince narration | Native relic weapon/glow and actor attack/death presentation | Prince-arrival warning and travel lines need distinct supported producers; no duplicated native sword animation |
| Chamber of Night | First/second scan remarks in either endpoint order, earned shard identification, final shard narration | Existing Stranger contact F6 lifecycle; witches/Ogre/objects | Broken-signal preface and descent cues, precise shard lift/free VFX |
| Shrine of Oryx | Baron result, Shrine approach, Ghost prompt/deployment, Sardok-to-core instruction and actual core outro | Native core damage/death/explosion paths and actor presentation; existing device gates | Intro/travel roar, music parameter schedule, actual audio/VFX timing |
| Fist of Crota | Blast landing, Refinery transition, post-Blade caution and actual Sardon outro | Native Blade sword/death, Sardon attacks and Dark Burden holder | Omnigul retreat presentation and arena music value/schedule; no synthetic sword pickup |
| Siege of the Warmind | Earned door-open guidance, hall-clear controls instruction, real console activation, first current live Omnigul warning and Might outro | Existing bunker/vault motion; native actor attacks/teleport and Watcher effects | Classical-music start/value, separate entry warning and lighting sound schedule |
| The Wakening | Earned Ogre-to-Waker warning, trusted Wakers-to-crystal instruction and actual Soul outro | Soul native projectile/attack/death presentation; gates and authored actors | Travel urgency/roars, intermediate Waker remarks and music value/schedule |

The nine finale stingers use exact empty-choice controllers: Earth `80cc3ca1`
and Moon `80d56a10`. Their event graphs share the captured Earth audio resource
`80ac2a1f`; native default submission skips an unnamed slot rather than
manufacturing a music mask. Their declared duration is 30 seconds. The
[parameter joins](../assets/controller-parameter-joins.json) preserve all nine
empty controller tables. [Finale timeline extents](finale-timelines.json) are 11.507–17.747 seconds
for the selected speech, including retained trigger delay. The final dialogue
plus stinger is sent before the
existing completion command, with no new delay or playback acknowledgment.

Music was specifically inspected: `inputs=[]` in an event component does not
prove an argument-free audio action. The arena music candidates carry the named
`a26a34dd` parameter, whose mission-specific scheduling/value is not inferred
from a sequence name. The existing early Earth capture-backed values remain in
place. Source-reconstructed activation is separate from native AI, weapon,
object, animation, ambience and movie producers; no broad scene-entry start or
extra camera handoff was introduced.

## Retail references and limits

Every activity's [prior reference catalog](../../2026-10-17-dialogue-darkness-audit/earth-moon-story/activities.json)
was reused and all 13 D1 Ishtar transcripts were reopened. The linked recordings
span 2015–2016 and establish spoken beats, not exact installed trigger volumes.
The corresponding contemporary Prima guides were reused, with Fist, Siege,
Wakening and Shrine reopened to cross-check interaction/terminal order. The
installed English banks independently include lines omitted in those recordings;
a missing transcript sentence was not treated as a missing installed cue.

Representative video references recovered from the transcript embeds are
[Shrine](https://www.youtube.com/watch?v=_EMxzwhLvOY),
[Fist](https://www.youtube.com/watch?v=X6nVL6vPUlc),
[Siege](https://www.youtube.com/watch?v=1mgd_gLulFU) and
[Wakening](https://www.youtube.com/watch?v=oaEOh9PoTWU).
The video fetch was throttled; no newly observed segment timing is claimed.
Transcript event sections, installed action IDs and original authored delay
fields supply the implemented joins. D2, localization, public events, Taken
alternatives and unqualified quest variants are not silently substituted.

## Checks and next native boundary

Focused `TestEarthMoon` passes for `v2/internal/game` and `v2/internal/bap` on the
owned a3950x scratch checkout. It verifies the exact installed speech/action
join, real cold stopped authority, wrong command-type rejection, real distinct
pickup and scan milestones, stale scope controls, paired key proof, current live
actor warning, trusted Waker cohort, actual Sardon terminal and reconnect
suppression. Existing shared tests own full/partial write retry, marker age,
source crossing, replacement and cue retirement. The broader activity suites
and final check receipt are recorded in [checks.json](checks.json).

No emulator was booted by this lane. Narrow native checks are the new
Restoration landing sequence and a representative earned pickup/instruction,
with dedicated game-audio recording configured before boot. Actual subtitle,
line identity, timing, camera handoff and audible interruption require that
observation; F5 delivery or screenshots alone do not prove them.

## October18 correction from original retail captures

The following-day independent input/F5 review disproved two changes above:
Dark Within's motion-warning controller belongs to the original startup batch,
and Guardian's rifle-followup batch does start the paired cache-text controller.
Both original controller commands are restored. Subtitle meaning alone did not
justify moving/removing an armed controller or prove its actual audible branch.
See the [dated capture review](../../2026-10-18-retail-presentation-captures/earth-moon/README.md)
for original frame/clock anchors, the qualified Wizard-warning volume and the
remaining Warmind/Guardian timing boundaries.
