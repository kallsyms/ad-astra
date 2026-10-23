# Squad placement, portal matching and local door causality

This Sol-only iteration improves the Iron Line result from "unassigned circular
entrance" to supported **portal-level squad associations**. It also identifies
local door control that must be separated from the unknown squad-activation rule.
No RPCS3 or production server behavior was changed.

## Findings

| Retail episode | Spatial association | Native candidate squads | Remaining ambiguity |
| --- | --- | --- | --- |
| Opening combat, 541 onward | Distributed lower points and high placements | `db9e22b4:1:7` / `:1:12`, `sq_wave_1_a/b` | Specific actor-to-squad assignment is unresolved. |
| Hatch episode around 590 | Elevated southern approach, anonymous portal P | `db9e22b4:1:13` / `:1:14`, `sq_wave_2_a/b` | Candidates share the entrance; individual membership and demand counts are not established. |
| Hatch episode around 627–630 | Rock-enclosed eastern passage, anonymous portal Q | `db9e22b4:1:15` / `:1:16`, `sq_wave_3_a/b` | Same limitations; later contacts may include survivors or other groups. |

These are evidence-backed associations, not measured actor identities or an exact
camera solution. The observer's numerical confidence scores are uncalibrated and
are not an accuracy metric.

![Refined source views of the two candidate entrances](images/refined-contact.jpg)

The blind Sol check received candidates **P/Q**, four proposed renders and 19
selected video frames, without squad names, wave order, previous answers, our
server script or capture evidence. It associated the first episode with P and
the second with Q using surrounding geometry: the raised approach/platform for P,
and the recessed rock passage, pillar base and foreground equipment for Q.
It explicitly rejected an exact camera registration.

The coordinator inspected source frames 574, 590, 626, 630 and 636. Frame
[574](images/0574.jpg) shows the raised approach; [636](images/0636.jpg) shows the
second entrance beyond the tall pillar's left side. These support the stated
landmark relationships. Repeated circular rims alone would not discriminate the
entrances. Read the original [blind answer](blind/answer.json) for counterevidence,
including unresolved pipes and imperfect equipment silhouettes.

## What changed in the source evidence

The earlier input graph omitted eleven squad definitions that were already
available in the October 13 `encounter-graph-squads.json` extraction. Their hashes
match the retrieved raw tags. Their member candidate transforms are all local
zero; the relevant world placement sources are **different arrays**:

- `8080132b` records at squad root `+0x24`: 48-byte point records, preserving
  position, quaternion and unknown fields. Wave 1 uses explicit points, with
  wave-1-b placements high near the authored `mc_door_a/b` objects.
- `80801465` records at root `+0x2c`: 144-byte placement regions. The independently
  recovered Winter's Run native consumer establishes position/radius and
  axis/extent. Wave-2 regions center near `(38.61,-164.71,63.37)` and
  `(36.05,-166.18,63.37)`; wave-3 regions near `(111.94,-86.01,58.86)` and
  `(109.98,-83.18,58.86)`.

The region pairings have substantial spatial separation. This provides a useful
join even without reconstructing every video camera: video landmarks → portal
candidate → nearby native placement regions → compatible squad definitions.
Point/member counts remain separate from live population demand. External
placement overrides, tier selection and activation are still separate questions.

`tools/package_squad_spatial.py` now exposes both arrays through the ordinary
encounter exporter, retaining unknown fields. [Squads](squads.json) preserves
all eleven definitions, alternatives and placement sources. Fixed actor names
support the Psion/leg template associations; member name hashes support centurion
candidates. Unidentified templates were not silently labeled from their appearance.

Verified extraction recovered all 64 previously missing physics assets. The
renderer now decodes **140/147**, versus 79/147 before; seven remain unsupported.
See [scene coverage](scene-coverage.json), [verified blocks](blocks.json), and
[camera receipts](camera-receipts.json). This is still a partial physics scene:
no recovered retail materials, complete dynamic state or player-floor guarantee.

## Which event opens the door, and which event spawns the squad?

The destination map branch adds an important distinction. Map-9 placement table
`80d25524` places the same entity `80d33c2f` at:

- offset 32: `(30.6147,-154.0463,66.3661)`, near P;
- offset 416: `(97.9034,-93.7683,60.9247)`, near Q.

Its component 8, `80d33c32`, is definition `80802324`, runtime `80802635`.
The native semantics were previously recovered for Winter's Run, independently
of this video. Here the component is enabled, has **query radius 7**, authored
hold value **3**, no alternate query volume, and a nonzero local position source
approximately `(-8.006,0,0)`. Its entity binding connects the local component to
device input `808007d5` on component 3 (`808b2c8b`).

The prior native consumer admits unit kinds 9/12 with the queried death bit clear.
Presence requests device target 1 and refreshes a hold counter; absence can request
target 0 after the native-clock hold expires, subject to device guards. The
authored value 3 is **not established as three seconds**. Position-provider and
placement composition are required before claiming a world query center. Device
target polarity and a live loaded instance are not directly observed here.

Thus the static mechanism supports **units approaching → local door request**.
It does not justify **door opens → squad is created**. The nearby placements,
recovered local mechanism and video behavior make autonomous doors a supported
explanation; we did not prove the exact runtime request responsible for a frame.
The decoder now exports this as `proximity_device`, including the unresolved
position and timing boundaries. See [component fields](door-proximity.json),
[entity wiring](door-entity-components.json), and [nearby placements](nearby-placements.json).

The upstream squad activation predicate remains unresolved. The recording shows
apparent prior kills around 578 and 617, with subsequent arrival visibility around
590 and 627. Those endpoints do not establish full clearance, exact creation time,
a kill threshold or a fixed delay. The source squad arrays do not contain that
mission policy. Our existing script was withheld and is not evidence for it.
The next useful causal checks are independent authority/population observations
or another retail recording with different combat pacing, while preserving
membership and off-camera uncertainty. A generic native event decoder alone
cannot reconstruct original server policy that may not be in the client package.

## Execution, limits and reproducibility

The first named-candidate trial used 100 image attachments and a bounded Sol 6.1
medium-effort prompt. Its output recorder failed with ENOSPC. The coordinator
terminated only the owned worker; its already-written final JSON was recovered
and all input hashes were unchanged. Treat [that answer](named/answer-recovered.json)
as recovered evidence, not a clean completed execution. The truncated stream
remains ignored. Unused uv cache entries were pruned; active conversation logs
were untouched.

The subsequent blind Sol 6.1 medium-effort trial completed normally in **49.06
seconds**. Exact prompts, inputs, receipts and its CLI stream are preserved in
`named/` and `blind/`. The two trials differ in geometry, framing and sampling;
this is a workflow iteration, not a controlled estimate of model accuracy or cost.
The source remains [the same retail playthrough](https://www.youtube.com/watch?v=6z7JGuC9hj8).
Audio was not supplied. No new complete-video evaluation was performed.

Research preparation scripts under `scripts/` retain the original ignored layout
and configured extraction host; configure those paths to reproduce elsewhere.
They reuse the prior renderer and repository package decoders. Raw extracted tags,
full scene NPZs and bulk working state remain ignored. Small decoded evidence,
source hashes, block verification and selected images are retained here.

Tests use independent retained Winter native source spans and a compact Spire
point fixture. They check separation of world points/regions from local candidate
transforms, distinct point heights, retained unknown selectors, invalid extents,
proximity hold/radius separation and disabled settings. See `validation.json`
for exact checks. No server mutation or claim of a retail gameplay pass is made.

## Workflow lesson

Inspect dependency completeness and **all placement-source arrays before trying
more camera guesses**. Render from the candidate arrival areas, then use a blind
portal comparison with multiple surrounding landmarks. Exact camera fitting is
valuable when necessary, but portal-level matching already narrows squad identity
substantially. Trace local door behavior separately so an observed visual effect
does not become an invented server-side prerequisite.
