# Argon video-to-script baseline experiment — 2026-10-18

Status: prepared, but **no model implementation or comparative model result yet**.
The installed CLI stopped initializing during this session. Even independent
plain `agy --help` / `agy models` controls hung, without the additional macOS
sandbox. `codesign --verify --verbose=2` reported a valid executable satisfying
its designated requirement. No trial emitted an `init`, model response or tool
call. Owned stalled processes were terminated. The user was asked whether a
macOS approval dialog is present or the CLI works from their terminal.

## Design

Compare A Guardian Rises and The Garden's Spire. Argon High is to inspect the
entire public walkthrough and directly edit an isolated copy of the mission's
Go/JS implementation. No RPCS3, emulator driving or live-server validation.

- [Guardian walkthrough](https://www.youtube.com/watch?v=ZPjk3nulFu8): 1,414 seconds,
  uploaded 2017-02-19, TransformersFan5000.
- [Spire walkthrough](https://www.youtube.com/watch?v=6z7JGuC9hj8): 1,157 seconds,
  uploaded 2017-05-30, Zack Gamer.
- All footage was downloaded publicly without login/cookies and continuously
  decoded into consecutive three-minute sections: eight Guardian, seven Spire.
  Video is sampled at one frame per second; matching mono audio is extracted
  from each same muxed segment. Receipts preserve file hashes and time origins.
  Sparse visual sampling cannot prove a brief interaction did not occur.
- Coordinator spot-checks of Spire's opening/ending confirm mission arrival and
  ending. Full model consumption of either video has **not** occurred.

The baseline is current gameplay code with Guardian `seq_d_*`, `seq_m_*` and
`seq_drone_*` commands, Spire explicit presentation calls/allowlist and Spire
music update removed. Gameplay collision dispatch, objectives, light/weapon
choreography, cinematics and actor performances remain. This is deliberately
not presented as the historical naive implementation. Guardian's primary
presentation policy is Go-owned, so restricting edits to `guardian.js` would
not be a fair test.

Separate source copies omit `.git`, tests, captures, credentials, notes and
progress logs. Generic helpers and other missions remain available as reference.
Mission-scoped static exports include controller bindings, geometry/relationships,
F5 choices, and exact subtitle/sequence metadata. The package inventory resolves
49 Guardian and 58 Spire non-null sequence roots; the reported remaining
`ffffffff` entries are null references, not missing assets. Full subtitle text
and all media remain ignored local research data.

The planned outer sandbox denies the original repository, Codex history, SSH
files and sibling trial. The CLI also receives its normal `--sandbox` flag.
Tool calls must still be audited. If the outer wrapper is changed after startup
recovery, record that explicitly; prompts alone do not enforce isolation.

## Prepared independent checks

The current production tree passes both existing bounded checks:

- `TestGuardianWeaponGrantKeepsIdentityAndRetriesPublication`
- `TestVenusMarsRetailSpireWakeRetainsMusicAgeBeforeVoice`

The stripped source compiles (`go build ./v2/internal/bap ./v2/internal/game`)
and fails both presentation checks as expected, emitting none of the required
presentation transitions. These checks use actual serving paths and held-out
retail fixtures; neither is a whole-mission replay.

A separate ignored probe decodes original Guardian F29 incidents and exercises
the owned incident handler from an initialized cutoff. Seven of eleven current
production probes emit the nearby recorded VO controller. Four do not. These
are exploratory boundaries, **not four established bugs**: full predecessor
chronology, all prerequisites and exact timers are not replayed. In particular,
three incidents belong to named narrative collision triggers absent from the
current explicit dispatch table. They are useful checks of whether the video
reconstruction discovers collision-owned presentation rather than attaching
all dialogue to broad objectives. The oracle findings were not included in
worker prompts.

The full Guardian timeline exporter decoded 519 F5 observations and 1,813
original inputs with zero failures; 47 non-repeat narrative-controller changes
are retained separately. Observed adjacency does not establish complete causal
conditions. Evaluation must separate matching assets, source/controller identity,
producer/event correspondence, publication behavior and exact timing.

## Resume and evidence

[Receipt](receipt.json), [Guardian prompt](guardian-prompt.md),
[Spire prompt](spire-prompt.md), and the two media receipts preserve the intended
experiment. No production source changed.

Optional local working evidence:

- `.d1/research/20261018-argon-baseline/`: preparation/launch scripts, compressed
  source baselines, input hashes, original capture-derived timeline/probes,
  stripped-test output, startup diagnostics and media receipts.
- `/tmp/d1-argon-baseline-20261018/{guardian,spire}`: isolated editable source,
  `TASK.md`, scoped static data and all video/audio parts.
- Build host: `~/d1-argon-baseline-20261018/` on the existing agreed `a3950x` host;
  production `evaluation`, stripped `stripped-evaluation`, and independent probe
  artifacts. These are compilation/test workspaces, not gameplay instances.

After the CLI works again, run the ignored `launch_trials.py`. It accepts the
already-prepared media directories, requests `gemini-4-argon-high`, and starts
fresh conversations. Confirm nonempty initialization and actual media tool
consumption. Preserve both workspaces and output hashes **before** exposing any
capture results. Then apply each frozen candidate in a separate evaluation
copy, compile, run the relevant existing capture test and collision probes,
review prerequisites for any probe miss, and compare video cue coverage with
the current implementation. Do not feed oracle failures back into the blind run
or present a tuned second pass as the initial result.

## 2026-10-18 follow-up: Gatekeeper resolved; blind trials running

The user cleared the pending macOS Gatekeeper approval. Both official `agy`
invocations then initialized using `gemini-4-argon-high` and successfully read
all supplied video and audio parts: eight pairs for Guardian, seven for Spire.
A completed media tool call establishes delivery to the model, not independently
verified comprehension of every frame or sound.

Two interruptions occurred before implementation. Local disk exhaustion stopped
the initial Guardian process; inactive build binaries were copied to the agreed
NAS archive, hash-verified and removed locally to recover approximately 394 MiB.
Guardian resumed in the same conversation without oracle feedback. Spire later
returned an OAuth authentication error; resuming through the official CLI in the
same conversation worked. No credentials were extracted or modified. These are
workflow interruptions, not reconstruction-quality results.

The original-repository sandbox denial was verified. The initial sibling-path
rule used `/tmp`, whereas tools use `/private/tmp`, so that particular denial
was ineffective. Continuations correct it. Actual tool paths and shell commands
are being audited; no sibling/oracle access has been observed. Do not describe
the initial sibling isolation as enforced.

Independent full-recording inventories contain 35 distinct active Guardian
narrative controllers and 21 Spire controllers. Presence in generated code will
be reported separately from execution under original inputs, and activation
packets separately from audible onset: native sequences can be armed before
some of their dialogue is heard. Capture adjacency alone does not establish a
producer boundary. No RPCS3 or live gameplay is involved.

## 2026-10-18 final addendum: both candidates evaluated

The trial is complete. [Final comparison](comparison.md) supersedes the pending
statuses above without rewriting this experiment's history. Both frozen candidates
compile; both fail their bounded held-out capture check. Guardian matches three
of eleven selected collision cutoffs versus seven for production. Spire additionally
breaks readiness and command capabilities; a separately documented diagnostic
repair passes gameplay checks but still fails presentation semantics.

Original observation ledgers, final candidate reports/patches, continuation prompts
and evaluation results are preserved here. The Guardian final report overwrote
more accurate earlier observations with incorrect timestamps and IDs; read the
comparison before relying on either model's reports. No production source was
changed or candidate merged. No dynamic gameplay was used.
