# Spawn-focused Sol trial and camera feedback prototype

The spawn-focused prompt recovered useful encounter observations that the earlier
broad Sol narrative omitted. The perspective tool produced views and source picks,
but **did not establish a retail camera position or identify native enemy squads**.
All three proposed camera registrations were rejected. Future iterations use
Sol 6.1 exclusively, as requested.

This trial covers only Garden's Spire video seconds **530–649**, sampled once per
second. It does not repeat either complete-video evaluation. The source is
[this retail playthrough](https://www.youtube.com/watch?v=6z7JGuC9hj8).
No audio was supplied, and no game/server state or RPCS3 session was changed.

## What improved

Both completed answers describe four clusters of observed enemy arrivals or
contacts, their visible composition, entry areas, deaths and uncertain clearance.
Four clusters do **not** establish four native waves: the second cluster may be
survivors moving around the room. Both leave native squad IDs unresolved and
avoid claiming a fixed spawn timer from one recording.

| Visible evidence | Interpretation supported | Still unresolved |
| --- | --- | --- |
| Objective visible at 531; ramp group visible at 541 | Ten seconds between those two sampled observations | Encounter arming and enemy creation times |
| Hatch has a solid radial face at 568/574, dark aperture at 590/591, solid face at 603 | Door state changes during combat | Exact transition time, native door identity and causal gate |
| Solid hatch face at 626; aperture and contact at 627; several actors at 628/630; solid face at 636 | A second observed opening/closing cycle associated with enemy arrivals | Whether this is the same hatch as the earlier view; exact squad membership |
| Psion label and health bar visible at 647 | Combat remains active near the end of the excerpt | Whole-group clearance and later encounter outcome |

The coordinator inspected the retained [selected frames](frames/0627.jpg), including
626, 627, 628, 630, 636 and 647. The earlier cycle was also reviewed in the prior
comparison. These checks support the door-state observations; they do not validate
every actor identity or kill timestamp in the model answers. In particular, the
answers differ on late kill attribution and some one-second endpoints. Preserve
those differences rather than silently merging them into an authoritative timeline.

The previous broad Sol answer omitted the transient hatch cycle. The new prompt
explicitly asks about spawn portals, delayed arrivals and clearance. This is useful
evidence for the prompting change, but context, effort and output format also
changed, so it is not a controlled measurement of prompt effectiveness alone.

- [Focused answer, readable](candidates/focused/spawn-ledger.md)
- [Camera-assisted answer, readable](candidates/camera/spawn-ledger.md)
- Each directory also preserves the exact JSON, final response, prompt, launch
  parameters, input hashes and completion receipt.

Neither answer identifies a readable dialogue subtitle in this interval. The
survival objective overlay is not dialogue. Image-only input cannot assess music
or audio-only VO.

## What the camera tool established

The prototype renders a proposed perspective camera, exports depth and source
instance IDs, resolves a clicked surface point, and numerically refines explicit
3D-to-image landmark correspondences. Six independent behavior tests cover camera
axes, clipping, occlusion, source picking, held-out landmark prediction and invalid
fits. These validate the tool's mechanics, not a match to the retail video.

![Retail sample and three unregistered camera proposals](images/camera-proposals.png)

The retail sample at 568 and the proposals illustrate the available evidence;
the three proposals are not three registered reconstructions of that frame.
The camera worker rendered three poses and performed a source/depth pick. It did
not establish reliable landmark correspondences, run a real-scene fit or validate
held-out retail landmarks. The completed review rejects all three registrations:
generic industrial geometry is insufficient, and the expected column, pipes and
circular hatch constellation was not matched. Player XYZ remains null.

The scene is a partial static physics reconstruction of compound `80d2596a`:
79 of 147 declared shape assets decode, 64 are missing from the supplied extraction
and four are unsupported. Dynamic doors, actors and textures are absent. A fully
covered depth image does not prove the scene contains all relevant geometry.
[Scene provenance](scene-provenance.json) records these limits.

There is also a separate source-coverage problem: all eleven referenced Iron Line
squad definitions `80d00660`–`80d0066a` are absent from the supplied graph's
definitions dictionary. Some named actor controllers exist, but that is not a
complete account of members, placement, entry routes or activation. This is an
export gap, not evidence that the game packages lack these resources.
See [input gaps](input-gaps.json).

## Execution and validation

The two initial high-effort explorations each reached the 1,200-second deadline
without a final answer. Their tool work and failure receipts were retained.
No explicit rate-limit or capacity error was reported; the timeout cause is not
established. Initial sandbox startup errors are separately described in the README.

Two bounded synthesis calls then completed using Sol 6.1 at medium effort:
86.33 seconds for the focused condition and 91.81 seconds for the camera condition.
They used the same 120 frame samples and native inputs. The camera synthesis also
received its three already-generated probes as image attachments. Effort, output
budget and delivery changed; these durations are not a model or tool speed ranking.

All 812 input-file checks across the four jobs passed; the 120 source-frame hashes
match across conditions. The earlier report's 1,224 hashed artifacts remain
unchanged. [Validation](validation.json) distinguishes provenance/structure checks
from visual correctness. Bulk CLI streams and the scene NPZ remain ignored;
stream hashes and paths are retained. Selected source frames, probe outputs and
camera receipts are preserved here. No Go or emulator checks apply to these
offline research-only additions.

## Next iteration

1. Complete placed scene geometry and the relevant dynamic door models/states.
   Export squad members, performance placements, entry routes and activation
   dependencies alongside the unresolved-reference list.
2. Give Sol compact landmark candidates and render/pick feedback. Fit explicit
   surface correspondences numerically and reserve other landmarks for checking.
   Do not ask it to integrate an indefinitely guessed camera trajectory.
3. After registration, project candidate portals and actor routes into the video.
   Compare entry direction, composition and timing before naming a squad.
4. Recover higher-rate original video for short door animations and motion tracks;
   the prepared 1 fps clips cannot supply missing intermediate frames. Compare
   recordings with different combat speeds to discriminate time and kill gates.

The render-and-refine approach is implemented as a prototype, but its localization
benefit remains unproven. The immediately demonstrated gain is a more explicit
spawn/door observation ledger with honest source and timing uncertainty.
