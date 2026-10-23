# Antigravity walkthrough-analysis pilot — 2026-10-18

Research only; no server, mission, or presentation policy changed. The user
requested a practical subscription-backed video experiment and subsequently
selected Gemini 4 Argon for substantive analysis.

## Access and experiment design

- Installed `agy models` listed `gemini-3.8-flash-high` and
  `gemini-4-argon-high`. Both executed through the existing signed-in CLI.
  No credentials were extracted and no separate API key was configured.
- Default headless runs rejected tool permission requests and returned an empty
  response even with `status: SUCCESS`. Check `denied_actions`, tool results,
  and response content; process exit status alone is not evidence of analysis.
- Authorized trials used an isolated ignored working directory, `--sandbox`,
  `--dangerously-skip-permissions`, bounded `--print-timeout`, and explicit
  read-only task restrictions. This flag approves tools broadly; the prompt is
  not a filesystem isolation boundary. No account/configuration files were
  provided to the models.
- `read_url_content` on the previously retained Shrine video
  <https://www.youtube.com/watch?v=_EMxzwhLvOY> returned ordinary HTML with
  `playabilityStatus: LOGIN_REQUIRED`, requesting a bot-check sign-in. It did
  not deliver video or audio. Argon's tool review did not establish a native
  remote-video reader. The CLI's advertised tool inventory also need not equal
  the subset actually exposed to the selected agent.
- Local `view_file` successfully supplied video frames. Flash also transcribed
  an unfamiliar synthetic WAV utterance exactly. This checks local media
  access; it does not establish accuracy on overlapping gameplay sound/music.

## Actual retail sample

Used a previously saved 60-second Siege of the Warmind walkthrough segment,
nominal original seconds410–470, from
<https://www.youtube.com/watch?v=DPwD2PomI74>. The source is a December9,2014
hard-mode walkthrough. Its provenance and original video SHA256 are retained
in [the earlier reference receipt](../captures/rpcs3/analysis/20261011-siege-retail-entrance-reference/core-console-reference.json).
This is footage evidence, not a PS3 network-capture oracle or proof of normal
difficulty timing.

The original local MP4 has a video stream and **no audio stream**, independently
checked with `ffprobe`. Models were not told the track count before the blind
video pass. Both explicitly reported visual/subtitle evidence without claiming
to hear it. A later public `yt-dlp` fetch succeeded without login/cookies; only
the matching audio interval was downloaded and converted to mono16k PCM.
Prior video segment-copy and fresh audio extraction share an intended origin;
frame-exact audiovisual synchronization has not been established.

The blind video pass preceded any package data. The subsequent package inputs
contained identities, authored points, explicit F29-to-F58 edges and decoded
volume geometry. Our server scripts, current VO policies, native trial results
and the other model's answers were withheld from Argon.

## Observations and review

Both video readers identified these subtitle windows, relative to the clip:

| Window | Paraphrased cue | Observable context |
| --- | --- | --- |
| 00:00–00:01 | Locate the controls and check Rasputin | Already active at clip start; onset and its preceding event are outside the sample. |
| 00:18–00:19 | Warning that something is wrong | Approach to console, screens turning on and cycling, then red/amber screens. |
| 00:32–00:36 | Identify Omnigul and call for her defeat | Hive effects, visible living boss, objective update and initial attacks. |

The coordinator independently inspected extracted frame sheets. Flash initially
invented an interaction-completion interpretation without identifying an input
prompt and attributed two lines to Ghost from memory. The
[Ishtar transcript](https://www.ishtar-collective.net/transcripts/siege-of-the-warmind)
attributes these passages to Eris. Flash corrected those claims after targeted
questions. Argon's fresh video pass already distinguished absent visible input,
proximity/timer candidates, possible sub-second input between sampled frames,
unknown speaker, left-censored opening speech, and a boss that remains alive.
This comparison is not a controlled model benchmark: the later prompt also
incorporated the prompting lessons learned from Flash.

Candidate exclusion must remain scoped: a living visible boss excludes its
death as the current trigger; later enemies do not rule out all possible
earlier-wave or offscreen prerequisite completions. A sparse frame sample is
not continuous controller-input evidence.

## Static geometry qualification

Inputs derive from the existing
[Siege source contract](../captures/ps3/analysis/20261011-siege-warmind-source/source-contract.json)
and its local verified extracts. The existing
`tools/package_trigger_volumes.py` decoder recovered the relevant volume
polygons. The introductory console controller is `a303830e:29:13`, config
`80cb9674`, with explicit source `a303830e:58:31`. Its final-phase counterpart
is `a303830e:29:15`, config `80cb9676`, source `a303830e:58:27`. They have the
same geometry but different phase scopes (`df5c4376` versus `c45781d8`).

The shared bounds are approximately `[-66.56,-27.76,-28.64]` to
`[-55.45,-16.62,-21.64]`. The console waypoint near
`[-63.06,-24.28,-25.41]` is a point, not the shape definition. The decoded
reference at config offset448 belongs to the component config, not object
container `80cb94e5`; Flash conflated those provenance identities in its final
explanation, so its prose is not itself a binary-source citation.

This demonstrates a route from a visually identified console event to scoped
static candidates. It does **not** establish camera-to-world registration:
no rendered environment mesh, camera calibration or measured retail player
trajectory was provided. Geometry also does not recover the original server's
enable conditions or the event-to-dialogue binding.

## Reusable prompting lessons

1. Start with a blind media pass. Require actual tool consumption and separate
   heard audio, visible subtitles, and inference. Identify uploader commentary.
2. Record timestamp intervals and clip-origin uncertainty; preserve speech
   already active at a clip boundary as an unknown onset.
3. Require visible evidence for button interactions, whole-wave completion,
   actor death and delays. Keep competing trigger candidates.
4. Then supply scoped source identities, explicit edges, volume geometry and
   authored points. Withhold our implementation to avoid circular validation.
5. For actual spatial matching, add labeled mesh renders and several camera
   views with common landmarks. Preserve separate phase instances even when
   their geometry overlaps. Report failed/ambiguous registration explicitly.
6. Validate speaker and asset identity against independent transcripts/package
   audio joins. Use more than one playthrough to distinguish travel-dependent
   triggers from encounter timers or animation callbacks.

Bulk clips, generated audio, raw model streams and prompts remain ignored under
`.d1/research/20261018-agy-video-probe/`. They are optional local run evidence;
the durable conclusions and original reference receipts are linked above.

## Argon audio/geometry follow-up and timing correction

Argon consumed the actual retail audio separately and distinguished the female
radio voice from the male uploader, console sounds, Hive effects/screams,
weapon fire and a reported late combat-score swell. It associated the console
candidate with the exact F29-to-F58 source edge and retained the ambiguity
between phase/spawn progression and a sense/damage-driven boss callout. It also
recognized a third overlapping final-phase volume (`a303830e:58:24`, referenced
by final `pt_end`, `a303830e:29:16`). This remains candidate ranking from visible
events plus scoped package data, not image-to-world mesh registration.

It correctly noticed an audiovisual mismatch but estimated an approximately
6.3-second offset that was **not** accurate enough to trust. The coordinator
independently fetched and accurately decoded source video seconds410–422:
first-four-second frame comparison at2fps/64x36 grayscale matches the old video
at offset0.0s (MSE0.659 versus1197.858 for the next0.5s offset). An accurately
decoded audio interval410–470 instead matches approximately9.94s into the old
stream-copy WAV by10ms RMS-envelope comparison. The first audio download had
preroll; sharing a requested interval did not establish synchronized files.

Consequently the old audio timestamps and Argon's derived original-time claims
must not be promoted into mission timers. Accurate re-decoding, waveform/visual
alignment and explicit timestamp uncertainty belong in the workflow. Model
recognition of words/sounds and model estimates of their timing are separate
claims. Music descriptions are also not identifications of installed sequence
controllers, track names or native argument values.

Argon then read the accurately trimmed audio. It reported only the tail of the
opening instruction, the warning and the Omnigul callout in the expected order,
and acknowledged that its earlier audio timestamps were unreliable. Its final
reported intervals were explicitly anchored to the visual subtitles, not a new
independent word-level audio alignment. The contextual audio/visual comparison
is useful; precise onset detection still needs separate measurement.

The compact [receipt](2026-10-18-agy-video-research/receipt.json) retains input
hashes, model/permission outcomes, byte-offset source checks and independent
alignment metrics. The decoded [console geometry](2026-10-18-agy-video-research/console-geometry.json)
retains scoped identities, explicit edges, polygons, transforms and source
hashes without tracking the video/audio or full extracted game assets.
