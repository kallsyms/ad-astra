#!/usr/bin/env python3
"""Opt-in reserve ammunition refill for owned PS3 1.24 weapons.

Inspect by default. Refills change reserve counts only, bounded by the observed
total-capacity stat; native reloads and actual attacks still drive gameplay.
Run in the custom Linux RPCS3 container. A new write journal is required.
"""
import argparse
import json
import math
from pathlib import Path
import time

from rpcs3_assist_probe import AssistSuspended, OwnedComponentProbe
from rpcs3_vitality_assist import inspect
from rpcs3_weapon_ammo import SELECTOR_DEFINITION, SELECTOR_SCHEMA, read_weapons


def weapon_bindings(snapshot):
    # Ammunition can legitimately change after a write. Entity/component
    # identities, addresses and capacity must remain the ones validated before it.
    return [{key: value for key, value in weapon.items()
             if key not in ("loaded", "reserve")}
            for weapon in snapshot["weapons"]]


def refill_reserves(client, before, log):
    owner, selector = before["owner"], before["selector_handle"]
    current = read_weapons(client, owner, selector)
    if weapon_bindings(current) != weapon_bindings(before):
        raise RuntimeError("equipment changed before refill; no write made")
    if current["weapons"] != before["weapons"]:
        raise AssistSuspended("ammunition changed before refill; no write made")
    writes = []
    for weapon in current["weapons"]:
        if not weapon["equipped"]:
            continue
        # Flooring the observed stat is conservative when a perk produces a
        # fractional capacity. Never remove already-present ammunition.
        target = max(0, math.floor(weapon["total_capacity_stat"]) - weapon["loaded"])
        if weapon["reserve"] < target:
            writes.append(("write32", weapon["magazine_address"] + 0x184, target))
    if not writes:
        return False
    log.write(json.dumps(dict(time=time.time(), status="planned", before=current,
                             writes=writes)) + "\n")
    log.flush()
    client.write_many(writes)
    # A write failure or failed post-write guard is never retried: some writes
    # may already have reached the emulator. Inspect the planned receipt.
    after = read_weapons(client, owner, selector)
    if weapon_bindings(after) != weapon_bindings(current):
        raise RuntimeError("weapon binding changed during refill; inspect receipt")
    log.write(json.dumps(dict(time=time.time(), status="written", after=after)) + "\n")
    log.flush()
    return True


def run_refills(client, initial, seconds, output):
    if seconds is not None and not 0 < seconds <= 600:
        raise ValueError("maintenance must be in (0,600] seconds")
    probe = OwnedComponentProbe(client, initial, SELECTOR_DEFINITION, SELECTOR_SCHEMA, ())
    deadline = time.monotonic() + (seconds or 0)
    with output.open("x") as log:
        first = True
        while first or time.monotonic() < deadline:
            first = False
            try:
                state = probe.read()
                weapons = read_weapons(client, state["owner"], probe.handle)
                probe.guard(state)
            except AssistSuspended as exc:
                log.write(json.dumps(dict(time=time.time(), status="suspended",
                                         reason=str(exc))) + "\n")
                log.flush()
            else:
                try:
                    refill_reserves(client, weapons, log)
                except AssistSuspended as exc:
                    # Only the pre-write ammunition race is recoverable here.
                    # Equipment changes and errors after a write remain fatal.
                    log.write(json.dumps(dict(time=time.time(), status="suspended",
                                             reason=str(exc))) + "\n")
                    log.flush()
                    if seconds is None:
                        raise  # A single requested fill did not take place.
                probe.guard(state)
            if seconds is None or time.monotonic() >= deadline:
                return
            time.sleep(1)


def main():
    from rpcs3ctl import PineClient
    parser = argparse.ArgumentParser(description=__doc__)
    modes = parser.add_mutually_exclusive_group()
    modes.add_argument("--fill", action="store_true")
    modes.add_argument("--maintain-seconds", type=float)
    parser.add_argument("--output", type=Path)
    parser.add_argument("--ipc-port", type=int, default=28012)
    args = parser.parse_args()
    if args.maintain_seconds is not None and not 0 < args.maintain_seconds <= 600:
        parser.error("maintenance must be in (0,600] seconds")
    writing = args.fill or args.maintain_seconds is not None
    if writing and args.output is None:
        parser.error("writes require a new --output receipt")
    client = PineClient(args.ipc_port)
    initial = inspect(client, SELECTOR_DEFINITION, SELECTOR_SCHEMA, ())
    selector = client.read("read32", initial["component"] + 0x14)
    print(json.dumps(read_weapons(client, initial["owner"], selector)), flush=True)
    if writing:
        run_refills(client, initial, args.maintain_seconds, args.output)


if __name__ == "__main__":
    main()
