#!/usr/bin/env python3
"""Screenshot-feedback controller agent. The model returns data, never commands."""

from __future__ import annotations
import argparse
import contextlib
import hashlib
import io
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
import uuid
from rpcs3_decision_pause import thinking_pause


def navigation_delta(previous, current, actions, stalled):
    """Describe observed displacement; never infer a collision or mission result."""
    if not previous or not previous.get("uuid") or previous.get("uuid") != current.get("uuid"):
        return None, 0
    positions = [p.get("position") for p in (previous, current)]
    if any(not isinstance(p, list) or len(p) != 3 or
           not all(isinstance(v, (int, float)) and math.isfinite(v) for v in p)
           for p in positions):
        return None, 0
    delta = [b - a for a, b in zip(*positions)]
    distance = math.sqrt(sum(v * v for v in delta))
    movement_seconds = sum(
        a["seconds"] for a in actions
        if ((a["kind"] == "stick" and a["control"] == "left") or a["kind"] == "press")
        and math.hypot(a.get("x", 0), a.get("y", 0)) >= 0.25
    )
    attempted = movement_seconds >= 0.5
    low_displacement = attempted and distance < 0.25
    stalled = stalled + 1 if low_displacement else 0 if attempted or distance >= 0.25 else stalled
    return dict(delta_xyz=delta, distance_world_units=distance,
                requested_movement_seconds=movement_seconds,
                low_displacement_after_movement=low_displacement,
                low_displacement_attempts=stalled), stalled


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


def preview_reference_images(references, output_dir, width):
    """Keep source landmarks unchanged and attach only smaller JPEG copies."""
    from PIL import Image

    previews = []
    for index, reference in enumerate(references):
        output = output_dir / f"reference-{index}.jpg"
        with Image.open(reference) as source:
            preview = source.convert("RGB")
            preview.thumbnail((width, width), Image.Resampling.LANCZOS)
            preview.save(output, format="JPEG", quality=75)
        output.with_suffix(".source.json").write_text(json.dumps({
            "source": str(reference), "source_bytes": reference.stat().st_size,
            "source_sha256": hashlib.sha256(reference.read_bytes()).hexdigest(),
            "preview_sha256": hashlib.sha256(output.read_bytes()).hexdigest(),
        }, indent=2) + "\n")
        previews.append(output)
    return previews


BUTTON_ALIASES = {"super": ("l2", "r2"), "aim_fire": ("l1", "r1")}
BUTTON_MAPPING_INSTRUCTIONS = (
    "PS3 button mapping: press super uses L2+R2. L1 aims and R1 fires; "
    "press aim_fire uses L1+R1. Square reloads or holds the displayed interaction. "
    "A full energy bar does not prove a Super activated; observe the actual attack. "
    "At mission Results, hold Triangle for four seconds for Continue, release it, "
    "then observe departure and Orbit; a short tap does not test this exit."
)
BUTTON_PRESETS = ("lift_jump",)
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
    *BUTTON_ALIASES,
    *BUTTON_PRESETS,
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
                    "kind": {"type": "string", "enum": ["stick", "press", "wait", "face"]},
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


def validate(decision, *, press_limit=4, allow_face=False, allow_lift_jump=False):
    if decision["status"] not in ("continue", "done", "blocked", "disconnected"):
        raise ValueError("invalid status")
    if len(decision["actions"]) > 4:
        raise ValueError("at most four actions per observation")
    for a in decision["actions"]:
        if a["kind"] not in ("stick", "press", "wait", "face"):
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
        if a["kind"] == "face" and (not allow_face or a["control"] != "right" or math.hypot(a["x"], a["y"]) < 0.1):
            raise ValueError("face requires navigation telemetry and a nonzero world direction")
        if a["kind"] == "stick" and a["control"] not in ("left", "right"):
            raise ValueError("invalid stick")
        if a["kind"] == "stick" and a["control"] == "right" and a["seconds"] > 0.4:
            raise ValueError(
                "camera turns must be <=0.4 seconds; the RIGHT stick turns the "
                "camera. To strafe, use control=left with x=+1 or -1. For a "
                "large heading change, use face if navigation telemetry is enabled."
            )
        if a["kind"] == "press" and a["control"] not in BUTTONS:
            raise ValueError("invalid button")
        if a["control"] == "lift_jump":
            if a["kind"] != "press" or not allow_lift_jump:
                raise ValueError("lift_jump requires explicit --lift-jump permission")
            if not 0.36 <= a["seconds"] <= 4:
                raise ValueError("lift_jump total duration must be 0.36..4 seconds")
    return decision


def lift_jump_script(action):
    """Keep the second Cross press airborne, without a separate SSH round trip."""
    from rpcs3ctl import normalized_axis_to_raw

    validate({"status": "continue", "actions": [action]}, allow_lift_jump=True)
    if action["control"] != "lift_jump":
        raise ValueError("expected the named Lift preset")
    lx, ly = (normalized_axis_to_raw(action[key]) for key in ("x", "y"))
    ttl = int(action["seconds"] * 1000) + 500
    movement = f"lx={lx} ly={ly} ttl_ms={ttl}"
    lines = [
        "pad clear",
        f"pad state buttons=cross {movement}",
        "wait 0.12",
        f"pad state buttons= {movement}",
        "wait 0.12",
        f"pad state buttons=cross {movement}",
        "wait 0.12",
        f"pad state buttons= {movement}",
    ]
    if action["seconds"] > 0.36:
        lines.append(f"wait {action['seconds'] - 0.36:.9f}")
    lines.append("pad clear")
    return "\n".join(lines) + "\n"


def primary_activity_connection(sessions, selected_at):
    """Our server admits the launch's primary stream before its world hosts.

    Bind by that stable admission order, not by the last packet timestamp:
    world hosts legitimately retire after a public-area handoff. Do not
    switch to another host because the primary is stale. A later accepted
    admission for the same service token can replace a silent transport.
    An explicit leave still ends the binding.
    """
    candidates = [key for key, session in sessions.items()
                  if session['events'] and session['events'][0]['time'] >= selected_at
                  and session['transitions']
                  and session['transitions'][-1]['time'] >= selected_at]
    if not candidates:
        raise RuntimeError('no decoded primary stream for the selected launch')
    primary = min(candidates, key=int)
    for candidate in sorted(candidates, key=int):
        old, new = sessions[primary], sessions[candidate]
        if (candidate != primary and old.get('admission_token') and
                new.get('admission_token') == old['admission_token'] and
                new.get('admitted_at', 0) > old['last_client'] and
                not any(e['client'] and e['kind'] == 14 for e in old['events'])):
            primary = candidate
    return primary


class Remote:
    def __init__(self, host, container, control, display, *, allow_lift_jump=False,
                 preview_width=None):
        self.host, self.container, self.control, self.display = (
            host,
            container,
            control,
            display,
        )
        self.allow_lift_jump = allow_lift_jump
        self.preview_width = preview_width

    def command(self, argv, **kwargs):
        forward_stdin = kwargs.get("input") is not None or kwargs.get("stdin") is not None
        args = [
            "docker",
            "exec",
            *(["-i"] if forward_stdin else []),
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
            timeout=kwargs.pop("timeout", 45),
            **kwargs,
        )

    def ctl(self, *args):
        # argparse treats negative scientific notation as an option name.
        # Tiny measured camera angles must survive the CLI round trip.
        args = [format(v, '.17f') if isinstance(v, float) else str(v) for v in args]
        return self.command(
            ["python3", self.control, *map(str, args)],
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
        )

    def shot(self, dest):
        # A read-only supervisor can capture concurrently with the driver.
        # Sharing a filename can overwrite a PNG while the other copy reads it.
        remote_path = f"/run/shots/driver-{uuid.uuid4().hex}.png"
        try:
            self.ctl("screenshot", remote_path, "--full-screen")
            if self.preview_width:
                try:
                    from PIL import Image

                    raw = self.command(["cat", remote_path], capture_output=True).stdout
                    original_hash = hashlib.sha256(raw).hexdigest()
                    retained = self.command(["sha256sum", remote_path], capture_output=True)
                    if retained.stdout.decode().split()[0] != original_hash:
                        raise RuntimeError("remote original hash changed")
                    with Image.open(io.BytesIO(raw)) as source:
                        original_size = source.size
                        preview = source.convert("RGB")
                        preview.thumbnail((self.preview_width, self.preview_width),
                                          Image.Resampling.LANCZOS)
                        preview.save(dest, format="JPEG", quality=75)
                    dest.with_suffix(".source.json").write_text(json.dumps({
                        "host": self.host, "container": self.container,
                        "remote_original": remote_path,
                        "original_bytes": len(raw),
                        "original_sha256": original_hash,
                        "original_size": original_size,
                        "preview_size": preview.size,
                        "preview_sha256": hashlib.sha256(dest.read_bytes()).hexdigest(),
                    }, indent=2) + "\n")
                except Exception as exc:
                    raise RuntimeError(
                        f"preview capture refused; original location retained: "
                        f"{self.host}/{self.container}:{remote_path}: {exc}"
                    ) from exc
            else:
                with dest.open("wb") as f:
                    self.command(["cat", remote_path], stdout=f)
        finally:
            if not self.preview_width:
                with contextlib.suppress(subprocess.SubprocessError):
                    self.command(["rm", "-f", remote_path], stdout=subprocess.DEVNULL,
                                 stderr=subprocess.DEVNULL)

    def action(self, a):
        self.action_details = None
        if a["control"] == "lift_jump":
            if not self.allow_lift_jump:
                raise ValueError("lift_jump is not enabled for this controller")
            script = lift_jump_script(a)
            path = f"/run/shots/lift-jump-{uuid.uuid4().hex}.d1script"
            self.action_details = dict(
                preset="lift_jump", duration_seconds=a["seconds"],
                cross_press_seconds=0.12, cross_release_seconds=0.12,
                script_sha256=hashlib.sha256(script.encode()).hexdigest(),
                script=script, status="planned",
            )
            # Existing ctl replay owns all pad timing and cleanup. The entire
            # script runs in one emulator-side process; no memory writes occur.
            runner = (
                "import runpy,sys\nfrom pathlib import Path\n"
                "control,path,script=sys.argv[1:]\npath=Path(path)\n"
                "sys.path.insert(0,str(Path(control).parent))\n"
                "path.write_text(script)\nsys.argv=[control,'script',str(path)]\n"
                "try: runpy.run_path(control,run_name='__main__')\n"
                "finally: path.unlink(missing_ok=True)\n"
            )
            try:
                result = self.command(
                    ["python3", "-c", runner, self.control, path, script],
                    stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                )
            except BaseException:
                self.action_details["status"] = "unverified"
                raise
            self.action_details.update(status="completed", replay_output=result.stdout.decode())
            return self.action_details
        if a["kind"] == "face":
            target = math.atan2(a["y"], a["x"])
            detail = self.action_details = {"target_yaw": target, "pulses": [], "reached": False}
            deadline = time.monotonic() + a["seconds"]
            try:
                for _ in range(16):
                    pose = json.loads(self.ctl("memory", "pose").stdout)
                    if pose.get("camera_mode") == 0:
                        # Relics use a following camera. Resolve its owned
                        # player before accepting it as a playable view;
                        # camera mode alone is also used outside gameplay.
                        actor = json.loads(self.ctl("memory", "actor").stdout)
                        pose = actor["camera"]
                        if pose.get("camera_mode") != 0:
                            raise RuntimeError("following camera changed during heading control")
                    elif pose.get("camera_mode") != 4:
                        raise RuntimeError("playable camera ended during heading control")
                    fx, fy, fz = pose["forward"]
                    if not all(math.isfinite(v) for v in (fx, fy, fz)):
                        raise RuntimeError("invalid camera direction during heading control")
                    if math.hypot(fx, fy) < 0.2:
                        if time.monotonic() >= deadline:
                            raise RuntimeError("camera remained vertical during heading control")
                        # Damage flinch or a prior look input can leave the
                        # view vertical. Level it with ordinary pad input before
                        # computing a meaningful horizontal heading.
                        y = 1 if fz > 0 else -1
                        duration = min(.15, deadline - time.monotonic())
                        detail["pulses"].append({"x": 0, "y": y, "seconds": duration,
                                                 "reason": "level_vertical_view", "time": time.time()})
                        self.ctl("pad", "stick", "right", "--x", 0, "--y", y, "--duration", duration)
                        continue
                    yaw = math.atan2(fy, fx)
                    error = (target - yaw + math.pi) % (2 * math.pi) - math.pi
                    detail.update(final_yaw=yaw, error_radians=error, reached=abs(error) <= 0.1)
                    if detail["reached"] or time.monotonic() >= deadline:
                        return detail
                    duration = min(0.3, max(0.025, abs(error) / 2.3), deadline - time.monotonic())
                    if duration <= 0:
                        return detail
                    x = -1 if error > 0 else 1
                    detail["pulses"].append({"x": x, "seconds": duration, "before_yaw": yaw, "time": time.time()})
                    self.ctl("pad", "stick", "right", "--x", x, "--y", 0, "--duration", duration)
                return detail
            finally:
                self.ctl("pad", "clear")
        elif a["kind"] == "wait":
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
            buttons = BUTTON_ALIASES.get(a["control"], (a["control"],))

            try:
                self.ctl(
                    "pad", "set", "--buttons", ",".join(buttons),
                    "--lx", normalized_axis_to_raw(a["x"]),
                    "--ly", normalized_axis_to_raw(a["y"]),
                    "--l2", 255 if "l2" in buttons else 0,
                    "--r2", 255 if "r2" in buttons else 0,
                    "--ttl-ms", int(a["seconds"] * 1000) + 500,
                )
                time.sleep(a["seconds"])
            finally:
                self.ctl("pad", "clear")
        else:
            buttons = BUTTON_ALIASES.get(a["control"], (a["control"],))
            self.ctl("pad", "press", *buttons, "--duration", a["seconds"])


def settle_super_camera(remote, expected_mode, timeout=8):
    """A Titan super briefly switches first person to the following camera."""
    if expected_mode != 4:
        return
    deadline = time.monotonic() + timeout
    while True:
        mode = json.loads(remote.ctl("memory", "pose").stdout)["camera_mode"]
        if mode == expected_mode:
            return
        if mode != 0 or time.monotonic() >= deadline:
            raise RuntimeError("playable camera did not return after super")
        time.sleep(.25)


def decide(args, screenshot, prompt, folder, thread_id=None):
    schema = folder / "schema.json"
    schema_object = json.loads(json.dumps(SCHEMA))
    if not getattr(args, "navigation_telemetry", False):
        schema_object["properties"]["actions"]["items"]["properties"]["kind"]["enum"].remove("face")
    if not getattr(args, "lift_jump", False):
        schema_object["properties"]["actions"]["items"]["properties"]["control"]["enum"].remove("lift_jump")
    schema.write_text(json.dumps(schema_object))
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
        f"model_auto_compact_token_limit={getattr(args, 'compact_tokens', 98304)}",
        "-c",
        'model_auto_compact_token_limit_scope="total"',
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


def execute_action_batch(remote, decision, step, input_log, camera_mode):
    for action in decision["actions"]:
        input_record = {
            "step": step,
            "action": action,
            "started_at": time.time(),
        }
        try:
            receipt = remote.action(action)
            if action.get("control") == "super" and action.get("kind") == "press":
                settle_super_camera(remote, camera_mode)
            if receipt is not None:
                decision.setdefault("execution", []).append(receipt)
            input_record["status"] = "completed"
            if action["kind"] == "face" and (receipt is None or not receipt.get("reached")):
                # Later movement assumes the requested heading. Observe again
                # before accepting another batch; never walk on a failed turn.
                input_record["status"] = "heading_not_reached"
                decision["remaining_actions_skipped"] = True
                break
        except BaseException as exc:
            input_record.update(status="interrupted_or_failed", error=str(exc))
            raise
        finally:
            if remote.action_details is not None:
                input_record["detail"] = remote.action_details
            input_record["ended_at"] = time.time()
            with input_log.open("a") as f:
                f.write(json.dumps(input_record) + "\n")


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("route", type=Path)
    ap.add_argument("--host", default="a7950x")
    ap.add_argument("--container", required=True)
    ap.add_argument("--control", default="/run/tools/rpcs3ctl.py")
    ap.add_argument("--display", default=":99")
    ap.add_argument("--output-dir", required=True, type=Path)
    ap.add_argument("--preview-width", type=int,
                    help="Attach small JPEG previews; retain full PNG originals remotely with hash sidecars")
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
    ap.add_argument("--steering-file", type=Path,
                    help="Optional supervisor navigation note reread before each visual decision; does not grant tools")
    ap.add_argument("--max-seconds", type=float, default=1800)
    ap.add_argument("--decision-timeout", type=float, default=90)
    ap.add_argument("--pause-while-thinking", action="store_true",
                    help="Pause the emulator during model decisions, with brief periodic network pumps; logs all pauses")
    ap.add_argument("--compact-tokens", type=int, default=98304,
                    help="Compact long screenshot history within the same conversation")
    ap.add_argument("--objective-survey", action="store_true", help="record objective observations without asserting round-trip or mission completion")
    ap.add_argument("--navigation-telemetry", action="store_true",
                    help="Supply measured position and heading to the controller agent; default remains visual only")
    ap.add_argument("--lift-jump", action="store_true",
                    help="Enable an explicit locally timed two-Cross Lift preset; ordinary Cross is unchanged")
    ap.add_argument("--squad-key", help="Optional loaded squad registry hex key for read-only combat hints")
    ap.add_argument("--squad-index", type=int, action="append", default=[],
                    help="Squad index to observe each turn, repeat up to32; requires navigation telemetry")
    ap.add_argument("--selector-hex", help="require this exact Director activity selection throughout the survey")
    ap.add_argument("--bubble", type=int, action="append", help="accepted initial bubble index; defaults to Tower 24/16")
    ap.add_argument("--camera-mode", type=int, default=0, choices=[0, 4],
                    help="expected playable camera: 0 Tower following, 4 story first person")
    args = ap.parse_args()
    if args.preview_width is not None and not 320 <= args.preview_width <= 1920:
        ap.error("--preview-width must be 320..1920")
    if args.objective_survey and not args.selector_hex:
        ap.error("--objective-survey requires --selector-hex")
    if args.squad_key or args.squad_index:
        if (not args.navigation_telemetry or not args.squad_key
                or not re.fullmatch(r'[0-9a-fA-F]{8}', args.squad_key)
                or not 1 <= len(args.squad_index) <= 32
                or len(set(args.squad_index)) != len(args.squad_index)
                or any(not 0 <= i <= 65535 for i in args.squad_index)
                or args.pause_while_thinking):
            ap.error('squad hints require navigation telemetry, an8-digit key,1..32unique indices, and running observation')
    accepted_bubbles = args.bubble or [24, 16]
    args.reference_images = route_reference_images(args.route)
    out = args.output_dir.resolve()
    out.mkdir(parents=True, exist_ok=False)
    if args.preview_width:
        try:
            args.reference_images = preview_reference_images(
                args.reference_images, out, args.preview_width)
        except Exception as exc:
            raise RuntimeError("route reference preview refused; no full-image fallback") from exc
    from verify_bubble_roundtrip import analyze, read_activity_sessions

    initial = {"sessions": read_activity_sessions(args.trace, decode_sensor_state=False)}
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
    connection = (primary_activity_connection(initial['sessions'], selected_at)
                  if args.selector_hex else max(eligible, key=lambda key: eligible[key]['last_client']))
    if connection not in eligible:
        raise RuntimeError('selected launch primary is stale, left, or outside the expected bubble')
    remote = Remote(args.host, args.container, args.control, args.display,
                    allow_lift_jump=args.lift_jump, preview_width=args.preview_width)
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
        "navigation_telemetry": args.navigation_telemetry,
        "preview_width": args.preview_width,
        "reasoning_effort": args.reasoning_effort,
        "compact_tokens": args.compact_tokens,
        "compact_scope": "total",
        "resumed_from": args.resume,
        "session_note": args.session_note,
        "route": str(args.route),
        "started_at": start_wall,
        "objective_survey": args.objective_survey,
        "mission_completion_verified": False,
    }

    def bubble_feedback():
        session = read_activity_sessions(args.trace, decode_sensor_state=False)[connection]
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
        session = read_activity_sessions(args.trace, decode_sensor_state=False)[connection]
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
        previous_waypoint, stalled_attempts = None, 0
        for step in range(args.max_steps):
            if time.monotonic() - start > args.max_seconds:
                break
            require_live_world()
            # Pause observation/telemetry too: scanning the actor can take seconds.
            with thinking_pause(remote, out / "emulation-pauses.jsonl", args.pause_while_thinking):
                extension = "jpg" if args.preview_width else "png"
                shot = out / f"{step:03d}.{extension}"
                remote.shot(shot)
                # Preserve measured waypoints for the separate memory-based test.
                # Default visual-only runs save these for later replay. Optional
                # navigation assistance exposes reads, never memory-write controls.
                try:
                    waypoint = json.loads(remote.ctl("memory", "actor").stdout)
                except Exception as exc:
                    waypoint = {"unavailable": str(exc)}
                (out / f"{step:03d}-pose.json").write_text(
                    json.dumps({"time": time.time(), **waypoint}, indent=2) + "\n"
                )
                squad_hint = None
                if args.squad_index:
                    try:
                        command = ['python3', str(Path(args.control).with_name('rpcs3_squad_targets.py')),
                                   '--key', args.squad_key]
                        for index in args.squad_index:
                            command.extend(['--index', str(index)])
                        sample = json.loads(remote.command(command, capture_output=True).stdout)
                        samples = sample.get('squads', [sample])
                        targets = [dict(squad=group['index'], position=t['position'], owner=t['owner'])
                                   for group in samples for t in group['targets']]
                        if waypoint.get('position'):
                            targets.sort(key=lambda t: math.dist(t['position'], waypoint['position']))
                        squad_hint = dict(timestamp=sample['timestamp'], targets=targets[:16],
                                          total_candidates=len(targets), alive_status_known=False,
                                          safe_player_landing=False)
                        (out/f"{step:03d}-squads.json").write_text(json.dumps(sample, indent=2)+'\n')
                    except Exception as exc:
                        squad_hint = dict(unavailable=str(exc), targets=[])
                        (out/f"{step:03d}-squads.json").write_text(json.dumps(squad_hint)+'\n')
                current_route = args.route.read_text()
                if step == 0 or current_route != route:
                    (out / f"{step:03d}-route.md").write_text(current_route)
                prompt = f"""You solely drive Destiny 1 through controller actions. No tools, commands, file access, or code. Return only the requested JSON. The FIRST attached image is the current screenshot. Additional images are fixed landmark references from the route, NOT current observations. Use the first image as current truth.
    Route:\n{current_route}\nPrevious state:\n{memory}\nLast actual decisions (do not repeat unsuccessful inputs):\n{json.dumps(history[-6:])}\nElapsed wall time: {time.monotonic() - start:.1f}s. Step {step}.
    Actions: stick left moves character/menu cursor; stick right turns camera; Y=-1 forward/up. press control is a controller button. wait does nothing. Max FOUR actions, each stick/press <=4 seconds, wait <=30 seconds. Prefer one short movement then observe; raw right-stick turns usually take 0.1-0.4 seconds. The face heading helper is different: allow its full 4-second feedback budget. For press, x/y optionally hold the LEFT stick concurrently (cross with x=0,y=-1 jumps forward); use x=y=0 for stationary buttons/waits; seconds must be POSITIVE for all actions (e.g. press cross seconds=0.7). Maintain concise route progress and useful calibrations in memory. Do not claim a crossing merely because assets preloaded. If a disconnect/error is visible, report disconnected and no actions. Report blocked after repeated unsuccessful recovery. done requires visiting destination, waiting, returning and waiting, as specified. Memory must include arrival timestamps for dwell checks. Do not select done during menus/loading."""
                if thread_id:
                    clock_note = (
                        "Drive clock restarted for this trial."
                        if step == 0 and not args.started_at
                        else "Drive clock continues."
                    )
                    prompt = f"Latest screenshot after the actions below. Same controller conversation. {clock_note} Elapsed {time.monotonic() - start:.1f}s. Previous result: {json.dumps(history[-1])}. Compare with earlier images; previous conclusions may be wrong. Observe current scene, choose bounded actions and return the same JSON schema. Maximum four actions; raw right-stick camera holds <=0.4s, face heading helper budget 4s, movement <=4s, waits <=30s. A press may use x/y to hold the LEFT stick concurrently; cross with x=0,y=-1 jumps forward. Keep concise route breadcrumbs and arrival times in memory."
                    if current_route != route or step == 0:
                        prompt += f"\nRoute update: {current_route}"
                prompt += "\n" + BUTTON_MAPPING_INSTRUCTIONS
                route = current_route
                if args.navigation_telemetry:
                    displacement, stalled_attempts = navigation_delta(
                        previous_waypoint, waypoint,
                        history[-1].get("actions", []) if history else [], stalled_attempts)
                    previous_waypoint = waypoint
                    forward = waypoint.get("camera", {}).get("forward")
                    movement_basis = {}
                    if forward and len(forward) == 3:
                        movement_basis = {
                            "left_stick_forward_y_minus_1_world_xy": forward[:2],
                            "left_stick_right_x_plus_1_world_xy": [forward[1], -forward[0]],
                        }
                    position = waypoint.get("position")
                    camera_position = waypoint.get("camera", {}).get("position")
                    head_position = waypoint.get("head_position")
                    if position and camera_position:
                        movement_basis["camera_height_above_feet"] = camera_position[2] - position[2]
                    if position and head_position:
                        movement_basis["actor_head_height_above_feet"] = head_position[2] - position[2]
                    prompt += "\nMeasured navigation (read-only, not a completion signal): " + json.dumps({
                        "position": waypoint.get("position"),
                        "angles_radians": waypoint.get("angles"),
                        "camera_forward": waypoint.get("camera", {}).get("forward"),
                        "since_previous_observation": displacement,
                        **movement_basis,
                    })
                    prompt += "\nMap axes: yaw 0 faces +X, pi/2 +Y, pi -X, 3pi/2 -Y. Compare positions across turns to detect blocked movement and retracing. Terrain and safe paths still require the screenshot; coordinates are not permission to walk through walls or over cliffs."
                    if displacement and displacement["low_displacement_after_movement"]:
                        prompt += "\nYour last movement produced less than0.25 world units of net displacement. This is an observation, not proof of a wall: inspect the screenshot for loading, obstacles, or a return to the same position. Do not describe this as forward progress. If it repeats, inspect a different visible opening or report blocked instead of repeating the same movement."
                    prompt += "\nMovement vectors above are for the LEFT stick. Facing west, right strafe (+1 X) moves north (+Y); left strafe moves south. Prefer turning to face a clear path and walking forward over navigating backward. The RIGHT stick only turns/tilts the camera."
                    prompt += "\nCamera height also changes with damage flinch and animation; a low camera alone does not establish crouching. Compare the actor's head height, the screenshot and recent input before toggling Circle. A standing Titan's actor head is approximately1.65m above its feet. Do not repeatedly toggle crouch in response to camera bob or incoming attacks."
                    prompt += '\nHeading helper: {"kind":"face","control":"right","x":-1,"y":0,"seconds":4} faces WEST using bounded controller pulses and heading feedback. Here x/y are the desired WORLD direction, not stick axes: north=(0,1), east=(1,0), south=(0,-1), west=(-1,0). It does not move the actor. Use face for large turns instead of repeatedly undoing half-turns. Check its execution receipt and the next screenshot before walking.'
                if squad_hint is not None:
                    prompt += "\nFresh read-only squad positions: " + json.dumps(squad_hint)
                    prompt += "\nThese supersede old target coordinates. Members are targeting hints, not proven alive or safe player landings. Empty/missing samples do not mean mission complete. Use the current screenshot for terrain and actual combat feedback. Never walk through cover or cliffs to reach a coordinate."
                prompt += "\n" + bubble_feedback()
                prompt += "\nDuring sustained exploration, use normal button actions when useful: Select to check the objective in NavMode, L3 to sprint on a clear path, or Cross to jump an obstacle. Gameplay inactivity tracks button changes separately from stick movement, so walking and turning alone can still return the player to Orbit. Record these actions normally; do not fire blindly or invent interactions."
                if args.lift_jump:
                    prompt += (
                        '\nOptional Titan Lift preset: {"kind":"press","control":"lift_jump",'
                        '"x":0,"y":-1,"seconds":1.2} keeps movement active while issuing '
                        'Cross for0.12s, release0.12s, then Cross0.12s, all in one remote '
                        'input-script process. seconds is the TOTAL action duration, bounded '
                        '0.36..4s. Use only for a visible safe ledge or landing; inspect afterward. '
                        'Separate Cross actions have SSH latency and may miss airborne Lift. '
                        'Ordinary cross remains a single press. This preset does not prove a safe path.'
                    )
                prompt += "\nSmall right-stick inputs can fall inside the game's deadzone. If a turn does not change the reticle or measured heading, use a stronger but shorter pulse, then observe before firing. Do not repeat fire at the old location while claiming that an ineffective turn aimed at a new target."
                if args.steering_file:
                    note = args.steering_file.read_text()
                    if len(note) > 4096:
                        raise ValueError("supervisor steering note exceeds4096 characters")
                    prompt += "\nCURRENT SUPERVISOR NOTE (same game session): " + note
                if args.objective_survey:
                    prompt += "\nOBJECTIVE SURVEY: follow this route's stopping condition. No Tower round-trip requirement. Set checkpoint to the newly visible objective/marker description whenever it changes; otherwise empty. Do not infer completion from reaching coordinates."
                if step == 0 and args.session_note:
                    prompt += f"\nSupervisor update: {args.session_note}"
                if args.pause_while_thinking:
                    prompt += "\nEmulator pause assistance is enabled while you decide; brief periodic network pumps can advance the scene slightly. All requested controller actions execute with the game running. The RPCS3 “Press and hold START to resume” overlay is produced by this assistance; do not press Start in response, because the harness resumes automatically and Start would open the game menu. Paused wall time does not count as an in-world dwell."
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
                validate(decision, allow_face=args.navigation_telemetry, allow_lift_jump=args.lift_jump)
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
            execute_action_batch(remote, decision, step, out / "inputs.jsonl", args.camera_mode)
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
