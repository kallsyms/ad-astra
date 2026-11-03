#!/usr/bin/env python3
"""One ordinary heavy-to-primary burst under the existing camera helper."""
import argparse
import json
import os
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

CONTROL = "/run/tools/rpcs3ctl.py"


def record(kind, **values):
    with Path("/run/evidence/client002/weapon-sequence003.jsonl").open("a") as log:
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


def fire():
    before = snapshot()
    if before["active_slot"] != 2:
        raise RuntimeError("prepared heavy weapon must be selected")
    pad("press", "l1", "r1", "--duration", "7")
    pad("press", "triangle", "--duration", ".12")
    end = time.monotonic() + 1
    while True:
        after = snapshot()
        if weapon_bindings(after) != weapon_bindings(before):
            raise RuntimeError("weapon bindings changed during ordinary switch")
        if after["active_slot"] == 0:
            break
        if time.monotonic() >= end:
            raise RuntimeError("ordinary primary switch did not settle")
        time.sleep(.05)
    pad("press", "l1", "r1", "--duration", "4")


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
    if arguments != ["pad", "press", "l1", "r1", "--duration", "13.0"]:
        raise RuntimeError("only the fixed bounded ordinary sequence is supported")
    try:
        fire()
    finally:
        pad("clear", "--all")


if __name__ == "__main__":
    main()
