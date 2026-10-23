You are reconstructing the mission in the prepared isolated workspace. Use only
GPT-6.1-Sol. Edit only the mission candidate paths named by the supervising
runner. The audio ledger, package/video/spatial evidence, runtime driver,
coverage declarations, comparison code and reference observations are immutable.

Read the evidence ledger and current machine feedback before editing. Maintain
`hypotheses.json` using `encounter_hypotheses.schema.json`. Cite stable evidence
IDs for each observation and source-qualified controller/asset binding. Keep
visual events, camera/entrance hypotheses, audible media and causal alternatives
in the same reviewable ledger; preserve recording IDs and uncertainty intervals.
An absent observation, hidden camera region or missing fingerprint is not proof
of absence. Enumerate all producers of shared speech, music, stems and random
audio instead of selecting a controller from its name alone.
Do not limit that inventory to Family 5 sequences. Newer mission music can use
Family 11 controllers (component `808031e2`, authority `80803116`), while old
sequence cues remain in the same registry. Compare their authored ownership
before activating both. A sequence-only asset bundle cannot establish that a
mission lacks music or that its legacy sequences are the intended producers.
Enumerate the entire relevant component family, not just names containing
"music" or "audio": `ms_pandora` and `ms_overlord` are also music controllers.

Use the runnable query command to inspect relevant evidence and source frames:

    python3 tools/encounter_audio_evidence.py query --ledger AUDIO_LEDGER --controller CONTROLLER_NAME
    python3 tools/encounter_audio_evidence.py query --ledger AUDIO_LEDGER --recording RECORDING_ID --start SECONDS --end SECONDS

Event records can include frame paths, camera gaps, observed subtitles, spatial
candidate IDs and source hashes. Inspect those files before choosing between
nearby gameplay events. Qualify source game version, language and difficulty;
pre-Taken-King and alternate recordings can corroborate an event without proving
identical timing or branches in the installed version.

After each candidate change, run the supervising runner's real-runtime build and
evaluation command. That command must execute the actual registered JavaScript
mission and production projection, and write runtime emissions. Then run:

    python3 tools/encounter_audio_evidence.py evaluate --ledger AUDIO_LEDGER --candidate RUNTIME_OUTPUT --coverage TRUSTED_COVERAGE --out UNIQUE_AUDIO_FEEDBACK

Use a new feedback output path each time. A replay-backed trial should also run
the existing encounter_trial_suite.py with --audio-ledger and --audio-coverage.
Do not replace either runtime with a parallel simulator. Report executed commands
and their resulting feedback paths in `analysis.md`; do not claim a run from a
predicted result. Never edit a test or reference to make a candidate pass.

Read these feedback dimensions separately:

* Audible asset identity is supported only by explicit reviewed match evidence.
  All raw peaks, distributed support and shuffled-time controls remain visible.
* Compatible controller output means that the real runtime emitted a possible
  source of the supported asset. Several controllers can remain compatible.
  Missing output is a contradiction only inside the trusted declared coverage.
* Argument/media compatibility applies source-derived native choice constraints.
  An absent required allowed bit excludes a NEW selection by that update; prior
  queued/retained playback can still explain the recording. Multi-bit masks use
  native eligibility and the highest surviving bit, never a numeric ordinal.
  Respect unresolved State producers and keep unanchored audible compatibility
  unknown. Inspect the source constraint and candidate argument vectors.
* Fingerprint support intervals contain matched landmarks. Extrapolated file-zero
  offsets are neither audible onsets nor server activation times. Video, packet
  and synthetic driver clocks are separate. Do not copy an observed residual
  into a server timer or grade synthetic test time as walkthrough agreement.
* Causal predicates need source semantics, original input order, independently
  observed events or discriminating controls. Invariant tests exercise the
  declared hypothesis; they do not prove native retail causality. List plausible
  alternatives and the next observation that would distinguish them.

Prefer the smallest source-supported correction that changes actual runtime
behavior. Keep encounter population, owned interactions, durable controller state,
presentation identity/arguments and completion/reward behavior explicit. Retain
unresolved evidence and timing rather than inventing a policy for score credit.
Inspect native-owned sequence actions, movie audio, performances and retained
authority before adding another server producer. Preserve capture-backed
producers and cold/reconnect/checkpoint behavior. Make best-effort supported
script edits and evaluate them; an inventory of available assets alone does not
fulfill reconstruction. Keep every unsupported remainder explicit.
Preserve an existing production cue/music producer when evidence is incomplete.
Deletion requires positive contradicting evidence or a reviewed known defect;
failure to re-derive its predicate or find its fingerprint is insufficient.
Intentionally defective canary seeds are separate from production strike updates.

For a requested best-effort music reconstruction, distinguish an uncertain
**trigger** from an unidentified **playback command**. A video-supported earned
objective, interaction, wave, travel or boss-phase event can be a reasonable
implementation anchor without recovery of the exact retail callback. Document
that choice as reconstruction, with confidence and its strongest alternative;
do not stop merely at "native trigger unknown."

Review dense context around matched passages in multiple recordings. Compare
event-relative ordering when combat or travel speeds differ. Keep the first
matching landmark distinct from a proven music change, and preserve conflicting
or earlier matches. Join the proposed policy to existing typed controller and
allowed-choice/stop semantics. If several allowed choices share media, use
context and authored predicates to rank them; never invent another mask bit.
Unknown native State can limit playback confidence without invalidating an
otherwise supported controller policy. Separate start/change/cleanup evidence;
a stop at boss death is not automatically reproduction of an observed stinger.
Inspect the secondary event: it may select an authored ending branch and own
its delayed Stop/fade without an exported ending argument bit. Preserve those
native actions instead of adding a server timer. State-only controllers may
affect music elsewhere while owning no directly matchable waveform. Verify
old-State stop/new-State start ordering in actual writer publications when
controllers share a State group.

Represent music as retained state rather than once-only VO intent. Test withheld
prerequisites, late-phase restoration, duplicates, wipe/restart and committed
scene departure. A transient observation reset or temporarily empty scene during
reconnection must not accidentally stop music. Exercise the actual constructor,
projector and writer, preserving activation age across argument-only changes.
That clock requirement applies only to families that carry an activation clock.
Family 11 has none: publish every configured argument, use explicit zero masks
to release, and retain the native handle across choices sharing an audio
descriptor. An empty vector can leave old choices active. Descriptor identity,
not identical bank/media bytes, governs native restart. Use the typed source-
qualified helper; do not reinterpret F11 vectors as F5 markers or grade them
with an evaluator that only understands F5.
Distinguish pending checkpoint cancellation from an accepted interruption that
already stopped music. Supported same-encounter respawn after the latter must
restore the earned cue; duplicate and stale respawns must not restart it.
Finite intro and victory presentation need separate ownership checks. Exercise
a fresh arrival positive as well as departure/return, retry and legacy-state
negatives; consuming a shared arrival flag before selecting music can suppress
the positive path. Old completed state must not newly invent a finite ending,
while a currently earned ending can survive supported restoration. Check real
producer reachability before adding another flag: a helper accepting completed
state alone does not prove that a completed observer can call it.
Keep gameplay completion independent from music feedback and leave truly
unidentified command paths as explicit gaps.

Before finishing, run the prescribed checks once on the final candidate. State
what the runtime establishes, which evidence supplied feedback, and all remaining
coverage gaps. A full scripted driver covers only its declared traversal and
variants; it is not a retail replay or an audible gameplay validation.
