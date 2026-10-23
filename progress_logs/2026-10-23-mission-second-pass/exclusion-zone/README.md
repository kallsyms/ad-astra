# Exclusion Zone — second offline pass

No production change was selected. The wider original terminal check identifies
a missing monitor motion producer more precisely and rules out a tempting
target-echo shortcut. Population reconciliation finds no newly omitted ordinary
cohort. All 178 registered selected-writer presentation emissions equal the
previous accepted export, and the frozen audio feedback is unchanged.

The three questions were recorded before implementation in
[hypotheses.json](hypotheses.json). No RPCS3, commit or push was performed.

## Wider terminal boundary

The prior review examined primary connection 20 and found omitted voice24/outro4
coarmed with Countdown at frame 44682, 14.690771 seconds after voice23. This pass
also inspects world connection 22. The [original input slice](wider-terminal-inputs.json)
retains all 201 C06/C12 messages across all connections in frames 44300–44720,
and the [production decoder output](wider-terminal-decoded.json.gz) preserves
every decoded record. This is a fresh join of the existing hardware capture,
not another recording.

The original [ordering](terminal-order.json) now establishes:

1. World22 receives the actual monitor Ghost interaction at 44497, target
   `bd366786`. It belongs to `866b68df:F4:11`,
   `scp_placement_monitor._object`.
2. Original server command 44498 retains that live generation, the interaction
   filter and channel 0 target 1, while setting channel 2 revision 1/target 0.1.
   Client getter 44502 echoes those values.
3. Voice23 starts on primary20 at 44508.
4. Server command 44650 changes the same object's channel 2 to revision 2/target 1.
   Getter 44653 echoes that revision and target.
5. Voice24/outro4 and Countdown follow at 44682; final Results follows at 44970.

The [exact native-schema decode](monitor-authority-native-decode.json) consumes
both original authority records through bit 536, leaving the expected sensed
presence bit and seven padding bits. Crucially, sensed `80802a74` reports
**applied revisions and targets**, not physical interpolation progress. The
existing `ObjectArgumentFields` contract in
`v2/internal/bap/sensor_object_initialization.go` already distinguishes these.
The later getter therefore responds to a separately required server command;
it cannot independently establish the missing completion boundary. An earlier
working hypothesis that interpreted it as animation progress was rejected.

The other world events do not provide a qualified replacement. The F28:56
occupancy changes belong to `scp_simple_outpost_left._player_monitor`, rather
than the final monitor. Later combat/other C12 bundles remain in the raw and
decoded slice; no new monitor interaction or source-qualified completion
callback was identified between voice23 and Countdown.

## Source ownership and rejected shortcut

The [bounded source contract](monitor-source-contract.json.gz) joins monitor
config `80d1a987` to placed entity `80d13844` and DeviceGroup
`dg_valley_monitor`. The entity's five components are the interaction definition
`8080298a`, auxiliary `80800362`, component `80802866`, DeviceGroup
`808025e3`, and expression definition `808008f6`. The two exported expression
channels have no writable slots. The placement argument `80802ba8` remains
unresolved; this graph does not recover a timer, performance or pattern-bound
producer for the later 0.1→1 change.

The entity was reused from the original ordinary193 native trial's qualified
source tree. Its registered package is
`ps3_mars_ambient_activityonly_0289_2.pkg`, header `695c5af9b36e9a62`, matching
the installed manifest report. A fresh check verifies its one compressed block.
The first extraction attempt lacked the local Oodle loader; no output from that
failed attempt is used. The existing qualified entity and components supplied
the bounded graph instead.

The current registered monitor interaction sets `completed`, emits
`finished`, stops music, issues voice23 and completes the activity immediately.
`exclusionZoneMechanicCommands` then disables the consumed monitor and removes
its token. It contains neither captured channel2 target. An initial 0.1 command
could use the earned interaction, but that alone would leave the required
later 1 command without a producer. A partial device change would not close
that sequence. Coarming voice24 at immediate completion retains the previous
[concrete authored-window overlap](../../2026-10-22-story-av-pass/exclusion-zone/results-anchor-review.md).
No fitted wait, target-echo completion predicate, guessed speech queue or
speculative partial motion change was introduced.

Fresh [F5 config reads](source-review.json.gz) strengthen that limit: voice23
is mode 1 with only Valley `F55:36` eligibility; voice24 is mode 0 with no
prerequisites. Native prerequisite handling supplies no predecessor chain here.
The three local ambience controllers 21/22/23 are also mode 0 without
prerequisites. They share the source sequence/descriptor but retain distinct
F44 contexts 63/64/65 and original activation ordering. Scene-wide coarming
would collapse that distinction. These remain explicit producer gaps.

## Population and recording review

The complete selected source re-export has 326 unique F5, one F6 and no F11/F40,
with no missing tags. Intro movie audio retains its existing native owner.
The [separate F1/F2 reconciliation](population-reconciliation.json) finds 25
positive ordinary F1 groups and seven positive F2 actors: three carriers,
three roadside Legionaries and Bracus. All have current serving producers.
Zero-demand parent squads do not erase positive fixed actors; candidate-only
and shared public squads do not become mandatory mission gates.

The unchanged late Legionary policy still uses first qualified nonfull Bracus
damage. Original latency and the exact retail predicate remain unresolved.
The new dense boss context does not identify a unique threshold or justify
fitting that latency.

The [new viewing manifest](viewing-manifest.json.gz) pins the retained modern
[Ishtar recording](https://www.youtube.com/watch?v=xtLyDPbJTT8), reviewed at
31 new timestamps: boss 260–284 and terminal 347–381 at 2-second cadence.
[Boss](context/boss.jpg) and [terminal](context/terminal.jpg) sheets preserve
the sampled evidence. Terminal frames show the first subtitle, later Mission
Complete, then outro subtitles. They do not establish a server callback or
register video time to the capture. Platform/difficulty and continuous battle
coverage remain unqualified. This is sampled visual review, not a new listening
or music-onset benchmark; previous independent full-route reviews remain intact.

The [Ishtar transcript](https://www.ishtar-collective.net/transcripts/exclusion-zone)
and [walkthrough context](https://www.destinypedia.com/Exclusion_Zone_%28mission%29/Walkthrough)
were rechecked for narrative and boss/key/monitor order. They supply no numeric
actor identities, native callback or exact reinforcement threshold.

## Validation and handoff

The root-leased warm-cache run used `GOMAXPROCS=2` and exclusive Go temp state.
The focused registered game/BAP/passenger/recovery cohort passes 114 named
cases/subcases across 32 top-level tests, including two archive-only inspection
and export functions. A plain production server build exits 0. The lane was
released after those checks. The initial inspector had an `int` versus
`SelectedAccountKind` build error; its [failed log](inspection-build-failed.jsonl.gz)
is preserved separately from the [passing final log](focused-tests.jsonl.gz).
No production prerequisite or assertion was weakened.

The unchanged archive driver executes both its declared full route and 1,242
original post-retry C06/C12 inputs. The [current runtime](runtime-current.json.gz)
still reaches postgame and reach-checkpoint respectively. All 178 presentation
emissions equal the accepted prior export exactly. The
[comparison](comparison.json) preserves final snapshot bookkeeping differences
separately. Existing withholding, publication failure, duplicate, stale identity
and replacement controls ran within the focused cohort.

The same immutable 675-observation audio ledger and trusted coverage produce
unchanged [feedback](audio-feedback.json.gz): 24 possible runtime bindings among
25 supported identities, with native action reachability still unresolved.
These are not audible playback, onset or causal successes. Capture, video and
synthetic driver clocks remain separate.

[Source pins](source-receipt.json.gz) compare all 3,626 baseline regular files,
excluding generated `__pycache__`. Only the two declared archive-only tests are
added; no baseline file differs. The [production patch](production.patch) is
empty. [Commands and results](commands.json) and [handoff hashes](handoff.json)
retain exact scratch/evidence paths. No full repository archive was created;
owned scratch remains for root review.

The read-only native schema inspection uses the CA-patched ELF hash
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`, with
provenance in
[the existing patch manifest](../../patch_manifests/ps3-capture-update-ca/EBOOT.ps3capture.elf.patches.json).
No executable was patched or run in this pass.

The remaining discriminator is the producer of the monitor's later channel 2
target 1 command and its source device-group sequence. A target echo is not an
independent endpoint. That distinction prevents a plausible-looking but circular
completion gate while preserving the accepted mission and explicit outro gap.
