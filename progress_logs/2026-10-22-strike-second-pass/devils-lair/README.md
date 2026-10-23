# Devil's Lair second combined pass — 2026-10-22

This pass fixes lost Refinery object acknowledgements during unrelated pending
output. It changes no population totals, encounter gates, VO or music policy.
An initially proposed `s01_xx70` addition was rejected after a minimally spaced
writer trial exposed a sequencing conflict with the preceding finite speech.
No RPCS3, Ghidra, commit or push was used.

The source is the frozen story-pass integration tree copied to the exclusive
`a3950x:/tmp/d1-strike-second-pass-20261022/devils-lair/source` namespace. Intake
hashes and prior validation are pinned in `intake-hashes.json`. The final
production delta is `devils_lair_objectives.go`; the accompanying owned audio
tests preserve the old capture fixtures and exercise the new admission path.
`devils_lair_effect_commands.go` is restored exactly to intake. The script and
all population builders remain unchanged.

## Findings and decisions

| Question | Result | Evidence and decision |
| --- | --- | --- |
| Does pending output lose current object proof? | **New defect, fixed.** | Original5178 object ACK is admitted after whole-written5176 retirement. A failed unrelated primary write makes the old common `MissionPublishing` fence silently discard it. The Lair-owned wrapper now uses existing `missionAdmittedPlayerReady`, exact selection/load/scene, the core's committed input receipt, and each object's whole-written generation. Squad admission and Dark Within/Warmind paths retain their rules. |
| Is immediate mesh ACK a suitable xx70 producer? | **Rejected candidate.** | Native5174 starts xx60 at6694; native5187 starts xx70 at6744:5s later. Source xx60 duration is3.768s. The original ACK arrives only0.798s after xx60 publication. The minimally spaced actual projector/ACK trial starts them at10000/10001, exposing premature coactivation. No fitted delay, speech FIFO or invented callback was added. |
| Is the short line actually xx70? | **New identification/corroboration; no activation claim.** | Primary64–65s and independent secondary392–393s display `I'll work faster.` after xx60, with mesh1/3 still visible. The17-character UTF-8 text hashes exactly to installed subtitle `eb3539f9`, SHA256 `0be9be42…ac216`, in component80cb9e00. The original5187 full S05 independently names F5:16. Existing waveform support is only one landmark, equal to the null diagnostic; it was not promoted. |
| Are positive F2 actors hidden by squad coverage? | **Corroborated, no new ordinary enable.** | Complete scoped private source groups0/2 roster:66F1 and13F2. All eight zero-demand-parent Refinery Shanks, the major Captain, Walker actors and Sepiks are separately activated in current policy;12F2 capabilities exist. The unused Sepiks dropship pilot and optional Shank/anti-cheese rows still lack an ordinary route/task schedule. Source alternatives are not enemy counts. Public group1 remains separate; other private-map group1 admission is unresolved and receives no coverage credit. |
| Are local/film/Results producers or recovery policies missing? | **No supported new producer or allocation change.** | Full selected catalog was checked across F5/F6/F11/F40. Scoped four-map inventory has307F5 occurrences,121distinct identities,70private-group identities; F6/F11/F40 are absent. The six local phase02 sequences have subtitle-only actions with null audio references. Lair's legacy replacement transfers authority and does not replay encounter allocation effects, so a generic `ResumeAllocation` rewrite is unwarranted. |

The original conservative subwaves still wait for clears where native captures
show overlap. Neither reviewed guide supplies numeric installed-controller
scheduling: the [2014 CheatCC account](https://www.cheatcc.com/guides/destiny-guide-walkthrough/area-01-earth-26/strike-01-the-devil-s-lair/)
and [Gamer Guides walkthrough](https://www.gamerguides.com/destiny/guide/walkthrough/earth/the-devils-lair)
corroborate the three layers, replenishing Walker pressure, guards before
vulnerable Sepiks, and later adds. Their approximate Shank counts and transport
warnings do not justify altering the installed fixed-actor inventory or enabling
an unqualified transport. Sepiks teleporting and exact reinforcement recurrence
remain gaps.

Fresh visual sampling also corrects a prior report: secondary `CLgXRlLVo9Y`
shows mesh1/3 at465–475s and2/3 by480s, rather than remaining1/3 throughout480–600s.
The original report/evidence is preserved. `visual-review.json` records all newly
reviewed samples, source clocks, camera/menu/death gaps and version limits.
Secondary is2014/pre-TTK; matching line order does not establish equal pacing,
counts or native callbacks. The primary source begins inside Refinery and does
not supply a loading/Rocketyard negative.

## Actual verification and controls

`validation.json` records exact executed commands, source hashes, complete test
logs and results. The final cohort includes original startup/Started and console
inputs, Refinery retirement/cage controls, all selected Lair checkpoint cases,
completion/results/rewards, later music lifecycle and a plain production build.

The new pending-write positive uses the unchanged original5178 bytes, a
successful actual5176 object publication and a failed unrelated selected writer.
It earns durable proof immediately, writes no premature output, then publishes
the retained music change exactly once after the unrelated retry. Controls cover
foreign selection, mismatched load epoch, unstarted/stale player, pending scene,
unpublished core, a genuinely failed/prepared-only object retirement, wrong
source, incomplete cohorts, duplicates, stale load and frozen output retry.
Two actual primary replacements retain the music arguments and activation age.
The unpublished-core negative asserts the collector's existing upstream
rejection; it does not weaken admission to make the fixture decode.

The rejected VO candidate and raw minimally spaced writer output are retained
separately on NAS. The regression now requires the immediate ACK path to preserve
the existing music update without coarming the unrecovered dialogue. The ordinary
94-step script/projector driver has a synthetic step clock, not a walkthrough
clock. Its intake/final output is unchanged after rejection of xx70. The frozen
239-observation audio ledger and trusted coverage are unchanged: feedback remains
8possible bindings and231unscored identities. This is no audible/timing score.

## Evidence and limits

- `hypotheses.json`, `questions.json`, the compact family/population inventories,
  source review, visual review, and intake/final hashes distinguish new findings,
  corroboration, the rejected candidate and unresolved producers.
- Complete test outputs and selected-writer observations are preserved; the old
  object-policy removal control fails specifically for lost published mesh proof.
- NAS bulk root: `a3950x:/mnt/nas/srv/tmp/d1-strike-second-pass-20261022/` with this
  strike's `assets/devils-lair` and `media/devils-lair` namespaces. Reused full
  recordings were hash-verified in place, not redownloaded or re-extracted.
- `xx45`, the separate xx50 start, xx70's later sequencing producer, x125 ending,
  native additional delays, exact spawn overlap, optional transport tasks and
  Sepiks teleport cadence remain unresolved. Earlier cue2/cue3 policy is retained.
- No new native gameplay, actual audible rendering, video/native clock mapping,
  byte-identical packet parity, or cold-server authority recovery is claimed.
  Existing F4 Reset-bit normalization remains explicit in unchanged capture tests.

The cross-strike lesson is concrete: co-publication of music and speech does not
prove that the music's reconstructed earned anchor can safely start the speech.
Exercise minimally spaced valid inputs and retain finite action durations, as
well as the full native publication window. Separately, global pending-output
fences can discard legitimate one-shot feedback even when its particular object
was already whole-written.
