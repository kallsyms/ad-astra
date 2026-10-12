#!/usr/bin/env python3
"""Read native Destiny 1.24 input-watchdog clocks; never send inputs or write memory.

Run beside the sole controller's genuine inputs. The gameplay watchdog retains
the older digital-change and stick-category-change timestamp. Sampling input
duration or actor displacement cannot establish that either clock advanced.
"""
import argparse
import json
import math
from pathlib import Path
import time


UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
GAMEPLAY_STAGE = 36
USER_STRIDE = 0x140
# Independent native opcode spans are preserved in the watchdog contract fixture.
OPCODE_GUARDS = {
    0x00130604: 0x3C600189,  # Selected platform-user singleton.
    0x0013060C: 0x8063033C,
    0x00126E68: 0x8063D2E4,  # Runtime configuration singleton.
    0x00126E6C: 0x306330E0,
    0x00355D3C: 0x80640118,  # Controller current stage.
    0x008B3B08: 0x2C030024,
    0x008B3B18: 0x7C3D1840,  # Gameplay chooses the older input timestamp.
    0x008B3B20: 0x607D0000,
    0x008B3B50: 0xFBB60218,  # Combined timestamp remains monotonic.
    0x008B395C: 0x4B852CBD,  # Digital timestamp uses the native fallback clock.
    0x008B3AFC: 0x4B852B1D,  # Analog timestamp uses the same fallback clock.
    0x0035EC40: 0x7C3DD040,  # Strict inactivity-age comparison.
}


def pointer(value, name):
    if not 0x10000 <= value < 0x70000000 or value % 4:
        raise RuntimeError(f"invalid {name} pointer")
    return value


def inspect(client, process_identity, *, input_clocks_only=False):
    process = list(process_identity())
    if (client.status()["status"] != "running"
            or client.query_string("id") != "NPUB31202"
            or client.query_string("game-version") != "01.24"
            or client.query_string("uuid") != UUID):
        raise RuntimeError("running supported Destiny executable required")
    observed_opcodes = client.read_many([("read32", address) for address in OPCODE_GUARDS])
    if observed_opcodes != list(OPCODE_GUARDS.values()):
        raise RuntimeError("native inactivity opcode guards do not match")

    user_root, controller, config_root, ready = client.read_many([
        ("read32", 0x01897C48), ("read32", 0x01ABC89C),
        ("read32", 0x01A1D2E4), ("read8", 0x01A1D670)])
    pointer(user_root, "selected-user")
    pointer(controller, "world-controller")
    pointer(config_root, "configuration")
    if ready not in (0, 1):
        raise RuntimeError("invalid cached native clock readiness flag")
    if ready != 1 and not input_clocks_only:
        raise RuntimeError("cached native clock is not ready; fallback call is unsupported")
    selected, stage, raw_state, detail_state = client.read_many([
        ("read32", user_root + 0x33C), ("read32", controller + 0x118),
        ("read32", 0x01ABF3E4), ("read32", 0x01ABF3EC)])
    if not 0 <= selected <= 6 or stage != GAMEPLAY_STAGE:
        raise RuntimeError("active selected local user and gameplay stage36 required")
    if client.read("read8", 0x01B6AF80 + selected * 0x20) & 1 == 0:
        raise RuntimeError("selected user is absent from the native input monitor")
    effective_state = detail_state if raw_state == 2 else -1
    if effective_state not in (0, 1, 2):
        raise RuntimeError("unresolved native inactivity-threshold substate")

    config = pointer(config_root + 0x30E0, "controller configuration")
    thresholds = client.read_many([("read32", config + offset)
                                   for offset in (0x7C, 0x94, 0x98, 0x9C, 0xA0)])
    if any(value >= 0x80000000 for value in thresholds):
        raise RuntimeError("negative native timer configuration is unsupported")
    digital_address = 0x01B6B160 + selected * USER_STRIDE
    analog_address = 0x01B6B170 + selected * USER_STRIDE
    combined_address = 0x01B6B178 + selected * USER_STRIDE
    stage_started, digital, analog, combined = client.read_many([
        ("read64", controller + 0x120), ("read64", digital_address),
        ("read64", analog_address), ("read64", combined_address)])
    # These are cached, binary-normalized native input fields, not pad requests.
    normalized = 0x01B6B0A0 + selected * USER_STRIDE
    button_flags = client.read_many([("read8", normalized + 4 + index)
                                    for index in range(21)])
    pressure_flags = client.read_many([("read16", normalized + 0x1A + index * 2)
                                      for index in range(21)])
    categories = client.read_many([("read32", analog_address - 8),
                                   ("read32", analog_address - 4)])
    # Native ready0 calls00106618, whose extension lives in the caller's TLS.
    # Input timestamps still expose sampled changes; PINE alone cannot recover
    # the current fallback age. Host wall time must not substitute for it.
    clock = client.read("read64", 0x01A1D678) if ready else None
    if (any(value not in (0, 1) for value in button_flags + pressure_flags)
            or any(value > 4 for value in categories)
            or (clock is not None
                and any(value > clock for value in (stage_started, digital, analog, combined)))):
        raise RuntimeError("native input clock or normalized-state signature mismatch")
    after = client.read_many([
        ("read32", 0x01897C48), ("read32", 0x01ABC89C), ("read32", 0x01A1D2E4),
        ("read32", user_root + 0x33C), ("read32", controller + 0x118),
        ("read8", 0x01A1D670), ("read32", 0x01ABF3E4), ("read32", 0x01ABF3EC)])
    before = [user_root, controller, config_root, selected, stage, ready, raw_state, detail_state]
    names = ("user_root", "controller", "config_root", "selected_user", "stage",
             "clock_ready", "raw_substate", "detail_substate")
    changed = {name: dict(before=old, after=new)
               for name, old, new in zip(names, before, after) if old != new}
    later_process = list(process_identity())
    if later_process != process:
        changed["process"] = dict(before=process, after=later_process)
    later_uuid = client.query_string("uuid")
    if later_uuid != UUID:
        changed["uuid"] = dict(before=UUID, after=later_uuid)
    if changed:
        raise RuntimeError("native observation guard changed: " + json.dumps(changed, sort_keys=True))
    minimum_ms, inactivity_ms = thresholds[0], thresholds[effective_state + 1]
    inactivity_age = clock - combined if clock is not None else None
    stage_age = clock - stage_started if clock is not None else None
    return dict(wall_timestamp=time.time(), process=process, uuid=UUID,
                selected_user=selected, user_root=user_root, controller=controller,
                config_root=config_root, stage=stage, effective_substate=effective_state,
                clock_ready=ready, clock_ms=clock,
                clock_source="cached_native" if ready else "fallback_thread_local_unobserved",
                age_available=clock is not None,
                digital_ms=digital, analog_ms=analog, combined_ms=combined,
                digital_address=digital_address, analog_address=analog_address,
                combined_address=combined_address, inactivity_age_ms=inactivity_age,
                stage_age_ms=stage_age, stage_minimum_ms=minimum_ms,
                inactivity_threshold_ms=inactivity_ms,
                stage_threshold_passed=(minimum_ms == 0 or stage_age > minimum_ms)
                if stage_age is not None else None,
                inactivity_threshold_passed=(inactivity_ms != 0 and inactivity_age > inactivity_ms)
                if inactivity_age is not None else None,
                normalized_button_indices=[i for i, value in enumerate(button_flags) if value],
                normalized_pressure_indices=[i for i, value in enumerate(pressure_flags) if value],
                stick_categories=categories, writes=0, inputs_sent=0)


def changes(before, after):
    identity = ("process", "uuid", "selected_user", "user_root", "controller", "config_root",
                "stage", "effective_substate", "stage_minimum_ms", "inactivity_threshold_ms",
                "clock_ready", "clock_source")
    if any(before[key] != after[key] for key in identity):
        raise RuntimeError("native observation lifetime or timer policy changed")
    fields = ("digital_ms", "analog_ms", "combined_ms")
    if before["clock_ms"] is not None:
        fields += ("clock_ms",)
    if any(after[field] < before[field] for field in fields):
        raise RuntimeError("native input clocks regressed")
    digital = after["digital_ms"] > before["digital_ms"]
    analog = after["analog_ms"] > before["analog_ms"]
    return dict(digital_advanced=digital, analog_advanced=analog,
                both_categories_observed=digital and analog,
                combined_advanced=after["combined_ms"] > before["combined_ms"],
                digital_delta_ms=after["digital_ms"] - before["digital_ms"],
                analog_delta_ms=after["analog_ms"] - before["analog_ms"],
                combined_delta_ms=after["combined_ms"] - before["combined_ms"])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--ipc-port", type=int, default=28012)
    parser.add_argument("--seconds", type=float, default=0)
    parser.add_argument("--interval", type=float, default=0.5)
    parser.add_argument("--input-clocks-only", action="store_true",
                        help="allow native ready0; report timestamp advances with ages/deadlines null")
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if (not math.isfinite(args.seconds) or not 0 <= args.seconds <= 600
            or not math.isfinite(args.interval) or not 0.2 <= args.interval <= 15):
        parser.error("seconds must be 0..600 and interval 0.2..15")
    from rpcs3_assist_probe import process_identity
    from rpcs3ctl import PineClient
    client = PineClient(args.ipc_port)
    args.output.parent.mkdir(parents=True, exist_ok=True)
    with args.output.open("x") as journal:
        first = inspect(client, process_identity, input_clocks_only=args.input_clocks_only)
        end = time.monotonic() + args.seconds
        current = first
        while True:
            record = dict(observation=current, changes_since_first=changes(first, current))
            journal.write(json.dumps(record) + "\n")
            journal.flush()
            print(json.dumps(record), flush=True)
            if time.monotonic() >= end:
                return 0
            time.sleep(min(args.interval, max(0, end - time.monotonic())))
            current = inspect(client, process_identity, input_clocks_only=args.input_clocks_only)


if __name__ == "__main__":
    raise SystemExit(main())
