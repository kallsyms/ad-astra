# Independent Iron Line recording: spatial and causal cross-check

This continues the [squad/portal trial](../2026-10-21-squad-spatial-matching/README.md)
using a different uploader's complete retail recording. No RPCS3, game state,
mission behavior, or production server code was changed.

## Sources and controls

- **A:** Zack Gamer, [The Garden's Spire, Part 26](https://www.youtube.com/watch?v=6z7JGuC9hj8),
  uploaded 2017-05-30, 1,157 seconds; existing study source.
- **B:** VictorVeloDragon, [The Garden's Spire, Part 15](https://www.youtube.com/watch?v=VCHnQnq8nRI),
  uploaded 2023-07-29, 1,169 seconds; newly retrieved independent recording.

Both show the same mission and Iron Line chamber. Upload date does not establish
recording date or game version. Exact builds, platform and selected difficulty
are unverified; the second recording visibly has level-16 enemies. Treat exact
cross-version timing equivalence as an assumption, not a finding. Neither video
is a packet trace.

B was retrieved without account cookies as YouTube format 134, 640×360/30fps,
video only. The original stream hash is in [source.json](source.json). Accurate
seek to 420 seconds and selection of every 30th decoded frame produced source
seconds 420–650, with a nominal one-frame timestamp tolerance. Timestamp strips
are outside gameplay pixels. Full video and bulk frames remain ignored under
`.d1/research/20261021-spire-second-video/`; only compact evidence is preserved here.
No audio or music claim is made.

Three isolated official Codex CLI calls used **GPT-6.1-Sol, high reasoning**:

1. `observe`: 77 images at three-second spacing, no geometry, previous findings,
   other recording, server script, captures or native squad names.
2. `refine`: one-second windows 468–474, 486–516, 530–550 and 560–575, plus the
   same four anonymous P/Q physics renders from the previous blind trial. It
   receives no squad names, expected wave order or activation rules. The prompt
   does direct attention to candidate entrances; this is a focused review,
   not a repeat of completely unguided discovery.
3. `detail`: 48 frames at 720p/4fps over 498–510, challenging a possible
   cover-versus-door identity error from the second pass. This is explicitly
   adversarial review with the coordinator's suspicion supplied, not blind discovery.
   A bounded format-298 download avoided fetching another whole video; its hash
   and extraction clock are in [detail-source.json](detail-source.json).

Sandbox rules prohibit repository, prior trial and session-history reads. Inputs
are hashed before execution and checked after. Original observer answers are
retained rather than corrected in place. Preparation/launcher scripts are under
`scripts/`; they retain this experiment's local path conventions. The recorder
now terminates its owned process on a recording failure instead of silently
continuing after an output-drain error.

## Spatial cross-check and rejected inference

The focused Sol pass provisionally matched B 501–509 to anonymous portal **P**,
using the raised platform, exposed edge, cramped cover and nearby rock. This is
the same area previously associated with native wave-2 placement regions. It
retained Q as an alternative under incomplete geometry and rejected camera
registration. Treat this as corroboration of a **candidate combat/entry area**,
not independent proof of native squad identity or a witnessed portal departure.

The sparse review suggested a dark/recessed feature at 501–503 might become the
solid circular face at 507–509. Coordinator inspection of 720p/4fps footage
identified a likely object-identity error: the upright cover structure at
[502.50](images/b-502.50-720p.jpg) remains visible as cover at
[505.00](images/b-505.00-720p.jpg), while the actual circular hatch is to the left
after the camera turns at [505.50](images/b-505.50-720p.jpg).
A solid hatch and a living Centurion are both clear at
[506.75](images/b-506.75-720p.jpg). **Do not use these frames as evidence of a
closed/open/closed cycle or of an enemy crossing the hatch.**

The first pass had the middle menu context, whereas the focused pass deliberately
omitted 517–529. Consequently its claims about what occurs “post-menu” refer only
to the later 569–570 menu. Merge absolute timestamps with the first ledger rather
than interpreting that phrasing as absence of the earlier menu. The coordinator
verified the middle menu at 525. This is a context-handoff limitation, not a game
state reset.

The [high-resolution audit](detail/answer.json) agrees with this correction. It
tracks the beveled cover boundary and pipe-backed platform separately from the
large mechanically detailed hatch in red architecture. It reports **no observed
threshold crossing and no observed door motion**, while retaining the living
Centurion/solid-door observation. This is a rejected inference from the second
video's sparse analysis; it does not overturn the independently recovered native
proximity-controller behavior.

| Hypothesis under review | Second-recording result |
| --- | --- |
| Pipe/platform contacts belong near the wave-2 placement region | Provisionally corroborated spatial area; no registered camera or actor-to-squad identity. |
| Later contacts independently establish the Q/wave-3 entry | Not established; menu and camera gaps hide the entry. |
| Dark feature then solid hatch demonstrates door closure | Rejected object correspondence: early feature is cover. |
| Hatch must remain open until every emitted enemy dies | A solid hatch coexists with a living Centurion; no claim about earlier opening. |
| The first video's HUD-to-arrival offset is a reusable fixed schedule | Not justified; observed offsets differ, and visibility/activation clocks are distinct. |
| An exact ten-second delay or a full-clear trigger is recovered | Not established; apparent-defeat/contact intervals overlap but prerequisites remain unknown. |

## Timing comparison

These are **observation windows**, not bounds on actual actor creation or on the
first moment an off-camera actor could have existed. The defeat endpoints are
apparent local defeats; neither recording independently proves whole-group clear.

| Anchor | A, source seconds | B, source seconds |
| --- | --- | --- |
| First reviewed `SURVIVE THE AMBUSH` HUD | 531 | 470 |
| Last apparent opening-combat defeat envelope | 577–579 | 487–489 |
| Reviewed pipe/raised-platform contacts | 590–591 | 501–503 |
| Separation between those observation envelopes | 11–14 seconds | 12–16 seconds |
| Contact observation relative to first HUD | 59–60 seconds | 31–33 seconds |
| Later entrance | Q entry observed around 627–630 | Entry not observed; later contacts after menu |

B shows initial airborne actors at 469, before the HUD at 470. This is another
reason not to equate HUD onset with the script trigger instant. B's opening fight
uses much faster close combat/heavy attacks. Its later arrival is obscured by
black/menu frames around 516–530; the player faces other cover after returning.

The overlapping defeat-to-contact ranges are compatible with a combat-dependent
release followed by a short delay/travel, but do **not** identify a ten-second
constant, full-clear predicate, kill threshold, or timer start event. Different
HUD-to-contact intervals weaken a naive fixed *observed-arrival* schedule. They
do **not** falsify an unseen fixed activation schedule: camera visibility,
movement, pathing, version differences and hidden actors remain confounders.
See [comparison.json](comparison.json) for machine-readable endpoints and limits.

## What this can and cannot confirm

The first observer correctly refused to invent arrivals during menus or camera
turns. However, sparse sampling omitted useful pipe-hatch evidence, and its chosen
follow-up windows emphasized objectives and the exit gate rather than the troop
entrance. A spatial experiment needs deliberate inspection of each candidate
portal's visible intervals, including closure after units have left. Generic
"find the waves" prompting is not enough.

The later contacts in B cannot independently confirm a Q spawn or a wave-3
activation rule. Fighting near a known portal after a menu is not evidence of
having emerged from it. Do not promote combat location to entry location, or
count a newly visible survivor as another wave.

Retain the previously recovered native distinction: proximity-device input and
population demand are separate systems. The native component can explain local
hatch behavior; it does not recover the upstream kill/timer predicate.

A third useful recording would deliberately preserve the relevant entrance in
view across a slow last enemy kill and the next arrival. Longer, differently paced
combat is useful only when it also preserves the causal endpoints. These two
recordings support a narrower squad/portal association better than a complete
activation specification.

## Execution and checks

All three Sol calls completed with exit 0, parseable JSON, no recorder error and
unchanged input hashes: observe 141.33s, refine 159.48s, detail 63.85s. The original
outputs and prompts are retained under their respective directories. Coordinator
review covers the documented timing anchors and the full-resolution door/cover
identity examples; model assertions are not silently promoted to ground truth.

Interval subtraction was checked independently. Research scripts compile, and
`git diff --check` passes. Prior report manifests remain unchanged: 1,224 artifacts
in the complete-video comparison, 64 in spawn/camera, and 54 in squad/spatial.
No production-code tests or emulator run were needed for these research artifacts.
`validation.json` records these checks; `artifact-hashes.json` seals this report.

Download shapes (no cookies or account-token extraction):

```sh
uv tool run --from yt-dlp yt-dlp -f 134 -o source.mp4 \
  'https://www.youtube.com/watch?v=VCHnQnq8nRI'
uv tool run --from yt-dlp yt-dlp -f 298 \
  --download-sections '*00:08:18-00:08:30' --force-keyframes-at-cuts \
  -o portal-detail.mp4 'https://www.youtube.com/watch?v=VCHnQnq8nRI'
```

The detailed section is reencoded by the downloader. Extracting every 15th frame
from its 60fps output yields the reviewed 4fps sequence; source time is section
start 498 plus the sampled-frame ordinal divided by four. The 360p full-source
502-second image and the 720p section's 502-second image were visually checked for
clock alignment. Preserve original source IDs and timestamp provenance when
reusing the compact evidence.
