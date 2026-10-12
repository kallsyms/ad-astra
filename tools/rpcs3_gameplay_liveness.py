#!/usr/bin/env python3
"""Bounded sole-controller movement with native input-clock feedback.

This diagnostic sends ordinary reload and strafe inputs. It never writes native
clocks, gameplay counters or server state. Stop it before using another driver;
the per-port lock excludes only another instance of this helper.
"""
import argparse
import fcntl
import json
import math
from pathlib import Path
import signal
import subprocess
import sys
import time

from rpcs3_inactivity_probe import changes, inspect, pointer


class CycleRejected(RuntimeError):
    def __init__(self, reason, receipt):
        super().__init__(reason)
        self.receipt = receipt


def input_cycle(guard, sample, pad, *, strafe):
    """Do not continue when receipts lack independently observed clock changes."""
    before_actor = guard()
    before = sample()
    pad("clear", "--all")
    guard()
    pad("press", "square", "--duration", "1.5")
    guard()
    pad("stick", "left", "--x", str(strafe), "--y", "0", "--duration", "1.5")
    after_actor = guard()
    after = sample()
    feedback = changes(before, after)
    distance = math.dist(before_actor["position"], after_actor["position"])
    receipt = dict(before=before, after=after, feedback=feedback,
                   before_position=before_actor["position"],
                   after_position=after_actor["position"], distance=distance)
    if not feedback["both_categories_observed"] or not feedback["combined_advanced"]:
        raise CycleRejected("normal inputs did not advance both native clocks and their combined timestamp", receipt)
    if not math.isfinite(distance) or distance > 12:
        raise CycleRejected("movement exceeded the bounded local strafe envelope", receipt)
    return receipt


def compact_clock(sample):
    keys = ("wall_timestamp", "process", "selected_user", "stage", "clock_ready",
            "clock_source", "age_available", "clock_ms", "digital_ms", "analog_ms",
            "combined_ms", "inactivity_age_ms", "inactivity_threshold_ms")
    return {key: sample[key] for key in keys}


def locked_controller(port, *, directory=Path("/tmp")):
    lock = (directory / f"d1-gameplay-liveness-{port}.lock").open("a+")
    try:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
    except BlockingIOError:
        lock.close()
        raise RuntimeError("another gameplay-liveness controller holds this PINE port") from None
    return lock


def clear_owned_pad(identity, verify, read_identity, clear):
    verify()
    if read_identity() != identity:
        raise RuntimeError("emulator lifetime changed before clear")
    return clear()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--owner", type=lambda value: int(value, 0), required=True,
                        help="exact current guardian full owner, including generation")
    parser.add_argument("--bubble", type=int, required=True)
    parser.add_argument("--ipc-port", type=int, default=28012)
    parser.add_argument("--seconds", type=float, default=120)
    parser.add_argument("--interval", type=float, default=30,
                        help="interval between real input cycles,10..60 seconds")
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if (args.pid <= 0 or not 0 < args.owner < 0xFFFFFFFF
            or not 0 <= args.bubble <= 65535 or not 1 <= args.ipc_port <= 65535
            or not math.isfinite(args.seconds) or not 5 <= args.seconds <= 600
            or not math.isfinite(args.interval) or not 10 <= args.interval <= 60):
        parser.error("require exact PID/owner/bubble, duration5..600s and interval10..60s")

    from rpcs3_assist_probe import player_snapshot, process_identity
    from rpcs3ctl import PineClient
    from rpcs3_transition_state import verify_peer

    client = PineClient(args.ipc_port)
    identity = process_identity()
    if identity[0] != args.pid:
        raise RuntimeError("tracked emulator PID differs from requested PID")
    control = Path(__file__).with_name("rpcs3ctl.py")
    args.output.parent.mkdir(parents=True, exist_ok=True)
    with locked_controller(args.ipc_port), args.output.open("x", buffering=1) as journal:
        def record(event, **values):
            journal.write(json.dumps(dict(time=time.time(), event=event, **values)) + "\n")

        def guard():
            verify_peer(args.ipc_port, args.pid)
            if process_identity() != identity:
                raise RuntimeError("emulator lifetime changed")
            world = pointer(client.read("read32", 0x01ABC8AC), "activity controller")
            if client.read("read32", world + 0x90) != args.bubble:
                raise RuntimeError("current bubble changed")
            actor, _ = player_snapshot(client, expected_owner=args.owner)
            if actor["camera"]["camera_mode"] != 4:
                raise RuntimeError("first-person ownership changed")
            if (client.read("read32", 0x01ABC8AC) != world
                    or client.read("read32", world + 0x90) != args.bubble):
                raise RuntimeError("current bubble changed during observation")
            verify_peer(args.ipc_port, args.pid)
            if process_identity() != identity:
                raise RuntimeError("emulator lifetime changed during observation")
            return actor

        def sample():
            guard()
            observation = inspect(client, process_identity, input_clocks_only=True)
            guard()
            return observation

        def pad(*command):
            guard()
            started = time.time()
            result = subprocess.run(
                [sys.executable, str(control), "pad", "--ipc-port", str(args.ipc_port), *command],
                check=True, capture_output=True, text=True, timeout=10,
            )
            record("input", started_at=started, ended_at=time.time(),
                   command=list(command), receipt=result.stdout.strip())

        deadline = time.monotonic() + args.seconds
        negligible = 0
        cycle = 0
        def terminate(_signal, _frame):
            raise SystemExit("termination requested")
        signal.signal(signal.SIGTERM, terminate)
        try:
            guard()
            record("armed", pid=args.pid, process=list(identity), owner=args.owner,
                   bubble=args.bubble, seconds=args.seconds, interval=args.interval,
                   native_clock_writes=0,
                   lock_limit="excludes this helper only; stop before any other controller")
            while time.monotonic() + 4 <= deadline:
                started = time.monotonic()
                receipt = input_cycle(guard, sample, pad, strafe=0.55 if cycle % 2 == 0 else -0.55)
                record("verified_cycle", cycle=cycle, before=compact_clock(receipt["before"]),
                       after=compact_clock(receipt["after"]), feedback=receipt["feedback"],
                       before_position=receipt["before_position"],
                       after_position=receipt["after_position"], distance=receipt["distance"])
                negligible = negligible + 1 if receipt["distance"] < 0.25 else 0
                if negligible >= 3:
                    raise RuntimeError("three real movement attempts had negligible displacement")
                cycle += 1
                until = min(deadline, started + args.interval)
                while time.monotonic() < until:
                    guard()
                    time.sleep(max(0, min(0.5, until - time.monotonic())))
            record("finished", verified_cycles=cycle, mission_completion_verified=False)
        except BaseException as error:
            if isinstance(error, CycleRejected):
                receipt = error.receipt
                record("unverified_cycle", cycle=cycle, before=compact_clock(receipt["before"]),
                       after=compact_clock(receipt["after"]), feedback=receipt["feedback"],
                       distance=receipt["distance"])
            record("stopped", reason=str(error) or type(error).__name__, verified_cycles=cycle)
            raise
        finally:
            # Clear only the original PINE peer, even after scene/owner loss.
            # Do not touch a replacement emulator using the same port.
            try:
                result = clear_owned_pad(
                    identity, lambda: verify_peer(args.ipc_port, args.pid), process_identity,
                    lambda: subprocess.run(
                        [sys.executable, str(control), "pad", "--ipc-port", str(args.ipc_port), "clear", "--all"],
                        check=True, capture_output=True, text=True, timeout=10,
                    ),
                )
                record("pad_cleared", receipt=result.stdout.strip())
            except Exception as error:
                record("clear_unverified", reason=str(error))


if __name__ == "__main__":
    main()
