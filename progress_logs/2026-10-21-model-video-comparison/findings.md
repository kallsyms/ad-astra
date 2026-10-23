# Findings: image-based causal and spatial reconstruction

Both complete videos have now been processed by **all three models**, with
chronological observations, candidate causal relationships, and movement/location
estimates for every chunk. [Read the six complete reconstructions](complete-videos/README.md).

- **A Guardian Rises:** 23:34, 15/15 chunks per model.
- **The Garden's Spire:** 19:17, 12/12 chunks per model.
- **81/81 full-video executions**, plus 33 excerpt/format executions and three
  focused review executions: **117 completed**. No full-video execution retries.
- All 2,571 unique one-second source samples were delivered to each model, with
  overlap bringing full-video attachments to 9,213 across the three models.
- Input integrity: 3,612 source assets, 10,674 attachment references, 117 prompts,
  75 continuations and 5,632 static-file checks; **zero integrity failures**.

Coverage here means delivery and completed annotations, not exhaustive perception.
There is one retained nested-field omission and 143 review flags across all
executions, primarily coarse cause/effect overlap and known resource keys in a
controller field. These are not 143 fabricated identifiers. Eight responses needed
lossless extraction of their final JSON object; original responses are preserved.
Nine earlier unsuccessful attempts were retained: eight launcher/initialization
failures and one excerpt transport timeout.

**Practical result:** use timestamped frame chunks plus static source relationships,
then separately review important causal claims. Opus was faster here; Sol and
Astra were more careful on the inspected ending's source ambiguities. The study
does not establish a universal accuracy winner or exact camera-to-map registration.
No audio was supplied, so music and audio-only VO remain unmeasured.

The useful output is an evidence-qualified cue ledger plus a list of candidate
native producers. These models can distinguish interactions, objective changes,
subtitles and travel at useful granularity. They have not established an exact
player trajectory or uniquely reconstructed the server's trigger policy.

This comparison uses official Codex CLI (`gpt-6.1-sol`, `gpt-6-astra`) and Claude
CLI (`claude-opus-5-5`), all at high effort. It includes a matched input-format
study and a separately requested complete-video expansion. No production source
was changed and no RPCS3 testing was used. Captures and implementation code were
withheld from the candidate workers.

## Input format and workflow

Official [OpenAI image guidance](https://developers.openai.com/api/docs/guides/images-vision)
and [Anthropic vision guidance](https://platform.claude.com/docs/en/build-with-claude/vision)
support multiple labeled images, but do not establish an optimal video batching
strategy for this task. Both also describe visual limitations. The CLI interfaces
are documented by [Codex](https://learn.chatgpt.com/docs/codex/cli) and
[Claude Code](https://code.claude.com/docs/en/cli-reference).

The study compares numeric geometry, rendered authored-volume atlases, individual
frames, and separate observation/localization passes on the same two-minute
excerpts. A further Spire-only condition adds partial decoded physical surfaces.
See [the study plan](study-plan.md) and [candidate index](candidate-index.md).

The complete-video baseline supplies all one-second frames individually, keeps
the rendered atlas available, and requests both outputs in one pass. This avoids
making coverage depend on a model deciding which timestamps to seek. Individual
frames remain accessible for inspection. It is a practical choice, not a proven
universal winner: the single-run timing measurements include service latency,
transport interruptions and varying tool use. Contact sheets also produced useful
answers. The staged option costs an extra call but provides an explicit immutable
observation boundary; it remains attractive when source names could bias seeing.

Frames retain the original 640-pixel width with burned-in source timestamps.
Six-frame sheets are 1920 pixels wide. Neither representation restores details
lost in the original recording. One-second sampling can miss a button press,
short animation or subtitle onset; do not interpret an integer timestamp as
subsecond precision.

## Useful causal distinctions

The candidates distinguish Guardian's rifle approach from acquisition, the new
weapon HUD and the subsequent objective. They separate Spire's console prompt,
interaction progress, Ghost deployment, scan-result subtitle, alert subtitle and
travel objective. Several candidates explicitly read Guardian's initial ammunition
as 25/184, consistent with the independently inspected frame; the prior Flash
annotation had misread the reserve count. This detail is not required to infer
the mission trigger and should not dominate a quality score.

Source-backed hypotheses can be more precise than a visual narrative. Spire's
terminal suggestion has a matching F5 sequence and a native volume reference;
a missing F29 player-trigger row does not establish that the sequence cannot be
armed. The source graph also distinguishes arrival context from the later wall
trigger. These are useful candidates for code/RE investigation, not proof of the
producer's activation instant.

A particularly useful result is the Guardian warning ambiguity. Sequence
`80cb916f` has a delayed child referring to audio resource `80cb91d4`; standalone
sequence `80cb9170` refers to the same audio/subtitle asset. This was independently
checked against the export; see [the evidence](verified-sequence-ambiguity.json).
Recognizing the line and its location therefore does not uniquely select the
producer. Eligibility, dispatch and playback ordering remain unresolved.

## What video cannot establish by itself

The held-out capture analysis says Guardian's weapon grant publishes F5 controllers
19 and 23 together, although the cache cue becomes visible later. The Spire
capture likewise arms the terminal and approach sequences together earlier.
See [the prior capture comparison](../2026-10-18-argon-presentation-baseline/comparison.md).
Those examples separate server arming, native condition satisfaction, dispatch
and presentation. A plausible late proximity explanation is not a recovered
server publication boundary.

At Spire seconds 503–506, sampled views show a blue-lit circular assembly followed
by access to the rocky interior. The footage does not securely distinguish the
assembly's motion from camera movement, much less its controller. Some candidates
infer retraction more strongly than others. Preserve this as unresolved rather
than turning the nearby subtitle into a proven door-opening event. The later
Open the Gate objective need not refer to that same structure.

The Taken HUD notice at 499 seconds is real; it does not classify every subsequent
actor as Taken. The common prompt explicitly warns against that inference, unlike
the earlier Flash run. A corrected answer here is not an isolated demonstration
of model-strength improvement: prompts and static context also changed.

## Geometry results and limits

The shared atlas provides authored volumes, placed object origins, activity
points, package definitions and independently supplied region aliases. It is not
a complete floor/render/collision mesh. The supplemental physical-surface condition
adds 99 decoded source assets while excluding 107 absent and eight unsupported
assets; terrain wrappers and dynamic geometry remain absent. Its source-centered
crop is an additional selection cue, so this is not merely a rendering ablation.
See [the source coverage](surface-followup/index.json).

Naming a plausible source feature and finding its valid ID does not register the
camera to that feature. Different phases may overlap at the same XYZ, and named
region, streaming bubble and location-banner times may differ. Do not turn a
model's proposed point into a safe teleport coordinate or use it to assert a
particular volume crossing.

## Recommended next reconstruction workflow

1. Supply every sampled frame in bounded chronological chunks, with timestamps,
   overlap and an explicit modality contract. Add aligned audio/transcript evidence
   before attempting music or audio-only VO reconstruction.
2. Preserve observed events with source-frame references. Keep map associations
   and causal hypotheses separately revisable. An observation-first pass is useful
   when blinding against suggestive native names matters.
3. Supply verified region aliases, compact source relationships and several
   geometry views. Keep source existence separate from verified video association;
   retain phase/scope and unsupported shape coverage.
4. Carry observed endpoint and unresolved hypotheses between chunks. Never promote
   the preceding model's guessed map ID to ground truth.
5. Validate identifiers and event references automatically. Split coarse records
   whose cause/effect sets overlap before constructing a causal graph.
6. For each important cue, enumerate alternative producers and discriminating
   evidence. Use independent walkthrough timing, native expressions or captures
   to separate proximity, prior arming, delays, interaction and group-clear gates.
7. Treat the resulting ledger as a research index. Feed only reviewed producer
   contracts into implementation and meaningful offline behavior checks.

## Qualifications

No audio was supplied to these image-based runs. Subtitles can support dialogue
observations; music and audio-only VO recall are unmeasured. The preceding Flash
run did receive audio, so direct modality-wide recall comparisons would be unfair.
Public video version compatibility with the installed PS3 packages is not proven.

The inherited atlas index contains a stale sentence saying no sequence metadata
is provided; this trial actually supplies sequence exports, and the workers use
them. The manifest also retains original-source audio metadata while explicitly
marking the delivered modality as images without audio. Input files are preserved
exactly for reproducibility; future preparation should remove these contradictory
legacy descriptions. They are input-quality defects, not evidence that audio or
capture answers were secretly delivered.

[Execution audit](audit.json) checks references and preservation, not semantic
accuracy. Model confidence labels, agreement between models and counts of emitted
records are not ground truth. The study has one sample per condition and does not
support a statistically reliable model leaderboard.

## CLI evidence limitation

Codex 0.163.0's [JSON event mapper](https://github.com/openai/codex/blob/rust-v0.163.0/codex-rs/exec/src/event_processor_with_jsonl_output.rs) does not map image-view items into the `exec --json` stream. Its [event schema](https://github.com/openai/codex/blob/rust-v0.163.0/codex-rs/exec/src/exec_events.rs) likewise has no image-view variant. Consequently the audit's Codex tool counts cover logged shell/MCP/etc. events, not every image inspection. An absent image-read receipt is not evidence that a rendered atlas was ignored. Claude's explicit Read calls are observable separately. The geometry conditions establish availability; video image attachments establish delivery. They do not prove exhaustive perception. For a stricter geometry-consumption ablation, attach the selected map views directly or instrument app-server image-view events, and retain that as a new condition.

## Matched-excerpt measurements

All 24 main condition cells and the three physical-surface follow-ups produced
answers. The six staged cells each used two executions, so there are 33 successful
execution records. All six spatial passes preserved the preceding events exactly.
Identifier/time/event-reference checks found no structural errors in this pilot.
There are 53 review flags across execution records, mostly valid resource IDs
placed in controller-only fields and coarse causal records sharing cause/effect
IDs. These are not 53 fabricated identifiers or independently observed mission bugs.

| Model / excerpt | Numeric + sheets | Rendered + sheets | Individual frames | Observe then locate, total |
| --- | ---: | ---: | ---: | ---: |
| Sol / Guardian | 327 s | 1,024 s | 425 s | 1,013 s |
| Sol / Spire | 460 s | 343 s | 313 s | 1,008 s |
| Astra / Guardian | 310 s | 328 s | 666 s | 596 s |
| Astra / Spire | 326 s | 357 s | 359 s | 657 s |
| Opus / Guardian | 205 s | 265 s | 227 s | 527 s |
| Opus / Spire | 224 s | 285 s | 193 s | 523 s |

These are successful-attempt wall times, not controlled speed benchmarks. Sol's
Guardian numeric cell also had a separately retained 1,200-second failed attempt
with an explicit websocket idle-timeout/reconnect error; its successful retry
used the original inputs. Initial CLI launcher/sandbox failures are retained as
infrastructure attempts. Opus emitted prose or a preceding partial JSON draft in
three cells; the complete final JSON objects were extracted losslessly, with
original result hashes and pre-recovery receipts. No observation fields were
rewritten to make these trials pass.

Opus was faster in these six paired combined comparisons. Sol and Astra often
provided more explicitly qualified producer/eligibility alternatives. That is a
bounded qualitative finding, not a general capability ranking. For example,
Opus's Spire staged answer proposes an alarm-controller chain, while its own
alternatives acknowledge that no alarm can be verified without audio. Sol's
corresponding record keeps the alarm association explicitly tentative. Preserve
these qualifications when consuming the causal JSON; its confidence field does
not turn a primary hypothesis into an established event.

## Output and interval contracts need tightening

A full-run Opus Guardian chunk omitted `needed_to_discriminate` from one causal
record. The raw answer remains unchanged; the schema audit flags it and the
readable renderer explicitly says the field was not supplied. Parseable JSON
with the top-level keys present is not full contract compliance. A future
production annotation pipeline should use the CLI's supported structured-output
schema and validate every required nested field.

The inherited clip manifest uses an exclusive end time, while the task's prose
prints a start–end interval without spelling out that distinction. Several models
spend a tool call looking for the nonexistent end-second frame, then correctly
report its absence. State the first and last supplied sample explicitly in future
prompts. These endpoint notices, black/occluded frames and intervals between
one-second samples must not be conflated with an unprocessed chunk. Adjacent clips
overlap; full-video delivery is checked by the union of actual core sample times.

## A useful automatic source check

The coordinator's [source-reuse index](source-ambiguities.json) also finds the
Spire ending's charged-Eye subtitle/audio in two sequence resources, bound through
F5 controllers 34 and 37. The supplied exports contain one subtitle asset reused
across distinct sequences in each mission, and two Guardian / twenty Spire
sequence resources shared by multiple controller IDs. These counts describe the
exported subset, including shared context; they are not exhaustive mission-wide
coverage or proof all alternatives execute.

A subtitle-to-controller lookup should therefore return a candidate set with
scope and conditions, rather than silently selecting its first match. The small
[source indexer](experiment-scripts/source_ambiguities.py) demonstrates this check.
It was run by the coordinator after the pilot; its findings were not supplied to
candidate workers. The currently unresolved task is selecting an eligible native
path and its earlier arming event, not merely finding a matching string.

## Focused review catches concrete source mistakes

The selected Spire ending has a useful failure case: Opus's combined pass assigns
completion, quest, subtitle and timer effects to named completion sequences, while
the supplied bindings for F5 indices 35, 39 and 42 have `null_sentinel` resource
pointers. Those records provide no populated asset supporting the claimed effects.
Native completion signaling remains possible; it is the asserted resource-driven
chain that lacks evidence. The same answer promotes the first visible countdown
value, 28, into a duration candidate. See [coordinator review](semantic-review.json).

Three fresh review calls received the unchanged Opus ending, its 67 frames and
the same static inputs. The coordinator did **not** give them these corrections.
Sol, Astra and an Opus self-review all independently found the null bindings,
identified the duplicated ending subtitle producer, and recognized that 28 is a
remaining-time sample. All three preserved the original events exactly. Review
wall times were 315 seconds for Sol, 287 for Astra and 320 for Opus.

This supports a focused source-review step, including same-model review. It does
not isolate the benefit of a model switch: the task, fresh context and supplied
candidate all changed. The follow-up was selected after finding an error, so it
is not an unbiased estimate of how often review will catch mistakes elsewhere.

Sol and Astra kept the initial timer duration unresolved. Opus's self-review
instead proposed roughly 30 seconds and said static data suggested it, although
its own evidence notes that no timer definition is supplied. A fit to remaining
values can estimate expiry; it cannot alone recover the timer's start or initial
duration. Opus also favors button ordering from controller indices while admitting
that indices need not encode runtime order. Preserve these as hypotheses, rather
than converting the primary causal sentence into implementation policy.

The reviewers did not receive the preceding chunk's continuation file. Their
warnings that the boss's name or death onset is not established in the ending's
frames therefore identify a review-context limit, not a proven error in the full
run, which did receive previous-chunk context. Keep the relevant provenance when
handing a narrow interval to a reviewer.

## A transient door change missed by one full pass

At Spire 568/574 seconds the circular gate has a solid patterned face; at 590/591
it presents a dark aperture, and the patterned face is visible again at 603.
The [reviewed frames](visual-spotchecks.json) support an appearance change, without
proving traversability or a particular native object identity. Astra records both
changes and proposes an enemy-entry cycle at low confidence. Sol does not explicitly
record the cycle. Opus instead says the gate stays closed whenever visible, including
590, then uses that claim to support a gate-until-ambush-completion hypothesis.

This illustrates why objective/subtitle reconstruction alone is insufficient for
mechanic reconstruction. Retain and review transient door, VFX and actor-entry
changes independently of the objective story. Model disagreements can select
useful review intervals; they do not themselves decide which interpretation is true.

Astra's independent full-video ending pass also identifies the null bindings and
both subtitle producers without seeing the coordinator's review or another model's
answer. It preserves animation-versus-delay alternatives and does not derive an
initial countdown duration from the first visible sample. On these selected
source checks, its initial account needs fewer corrections than Opus's. This is
a bounded comparison of the inspected ending, not a score for every event.

The physical-surface follow-up still ends with null player XYZ for all three
models. Each associates the ending with Iron Line/map 9 from the visible banner
and independently supplied alias, while leaving exact passage/volume membership
unresolved. It does not demonstrate camera registration or a localization gain
over the ordinary atlas. The most clearly verified benefit in this trial comes
from source relationships and explicit ambiguity checks; a more complete rendered
mesh should be evaluated separately before investing in a larger geometry pipeline.

## Practical choice for the next mission

Use 100-second core chunks with ten seconds of overlap on each side and attach
every one-second frame. Keep a directory for targeted reinspection, rather than
relying on autonomous seeking for baseline coverage. Carry the observed endpoint
and explicitly labeled hypotheses forward. Add timed transcript/audio evidence
when the goal includes music or speech not visible as subtitles.

For a time-sensitive first annotation, Opus was the faster option in this sample.
Its output needs a separate source/causality review. Astra is a reasonable default
reviewer based on the inspected door and ending cases, while Opus self-review also
caught the main binding mistakes. Sol also caught those mistakes in focused review;
these checks do not establish that it adds enough unique value to run all three
on every future chunk. Keep multi-model disagreement useful as a review selector,
not as a majority-vote truth source.

Require separate records for objective changes, door/device changes, actor first
appearances, interaction acceptance, subtitle onset, and mission completion. The
reviewer should challenge empty sequence bindings, reused subtitle assets, phase
and scope mismatches, controller-index ordering, and countdown duration inferred
from remaining time. Do not let a plausible objective story overwrite an observed
short-lived door animation. A targeted denser sample may resolve a genuinely
missing transition, but the gate miss here occurred despite available frames.

There is no demonstrated universal winner between contact sheets and individual
images, or between combined and staged prompts, from one run per excerpt/condition.
The recommended format prioritizes explicit delivery and auditability. The staged
workflow remains useful for blinding observations; the focused review remains
useful for checking inferences. They solve different problems.

Sol's completed independent Spire ending likewise identifies the null final binding,
retains both matching subtitle producers, and distinguishes visual processing delay
from a proven configured timer. Thus both Codex models supplied these important
qualifications in their ordinary full passes. This strengthens the case for a
source-focused reviewer, while leaving the overall model ranking unmeasured.

## Selected full-video comparisons

These cases were inspected after seeing outputs and are **not** an unbiased
accuracy benchmark. Original answers and coordinator judgments remain separate.

| Check | Sol first pass | Astra first pass | Opus first pass |
| --- | --- | --- | --- |
| Spire circular door changes appearance around 590, then returns by 603 | Does not explicitly record the cycle | Records both changes; causal explanation remains tentative | Says it stays closed, contrary to inspected frames |
| Spire ending completion-sequence resource is null | Explicitly qualifies the binding | Explicitly qualifies the bindings | Assigns unsupported effects to completion sequences |
| Spire final subtitle has two candidate sequence producers | Retains both | Retains both | Does not retain both until focused review |
| Configured mission-end timer duration | Left unresolved | Left unresolved | Overinterprets first visible remaining value in initial account |
| Focused review of unchanged Opus ending | Catches the binding/timer/duplicate-producer issues | Catches the same issues | Self-review catches the same issues, but still hypothesizes roughly 30 seconds |

See [source review](semantic-review.json), [reviewed frames](visual-spotchecks.json),
and the original [Spire outputs](complete-videos/README.md). These examples favor
explicit source verification and challenge the inference that a fluent narrative
is already a usable encounter specification.

## Complete-video execution totals

Each duration is the sum of successful sequential chunk wall times for that model/video, including tool/service latency. Independent video lanes ran concurrently. These are single observed runs, not controlled speed or cost benchmarks.

| Model | Guardian chunks / summed time | Spire chunks / summed time |
| --- | --- | --- |
| sol | 15/15; 78.6 min | 12/12; 67.8 min |
| astra | 15/15; 65.3 min | 12/12; 58.8 min |
| opus | 15/15; 30.6 min | 12/12; 35.2 min |

See [execution summary](execution-summary.json), [input integrity](input-integrity.json), [schema/reference audit](audit.json), and [all candidate prompts and outputs](candidate-index.md). Bulk frames and CLI streams stay ignored; selected reviewed frames, static source exports, exact prompts, input hashes, raw answers, and readable views are retained here. No production code changed and no emulator was used.

[Artifact validation](validation.json) passed. The retained schema omission and review flags are documented limitations, not hidden by rewriting model outputs.
