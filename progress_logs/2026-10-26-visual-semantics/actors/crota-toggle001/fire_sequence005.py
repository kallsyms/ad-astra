#!/usr/bin/env python3
"""One ordinary heavy-to-primary burst under the existing camera helper."""
import argparse
import json
import os
import signal
import struct
from pathlib import Path
import subprocess
import sys
import time

sys.path.insert(0, "/run/tools")
from rpcs3_assist_probe import player_snapshot, process_identity
from rpcs3_ammo_assist import weapon_bindings
from rpcs3_transition_state import verify_peer
from rpcs3_vitality_assist import inspect
from rpcs3_weapon_ammo import SELECTOR_DEFINITION, SELECTOR_SCHEMA, read_weapons
from rpcs3ctl import PineClient
from dose_contract001 import segment, HEAVY_ROUNDS, PRIMARY_TICKS

CONTROL = "/run/tools/rpcs3ctl.py"


def record(kind, **values):
    with Path(os.environ["D1_CROTA_WEAPON_JOURNAL"]).open("a") as log:
        log.write(json.dumps(dict(time=time.time(), kind=kind, **values)) + "\n")


def pad(*arguments):
    record("ordinary_input_started", arguments=arguments)
    subprocess.run(["python3", CONTROL, "pad", *arguments], check=True, timeout=12)
    record("ordinary_input_finished", arguments=arguments)


def snapshot():
    client = PineClient(28012)
    pid = int(os.environ["D1_CROTA_PID"])
    start = int(os.environ["D1_CROTA_START"])
    owner = int(os.environ["D1_CROTA_GUARDIAN"])
    verify_peer(28012, pid)
    if process_identity() != (pid, start):
        raise RuntimeError("native lifetime changed")
    player_snapshot(client, owner)
    initial = inspect(client, SELECTOR_DEFINITION, SELECTOR_SCHEMA, ())
    if initial["owner"] != owner:
        raise RuntimeError("player lifetime changed")
    selector = client.read("read32", initial["component"] + 0x14)
    result = read_weapons(client, owner, selector)
    definitions = {row["slot"]: row["definition"] for row in result["weapons"]}
    if definitions != {0: "80a6a09d", 1: "80a6a0d7", 2: "80a6a099"}:
        raise RuntimeError("prepared weapons changed")
    record("owned_weapon_observation", snapshot=result)
    return result


def wait_loaded(expected, before, cap=7):
    end = time.monotonic() + cap
    while True:
        current = snapshot()
        if weapon_bindings(current) != weapon_bindings(before):
            raise RuntimeError("weapon bindings changed during normal reload")
        loaded = {row["slot"]: row["loaded"] for row in current["weapons"]}
        if all(loaded[slot] == value for slot, value in expected.items()):
            return current
        if time.monotonic() >= end:
            raise RuntimeError("normal reload did not settle within bound")
        time.sleep(.05)


def prepare():
    before = snapshot()
    loaded = {row["slot"]: row["loaded"] for row in before["weapons"]}
    if before["active_slot"] == 0 and loaded[0] != 72:
        pad("press", "square", "--duration", ".12")
        wait_loaded({0: 72}, before)
    if snapshot()["active_slot"] != 2:
        pad("press", "triangle", "--duration", ".8")
        time.sleep(.4)
    current = snapshot()
    if current["active_slot"] != 2:
        raise RuntimeError("ordinary heavy selection did not settle")
    loaded = {row["slot"]: row["loaded"] for row in current["weapons"]}
    if loaded[2] != 49:
        pad("press", "square", "--duration", ".12")
    after = wait_loaded({0: 72, 2: 49}, before)
    print(json.dumps(dict(status="normally_prepared", snapshot=after)))


def clock_and_weapon():
    weapon = snapshot()
    client = PineClient(28012)
    pointer = client.read("read32", 0x01AB6710)
    if not 0x10000 <= pointer < 0xBFFFFF00 or pointer % 4:
        raise RuntimeError("invalid native clock pointer")
    started = time.time()
    hz, scale, tick = client.read_many([("read32", pointer + offset) for offset in (4, 8, 12)])
    finished = time.time()
    if (hz != 30 or abs(struct.unpack(">f", struct.pack(">I", scale))[0] - 1/30) > 1e-6
            or client.read("read32", 0x01AB6710) != pointer):
        raise RuntimeError("native clock conversion or lifetime changed")
    active = next(row for row in weapon["weapons"] if row["slot"] == weapon["active_slot"])
    return dict(clock_identity=[pointer, hz, scale], tick=tick,
                clock_time=(started + finished) / 2, read_interval_unix=[started, finished],
                bindings=weapon_bindings(weapon), slot=weapon["active_slot"], loaded=active["loaded"])


def fire():
    before = snapshot()
    loaded = {row["slot"]: row["loaded"] for row in before["weapons"]}
    if before["active_slot"] != 2 or loaded[0] != 72 or loaded[2] != 49:
        raise RuntimeError("full prepared heavy and primary magazines required")
    def hold():
        # Each acknowledged state expires in1000ms even if this process dies.
        pad("set", "--buttons", "l1,r1", "--ttl-ms", "1000")
    def clear():
        pad("clear", "--all")
    report = dict(heavy=segment(clock_and_weapon, hold, clear, lambda row: record("dose", **row),
                               slot=2, cap=12, rounds=HEAVY_ROUNDS))
    pad("press", "triangle", "--duration", ".12")
    end = time.monotonic() + 1.5
    while True:
        after = snapshot()
        if weapon_bindings(after) != weapon_bindings(before):
            raise RuntimeError("weapon bindings changed during ordinary switch")
        if after["active_slot"] == 0:
            break
        if time.monotonic() >= end:
            raise RuntimeError("ordinary primary switch did not settle")
        time.sleep(.03)
    report["primary"] = segment(clock_and_weapon, hold, clear, lambda row: record("dose", **row),
                                slot=0, cap=8, ticks=PRIMARY_TICKS)
    record("native_dose_completed", report=report)
    Path(os.environ["D1_CROTA_DOSE_REPORT"]).write_text(json.dumps(report, indent=2) + "\n")

def main():
    arguments = sys.argv[1:]
    if arguments[:1] == ["prepare"]:
        parser = argparse.ArgumentParser()
        parser.add_argument("action", choices=["prepare"])
        parser.add_argument("--pid", type=int, required=True)
        parser.add_argument("--start-ticks", type=int, required=True)
        parser.add_argument("--guardian", type=int, required=True)
        args = parser.parse_args(arguments)
        os.environ.update(D1_CROTA_PID=str(args.pid), D1_CROTA_START=str(args.start_ticks),
                          D1_CROTA_GUARDIAN=str(args.guardian))
        prepare()
        return
    if arguments == ["pad", "clear", "--all"]:
        pad("clear", "--all")
        return
    if arguments != ["pad", "press", "l1", "r1", "--duration", "22.0"]:
        raise RuntimeError("only the fixed bounded ordinary sequence is supported")
    def interrupted(signum, frame):
        raise RuntimeError("ordinary dose controller interrupted")
    signal.signal(signal.SIGTERM, interrupted)
    try:
        fire()
    finally:
        pad("clear", "--all")


if __name__ == "__main__":
    main()
