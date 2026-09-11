#!/usr/bin/env python3
"""Screenshot-feedback controller agent. The model returns data, never commands."""

from __future__ import annotations
import argparse
import hashlib
import json
import math
import os
import re
import signal
from pathlib import Path
import shlex
import subprocess
import tempfile
import time


def route_reference_images(route):
    """Explicit local Markdown images are landmark references, not current frames."""
    refs = []
    for target in re.findall(r"!\[[^\]]*\]\(([^)]+)\)", route.read_text()):
        path = (route.parent / target).resolve()
        if "://" in target or not path.is_file():
            raise ValueError("route reference images must be existing local files")
        if path.stat().st_size > 5 * 1024 * 1024:
            raise ValueError("route reference image exceeds 5 MiB")
        with path.open("rb") as f:
            signature = f.read(8)
        if not (
            signature == b"\x89PNG\r\n\x1a\n" or signature.startswith(b"\xff\xd8\xff")
        ):
            raise ValueError("route reference must be PNG or JPEG")
        refs.append(path)
    if len(refs) > 3:
        raise ValueError("at most three route reference images are supported")
    return refs


BUTTONS = (
    "cross",
    "circle",
    "square",
    "triangle",
    "start",
    "select",
    "l1",
    "r1",
    "l2",
    "r2",
    "l3",
    "r3",
    "dpad_up",
    "dpad_down",
    "dpad_left",
    "dpad_right",
)
SCHEMA = {
    "type": "object",
    "additionalProperties": False,
    "required": ["observation", "memory", "status", "actions", "checkpoint"],
    "properties": {
        "observation": {"type": "string"},
        "memory": {"type": "string"},
        "checkpoint": {"type": "string", "description": "New visible objective or moved objective marker; empty when unchanged."},
        "status": {
            "type": "string",
            "enum": ["continue", "done", "blocked", "disconnected"],
        },
        "actions": {
            "type": "array",
            "maxItems": 4,
            "items": {
                "type": "object",
                "additionalProperties": False,
                "required": ["kind", "control", "x", "y", "seconds"],
                "properties": {
                    "kind": {"type": "string", "enum": ["stick", "press", "wait"]},
                    "control": {
                        "type": "string",
                        "enum": ["left", "right", "none", *BUTTONS],
                    },
                    "x": {"type": "number", "minimum": -1, "maximum": 1},
                    "y": {"type": "number", "minimum": -1, "maximum": 1},
                    "seconds": {"type": "number", "minimum": 0.05, "maximum": 30},
                },
            },
        },
    },
}


def validate(decision, *, press_limit=4):
    if decision["status"] not in ("continue", "done", "blocked", "disconnected"):
        raise ValueError("invalid status")
    if len(decision["actions"]) > 4:
        raise ValueError("at most four actions per observation")
    for a in decision["actions"]:
        if a["kind"] not in ("stick", "press", "wait"):
            raise ValueError("invalid action")
        if not all(
            isinstance(a[k], (int, float)) and math.isfinite(a[k])
            for k in ("x", "y", "seconds")
        ):
            raise ValueError("non-finite action")
        limit = 30 if a["kind"] == "wait" else (press_limit if a["kind"] == "press" else 4)
        if not 0 < a["seconds"] <= limit:
            raise ValueError("action duration outside limit")
        if not all(-1 <= a[k] <= 1 for k in ("x", "y")):
            raise ValueError("stick outside range")
        if a["kind"] == "stick" and a["control"] not in ("left", "right"):
            raise ValueError("invalid stick")
        if a["kind"] == "stick" and a["control"] == "right" and a["seconds"] > 0.4:
            raise ValueError(
                "camera turns must be <=0.4 seconds; inspect before turning further"
            )
        if a["kind"] == "press" and a["control"] not in BUTTONS:
            raise ValueError("invalid button")
    return decision


class Remote:
    def __init__(self, host, container, control, display):
        self.host, self.container, self.control, self.display = (
            host,
            container,
            control,
            display,
        )

    def command(self, argv, **kwargs):
        args = [
            "docker",
            "exec",
            "-e",
            f"DISPLAY={self.display}",
            self.container,
            *argv,
        ]
        return subprocess.run(
            [
                "ssh",
                "-o",
                "BatchMode=yes",
                "-o",
                "ConnectTimeout=5",
                "-o",
                "ServerAliveInterval=5",
                "-o",
                "ServerAliveCountMax=2",
                self.host,
                shlex.join(args),
            ],
            check=True,
            timeout=45,
            **kwargs,
        )

    def ctl(self, *args):
        return self.command(
            ["python3", self.control, *map(str, args)],
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
        )

    def shot(self, dest):
        self.ctl("screenshot", "/run/shots/driver.png", "--full-screen")
        with dest.open("wb") as f:
            self.command(["cat", "/run/shots/driver.png"], stdout=f)

    def action(self, a):
        if a["kind"] == "wait":
            time.sleep(a["seconds"])
        elif a["kind"] == "stick":
            self.ctl(
                "pad",
                "stick",
                a["control"],
                "--x",
                a["x"],
                "--y",
                a["y"],
                "--duration",
                a["seconds"],
            )
        elif a["x"] or a["y"]:
            # Keep the button and movement concurrent (e.g. jump over a rail).
            # TTL releases the overlay even if the controller process dies.
            from rpcs3ctl import normalized_axis_to_raw

            try:
                self.ctl(
                    "pad", "set", "--buttons", a["control"],
                    "--lx", normalized_axis_to_raw(a["x"]),
                    "--ly", normalized_axis_to_raw(a["y"]),
                    "--l2", 255 if a["control"] == "l2" else 0,
                    "--r2", 255 if a["control"] == "r2" else 0,
                    "--ttl-ms", int(a["seconds"] * 1000) + 500,
                )
                time.sleep(a["seconds"])
            finally:
                self.ctl("pad", "clear")
        else:
            self.ctl("pad", "press", a["control"], "--duration", a["seconds"])


def decide(args, screenshot, prompt, folder, thread_id=None):
    schema = folder / "schema.json"
    schema.write_text(json.dumps(SCHEMA))
    output = folder / "decision.json"
    # Ignore connector/project configuration and disable system-interaction tools.
    # Only validated JSON is translated to RPCS3 actions by the parent process.
    cmd = [
        "codex",
        "exec",
        "--ignore-user-config",
        "--skip-git-repo-check",
        "-C",
        getattr(args, "controller_cwd", str(folder)),
        "-s",
        "read-only",
        "-m",
        args.model,
        "-c",
        'service_tier="fast"',
        "-c",
        f'model_reasoning_effort="{args.reasoning_effort}"',
        "-c",
        'model_provider="rpcs3-driver"',
        "-c",
        'model_providers.rpcs3-driver={name="OpenAI",wire_api="responses",requires_openai_auth=true,supports_websockets=false}',
        "-c",
        'web_search="disabled"',
        "-c",
        "project_doc_max_bytes=0",
        "-c",
        f"model_auto_compact_token_limit={getattr(args, 'compact_tokens', 32768)}",
        "-c",
        'model_auto_compact_token_limit_scope="body_after_prefix"',
        "--output-schema",
        str(schema),
        "-o",
        str(output),
        "--json",
    ]
    for feature in (
        "shell_tool",
        "unified_exec",
        "apps",
        "multi_agent",
        "browser_use",
        "computer_use",
        "image_generation",
        "in_app_browser",
        "code_mode",
        "code_mode_host",
    ):
        cmd += ["--disable", feature]
    if thread_id:
        cmd += ["resume", thread_id]
    cmd += ["-i", str(screenshot)]
    if not thread_id or getattr(args, "refresh_references", False):
        for reference in getattr(args, "reference_images", []):
            cmd += ["-i", str(reference)]
    cmd += ["-"]
    start = time.monotonic()
    with (folder / "agent.jsonl").open("w") as log:
        proc = subprocess.Popen(
            cmd,
            stdin=subprocess.PIPE,
            text=True,
            stdout=log,
            stderr=subprocess.STDOUT,
            start_new_session=True,
        )
        try:
            proc.communicate(prompt, timeout=args.decision_timeout)
            if proc.returncode:
                raise subprocess.CalledProcessError(proc.returncode, cmd)
        except BaseException:
            try:
                os.killpg(proc.pid, signal.SIGTERM)
            except ProcessLookupError:
                pass
            proc.wait(timeout=10)
            raise
    for line in (folder / "agent.jsonl").read_text().splitlines():
        try:
            event = json.loads(line)
        except json.JSONDecodeError:
            continue
        if event.get("type") == "thread.started":
            returned = event["thread_id"]
            if thread_id and returned != thread_id:
                raise RuntimeError("Codex resumed a different conversation")
            thread_id = returned
    if not thread_id:
        raise RuntimeError("Codex did not identify its conversation")
    return json.loads(output.read_text()), time.monotonic() - start, thread_id


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("route", type=Path)
    ap.add_argument("--host", default="a7950x")
    ap.add_argument("--container", required=True)
    ap.add_argument("--control", default="/run/tools/rpcs3ctl.py")
    ap.add_argument("--display", default=":99")
    ap.add_argument("--output-dir", required=True, type=Path)
    ap.add_argument(
        "--trace",
        required=True,
        type=Path,
        help="Live server decrypted_bap.jsonl; requires Tower current-reference before driving",
    )
    ap.add_argument("--model", default="gpt-5.6-luna")
    ap.add_argument(
        "--resume",
        help="Resume this exact controller conversation after an interrupted harness run",
    )
    ap.add_argument(
        "--started-at", type=float, help="Original drive Unix start time when resuming"
    )
    ap.add_argument(
        "--session-note",
        default="",
        help="Supervisor context for the first observation, e.g. a fresh game spawn after restart",
    )
    ap.add_argument(
        "--reasoning-effort", choices=["low", "medium", "high"], default="low"
    )
    ap.add_argument("--max-steps", type=int, default=120)
    ap.add_argument("--max-seconds", type=float, default=1800)
    ap.add_argument("--decision-timeout", type=float, default=90)
    ap.add_argument("--compact-tokens", type=int, default=32768,
                    help="Compact long screenshot history within the same conversation")
    ap.add_argument("--objective-survey", action="store_true", help="record objective observations without asserting round-trip or mission completion")
    ap.add_argument("--selector-hex", help="require this exact Director activity selection throughout the survey")
    ap.add_argument("--bubble", type=int, action="append", help="accepted initial bubble index; defaults to Tower 24/16")
    ap.add_argument("--camera-mode", type=int, default=0, choices=[0, 4],
                    help="expected playable camera: 0 Tower following, 4 story first person")
    args = ap.parse_args()
    if args.objective_survey and not args.selector_hex:
        ap.error("--objective-survey requires --selector-hex")
    accepted_bubbles = args.bubble or [24, 16]
    args.reference_images = route_reference_images(args.route)
    out = args.output_dir.resolve()
    out.mkdir(parents=True, exist_ok=False)
    from verify_bubble_roundtrip import analyze

    initial = analyze(args.trace)
    selected_at = 0
    if args.selector_hex:
        from rpcs3_mission_route import latest_selection
        selection, selected_at = latest_selection(args.trace)
        if selection != args.selector_hex:
            raise RuntimeError("wrong activity selected before visual driving")
    eligible = {
        key: c for key, c in initial["sessions"].items()
        if c["transitions"]
        and c["transitions"][-1]["index"] in accepted_bubbles
        and c["transitions"][-1]["time"] >= selected_at
        and time.time() - c["last_client"] < 15
        and not any(e["client"] and e["kind"] == 0x0E for e in c["events"])
    }
    if not eligible:
        raise RuntimeError("No fresh in-world reference for the selected activity; finish deterministic setup first")
    connection = max(eligible, key=lambda key: eligible[key]["last_client"])
    remote = Remote(args.host, args.container, args.control, args.display)
    controller_workspace = tempfile.TemporaryDirectory(prefix="d1-controller-session-")
    args.controller_cwd = controller_workspace.name
    route = args.route.read_text()
    thread_id = args.resume
    history = (
        [
            {
                "observation": "Harness resumed. No new input sent; use the latest image and the conversation history. Long camera turns were overshooting: use <=0.4 seconds.",
                "actions": [],
            }
        ]
        if thread_id
        else []
    )
    memory = "Starting fresh. Establish the current screen from the screenshot."
    start_wall = args.started_at or time.time()
    start = time.monotonic() - (time.time() - start_wall)
    result = {
        "status": "budget_exhausted",
        "model": args.model,
        "service_tier": "fast",
        "reasoning_effort": args.reasoning_effort,
        "compact_tokens": args.compact_tokens,
        "compact_scope": "body_after_prefix",
        "resumed_from": args.resume,
        "session_note": args.session_note,
        "route": str(args.route),
        "started_at": start_wall,
        "objective_survey": args.objective_survey,
        "mission_completion_verified": False,
    }

    def bubble_feedback():
        session = analyze(args.trace)["sessions"][connection]
        current = session["transitions"][-1]
        if args.objective_survey:
            return f"Live client bubble index {current['index']}. Use screenshots for steering. Record a checkpoint when the objective text or white diamond target changes. done means the requested observation route ended, not proven mission completion."
        name = {24: "Tower Plaza", 16: "Tower Hangar"}.get(current["index"], "unknown")
        return (
            f"Independent live client report: current area is {name} "
            f"(bubble {current['index']}); it has remained current for "
            f"{time.time() - current['time']:.1f} seconds. "
            "A requested/preloaded area or corridor NPC does not prove arrival. "
            "Do not begin Hangar dwell until the current report is 16; "
            "do not begin return dwell until it changes back to 24. "
            "Use screenshots for all steering and NPC identification."
        )

    def require_live_world():
        if args.selector_hex:
            from rpcs3_mission_route import latest_selector
            if latest_selector(args.trace) != args.selector_hex:
                raise RuntimeError("activity selection changed during driving")
        session = analyze(args.trace)["sessions"][connection]
        if time.time() - session["last_client"] >= 15:
            raise RuntimeError("activity client traffic stopped during visual driving")
        if any(
            e["client"] and e["kind"] == 0x0E and e["time"] >= start_wall
            for e in session["events"]
        ):
            raise RuntimeError("client left the activity")
        if json.loads(remote.ctl("pine", "status").stdout)["status"] != "running":
            raise RuntimeError("emulator stopped during visual driving")
        if json.loads(remote.ctl("memory", "pose").stdout)["camera_mode"] != args.camera_mode:
            raise RuntimeError("expected playable camera ended during visual driving")

    try:
        if "running" not in remote.ctl("pine", "status").stdout.decode():
            raise RuntimeError("RPCS3 must be running before visual driving")
        pose = json.loads(remote.ctl("memory", "pose").stdout)
        if pose["camera_mode"] != args.camera_mode:
            raise RuntimeError(
                "expected playable camera is not active; finish deterministic loading first"
            )
        remote.ctl("pad", "caps")
        remote.ctl("pad", "clear", "--all")
        for step in range(args.max_steps):
            if time.monotonic() - start > args.max_seconds:
                break
            require_live_world()
            shot = out / f"{step:03d}.png"
            remote.shot(shot)
            # Preserve measured waypoints for the separate memory-based test.
            # These observations are not supplied to the visual driver.
            try:
                waypoint = json.loads(remote.ctl("memory", "actor").stdout)
            except Exception as exc:
                waypoint = {"unavailable": str(exc)}
            (out / f"{step:03d}-pose.json").write_text(
                json.dumps({"time": time.time(), **waypoint}, indent=2) + "\n"
            )
            current_route = args.route.read_text()
            if step == 0 or current_route != route:
                (out / f"{step:03d}-route.md").write_text(current_route)
            prompt = f"""You solely drive Destiny 1 through controller actions. No tools, commands, file access, or code. Return only the requested JSON. The FIRST attached image is the current screenshot. Additional images are fixed landmark references from the route, NOT current observations. Use the first image as current truth.
Route:\n{current_route}\nPrevious state:\n{memory}\nLast actual decisions (do not repeat unsuccessful inputs):\n{json.dumps(history[-6:])}\nElapsed wall time: {time.monotonic() - start:.1f}s. Step {step}.
Actions: stick left moves character/menu cursor; stick right turns camera; Y=-1 forward/up. press control is a controller button. wait does nothing. Max FOUR actions, each stick/press <=4 seconds, wait <=30 seconds. Prefer one short movement then observe; camera turns usually 0.1-0.4 seconds, not several seconds. For press, x/y optionally hold the LEFT stick concurrently (cross with x=0,y=-1 jumps forward); use x=y=0 for stationary buttons/waits; seconds must be POSITIVE for all actions (e.g. press cross seconds=0.7). Maintain concise route progress and useful calibrations in memory. Do not claim a crossing merely because assets preloaded. If a disconnect/error is visible, report disconnected and no actions. Report blocked after repeated unsuccessful recovery. done requires visiting destination, waiting, returning and waiting, as specified. Memory must include arrival timestamps for dwell checks. Do not select done during menus/loading."""
            if thread_id:
                clock_note = (
                    "Drive clock restarted for this trial."
                    if step == 0 and not args.started_at
                    else "Drive clock continues."
                )
                prompt = f"Latest screenshot after the actions below. Same controller conversation. {clock_note} Elapsed {time.monotonic() - start:.1f}s. Previous result: {json.dumps(history[-1])}. Compare with earlier images; previous conclusions may be wrong. Observe current scene, choose bounded actions and return the same JSON schema. Maximum four actions; camera holds <=0.4s, movement <=4s, waits <=30s. A press may use x/y to hold the LEFT stick concurrently; cross with x=0,y=-1 jumps forward. Keep concise route breadcrumbs and arrival times in memory."
                if current_route != route or step == 0:
                    prompt += f"\nRoute update: {current_route}"
            route = current_route
            prompt += "\n" + bubble_feedback()
            if args.objective_survey:
                prompt += "\nOBJECTIVE SURVEY: follow this route's stopping condition. No Tower round-trip requirement. Set checkpoint to the newly visible objective/marker description whenever it changes; otherwise empty. Do not infer completion from reaching coordinates."
            if step == 0 and args.session_note:
                prompt += f"\nSupervisor update: {args.session_note}"
            args.refresh_references = step == 0
            if args.refresh_references:
                prompt += "\nThe FIRST attached image is the current view. Other attached images are fixed landmark references, not current observations."
            # No repository instructions or writable workspace are exposed to the child.
            with tempfile.TemporaryDirectory(prefix="d1-controller-") as tmp:
                folder = Path(tmp)
                try:
                    decision, latency, thread_id = decide(
                        args, shot, prompt, folder, thread_id
                    )
                    result["thread_id"] = thread_id
                finally:
                    if (folder / "agent.jsonl").exists():
                        (out / f"{step:03d}-agent.jsonl").write_bytes(
                            (folder / "agent.jsonl").read_bytes()
                        )
            try:
                validate(decision)
            except (ValueError, KeyError, TypeError) as exc:
                decision = {
                    "status": "continue",
                    "observation": f"INPUT REJECTED: {exc}; no controller input was sent. Correct it next turn.",
                    "memory": memory,
                    "actions": [],
                }
            event = {
                "step": step,
                "elapsed": time.monotonic() - start,
                "latency": latency,
                "route_sha256": hashlib.sha256(current_route.encode()).hexdigest(),
                **decision,
            }
            with (out / "events.jsonl").open("a") as f:
                f.write(json.dumps(event) + "\n")
            if args.objective_survey and decision.get("checkpoint"):
                checkpoint = dict(step=step, time=time.time(), objective=decision["checkpoint"],
                                  screenshot=shot.name, pose=waypoint,
                                  source="visual_agent_observation", completion_verified=False)
                with (out / "checkpoints.jsonl").open("a") as f:
                    f.write(json.dumps(checkpoint) + "\n")
            print(json.dumps(event), flush=True)
            memory = decision["memory"]
            history.append(decision)
            if decision["status"] != "continue":
                if decision["status"] == "done":
                    # The emulator can fail while the model reasons about an
                    # earlier valid screenshot. Recheck before accepting success.
                    require_live_world()
                result.update(
                    status=decision["status"], observation=decision["observation"]
                )
                break
            require_live_world()
            for action in decision["actions"]:
                input_record = {
                    "step": step,
                    "action": action,
                    "started_at": time.time(),
                }
                try:
                    remote.action(action)
                    input_record["status"] = "completed"
                except BaseException as exc:
                    input_record.update(status="interrupted_or_failed", error=str(exc))
                    raise
                finally:
                    input_record["ended_at"] = time.time()
                    with (out / "inputs.jsonl").open("a") as f:
                        f.write(json.dumps(input_record) + "\n")
            # Let the released input reach a rendered frame before observing.
            time.sleep(0.5)
        remote.shot(out / "final.png")
    except (Exception, KeyboardInterrupt) as exc:
        result.update(status="harness_error", error=str(exc))
        raise
    finally:
        try:
            remote.ctl("pad", "clear", "--all")
        except Exception as exc:
            result["cleanup_error"] = str(exc)
            if result["status"] == "done":
                result["status"] = "cleanup_failed"
        result["elapsed"] = time.monotonic() - start
        proof = analyze(args.trace, since=start_wall)
        result["protocol_verified"] = proof["passed"]
        (out / "protocol.json").write_text(json.dumps(proof, indent=2) + "\n")
        if args.objective_survey:
            result["protocol_verified"] = None
            if result["status"] == "done":
                result["status"] = "survey_observed"
        elif result["status"] == "done" and not proof["passed"]:
            result["status"] = "unverified"
        (out / "summary.json").write_text(json.dumps(result, indent=2) + "\n")
        controller_workspace.cleanup()
    return 0 if result["status"] in ("done", "survey_observed") else 1


if __name__ == "__main__":
    raise SystemExit(main())
