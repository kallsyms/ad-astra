# Sword of Crota — second offline reconstruction pass

Ordinary 175/dd37b121 only. This pass fixes a retained counter inconsistency:
after all three earned Prince deaths, the existing objective now retains 3/3
instead of 2/3. A progress-only F32 delta preserves its active or retired phase,
waypoints and existing completion/reward ordering. Practice, Prince staging,
legacy migration, populations, VO and music policy are unchanged.

This is a consistency correction, **not evidence that retail visibly displays
a 3/3 frame**. The new sampled footage retires the HUD rapidly after the last
kill. No RPCS3, commit or push occurred. Status: offline complete, pending root
review. The [prior story report and closure](../../2026-10-22-story-av-pass/sword-crota/analysis.md)
remain the accepted practice/staging and legacy-policy contract.

## Questions and new evidence

[hypotheses.json](hypotheses.json) freezes four questions before implementation.
[evidence-review.json](evidence-review.json) records refreshed Prima/Ishtar
sources and 80 new deterministic samples across four bounded windows. The exact
[frame/contact manifests](reviewed-frames.json.gz) retain hashes and NAS access.
Both original full recordings and their matches were reused; no download,
whole-mission extraction or fingerprint rescan was performed.

| Question | Outcome |
| --- | --- |
| Does practice need another HUD objective? | Rejected. Both primary 1572–1644 and secondary 642–750 show Kill Swarm Princes / 0 of 3 during practice. Retain the existing objective from pickup. |
| Does the final earned death leave 2/3 retained? | Confirmed through the actual registered writer. Prince entry refreshes 0, 1, 2; the third death has no successor entry to update 3. Correct only that retained progress. |
| Do earlier climax choices have a better discriminator? | No. New boundary context keeps the independently matched third-Prince 16 branch compatible, but does not recover earlier 2/4/8 command timing or native State. Existing inferred anchors remain. |
| Is more enemy/VO staging justified? | No new source-qualified omission or callback. Practice→Princes and automatic completion with surviving adds are corroborated. Do not turn alternate candidates, public Taken activity or Wizard performance into new demand/audio. |

The source catalogue independently identifies `bd2ad5ae:F32:21`, the installed
Prince objective. [source-counter-binding.json](source-counter-binding.json)
pins that registration and existing independent actor contract. Required 3 is the
existing explicit preservation policy, supported by three distinct source Prince
pairs and the guides. The original retail progress-arithmetic callback remains
unrecovered.

The prior full 305-row population inventory and 34-F5/one-F40 serving inventory
remain intact. Twelve normal F1 groups and five directly owned fixed actors
remain distinct from ten parent-managed residents, 23 unresolved normal F1,
88 private alternate rows and 167 public rows. There is no new F6/F11 producer.
Music keeps native masks, source predicates, retained age and the authored
secondary ending/Stop 20s. No Sword-specific 25-tick landing interval was inferred
from another mission's capture.

## Implementation and runtime checks

The mission-local count accessor reads already earned `clearedActors`.
Only completed cleanup with all three earned Prince deaths emits
`PlayerObjectiveState{OmitPhase:true, Completed:3}`. A checkpoint reset does not
receive that delta. Existing Required, phase and other objective fields remain
under their existing owners; the update does not activate a retired objective
or republish a Playing lifetime.

New tests run the registered script, actual projector, committed publication
and a successful selected refresh writer. They retain complete encoded F32
records and verify 0→1→2→3 from current terminals, no future-Prince credit,
active/explicitly retired objective preservation, empty completion/reward outbox
and normal Countdown→Results. Combat stimuli are admitted decoder-boundary
premises, not a new retail packet replay or native gameplay pass.

| Comparison/control | Result |
| --- | --- |
| Immutable baseline plus new test | Both active and already-retired cases fail at retained 2/3 after the third qualified death. |
| Corrected candidate | Both reach 3/3 and preserve the selected phase. |
| Force phase 3 with the counter | Active case passes; already-retired case fails, independently catching reactivation. |
| Focused mission/presentation/checkpoint/reward suite | 156 cases / 33 top-level pass, zero failures. |
| Final restored counter/legacy checks and plain server build | Recorded in [validation.json](validation.json). |

The frozen runtime driver and trusted v3 audio oracle were unchanged. Gameplay
steps and 126 F5 emission identities remain identical; both
[before](before-audio-evaluation.json.gz) and
[after](after-audio-evaluation.json.gz) retain seven compatible/zero missing,
one unresolved action role, one excluded landing and 213 weak observations.
These audio counts do not measure the counter correction or audible timing.

## Handoff and limits

[objective-writer-comparison.json](objective-writer-comparison.json) preserves
the complete relevant before/after authorities.
[Source pins](final-source-pins.json), [exact patch](changes.patch) and the
[changed-file bundle](changed-files.tar.gz) reproduce the tested tree over the
immutable baseline. Only the mission Go file and new focused test differ.
No shared runtime file or whole-repository archive was created. The two exact
leased Sword notes have a separate [documentation patch](docs.patch) and
[pins](docs-pins.json); their historical native limits remain explicit.

Retail 3/3 visibility, exact spawn census, omitted entrance guards, native Wizard
performance, earlier music choices/State and exact VO callback timing remain
qualified gaps. Prior custom-server Banuk/actor capture fixtures continue to
check ingress/lifecycle; they do not prove retail choreography. Existing earned
practice/Prince migration and native gameplay evidence retain their original
scope. No emulator/server/assist was started; scratch is retained for review.

Lesson: a final encounter can complete correctly while its last retained HUD
counter still reflects the prior stage. Check the actual terminal writer state,
then update progress without reactivating presentation or changing phase order.
