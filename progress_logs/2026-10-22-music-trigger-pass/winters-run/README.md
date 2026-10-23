# Winter’s Run music reconstruction — 2026-10-22

Ordinary node307 now has three source-backed music producers: a finite opening
cue at first fresh playable-scene admission, dock music after the earned Ghost
interaction, and arena music when the final required cohort earns **Release
Archon Priest**. The latter starts before prison occupancy releases Aksor.
The accepted gameplay gates, eight narration producers, rewards and Taken
variants are unchanged. This best-effort event reconstruction supersedes the
earlier [conservative music decision](../../2026-10-22-audio-rollout/strikes/winters-run/music-policy-review.json).

[Timeline and policy](timeline-and-policy.json) inventories all18 installed
music-named controllers, the complete candidate peaks for the relevant media,
ranked alternatives, source clocks and all160 sampled frames in12 windows.
Primary FJrs0Cdxd1M is uploader-labelled PS3/July2016, with exact patch unknown.
NoE3sRwYuIg is TTK-era with platform/patch unverified. Dvv-2Jwe37o is pre-TTK;
it corroborates shared music, not modern encounter choreography or Ghost voice.
The small [context sheets](context/) and frame-hash manifests preserve the
dense opening, defense, release and terminal review. Full recordings and frames
remain on a3950x in the documented source/scratch paths.

| Music operation | Event reconstruction and evidence | Confidence; alternative |
| --- | --- | --- |
| Intro0, no args | Both modern recordings already show playable Headlands at2s. B supports `81421809.wav` at34.203–64.180s. Start once at first fresh playable admission. | Weak observed edge, medium startup association. An earlier loading-to-world callback remains possible. No competing producer was found. |
| Cue1, allowed set10 | Earned Ghost terminal after all four initial dock cohorts. Modern defense starts A335–350/B270–280; pre-TTK ending support671.498–674.424 brackets the final defense/travel transition. | Medium-low inferred start. First defense wave or a nearby authored combat trigger is the strongest alternative; no strong modern playing match is claimed. |
| Release cue1 | Final required defense cohort earns travel; committed departure or wipe also retires it. | Medium event policy; nearby door-open callback remains possible. |
| Cue2, allowed set6 | Seven required arena cohorts earn Release Archon Priest. B changes objective by704s, remains at the closed coffin706–722, and shows Aksor726. Its main music supports733.658–806.150. | Medium inferred event. Coffin occupancy/boss spawn is later and fits the authored introduction less well. |
| Release cue2 | Qualified Aksor terminal, committed arena departure or wipe. A rewards begin844–848; B822–824. Weak closing candidates remain unpromoted. | Medium-high policy; exact native beat/queued transition remains unknown. |

Cue2’s first authored segment places source142.5s at local25s. Under that
specific clip interpretation, B’s match implies selection near704.268s, close
to release-objective admission. A’s weaker peak implies729.323s, inside its
724–734 inventory gap. These are conditional clip calculations, **not audible
onsets or measured server timestamps**. No25-second server timer was added.

[Source contract](source-contract.json) preserves raw bank hashes and actions.
Cue1 bits2/8 reach the same container3ee85044; cue2 bits2/4 have equivalent
ordered clips and loops. Masks10/6 retain these alternatives for native
eligibility rather than assert a particular ordinal or health phase. Their
F55 predicates25/26 and required State556e3739=2ca33bdb remain unresolved.

Both combat primaries Play and set State d72f1b3f=6277173e. Each secondary
selects Switch a26a34dd=2f056c5d, performs a native20-second Stop and resets
State d72f1b3f=37798a64. Marker255 uses that existing ending branch, with no
invented ending mask or server delay. Actual selected-writer checks require the
old cue’s stop before the next cue’s Play. Intro0 has pure Play/Stop events and
an80-second asset; its native duration owns completion. It stops before combat
music. The separate outro3 and shared ambient/public-event owners are unchanged.

Music is retained authority. Fresh pending startup is consumed once and is not
invented for legacy ready snapshots. Duplicate events, observer reset, VM
reopen and an actual replacement primary preserve active age. Departure stops
old room music; a returned arena must earn its cohorts again. Owned wipe stops
music, while accepted cancellation or a newly earned retry restores the proper
cue. Missing scene observations do not imply departure.

The final run passes **27 top-level tests /56 tests and subcases**, including
all14 source/cold registrations, the full ordinary/variant checks, actual
projector/selected writer, withheld/stale prerequisites, terminal witnesses,
once-only startup, forced refresh, departure/reentry, same-epoch cancellation,
wipe/retry, persisted reopen and actual replacement cores in Headlands/dock/
arena. The intake-script control fails all three new positive music checks
while unchanged full narration and gameplay traversals still pass. See
[validation](validation.json), [test summary](test-summary.json),
[runtime](runtime-after.json) and [selected publications](writer-after.json).

The exact prior590-observation ledger and15-controller playing coverage are
reused. Applying that trusted scope equally to the actual before/after outputs
changes [controller feedback](feedback-playing-after.json.gz) from13 compatible
and6 missing to16 compatible and3 missing. The same570 unresolved identities
and one opening observation outside playing coverage remain. Full runtime
artifacts preserve intro0; the separately labelled full-output feedback would
also credit its presence and is **not** the fixed-cohort comparison. These
labels establish controller output, not native media selection or audible
success. Original start-role evidence is not silently regraded as stop-role
proof. Exact timing, State/eligibility and runtime audio acceptance remain open.
The three remaining missing observations are pre-existing VO gaps: approach
controller8 in A and postkill Ghost controller16 in A/B. No positively reviewed
music observation remains missing from the fixed playing-controller cohort.

The [production patch](production-diff.patch), [source receipt](source-receipt.json)
and [tested snapshot](tested-source-receipt.json) pin the implementation.
No RPCS3, commit or push was performed.
