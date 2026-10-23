"""Sol-only focused spawn ledger, with and without an interactive camera supplement."""
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
import hashlib
import json
import shutil
import sys

ROOT = Path(__file__).resolve().parent
REPO = ROOT.parents[2]
sys.path.insert(0, str(REPO/"progress_logs/2026-10-21-model-video-comparison/experiment-scripts"))
import run_trials as runner

WORK = Path("/private/tmp/d1-spawn-camera-20261021")
BASE = Path("/private/tmp/d1-model-video-20261021/assets/spire/geometry")
PROMPT = """Analyze retail Destiny 1 Garden's Spire video seconds 530 through 649 inclusive, sampled at 1 fps. Focus on enemy arrivals, successive waves, entry/spawn locations, observed delays, enemy deaths, door/device changes and visible subtitle cues. No audio is supplied. This is a research annotation task, not server implementation. Do not play the game, access the web, prior model outputs, captures, or files outside this workspace. Inputs are read-only; write only scratch/ and your final answer.

Every sample is attached. The 26-pixel top strip is an external timestamp; the original gameplay image below it is 640x360. Distinguish first visibility, entrance through a door, drop/jump from a platform, spawn animation, and proven creation. Track visible enemy groups across changing viewpoints without counting a reappearance as a new wave. Record composition as lower bounds when occluded. Identify the last clearly observed kill separately from a proven whole-group clear. A single playthrough interval does not establish a fixed timer or a kill threshold. Derive intervals only from cited observations; unknown start/kill times remain unknown. Do not subtract an unseen event's guessed timestamp to invent a precise delay. Death, entry and subtitle intervals may overlap.

Use the package graph to propose squad/controller identities based on composition, spatial entry, phases and dependencies. Preserve alternate candidates; a native name alone is not a visual match. Distinguish a squad's authored origin from a portal it traverses and from the first observed actor position. Three named waves do not prove every visual arrival belongs to one of exactly three waves. Do not assume a nearby objective point is the door pivot. Dynamic door objects and static collision geometry are different data sources. Native trigger publication can precede visible presentation. Preserve unanswered timing and group-selection questions.

Static input: geometry/index.json, map-9.json and atlas views, encounter-graph.json, sequence-bindings.json, sequence-metadata.json, controller-parameters.json. Read source relationships, not our current server implementation. Sources are incomplete. Missing geometry is not open space. Current native region aliases are context, not a discovery. Exact player XYZ must stay null unless independently registered; proposed camera poses may be numeric but must remain labeled hypotheses.

Produce JSON with these required top-level keys:
events: list of {id,start_seconds,end_seconds,kind,description,evidence_frames,observed_vs_inferred,uncertainty};
movement: list of {start_seconds,end_seconds,description,region,map_bubble,feature_ids,controller_ids,confidence,uncertainty};
causal_hypotheses: list of {effect_event_ids,candidate_cause,cause_event_ids,evidence_frames,feature_ids,controller_ids,support,confidence,alternatives,needed_to_discriminate};
coverage: {frames_inspected,unseen_intervals,audio_available:false,limitations};
last_location: {time_seconds,region,map_bubble,visible_landmarks,player_xyz,uncertainty};
unresolved: list;
waves: list of {id,first_visible_interval,entry_observations,composition_lower_bound,possible_existing_actors,squad_candidates,portal_or_spawn_candidates,last_observed_death_interval,clear_status,delay_measurements,subtitle_event_ids,confidence,missing_evidence};
camera_trials: list of {render_receipt,reference_frames,landmark_matches,mismatches,held_out_checks,accepted_or_rejected,reason};
spatial_conclusions: list of {claim,evidence,source_ids,status,alternatives}.

Use integer source-video timestamps and explicit nulls for unknown intervals. Label delay_measurements by both endpoint events and distinguish measured elapsed time from a proposed engine policy. Give enough detail for a reviewer to trace each claimed group arrival back to frames and source rows. Paraphrase visible speech. No music or inaudible speech assertions. Do not omit visible changes merely because source identity is uncertain. End with only the JSON answer.
"""


def workspace(model, mission, chunk, condition, stage):
    assert model == "sol"
    tag = "sol-spire-spawns-" + condition
    path = WORK/"jobs"/tag
    (path/"scratch").mkdir(parents=True, exist_ok=True)
    runner.link_tree(WORK/"assets/frames", path/"frames")
    runner.link_tree(BASE, path/"geometry")
    prompt = PROMPT
    if condition == "camera":
        for name in ("room.npz", "room.json", "camera_probe.py", "initial-camera.json"):
            shutil.copyfile(WORK/"assets"/name, path/name)
        prompt += """\nInteractive perspective supplement: room.npz + room.json contain incomplete physical surfaces for map 9. Use camera_probe.py to test at least two candidate perspectives, up to eight render calls. Tool usage:
uv run --offline --with numpy --with pillow --with scipy python camera_probe.py render --scene room.npz --camera scratch/pose.json --output scratch/probe --features geometry/map-9.json
uv run --offline --with numpy --with pillow --with scipy python camera_probe.py pick --render scratch/probe --pixel X Y
uv run --offline --with numpy --with pillow --with scipy python camera_probe.py fit --landmarks scratch/matches.json --output scratch/fit.json
Read the tool's docstring/help and source as needed. initial-camera.json is a coordinator-chosen, UNREGISTERED starting view facing the general authored door area; it is not extracted from the video. Adjust eye, yaw, pitch, roll and vertical FOV to test geometry. Inspect generated PNGs; clean .png has no overlays, -labels.png shows source origins including ones hidden behind surfaces. Those overlays are not proof a particular rendered mesh belongs to that controller. Pick returns a static source instance, not a native gameplay actor or door identity. Fit requires at least six noncoplanar 3D-to-image point correspondences; only use genuine matching landmarks, never fabricated correspondences. Preserve unused landmarks for an independent check. Reject a pose that fits one landmark but contradicts surrounding geometry. No need to force a successful pose; clearly state any failed registration. Do not mistake the synthetic camera for an observed player position. HUD/weapon hands and dynamic actors are absent from renders; compare static edges and relative geometry. Limit expensive source queries to about 12 focused calls beyond the camera loop.\n"""
    else:
        prompt += "\nThis focused-ledger baseline supplies the existing authored atlas and native definitions, without the added physical surface/camera tool. Do not generate new geometry renders in this condition. Limit source exploration to about 12 focused calls.\n"
    (path/"TASK.md").write_text(prompt)
    images = sorted((path/"frames").glob("*.jpg"))
    hashes = {str(p.relative_to(path)):hashlib.sha256(p.read_bytes()).hexdigest()
              for p in path.rglob("*") if p.is_file() and "scratch" not in p.parts}
    (path/"input-hashes.json").write_text(json.dumps(hashes, indent=2)+"\n")
    profile = ROOT/(tag+".sb")
    rules = ["(version 1)", "(allow default)"]
    for directory in [REPO, Path.home()/".ssh", Path("/private/tmp/d1-model-video-20261021"),
                      Path("/private/tmp/d1-argon-baseline-20261018"), Path("/private/tmp/d1-flash-narrative-20261018")]:
        rules.append(f'(deny file-read* file-write* (subpath "{directory}"))')
    rules += ['(deny file-read-data (subpath "/Users/nickgregory/.codex/sessions"))',
              f'(allow file-read-metadata (literal "{WORK}") (literal "{WORK/"jobs"}"))',
              f'(deny file-read* file-write* (require-all (subpath "{WORK}") (require-not (subpath "{path}"))))']
    for name in ("frames", "geometry"):
        rules.append(f'(deny file-write* (subpath "{path/name}"))')
    for name in ("room.npz", "room.json", "camera_probe.py", "initial-camera.json", "TASK.md", "input-hashes.json"):
        rules.append(f'(deny file-write* (literal "{path/name}"))')
    profile.write_text("\n".join(rules)+"\n")
    return tag, path, prompt, images, profile


if __name__ == "__main__":
    runner.ROOT = ROOT
    runner.WORK = WORK
    runner.make_workspace = workspace
    with ThreadPoolExecutor(max_workers=2) as pool:
        futures = [pool.submit(runner.run_one, "sol", "spire", 5, condition)
                   for condition in ("focused", "camera")]
        for future in futures:
            print(future.result(), flush=True)
