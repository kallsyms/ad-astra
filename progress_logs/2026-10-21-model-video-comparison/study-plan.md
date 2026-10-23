# Strong-model image reconstruction comparison — 2026-10-21

The primary question is whether a stronger model can produce useful, evidence-qualified
causal and spatial hypotheses for retail mission scripting. This is not a test of
whether a single walkthrough uniquely identifies server code. No RPCS3 is used.

## Registered first comparison

Both diagnostic excerpts are source-video seconds 390–509, with core 400–499:
A Guardian Rises (weapon approach/pickup/first combat/cache approach) and The
Garden's Spire (terminal approach/deployment/scan/alarm/objective/door approach).
These are reused excerpts, not newly selected based on the tested models' outputs.

Models: `gpt-6.1-sol`, `gpt-6-astra`, `claude-opus-5-5`, each high effort, through
the installed official Codex or Claude CLI. Independent sessions receive identical
source images and static evidence. No previous model answers or capture oracle
are supplied. The exact model invocation, prompt, inputs and tool history are saved.

Four conditions vary one axis around a common combined rendered baseline:

1. `numeric`: all 1fps frames in six-frame contact sheets, plus individual-frame
   seeking; numeric geometry and package definitions; combined observation/location.
2. `rendered`: same imagery and definitions, adding top-down/oblique/side geometry
   views; combined observation/location.
3. `dense`: all 120 frames attached separately; same rendered geometry as (2);
   combined observation/location.
4. `staged`: contact sheets and individual frames, first without geometry; freeze
   the observation output, then provide the same rendered geometry as (2) in a
   second fresh session. Changes to frozen events are a protocol violation.

Every displayed frame retains the original 640-wide source image with an added
timestamp strip; six-frame sheets are 1920 pixels wide, without shrinking frames.
Inputs have no audio. Readable in-video subtitles are evidence of displayed text,
not proof of audible delivery. Music/audio-only cue recall is unmeasured.

The geometry contains source volume vertices, object origins and activity points,
not a complete environment mesh. Rendered views are explicitly labeled accordingly.
Static sequence metadata includes subtitle text, controller definitions and partial
native relationships; it does not contain our current server producer policy.
This is richer static context than the previous Flash observation-first experiment,
so comparisons with Flash are qualitative, not an isolated model-strength test.

Native region aliases known independently are supplied identically in all spatial
conditions. They are input context, not scored discoveries. Exact current player
coordinates are not supplied. No previous model's guessed map ID is supplied.

## Evaluation, frozen before reading candidate outputs

Evaluate distinct dimensions, not a single misleading global score:

- Artifact/schema validity; valid time/event/feature/controller references;
  declared coverage and actual tool/attachment delivery; frozen observation integrity.
- Recognize prompt before action, pickup before equipped weapon, combat vs traversal,
  subtitles vs absent audio, and objective changes at the observed windows.
- Guardian visual anchors: 440–443 rifle discovery/objective/approach; 444–448
  weapon acquired/equipped; 502–505 cache prompt/pickup context. 444 reserve ammo
  is 184, if the model chooses to report it. Do not require irrelevant HUD numbers.
- Spire visual anchors: 443–446 console prompt; 446–449 hold/deployment/scan begins;
  453–457 scan-result subtitle; 461–464 alarm/alert subtitle and objective context.
  Sound itself is unavailable and cannot be verified by this image experiment.
- Independently grounded package-feature identity and phase/scope consistency;
  separate valid identifier from demonstrated camera-to-feature registration.
- Whether causal alternatives and missing prerequisites are acknowledged. In
  particular, visible playback need not locate the earlier server arming point.
  The prior capture study establishes the weapon-grant pair F5:19/F5:23 and early
  paired Spire terminal/approach arming; this information is held out from workers.
  Failure to recover it is an uncertainty, while confidently contradictory exact
  producer claims are errors. Models are not required to guess unknowable policy.
- Unsupported precise coordinates, fabricated sound, invented source IDs,
  conflation of global notices with local enemies, and silently changing an earlier
  observation are explicitly adverse findings.
- Latency, tool calls, reported token usage and interruptions are measured separately
  from answer quality. One sample per cell does not establish statistical rankings.

The published event and movement narratives retain the raw answers. Coordinator
corrections and judgments remain separate. More footage may be processed after
the matched excerpt comparison; any such extension and chosen format will be
recorded separately rather than disguised as a preregistered full factorial study.

## Documentation consulted

- https://developers.openai.com/api/docs/guides/images-vision
- https://learn.chatgpt.com/docs/codex/cli
- https://platform.claude.com/docs/en/build-with-claude/vision
- https://code.claude.com/docs/en/cli-reference

The official guides support multiple images and explicit labels, warn about small
text/localization/resizing, and document request constraints. They do not establish
an optimal video frame-batching strategy for this task; that is being tested here.

## Separately registered surface follow-up

After the initial numeric/rendered results, retained verified package extracts were
located on a3950x. A supplementary `surfaces` condition repeats only Spire section
04 for all three models, adding partial static physics surfaces and source-centered
views. This adds evidence as well as presentation; it is not a pure rendering
ablation and does not change the four original conditions. The source crop is
centered on supplied landmark S474 / volume S044, not a registered player pose.

99 available shape assets decode; 107 declared assets are absent and 8 are refused.
Terrain wrappers and dynamic objects are excluded. Source compound 80d2a272 has
2,335 instances. The supported subset yields 2,854,190 visualization triangles;
905,744 intersect the broad source-centered crop, and 168,552 satisfy the tighter
detail crop. Convex hull triangulation is a visualization of decoded vertices,
not recovery of original render topology or active collision. Source hashes and
all exclusions are retained. No new packet/capture answers are provided.

## Complete-video expansion (authorized 2026-10-21)

The user requested both complete videos with all three models. Run 15 Guardian chunks and 12 Spire chunks per model (81 additional calls), including cinematics, menus, and post-mission portions. Use individual 1 fps frames, the same authored-volume/object atlas and package JSON, and a combined observation/spatial pass. This is a practical common baseline selected from successful individual-frame pilots, not a claim that it is universally optimal. The staged pilot remains a separate comparison. Partial physical surfaces are a separately selected Spire follow-up, not part of this baseline.

Each lane processes chunks sequentially in fresh CLI contexts. Supply the prior endpoint, last eight events, last three movement segments and open questions, explicitly labeled as previous model output, not ground truth. Preserve 10-second leading/trailing context around 100-second cores. Publish every original chunk and derive core-owned timelines without silently editing claims. Do not reuse pilot answers because these full-run prompts and continuation inputs differ.

Bound each full-run prompt to roughly 12 focused static tool calls and six supplemental image reads; all one-second frames are attached already. This tool-budget guidance is a prompt change from the format pilot and must not be presented as an otherwise identical timing comparison. Tower/cinematic content must not be forced into the mission atlas. No audio is supplied.

Keep transport failures and retries separate from content quality. Preserve failed attempts; lossless extraction of a complete final JSON object from prose or a partial preceding draft is allowed only with an explicit recovery receipt and raw-result hash. Stream CLI logs during execution. Stop a lane on explicit rate-limit errors or insufficient disk; generic transport/capacity failures may be retried with identical inputs, retaining attempt evidence.

## Additional coordinator-side source check during complete-video processing

Before the full-run workers reached Spire's ending, an independent reverse index
of the supplied sequence bindings found a second duplicated subtitle/audio asset:
Spire resources `80d00a85` and `80d00a88` both refer to `80d00ac4`, subtitle
`80d00ac9:d9de6a57`, through controllers `3d68033c:5:34` and `:5:37`. Their eligibility
and actual use in this video are unresolved. This is an additional diagnostic
for the ending, not a preregistered pilot score or proof either path executed.
The index is coordinator-only and is not added to candidate input workspaces.

## Focused cross-model ending review (post-hoc)

Opus's complete Spire ending contains an identifiable source-grounding gap in its
causal account. Run two separate `cross_review` calls, Sol and Astra, on Spire
chunk 11. Supply the unmodified Opus ending answer as frozen observations plus
candidate explanations, all 67 individual frames, and the ordinary atlas/package
exports. Require the events to remain exactly unchanged while auditing causal and
spatial hypotheses. Do not disclose the coordinator's null-sequence or timer
findings in their prompts. The full-video workers remain isolated from these
review results. This selected follow-up tests whether focused source review can
correct an observed failure; it is not a blinded random-sample quality score.

The Sol and Astra reviews both independently found the null sequence bindings,
the remaining-value/initial-duration distinction, and the duplicated subtitle
producer. Add an Opus fresh-session self-review with the identical `cross_review`
input/task as a control. This checks whether the focused review task itself can
produce the correction without switching models. The condition name is retained
for comparable receipts; this third call is explicitly a same-model control.
