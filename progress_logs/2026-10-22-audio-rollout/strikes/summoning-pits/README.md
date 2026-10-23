# Summoning Pits audio-informed repair — October 22

The ordinary node 304 implementation now uses four distinct installed narrative
volumes. It adds the missing landing and lower-hall controllers and moves the
existing descent and locked-door narration from broad scene-entry guesses to
their own authored triggers. Mandatory gate combat, Phogoth, optional populations,
rewards and Results remain on their existing producers.

The actual registered runtime's declared cue checks improve from **8/10 to
10/10**. The intake script fails the retained known-defect control; the repaired
tree passes **50 focused test cases**, including an actual selected writer and
forced projector refresh. This is offline source-supported reconstruction, not
native audible or retail timing acceptance. No RPCS3, commit or push was used.

## Evidence and correction

Primary recording `bsiQOcja7-o` is a PS3-labelled July 2016 upload; its exact
recording revision is unverified. Positive identity is qualified by hashes of
the installed PS3 audio. The [12-frame source review](source-context.jpg) covers
outdoor arrival, descent, locked-gate combat, lower halls, boss combat and ending.
Individual frames are samples, not continuous visibility or native scene clocks.
The pre-TTK secondary `VQKkhagMGOw` corroborates the route at coarse resolution;
its different voice/build and long combat duration do not establish 1.24 timing.

The [2014 walkthrough](https://www.cheatcc.com/guides/destiny-guide-walkthrough/area-02-the-moon-26/strike-02-the-summoning-pits/)
and [March 2016 transcript](https://www.ishtar-collective.net/transcripts/the-summoning-pits)
corroborate gate deployment/defense, lower travel, chained Phogoth and the ending.
Neither supplies controller identities or an exact delay.

| Installed F5 controller | Audible reference | Supported landmarks on source clock | Decision |
| --- | --- | --- | --- |
| `62b032e4:5:4` | `366645847.wav` | 7.012–10.217s; 27 landmarks, shuffled null 3 | New landing intent from F29:16 |
| `62b032e4:5:5` | `288414929.wav` | 43.073–44.420s; 20, null 3 | Existing descent intent moves from initial scene to F29:17 |
| `62b032e4:5:12` | `994399059.wav` | 279.940–281.240s; 16, null 3 | New lower-hall intent from earned F29:24 |
| `62b032e4:5:14` | `517405260.wav` | 576.993–581.567s; 32, null 3 | Confirmed missing reference, addition held for ending scheduling gap |
| `62b032e4:5:15` | `662014867.wav` | 583.680–592.248s; 29, null 2 | Existing completion intent retained |

These are supported landmark intervals, not audible onsets or native activation
times. All other peaks, unmatched searches, weak music/VO candidates and nulls
remain in the [ledger](audio-ledger.json.gz) and [reviews](reviews.json).

The bounded full-flow investigation found a stronger discriminator than elapsed
video time: the dialogue registry declares separate F29 producers for these
locations. Four configs were freshly extracted after compressed-block verification
and matched their independent October 17 binding hashes. The existing geometry
decoder follows their sources into config `80d4d901`:

| Intent | F29 | Config | F58 source | Source volume bounds |
| --- | --- | --- | --- | --- |
| Landing | 16 | `80d4d8f5` | 34 | X137.77–154.40,Y76.04–99.81,Z19.75–29.75 |
| Descent/arrival | 17 | `80d4d8f6` | 48 | X-80.26–-52.79,Y39.71–67.95,Z-4.61–5.39 |
| Locked gate | 18 | `80d4d8f7` | 31 | X-41.77–3.44,Y-125.18–-105.13,Z-28.73–-18.73 |
| Lower halls | 24 | `80d4d8fd` | 30 | X-62.16–-40.20,Y-109.89–-82.44,Z-44.02–-34.02 |

The source arrays are at config offset 408. The object declares global placement
in every selected scene; the decoded volumes have map `-1` and identity transforms.
They are trigger geometry, not safe player positions. See [source arrays](trigger-sources.json),
[volume provenance](trigger-volumes.json) and [compressed-block check](trigger-integrity.json).
Binding/geometry joins do not independently prove native occupancy/report timing.

## Implementation and actual feedback

The strike spec binds and cold-enables only these four narrative F29 resources.
The script admits landing/descent/gate narration only during pre-gate approach;
lower-hall narration requires the earned gate and travel phase. Stale or foreign
scene/epoch inputs do not acquire intent. Duplicate reports, durable VM reopen,
observer replacement, return travel and checkpoint retry preserve once-only
narration and earned gameplay.

The coordinator integrated the complete [shared source rows](shared-presentation-patch.json)
for new `landing` and `closer` cues. Existing `arrival` and `gate` bindings keep
their identities. The generic first-scene arrival test now excludes Pits because
its distinct source-trigger behavior has dedicated coverage.

The full-path driver runs the registered JavaScript and production effect
projection, with declared synthetic admitted inputs. It earns all three gate
waves, crosses lower travel, damages and defeats Phogoth, then reaches Results.
Runtime artifacts come from compact prefixed `t.Log` JSON in actual
`go test -json -v`, reconstructed outside the test; no test output-path flag exists.
The [intake control](runtime-before-final.json) emits controller 5 at
`enter-hellmouth` and 6 at `enter-gatehouse`, with controllers 4/12 absent. The
[final runtime](runtime-final.json) emits 4/5/6/12 at their four declared volume
events, once each. The old script's failure is expected and retained.

The changed landing producer also traverses the actual adapter, selected writer,
admission-shaped player state and sensor clock. A real objective refresh before
volume input keeps all four watched F5 states stopped. Valid input publishes the
installed controller; a duplicate and observer restart retain its activation age.
This writer check is separate from the synthetic full-path effect driver.

Sound feedback changes from two to four runtime-present possible bindings among
the five reviewed audible identities. See [before feedback](feedback-before.json.gz)
and [final feedback](feedback-final.json.gz). All remain explicitly unresolved
for media-event action compatibility: descriptor stream membership alone cannot
prove primary/secondary playback. The missing post-boss Ghost is outside the
declared implemented controller coverage. No video/driver clock registration,
audible onset or causal timing score is computed.

## Preserved behavior and limits

All eight prior narrative intents remain, with two approach anchors corrected;
new landing and lower-hall intents bring the declared traversal to ten. No
existing cue was deleted for a missing fingerprint. No music producer or
argument mask was guessed. Named cue1/cue2/intro/ascent resources, wave1 follow-up
and post-boss Ghost scheduling remain qualified gaps.

In particular, adding Ghost 14 concurrently with existing Ikora 15 could change
the ending. [Native queue research](../cerberus-vae-iii/native-queue-findings.json)
establishes stable pending insertion plus priority-dependent deferral/drop, not
a guaranteed serial queue or its missing default budget. No invented delay or
simultaneous ending calls were added.

The original ordinary gate/boss/reward acceptance remains separate historical
evidence in `notes/summoning-pits.md`. This change has no new native gameplay run,
full retail packet replay, audio synthesis, verified acoustic playback or exact
predicate equivalence. Nodes 83/313 remain their existing registered aliases;
Taken and quest policies are separate. The broader shared ordinary/variant tests
pass, without claiming a new native run for those variants.

Final [execution receipt](final-execution.json), [test events](after-final-events.jsonl.gz),
[expected negative events](before-final-events.jsonl.gz), [tested source hashes](tested-source-sha256.json)
and [validation](validation.json) pin the checked tree. All nine tested source
hashes match the local files at handoff. Bulk source recordings, raw extracts and
builds remain under the assigned remote scratch directory.

## Final pre-admission guard addendum

The final script also explicitly ignores narrative reports before it owns a
nonempty scene. The dedicated runtime test sends that report before scene
readiness and proves it neither throws nor records an intent. The actual input
adapter's admission remains independently authoritative.

The strengthened tree again passes all50 focused cases. Final artifacts for
this last guard are [test events](after-guard-events.jsonl.gz),
[runtime output](runtime-after-guard.json), [sound feedback](feedback-after-guard.json.gz),
[exact source hashes](tested-source-final-sha256.json) and
[final validation](validation-final.json). Earlier files retain the preceding
experiment. [Payload provenance](source-provenance.json) pins the manifest,
package view and hashes of all seven small source tags used in the trigger join;
their raw payloads remain remote.
