# Mission and strike presentation pass

Starting revision: `4e7477728ec64e38763280a72814762070f498fe`.

This pass reviews dialogue/subtitles, music, scripted effects, animation,
environment sequences and cinematic handoffs for the 53 gameplay activity kinds
in the [previous audit](../2026-10-17-dialogue-darkness-audit/README.md).
Six standalone cinematic rows are reviewed separately. Ordinary activities and
Taken/quest variants must not inherit each other's cues by accident.

The previous audit's 334 narrative/event groups are review anchors, not a
complete inventory of spoken lines. A sequence may contain several timed lines
and effects; a named controller alone does not prove when it should run.

## Ownership

| Worker | Scope | Files/interfaces |
| --- | --- | --- |
| `presentation_shared` | Publication, lifecycle and recovered native semantics | Common cue helpers, serving projectors and shared behavioral tests |
| `presentation_assets` | Package dependency closure and metadata joins | Export/extraction tools and supporting evidence |
| `presentation_earth_moon` | 13 Earth/Moon story/tutorial activities | Activity-specific presentation policy and tests |
| `presentation_venus_mars` | 15 Venus/Mars/House of Wolves stories | Activity-specific presentation policy and tests |
| `presentation_ttk` | 11 TTK/special stories; six cinematic rows | Activity-specific presentation policy and tests |
| `presentation_strikes` | 14 ordinary strikes; variant distinctions | Activity-specific presentation policy and tests |
| Coordinator | Integration, review, builds and acceptance tracking | Shared ledger and final checks |

Initial interface: existing activity `Effects` functions return typed
`storySensorCommand` values through the durable `projectStoryCommands` path.
Shared owns additions to that interface. Marker changes start F5 playback;
marker 255 stops it. A timestamp update alone is not a proven native restart.
Authored resources retain responsibility for timing inside a sequence.

## Evidence and validation

Each activity report must distinguish implemented, already automatic,
unsupported and unresolved presentation, with source references and limits.
Retail walkthroughs/transcripts establish intended beats; installed package
bindings and native consumers establish controller identities and semantics.
Full transcripts and raw game/audio/video assets remain untracked.

Implementation begins offline. Behavioral checks cover valid source/phase
qualification, duplicates, transitions, restoration and publication failure.
Targeted native checks follow only for specific remaining presentation
boundaries. Sending a packet, seeing an acknowledgement or detecting audio
energy does not by itself prove the intended line or effect played.

## Resources and current reservations

Authorized hosts remain `a3950x`, `a7950x` and `epyc2`. Bulk packages, builds
and media remain remote because local disk space is constrained. Workers use
separate scratch directories under `~/d1-presentation-pass-20261017/`.
Existing unrelated sessions and services remain untouched.

The initial read-only Ghidra lease belongs to `presentation_shared`.
`presentation_venus_mars` reserves account `7KC397255` on `a3950x` for a
fresh Silent Fang landing check. It will use a new isolated profile, cache,
container and server state; ports and bindings belong in its lane report.
Launch is pending coherent offline checks and the coordinator's build.
`presentation_strikes` reserves account `vzMF423109` on `epyc2` for a separate
Nexus landing check with its own new profile, cache, server and network.
No emulator has been started for this pass. Both checks require actual game
audio/subtitle evidence, not merely F5 publication. Existing unrelated clients
remain outside these reservations.

## Status

All six workers dispatched. Asset extraction has resolved all 1,145 previously
uncached non-null sequence roots and joined audio events to English subtitle
banks. Full text remains in ignored research output. The previous audit's
sample lists omitted separate speech registries: the full inventory contains
them for all fourteen ordinary strikes.

Content lanes are implementing supported event-to-sequence joins and rejecting
misleading name-only matches. Examples caught during review include a Skolas
escape cue whose dialogue assumes a later escape, and a Black Garden outro
whose dialogue assumes the player has already returned to Mars.

Shared native inspection confirms that the F5 marker is an activation/change
token in the inspected consumer, not a dialogue entry selector. Shared work
also covers durable one-shot intent and cancellation of delayed cues whose
scene has been superseded. Landing cues before first-scene admission require
their own lifecycle treatment.

The coordinator's complete baseline/fixture checkout is on `epyc2` under
`~/d1-presentation-pass-20261017/integration/source`. Final coherent changes
will be overlaid before combined checks. No new native acceptance is claimed.
No commit or push has been requested.

## Integration addendum — October 17

Offline implementation and independent cross-review are complete. All 53
gameplay kinds were reviewed, plus the six standalone cinematic appendix rows.
The supported additions are summarized below; these counts describe controller
policies, not individual spoken lines or a complete retail denominator.

| Scope | Added or corrected presentation | Detailed evidence and remaining gaps |
| --- | --- | --- |
| 13 Earth/Moon activities | 45 later-story speech policies, nine earned outro stingers, Restoration landing narration, and two misplaced early-story cue corrections | [Earth/Moon](earth-moon/README.md) |
| 15 Venus/Mars/House of Wolves activities | 60 source-qualified narrative controllers; excluded early Skolas escape and premature Black Garden epilogue matches | [Venus/Mars](venus-mars/README.md) |
| 11 TTK/special activities and six cinemas | 30 sequences across the eight campaign missions and Dread Patrol; existing cinematic ownership retained | [TTK/special](ttk-special/README.md) |
| 14 ordinary strikes | 53 narrative intents, including landing and earned encounter/terminal cues; restoration no longer invents newly earned narration | [Strikes](strikes/README.md) |

The [asset extraction](assets/README.md) followed all 1,145 previously uncached
nonnull sequence roots into a verified 3,845-tag dependency closure. It joins
event actions to audio/subtitle identities and exposes controller argument
tables. Extracted metadata, source hashes and native-consumer findings are
durable; full subtitle strings and game media remain ignored. This closure is
coverage of those dependencies, not proof that all presentation producers have
been recovered.

Retail transcript sections and guides supply narrative order. Installed English
hashes and authored timelines distinguish similar or numbered asset names.
Video links are retained, but throttled video fetches did not establish new
frame-accurate timing. The pass therefore does not claim that every cue was
matched to a newly watched walkthrough segment.

The [shared runtime](shared/README.md) now retains durable one-shot intent with
source-scene ownership and handles admission, stale-scene cancellation and
uncertain writes without blocking subsequent gameplay. Independent review
caught five lifecycle defects, and the full suite exposed an additional
readiness mistake: speech must use admitted scene/playing-clock proof, not the
stricter interaction-only constructor gates. That production correction retains
explicit cold/stale/reset negatives. A later five-test correction supplies the
missing retained playing clock in older post-admission input fixtures; their
original encoded inputs, duplicate checks and physical-door assertions remain.

The final source manifest contains 3,097 files and has SHA256
`152dfb52effebbef5358c78aef07a9e3e9af147aabbe5347f0223c684a1c7579`.
The native build has SHA256
`78f13b061bf888ec7860e779c681e02a58e89e356e97c6a81faea8d8af00339d`.
Its production source is identical to that final manifest; only the five test
fixtures changed after the build. The final combined Go/staticcheck rerun is
pending at this entry. Earlier Python validation passed 592 tests with 14 skips;
shared race coverage passed 162 tests/subtests. All 1,751 manifest Go files pass
formatting, and `git diff --check` passes.

The coordinator released this build for two isolated, bounded native checks:
Silent Fang landing on a3950x and ordinary Nexus landing on epyc2. Each requires
the intended subtitle and recorded game audio, original sequence publication
and responsive player input. These are specific common-delivery spot checks,
not full mission replays or acceptance of every new line.

Remaining presentation gaps are explicit in each activity row: travel/reminder
cadence, parameterized arena music, actor/camera/environment choreography and
some VFX producer relationships. Existing native actor, device and movie effects
were preserved rather than duplicated by speculative starts. No universal voice
priority, interruption or per-player heard-history model was recovered. Final
dialogue still shares the existing 30-second Results window; authored delays,
late delivery and cinematic handoffs can shorten playback, and no arbitrary
completion delay was added to hide that unresolved boundary.

## Final offline checks — October 18

The [combined receipt](checks.json) pins the final source and binary. Full
`go test -json ./...` passes: 9,333 passing tests/subtests in 31 packages, with
the two expected opt-in/browser and SQLite-concurrency skips. Pinned
staticcheck v0.8.1 passes. The Python tooling suite, all-Go formatting and diff
checks also pass. Earlier failing candidate runs remain in the ignored
integration evidence; the successful final run does not erase those findings.
No PostgreSQL/browser opt-in suite or GitHub Actions run is claimed for this
presentation-only, unpushed change.

## Native evidence — October 18

The ordinary Nexus launch reached Commons with the reviewed binary. The
[native receipt](strikes/native-result.json) joins one active F5 publication to
the recorded landing phrase, separate from earlier loading-screen narration.
Unprompted ASR corroborates the phrase but misrecognizes the final proper noun;
this is bounded audio corroboration, not an exact transcription claim. A camera
turn visibly changed the world view. The target subtitle was not captured during
the fade/level-up overlay, so subtitle visibility and retail timing remain
unaccepted. Root reviewed the compact receipt, ASR output and before/after view.
Owned client/server processes are stopped and the trial network is removed.

Headless recording required a working backend callback: RPCS3's Null renderer
does not feed AudioDumper in the inspected build. Cubeb with a private ALSA null
sink produced continuous native mixed audio without host service changes.
The strike receipt preserves the configuration and the explicit float-payload
decoding used when process shutdown left an unfinished WAV header. Sample
offsets in that recording do not establish wall-clock or retail playback timing.

Silent Fang's [native check](venus-mars/native-closure.json) remains unaccepted.
The isolated level-40 fixture reached orbit, then the client stopped responding
on a destination notice: unchanged frames and no BAP traffic despite bounded
input and PINE reporting running. Director node 217 never launched, and the
target cue was never admitted. This supplies no evidence for or against its
playback. Owned emulator/server processes were stopped; no further live run was
started. The worker moved to the user's subsequent offline capture regressions.

## Subsequent capture corrections

The user's [October 18 regression request](../2026-10-18-presentation-capture-regressions/README.md)
is now checking original retail inputs/outputs through the real runtime. It has
already contradicted parts of this pass's narrative inference, including the
Guardian paired-controller removal, Dark Within warning relocation and selected
Eye/Spire controller choices. These earlier entries remain work history, not
final authority; follow the later regression report and current notes for the
corrected behavior and final validation.
