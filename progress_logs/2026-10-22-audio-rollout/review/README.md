# Independent audio rollout review — October 22

Reviewed the matcher, package bundle/preparation, evidence evaluator, worker
contract, runtime-suite integration, and the initial paired Garden's Spire
canary. This is an offline source/evidence review; no RPCS3, server deployment,
commit, or push was performed.

## Findings sent to owners

1. **Unverified waveform could borrow a source binding.** A bundle reference
   without a WAV SHA256 accepted an arbitrary same-name matcher reference and
   could score its controller output. The harness owner added an explicit
   unverified-source state that blocks controller and argument credit. An
   independent probe confirms `unknown_unverified_source_binding`.
2. **A name could override missing controller identity.** A source-qualified key
   could match a name-only emission or coverage declaration when scene was
   absent. The harness owner now requires the key when either side has one;
   names-only comparisons require the same explicit scene. Independent probes
   confirm name-only output/coverage remains `unknown_runtime_coverage`, wrong
   keys fail, and names without scenes fail.
3. **Descriptor membership does not identify the event direction.** The stream
   array can include secondary-event release media. Garden alarm descriptor
   `80d00ad5` has secondary event `d621ea56`, whose Play action `115066213`
   targets sound `630088574` and media `1c2e6d13` (`472804627.wav`). The evaluator
   originally credited a start-only controller for all descriptor streams and
   excluded stops. The asset owner is marking event role unresolved; the harness
   owner is separating possible source binding from source-qualified action
   compatibility. No reviewed supported alarm match is present in the initial
   canary, so this defect did not contribute its reported supported occurrences.

## Canary and provenance observations

- The initial blind and audio candidates each pass six of seven declared
  presentation checks and all fourteen gameplay checks. The remaining positive
  is the wake music allowed-mask3 producer. This round demonstrates repair, but
  no additional executable improvement attributable to audio.
- The original full traversal's prewake negative did not emit an actual refresh
  there, making that one negative vacuous. The canary owner is adding a separate
  coordinator-only production-projector counterfactual and retaining the
  original reports. It must be reported as added coverage.
- The feedback round exposes additional native bank and original wake capture
  evidence. A resulting correction is audio/native/capture-feedback-informed,
  rather than an independent audio-only result or held-out validation.
- Both new matcher reports have identical query hashes, analyzer source hashes,
  parameters, and shared reference rows to the prior reviewed audio study.
  Reused peak-index decisions therefore refer to the same observations.
- The current binding inventory contains no within-catalog F5 identity with
  multiple sequence resources. Cross-catalog ambient identities do differ;
  catalogs/variants must remain separate.
- Fingerprint support, extrapolated sample zero, server activation, audible
  onset, and native selection remain distinct. The current native music
  constraints correctly leave unanchored audible compatibility unknown and
  limit an excluded allowed bit to a new-selection statement.

The focused audio-evidence, bundle, and native-music suites initially passed
23 tests. Final fix verification and the rollout recommendation will be added
after the event-role change lands.

## Fix verification and corpus check

All three evaluator fixes pass independent probes in [controls.json](controls.json).
Candidate-provided event-role/provenance fields cannot upgrade the immutable
ledger's unresolved source binding. Descriptor membership for either marker0 or
marker255 yields only possible binding; a separately trusted stop-path fixture
credits marker255 and rejects start-only output. These synthetic fixtures check
the trust boundary, not the native alarm consumer. The four focused/integration
suites pass 32 tests.

The final corpus scan found a fourth defect: eight of fourteen mission bundles
contain repeated reference filenames from different package media tags sharing
the same media ID. The ledger builder rejects these duplicates. Every observed
duplicate has the same WAV hash, so alias merging can retain all tags, controller
users, and provenance without guessing between versions. This affects Blighted
Chalice, Echo Chamber, Fallen SABER, Shadow Thief, Shield Brothers, Sunless Cell,
Will of Crota, and Winter's Run. The asset owner is normalizing both mission and
catalogue bundles. `controls.json` retains this failing corpus invariant; it is
not a claim that all rollout inputs are ready.

The evaluator is suitable for conservative source/evidence feedback after the
three fixes. Release of the complete strike-input corpus awaits alias
normalization and a final join check. Controller presence remains a possibility
when event direction is unresolved; it is not audible-playback or timing credit.

## Rollout gate recommendation

The alias normalization is independently verified. The actual ledger builder
successfully joins all fourteen mission bundles and all fourteen catalogue
bundles to their original primary-recording matcher reports. All 28 have unique
WAV names, non-null waveform hashes, retained alias/payload cardinality, and
explicitly unresolved event roles; none automatically promotes an unreviewed
peak to supported. The merged bundles retain 78 additional tag aliases across
both scopes. [corpus-join-smoke.json](corpus-join-smoke.json) pins each bundle and
records the results; it supersedes only the failed corpus check in the earlier
controls artifact. The final four suites pass 34 tests.

Recommend releasing the tools and prepared inputs for conservative strike
implementation, with immutable supervised evidence/coverage and the existing
worker contract. This recommendation does not establish a benefit from audio
alone, cue timing, playback, variant parity, or completion of the canary's later
earned-restoration/writer checks. The coordinator owns that separate canary and
implementation release decision. Existing production producers must not be
deleted because a match or re-derived predicate is missing.
