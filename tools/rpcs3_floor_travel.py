#!/usr/bin/env python3
"""Bounded ordinary travel between two reviewed floor points, with one owner.

This is a controller task, not a heartbeat generator. A look action, blocked
stick or stale gameplay stream fails the task. It never writes player memory.
Stop and await lease release before a route or measurement takes control.
Travel alone does not qualify inactivity protection. --input-feedback also
checks the objective with Select and requires all three native input clocks
to advance after that check and actual movement.
"""
import argparse
import contextlib
import json
import math
from pathlib import Path
import re
import shlex
import subprocess
import sys
import time

from rpcs3_visual_drive import Remote
from rpcs3_mission_route import latest_selection
from verify_bubble_roundtrip import read_activity_sessions
from rpcs3_inactivity_probe import changes as input_changes


UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
SNAPSHOT = """import json,os,sys
os.environ['XDG_RUNTIME_DIR']=sys.argv[2]
sys.path.insert(0,sys.argv[1])
from rpcs3ctl import PineClient
from rpcs3_assist_probe import process_identity
from rpcs3_memory import relocation_lifetime,actor_snapshot
from rpcs3_transition_state import verify_peer
expected=json.loads(sys.argv[3]);expected['process']=tuple(expected['process'])
if process_identity()!=expected['process']:raise RuntimeError('leased process changed')
verify_peer(28012,expected['process'][0])
c=PineClient(28012)
if c.status()['status']!='running':raise RuntimeError('running gameplay required')
life,address=relocation_lifetime(c,expected=expected)
actor=actor_snapshot(c,address)
feedback=None
if len(sys.argv)>4 and sys.argv[4]=='1':
 from rpcs3_inactivity_probe import inspect
 feedback=inspect(c,process_identity,input_clocks_only=True)
relocation_lifetime(c,expected=life)
verify_peer(28012,expected['process'][0])
print(json.dumps(dict(lifetime=life,position=actor['position'],camera=actor['camera']['camera_mode'],input_feedback=feedback)))
"""


def require(value, message):
    if not value:
        raise RuntimeError(message)


def distance(a, b):
    return math.sqrt(sum((x - y) ** 2 for x, y in zip(a, b)))


def validate_plan(plan):
    points = plan["points"]
    require(len(points) == 2 and all(len(p) == 3 and
            all(isinstance(v, (int, float)) and math.isfinite(v) and abs(v) < 10000
                for v in p) for p in points), "two finite reviewed floor points required")
    require(0.8 <= distance(*points) <= 8 and abs(points[0][2] - points[1][2]) <= 1,
            "only a short reviewed same-floor segment is supported")
    require(len(plan.get("sources", [])) == 2 and all(
        row.get("path") and re.fullmatch(r"[0-9a-f]{64}", row.get("sha256", ""))
        for row in plan["sources"]), "both measured floor points need source pins")
    require(type(plan["bubble"]) is int and 0 <= plan["bubble"] < 1024,
            "reviewed Current required")
    require(re.fullmatch(r"[0-9a-f]{24}", plan.get("selector_hex", "")),
            "exact reviewed activity selector required")
    return points


def on_segment(position, points):
    a, b = points
    delta = [y - x for x, y in zip(a, b)]
    fraction = sum((x - y) * d for x, y, d in zip(position, a, delta)) / sum(d*d for d in delta)
    nearest = [x + max(0, min(1, fraction)) * d for x, d in zip(a, delta)]
    return distance(position, nearest) <= 1.0


def traffic(trace, binding, bubble, *, selector, now=None):
    now = time.time() if now is None else now
    require(latest_selection(trace)[0] == selector, "selected activity changed")
    sessions = read_activity_sessions(trace, decode_sensor_state=False)
    session = sessions.get(binding["connection"])
    require(session is not None and session.get("admission_token") == binding["admission_token"],
            "exact gameplay admission changed")
    require(session["transitions"] and session["transitions"][-1]["index"] == bubble,
            "gameplay Current changed")
    require(not any(e["client"] and e["kind"] == 14 for e in session["events"]),
            "gameplay admission explicitly left")
    require(0 <= now - session["last_client"] < 10, "gameplay traffic is stale")
    return session["last_client"]


class LeasedRemote(Remote):
    """Fence every transport call, including a face action's internal pulses."""
    def __init__(self, *args, lease_owned, **kwargs):
        super().__init__(*args, **kwargs)
        self.lease_owned = lease_owned
        self.mutation_gate = None

    def command(self, argv, **kwargs):
        require(self.lease_owned(), "controller lease lost")
        result = super().command(argv, **kwargs)
        require(self.lease_owned(), "controller lease lost")
        return result

    def ctl(self, *argv, **kwargs):
        require(self.lease_owned(), "controller lease lost")
        if argv and argv[0] == "pad" and argv[1:2] != ("clear",):
            require(self.mutation_gate is not None, "travel action gate missing")
            self.mutation_gate()
        return super().ctl(*argv, **kwargs)


class Travel:
    def __init__(self, remote, trace, binding, plan, snapshot, journal,
                 stopped=lambda: False, lease_owned=lambda: True,
                 clock=time.monotonic, sleep=time.sleep, input_feedback=False):
        self.remote, self.trace, self.binding, self.plan = remote, trace, binding, plan
        self.snapshot, self.journal, self.stopped = snapshot, journal, stopped
        self.lease_owned = lease_owned
        self.clock, self.sleep = clock, sleep
        self.points = validate_plan(plan)
        self.deadline = math.inf
        self.input_feedback = input_feedback

    def observe(self):
        require(self.lease_owned(), "controller lease lost")
        stamp = traffic(self.trace, self.binding, self.plan["bubble"],
                        selector=self.plan["selector_hex"])
        state = self.snapshot()
        require(state["lifetime"] == self.binding["lifetime"], "owned player lifetime changed")
        require(state["camera"] == self.plan.get("camera_mode", 4), "playable camera changed")
        require(on_segment(state["position"], self.points), "player left reviewed floor segment")
        if self.input_feedback:
            require(isinstance(state.get("input_feedback"), dict),
                    "native input clock feedback is required")
        return state, stamp

    def action_gate(self, deadline):
        require(self.lease_owned(), "controller lease lost")
        require(not self.stopped(), "controller stop requested")
        require(self.clock() < min(deadline, self.deadline), "bounded travel leg expired")

    def leg(self, target):
        before, previous_traffic = self.observe()
        start = before["position"]
        require(distance(start, target) > 0.35, "look or dwell is not a travel leg")
        deadline = min(self.clock() + 20, self.deadline)
        self.remote.mutation_gate = lambda: self.action_gate(deadline)
        if self.input_feedback:
            # Ordinary objective inspection supplies a meaningful digital
            # category change without firing, interacting or changing policy.
            # A requested press is insufficient; the native clocks below must
            # independently confirm sampling after movement as well.
            for _ in range(2):
                self.action_gate(deadline)
                self.remote.action(dict(kind="press", control="select", x=0, y=0, seconds=0.35))
        while True:
            self.action_gate(deadline)
            current, _ = self.observe()
            remaining = distance(current["position"], target)
            if remaining <= 0.35:
                break
            vector = [b - a for a, b in zip(current["position"], target)]
            self.action_gate(deadline)
            faced = self.remote.action(dict(kind="face", control="right", x=vector[0],
                                            y=vector[1], seconds=4))
            require(faced.get("reached"), "ordinary heading control did not settle")
            pre_move, _ = self.observe()
            self.action_gate(deadline)
            self.remote.action(dict(kind="stick", control="left", x=0, y=-1,
                                    seconds=min(0.35, max(0.10, remaining / 6))))
            after, _ = self.observe()
            moved = distance(pre_move["position"], after["position"])
            require(moved >= 0.15, "blocked stick or look-only input: no actual displacement")
            require(distance(after["position"], target) < remaining - 0.05,
                    "ordinary movement made no progress toward reviewed floor point")
            self.journal(dict(kind="movement", before=pre_move, after=after, displacement=moved))
        require(distance(start, current["position"]) >= 0.5,
                "look or short jitter cannot qualify travel")
        traffic_deadline = min(self.clock() + 3, self.deadline)
        while True:
            after, stamp = self.observe()
            if stamp > previous_traffic:
                break
            require(self.clock() < traffic_deadline, "no new gameplay traffic during travel")
            self.sleep(0.25)
        result = dict(kind="leg", target=target, before=before, after=after,
                      displacement=distance(start, after["position"]),
                      previous_client_time=previous_traffic, client_time=stamp)
        if self.input_feedback:
            feedback = input_changes(before["input_feedback"], after["input_feedback"])
            require(all(feedback[key] for key in
                        ("digital_advanced", "analog_advanced", "combined_advanced")),
                    "native digital/analog/combined input clocks did not all advance")
            result["input_changes"] = feedback
        self.journal(result)
        return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--host", required=True)
    parser.add_argument("--container", required=True)
    parser.add_argument("--control", default="/run/tools/rpcs3ctl.py")
    parser.add_argument("--tools", default="/run/tools")
    parser.add_argument("--runtime-dir", default="/tmp/runtime-root")
    parser.add_argument("--trace", type=Path, required=True)
    parser.add_argument("--binding", type=Path, required=True)
    parser.add_argument("--plan", type=Path, required=True)
    parser.add_argument("--lease-path", required=True, help="same owned host flock used by other controllers")
    parser.add_argument("--stop-file", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--seconds", type=float, default=180)
    parser.add_argument("--input-feedback", action="store_true",
                        help="check the objective and require native digital/analog/combined clock advances")
    args = parser.parse_args()
    require(0 < args.seconds <= 300 and not args.output.exists() and not args.stop_file.exists(),
            "new evidence/stop paths and a deadline of at most300s required")
    require(args.lease_path.startswith("/home/") and ".." not in Path(args.lease_path).parts,
            "exact owned host controller lease path required")
    binding = json.loads(args.binding.read_text())
    require(binding["container"] == args.container and binding["lifetime"]["uuid"] == UUID,
            "independently qualified container and executable binding required")
    plan = json.loads(args.plan.read_text())
    validate_plan(plan)
    command = ["flock", "-n", args.lease_path, "python3", "-c",
               "import sys; print('LOCKED',flush=True); sys.stdin.read()"]
    lease = subprocess.Popen(["ssh", "-o", "BatchMode=yes", "-o", "ConnectTimeout=5",
                              args.host, shlex.join(command)], stdin=subprocess.PIPE,
                             stdout=subprocess.PIPE, text=True)
    locked = False
    remote = None
    forced_holder_cleanup = False
    holder_exit = None
    status = "failed"
    try:
        require(lease.stdout.readline().strip() == "LOCKED", "another controller owns the client")
        locked = True
        owned = lambda: lease.poll() is None
        remote = LeasedRemote(args.host, args.container, args.control, ":99", lease_owned=owned)
        def snapshot():
            result = remote.command(["python3", "-c", SNAPSHOT, args.tools, args.runtime_dir,
                                     json.dumps(binding["lifetime"]),
                                     "1" if args.input_feedback else "0"], capture_output=True)
            return json.loads(result.stdout)
        with args.output.open("x") as stream:
            def journal(event):
                stream.write(json.dumps(dict(time=time.time(), **event)) + "\n")
                stream.flush()
            controller = Travel(remote, args.trace, binding, plan, snapshot, journal,
                                stopped=args.stop_file.exists, lease_owned=owned,
                                input_feedback=args.input_feedback)
            deadline = time.monotonic() + args.seconds
            controller.deadline = deadline
            try:
                state, _ = controller.observe()
                index = max(range(2), key=lambda i: distance(state["position"], plan["points"][i]))
                while not args.stop_file.exists() and time.monotonic() < deadline:
                    controller.leg(plan["points"][index])
                    index = 1 - index
                    # Short bounded dwell; look input never substitutes for the next travel leg.
                    for _ in range(10):
                        if args.stop_file.exists() or time.monotonic() >= deadline:
                            break
                        controller.observe()
                        time.sleep(1)
                status = "stopped" if args.stop_file.exists() else "deadline"
            except RuntimeError as exc:
                if args.stop_file.exists() and str(exc) == "controller stop requested":
                    status = "stopped"
                else:
                    journal(dict(kind="refusal", error=str(exc)))
                    raise
            finally:
                journal(dict(kind="end", status=status))
    finally:
        if locked and remote is not None and lease.poll() is None:
            with contextlib.suppress(Exception):
                remote.ctl("pad", "clear", "--all")
        with contextlib.suppress(BrokenPipeError):
            lease.stdin.close()
        try:
            holder_exit = lease.wait(timeout=5)
        except subprocess.TimeoutExpired:
            # This Popen is the exact SSH lease holder we created, never RPCS3
            # or another lane's host process.
            forced_holder_cleanup = True
            lease.terminate()
            try:
                holder_exit = lease.wait(timeout=3)
            except subprocess.TimeoutExpired:
                lease.kill()
                holder_exit = lease.wait(timeout=3)
    print(json.dumps(dict(status=status, local_holder_exited=True,
                          remote_lease_release="acknowledged" if holder_exit == 0
                          and not forced_holder_cleanup else "unknown",
                          forced_holder_cleanup=forced_holder_cleanup, memory_writes=0)))


if __name__ == "__main__":
    try:
        main()
    except (RuntimeError, subprocess.SubprocessError) as error:
        print(json.dumps(dict(status="failed", error=str(error))), file=sys.stderr)
        raise SystemExit(2)
